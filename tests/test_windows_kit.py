#!/usr/bin/env python3
"""The Windows validation kit (tests/windows_kit.py), as far as Linux can tell.

    PWSH=/path/to/pwsh python3 tests/test_windows_kit.py [-v]        on a clean checkout, linux/amd64

The zip is built and checked. With PowerShell 7 its script also runs here: Linux binaries
take the place of the Windows ones, a stub that of cmd.exe and, but for one test, of the
installer. Not covered: Windows PowerShell 5.1, RUN.cmd, install.ps1, the Windows binaries.
"""
import json, os, re, shutil, subprocess, sys, tempfile, unittest, zipfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import windows_kit as wk  # noqa: E402

ROOT = wk.ROOT
PWSH = os.environ.get("PWSH") or shutil.which("pwsh")
INSTALLER = """param([string]$Prefix, [switch]$Uninstall)
if ($Uninstall) { Remove-Item -Recurse -Force -LiteralPath $Prefix; exit 0 }
New-Item -ItemType Directory -Path $Prefix | Out-Null
Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'windows-amd64/axiom.exe') -Destination (Join-Path $Prefix 'axiom.exe')
"""
FAKE = """#!/bin/sh
echo "on $COMPUTERNAME as $USERNAME in $HOME"
echo "host $(uname -n) json $(echo "$USERNAME" | sed "s/'/\\\\\\\\u0027/")"
echo "git $(git var GIT_AUTHOR_IDENT)"
echo "Path=/opt/secret:$PATH"
echo '=== RUN   TestGood'; echo '--- PASS: TestGood (0.00s)'
echo '=== RUN   TestSkipped'; echo '    x_test.go:3: symlinks unavailable'; echo '--- SKIP: TestSkipped (0.00s)'
"""

# What Python does on Windows without Developer Mode: CRLF, no removal of a read-only file or of one in use, no symlinks
WINDOWS = """import builtins, io, os, re, stat
opened, unlinked, used = io.open, os.unlink, []
def windows_open(file, mode="r", buffering=-1, encoding=None, errors=None, newline=None, *a, **k):
    if newline is None and "b" not in mode and set(mode) & set("wax"):
        newline = "\\r\\n"
    return opened(file, mode, buffering, encoding, errors, newline, *a, **k)
def windows_unlink(path, *, dir_fd=None):
    info = os.stat(path, dir_fd=dir_fd, follow_symlinks=False)
    if stat.S_ISREG(info.st_mode) and not info.st_mode & stat.S_IWUSR:
        raise PermissionError(13, "Access is denied", str(path))
    if not used and re.fullmatch("[0-9a-f]{38}", os.path.basename(path)):  # an object of Git, once
        used.append(path)
        raise PermissionError(13, "in use by another process", str(path))
    return unlinked(path, dir_fd=dir_fd)
def windows_symlink(*a, **k):
    error = OSError(22, "A required privilege is not held by the client")
    error.winerror = 1314
    raise error
io.open = builtins.open = windows_open
os.unlink = os.remove = windows_unlink
os.symlink = windows_symlink
"""


def program(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text)
    path.chmod(0o755)


