#!/usr/bin/env python3
"""Axiom Lite — generic project initializer.

Usage: python3 axiom.py init /path/to/project

Generates a minimal agentic-development scaffold in the target directory:
AGENTS.md, CLAUDE.md, tasks.json, scripts/tasks.py, scripts/verify.py and
docs/{TASKS,DEVELOPMENT-PROTOCOL,DEFINITION-OF-DONE,DECISIONS,PROGRESS,HANDOFF}.md.
Existing files are never overwritten; they are reported as skipped.

How to populate the backlog:
  1. Add one section per task in docs/TASKS.md with anchor `<a id="task-id"></a>`.
  2. Add the task (milestone, priority, dependencies, acceptance criteria,
     execution_mode, mode_rationale, review_block) to tasks.json under "tasks",
     and register milestones/gates under "authorized_milestones" if needed.
  3. Recompute the baseline:
       python3 -c "import hashlib;print(hashlib.sha256(open('docs/TASKS.md','rb').read()).hexdigest())"
     and set "requirements_sha256" to the output.
  4. python3 scripts/tasks.py validate && python3 scripts/verify.py
"""
import argparse
import hashlib
import json
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent

AGENTS_MD = """# {project} — Agent instructions

`tasks.json` is the sole live status source; never edit it manually for normal transitions. Use `python3 scripts/tasks.py` (or `py -3 scripts/tasks.py` on Windows) and `scripts/verify.py` with the same interpreter. Reconcile `git status --short --branch`, validate, status and brief before work. One coordinator; separate fresh-context reviewer when required — never self-review as independent. Explicit staging only (no `git add -A`). No push, publication or release without approval. Do not close a task if test or reviewer is unavailable. Follow FAST low / STANDARD medium / DEEP high; escalate reasoning only when needed. Update PROGRESS and HANDOFF briefly. Stop at explicit scope boundary or actual blocker. Single requests (issue tracker or user) use Micro mode (`scripts/tasks.py --micro`, see docs/DEVELOPMENT-PROTOCOL.md): plan in `.axiom/`, explicit user approval before `approve`, same claim/review/done rules.
"""

CLAUDE_MD = """@AGENTS.md

Follow the shared protocol. Use fresh-context reviewer when required; report unavailability truthfully.
"""

TASKS_MD = """# {project} — Requirements backlog

Requirements source for `tasks.json` (sha256 baseline). Add one section per task with an anchor:

`<a id="task-id"></a>` followed by the specification. Task IDs are referenced from tasks.json; tracker validation fails on sha256 mismatch, so recompute the baseline after every edit.
"""

