#!/usr/bin/env python3
"""AXI-013 (gate M2): init end to end with the installed CLI.

    python3 tests/test_init_gate.py [-v]

Builds the host distribution, installs it with install.sh into a temporary HOME,
then runs the *installed* axiom headless (stdin closed, no TTY) on new and
already populated Git repositories: before/after diff, idempotency, refusal of
missing input, rollback of a failed apply and restore from the backup journal.
Every pre-existing entry (.git included) must stay byte-identical.
"""
import json, os, platform, shutil, subprocess, sys, tempfile, unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from test_dist import ROOT, tree  # noqa: E402

GIT = ["git", "-c", "user.name=t", "-c", "user.email=t@example.invalid"]
OS = {"Linux": "linux", "Darwin": "darwin"}.get(platform.system())
ARCH = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}.get(platform.machine().lower())


def repo(path, files, branches=()):
    subprocess.run(["git", "init", "-q", "-b", "main", str(path)], check=True)
    for rel, text in files.items():
        (path / rel).parent.mkdir(parents=True, exist_ok=True)
        (path / rel).write_text(text)
    subprocess.run(GIT + ["-C", str(path), "add", "-A"], check=True)
    subprocess.run(GIT + ["-C", str(path), "commit", "-qm", "init"], check=True)
    for b in branches:
        subprocess.run(["git", "-C", str(path), "branch", b], check=True)
    return path


def files(t, skip_axiom=False):
    return {k: v for k, v in t.items() if v != "dir" and not (skip_axiom and k.startswith(".axiom"))}


