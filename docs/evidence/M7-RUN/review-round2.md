# M7-RUN — review round 2

Reviewer: block-reviewer-m7-run-2 (fresh context, level DEEP). Corrections `89b009d83cf4..dac8791f6ba2`, block from `df8e6eb74623`.
Verdict: AXI-035 (`f4a8a2cc59b9`) CHANGES_REQUESTED for G6 (G1 also affects `run authorize`); AXI-036 (`dac8791f6ba2`) CHANGES_REQUESTED for G1-G5.

F1-F8 are resolved in their original form.

| Id | Task | Sev | Blocking | Category | Phase | Introduced by round 1 corrections | Finding |
|---|---|---|---|---|---|---|---|
| G1 | 036, 035 | P2 | yes | correctness | design | yes | A person who once recorded a retrospective counts as an agent for good: the only owner can neither decide nor delegate, and new plans stay held |
| G2 | 036 | P2 | yes | integrity | implementation | yes | A refusal made while the plan file is lost or altered keeps no content: the same move proposed later is applied |
| G3 | 036 | P2 | yes | integrity | implementation | yes | A rollback by the owner is forgotten when the owner later records a retrospective: the author is judged with today's state |
| G4 | 036 | P2 | yes | security | design | no | An adaptive run lowers again a review that a person has just raised |
| G5 | 036 | P2 | yes | security | design | no | Reopening the gate forgets who proposed, who can then approve the same proposal |
| G6 | 035 | P2 | yes | security | design | no | Another agent known to the tracker ends the run, also after the owner revoked it |
| G7 | 036 | P3 | no | contract | implementation | yes | `status`, `ready` and `handoff` do not show a gate reopened too early |
| G8 | 036 | P3 | no | testing | verification | yes | Three surviving mutants: revoked authorizations in `IsAgent`, direction of the move in `settledByPerson`, `proposed_by` in validation |

The reviewer ran every check (exit 0), compared old and new binaries on projects without the new fields (same results) and made 21 mutations: 15 killed, 3 survived (G8), 3 not compiled. Not checked: native Windows and macOS, interrupted or concurrent writes of the new commands.

## Outcome

D007: corrections introduced blocking findings (G1-G3) and the open ones went from 5 to 6. The tasks are blocked and the product owner decides.

Common cause of G1, G3, G5, G6 and of F3, F5 in round 1: the core infers who is a person from the names it has seen as agents. Proposed: the project declares who decides (`execution_policy.approvers`, changed only by the owner in an explicit commit); only those names approve, decide, lower reviews by rollback and end a run. G2: keep the content of each proposal in the tracker at `record`. G4: the last word of an approver on the level of a task holds for adaptive runs.
