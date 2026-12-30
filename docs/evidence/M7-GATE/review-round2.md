# M7-GATE review, round 2 — CHANGES_REQUESTED

Reviewer `reviewer-gate-2` (fresh context, compiled `review-go` 1.0.0), DEEP. Range `f3219e2..96dfe4c`, corrections `a244be1..96dfe4c`, milestone audited from `329a120`. Summary of the report by the coordinator; findings also in `findings-round2.json`.

G1-G7 resolved, each reproduced by the reviewer; no defect introduced by the corrections. None of the new findings comes from them.

- **H1, P2, blocking** (`internal/lifecycle/run.go`, `person`; `decision.go`): the skill lock refuses `process.agents`, `state_owner` and the owners of unfinished tasks; the other commands refuse only `process.agents`. Reproduced, nobody signing with the name of another: `coordinator` authorizes an AUTOPILOT run of `coder`, whose team lowers two tasks from DEEP to STANDARD with no person involved; `coordinator`, or a worker with a claim, ends a run whose authorization the owner revoked, and claims resume. The reviewer notes that the owner could instead accept it as a recorded decision: the contract defines `agents` narrowly.
- **H2, P2, not blocking** (`internal/lifecycle/micro.go`): the same for the approval of a Micro plan. **H3, P3**: blank names. **H4, P3**: a refusal of the lock without a test.

AC01 met: same hashes, six e2e tests, full suite, Lite tests, vet. AC02 not met because of H1. AC03 met for the interim part. The lock approved by the owner holds; 0.2.2 trackers and the Lite tracker give the same results. Audit: AXI-029..AXI-037 approved at their heads, 57 SHAs and artifacts resolve, nothing personal, no push or release.

Attacks refused: agents and seats as approvers in any case and spacing, imports that carry authorizations, reopening outside the run, edits after the record of a retrospective, evidence of the wrong type or place, `done` after a rewritten history, locks from another worktree, 10 concurrent locks. 16 mutations, 15 killed, one survived (H4).

Run by the reviewer, exit 0: gofmt, go vet (three systems), `go test -race -count=1 ./...`, `verify.py`, `test_guides.py`, `test_dist.py`, `test_init_gate.py`, distribution and e2e. Not checked: native Windows and macOS, PowerShell, interrupted writes, a real voting team, whether declared tokens and approvals are true.

## Coordinator

One blocking finding was resolved and one was found: the number of open blocking findings did not go down, and the correction needs a decision on who counts as a person. Blocked under D007 for the owner.
