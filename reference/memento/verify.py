#!/usr/bin/env python3
"""Repetitive checks with one line per check (stdlib only).

Default: backlog validation, tasks.py self-test, legacy-source preservation and
relative Markdown links. --evidence [MEM-NNN ...] adds the evidence checks under
docs/evidence (files named verify-*.py, *smoke*.py or *smoke*.sh). --rust adds
cargo fmt/clippy/test and the dependency licence check when a Cargo workspace
exists, using the project-local toolchain in .build/toolchain/ when present. Full logs only on failure.
"""
import argparse
import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
BASELINE = "memento2/legacy-baseline-v1.13.2"
LINK = re.compile(r"\]\(([^)#\s]+)(?:#[^)]*)?\)")


def run(cmd, timeout=900):
    try:
        r = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True, timeout=timeout)
        return r.returncode == 0, (r.stdout + r.stderr).strip()
    except subprocess.TimeoutExpired:
        return False, f"timeout after {timeout}s"


def legacy():
    paths = subprocess.run(["git", "ls-tree", "-r", "--name-only", BASELINE], cwd=ROOT,
                           capture_output=True, text=True).stdout.split()
    if not paths:
        return False, f"baseline {BASELINE} not found"
    ok, out = run(["git", "diff", "--stat", BASELINE, "--", *paths])
    return ok and not out, out or f"{len(paths)} legacy paths unchanged vs {BASELINE}"


def links():
    docs = [ROOT / "AGENTS.md", ROOT / "CLAUDE.md", *sorted((ROOT / "docs").rglob("*.md"))]
    broken = [f"{d.relative_to(ROOT)} -> {target}" for d in docs if d.exists()
              for target in LINK.findall(d.read_text(encoding="utf-8"))
              if "://" not in target and not target.startswith("mailto:") and not (d.parent / target).exists()]
    return not broken, "\n".join(broken) or f"{len(docs)} documents, relative links resolve"


def evidence_checks(tasks):
    for path in sorted((ROOT / "docs" / "evidence").glob("MEM-*/*")):
        if tasks and path.parent.name not in tasks:
            continue
        if re.fullmatch(r"verify-.*\.py|.*smoke.*\.py", path.name):
            yield path, [sys.executable, str(path)]
        elif re.fullmatch(r".*smoke.*\.sh", path.name):
            yield path, ["sh", str(path)]


def main():
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("--evidence", nargs="*", metavar="MEM-NNN", help="run evidence checks (all or listed tasks)")
    p.add_argument("--rust", action="store_true")
    args = p.parse_args()
    checks = [
        ("tasks", lambda: run([sys.executable, "scripts/tasks.py", "validate"])),
        ("tasks-selftest", lambda: run([sys.executable, "scripts/test_tasks.py", "-q"])),
        ("legacy", legacy),
        ("links", links),
    ]
    if args.evidence is not None:
        for path, cmd in evidence_checks(args.evidence):
            checks.append((str(path.relative_to(ROOT)), lambda cmd=cmd: run(cmd)))
    if args.rust:
        toolchain = ROOT / ".build/toolchain"
        if toolchain.is_dir():  # project-local rustup (MEM-010); inherited by every cargo subprocess
            os.environ.update(RUSTUP_HOME=str(toolchain / "rustup"), CARGO_HOME=str(toolchain / "cargo"),
                              PATH=f"{toolchain / 'cargo/bin'}{os.pathsep}{os.environ['PATH']}")
        if (ROOT / "Cargo.toml").exists():
            for name, cmd in (("cargo-fmt", ["cargo", "fmt", "--all", "--", "--check"]),
                              ("cargo-clippy", ["cargo", "clippy", "--workspace", "--all-targets", "--locked",
                                                "--", "-D", "warnings"]),
                              ("cargo-test", ["cargo", "test", "--workspace", "--locked"]),
                              ("licenses", [sys.executable, "scripts/licenses.py"])):
                checks.append((name, lambda cmd=cmd: run(cmd)))
        else:
            print("N/A   rust (no Cargo workspace yet)")
    failed = 0
    for name, check in checks:
        ok, out = check()
        last = out.splitlines()[-1] if out else ""
        print(f"{'PASS' if ok else 'FAIL'}  {name}  {last[:150]}")
        if not ok:
            failed += 1
            print("      " + "\n      ".join(out.splitlines()[-15:]))
    print(f"{len(checks) - failed}/{len(checks)} passed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