@unittest.skipUnless(OS and ARCH, "needs Linux or macOS on amd64/arm64")
class InitGate(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = Path(tempfile.mkdtemp(prefix="axiom-gate-m2-"))
        cls.dist, cls.home = cls.tmp / "dist", cls.tmp / "home"
        cls.home.mkdir()
        p = subprocess.run([sys.executable, "scripts/dist.py", "--out", str(cls.dist), "--version", "0.0.0-gate",
                            "--targets", f"{OS}/{ARCH}"], cwd=ROOT, capture_output=True, text=True)
        if p.returncode:
            raise RuntimeError(p.stdout + p.stderr)
        cls.env = {"HOME": str(cls.home), "PATH": os.environ["PATH"]}
        p = subprocess.run(["sh", str(cls.dist / "install.sh")], env=cls.env, capture_output=True, text=True)
        if p.returncode:
            raise RuntimeError(p.stdout + p.stderr)
        cls.bin = cls.home / ".local" / "bin" / "axiom"

    @classmethod
    def tearDownClass(cls):
        p = subprocess.run(["sh", str(cls.dist / "install.sh"), "--uninstall"], env=cls.env, capture_output=True)
        try:
            assert p.returncode == 0 and not cls.bin.exists(), "uninstall failed or left the binary"
        finally:
            shutil.rmtree(cls.tmp)

    def axiom(self, root, *args):
        """Installed binary, headless: stdin closed, no TERM; a prompt would hang and time out."""
        p = subprocess.run([str(self.bin), *args], cwd=root, env=self.env, stdin=subprocess.DEVNULL,
                           capture_output=True, text=True, timeout=60)
        data = json.loads(p.stdout) if p.stdout.strip() else None
        if data is not None:
            self.assertEqual(1, data["schema_version"])
        return p.returncode, data, p.stderr

    def assert_only_added(self, before, after, declared):
        """Pre-existing entries identical; every new file is one init declared (or its backup)."""
        for rel, digest in before.items():
            self.assertEqual(digest, after.get(rel), f"pre-existing {rel} changed or removed")
        new = set(files(after)) - set(before)
        self.assertEqual(set(), {r for r in new - set(declared) if not r.startswith(".axiom/backup/")})

    def apply_twice(self, root, *opts):
        before = tree(root)
        code, data, err = self.axiom(root, "init", "--plan", *opts)
        self.assertEqual((0, before), (code, tree(root)), err)  # --plan writes nothing
        planned = {a["path"] for a in data["data"]["plan"]["actions"] if a["action"] == "create"}
        code, data, err = self.axiom(root, "init", "--apply", *opts)
        self.assertEqual(0, code, err)
        written = data["data"]["result"]["written"]
        self.assertTrue(planned <= set(written), planned - set(written))
        after = tree(root)
        self.assert_only_added(before, after, written)
        code, data, err = self.axiom(root, "init", "--apply", *opts)  # idempotent: no write, no backup
        self.assertEqual((0, [], after), (code, data["data"]["result"]["written"], tree(root)), err)
        tracker_checks = [] if "tasks.json" not in written else [  # a project's own tasks.json is kept as is
            [sys.executable, str(ROOT / "scripts" / "tasks.py"), "--root", str(root), "validate"],
            [str(self.bin), "validate", "--root", str(root)]]
        for argv in tracker_checks:
            p = subprocess.run(argv, env=self.env, stdin=subprocess.DEVNULL, capture_output=True, text=True)
            self.assertEqual(0, p.returncode, p.stdout + p.stderr)
        return before, written

    def test_new_repository(self):
        r = repo(self.tmp / "new repo è", {"README.md": "app\n"})
        _, written = self.apply_twice(r)
        self.assertIn("AGENTS.md", written)

    def test_populated_repository_loses_nothing(self):
        r = repo(self.tmp / "populated", {
            "README.md": "app\n", "AGENTS.md": "# our rules\n", "CLAUDE.md": "# ours\n",
            "docs/PROGRESS.md": "our progress\n", "docs/notes.md": "n\n", "tasks.json": '{"ours": true}\n',
            "go.mod": "module example.com/app\n\ngo 1.22\n", "main.go": "package main\n\nfunc main() {}\n",
            "web/package.json": "{}\n"})
        (r / "main.go").write_text("package main\n\n// uncommitted edit\nfunc main() {}\n")
        (r / "scratch.txt").write_text("untracked\n")
        _, written = self.apply_twice(r, "--adapters", "claude")
        for rel in ("AGENTS.md", "CLAUDE.md"):  # foreign files kept, merge proposed
            self.assertNotIn(rel, written)
            self.assertTrue((r / ".axiom" / "proposals" / rel).is_file(), rel)
        for rel in ("tasks.json", "docs/PROGRESS.md"):
            self.assertNotIn(rel, written)

    def test_missing_input_is_refused_headless(self):
        r = repo(self.tmp / "ambiguous", {"f.txt": "x\n"}, branches=["master"])
        before = tree(r)
        code, data, err = self.axiom(r, "init", "--apply")
        self.assertEqual((2, None, before), (code, data, tree(r)))
        self.assertIn("--integration-branch", err)
        self.apply_twice(r, "--integration-branch", "main")

    @unittest.skipIf(os.geteuid() == 0, "root ignores directory permissions")
    def test_failed_apply_rolls_back_and_restore_from_journal(self):
        r = repo(self.tmp / "rollback", {"AGENTS.md": "# ours\n", "docs/notes.md": "n\n"})
        before = tree(r)
        (r / "docs").chmod(0o555)  # the proposal is written first, then docs/ refuses the next file
        try:
            code, _, err = self.axiom(r, "init", "--apply")
        finally:
            (r / "docs").chmod(0o755)
        self.assertEqual(1, code, err)
        self.assert_only_added(before, tree(r), [])
        journals = list(r.glob(".axiom/backup/*/journal.json"))
        self.assertEqual(1, len(journals))
        journal = json.loads(journals[0].read_text())
        self.assertEqual("rolled-back", journal["status"])
        self.assertTrue(journal["entries"], "nothing was written before the failure: rollback not exercised")

        # documented manual recovery (CLI-CONTRACTS, Init) replayed on a completed apply: back to the start
        self.apply_twice(r)
        done = [p for p in r.glob(".axiom/backup/*/journal.json") if json.loads(p.read_text())["status"] == "complete"]
        self.assertEqual(1, len(done))
        for e in json.loads(done[0].read_text())["entries"]:
            if e["op"] == "create":
                (r / e["path"]).unlink()
            else:
                shutil.copyfile(done[0].parent / "files" / e["path"], r / e["path"])
        self.assertEqual(files(before), files(tree(r), skip_axiom=True))


if __name__ == "__main__":
    unittest.main()
