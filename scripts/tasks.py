#!/usr/bin/env python3
"""Deterministic backlog tool for tasks.json (Python standard library only).

Commands: validate, status, ready, brief, claim, submit, review, done, block,
unblock, release, reopen; with --micro also new and approve (single-request
work in .axiom/). Rules: docs/DEVELOPMENT-PROTOCOL.md. Every write needs
--expect-revision (submit, block and release also --claim), takes an exclusive
lock, re-validates the whole file, increments `revision` and replaces
tasks.json atomically. A lock, revision or claim that is no longer current
exits 3 (CONFLICT): re-read status and re-evaluate; nothing is retried here.
Nothing here commits, merges or pushes.
"""
import argparse
import contextlib
import errno
import os
if os.name == "nt":
    import msvcrt
else:
    import fcntl
import hashlib
import json
import re
import shutil
import stat
import subprocess
import sys
import tempfile
import time
import uuid
from datetime import datetime, timezone
from pathlib import Path

MODES = ("FAST", "STANDARD", "DEEP")
REVIEW_TYPES = {"FAST": ("self", "block", "deep"), "STANDARD": ("block", "deep"), "DEEP": ("deep",)}
ACTIVE = ("IN_PROGRESS", "REVIEW")
PRIORITY = {"P0": 0, "P1": 1, "P2": 2}
CLAIM_FIELDS = ("owner", "claim_id", "branch", "worktree", "base_sha", "head_sha",
                "integrated_sha", "claimed_at", "review", "blocker")
MICRO_REQUEST = ".axiom/request.md"
# fields whose change after `approve` means a new plan, so a new approval
PLAN_FIELDS = ("id", "milestone", "title", "priority", "dependencies", "specification", "deliverable",
               "acceptance_criteria", "execution_mode", "mode_rationale", "review_block")
OWNER_COMMANDS = ("submit", "block", "release")  # need --claim: only the live claim may change its task
# lock already held: EAGAIN/EWOULDBLOCK (POSIX), EACCES/EDEADLOCK (Windows msvcrt, untested: AXI-024)
LOCK_BUSY = {errno.EAGAIN, errno.EWOULDBLOCK, errno.EACCES, getattr(errno, "EDEADLOCK", errno.EDEADLK)}
MICRO_GITIGNORE = """# Axiom Micro: current work is local operational data, not history (D009).
# This file ignores itself too; `git add -f .axiom/.gitignore` to version it.
.gitignore
request.md
tasks.json
events.jsonl
evidence/
.tasks.*.tmp
"""
MICRO_REQUEST_MD = """# Micro request

Paste the original request verbatim (issue key, link, text). Then add one section per microtask,
each starting with its HTML anchor and its acceptance criteria. See docs/DEVELOPMENT-PROTOCOL.md (Micro mode).
"""


def now():
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def number(task_id):
    return int(task_id.split("-")[1])


def fail(message):
    raise SystemExit(f"ERROR {message}")


def conflict(message, micro=False):
    """State moved under the caller (CLI contract exit 3). Never retried here with the new revision: the caller
    re-reads status and decides again whether the operation still applies, so no concurrent change is overwritten."""
    status = "tasks.py --micro status" if micro else "tasks.py status"
    print(f"CONFLICT {message}: re-read `{status}`, re-evaluate the operation on the new state, then retry",
          file=sys.stderr)
    raise SystemExit(3)


def git(root, *args, check=True):
    # as os.fsdecode: names of branches and paths go back to Git unchanged, and no content makes it fail
    result = subprocess.run(["git", "-C", str(root), *args], capture_output=True,
                            encoding=sys.getfilesystemencoding(), errors="surrogateescape")
    if check and result.returncode:
        fail(f"git {' '.join(args)}: {result.stderr.strip()}")
    return result


def is_ancestor(root, older, newer):
    return git(root, "merge-base", "--is-ancestor", older, newer, check=False).returncode == 0


