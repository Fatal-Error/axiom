# M7-RUN — review round 4

Reviewer: block-reviewer-m7-run-4 (fresh context, level DEEP). Round `417cd2a89570..b0c255bbc015`, block from `df8e6eb74623`.
Verdict: AXI-036 (`b0c255bbc015`) APPROVED. AXI-035 (`da5cf7edf2ea`, APPROVED in round 3): nothing broken by this round.

H1 is resolved by D016, H2-H6 are resolved. Every acceptance criterion of AXI-036 was exercised from the command line, except unmet or unmeasurable criteria (Go tests).

| Id | Task | Sev | Blocking | Category | Phase | Introduced by this round | Finding |
|---|---|---|---|---|---|---|---|
| J1 | 036 | P3 | no | integrity | design | the guard is new and incomplete | A team can still lower reviews while the retrospective that asks to restore the previous policy is due and not recorded, or its gate is reopened: refuse also while another milestone is in `due` or `reopened`, or narrow the sentence in the contract |
| J2 | 036 | P3 | no | correctness | implementation | yes | Votes kept when a gate is reopened name the run that convened the team, also when they were cast under a later one |
| J3 | 036 | P3 | no | correctness | implementation | yes | `keep` leaves postponed "for a person" also an option that nobody can adopt any more, such as one on a started task |
| J4 | 036 | P3 | no | testing | verification | yes | No test shows that a team may still raise STANDARD to DEEP while a restore is undecided |

Observation: `status` does not list the changes postponed for a person; they are in `process.decisions` and the skill asks the coordinator to report them.

The reviewer ran every check (exit 0), compared old and new binaries on projects without the new fields (same results) and made 24 mutations: 22 killed, 1 survived (J4), 1 without effect. Not checked: native Windows and macOS, interrupted writes, expiry during a vote, a real team of agents.

J1-J4 and the observation are open follow-ups (D007: P3 do not block).
