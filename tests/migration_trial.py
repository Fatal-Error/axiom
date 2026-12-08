#!/usr/bin/env python3
"""Trial migration of the live Axiom tracker state to the Go engine (AXI-009 AC02).

On a throwaway clone at --ref (the real tasks.json, never the live checkout):
1. Go reads and validates the state written by the bootstrap.
2. Go writes to it (claim then release of a ready task) and nothing is lost:
   every other task and top-level field is unchanged, the released attempt is
   archived in previous_attempts.
3. The bootstrap still validates and operates on the Go-written state.
4. Reversal: tasks.json.bak holds the exact bytes before the last Go write,
   and the original state is restored from Git and validates again.
Exit 1 on any failed check. Usage: python3 tests/migration_trial.py --ref <commit>
"""
import argparse, json, os, shutil, subprocess, sys, tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
TASK = "AXI-024"
failures = []


def run(argv, cwd, env=None):
    p = subprocess.run(argv, cwd=cwd, capture_output=True, text=True, env={**os.environ, **(env or {})})
    return p.returncode, (p.stdout + p.stderr).strip()


def check(name, ok, detail=""):
    print(f"- {'PASS' if ok else 'FAIL'} {name}{': ' + detail if detail else ''}")
    if not ok:
        failures.append(name)


def task(path, tid):
    return next(t for t in json.loads(path.read_bytes())["tasks"] if t["id"] == tid)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref", required=True)
    args = ap.parse_args()
    tmp = Path(tempfile.mkdtemp(prefix="axiom-migration-"))
    try:
        gobin = str(tmp / "axiom-go")
        env = {"PATH": f"{ROOT / '.build/toolchain/go/bin'}{os.pathsep}{os.environ['PATH']}",
               "GOTOOLCHAIN": "local", "GOFLAGS": "-mod=readonly"}
        code, out = run(["go", "build", "-o", gobin, "./cmd/axiom"], ROOT, env)
        if code:
            raise SystemExit(f"go build: {out}")
        repo = tmp / "repo"
        subprocess.run(["git", "clone", "-q", "--no-local", str(ROOT), str(repo)], check=True)
        subprocess.run(["git", "-C", str(repo), "checkout", "-q", "-B", "main", args.ref], check=True)
        state = repo / "tasks.json"
        original_bytes = state.read_bytes()
        original = json.loads(original_bytes)
        rev = original["revision"]
        py = [sys.executable, str(repo / "scripts/tasks.py"), "--root", str(repo)]
        go = lambda cmd, *a: run([gobin, cmd, "--root", str(repo), *a], repo)
        print(f"ref {args.ref}: revision {rev}, {len(original['tasks'])} tasks\n")

        code, out = go("validate")
        check("Go validate of the bootstrap state", code == 0 and json.loads(out)["data"]["valid"], f"exit {code}")
        code, out = go("status")
        check("Go status reads the state", code == 0, f"exit {code}")

        code, out = go("claim", TASK, "--owner", "migration-trial", "--expect-revision", str(rev))
        check(f"Go claim {TASK}", code == 0, f"exit {code} {out[-120:] if code else ''}")
        before_release = state.read_bytes()
        claim = task(state, TASK)["claim_id"]
        code, out = go("release", TASK, "--claim", claim, "--reason", "migration trial", "--expect-revision", str(rev + 1))
        check(f"Go release {TASK}", code == 0, f"exit {code}")
        after = json.loads(state.read_bytes())

        top_same = set(after) == set(original) and all(after[k] == original[k] for k in original if k not in ("revision", "tasks"))
        check("top-level fields unchanged", top_same)
        check("revision advanced by exactly two writes", after["revision"] == rev + 2, str(after["revision"]))
        by_id = {t["id"]: t for t in after["tasks"]}
        others = [t["id"] for t in original["tasks"] if t["id"] != TASK and by_id.get(t["id"]) != t]
        check("every other task unchanged (status, history, evidence, reviews)",
              not others and len(by_id) == len(original["tasks"]),
              f"changed: {others}" if others else f"{len(original['tasks']) - 1} tasks compared")
        t = by_id[TASK]
        prev = t.get("previous_attempts", [])
        check(f"{TASK} back to TODO with the attempt archived",
              t["status"] == "TODO" and len(prev) == 1 and prev[0]["claim_id"] == claim and prev[0]["status"] == "IN_PROGRESS",
              json.dumps(prev, ensure_ascii=False)[:200])
        bak = repo / "tasks.json.bak"
        check("Go backup holds the exact state before its last write", bak.read_bytes() == before_release)

        code, out = run([*py, "validate"], repo)
        check("bootstrap validate on the Go-written state", code == 0, out)
        code, out = run([*py, "--expect-revision", str(rev + 2), "claim", TASK, "--owner", "bootstrap"], repo)
        check("bootstrap still writes after Go (claim)", code == 0, out)
        code, out = run([*py, "--expect-revision", str(rev + 3), "--claim", task(state, TASK)["claim_id"],
                         "release", TASK, "--reason", "trial"], repo)
        check("bootstrap release keeps both archived attempts",
              code == 0 and len(task(state, TASK)["previous_attempts"]) == 2, out)

        subprocess.run(["git", "-C", str(repo), "checkout", "--", "tasks.json"], check=True)
        check("original state restored from Git byte for byte", state.read_bytes() == original_bytes)
        code, out = run([*py, "validate"], repo)
        check("restored state validates with the bootstrap", code == 0, out)
        code, out = go("validate")
        check("restored state validates with Go", code == 0, f"exit {code}")
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    print(f"\nfailed checks: {failures or 'none'}")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
