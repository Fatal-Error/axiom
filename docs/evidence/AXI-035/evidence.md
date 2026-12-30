# AXI-035 evidence

Code commit: `8b78bf3` (branch axiom/m7-run). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-darwin | exit=0 (1s) |
| vet-windows | exit=0 (1s) |
| selftest | exit=0 (8s) |
| race | exit=0 (19s) |

Acceptance criteria:

- AC01: TestRunNeedsItsAuthorizations (start without authorization, scope beyond the authorization or `authorized_milestones`, adaptive without a process authorization, authorization of another agent), TestAuthorizationIsApprovedByAnotherPerson (self approval, other content, short, wrong or already used fingerprint), TestInvalidAuthorizationHoldsTheRun (revoked, expired, requirements changed), TestApproverDoesNotWorkUnderTheRun, TestProcessStateIsValidated (edits by hand).
- AC02: TestRunScopeAndRecovery (everything is read again from the files; claims outside the scope or with a stopped run are refused; resume only by the agent and with valid authorizations; without a run, as before), TestRunFromTheCommandLine (separate commands, `status`, `ready`, `handoff`; no `run` in a project without one).
- The Lite tracker refuses to write a tracker with `process` (scripts/test_tasks.py).
- 22 mutations of the new code, 22 killed.
- Limitation: names are declared, so an agent that signs as somebody else is not recognized (docs/CLI-CONTRACTS.md).

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
