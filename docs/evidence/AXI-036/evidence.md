# AXI-036 evidence

Code commit: `716cbad` (branch axiom/m7-run). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (1s) |
| vet-darwin | exit=0 (1s) |
| selftest | exit=0 (14s) |
| race | exit=0 (23s) |

Acceptance criteria (round 4: D016 and review-round3.md):

- AC01: TestTeamVotes, TestDecisionsFromTheCommandLine (who chose, run, authorization, rule, votes, option, before, after, reason, metrics, policy version).
- AC02: TestTeamLimits, TestTeamVotes (`touches`), TestRecalibrationIsStrict; for a person too: TestAPersonChooses.
- AC03: TestRollbackLimits, TestTeamVotes.
- AC04: TestAPersonChooses, TestAPersonStillTakesPartAfterReopening, TestWhatATeamLeavesToAPerson, TestReopenedGateStillHoldsNewPlans, TestDueRetrospectiveHoldsWhatHasNotStarted, TestDueRetrospectiveHoldsANewMicroPlan, test_new_plan_waits_for_a_due_retrospective (Lite).
- AC05: TestVotingRules, TestTeamVotes, TestWhatATeamLeavesToAPerson, TestDecisionsFromTheCommandLine (`config`, `convene`, `vote`).
- Findings of round 3: H1 the product owner decided that a later milestone may choose otherwise (D016), written in the contracts and tested; H2 a proposal reserved to a person is postponed, not closed (TestWhatATeamLeavesToAPerson); H3 votes cast stay on record when a gate is reopened or a person steps in; H4 no team lowers reviews while a RESTORE-PREVIOUS-POLICY is undecided (TestVotesStayOnRecord); H5 texts, `waiting` and `--new null`; H6 tests added.
- Mutations: 37 of the rules of round 3 (killed then) and 16 of this round, all killed.
- race and the mutations ran with temporary files in memory (TMPDIR on tmpfs).
- Limitations: names, `touches` and who is behind the id of a voter are declared, and Axiom cannot verify them; the votes and their reasons stay in `tasks.json` and Git. Axiom starts no agent.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
