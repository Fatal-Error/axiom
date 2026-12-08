#!/usr/bin/env python3
"""Build the axiom binaries for every supported platform into a self-contained,
offline distribution directory with SHA256SUMS and the installers.

    python3 scripts/dist.py [--out DIR] [--version V] [--targets os/arch,...]

Static builds (CGO_ENABLED=0, -trimpath). Uses .build/toolchain/go/bin/go when
present, else `go` on PATH; GOTOOLCHAIN=local and -mod=readonly, never downloads.
"""
import argparse, hashlib, os, shutil, subprocess, sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
TARGETS = ["linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64", "windows/amd64", "windows/arm64"]


def go_binary():
    local = ROOT / ".build" / "toolchain" / "go" / "bin" / ("go.exe" if os.name == "nt" else "go")
    return str(local) if local.exists() else (shutil.which("go") or sys.exit("ERROR: Go toolchain not found"))


def default_version():
    sha = subprocess.run(["git", "rev-parse", "--short=12", "HEAD"], cwd=ROOT, capture_output=True, text=True)
    dirty = subprocess.run(["git", "status", "--porcelain", "--untracked-files=no"], cwd=ROOT, capture_output=True, text=True)
    suffix = sha.stdout.strip() or "unknown"
    return f"0.0.0-dev+{suffix}" + (".dirty" if dirty.stdout.strip() else "")


def sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--out", default=str(ROOT / "dist"))
    ap.add_argument("--version", default=None)
    ap.add_argument("--targets", default=",".join(TARGETS))
    a = ap.parse_args()
    version = a.version or default_version()
    if not version or any(c.isspace() or c in "'\"\\" for c in version):
        sys.exit("ERROR: invalid --version")
    targets = list(dict.fromkeys(t for t in a.targets.split(",") if t))  # dedup, order kept
    unknown = [t for t in targets if t not in TARGETS]
    if unknown or not targets:
        sys.exit(f"ERROR: unknown targets {unknown}; supported: {', '.join(TARGETS)}")
    out = Path(a.out).resolve()
    if out.exists() and not out.is_dir():
        sys.exit(f"ERROR: {out} exists and is not a directory")
    if out.exists() and any(out.iterdir()):
        sys.exit(f"ERROR: {out} exists and is not empty; choose a new --out")  # never mixes or deletes old builds
    out.mkdir(parents=True, exist_ok=True)
    go = go_binary()
    sums = []
    for t in targets:
        goos, goarch = t.split("/")
        rel = f"{goos}-{goarch}/axiom" + (".exe" if goos == "windows" else "")
        env = dict(os.environ, GOOS=goos, GOARCH=goarch, CGO_ENABLED="0", GOTOOLCHAIN="local", GOFLAGS="-mod=readonly")
        cmd = [go, "build", "-trimpath", "-buildvcs=false", "-ldflags", f"-s -w -X main.version={version}", "-o", str(out / rel), "./cmd/axiom"]
        p = subprocess.run(cmd, cwd=ROOT, env=env, capture_output=True, text=True)
        if p.returncode:
            sys.exit(f"ERROR: build {t} failed:\n{p.stdout}{p.stderr}")
        sums.append(f"{sha256(out / rel)}  {rel}")
    for name in ("install.sh", "install.ps1"):
        shutil.copy2(ROOT / "install" / name, out / name)  # line endings fixed by .gitattributes
    # LF on every OS: a distribution built on Windows must install on Linux/macOS
    (out / "VERSION").write_bytes((version + "\n").encode())
    (out / "SHA256SUMS").write_bytes(("\n".join(sums) + "\n").encode())
    print(f"{out}: {version}, {len(targets)} targets")


if __name__ == "__main__":
    main()
