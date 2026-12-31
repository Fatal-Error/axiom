#!/usr/bin/env python3
"""Build a native validation package: the Go test binaries of every package,
cross-compiled for one platform and bound to the exact source commit.

    python3 tests/native_package.py --goos windows --goarch amd64 --out DIR

The owner runs it on the native machine against a clean checkout of the same
commit (tests read repository files such as tasks.json and docs/):
    Windows: powershell -NoProfile -ExecutionPolicy Bypass -File DIR\\run-native.ps1 -RepoRoot C:\\path\\to\\axiom
    macOS:   sh DIR/run-native.sh /path/to/axiom
and returns DIR/results/ (report.json and one log per package). AXI-024.
"""
import argparse, hashlib, io, json, os, shutil, subprocess, sys, tarfile, tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PLATFORMS = {("windows", "amd64"), ("windows", "arm64"), ("darwin", "amd64"), ("darwin", "arm64"),
             ("linux", "amd64"), ("linux", "arm64")}  # linux: self-test of the runner


def git(*args):
    return subprocess.run(["git", *args], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--goos", required=True)
    ap.add_argument("--goarch", required=True)
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    if (a.goos, a.goarch) not in PLATFORMS:
        sys.exit(f"ERROR: unsupported platform {a.goos}/{a.goarch}")
    if git("status", "--porcelain", "--untracked-files=no"):
        sys.exit("ERROR: tracked changes present: the package must be bound to an exact commit")
    commit = git("rev-parse", "HEAD")
    out = Path(a.out).resolve()
    if out.exists():
        sys.exit(f"ERROR: {out} already exists")
    go = ROOT / ".build" / "toolchain" / "go" / "bin" / "go"
    go = str(go) if go.exists() else (shutil.which("go") or sys.exit("ERROR: Go toolchain not found"))
    env = dict(os.environ, GOOS=a.goos, GOARCH=a.goarch, CGO_ENABLED="0", GOTOOLCHAIN="local", GOFLAGS="-mod=readonly")
    exe = ".exe" if a.goos == "windows" else ""
    (out / "bin").mkdir(parents=True)
    binaries = []
    # Build from an export of the commit, not the work tree: untracked or ignored
    # files can never end up in binaries attributed to the commit.
    with tempfile.TemporaryDirectory(prefix="axiom-native-src-") as src:
        archive = subprocess.run(["git", "archive", "--format=tar", commit], cwd=ROOT, capture_output=True, check=True).stdout
        with tarfile.open(fileobj=io.BytesIO(archive)) as tar:
            tar.extractall(src, filter="data")
        listing = subprocess.run([go, "list", "-f", "{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}} {{.Dir}}{{end}}", "./..."],
                                 cwd=src, env=env, capture_output=True, text=True, check=True).stdout.split("\n")
        for line in filter(None, listing):
            pkg, pkgdir = line.split(" ", 1)
            rel_dir = Path(pkgdir).resolve().relative_to(Path(src).resolve()).as_posix()
            name = pkg.replace("/", "-") + ".test" + exe
            subprocess.run([go, "test", "-c", "-trimpath", "-o", str(out / "bin" / name), "./" + rel_dir], cwd=src, env=env, check=True)
            data = (out / "bin" / name).read_bytes()
            binaries.append({"package": pkg, "dir": rel_dir, "path": "bin/" + name, "sha256": hashlib.sha256(data).hexdigest()})
    version = subprocess.run([go, "env", "GOVERSION"], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()
    manifest = {"task": "AXI-024", "source_commit": commit, "source_tree": git("rev-parse", commit + "^{tree}"),
                "go": version, "goos": a.goos, "goarch": a.goarch, "binaries": binaries}
    (out / "manifest.json").write_bytes((json.dumps(manifest, indent=2) + "\n").encode())
    # the same list as tab-separated text, for the POSIX runner (no JSON parser needed)
    tsv = "".join(f"{b['dir']}\t{b['path']}\t{b['sha256']}\n" for b in binaries)
    (out / "binaries.tsv").write_bytes(f"source_commit\t{manifest['source_commit']}\n{tsv}".encode())
    runner = "run-native.ps1" if a.goos == "windows" else "run-native.sh"
    shutil.copy2(ROOT / "tests" / "native" / runner, out / runner)
    print(f"{out}: {len(binaries)} test binaries for {a.goos}/{a.goarch} at {manifest['source_commit'][:12]}")


if __name__ == "__main__":
    main()