def resolve(root, rev):
    return git(root, "rev-parse", "--verify", f"{rev}^{{commit}}").stdout.strip()


def micro_dir(root):
    path = Path(root) / ".axiom"
    if path.is_symlink():
        fail(".axiom must be a real directory, not a symlink")
    return path


def replace_file(path, text, mode=0o644):
    """Atomic: a temporary file in the same folder renamed over path, never written through a symlink at path."""
    fd, tmp = tempfile.mkstemp(dir=path.parent, prefix=".tasks.", suffix=".tmp")
    with os.fdopen(fd, "w", encoding="utf-8") as handle:
        handle.write(text)
    os.chmod(tmp, mode)
    os.replace(tmp, path)


def dump(path, data, mode=0o644):
    replace_file(path, json.dumps(data, indent=2, ensure_ascii=False) + "\n", mode)


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


class Backlog:
    def __init__(self, root, micro=False):
        self.root = Path(root)
        self.micro = micro
        self.path = (micro_dir(root) if micro else self.root) / "tasks.json"
        if micro and not self.path.is_file():
            fail("no Micro work in .axiom/: start one with `tasks.py --micro new`")
        self.data = json.loads(self.path.read_text(encoding="utf-8"))
        if micro and self.data["requirements_source"] != MICRO_REQUEST:
            fail(f"Micro requirements_source must be {MICRO_REQUEST}")
        self.tasks = {t["id"]: t for t in self.data["tasks"]}
        self.policy = self.data["execution_policy"]

    def task(self, task_id):
        if task_id not in self.tasks:
            fail(f"unknown task {task_id}")
        return self.tasks[task_id]

    def save(self, event=None):
        errors = validate(self)
        if errors:
            fail("refusing to write an invalid state:\n  " + "\n  ".join(errors))
        self.data["revision"] += 1
        if event:  # before tasks.json, so events.jsonl never lags behind it (FM4)
            log_event(self.root, self.data["revision"], *event)
        dump(self.path, self.data, self.path.stat().st_mode & 0o777)


def fingerprint(b):
    """Approval fingerprint of a Micro plan: request text plus every plan field, not the live state."""
    d = b.data
    plan = {"policy": d["execution_policy"], "milestones": d["milestones"],
            "tasks": [{k: t.get(k) for k in PLAN_FIELDS} for t in d["tasks"]]}
    h = hashlib.sha256((b.root / d["requirements_source"]).read_bytes())
    h.update(json.dumps(plan, sort_keys=True, ensure_ascii=False).encode("utf-8"))
    return h.hexdigest()


def micro_state(d):
    tasks = d["tasks"]
    done = sum(t["status"] == "DONE" for t in tasks)
    if tasks and done == len(tasks):
        return "completed"
    return ("approved" if d["authorized_milestones"] else "draft") + f" {done}/{len(tasks)} DONE"


def local_evidence(root, artifact):
    """Micro evidence file allowed uncommitted: lexically and really inside .axiom/evidence/, else None."""
    root = Path(root).resolve()
    base = root / ".axiom" / "evidence"
    if not Path(os.path.normpath(root / artifact)).is_relative_to(base):
        return None
    real = (root / artifact).resolve()
    if base.resolve() != base or not real.is_relative_to(base) or not real.is_file():
        fail(f"evidence {artifact} is missing or escapes .axiom/evidence/")
    return real


def check_evidence(root, t):
    for e in t["evidence"]:
        path = "sha256" in e and local_evidence(root, e["artifact"])
        if "sha256" in e and (not path or digest(path) != e["sha256"]):
            fail(f"{t['id']}: evidence {e['artifact']} changed since submit (sha256 mismatch)")


