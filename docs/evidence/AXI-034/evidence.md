# AXI-034 evidence

Code commit: `8d02a9c` (branch axiom/m7-retro). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (2s) |
| vet-darwin | exit=0 (3s) |
| vet-windows | exit=0 (3s) |
| selftest | exit=0 (16s) |
| race | exit=0 (37s) |

Round 6 (review-round5.md):

- AC04: a due retrospective holds every milestone with no task ever claimed, wherever it is in the list, and no running one (K1, TestDueRetrospectiveHoldsWhatHasNotStarted, with a running milestone after the closed one). A new Micro plan is not approved, a running one goes on (TestDueRetrospectiveHoldsANewMicroPlan, test_new_plan_waits_for_a_due_retrospective). `handoff` says the same rule (K2). The decision on every proposal (second half of D014) is AXI-036-AC04.
- AC01: a final plan is refused (`retrospective.outdated`) when a task of its milestone changed after the draft (TestPlanOfAnEarlierClosureIsRefused, TestRandomPartialHistories); late writes and measures are noticed (TestLastDraft).
- AC02, AC03: unchanged, same tests as before.
- AC05: `axiom retrospective check` on M2 and M6: valid, exit 0.
- Mutations: 13 of round 5, and 4 of the new condition.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
