# AXI-035 evidence

Code commit: `7e2a7ba` (branch axiom/m7-run). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (2s) |
| vet-darwin | exit=0 (2s) |
| selftest | exit=0 (10s) |
| race | exit=0 (92s) |

Acceptance criteria (round 3, review-round2.md and D015):

- AC01: TestRunNeedsItsAuthorizations, TestAuthorizationIsApprovedByAnotherPerson, TestInvalidAuthorizationHoldsTheRun, TestApproverDoesNotWorkUnderTheRun, TestProcessStateIsValidated. Names given as agents are in `process.agents`: they approve no authorization and end no run, also after a revocation; the owner removes a wrong name (G1, G6, TestAgentsDoNotActAsPersons).
- AC02: TestRunScopeAndRecovery, TestRunFromTheCommandLine.
- The Lite tracker refuses to write a tracker with `process` (scripts/test_tasks.py).
- Limitation: names are declared, so an agent that signs as somebody else is not recognized (docs/CLI-CONTRACTS.md).

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
