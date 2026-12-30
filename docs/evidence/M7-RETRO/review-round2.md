# M7-RETRO — review round 2

Reviewer: block-reviewer-m7-retro-2 (fresh context, level DEEP). Corrections `a9b3c4bf38a6..6864d93b6a55`, block from `9b27a0c7ff5d`.
Verdict: AXI-034 (`6864d93b6a55`) CHANGES_REQUESTED, 2 blocking findings. The approval of AXI-033 stands, `history.go` included.

F1-F12 are resolved (for F8, writes only: the remainder is G3). F13 is accepted as a follow-up.

| Id | Task | Sev | Blocking | Category | Phase | Finding |
|---|---|---|---|---|---|---|
| G1 | 034 | P2 | yes | correctness | implementation | Introduced by the correction of F7. A measure that ends in the second of the automatic draft is dropped: with `measure end`, `review` and `done` chained, `time.review` and `tokens.total` are wrong but complete, or said never declared |
| G2 | 034 | P2 | yes | correctness | implementation | Present since round 1. A task first seen at revision 0 or 1 with `attempt > 0` (an imported backlog) counts as fully observed: its unknown past becomes zeros |
| G3 | 034 | P3 | no | correctness | implementation | A measure added later with the clock set back before `as_of` makes an honest plan fail |
| G4 | 034 | P3 | no | testing | verification | No test covers `tasks.delayed_by_dependencies` when the first claim is unknown |
| G5 | 034 | P3 | no | accuracy | documentation | M6.json: severities were recorded as prose, not as structured findings |

Suggested corrections: choose measures by the revision they already store, and by time only when it equals that of `as_of` (G1, G3); a new task with `attempt > 0` is not fully observed unless the step is its first claim (G2).

The reviewer ran every check (exit 0), 9 mutations (7 killed; G4 and a shortcut that can only over-report survive) and 150 random histories with revisions removed: no wrong metric was declared complete. Measures and imports at low revisions were outside that test. Not checked: native Windows and macOS, shallow clones, divergent branches, a real kill.

## Outcome

D007: the correction of a finding introduced a new blocking one (G1), so the task is blocked and the product owner decides on round 3. Blocking findings went from 4 to 2.

Decision (2026-12-30): the product owner authorized round 3.
