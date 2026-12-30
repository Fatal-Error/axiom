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
     register milestones and gates, and list in "authorized_milestones" the
     milestones agents may execute (standing authorization, owner-controlled).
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

`tasks.json` is the sole live status source; never edit it manually for normal transitions. Use `python3 scripts/tasks.py` (or `py -3 scripts/tasks.py` on Windows) and `scripts/verify.py` with the same interpreter. Reconcile `git status --short --branch`, validate, status and brief before work. Authorization lives only in the tracker: `authorized_milestones` (Macro) and the approved Micro plan; a session may narrow it, only the owner widens it. Within it work autonomously as docs/DEVELOPMENT-PROTOCOL.md (Autonomy) says: you are the coordinator and only tracker writer; after each `done` claim the next ready task without asking; start fresh-context reviewers yourself and never self-review as independent; fix blocking findings (D007) while rounds make concrete progress; block what cannot progress and continue with independent ready tasks; stop only when nothing ready remains. Every tracker write uses `--expect-revision` (`submit`/`block`/`release` also `--claim`); on CONFLICT (exit 3) re-read status and re-evaluate before any retry. Explicit staging only (no `git add -A`). Local commits and fast-forward merge to the integration branch after checks are permitted; never force or discard user changes. No push, publication or release without approval. Do not close a task if test or reviewer is unavailable: block it. Follow FAST low / STANDARD medium / DEEP high; escalate reasoning only when needed. Update PROGRESS and HANDOFF briefly. Single requests (issue tracker or user) use Micro mode (`scripts/tasks.py --micro`, see docs/DEVELOPMENT-PROTOCOL.md): plan in `.axiom/`, explicit user approval of the plan fingerprint before `approve`, which authorizes all its microtasks; same claim/review/done rules.
"""

CLAUDE_MD = """@AGENTS.md

Follow the shared protocol. When a review is due, start the fresh-context reviewer yourself (for example a sub-agent), without asking the user; if none can run, block the task and report it truthfully.
"""

TASKS_MD = """# {project} — Requirements backlog

Requirements source for `tasks.json` (sha256 baseline). Add one section per task with an anchor:

`<a id="task-id"></a>` followed by the specification. Task IDs are referenced from tasks.json; tracker validation fails on sha256 mismatch, so recompute the baseline after every edit.
"""

DEVELOPMENT_PROTOCOL_MD = """# Development protocol — {project}

One coordinator, one writer checkout; review by risk. FAST: low, scripted self checks, audit at gate. STANDARD: medium, cumulative fresh independent review. DEEP: high, exact head independent deep review and adversarial checks. No mandatory external stop hook. Use review blocks to reduce repeated context. A mode downgrade needs owner decision; escalation documented.

## Loop
1. git status, tracker validate/status/brief; reconcile existing claim and branch. Read relevant criteria and DoD only.
2. FAST on the integration branch; STANDARD/DEEP use a feature branch per review block (e.g. `work/<lowercase-block>`) from the integration branch. One coordinator checkout and one tracker writer (see Autonomy). Claim using the tracker and record owner; every write uses `--expect-revision`, `submit`/`block`/`release` also `--claim`. Never manually change state to bypass checks.
3. Implement narrow scope, add tests, evidence under docs/evidence/<task-id>/. Stage explicit paths. Commit content (including evidence). Submit using exact HEAD and one result per acceptance criterion. FAIL/NOT_RUN are not PASS.
4. Same-block dependent may start provisionally when predecessor is in REVIEW; other dependencies must be DONE. One open block. Review block after all members ready; independent reviewer gets brief, range, criteria and commands, not conclusions. Reviewer records approval or changes requested; coordinator persists review in the authoritative checkout. On rejection fix, commit, resubmit with fresh evidence, invalidate/re-evaluate dependents. Never fabricate reviewer identity. Repairs continue while they make concrete progress (see Autonomy).
5. Once approval obtained, preserve tracker edits while integrating by fast-forward to the integration branch. Rerun integration checks, then `done` with integrated SHA. Commit closure explicitly. No push/release without approval.
6. Handoff at boundaries: state from tracker, branch/SHAs, checks, review, blocker, next task. Restart from Git and tracker, not conversation. Human approval for real environment changes, scope/security changes, release, destructive effects and explicit UX gate. Ordinary successful task transitions need no approval (see Autonomy).

