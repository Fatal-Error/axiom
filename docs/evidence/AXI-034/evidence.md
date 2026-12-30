# AXI-034 evidence

Code commit: `aff097c` (branch axiom/m7-retro). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (1s) |
| vet-windows | exit=0 (2s) |
| vet-darwin | exit=0 (2s) |
| selftest | exit=0 (9s) |
| race | exit=0 (18s) |

- AC01: `TestCheckPlan` (a complete plan passes; five alterations of the measured part, causes on missing data, unknown metrics and fourteen incomplete plans are refused).
- AC02: `TestMetricsOfACompleteHistory`, `TestMetricsOfPartialAndEmptyHistories`: a value not observed is null with a reason, a partial count of zero too, a partial count above zero is declared a lower bound.
- AC03: `TestRestoreIsProposedWhenQualityWorsens`: for reopened tasks, missing checks and blocking findings at the gate; removing the proposal is refused; no proposal without a quality loss.
- AC04: from the command line on a project made by `axiom init`: `TestRetrospectiveStartsWhenAGateCloses`, `TestFailedDraftKeepsTheClosure`; `TestRetrospectiveHoldsTheNextMilestone`, `TestReopenedGateNeedsANewRetrospective`, `TestRetrospectiveIsOptIn`, `TestRetrospectiveStateIsValidated`; Lite: `test_gate_that_starts_a_retrospective_is_closed_by_the_go_cli`, `test_governed_trackers_are_not_written`. Enabled in this repository by an explicit commit. Protocol: Autonomy, Retrospective, identical in this repository, in the template and in the Lite generator.
- AC05: `.axiom/retrospectives/M2.json` and `M6.json`, computed from the real history at revision 221; `axiom retrospective check` exits 0 on both. Causes checked in the commits they name. Not recorded in the tracker: this task is governed by the tracker of its base (D009).
- `TestPlanIsStableAndNotOverwritten`: the measured part of a plan can be computed again after the history went on.
- Mutations, one at a time in separate copies: 18, all make a test fail. Two survived at first (comparison with a later milestone, waiting before the milestone began) and got a test.
- Compatibility: on a tracker without the new field, 30 commands compared with the released 0.2.2 give the same exit codes, output, files and Micro fingerprint. With the field, 0.2.2 refuses to load the tracker (documented).
- Limitations: a check needs the same Git history (not a shallow clone). M2 and M6 had no journal, so most of their metrics are partial or missing, and are reported so.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