@contextlib.contextmanager
def locked(root, micro=False):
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
        except OSError as error:
            if error.errno in LOCK_BUSY:
                conflict("another tasks.py write holds the lock", micro)
            fail(f"locking failed: {error}")
        try:
            yield
        finally:
            if os.name == "nt":
                handle.seek(0)
                msvcrt.locking(handle.fileno(), msvcrt.LK_UNLCK, 1)
            else:
                fcntl.flock(handle, fcntl.LOCK_UN)


def governed(d):
    """Fields only the Go CLI enforces (skill lock, typed evidence, findings, due retrospectives, runs, who decides): this tool must not write around them.
    It runs before validation, also on hand-written drafts: a missing or null key is not an error here."""
    def rows(x, key):
        return [r for r in x.get(key) or [] if isinstance(r, dict)]
    policy = d["execution_policy"] or {}
    found = ["execution_policy.skills"] if "skills" in policy else []
    for key in ("due", "reopened"):
        if (policy.get("retrospective") or {}).get(key):
            found.append(f"execution_policy.retrospective.{key}")
    if any(r.get("changes") for r in rows(policy.get("retrospective") or {}, "recorded")):
        found.append("execution_policy.retrospective.recorded.changes")
    found += [key for key in ("process", "authorized_people") if key in d]
    for t in rows(d, "tasks"):
        found += [f"{ac.get('id')}.evidence_type" for ac in rows(t, "acceptance_criteria") if "evidence_type" in ac]
        for x in [t, *rows(t, "previous_attempts")]:
            found += [f"{t['id']}.skills"] if "skills" in x else []
            found += [f"{t['id']}.evidence.type" for e in rows(x, "evidence") if "type" in e]
            found += [f"{t['id']}.review.findings"] if "findings" in (x.get("review") or {}) else []
    return found


def refuse_governed(d):
    found = governed(d)
    if found:
        fail(f"this tracker uses {found[0]}, which only the `axiom` CLI enforces: write with `axiom`, not with tasks.py")


def legacy_done(task):
    """DONE under protocol v1, before execution modes existed."""
    return task["status"] == "DONE" and "execution_mode" not in task


def covered(task, results):
    ids = {e.get("acceptance_id") for e in task["evidence"] if e.get("result") in results and e.get("head_sha") == task.get("head_sha")}
    return [ac["id"] for ac in task["acceptance_criteria"] if ac["id"] not in ids]


def validate(b, baseline=True):
    d, errors = b.data, []
    err = errors.append
    tasks = d["tasks"]
    if len(b.tasks) != len(tasks):
        err("duplicate task ids")
    spec = (b.root / d["requirements_source"]).read_bytes()
    if b.micro:  # a draft has no baseline yet; an approved plan must match its approval fingerprint
        if baseline and d["authorized_milestones"] and fingerprint(b) != d["requirements_sha256"]:
            err(f"Micro request or plan changed since approval (new fingerprint {fingerprint(b)[:12]}): "
                "get user approval again, then `--micro approve`")
    elif hashlib.sha256(spec).hexdigest() != d["requirements_sha256"]:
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
        baseline = "approval fingerprint not set (draft)" if b.micro and not b.data["authorized_milestones"] else \
            "requirements sha256 match"
        print(f"OK rev {b.data['revision']}: {len(b.tasks)} tasks, graph acyclic, {baseline}, policy invariants hold"
              + (f" | micro {micro_state(b.data)} fingerprint {fingerprint(b)[:12]}" if b.micro else ""))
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
                  + (f" blocker={t['blocker'].get('reason')}" if t.get("blocker") else "")
                  + f" claim={t['claim_id']}")
    for kind, t in ready(b)[:5]:
        print(f"{kind:11} {t['id']} {t['execution_mode']} block={t['review_block']} {t['title']}")
    if b.micro:
        print(f"micro {micro_state(b.data)}")
    elif (b.root / ".axiom" / "tasks.json").exists():  # recovery hint: Micro work in progress
        try:
            m = Backlog(b.root, micro=True)
            print(f"micro {micro_state(m.data)} rev {m.data['revision']} (see `tasks.py --micro status`)")
        except (SystemExit, Exception):  # a broken Micro file must never break Macro status
            print("micro unreadable .axiom/tasks.json (see `tasks.py --micro status`)")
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


