# M7-RUN — review round 1

Reviewer: block-reviewer-m7-run-1 (fresh context, level DEEP). Range `df8e6eb74623..89b009d83cf4`.
Verdict: AXI-035 (`af9464d322fc`) CHANGES_REQUESTED for F5; AXI-036 (`89b009d83cf4`) CHANGES_REQUESTED for F1-F4.

| Id | Task | Sev | Blocking | Category | Phase | Finding |
|---|---|---|---|---|---|---|
| F1 | 036 | P1 | yes | integrity | design | Recording the same retrospective again, with one byte more, erases its decisions: a refusal or a rollback of the owner is overridden, an undecided proposal vanishes, the proposer changes name |
| F2 | 036 | P2 | yes | correctness | design | Reopening a gate frees new milestones while its retrospective is due or a proposal is undecided |
| F3 | 036 | P2 | yes | security | implementation | Whoever recorded the proposal can lower reviews with `rollback` |
| F4 | 036 | P2 | yes | security | design | An adaptive run applies a change that a person has just postponed |
| F5 | 035 | P2 | yes | security | design | Agents known to the tracker can approve authorizations for each other |
| F6 | 036 | P3 | no | testing | verification | No test on the decision of `required_changes`, nor on category and risk in `import` |
| F7 | 036 | P3 | no | design | design | An older proposal can lower reviews while a later retrospective asks to restore the previous policy |
| F8 | 035 | P3 | no | documentation | implementation | The design says that only somebody else ends a run, but a new run of the same agent ends the stopped one; `stop` by the owner can be resumed, only `revoke` lasts |

The reviewer ran every check (exit 0), compared old and new binaries on projects without the new fields (same results) and made 22 mutations: 17 killed, 1 not compiled, 4 survived (three are F6, one is redundant). Not checked: native Windows and macOS, interrupted or concurrent writes of the new commands.
