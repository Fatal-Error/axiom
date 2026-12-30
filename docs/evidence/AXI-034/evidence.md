# AXI-034 evidence

Code commit: `c8fba93` (branch axiom/m7-retro). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (1s) |
| vet-darwin | exit=0 (1s) |
| vet-windows | exit=0 (2s) |
| selftest | exit=0 (9s) |
| race | exit=0 (21s) |

Round 5 (review-round4.md and D014):

- AC01: a final plan is refused (`retrospective.outdated`) when a task of its milestone changed after the draft (I1): TestPlanOfAnEarlierClosureIsRefused starts from a completed and recorded plan, reopens and closes the gate again; later work in another milestone leaves the plan valid; TestRandomPartialHistories checks both directions on random histories. A measure put back after the record of the draft is noticed (I2, TestLastDraft).
- AC02, AC03: unchanged, same tests as before.
- AC04 (reworded by D014): while a retrospective is due, claims of later milestones and of milestones never started are refused, and so is the approval of a new Micro plan, in the Go CLI and in tasks.py; running plans go on (TestDueRetrospectiveHoldsWhatHasNotStarted, TestDueRetrospectiveHoldsANewMicroPlan, test_new_plan_waits_for_a_due_retrospective). The second half of D014, a decision on every proposal, is AXI-036-AC04. `retrospective plan` exits 3 when the lock is held and 4 in a secondary worktree (I3), and the test holds the lock (I4).
- AC05: `axiom retrospective check` on M2 and M6: valid, exit 0.
- 13 mutations of the new code, 13 killed.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