def log_event(root, revision, command, message):
    """Recorded before tasks.json is replaced: an event bounds revisions (FM1), it does not prove the write
    happened; tasks.json is authoritative. Rewritten atomically, refused if events.jsonl is not a regular file."""
    folder = micro_dir(root)
    lines = [line.decode("utf-8", "replace") for line in (micro_read(folder, "events.jsonl") or b"").splitlines()]
    lines.append(json.dumps({"at": now(), "revision": revision, "command": command, "message": message},
                            ensure_ascii=False))
    replace_file(folder / "events.jsonl", "\n".join(lines) + "\n")


def write(args, action):
    status = "tasks.py --micro status" if args.micro else "tasks.py status"
    with locked(args.root, args.micro):
        b = Backlog(args.root, args.micro)
        # agents may run concurrently, be resumed or outlive a reset: every write is compare-and-set
        if args.expect_revision is None:
            fail(f"writes require --expect-revision (current revision: `{status}`)")
        if args.expect_revision != b.data["revision"]:
            conflict(f"revision is {b.data['revision']}, expected {args.expect_revision}", args.micro)
        tid = getattr(args, "id", None)
        if args.claim is not None and not tid:
            fail(f"--claim applies to single-task commands, not {args.cmd}")
        # no exemption for claims written by older trackers: their claim_id is shown by `status`
        if tid and (args.claim is not None or args.cmd in OWNER_COMMANDS):
            if args.claim is None or args.claim != b.task(tid).get("claim_id"):
                conflict(f"{tid}: --claim does not match the live claim (stale or missing; `{status}` shows it)",
                         args.micro)
        refuse_governed(b.data)
        errors = validate(b, baseline=args.cmd != "approve")
        if errors:
            fail("invalid state before write: " + "; ".join(errors))
        message = action(b, args)
        b.save((args.cmd, message) if b.micro else None)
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
    work = b.policy["integration_branch"]
    current = git(args.root, "branch", "--show-current").stdout.strip()
    branch = args.branch or current or None
    if b.micro:
        # a commit shared with a foreign branch proves nothing: the work's branches are named
        for name in {current, branch}:
            if name != work and not (name or "").startswith(f"micro/{work}/"):
                fail(f"branch {name!r} does not belong to the Micro work: claim on {work!r} "
                     f"or on a secondary branch micro/{work}/<name> created from it")
        if not is_ancestor(args.root, f"refs/heads/{work}", "HEAD"):
            fail(f"HEAD does not start from the Micro work's branch {work!r}: check it out or merge it first")
    stamp = now()
    t.update(status="IN_PROGRESS", owner=args.owner, claim_id=str(uuid.uuid4()), attempt=t["attempt"] + 1,
             branch=branch,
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
        entry = {"acceptance_id": ac, "artifact": artifact, "result": result, "head_sha": head}
        local = b.micro and local_evidence(root, artifact)
        if local:  # uncommitted Micro evidence: integrity rests on this hash, checked at review and done
            entry["sha256"] = digest(local)
        elif git(root, "cat-file", "-e", f"{head}:{path.relative_to(root).as_posix()}", check=False).returncode:
            fail(f"evidence artifact {artifact} not committed at submitted head")
        t["evidence"].append(entry)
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
        if args.result == "APPROVED":
            check_evidence(args.root, t)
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
        fail("done requires the Micro work's branch" if b.micro else "done requires integration branch")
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
        check_evidence(args.root, t)
        if b.micro and t["id"] in b.policy["gates"].values():
            stale = [o["id"] for o in b.data["tasks"] if o["milestone"] == t["milestone"] and o["id"] != tid
                     and o.get("integrated_sha") and not is_ancestor(args.root, o["integrated_sha"], t["head_sha"])]
            if stale:
                fail(f"{tid}: validated head {t['head_sha'][:12]} does not contain {stale}; resubmit the gate")
        if t["id"] in b.policy["gates"].values():
            if "retrospective" in b.policy and not b.micro:
                fail(f"{tid}: closing this gate starts a retrospective: close it with `axiom done`, not with tasks.py")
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


def ancestors(b, tid):
    seen, stack = set(), list(b.tasks[tid]["dependencies"])
    while stack:
        dep = stack.pop()
        if dep not in seen and dep in b.tasks:
            seen.add(dep)
            stack.extend(b.tasks[dep]["dependencies"])
    return seen


def macro_hold(root):
    """Why the Macro backlog lets no new plan start; a tasks.json that is absent or of something else holds nothing."""
    try:
        d = json.loads((Path(root) / "tasks.json").read_text(encoding="utf-8"))
        retro = d["execution_policy"]["retrospective"]
        if retro.get("due"):
            return f"the retrospective of milestone {retro['due'][0]} is due"
        if retro.get("reopened"):
            return f"the gate of milestone {retro['reopened'][0]} was reopened before its retrospective was concluded"
        decided = {(x["milestone"], x["plan_sha256"], x["change"]) for x in (d.get("process") or {}).get("decisions") or []}
        for r in retro.get("recorded") or []:
            for change in r.get("changes") or []:
                if (r["milestone"], r["sha256"], change["id"]) not in decided:
                    return f"the retrospective of milestone {r['milestone']} proposes {change['id']}, which has no decision yet"
    except (OSError, ValueError, LookupError, TypeError, AttributeError):
        pass
    return None


def macro_people(root, branch):
    """Whether the Macro backlog says who decides, or has agents and runs: then only `axiom` checks who approves.
    Keys in the text, not JSON, and the work's branch too: a damaged, missing or older tasks.json does not hide it."""
    path = Path(root) / "tasks.json"
    texts = [path.read_text(encoding="utf-8", errors="replace") if path.is_file() else "",
             git(root, "show", f"refs/heads/{branch}:./tasks.json", check=False).stdout or ""]
    return any('"execution_policy"' in x and re.search(r'"(authorized_people|process)"\s*:', x) for x in texts)


def do_approve(b, args):
    d = b.data
    if macro_people(args.root, b.policy.get("integration_branch")):
        fail("the Macro backlog says who decides, which only the `axiom` CLI enforces: approve with `axiom --micro approve`")
    if not d["tasks"] or any(m["id"] not in b.policy["gates"] for m in d["milestones"]):
        fail("approve needs microtasks and, per milestone, a DEEP gate validating the result against the request")
    for m in d["milestones"]:
        gate = b.policy["gates"][m["id"]]
        if gate not in b.tasks:
            fail(f"gate {gate} is not a microtask")
        # the final validation must review a head that already contains every other microtask
        missing = sorted({t["id"] for t in d["tasks"] if t["milestone"] == m["id"]} - {gate} - ancestors(b, gate))
        if missing:
            fail(f"gate {gate} must depend (directly or transitively) on every other microtask: missing {missing}")
    if len(args.fingerprint) < 12 or not fingerprint(b).startswith(args.fingerprint):
        fail("the plan on disk differs from the one the user approved (fingerprint mismatch; "
             "give at least the 12 characters printed by `--micro validate`)")
    held = macro_hold(args.root)
    running = d["authorized_milestones"] and any(t["status"] != "TODO" or t["attempt"] or t.get("previous_attempts") for t in d["tasks"])
    if held and not running:  # a running plan may be approved again; another one in place of a plan never started is new
        fail(f"no new plan starts now: {held}")
    d["authorized_milestones"] = [m["id"] for m in d["milestones"]]
    d["requirements_sha256"] = fingerprint(b)
    return f"plan approved by {args.by}: {args.summary} (fingerprint {d['requirements_sha256'][:12]})"


def micro_skeleton(root, branch, revision):
    """In Micro, execution_policy.integration_branch is the work's own branch, recorded at `new` and
    covered by the approval fingerprint; it is not the Macro integration branch."""
    return {
        "schema_version": 2, "project": f"{root.name} (micro)", "revision": revision,
        "requirements_source": MICRO_REQUEST, "requirements_sha256": "", "state_owner": "coordinator",
        "allowed_statuses": ["TODO", "IN_PROGRESS", "REVIEW", "BLOCKED", "DONE"],
        "authorized_milestones": [], "post_release_milestones": [],
        "execution_policy": {
            "initial_task": None, "priority_order": ["P0", "P1", "P2"], "dependency_required_status": "DONE",
            "review_policy": {"DEEP": "independent deep", "FAST": "self + gate", "STANDARD": "independent block"},
            "release_approval_required": True, "release_task": None, "protocol": "docs/DEVELOPMENT-PROTOCOL.md",
            "protocol_version": 2, "default_agent_topology": "single coordinator; fresh reviewer when required",
            "provisional_start": "same review block only", "max_open_blocks": 1, "gates": {},
            "integration_branch": branch},
        "milestones": [{"id": "MICRO", "task_count": 0}],
        "tasks": [],
    }


def micro_read(folder, name):
    """Bytes of a file of the previous work, None if absent. Access errors stop `new`: a work it
    cannot read may be live, so it is never reset, not even with --cancel (FM2)."""
    path = folder / name
    try:
        if not stat.S_ISREG(path.lstat().st_mode):
            fail(f".axiom/{name} is not a regular file: inspect it, remove it and retry")
        return path.read_bytes()
    except FileNotFoundError:
        return None
    except OSError as error:
        fail(f"cannot read .axiom/{name} ({error}): fix access and retry; `new` never resets what it cannot read")


def previous_revision(raw, events):
    """Highest revision the previous work recorded, so revisions never repeat across works (FM1).
    tasks.json bounds every event; without its revision an unparseable event leaves no safe bound."""
    def revision_of(doc):
        try:
            rev = json.loads(doc)["revision"]
        except (TypeError, ValueError, KeyError):
            return None
        return rev if type(rev) is int else None
    known = None if raw is None else revision_of(raw)
    revisions = [known or 0]
    for index, line in enumerate((events or b"").splitlines(), 1):
        rev = revision_of(line) if line.strip() else 0
        if rev is None and known is None:
            fail(f"cannot establish the previous revision: .axiom/tasks.json has none and .axiom/events.jsonl "
                 f"line {index} is malformed; fix or remove that line and retry")
        revisions.append(rev or 0)
    return max(revisions)


def micro_new(args):
    """Start the next Micro work. tasks.json is replaced last, so an interrupted reset is finished by rerunning it."""
    root = Path(args.root).resolve()
    folder = micro_dir(root)
    folder.mkdir(exist_ok=True)
    with locked(root, micro=True):
        raw, events = micro_read(folder, "tasks.json"), micro_read(folder, "events.jsonl")
        revision, previous = 0, "none"
        if raw is not None:
            try:
                old = Backlog(root, micro=True).data
                revision, state = int(old["revision"]), micro_state(old)
                live = [t["id"] for t in old["tasks"] if t["status"] in ACTIVE + ("BLOCKED",)]
            except (SystemExit, ValueError, TypeError, KeyError, AttributeError):  # malformed: only --cancel resets it
                if not args.cancel:
                    fail("unreadable .axiom/tasks.json: fix it or use `--micro new --cancel REASON`")
                revision, state = 0, None
            if state:
                refuse_governed(old)
                if args.expect_revision is None:
                    fail(f"--expect-revision is required (current revision {revision})")
                if args.expect_revision != revision:
                    conflict(f"revision is {revision}, expected {args.expect_revision}", micro=True)
                completed = state == "completed"
                if not completed and not args.cancel:
                    fail(f"Micro work still active ({state}): complete it or use `--micro new --cancel REASON`")
                if live:
                    fail(f"live claims on {live}: release IN_PROGRESS, block then unblock REVIEW, unblock BLOCKED first")
                previous = "completed" if completed else "cancelled"
            else:
                previous = "cancelled"
        floor = previous_revision(raw, events)
        # the work runs on the branch checked out now, whatever the Macro integration branch is
        branch = git(root, "branch", "--show-current").stdout.strip()
        if not branch:
            fail("detached HEAD: check out the branch the Micro work runs on, then rerun `new`")
        evidence = folder / "evidence"
        if evidence.is_symlink() or evidence.is_file():
            evidence.unlink()
        elif evidence.exists():
            shutil.rmtree(evidence)
        evidence.mkdir()
        (folder / "request.md").unlink(missing_ok=True)  # never write through a planted symlink
        (folder / "request.md").write_text(MICRO_REQUEST_MD, encoding="utf-8")
        if (folder / ".gitignore").is_symlink():
            (folder / ".gitignore").unlink()
        if not (folder / ".gitignore").exists():
            (folder / ".gitignore").write_text(MICRO_GITIGNORE, encoding="utf-8")
        # revisions never repeat across works, so a stale --expect-revision cannot match the next one
        revision = max(floor + 1, int(time.time()))
        reason = f": {args.cancel}" if previous == "cancelled" else ""
        message = f"new Micro work (previous: {previous}{reason})"
        # replaced, never deleted: at every interruption point events.jsonl keeps the floor or a higher revision (FM5)
        replace_file(folder / "events.jsonl", json.dumps(
            {"at": now(), "revision": revision, "command": "new", "message": message}, ensure_ascii=False) + "\n")
        dump(folder / "tasks.json", micro_skeleton(root, branch, revision))
    print(f"{message} (rev {revision})")
    return 0


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("--root", default=str(Path(__file__).resolve().parent.parent))
    p.add_argument("--expect-revision", type=int, help="compare-and-set guard, required for every write")
    p.add_argument("--micro", action="store_true", help="act on the single Micro work in .axiom/ instead of tasks.json")
    p.add_argument("--claim", help="claim_id fencing for task writes (required for submit/block/release)")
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
    s = sub.add_parser("new", help="--micro: start the next Micro work (resets .axiom/)")
    s.add_argument("--cancel", metavar="REASON", help="explicitly cancel the active Micro work")
    s = sub.add_parser("approve", help="--micro: record the user's approval of the current plan")
    s.add_argument("--by", required=True, help="who approved")
    s.add_argument("--summary", required=True)
    s.add_argument("--fingerprint", required=True,
                   help="prefix (12+ characters) shown by `--micro validate` for the plan the user approved")
    args = p.parse_args(argv)
    if args.cmd in ("new", "approve") and not args.micro:
        fail(f"{args.cmd} requires --micro")
    if args.cmd == "new":
        return micro_new(args)
    if args.cmd == "review" and args.head and len(args.ids) > 1:
        fail("--head applies to single-task reviews")
    readers = {"validate": cmd_validate, "status": cmd_status, "ready": cmd_ready, "brief": cmd_brief}
    if args.cmd in readers:
        return readers[args.cmd](Backlog(args.root, args.micro), args)
    writers = {"claim": do_claim, "submit": do_submit, "review": do_review, "done": do_done, "block": do_block,
               "unblock": make_reset("BLOCKED"), "release": make_reset("IN_PROGRESS"), "reopen": make_reset("DONE"),
               "approve": do_approve}
    return write(args, writers[args.cmd])


if __name__ == "__main__":
    sys.exit(main())
