# M7-RETRO — review round 4

Reviewer: block-reviewer-m7-retro-4 (fresh context, level DEEP). Corrections `a024fa59992a..4f6ba20cbf65`, block from `9b27a0c7ff5d`.
Verdict: AXI-034 (`4f6ba20cbf65`) CHANGES_REQUESTED, 1 blocking finding, not introduced by the corrections. The approval of AXI-033 stands, with this round's changes to `journal.go` and `history.go`.

H1 is resolved; F1-F12 and G1-G5 did not return.

| Id | Task | Sev | Blocking | Category | Phase | Finding |
|---|---|---|---|---|---|---|
| I1 | 034 | P2 | yes | correctness | design | Present since round 1. After a gate is reopened and closed again, the completed plan of the previous closure still passes `check` and `record` and frees the claims, without the reopening, the new findings and the restore proposal. The automatic draft refuses to replace that plan and only warns |
| I2 | 034 | P3 | no | integrity | implementation | A measure put back by hand after the record of the draft is not noticed (writes are) |
| I3 | 034 | P3 | no | contract | implementation | `retrospective plan` with the lock held exits 1, the other writers 3; not documented |
| I4 | 033, 034 | P3 | no | testing | verification | No test fails when `Log` does not take the lock, or when a new draft does not reset `late` |

Suggested corrections: refuse a final plan when its gate changed after the record of the draft, and point to `plan --replace` (I1), with a test that starts from a completed plan and one where later work in other milestones leaves the plan valid; treat a measure of an earlier revision after the record as late (I2); exit 3 (I3); two tests (I4).

The reviewer ran every check (exit 0), 14 mutations (11 killed; I4 and a guard on a state believed unreachable survive) and the H1 bypass in six forms. Not checked: native Windows and macOS, shallow clones, merged journals, a real kill.

## Outcome

D007: H1 is resolved and no correction introduced a blocking finding, but the open blocking findings did not go down (1 before, 1 after). The task is blocked, as for M7-SKILLS round 3, and the product owner decides on round 5. Until then, run `retrospective plan --replace` after closing a gate again.