DEVELOPMENT_PROTOCOL_MD = """# Development protocol — {project}

One coordinator, one writer checkout; review by risk. FAST: low, scripted self checks, audit at gate. STANDARD: medium, cumulative fresh independent review. DEEP: high, exact head independent deep review and adversarial checks. No mandatory external stop hook. Use review blocks to reduce repeated context. A mode downgrade needs owner decision; escalation documented.

## Loop
1. git status, tracker validate/status/brief; reconcile existing claim and branch. Read relevant criteria and DoD only.
2. FAST on main; STANDARD/DEEP use `<integration-branch>` feature branch from main. One coordinator checkout; no concurrent state writer. Claim using the tracker and record owner; use `--expect-revision` for automation. Never manually change state to bypass checks.
3. Implement narrow scope, add tests, evidence under docs/evidence/<task-id>/. Stage explicit paths. Commit content (including evidence). Submit using exact HEAD and one result per acceptance criterion. FAIL/NOT_RUN are not PASS.
4. Same-block dependent may start provisionally when predecessor is in REVIEW; other dependencies must be DONE. One open block. Review block after all members ready; independent reviewer gets brief, range, criteria and commands, not conclusions. Reviewer records approval or changes requested; coordinator persists review in the authoritative checkout. On rejection fix, commit, resubmit with fresh evidence, invalidate/re-evaluate dependents. Never fabricate reviewer identity. Two unsuccessful repairs: reassess and block if needed.
5. Once approval obtained, preserve tracker edits while integrating by fast-forward to the integration branch. Rerun integration checks, then `done` with integrated SHA. Commit closure explicitly. No push/release without approval.
6. Handoff at boundaries: state from tracker, branch/SHAs, checks, review, blocker, next task. Restart from Git and tracker, not conversation. Human approval for real environment changes, scope/security changes, release, destructive effects and explicit UX gate.

## State
TODO → IN_PROGRESS → REVIEW → DONE; active → BLOCKED; rejection → IN_PROGRESS; release/unblock/reopen → TODO with history. Commands documented by `scripts/tasks.py --help`. `submit --evidence AC ARTIFACT PASS` repeated per criterion; `review ID --reviewer NAME --result APPROVED --summary ... --head SHA`; `done ID --integrated SHA`. Bootstrap is not a security boundary: coordinator must enforce review independence and actual execution.

## Micro mode (single request)
For one request (issue tracker key or user text) without touching the Macro backlog. One Micro work per project, local to this checkout, ignored by Git, no history: `.axiom/request.md` (requirements source), `.axiom/tasks.json` (backlog schema), `.axiom/events.jsonl`, `.axiom/evidence/`. Add `--micro` to every tracker command; every Micro write needs `--expect-revision` (see `--micro status`); `submit`, `block` and `release` also need `--claim <claim_id>` printed by `claim`.
1. `tasks.py --micro new` starts a draft (from the second work on it needs `--expect-revision` too). Refused while the current work is active (an empty draft included) unless `--cancel REASON`, and refused while tasks hold claims (release IN_PROGRESS, block then unblock REVIEW, unblock BLOCKED). It wipes the previous work; if interrupted, run it again.
2. Analyse the codebase. In `request.md` paste the request verbatim, then one section per microtask: `<a id="mt-001"></a>`, spec, acceptance criteria. In `tasks.json` add the microtasks (fields as in the backlog, IDs `MT-NNN`, milestone `MICRO`, `task_count` updated). The last one validates the result against the original request: DEEP, alone in its review block, set as `execution_policy.gates.MICRO`. Check with `--micro validate`, which prints the plan fingerprint.
3. Present the plan and wait for the user's explicit approval; only then run `--micro approve --by <user> --summary ... --fingerprint <prefix shown to the user>`. A draft cannot be claimed.
4. Execute with the normal loop (claim, submit, review, done). Uncommitted evidence is accepted only under `.axiom/evidence/`; its SHA-256 is recorded at submit and checked at review and done. Evidence elsewhere must be committed.
5. Any change to `request.md` or to the plan (tasks, criteria, dependencies, policy) blocks every write until the user approves again and `approve` is rerun. Change only TODO microtasks: release, or block then unblock, the affected ones first, and do not hand-edit `.axiom/tasks.json` while agents are writing. `--micro status` shows each live `claim=` for recovering an abandoned claim.
6. The work is completed when every microtask is DONE, gate included; the next `new` replaces it. History lives in the issue tracker and Git. `git clean -x`, a fresh clone or deleting `.axiom/` loses the current work, and its revisions: the next work then starts from the clock, so stale agents are no longer guaranteed to be refused (accepted limit). If only `tasks.json` is lost, `new` continues above every revision in `events.jsonl`, which is replaced atomically before `tasks.json` at every write (an event bounds revisions, it does not prove the write happened: `tasks.json` is authoritative; a non-regular `events.jsonl` refuses writes); `new` refuses (even with `--cancel`) state it cannot read.
"""

DEFINITION_OF_DONE_MD = """# Definition of Done — {project}

Every task: dependencies DONE at closure, criteria matched to current SHA, evidence stored in repository, actual test commands/exit codes/limitations recorded, required checks rerun at integration, no unresolved mandatory failure, scope and security impact reviewed, documentation updated, independent review according to mode, integration SHA recorded and tracker DONE. No PASS based solely on inspection where execution is required. No fabricated evidence. Gate audits all tasks in milestone, FAST included; owner approvals only where explicitly required. Micro mode: evidence may stay uncommitted only under `.axiom/evidence/`, bound to the submitted head and to the SHA-256 checked at review and done.
"""

DECISIONS_MD = """# Decisions — {project}

Record accepted decisions here (e.g. D001 ...). No decisions yet.
"""

