# M7-GATE review, round 3 — CHANGES_REQUESTED

Reviewer `reviewer-gate-3` (fresh context, compiled `review-go` 1.0.0), DEEP. Range `f3219e2..54636c7`, corrections `96dfe4c..54636c7`, milestone audited from `329a120`. Summary of the report by the coordinator; findings also in `findings-round3.json`.

H1-H4 resolved, G1-G7 not back. D019 checked point by point: one central check for the seven decisions in the Go CLI, an explicit list that no command changes or loses, forged identities refused, 0.2.2 trackers unchanged, tests for the four groups, verified identity only proposed.

- **I1, P2, blocking, introduced by the correction** (`internal/lifecycle/people.go`, `Release`): in Micro, `approve --by ada`, `claim --owner ada`, then the plan changes: `approve` refuses because ada works on a task, `release` and `block` because the plan is not approved, `new --cancel` because a claim is live. 0.2.2 accepted the second approval. Tried by the reviewer on a copy: letting `release` pass on a changed plan opens the way and still refuses claims before the approval; `TestMicroPlanChangeNeedsNewApproval` pins the refusal and would change.
- **I2, P2, blocking, older** (`scripts/tasks.py`, `do_approve`): with a list and a known agent in the Macro backlog, the Lite tracker records the approval of that agent, and the Go CLI then lets it claim. The guide says Lite refuses such a tracker; it does not. The reviewer notes that the owner may judge this severity differently: Lite is superseded.
- **I3, P2, not blocking** (`internal/lifecycle/micro.go`, `macroTracker`): the list is ignored when `tasks.json` is unreadable, the field is null or misspelled, or a commit before the list is checked out. **I4, P3**: three surviving mutations. **I5, P3**: a rollback to stricter reviews by others does not count as stepping in. **I6, P3**: HANDOFF.

AC01 not met because of I1, AC02 because of I2, AC03 met for the interim part. Audit: AXI-029..AXI-037 approved at their heads and integrated, no new dependency, no tag or push, nothing personal.

Run by the reviewer, exit 0: gofmt, go vet (three systems), `go test -race -count=1 ./...`, `verify.py`, `test_guides.py`, `test_dist.py`, `test_init_gate.py`, distribution with the same six hashes, e2e (six tests). 18 mutations: 14 killed, 3 survived (I4), 1 did not compile. Not checked: native Windows and macOS, PowerShell, interrupted writes, a real voting team, whether declared names, tokens and approvals are true.

## Coordinator

The correction introduced a blocking finding: one of the limits set by the owner for these rounds. Blocked under D007 for the owner.
