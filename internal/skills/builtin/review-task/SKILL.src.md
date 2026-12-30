---
{
  "id": "review-task",
  "version": "1.0.0",
  "description": "Base rules for the independent review of Axiom tasks. Extended by review-generic and by the stack specializations.",
  "purpose": "Give an independent verdict on an exact commit, based on what you checked yourself.",
  "role": "review",
  "inputs": [
    {"contract": "TaskBrief", "fields": ["task_id", "spec", "acceptance_criteria", "execution_mode", "review_block", "required_evidence"]},
    {"contract": "ChangeSet", "fields": ["task_id", "base_sha", "head_sha"]},
    {"contract": "EvidenceBundle", "fields": ["task_id", "head_sha", "entries"]}
  ],
  "outputs": [{"contract": "ReviewVerdict", "fields": ["task_id", "head_sha", "reviewer", "result", "summary", "findings"]}],
  "prerequisites": ["the task or block is in REVIEW", "a context that did not take part in the implementation"],
  "capabilities": ["git"],
  "evidence": ["inspection", "unit-test", "integration-test", "e2e", "static-analysis", "build"],
  "review_levels": ["FAST", "STANDARD", "DEEP"]
}
---
## final: Independence {#independence}

- Review with a fresh context: you did not write the change and you do not receive the author's conclusions, only brief, range, criteria and commands. `axiom brief ID` gives them (`axiom --micro brief ID` in Micro mode).
- Do not change the code under review or the tracker. Work in a separate worktree or copy.
- Report under your real identity. If you cannot be independent, say so and stop: a missing reviewer blocks the task.

## final: Exact commit {#commit}

- Review the submitted head and the range from its base. State both SHAs in the verdict.
- The verdict covers that commit only. New content needs a new review.

## final: Level {#level}

- The plan sets FAST, STANDARD or DEEP. Apply that level or a stricter one, never a lighter one, whatever the stack or the size of the change.
- STANDARD: check every criterion, read the whole range, run the targeted checks.
- DEEP: as STANDARD, plus the full suite and adversarial attempts against invariants, permissions, concurrency, data loss and recovery.
- FAST: scripted self-checks by the implementer; the milestone gate audits them.

## final: Evidence {#evidence}

- Reproduce the evidence, do not trust it: run the commands and compare results, commit and type with what the criterion requires.
- A well-formed artifact can still be false. A PASS you could not confirm is a finding.

## abstract: What to look for {#focus}

Defects and conventions specific to this stack.

## abstract: Checks {#checks}

Commands that verify a change in this stack.

## final: Findings and verdict {#findings}

- Give each finding an id, a severity, a category, the file and line, a concrete failure scenario and the phase that should have caught it.
- P0/P1 block. P2 blocks when it compromises requirements, criteria, security, correctness or invariants. P3 is a follow-up.
- CHANGES_REQUESTED with any blocking finding, otherwise APPROVED. In a later round say for each earlier finding whether it is resolved, open or reopened.
- List what you ran, with exit codes, and what you could not check.