## State
TODO → IN_PROGRESS → REVIEW → DONE; active → BLOCKED; rejection → IN_PROGRESS; release/unblock/reopen → TODO with history. Commands documented by `scripts/tasks.py --help`. Every write: `--expect-revision N`; `submit`/`block`/`release`: `--claim ID`; conflicts exit 3 (see Autonomy). `submit --evidence AC ARTIFACT PASS` repeated per criterion; `review ID --reviewer NAME --result APPROVED --summary ... --head SHA`; `done ID --integrated SHA`. Bootstrap is not a security boundary: coordinator must enforce review independence and actual execution.

## Autonomy
Authorization and availability are distinct. **Authorization** is persistent and lives in the tracker: `authorized_milestones` in `tasks.json` (Macro) and the plan approved with `--micro approve` (Micro: every microtask of the plan). It survives sessions and interruptions and is never asked for again. Only the owner widens it (a decision in docs/DECISIONS.md, then `authorized_milestones` changed in an explicit commit); a session may narrow it (for example "only M2"), noted in HANDOFF when it must survive a resume. **Availability** is operational and changes at every write: `ready` lists the authorized tasks whose dependencies and review block allow a claim now. An authorized task that is not ready waits; a ready task outside a narrowed scope is skipped.

**Roles.** Coordinator: the only writer of the tracker, one per project at a time; reconciles state, claims, integrates, records reviews and closes tasks. Implementer: the coordinator itself or a sub-agent it starts; works on the task branch, reports commits and checks, never writes the tracker. Reviewer: a fresh-context agent the coordinator starts on its own, without asking the user, whenever a STANDARD or DEEP review is due; it receives brief, range, criteria and commands, not conclusions, and returns APPROVED or CHANGES_REQUESTED with findings; it never writes the tracker nor the code under review. The coordinator records the verdict under the reviewer's real identity. When no independent reviewer can run, the task is blocked, never self-approved.

**Loop.** After every `done`, re-read `status` and `ready` and claim the first ready task in scope, without asking. Continue until no task is ready and no own task can advance. A decision outside the authorized scope, a substantial requirement change, a criterion or gate reserved to the owner, or a blocker nobody in the session can remove stops that task, not the session, while other tasks are ready.

**Retrospective.** When `execution_policy.retrospective` is present, closing a milestone gate makes its retrospective due. The coordinator runs the `milestone-retrospective` skill at once, in every run mode and without asking (`axiom skills resolve --task <gate> --role retrospective --markdown` prints it): complete the draft written by `done`, `axiom retrospective check`, commit, `axiom retrospective record`. Until then, and until every proposal has a decision, no new plan starts: claims of a milestone not started and the approval of a new Micro plan are refused; plans already running go on. The skill proposes, Axiom checks, and each change is a choice between options, the current rules included. Without a run, or in a SUPERVISED one, show the options to the person and record the answer with `axiom retrospective choose`. In an autopilot run `axiom retrospective convene` gives the ids of the team (`max_agents`, 3 unless the owner changed it): start one independent agent per id, neither the coordinator nor the author of the plan, to vote with `axiom retrospective vote` for the good of the project. A person may step in until the last vote, and then makes the choices left.

**Who decides.** What is reserved to a person (authorizations, end of a run, choices and settings of retrospectives, skill lock, Micro plan) is recorded under the name of who decided, listed in `authorized_people` of `tasks.json`. Only the owner changes the list, in an explicit commit. An agent never adds a name, never decides under a listed name without that person's explicit answer, and never works under one. Axiom checks the name and records the identity as declared: it cannot verify it.

