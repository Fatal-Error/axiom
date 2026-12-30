---
{
  "id": "implement-task",
  "version": "1.0.0",
  "description": "Base rules for implementing one Axiom task. Extended by implement-generic and by the stack specializations.",
  "purpose": "Turn one claimed task into a committed change with evidence an independent reviewer can check.",
  "role": "implement",
  "inputs": [{"contract": "TaskBrief", "fields": ["task_id", "spec", "acceptance_criteria", "execution_mode", "branch", "required_evidence"]}],
  "outputs": [
    {"contract": "ChangeSet", "fields": ["task_id", "branch", "base_sha", "head_sha", "files"]},
    {"contract": "EvidenceBundle", "fields": ["task_id", "head_sha", "entries"]}
  ],
  "prerequisites": ["a valid tracker", "a claim on the task held by this work"],
  "capabilities": ["git"],
  "evidence": ["unit-test", "integration-test", "e2e", "browser", "static-analysis", "build", "inspection", "document"],
  "review_levels": ["FAST", "STANDARD", "DEEP"]
}
---
## final: Claim and authority {#claim}

- Start from Git and the tracker, not from the conversation: `git status`, `axiom validate`, `axiom status`, `axiom brief ID`. In Micro mode every tracker command takes `--micro` first: `axiom --micro status`.
- Work only on a task that is authorized, ready and claimed. Every write uses `--expect-revision`; `submit`, `block` and `release` also use `--claim`.
- On a conflict (exit 3) re-read the state and decide again. Never edit the tracker file by hand to get past a refusal.
- Never approve a plan, an authorization or a review on behalf of the owner or of a reviewer.

## final: Branch {#branch}

- Work on the branch recorded by the claim. In Micro mode that is the work's branch or `micro/<work branch>/<name>`.
- Stage explicit paths. Never force, rewrite history or discard changes you did not make.
- No push, publication, release or change to a real environment without the owner.

## final: Scope {#scope}

- Implement what the specification and the acceptance criteria ask, nothing else. Record other problems you find as follow-ups.
- Do not change acceptance criteria, review level, dependencies or gates. If one is wrong, block the task and say why.

## abstract: Conventions and tools {#conventions}

How to find and follow the conventions, build and tools of this stack.

## abstract: Checks {#checks}

Which checks to run for this stack, and in which order.

## default: Way of working {#method}

- Read the code the change touches and every caller before editing. Reuse what the project already has.
- Fix the cause, not the symptom. Prefer the smallest change that satisfies every criterion.
- Add the tests that would fail without the change, including the refusals.

## final: Verification {#verification}

- Run the checks; do not infer their result. A check that was not run is NOT_RUN, never PASS.
- A missing mandatory tool blocks the task: it is not a reason to skip the check.
- After any later change run the affected checks again.

## final: Evidence {#evidence}

- One result per acceptance criterion, at the exact commit submitted, with an artifact committed there (Micro: a file under `.axiom/evidence/`).
- Use the evidence type the criterion requires. Unit tests do not replace a browser, end-to-end or integration check.
- Record commands, exit codes, commit and limitations. Report failures as they are.

## final: Submission {#submission}

- Submit the exact head with `axiom submit`. Then the review belongs to someone else: never review your own work as independent.
- If the task cannot progress, block it with the reason and the condition that unblocks it, and continue with an independent ready task.
