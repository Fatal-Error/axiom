# M7-RETRO — review round 3

Reviewer: block-reviewer-m7-retro-3 (fresh context, level DEEP). Corrections `6864d93b6a55..a024fa59992a`, block from `9b27a0c7ff5d`.
Verdict: AXI-034 (`a024fa59992a`) CHANGES_REQUESTED, 1 blocking finding. The approval of AXI-033 stands, `history.go` included.

G1-G5 are resolved; no regression of F1-F12.

| Id | Task | Sev | Blocking | Category | Phase | Finding |
|---|---|---|---|---|---|---|
| H1 | 034 | P2 | yes | integrity | implementation | Introduced by the correction of G1. `check` does not compare `as_of.journal_lines` with `as_of.revision`: a plan drafted on a shortened journal passes `check` and `record` once the journal is whole again, with findings and rounds missing, tokens wrong but complete, and no mandatory restore proposal |
| H2 | 034 | P3 | no | testing | verification | The random test compares the engine with itself on the whole history: an error common to both is invisible |
| H3 | 034 | P3 | no | correctness | implementation | Two CHANGES_REQUESTED of one reviewer on one task in the same second, with a resubmission between them, count as one round |

Suggested correction of H1: refuse the plan when the journal has a write with revision up to `as_of.revision` after the cut. The reviewer tried it in a copy: the bypass gets exit 5, the existing tests pass, 200 random histories give no false alarm. What remains: a measure made after the last write and cut away cannot be told from a later one.

The reviewer ran every check (exit 0), 17 mutations (13 killed; the survivors are equivalent or concern states the CLI does not produce) and 400 random histories with an independent count of 7 metrics: no false complete metric, and no over-reporting on histories observed from the start. Not checked: native Windows and macOS, shallow clones, merged journals, a real kill.

## Outcome

D007: a correction introduced a new blocking finding (H1), so the task is blocked and the product owner decides on round 4. Blocking findings per round: 4, 2, 1.

Decision (2026-12-30): the product owner proposed to keep track of the initial draft and authorized round 4 with that solution: the draft is recorded in the journal, and `as_of.journal_lines` goes away. It replaces the correction suggested above and also covers the measures added after the last write. Round 4 must cover the journal of AXI-033 again.
