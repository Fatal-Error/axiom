# AXI-036 evidence

Code commit: `7657466` (branch axiom/m7-run). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-darwin | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (0s) |
| selftest | exit=0 (10s) |
| race | exit=0 (11s) |

Acceptance criteria (round 2, review-round1.md):

- AC01: TestAdaptiveRunAppliesAndRollsBack, TestDecisionsFromTheCommandLine.
- AC02: TestApplyStaysWithinItsLimits, TestApplyReadsTheRecordedPlan, TestRecalibrationIsStrict. An adaptive run does not apply what a person refused, postponed or rolled back, also when it is proposed again under another name (F1, F4, TestDecisionOfAPersonLasts, TestWhoSettledAProposal), nor lowers reviews while any proposal to restore a previous policy is undecided (F7, TestRequiredChangeIsDecided).
- AC03: TestAdaptiveRunAppliesAndRollsBack, TestRollbackLimits; whoever proposed a change is an agent also for `rollback` (F3, TestAgentsAreNotPersons).
- AC04: TestEveryProposalIsDecidedByAPerson, TestDueRetrospectiveHoldsWhatHasNotStarted, TestDueRetrospectiveHoldsANewMicroPlan, test_new_plan_waits_for_a_due_retrospective (Lite). A recorded retrospective is not recorded again (F1); a gate reopened before its retrospective is concluded keeps holding new plans (F2, TestReopenedGateStillHoldsNewPlans).
- F6: TestRequiredChangeIsDecided, TestProposalsIncludeTheRequiredOnes, TestImportPlanAddsTodoTasksOnly.
- 17 mutations of the corrections, 17 killed, besides the 27 of round 1.
- Limitation: category and risk are part of the plan; who writes the plan chooses them.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
