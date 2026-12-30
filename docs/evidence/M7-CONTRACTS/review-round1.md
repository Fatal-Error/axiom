# M7-CONTRACTS — review round 1

Reviewer: block-reviewer-m7-contracts-1 (fresh context, level DEEP). Range `5ca2e260e984..2751c073790c`.
Verdict: AXI-032 CHANGES_REQUESTED (F1, F2). AC01 and AC03 pass, AC02 fails.

| Id | Sev | Blocking | Category | Phase | Finding |
|---|---|---|---|---|---|
| F1 | P2 | yes | correctness | implementation | A locked specialization that disappears is silently replaced by the generic skill if another task pinned it |
| F2 | P2 | yes | correctness | design | `import` refuses skills not in the lock, `skills lock` pins only skills already in use: new work cannot be added |
| F3 | P3 | no | contract | documentation | `import --format memento-v2` is not checked against the lock |
| F4 | P3 | no | contract | implementation | Lite writes when the new fields remain only in `previous_attempts` |
| F5 | P3 | no | contract | implementation | A P2 finding without `blocking` is stored as not blocking |
| F6 | P3 | no | usability | implementation | `brief` of a task not started shows an unapproved skill without an error |
| F7 | P3 | no | usability | implementation | Settings of a deleted task, or a lock removed under a live claim, cannot be repaired by `skills lock` |
| F8 | P3 | no | usability | design | An owner who holds a claim cannot approve a lock under that name |
| F9 | P3 | no | hardening | design | A lock removed by hand with no active task is not detected |

The reviewer reran all checks (exit 0), compared 95 commands with 0.2.2 (no differences), tried 8 concurrent `skills lock --apply` (one accepted) and 4 mutations (killed). Not checked: native Windows and macOS.

Measured by the coordinator's harness: 331 s, 209624 tokens (reviewer agent).
