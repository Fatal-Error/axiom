# AXI-036 evidence

Code commit: `45cd19c` (branch axiom/m7-run). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-darwin | exit=0 (1s) |
| vet-windows | exit=0 (1s) |
| selftest | exit=0 (8s) |
| race | exit=0 (34s) |

Acceptance criteria:

- AC01: TestAdaptiveRunAppliesAndRollsBack (the decision holds run, authorization, before, after, reason, metrics and policy version), TestDecisionsFromTheCommandLine.
- AC02: TestApplyStaysWithinItsLimits (gate, started, closed, unknown and repeated tasks, class, risk, scope, unmet, unmeasured and unknown criteria, other kinds of change, revoked authorization, stopped run, altered plan: nothing changes, the proposal stays pending and the run active), TestApplyReadsTheRecordedPlan (partial metric, quality got worse, a run that is not adaptive), TestRecalibrationIsStrict (FAST, unknown or ambiguous fields). Acceptance criteria and mandatory checks cannot be named by a recalibration: any other field is refused.
- AC03: TestAdaptiveRunAppliesAndRollsBack, TestRollbackLimits.
- AC04: TestEveryProposalIsDecidedByAPerson, TestDueRetrospectiveHoldsWhatHasNotStarted, TestDueRetrospectiveHoldsANewMicroPlan, test_new_plan_waits_for_a_due_retrospective (Lite); `status`, `ready` and `handoff` in TestDecisionsFromTheCommandLine.
- Follow-up K3 of M7-RETRO resolved: an approved Micro plan with no task ever claimed does not count as running.
- 27 mutations of the new code, 27 killed.
- Limitation: category and risk are part of the plan and are declared there; who writes the plan chooses them.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
