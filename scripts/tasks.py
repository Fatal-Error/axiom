#!/usr/bin/env python3
"""Deterministic backlog tool for tasks.json (Python standard library only).

Commands: validate, status, ready, brief, claim, submit, review, done, block,
unblock, release, reopen. Rules: docs/DEVELOPMENT-PROTOCOL.md. Every write takes
an exclusive lock, re-validates the whole file, increments `revision` and
replaces tasks.json atomically. Nothing here commits, merges or pushes.
"""
import argparse
import contextlib
import os
if os.name == "nt":
    import msvcrt
else:
    import fcntl
import hashlib
import json
import re
import subprocess
import sys
import tempfile
import uuid
from datetime import datetime, timezone
from pathlib import Path

MODES = ("FAST", "STANDARD", "DEEP")
REVIEW_TYPES = {"FAST": ("self", "block", "deep"), "STANDARD": ("block", "deep"), "DEEP": ("deep",)}
ACTIVE = ("IN_PROGRESS", "REVIEW")
PRIORITY = {"P0": 0, "P1": 1, "P2": 2}
CLAIM_FIELDS = ("owner", "claim_id", "branch", "worktree", "base_sha", "head_sha",
                "integrated_sha", "claimed_at", "review", "blocker")


def now():
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def number(task_id):
    return int(task_id.split("-")[1])


def fail(message):
    raise SystemExit(f"ERROR {message}")


def git(root, *args, check=True):
    result = subprocess.run(["git", "-C", str(root), *args], capture_output=True, text=True)
    if check and result.returncode:
        fail(f"git {' '.join(args)}: {result.stderr.strip()}")
    return result


def is_ancestor(root, older, newer):
    return git(root, "merge-base", "--is-ancestor", older, newer, check=False).returncode == 0


def resolve(root, rev):
    return git(root, "rev-parse", "--verify", f"{rev}^{{commit}}").stdout.strip()


class Backlog:
    def __init__(self, root):
        self.root = Path(root)
        self.path = self.root / "tasks.json"
        self.data = json.loads(self.path.read_text(encoding="utf-8"))
        self.tasks = {t["id"]: t for t in self.data["tasks"]}
        self.policy = self.data["execution_policy"]

    def task(self, task_id):
        if task_id not in self.tasks:
            fail(f"unknown task {task_id}")
        return self.tasks[task_id]

    def save(self):
        errors = validate(self)
        if errors:
            fail("refusing to write an invalid state:\n  " + "\n  ".join(errors))
        self.data["revision"] += 1
        mode = self.path.stat().st_mode & 0o777
        fd, tmp = tempfile.mkstemp(dir=self.root, prefix=".tasks.", suffix=".tmp")
        with os.fdopen(fd, "w", encoding="utf-8") as handle:
            handle.write(json.dumps(self.data, indent=2, ensure_ascii=False) + "\n")
        os.chmod(tmp, mode)
        os.replace(tmp, self.path)