**Runs.** With the `axiom` CLI the owner can delegate work to an agent. A *development* authorization names agent, milestones and modes, a *process* one the process changes an adaptive run may make. `axiom run authorize` without `--fingerprint` prints the proposal: show it, and record it only with the fingerprint and the name of the person who approved it, never your own. Asking to start is not an authorization. SUPERVISED: ask the person before each claim. AUTOPILOT: follow the Loop within the scope of the run. In both autopilot modes a team votes on the retrospectives; ADAPTIVE_AUTOPILOT: also on changes to milestones already running, as its process authorization allows. While a run is open, claims outside it, or after its authorization was revoked, expired or outdated by new requirements, are refused, also when it is stopped. A new session starts from `axiom run status`. Without a run nothing changes.

**Blocked tasks.** Run `block --reason ... --unblock <condition> --continue-with <task>`, then continue with `ready`. A task waiting in REVIEW (reviewer unavailable, owner decision) keeps its review block open and other blocks off `ready`: block it. Block provisional same-block dependents before their predecessor. `unblock` returns a task to TODO: claim, submit and review it again.

**Owner gates.** A criterion reserved to the owner (explicit approval, release, real-environment change) is submitted NOT_RUN until the owner decides. Finish and review everything else, block the task with the owner's decision as unblock condition and continue with independent work. Never record, infer or simulate the owner's decision: it is evidence the owner provides.

**Findings and repairs (D007).** P0/P1 findings, and P2 findings that compromise requirements, acceptance criteria, security, correctness or invariants, are fixed without asking: fix, commit, resubmit with fresh evidence, new review. There is no fixed number of rounds, but every round must make concrete progress: the number of open blocking findings goes down and none reopens. Block the task (reason: no concrete progress) when a round resolves nothing, a resolved finding returns, the fix introduces a new blocking finding, reviews contradict each other, or the fix needs a decision or information outside the scope; record findings and attempts in the evidence.