class Kit(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = Path(tempfile.mkdtemp(prefix="axiom-kit-test-"))
        cls.addClassCleanup(shutil.rmtree, cls.tmp, ignore_errors=True)
        subprocess.run([sys.executable, "tests/windows_kit.py", "--out", str(cls.tmp / "out")], cwd=ROOT, check=True)
        cls.zip = next((cls.tmp / "out").glob("*.zip"))
        with zipfile.ZipFile(cls.zip) as z:
            z.extractall(cls.tmp / "x")
        cls.kit = next((cls.tmp / "x").iterdir())
        if PWSH:
            cls.linux = cls.tmp / "linux"
            cls.linux.mkdir()
            version = json.loads((cls.kit / "kit.json").read_text())["version"]
            wk.run(sys.executable, "scripts/dist.py", "--version", version, "--targets", "linux/amd64", "--out", cls.linux / "dist")
            wk.run(sys.executable, "tests/native_package.py", "--goos", "linux", "--goarch", "amd64", "--out", cls.linux / "native")
            with zipfile.ZipFile(ROOT / ".build" / "release" / "axiom-0.2.2.zip") as z:
                (cls.linux / "old").write_bytes(z.read("axiom-0.2.2/linux-amd64/axiom"))

    def test_the_zip_is_complete_and_bound_to_the_commit(self):
        names = {p.relative_to(self.kit).as_posix(): p for p in self.kit.rglob("*") if p.is_file()}
        sums = {rel: sha for sha, rel in (l.split("  ", 1) for l in names.pop("SHA256SUMS").read_text().splitlines())}
        self.assertEqual({n: wk.sha256(p) for n, p in names.items()}, sums)
        self.assertEqual(f"{wk.sha256(self.zip)}  {self.zip.name}\n", Path(f"{self.zip}.sha256").read_text())
        head = wk.run("git", "rev-parse", "HEAD")
        self.assertEqual(head, json.loads(names["kit.json"].read_text())["commit"])
        self.assertIn(head, wk.run("git", "bundle", "list-heads", names["repo/axiom.bundle"]))
        packages = {os.path.dirname(p) for p in wk.run("git", "ls-files", "*_test.go").splitlines()}
        for arch in wk.ARCHS:
            manifest = json.loads(names[f"native/windows-{arch}/manifest.json"].read_text())
            self.assertEqual(packages, {b["dir"] for b in manifest["binaries"]})
            exes = [f"dist/windows-{arch}/axiom.exe", f"old/windows-{arch}/axiom.exe"] + [f"native/windows-{arch}/{b['path']}" for b in manifest["binaries"]]
            for exe in exes:
                raw = names[exe].read_bytes()
                self.assertEqual(b"MZ", raw[:2], exe)
                self.assertNotIn(str(Path.home()).encode(), raw, f"{exe} holds a path of who built it")
        for name in ("RUN.cmd", "kit.ps1", "lite.py", "LEGGIMI.txt"):
            raw = names[name].read_bytes()
            self.assertEqual(raw.count(b"\n"), raw.count(b"\r\n"), name)
            if name != "LEGGIMI.txt":
                raw.decode("ascii")  # Windows PowerShell 5.1 reads a script without BOM in the code page

    # --- the script, run here -------------------------------------------------

    def simulate(self, name, packages=None, change=None, path=None, user="adatest", page=None):
        """Exit code, checks, results as text, and the kit, in the folder of a simulated user."""
        if not PWSH:
            self.skipTest("PWSH not set: the script was not run")
        box = self.tmp / name / "Users" / user  # the name of the user, in every path
        kit = box / "Desktop" / "kit"
        shutil.copytree(self.kit, kit)
        native, shims = kit / "native" / "windows-amd64", box / "bin"
        shutil.copy2(self.linux / "dist" / "linux-amd64" / "axiom", kit / "dist" / "windows-amd64" / "axiom.exe")
        shutil.copyfile(self.linux / "old", kit / "old" / "windows-amd64" / "axiom.exe")
        (kit / "old" / "windows-amd64" / "axiom.exe").chmod(0o755)
        (kit / "dist" / "install.ps1").write_text(INSTALLER)
        shutil.rmtree(native / "bin")
        manifest = json.loads((self.linux / "native" / "manifest.json").read_text())
        if packages is None:
            shutil.copytree(self.linux / "native" / "bin", native / "bin")
        else:
            manifest["binaries"] = [{"dir": d, "path": f"bin/{i}.exe"} for i, d in enumerate(packages)]
            for b, text in zip(manifest["binaries"], packages.values()):
                program(native / b["path"], text)
                b["sha256"] = wk.sha256(native / b["path"])
        (native / "manifest.json").write_text(json.dumps(manifest))
        program(shims / "cmd.exe", '#!/bin/sh\neval "$3"\n')
        wk.seal(kit)
        if change:
            change(kit)
        home = {"HOME": box, "USERPROFILE": box, "LOCALAPPDATA": box / "AppData" / "Local", "TEMP": box / "tmp", "TMPDIR": box / "tmp"}
        for d in home.values():
            d.mkdir(parents=True, exist_ok=True)
        env = {**{k: str(v) for k, v in home.items()}, "PATH": f"{shims}:{path or os.environ['PATH']}", "LANG": "C.UTF-8",
               "PROCESSOR_ARCHITECTURE": "AMD64", "USERNAME": user, "COMPUTERNAME": "ADAPC", "USERDOMAIN": "ADAPC",
               "POWERSHELL_TELEMETRY_OPTOUT": "1", "POWERSHELL_UPDATECHECK": "Off", "AXIOM_E2E_EXISTING": "/nowhere"}
        script = ["-File", str(kit / "kit.ps1")]
        if page:  # the console of Windows is not UTF-8
            script = ["-Command", f"[Console]::OutputEncoding = [Text.Encoding]::GetEncoding({page}); & './Desktop/kit/kit.ps1'; exit $LASTEXITCODE"]
        p = subprocess.run([PWSH, "-NoProfile", *script], cwd=box, env=env, capture_output=True, encoding=f"cp{page}" if page else "utf-8", timeout=1200)
        self.output = p.stdout + p.stderr
        found = list(kit.glob("axiom-windows-results-*.zip"))
        self.assertEqual(1, len(found), self.output)
        with zipfile.ZipFile(found[0]) as z:
            texts = {n: z.read(n).decode("utf-8") for n in z.namelist()}
        found[0].unlink()
        for n, text in texts.items():
            self.assertNotRegex(text, re.compile("adatest|adapc|jos[^e]|d.{1,6}ada", re.I), n)
        self.assertEqual([], list((box / "AppData" / "Local").glob("axiom-kit-*")), "temporary files left")
        report = json.loads(texts["report.json"])
        self.assertIn(report["overall"], texts["REPORT.txt"])
        return p.returncode, report["checks"], texts, kit

    def statuses(self, checks, *ids):
        return [checks[i]["status"] for i in ids]

    def test_a_whole_run(self):
        # neither Go nor the settings of Git of the user count; the name has an accent
        path = os.pathsep.join(d for d in os.environ["PATH"].split(os.pathsep) if not os.access(os.path.join(d, "go"), os.X_OK))
        self.assertIsNone(shutil.which("go", path=path))

        def config(kit):
            (kit.parents[1] / ".gitconfig").write_text("[commit]\n\tgpgsign = true\n[gpg]\n\tprogram = false\n[status]\n\tshowUntrackedFiles = no\n")
            ignore = kit.parents[1] / ".config" / "git" / "ignore"
            ignore.parent.mkdir(parents=True)
            ignore.write_text("*.json\n")
            (kit.parents[1] / "windows").mkdir()
            (kit.parents[1] / "windows" / "sitecustomize.py").write_text(WINDOWS)
            program(kit.parents[1] / "bin" / "python3", f"#!/bin/sh\nPYTHONPATH='{kit.parents[1]}/windows' exec '{sys.executable}' \"$@\"\n")
        code, checks, texts, kit = self.simulate("whole", path=path, change=config, user="Jos\u00e9", page=850)
        self.assertEqual([], [f"{k}: {v}" for k, v in checks.items() if v["status"] == "FAIL"], self.output)
        self.assertEqual(2, code)
        self.assertEqual("NOT_RUN", checks["NATIVE e2e TestE2EExistingProjects"]["status"])
        for i in ("INTEGRITY", "PREREQUISITES", "INSTALL", "SOURCE", "NATIVE", "NATIVE cmd/axiom", "NATIVE e2e", "NATIVE internal/store", "LITE",
                  "MICRO-SUBDIRECTORY", "MICRO-WORKTREE", "MICRO-FROM-0.2.2", "CLEAN", "UNINSTALL"):
            self.assertEqual("PASS", checks[i]["status"], i)
        self.assertEqual(("29 passed", "SKIP"), (checks["LITE"]["note"], checks["LITE skipped: symlinks unavailable"]["status"]))
        self.assertIn("--- PASS: TestE2EMicroApprovedBy022", texts["axiom-e2e.test.log"])
        for line in (kit / "SHA256SUMS").read_text().splitlines():
            sha, rel = line.split("  ", 1)
            self.assertEqual(sha, wk.sha256(kit / rel), f"{rel}: the run changed the kit")

    def test_failures_skips_and_missing_python_are_reported(self):
        tools = self.tmp / "tools"
        tools.mkdir()
        for t in ("git", "sh", "env", "uname", "sed"):
            (tools / t).symlink_to(shutil.which(t))
        code, checks, texts, _ = self.simulate("failures", path=str(tools), packages={
            "internal/store": FAKE, "internal/domain": FAKE + "echo '--- FAIL: TestBad (0.00s)'; exit 1\n",
            "internal/skills": "#!/bin/sh\nexit 0\n",
            "internal/doctor": FAKE + "echo '    x_test.go:4: on ADAPC PATH=/opt/secret'; echo '--- SKIP: TestPath (0.00s)'\n", "internal/verify": FAKE + "echo panic; exit 2\n"})
        self.assertEqual(1, code)
        self.assertEqual(["PASS", "SKIP", "FAIL", "NOT_RUN", "FAIL", "NOT_RUN"], self.statuses(
            checks, "NATIVE internal/store", "NATIVE internal/store TestSkipped", "NATIVE internal/domain", "NATIVE internal/skills", "NATIVE internal/verify", "LITE"))
        log = texts["0.exe.log"]
        self.assertIn("host <computer> json <user>\n", log)
        self.assertIn("git kit <kit@example.invalid>", log)
        self.assertIn("\nPATH=<path>\n", log)
        self.assertIn("TestBad", checks["NATIVE internal/domain"]["note"])
        self.assertEqual("symlinks unavailable", checks["NATIVE internal/store TestSkipped"]["note"])
        self.assertEqual("on <computer> PATH=<path>", checks["NATIVE internal/doctor TestPath"]["note"])

    def test_no_pass_for_a_wrong_file_a_failed_tracker_and_a_changed_source(self):
        tools = self.tmp / "tools2"
        tools.mkdir()
        for t in ("git", "sh", "env", "uname", "sed"):
            (tools / t).symlink_to(shutil.which(t))
        program(tools / "python3", '#!/bin/sh\n[ "$1" = -c ] && { echo 312; exit 0; }\necho "Ran 3 tests in 1s"; exit 1\n')

        def change(kit):
            with open(kit / "dist" / "install.ps1", "a") as f:
                f.write("[IO.File]::AppendAllText((Join-Path $Prefix 'axiom.exe'), 'x')\n")
            wk.seal(kit)
        # space and apostrophe are here: two tests of Go for POSIX only do not quote them for the shell
        code, checks, _, _ = self.simulate("untrue", user="Jos\u00e9 D'Ada", page=850, path=str(tools), change=change, packages={"internal/store": FAKE + "echo x >> lock.go\n"})
        self.assertEqual(1, code)
        self.assertEqual(["FAIL", "FAIL", "FAIL"], self.statuses(checks, "INSTALL", "LITE", "CLEAN"))
        self.assertIn("not the one of the distribution", checks["INSTALL"]["note"])
        self.assertIn("exit 1, 3 tests", checks["LITE"]["note"])
        self.assertIn("lock.go", checks["CLEAN"]["note"])

    def test_a_corrupted_file_stops_the_run(self):
        def corrupt(kit):
            with open(kit / "repo" / "axiom.bundle", "ab") as f:
                f.write(b"x")
            (kit / "LEGGIMI.txt").unlink()
        code, checks, _, _ = self.simulate("corrupted", packages={"internal/store": FAKE}, change=corrupt)
        self.assertEqual(1, code)
        self.assertEqual("FAIL", checks.pop("INTEGRITY")["status"])
        self.assertIn("repo/axiom.bundle changed", self.output)
        self.assertIn("LEGGIMI.txt missing", self.output)
        self.assertEqual({"NOT_RUN"}, {c["status"] for c in checks.values()})

    def test_without_git_it_says_what_is_missing(self):
        empty = self.tmp / "empty"
        empty.mkdir()
        code, checks, _, _ = self.simulate("no-git", packages={"internal/store": FAKE}, path=str(empty))
        self.assertEqual(3, code)
        self.assertIn("Git for Windows", checks.pop("PREREQUISITES")["note"])
        self.assertEqual("PASS", checks.pop("INTEGRITY")["status"])
        self.assertEqual({"NOT_RUN"}, {c["status"] for c in checks.values()})

    def test_a_wrong_binary_and_a_failed_installation_are_not_passes(self):
        def change(kit):  # the real installer needs Windows; 0.2.2 has none of what the kit looks for
            shutil.copyfile(ROOT / "install" / "install.ps1", kit / "dist" / "install.ps1")
            shutil.copyfile(self.linux / "old", kit / "dist" / "windows-amd64" / "axiom.exe")
            wk.seal(kit)
        code, checks, _, _ = self.simulate("wrong", packages={"internal/store": FAKE}, change=change)
        self.assertEqual(1, code)
        self.assertEqual(["FAIL", "FAIL", "NOT_RUN", "FAIL", "NOT_RUN", "PASS"], self.statuses(
            checks, "INSTALL", "MICRO-SUBDIRECTORY", "MICRO-WORKTREE", "MICRO-FROM-0.2.2", "UNINSTALL", "NATIVE internal/store"))


if __name__ == "__main__":
    unittest.main()
