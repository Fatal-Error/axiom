#!/usr/bin/env python3
"""Bootstrap checks only; Go/project profiles are later tasks."""
import subprocess, sys
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]
checks = [("tracker", [sys.executable, "scripts/tasks.py", "validate"]), ("selftest", [sys.executable, "scripts/test_tasks.py", "-q"])]
failed = 0
for name, cmd in checks:
    try:
        p = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True, timeout=120)
        print(f"{'PASS' if p.returncode == 0 else 'FAIL'} {name}")
        if p.returncode:
            failed += 1
            print(p.stdout + p.stderr)
    except subprocess.TimeoutExpired:
        failed += 1
        print(f"FAIL {name}: timeout")
print(f"{len(checks)-failed}/{len(checks)} PASS; Go/native Windows checks not included")
sys.exit(bool(failed))