**Git.** Within the authorized scope, local commits (explicit staging) and fast-forward integration into the integration branch (Micro: the work's branch) after the checks need no approval. A Micro work never integrates into any other branch: pull requests and integration into main, develop or release branches belong to the user and their process. Never push, publish, release, force, rewrite history or discard user changes without the owner.

**Conflicts.** Every write needs `--expect-revision`; `submit`, `block` and `release` also `--claim` (`status` shows `claim=`). Exit 3 (`CONFLICT`: lock held, revision or claim no longer current) means another write came first: re-read `status` and decide again whether the operation is still valid on the new state (task still yours and in the expected status; dependencies, reviews and evidence unchanged). Retry only then, with the new revision; if the claim is no longer yours, stop working on that task. Never just replace the revision number and repeat, never edit `tasks.json` by hand to get past a conflict.

**Resume.** A new or resumed session starts from Git and the tracker, not from the conversation: `git status`, `git branch` (unmerged task branches), `validate`, `status` (revision and claims), HANDOFF. It continues its IN_PROGRESS and REVIEW tasks with the claims shown, then the loop. A task with unmerged work or a stopped attempt recorded in HANDOFF resumes from that work, never from scratch; if HANDOFF reserves that choice to the owner, the task is out of scope until the owner decides. Authorization already in the tracker is not asked for again.

## Findings and review closure (D007)
P0/P1: fix mandatory. P2: fix mandatory when the finding compromises requirements, acceptance criteria, security, correctness or system invariants; otherwise documented technical debt. P3 (non-blocking): follow-up linked to task/commit/review (e.g. docs/evidence/<block>/followups.md), no change to approved code.

The review cycle ends when an independent review returns APPROVED with only non-blocking findings: no further reviewers for P3; continue with integration checks, merge and closure. Do not invalidate a positive review with cosmetic or optional changes. Integrated code must match the commit actually approved.

## Micro mode (single request)
For one request (issue tracker key or user text) without touching the Macro backlog. One Micro work per project, local to this checkout, ignored by Git, no history: `.axiom/request.md` (requirements source), `.axiom/tasks.json` (backlog schema), `.axiom/events.jsonl`, `.axiom/evidence/`. Add `--micro` to every tracker command; `--expect-revision` and `--claim` as in Macro (see `--micro status`).
1. Check out the branch the work runs on, then `tasks.py --micro new` starts a draft (from the second work on it needs `--expect-revision` too). It records the current branch as the work's branch (`execution_policy.integration_branch` of `.axiom/tasks.json`, in the fingerprint); never the Macro integration branch, no fallback, detached HEAD refused. Claims must be on that branch or on a secondary branch named `micro/<work branch>/<name>` started from it, never on another branch even at the same commit, and `done` runs only on it; no merge elsewhere, no push. Refused while the current work is active (an empty draft included) unless `--cancel REASON`, and refused while tasks hold claims (release IN_PROGRESS, block then unblock REVIEW, unblock BLOCKED). It wipes the previous work; if interrupted, run it again.
2. Analyse the codebase. In `request.md` paste the request verbatim, then one section per microtask: `<a id="mt-001"></a>`, spec, acceptance criteria. In `tasks.json` add the microtasks (fields as in the backlog, IDs `MT-NNN`, milestone `MICRO`, `task_count` updated). The last one validates the result against the original request: DEEP, alone in its review block, set as `execution_policy.gates.MICRO`. Check with `--micro validate`, which prints the plan fingerprint.
3. Present the plan and wait for the user's explicit approval; only then run `--micro approve --by <user> --summary ... --fingerprint <the 12+ characters shown to the user>` (mandatory). The approval authorizes every microtask: execute them and the gate without further approval (see Autonomy). A draft cannot be claimed.
4. Execute with the normal loop (claim, submit, review, done). Uncommitted evidence is accepted only under `.axiom/evidence/`; its SHA-256 is recorded at submit and checked at review and done. Evidence elsewhere must be committed.
5. Any change to `request.md` or to the plan (tasks, criteria, dependencies, policy) blocks every write until the user approves again and `approve` is rerun (`--micro validate` shows the new fingerprint). Change only TODO microtasks: release, or block then unblock, the affected ones first, and do not hand-edit `.axiom/tasks.json` while agents are writing. `--micro status` shows each live `claim=` for recovering an abandoned claim.
6. The work is completed when every microtask is DONE, gate included; the next `new` replaces it. History lives in the issue tracker and Git. `git clean -x`, a fresh clone or deleting `.axiom/` loses the current work, and its revisions: the next work then starts from the clock, so stale agents are no longer guaranteed to be refused (accepted limit). If only `tasks.json` is lost, `new` continues above every revision in `events.jsonl`, which is replaced atomically before `tasks.json` at every write (an event bounds revisions, it does not prove the write happened: `tasks.json` is authoritative; a non-regular `events.jsonl` refuses writes); `new` refuses (even with `--cancel`) state it cannot read.
"""

DEFINITION_OF_DONE_MD = """# Definition of Done — {project}

Every task: dependencies DONE at closure, criteria matched to current SHA, evidence stored in repository, actual test commands/exit codes/limitations recorded, required checks rerun at integration, no unresolved mandatory failure, scope and security impact reviewed, documentation updated, independent review according to mode, integration SHA recorded and tracker DONE. No PASS based solely on inspection where execution is required. No fabricated evidence. Gate audits all tasks in milestone, FAST included; owner approvals only where explicitly required. Review closure (D007): no task closes with open P0/P1 findings or P2 findings that compromise requirements, acceptance criteria, security, correctness or invariants; non-blocking P3 findings become follow-ups and other P2 findings documented debt; integrated code must match the approved commit. Micro mode: evidence may stay uncommitted only under `.axiom/evidence/`, bound to the submitted head and to the SHA-256 checked at review and done.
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
