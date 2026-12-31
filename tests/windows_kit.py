#!/usr/bin/env python3
"""Build the kit with which the owner validates a commit on native Windows: one zip,
started by double click (tests/windows-kit/).

    python3 tests/windows_kit.py --out DIR [--released axiom-0.2.2.zip]

It holds the Windows distribution (scripts/dist.py) and the native test binaries
(tests/native_package.py) of HEAD, the source as a Git bundle, the released 0.2.2 for
the upgrade tests and SHA256SUMS. Nothing is published: the zip stays in DIR.
"""
import argparse, hashlib, json, re, subprocess, sys, tempfile, zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
ARCHS = ("amd64", "arm64")
RELEASED = "d5098f69f692671ff3155e8cc84be158e34d5e345c309de00e89f77409ffef5a"  # axiom-0.2.2.zip, as published


def sha256(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(*argv):
    return subprocess.run([str(a) for a in argv], cwd=ROOT, check=True, capture_output=True, text=True).stdout.strip()


def seal(kit):
    """SHA256SUMS of every other file."""
    files = sorted(p for p in kit.rglob("*") if p.is_file() and p != kit / "SHA256SUMS")
    (kit / "SHA256SUMS").write_bytes("".join(f"{sha256(p)}  {p.relative_to(kit).as_posix()}\n" for p in files).encode())


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    ap.add_argument("--out", required=True)
    ap.add_argument("--released", default=str(ROOT / ".build" / "release" / "axiom-0.2.2.zip"))
    a = ap.parse_args()
    if run("git", "status", "--porcelain"):
        sys.exit("ERROR: the checkout is not clean: the kit must be bound to an exact commit")
    released = Path(a.released)
    if not released.is_file() or sha256(released) != RELEASED:
        sys.exit(f"ERROR: {released} is not the published axiom-0.2.2.zip")
    commit = run("git", "rev-parse", "HEAD")
    version = re.search(r'Version = "([^"]+)"', (ROOT / "templates" / "templates.go").read_text(encoding="utf-8"))[1]
    name = f"axiom-windows-kit-{version}-{commit[:12]}"
    out = Path(a.out).resolve()
    out.mkdir(parents=True, exist_ok=True)
    target = out / f"{name}.zip"
    if target.exists():
        sys.exit(f"ERROR: {target} already exists")
    with tempfile.TemporaryDirectory(prefix="axiom-kit-") as tmp:
        kit = Path(tmp) / name
        kit.mkdir()
        run(sys.executable, "scripts/dist.py", "--version", version, "--targets", ",".join(f"windows/{x}" for x in ARCHS), "--out", kit / "dist")
        for arch in ARCHS:
            run(sys.executable, "tests/native_package.py", "--goos", "windows", "--goarch", arch, "--out", kit / "native" / f"windows-{arch}")
        with zipfile.ZipFile(released) as z:
            for arch in ARCHS:
                exe = kit / "old" / f"windows-{arch}" / "axiom.exe"
                exe.parent.mkdir(parents=True)
                exe.write_bytes(z.read(f"axiom-0.2.2/windows-{arch}/axiom.exe"))
        (kit / "repo").mkdir()
        run("git", "bundle", "create", kit / "repo" / "axiom.bundle", "HEAD")
        for f in sorted((ROOT / "tests" / "windows-kit").iterdir()):
            # Windows line ends whatever the checkout has: cmd.exe misreads the others
            (kit / f.name).write_bytes(f.read_bytes().replace(b"\r\n", b"\n").replace(b"\n", b"\r\n"))
        (kit / "kit.json").write_bytes((json.dumps({"version": version, "commit": commit, "tree": run("git", "rev-parse", "HEAD^{tree}")}, indent=2) + "\n").encode())
        seal(kit)
        with zipfile.ZipFile(target, "x", zipfile.ZIP_DEFLATED) as z:
            for p in sorted(kit.rglob("*")):
                if p.is_file():
                    z.write(p, p.relative_to(tmp).as_posix())
    (out / f"{name}.zip.sha256").write_bytes(f"{sha256(target)}  {name}.zip\n".encode())
    print(f"{target}: {version} at {commit[:12]}, {target.stat().st_size // 1024 // 1024} MiB")


if __name__ == "__main__":
    main()
