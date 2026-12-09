#!/usr/bin/env python3
"""Import trial on real backlogs (AXI-014 AC02), never touching them.

    python3 tests/import_trial.py --gatling ../gatling [--memento ../memento/tasks.json]

Gatling: clone the repository into a temporary directory, move its tasks.json out
and migrate it back with `axiom import --format memento-v2` (dry-run, apply,
second apply refused), then check that every value is preserved, that the Lite
tracker and Go both accept the result and that a plan re-adding an existing task
collides. Memento (optional): the live tracker, copied, must be refused
explicitly (legacy records) with nothing written. The sources' bytes are
checked unchanged at the end. Exit 1 on any failed check.
"""
import argparse, hashlib, json, os, shutil, subprocess, sys, tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
failures = []


def check(name, ok, detail=""):
    print(f"- {'PASS' if ok else 'FAIL'} {name}{': ' + detail if detail else ''}")
    if not ok:
        failures.append(name)


def run(argv, cwd):
    p = subprocess.run(argv, cwd=cwd, capture_output=True, text=True, stdin=subprocess.DEVNULL, timeout=300)
    return p.returncode, p.stdout, p.stderr


def canon(v):
    """Same equivalence as the importer: absent == null == empty list/object."""
    if isinstance(v, dict):
        return {k: canon(x) for k, x in v.items() if x not in (None, [], {})}
    if isinstance(v, list):
        return [canon(x) for x in v]
    return v


def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--gatling", required=True, type=Path)
    ap.add_argument("--memento", type=Path)
    args = ap.parse_args()
    tmp = Path(tempfile.mkdtemp(prefix="axiom-import-trial-"))
    try:
        go = ROOT / ".build" / "toolchain" / "go" / "bin" / "go"
        env = dict(os.environ, GOTOOLCHAIN="local", GOFLAGS="-mod=readonly")
        p = subprocess.run([str(go) if go.exists() else "go", "build", "-o", str(tmp / "axiom"), "./cmd/axiom"],
                           cwd=ROOT, env=env, capture_output=True, text=True)
        if p.returncode:
            sys.exit("build failed: " + p.stderr)
        axiom = str(tmp / "axiom")
        sources = {args.gatling / "tasks.json": sha(args.gatling / "tasks.json")}
        if args.memento:
            sources[args.memento] = sha(args.memento)

        # Gatling: state migration into a clean clone
        head = run(["git", "-C", str(args.gatling), "rev-parse", "HEAD"], ROOT)[1].strip()
        clone = tmp / "gatling"
        subprocess.run(["git", "clone", "-q", str(args.gatling), str(clone)], check=True)
        src = tmp / "gatling-tasks.json"
        shutil.copyfile(clone / "tasks.json", src)
        subprocess.run(["git", "-C", str(clone), "rm", "-q", "tasks.json"], check=True)
        print(f"Gatling {head[:12]}, tasks.json sha256 {sha(src)}")
        imp = [axiom, "import", "--format", "memento-v2", "--from", str(src)]
        code, out, err = run(imp, clone)
        rep = json.loads(out)["data"]["import"] if out else {}
        check("dry-run exit 0", code == 0, err.strip())
        check("dry-run writes nothing", not (clone / "tasks.json").exists())
        check("dry-run reports 49 tasks", len(rep.get("tasks", [])) == 49, str(len(rep.get("tasks", []))))
        code, out, err = run(imp + ["--apply"], clone)
        check("apply exit 0", code == 0, err.strip())
        a, b = json.loads(src.read_bytes()), json.loads((clone / "tasks.json").read_bytes())
        check("every value preserved (absent == null == empty)", canon(a) == canon(b))
        check("revision preserved", a["revision"] == b["revision"], str(b["revision"]))
        gat1 = next(t for t in b["tasks"] if t["id"] == "GAT-001")
        check("GAT-001 still BLOCKED with its blocker", gat1["status"] == "BLOCKED" and gat1["blocker"]["reason"]
              == next(t for t in a["tasks"] if t["id"] == "GAT-001")["blocker"]["reason"])
        check("task order preserved", [t["id"] for t in a["tasks"]] == [t["id"] for t in b["tasks"]])
        code, _, err = run([sys.executable, str(ROOT / "scripts" / "tasks.py"), "--root", str(clone), "validate"], ROOT)
        check("Lite tracker validates the result", code == 0, err.strip()[-200:])
        for cmd in (["validate"], ["status"], ["ready"]):
            code, _, err = run([axiom, *cmd], clone)
            check(f"axiom {cmd[0]} on the result", code == 0, err.strip()[-200:])
        before = (clone / "tasks.json").read_bytes()
        code, _, err = run(imp + ["--apply"], clone)
        check("second apply refused (exit 3), file unchanged", code == 3 and before == (clone / "tasks.json").read_bytes(), err.strip())

        # plan re-adding an existing Gatling task collides
        spec = clone / b["requirements_source"]
        t0 = {k: gat1[k] for k in ("id", "milestone", "title", "priority", "dependencies", "specification", "deliverable",
                                   "acceptance_criteria", "execution_mode", "mode_rationale", "review_block") if gat1.get(k) is not None}
        plan = tmp / "plan.json"
        plan.write_text(json.dumps({"format": "axiom-plan", "version": 1, "requirements_sha256": sha(spec),
                                    "milestones": [], "tasks": [t0]}))
        code, out, err = run([axiom, "import", "--format", "plan", "--from", str(plan), "--apply",
                              "--expect-revision", str(b["revision"])], clone)
        check("plan re-adding GAT-001 collides (exit 3), nothing written",
              code == 3 and before == (clone / "tasks.json").read_bytes() and "GAT-001" in out, err.strip())
        check("envelope revision is the current one (CAS base)", out and json.loads(out)["revision"] == b["revision"])

        if args.memento:
            mem = tmp / "memento-tasks.json"
            shutil.copyfile(args.memento, mem)
            target = tmp / "memento-target"
            subprocess.run(["git", "init", "-q", str(target)], check=True)
            code, out, err = run([axiom, "import", "--format", "memento-v2", "--from", str(mem), "--integration-branch",
                                  "main"], target)
            print(f"Memento tracker sha256 {sha(mem)}")
            check("Memento refused explicitly (exit 2), naming the values it cannot keep",
                  code == 2 and "schema differ" in err and "/tasks/" in err, err.strip()[:300])
            check("Memento: nothing written", not (target / "tasks.json").exists())

        for path, digest in sources.items():
            check(f"source unchanged: {path}", sha(path) == digest)
    finally:
        shutil.rmtree(tmp)
    print(f"{'FAIL' if failures else 'PASS'}: {len(failures)} failed checks")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
