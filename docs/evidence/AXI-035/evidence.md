# AXI-035 evidence

Code commit: `f9a84be` (branch axiom/m7-run). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (1s) |
| vet-linux | exit=0 (1s) |
| vet-darwin | exit=0 (2s) |
| vet-windows | exit=0 (2s) |
| selftest | exit=0 (10s) |
| race | exit=0 (50s) |

Acceptance criteria (round 2, review-round1.md):

- AC01: TestRunNeedsItsAuthorizations, TestAuthorizationIsApprovedByAnotherPerson, TestInvalidAuthorizationHoldsTheRun, TestApproverDoesNotWorkUnderTheRun, TestProcessStateIsValidated. No agent known to the project approves an authorization, not even for another agent (F5, TestAgentsAreNotPersons).
- AC02: TestRunScopeAndRecovery, TestRunFromTheCommandLine. The documents say who can resume, replace and end a run (F8).
- The Lite tracker refuses to write a tracker with `process` (scripts/test_tasks.py).
- Limitation: names are declared, so an agent that signs as somebody else is not recognized (docs/CLI-CONTRACTS.md).

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
