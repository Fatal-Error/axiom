# AXI-036 evidence

Code commit: `c6de9fb` (branch axiom/m7-run). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-darwin | exit=0 (1s) |
| vet-windows | exit=0 (1s) |
| selftest | exit=0 (9s) |
| race | exit=0 (16s) |

Acceptance criteria (round 3: D015 and review-round2.md):

- AC01: TestTeamVotes, TestDecisionsFromTheCommandLine (who chose, run, authorization, rule, votes, option, before, after, reason, metrics, policy version).
- AC02: TestTeamLimits, TestTeamVotes (`touches`), TestRecalibrationIsStrict; for a person too: TestAPersonChooses.
- AC03: TestRollbackLimits, TestTeamVotes.
- AC04: TestAPersonChooses, TestAPersonStillTakesPartAfterReopening, TestReopenedGateStillHoldsNewPlans, TestDueRetrospectiveHoldsWhatHasNotStarted, TestDueRetrospectiveHoldsANewMicroPlan, test_new_plan_waits_for_a_due_retrospective (Lite).
- AC05: TestVotingRules, TestTeamVotes, TestDecisionsFromTheCommandLine (`config`, `convene`, `vote`).
- Findings of round 2: G1 `record --person` and `process.agents`, corrected by the owner (TestAPersonRecords, TestAgentsDoNotActAsPersons); G2 options and metrics are copied in the tracker at `record`, so the file is not needed (TestAPersonChooses); G3 a rollback records whether a person did it; G4, G5 once a person takes part the rest of that retrospective is theirs, also after a reopening (TestAPersonStillTakesPartAfterReopening); G7 `gates_reopened`; G8 covered or removed with the old code.
- 37 mutations of the new rules, 37 killed. `retrospective check` of M2 and M6: exit 0.
- race and the mutations ran with temporary files in memory (TMPDIR on tmpfs), because another job was using the disk.
- Limitations: names, `touches` and who is behind the id of a voter are declared, and Axiom cannot verify them; the votes and their reasons stay in `tasks.json` and Git. Axiom starts no agent.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