@contextlib.contextmanager
def locked(root):
    root = Path(root).resolve()
    git_dir = Path(root, git(root, "rev-parse", "--git-common-dir").stdout.strip()).resolve()
    if Path(root, git(root, "rev-parse", "--git-dir").stdout.strip()).resolve() != git_dir:
        fail("bootstrap writes require the primary checkout")
    with open(git_dir / "axiom-tasks.lock", "a+b") as handle:
        if os.name == "nt":
            handle.seek(0, os.SEEK_END)
            if handle.tell() == 0:
                handle.write(b"0")
                handle.flush()
            handle.seek(0)
        try:
            if os.name == "nt":
                msvcrt.locking(handle.fileno(), msvcrt.LK_NBLCK, 1)
            else:
                fcntl.flock(handle, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except OSError:
            fail("another tasks.py write holds the lock or locking failed")
        try:
            yield
        finally:
            if os.name == "nt":
                handle.seek(0)
                msvcrt.locking(handle.fileno(), msvcrt.LK_UNLCK, 1)
            else:
                fcntl.flock(handle, fcntl.LOCK_UN)


def legacy_done(task):
    """DONE under protocol v1, before execution modes existed."""
    return task["status"] == "DONE" and "execution_mode" not in task


def covered(task, results):
    ids = {e.get("acceptance_id") for e in task["evidence"] if e.get("result") in results and e.get("head_sha") == task.get("head_sha")}
    return [ac["id"] for ac in task["acceptance_criteria"] if ac["id"] not in ids]


def validate(b):
    d, errors = b.data, []
    err = errors.append
    tasks = d["tasks"]
    if len(b.tasks) != len(tasks):
        err("duplicate task ids")
    spec = (b.root / d["requirements_source"]).read_bytes()
    if hashlib.sha256(spec).hexdigest() != d["requirements_sha256"]:
        err("requirements baseline changed: sha256 mismatch (coordinator must review and resync)")
    spec_text = spec.decode("utf-8")
    counts = {m["id"]: m["task_count"] for m in d["milestones"]}
    for milestone, count in counts.items():
        actual = sum(t["milestone"] == milestone for t in tasks)
        if actual != count:
            err(f"{milestone}: {actual} tasks, expected {count}")
    gates = b.policy["gates"]
    blocks = {}
    for t in tasks:
        tid, status, mode = t["id"], t["status"], t.get("execution_mode")
        if status not in d["allowed_statuses"]:
            err(f"{tid}: invalid status {status}")
        if f'<a id="{tid.lower()}"></a>' not in spec_text:
            err(f"{tid}: no specification anchor")
        for dep in t["dependencies"]:
            if dep not in b.tasks:
                err(f"{tid}: unknown dependency {dep}")
        if t["milestone"] not in d["authorized_milestones"] and status != "TODO":
            err(f"{tid}: milestone {t['milestone']} is not authorized")
        if not legacy_done(t):
            if mode not in MODES:
                err(f"{tid}: execution_mode must be one of {MODES}")
            if not t.get("mode_rationale"):
                err(f"{tid}: missing mode_rationale")
            block = t.get("review_block")
            if (mode == "FAST") != (block is None):
                err(f"{tid}: FAST tasks have no review_block, STANDARD/DEEP tasks need one")
            if block:
                blocks.setdefault(block, []).append(t)
        if status == "TODO" and t["claim_id"] is not None:
            err(f"{tid}: TODO with a live claim")
        if status in ACTIVE or status == "DONE":
            needed = ("owner", "claim_id", "base_sha", "claimed_at") + (("head_sha",) if status != "IN_PROGRESS" else ())
            missing = [k for k in needed if not t.get(k)]
            if missing:
                err(f"{tid}: {status} without {', '.join(missing)}")
        if (status == "BLOCKED") != bool(t.get("blocker")):
            err(f"{tid}: blocker must be set exactly when BLOCKED")
        if status in ACTIVE:
            for dep in t["dependencies"]:
                other = b.tasks.get(dep, {})
                # claim requires REVIEW; rework may later move the dependency back to IN_PROGRESS
                if other.get("status") != "DONE" and not (
                        other.get("status") in ACTIVE and t.get("review_block")
                        and other.get("review_block") == t.get("review_block")):
                    err(f"{tid}: dependency {dep} is neither DONE nor active in the same review block")
        if (t.get("review") or {}).get("result") == "APPROVED" and status == "REVIEW" and any(
                b.tasks.get(d, {}).get("status") == "IN_PROGRESS" for d in t["dependencies"]):
            err(f"{tid}: approval predates rework of a dependency; re-review required")
        if status == "REVIEW" and covered(t, ("PASS", "FAIL", "NOT_RUN")):
            err(f"{tid}: REVIEW without evidence for {covered(t, ('PASS', 'FAIL', 'NOT_RUN'))}")
        if status == "DONE":
            if not t.get("integrated_sha"):
                err(f"{tid}: DONE without integrated_sha")
            if covered(t, ("PASS",)):
                err(f"{tid}: DONE without PASS evidence for {covered(t, ('PASS',))}")
            if any(b.tasks.get(dep, {}).get("status") != "DONE" for dep in t["dependencies"]):
                err(f"{tid}: DONE before its dependencies")
            review = t.get("review") or {}
            kind = review.get("type", "deep" if legacy_done(t) else None)
            if review.get("head_sha") != t.get("head_sha"):
                err(f"{tid}: review does not match head_sha")
            if kind == "self":
                if review.get("result") != "SELF_VERIFIED":
                    err(f"{tid}: self review must be SELF_VERIFIED")
            elif review.get("result") != "APPROVED" or review.get("reviewer") in (None, t.get("owner")):
                err(f"{tid}: DONE needs an APPROVED review by someone other than the owner")
            if not legacy_done(t) and kind not in REVIEW_TYPES[mode]:
                err(f"{tid}: review type {kind} not allowed for {mode}")
    for milestone, gate in gates.items():
        t = b.tasks.get(gate)
        if not t or t["milestone"] != milestone:
            err(f"gate {gate} is not a {milestone} task")
        elif not legacy_done(t) and (t.get("execution_mode") != "DEEP" or blocks.get(t.get("review_block")) != [t]):
            err(f"gate {gate} must be DEEP and alone in its review block")
    for name, members in blocks.items():
        if len({m["milestone"] for m in members}) > 1:
            err(f"review block {name} spans milestones")
    open_blocks = {t["review_block"] for t in tasks if t["status"] in ACTIVE and t.get("review_block")}
    if len(open_blocks) > b.policy["max_open_blocks"]:
        err(f"open review blocks {sorted(open_blocks)} exceed max_open_blocks")
    # dependency graph must be acyclic
    pending = {t["id"]: set(t["dependencies"]) & set(b.tasks) for t in tasks}
    while pending:
        free = [k for k, deps in pending.items() if not deps]
        if not free:
            err(f"dependency cycle among {sorted(pending)}")
            break
        for k in free:
            del pending[k]
        for deps in pending.values():
            deps.difference_update(free)
    return errors


def ready(b):
    open_blocks = {t["review_block"] for t in b.data["tasks"] if t["status"] in ACTIVE and t.get("review_block")}
    out = []
    for t in b.data["tasks"]:
        if t["status"] != "TODO" or t["milestone"] not in b.data["authorized_milestones"]:
            continue
        waiting = [b.tasks[d] for d in t["dependencies"] if b.tasks[d]["status"] != "DONE"]
        block = t.get("review_block")
        if waiting and not (block and all(w["status"] == "REVIEW" and w.get("review_block") == block for w in waiting)):
            continue
        if block and block not in open_blocks and len(open_blocks) >= b.policy["max_open_blocks"]:
            continue
        out.append(("provisional" if waiting else "ready", t))
    return sorted(out, key=lambda x: (PRIORITY[x[1]["priority"]], x[1]["milestone"], number(x[1]["id"])))


def section(text, anchor):
    start = text.find(f'<a id="{anchor}"></a>')
    if start < 0:
        return ""
    end = text.find('<a id="', start + 1)
    return text[start:end if end > 0 else None].split("\n", 1)[1].strip()


def task_refs(line):
    refs = set()
    for m in re.finditer(r"AXI-(\d{3})((?:\s*[/–]\s*\d{3})*)", line):
        prev = int(m[1])
        refs.add(prev)
        for sep, n in re.findall(r"([/–])\s*(\d{3})", m[2]):
            refs.update(range(prev + 1, int(n) + 1) if sep == "–" else [int(n)])
            prev = int(n)
    return refs


def mentions(path, tid):
    if not path.exists():
        return []
    return [line.strip()[:200] for line in path.read_text(encoding="utf-8").splitlines()
            if line.startswith("|") and number(tid) in task_refs(line)]


def cmd_validate(b, args):
    errors = validate(b)
    for e in errors:
        print(f"ERROR {e}")
    if not errors:
        print(f"OK rev {b.data['revision']}: {len(b.tasks)} tasks, graph acyclic, requirements sha256 match, policy invariants hold")
    return 1 if errors else 0


def cmd_status(b, args):
    tasks = b.data["tasks"]
    by_status = {s: sum(t["status"] == s for t in tasks) for s in b.data["allowed_statuses"]}
    print(f"rev {b.data['revision']} | " + " ".join(f"{k}={v}" for k, v in by_status.items()))
    print("milestones " + " ".join(
        f"{m['id']}:{sum(t['milestone'] == m['id'] and t['status'] == 'DONE' for t in tasks)}/{m['task_count']}"
        for m in b.data["milestones"]))
    for t in tasks:
        if t["status"] in ACTIVE + ("BLOCKED",):
            print(f"{t['status']:11} {t['id']} {t.get('execution_mode')} block={t.get('review_block')} owner={t['owner']}"
                  + (f" blocker={t['blocker'].get('reason')}" if t.get("blocker") else ""))
    for kind, t in ready(b)[:5]:
        print(f"{kind:11} {t['id']} {t['execution_mode']} block={t['review_block']} {t['title']}")
    return 0


def cmd_ready(b, args):
    for kind, t in ready(b):
        print(f"{kind:11} {t['id']} {t['milestone']} {t['priority']} {t['execution_mode']} block={t['review_block']} {t['title']}")
    return 0


def cmd_brief(b, args):
    key = args.id
    if key in b.tasks:
        t = b.tasks[key]
        spec = (b.root / b.data["requirements_source"]).read_text(encoding="utf-8")
        print(f"{t['id']} [{t['milestone']} {t['priority']}] {t['title']} | {t['status']} | "
              f"{t.get('execution_mode')} block={t.get('review_block')}")
        print(f"mode: {t.get('mode_rationale')}")
        print("deps: " + (", ".join(f"{d}={b.tasks[d]['status']}" for d in t["dependencies"]) or "none"))
        print("spec:\n" + section(spec, t["id"].lower()))
        for label, rel in (("decision", "docs/DECISIONS.md"), ("compat", "docs/COMPATIBILITY-MATRIX.md")):
            for line in mentions(b.root / rel, t["id"]):
                print(f"{label}: {line}")
        return 0
    members = [t for t in b.data["tasks"] if t.get("review_block") == key]
    if not members:
        fail(f"{key} is neither a task nor a review block")
    bases = [t["base_sha"] for t in members if t.get("base_sha")]
    heads = [t["head_sha"] for t in members if t.get("head_sha")]
    print(f"block {key}: " + ", ".join(f"{t['id']}={t['status']}/{t['execution_mode']}" for t in members))
    if bases and heads:
        print(f"range: {bases[0]}..{heads[-1]}")
    for t in members:
        print(f"- {t['id']} {t['title']} head={t.get('head_sha')} owner={t.get('owner')}")
        for ac in t["acceptance_criteria"]:
            print(f"  {ac['id']}: {ac['description']}")
        for e in t["evidence"]:
            print(f"  evidence {e.get('acceptance_id', '-')} {e['result']} {e['artifact']}")
    return 0


def reset(t, reason):
    t.setdefault("previous_attempts", []).append({
        "attempt": t["attempt"], "claim_id": t["claim_id"], "status": t["status"], "head_sha": t["head_sha"],
        "review": t["review"], "evidence": t["evidence"], "reason": reason, "at": now()})
    for key in CLAIM_FIELDS:
        t[key] = None
    t["evidence"] = []
    t["status"] = "TODO"
    t["updated_at"] = now()


def write(args, action):
    with locked(args.root):
        b = Backlog(args.root)
        if args.expect_revision is not None and args.expect_revision != b.data["revision"]:
            fail(f"revision is {b.data['revision']}, expected {args.expect_revision}")
        errors = validate(b)
        if errors:
            fail("invalid state before write: " + "; ".join(errors))
        message = action(b, args)
        b.save()
    print(f"{message} (rev {b.data['revision']})")
    return 0


def invalidate_dependents(b, task):
    """Same-block dependents were built on a version now rejected or replaced: their reviews no longer hold."""
    hit, frontier = [], [task["id"]]
    while frontier:
        current = frontier.pop()
        for o in b.data["tasks"]:
            if current in o["dependencies"] and o.get("review_block") == task.get("review_block") \
                    and o["status"] in ACTIVE and o["id"] not in hit:
                hit.append(o["id"])
                frontier.append(o["id"])
                if o.get("review"):
                    o["review"] = None
                    o["updated_at"] = now()
    return hit


def do_claim(b, args):
    t = b.task(args.id)
    candidates = {r[1]["id"]: r[0] for r in ready(b)}
    if t["id"] not in candidates:
        fail(f"{t['id']} is not ready (status {t['status']}; see `tasks.py ready`)")
    stamp = now()
    t.update(status="IN_PROGRESS", owner=args.owner, claim_id=str(uuid.uuid4()), attempt=t["attempt"] + 1,
             branch=args.branch or git(args.root, "branch", "--show-current").stdout.strip() or None,
             worktree=args.worktree, base_sha=resolve(args.root, "HEAD"), claimed_at=stamp, updated_at=stamp)
    return f"claimed {t['id']} ({candidates[t['id']]}) claim={t['claim_id']} base={t['base_sha'][:12]}"


def do_submit(b, args):
    t = b.task(args.id)
    if t["status"] != "IN_PROGRESS":
        fail(f"{t['id']} is {t['status']}, expected IN_PROGRESS")
    head = resolve(args.root, args.head)
    if not is_ancestor(args.root, t["base_sha"], head):
        fail(f"head {head[:12]} does not descend from base {t['base_sha'][:12]}")
    acs = {ac["id"] for ac in t["acceptance_criteria"]}
    t["evidence"] = []
    for ac, artifact, result in args.evidence or []:
        if ac not in acs or result not in ("PASS", "FAIL", "NOT_RUN"):
            fail(f"bad evidence {ac} {result}")
        root = Path(args.root).resolve()
        path = (root / artifact).resolve()
        if Path(artifact).is_absolute() or not path.is_relative_to(root) or not path.is_file():
            fail(f"invalid evidence artifact {artifact}")
        if git(root, "cat-file", "-e", f"{head}:{path.relative_to(root).as_posix()}", check=False).returncode:
            fail(f"evidence artifact {artifact} not committed at submitted head")
        t["evidence"].append({"acceptance_id": ac, "artifact": artifact, "result": result, "head_sha": head})
    t.update(status="REVIEW", head_sha=head, review=None, updated_at=now())
    hit = invalidate_dependents(b, t)
    return f"submitted {t['id']} head={head[:12]}" + (f"; re-review needed for {hit}" if hit else "")


def do_review(b, args):
    for tid in args.ids:
        t = b.task(tid)
        if t["status"] != "REVIEW":
            fail(f"{tid} is {t['status']}, expected REVIEW")
        if args.reviewer == t["owner"]:
            fail(f"{tid}: the owner cannot review their own task")
        kind = args.type or ("deep" if t["execution_mode"] == "DEEP" else "block")
        if kind not in REVIEW_TYPES[t["execution_mode"]]:
            fail(f"{tid}: review type {kind} not allowed for {t['execution_mode']}")
        if args.head and resolve(args.root, args.head) != t["head_sha"]:
            fail(f"{tid}: reviewed head differs from submitted head {t['head_sha'][:12]}; resubmit first")
        t["review"] = {"type": kind, "block": t["review_block"], "reviewer": args.reviewer, "result": args.result,
                       "head_sha": t["head_sha"], "summary": args.summary, "reviewed_at": now()}
        t["updated_at"] = now()
    hit = []
    if args.result == "CHANGES_REQUESTED":
        for tid in args.ids:
            b.tasks[tid]["status"] = "IN_PROGRESS"
            hit += invalidate_dependents(b, b.tasks[tid])
    hit = sorted(set(hit) - set(args.ids))
    return f"review {args.result} recorded for {', '.join(args.ids)}" + (
        f"; reviews cleared for dependents {hit}: re-evaluate after rework" if hit else "")


def do_done(b, args):
    if git(args.root, "branch", "--show-current").stdout.strip() != b.policy["integration_branch"]:
        fail("done requires integration branch")
    integrated = resolve(args.root, args.integrated)
    if not is_ancestor(args.root, integrated, "HEAD"):
        fail(f"integrated {integrated[:12]} is not on the current branch")
    for tid in sorted(args.ids, key=number):  # backlog numbering follows dependency order
        t = b.task(tid)
        if t["status"] != "REVIEW":
            fail(f"{tid} is {t['status']}, expected REVIEW")
        if not is_ancestor(args.root, t["head_sha"], integrated):
            fail(f"{tid}: head {t['head_sha'][:12]} is not integrated in {integrated[:12]}")
        open_deps = [d for d in t["dependencies"] if b.tasks[d]["status"] != "DONE"]
        if open_deps:
            fail(f"{tid}: dependencies not DONE: {open_deps}")
        if covered(t, ("PASS",)):
            fail(f"{tid}: no PASS evidence for {covered(t, ('PASS',))}")
        if t["id"] in b.policy["gates"].values():
            busy = [o["id"] for o in b.data["tasks"]
                    if o["milestone"] == t["milestone"] and o["id"] != tid and o["status"] != "DONE"]
            if busy:
                fail(f"{tid}: gate cannot close while {busy} are unfinished")
        review = t.get("review")
        if review is None and t["execution_mode"] == "FAST":
            t["review"] = {"type": "self", "block": None, "reviewer": t["owner"], "result": "SELF_VERIFIED",
                           "head_sha": t["head_sha"], "summary": args.summary or "scripted checks passed",
                           "reviewed_at": now()}
        elif not review or review["result"] != "APPROVED" or review["head_sha"] != t["head_sha"]:
            fail(f"{tid}: mandatory review pending or not approved for head {t['head_sha'][:12]}")
        t.update(status="DONE", integrated_sha=integrated, updated_at=now())
    return f"DONE {', '.join(args.ids)} at {integrated[:12]}"


def do_block(b, args):
    t = b.task(args.id)
    if t["status"] not in ACTIVE:
        fail(f"{t['id']} is {t['status']}; only IN_PROGRESS or REVIEW can be blocked")
    t.update(status="BLOCKED", updated_at=now(), blocker={
        "reason": args.reason, "owner": args.owner or t["owner"], "unblock_condition": args.unblock,
        "continue_with": args.continue_with, "since": now()})
    return f"blocked {t['id']}"


def make_reset(expected):
    def action(b, args):
        t = b.task(args.id)
        if t["status"] != expected:
            fail(f"{t['id']} is {t['status']}, expected {expected}")
        dependents = [o["id"] for o in b.data["tasks"]
                      if t["id"] in o["dependencies"] and o["status"] not in ("TODO", "BLOCKED")]
        if dependents:
            fail(f"{t['id']}: block, release or reopen dependents first: {dependents}")
        reset(t, args.reason)
        return f"{t['id']} returned to TODO"
    return action


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("--root", default=str(Path(__file__).resolve().parent.parent))
    p.add_argument("--expect-revision", type=int, help="compare-and-set guard for writes")
    sub = p.add_subparsers(dest="cmd", required=True)
    for name in ("validate", "status", "ready"):
        sub.add_parser(name)
    sub.add_parser("brief").add_argument("id", help="task ID or review block")
    s = sub.add_parser("claim")
    s.add_argument("id")
    s.add_argument("--owner", required=True)
    s.add_argument("--branch")
    s.add_argument("--worktree", help="only when a separate worktree is really used")
    s = sub.add_parser("submit")
    s.add_argument("id")
    s.add_argument("--head", default="HEAD")
    s.add_argument("--evidence", nargs=3, action="append", metavar=("AC_ID", "ARTIFACT", "PASS|FAIL|NOT_RUN"))
    s = sub.add_parser("review")
    s.add_argument("ids", nargs="+")
    s.add_argument("--reviewer", required=True)
    s.add_argument("--result", required=True, choices=("APPROVED", "CHANGES_REQUESTED"))
    s.add_argument("--summary", required=True)
    s.add_argument("--type", choices=("block", "deep"))
    s.add_argument("--head", help="single-task reviews: reviewed commit, must equal the submitted head")
    s = sub.add_parser("done")
    s.add_argument("ids", nargs="+")
    s.add_argument("--integrated", default="HEAD")
    s.add_argument("--summary", help="FAST self-verification summary")
    s = sub.add_parser("block")
    s.add_argument("id")
    s.add_argument("--reason", required=True)
    s.add_argument("--unblock", required=True, help="unblock condition")
    s.add_argument("--owner")
    s.add_argument("--continue-with", help="independent work that can proceed")
    for name in ("unblock", "release", "reopen"):
        s = sub.add_parser(name)
        s.add_argument("id")
        s.add_argument("--reason", required=True)
    args = p.parse_args(argv)
    if args.cmd == "review" and args.head and len(args.ids) > 1:
        fail("--head applies to single-task reviews")
    readers = {"validate": cmd_validate, "status": cmd_status, "ready": cmd_ready, "brief": cmd_brief}
    if args.cmd in readers:
        return readers[args.cmd](Backlog(args.root), args)
    writers = {"claim": do_claim, "submit": do_submit, "review": do_review, "done": do_done, "block": do_block,
               "unblock": make_reset("BLOCKED"), "release": make_reset("IN_PROGRESS"), "reopen": make_reset("DONE")}
    return write(args, writers[args.cmd])


if __name__ == "__main__":
    sys.exit(main())
