#!/usr/bin/env python3
"""AXI-012: distribution build and POSIX installer smoke.

    python3 tests/test_dist.py [-v]

Builds every target into a temporary distribution, checks each binary's format,
then installs, upgrades and uninstalls with install.sh into a temporary HOME
while the working directory is a Git repository that must stay byte-identical.
"""
import hashlib, json, os, platform, shutil, subprocess, sys, tempfile, unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
MAGIC = {"linux": b"\x7fELF", "windows": b"MZ", "darwin": b"\xcf\xfa\xed\xfe"}


def tree(root):
    """path -> sha256 (or 'dir'/'link:...') for everything under root, .git included."""
    out = {}
    for dirpath, dirnames, filenames in os.walk(root):
        for name in dirnames + filenames:
            p = Path(dirpath, name)
            rel = str(p.relative_to(root))
            if p.is_symlink():
                out[rel] = "link:" + os.readlink(p)
            elif p.is_dir():
                out[rel] = "dir"
            else:
                out[rel] = hashlib.sha256(p.read_bytes()).hexdigest()
    return out


class Dist(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = Path(tempfile.mkdtemp(prefix="axiom-dist-"))
        cls.dist = cls.tmp / "dist"
        p = subprocess.run([sys.executable, "scripts/dist.py", "--out", str(cls.dist), "--version", "0.0.0-test"],
                           cwd=ROOT, capture_output=True, text=True)
        if p.returncode:
            raise RuntimeError(p.stdout + p.stderr)
        cls.os = {"Linux": "linux", "Darwin": "darwin"}.get(platform.system())
        cls.arch = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}.get(platform.machine().lower())

    @classmethod
    def tearDownClass(cls):
        shutil.rmtree(cls.tmp)

    def setUp(self):
        if not self.os or not self.arch:
            self.skipTest("installer smoke needs Linux or macOS on amd64/arm64")
        self.home = Path(tempfile.mkdtemp(dir=self.tmp))
        self.repo = Path(tempfile.mkdtemp(dir=self.tmp))
        git = ["git", "-c", "user.name=t", "-c", "user.email=t@example.invalid"]
        subprocess.run(["git", "init", "-q", "-b", "main", str(self.repo)], check=True)
        (self.repo / "README.md").write_text("app\n")
        subprocess.run(git + ["-C", str(self.repo), "add", "README.md"], check=True)
        subprocess.run(git + ["-C", str(self.repo), "commit", "-qm", "init"], check=True)
        self.before = tree(self.repo)

    def run_sh(self, *args, dist=None, env=None):
        e = {"HOME": str(self.home), "PATH": os.environ["PATH"]}
        e.update(env or {})
        script = (dist or self.dist) / "install.sh"
        return subprocess.run(["sh", str(script), *args], cwd=self.repo, env=e, capture_output=True, text=True)

    def tearDown(self):
        if hasattr(self, "before"):
            self.assertEqual(self.before, tree(self.repo), "installer touched the repository it ran from")

    def test_build_all_targets_with_checksums(self):
        lines = (self.dist / "SHA256SUMS").read_text().splitlines()
        self.assertEqual(6, len(lines))
        for line in lines:
            digest, rel = line.split("  ")
            data = (self.dist / rel).read_bytes()
            self.assertEqual(digest, hashlib.sha256(data).hexdigest(), rel)
            self.assertTrue(data.startswith(MAGIC[rel.split("-")[0]]), f"{rel}: wrong executable format")
        for name in ("install.sh", "install.ps1", "VERSION"):
            self.assertTrue((self.dist / name).is_file(), name)
        p = subprocess.run([sys.executable, "scripts/dist.py", "--out", str(self.dist)], cwd=ROOT, capture_output=True, text=True)
        self.assertNotEqual(0, p.returncode, "an existing distribution must never be overwritten")

    def test_install_upgrade_uninstall_in_user_prefix(self):
        p = self.run_sh()
        self.assertEqual(0, p.returncode, p.stderr)
        target = self.home / ".local" / "bin" / "axiom"
        self.assertIn("is not on PATH", p.stdout)
        v = json.loads(subprocess.run([str(target), "version"], capture_output=True, text=True, check=True).stdout)
        self.assertEqual("0.0.0-test", v["data"]["version"])
        self.assertEqual(0, self.run_sh().returncode, "reinstall over Axiom must succeed")
        self.assertEqual([target.name], [p.name for p in target.parent.iterdir()], "temporary files left behind")
        xdg = self.home / "bin"
        p = self.run_sh(env={"XDG_BIN_HOME": str(xdg)})
        self.assertEqual(0, p.returncode, p.stderr)
        self.assertTrue((xdg / "axiom").is_file())
        p = self.run_sh("--uninstall")
        self.assertEqual(0, p.returncode, p.stderr)
        self.assertFalse(target.exists())
        self.assertTrue(target.parent.is_dir(), "uninstall must not remove the user's bin directory")
        self.assertIn("not installed", self.run_sh("--uninstall").stdout)

    def test_distribution_built_on_windows_installs(self):
        """SHA256SUMS with CRLF line endings and a path containing a backslash still verify."""
        dist = self.tmp / "crlf\\dist"
        shutil.copytree(self.dist, dist)
        sums = dist / "SHA256SUMS"
        sums.write_bytes(sums.read_bytes().replace(b"\n", b"\r\n"))
        prefix = self.home / "bin"
        p = self.run_sh("--prefix", str(prefix), dist=dist)
        self.assertEqual(0, p.returncode, p.stderr)
        self.assertTrue((prefix / "axiom").is_file())

    def test_refusals_leave_everything_untouched(self):
        prefix = self.home / "bin"
        prefix.mkdir()
        # tampered binary
        bad = self.tmp / "bad"
        shutil.copytree(self.dist, bad)
        with open(bad / f"{self.os}-{self.arch}" / "axiom", "ab") as f:
            f.write(b"x")
        p = self.run_sh("--prefix", str(prefix), dist=bad)
        self.assertEqual(1, p.returncode)
        self.assertIn("checksum mismatch", p.stderr)
        self.assertEqual([], list(prefix.iterdir()))
        # missing entry in SHA256SUMS
        sums = bad / "SHA256SUMS"
        original = sums.read_bytes()
        sums.write_bytes(b"".join(l for l in original.splitlines(True) if f"{self.os}-{self.arch}/".encode() not in l))
        p = self.run_sh("--prefix", str(prefix), dist=bad)
        self.assertEqual(1, p.returncode)
        self.assertIn("not listed in SHA256SUMS", p.stderr)
        self.assertEqual([], list(prefix.iterdir()))
        # root refused by default (id faked)
        fake = self.tmp / "fakebin"
        fake.mkdir()
        (fake / "id").write_text("#!/bin/sh\necho 0\n")
        (fake / "id").chmod(0o755)
        p = self.run_sh("--prefix", str(prefix), env={"PATH": f"{fake}:{os.environ['PATH']}"})
        self.assertEqual(2, p.returncode)
        self.assertIn("refusing to run as root", p.stderr)
        self.assertEqual([], list(prefix.iterdir()))
        # relative prefix
        self.assertEqual(2, self.run_sh("--prefix", "bin").returncode)
        # a foreign file named axiom is neither replaced nor removed
        foreign = prefix / "axiom"
        foreign.write_text("#!/bin/sh\necho other tool\n")
        foreign.chmod(0o755)
        for args in ((), ("--uninstall",)):
            p = self.run_sh("--prefix", str(prefix), *args)
            self.assertEqual(1, p.returncode, args)
            self.assertIn("is not Axiom", p.stderr)
        self.assertEqual("#!/bin/sh\necho other tool\n", foreign.read_text())
        foreign.unlink()
        # a symlink in place of the binary is never followed
        victim = self.tmp / "victim"
        victim.write_text("keep\n")
        foreign.symlink_to(victim)
        for args in ((), ("--uninstall",)):
            self.assertEqual(1, self.run_sh("--prefix", str(prefix), *args).returncode, args)
        self.assertEqual("keep\n", victim.read_text())
        self.assertTrue(foreign.is_symlink())


if __name__ == "__main__":
    unittest.main()
