# M7-CONTRACTS — review round 2

Reviewer: block-reviewer-m7-contracts-2 (fresh context, level DEEP). Range `5ca2e260e984..b9959ae6683f`.
Verdict: AXI-032 CHANGES_REQUESTED (N1). AC01 and AC02 pass, AC03 fails. Blocking findings: 2 in round 1, 1 now.

Round 1: F1, F2, F4-F7 resolved; F8, F9 documented; F3 documented only implicitly (N3).

| Id | Sev | Blocking | Category | Phase | Finding |
|---|---|---|---|---|---|
| N1 | P2 | yes | compatibility | implementation | Lite crashes on every write when hand-written tasks omit `evidence` or `acceptance_criteria`, which 0.2.2 accepts |
| N2 | P3 | no | regression | implementation | `skills resolve --stack S` fails on an invalid config it does not need |
| N3 | P3 | no | contract | documentation | The contract does not say that `memento-v2` is not checked; the design does not mention the skills bound to each task |

The reviewer reran all checks (exit 0), compared 90 commands with 0.2.2 and tried 6 mutations (one survived: no test for `skill_errors` in `brief`). Not checked: native Windows and macOS, comparison of `axiom init` and `import` with 0.2.2.

Measured by the coordinator's harness: tokens and duration not reported for this run.
