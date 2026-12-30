# M7-RUN — review round 3

Reviewer: block-reviewer-m7-run-3 (fresh context, level DEEP). Round `dac8791f6ba2..417cd2a89570`, block from `df8e6eb74623`.
Verdict: AXI-035 (`da5cf7edf2ea`) APPROVED, no findings; AXI-036 (`417cd2a89570`) CHANGES_REQUESTED for H1.

| Id | Task | Sev | Blocking | Category | Phase | Introduced by this round | Finding |
|---|---|---|---|---|---|---|---|
| H1 | 036 | P2 | yes | integrity | design | yes, regression of F4 and G2 across milestones | The team of a later retrospective reverses what a person chose (keep, or a rollback) on the level of the same tasks |
| H2 | 036 | P3 | no | design | design | yes | When only a person may choose the proposed option, a team that votes `keep` closes the change for good |
| H3 | 036 | P3 | no | integrity | design | yes | Reopening the gate drops the votes already cast, and a new team votes again |
| H4 | 036 | P3 | no | design | implementation | yes, F7 again | A team lowers reviews while another retrospective asks to restore the previous policy |
| H5 | 036 | P3 | no | documentation | implementation | yes | `touches` is not needed on a recalibration, but AC02 and the skill say so; `waiting` is shown in a SUPERVISED run; `--new null` is accepted |
| H6 | 036 | P3 | no | testing | verification | yes | Five surviving mutants: rollback of an agent in `TakesPart`, voter ids in `process.agents`, reserved id `new`, `gates_reopened` in `ready` and `handoff` |

The reviewer ran every check (exit 0), compared old and new binaries on projects without the new fields (same results) and made 45 mutations: 38 killed, 5 survived (H6), 2 without effect. Not checked: native Windows and macOS, interrupted writes, expiry during a vote, a real team of agents.

## Outcome

The limits set by the product owner apply: a resolved finding came back, and D015 does not say whether a later team may reverse a person. AXI-036 is blocked until the owner decides.