PROGRESS_MD = """# Progress — {project}

Project initialized; no task claimed. `tasks.json` is authoritative. Run `python3 scripts/tasks.py status`.
"""

HANDOFF_MD = """# Handoff — {project} (initial)

State from tracker: no tasks, no claims. Branch: integration branch. Next: populate the backlog in docs/TASKS.md and tasks.json.
"""

VERIFY_PY = """#!/usr/bin/env python3
\"\"\"Bootstrap checks only; project profiles are later work.\"\"\"
import subprocess, sys
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]
checks = [("tracker", [sys.executable, "scripts/tasks.py", "validate"])]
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
print(f"{len(checks)-failed}/{len(checks)} PASS")
sys.exit(bool(failed))
"""


def generic_tasks_py():
    src = (HERE / "scripts" / "tasks.py").read_text(encoding="utf-8")
    src = src.replace('axiom-tasks.lock', 'tasks.lock')
    src = src.replace('r"AXI-(\\d{3})', 'r"[A-Z][A-Z0-9]*-(\\d{3})')
    return src


def sha256_file(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    sub = parser.add_subparsers(dest="cmd", required=True)
    init = sub.add_parser("init", help="generate a generic scaffold in a target project")
    init.add_argument("path", help="target project directory (created if missing)")
    args = parser.parse_args()

    target = Path(args.path).expanduser().resolve()
    project = target.name
    target.mkdir(parents=True, exist_ok=True)
    (target / "scripts").mkdir(exist_ok=True)
    (target / "docs").mkdir(exist_ok=True)

    created, skipped = [], []

    def write(rel, content):
        path = target / rel
        if path.exists():
            skipped.append(rel)
            return False
        path.write_text(content, encoding="utf-8")
        created.append(rel)
        return True

    write("docs/TASKS.md", TASKS_MD.format(project=project))
    req = target / "docs" / "TASKS.md"
    tasks = {
        "schema_version": 2,
        "project": project,
        "revision": 1,
        "requirements_source": "docs/TASKS.md",
        "requirements_sha256": sha256_file(req),
        "state_owner": "coordinator",
        "allowed_statuses": ["TODO", "IN_PROGRESS", "REVIEW", "BLOCKED", "DONE"],
        "authorized_milestones": [],
        "post_release_milestones": [],
        "execution_policy": {
            "initial_task": None,
            "priority_order": ["P0", "P1", "P2"],
            "dependency_required_status": "DONE",
            "review_policy": {"DEEP": "independent deep", "FAST": "self + gate", "STANDARD": "independent block"},
            "release_approval_required": True,
            "release_task": None,
            "protocol": "docs/DEVELOPMENT-PROTOCOL.md",
            "protocol_version": 2,
            "default_agent_topology": "single coordinator; fresh reviewer when required",
            "provisional_start": "same review block only",
            "max_open_blocks": 1,
            "gates": {},
            "integration_branch": "main",
        },
        "milestones": [],
        "tasks": [],
    }
    write("tasks.json", json.dumps(tasks, indent=2, ensure_ascii=False) + "\n")
    write("scripts/tasks.py", generic_tasks_py())
    write("scripts/verify.py", VERIFY_PY)
    write("AGENTS.md", AGENTS_MD.format(project=project))
    write("CLAUDE.md", CLAUDE_MD)
    write("docs/DEVELOPMENT-PROTOCOL.md", DEVELOPMENT_PROTOCOL_MD.format(project=project))
    write("docs/DEFINITION-OF-DONE.md", DEFINITION_OF_DONE_MD.format(project=project))
    write("docs/DECISIONS.md", DECISIONS_MD.format(project=project))
    write("docs/PROGRESS.md", PROGRESS_MD.format(project=project))
    write("docs/HANDOFF.md", HANDOFF_MD.format(project=project))

    for rel in created:
        print(f"created {rel}")
    for rel in skipped:
        print(f"skipped {rel} (exists)")
    print(f"\n{project}: scaffold ready at {target}")
    print("Next: git init if needed, then python3 scripts/tasks.py validate && python3 scripts/verify.py")
    return 0


if __name__ == "__main__":
    sys.exit(main())
