# AXI-034 evidence

Code commit: `746bf9c` (branch axiom/m7-retro). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (1s) |
| vet-darwin | exit=0 (1s) |
| selftest | exit=0 (8s) |
| race | exit=0 (21s) |

- AC01: `TestCheckPlan` (a complete plan passes; five alterations of the measured part, causes on missing data, unknown metrics and fourteen incomplete plans are refused).
- AC02: `TestMetricsOfACompleteHistory`, `TestMetricsOfPartialAndEmptyHistories`: a value not observed is null with a reason, a partial count of zero too, a partial count above zero is declared a lower bound.
- AC03: `TestRestoreIsProposedWhenQualityWorsens`: for reopened tasks, missing checks and blocking findings at the gate; removing the proposal is refused; no proposal without a quality loss.
- AC04: from the command line on a project made by `axiom init`: `TestRetrospectiveStartsWhenAGateCloses`, `TestFailedDraftKeepsTheClosure`; `TestRetrospectiveHoldsTheNextMilestone`, `TestReopenedGateNeedsANewRetrospective`, `TestRetrospectiveIsOptIn`, `TestRetrospectiveStateIsValidated`; Lite: `test_gate_that_starts_a_retrospective_is_closed_by_the_go_cli`, `test_governed_trackers_are_not_written`. Enabled in this repository by an explicit commit. Protocol: Autonomy, Retrospective, identical in this repository, in the template and in the Lite generator.
- AC05: `.axiom/retrospectives/M2.json` and `M6.json`, computed from the real history at revision 234; `axiom retrospective check` exits 0 on both. Causes checked in the commits they name. Not recorded in the tracker: this task is governed by the tracker of its base (D009).
- `TestPlanIsStableAndNotOverwritten`: the measured part of a plan can be computed again after the history went on.
- Mutations, one at a time in separate copies: 18, all make a test fail. Two survived at first (comparison with a later milestone, waiting before the milestone began) and got a test.
- Compatibility: on a tracker without the new field, 30 commands compared with the released 0.2.2 give the same exit codes, output, files and Micro fingerprint. With the field, 0.2.2 refuses to load the tracker (documented).
- Limitations: a check needs the same Git history (not a shallow clone). M2 and M6 had no journal, so most of their metrics are partial or missing, and are reported so.

Round 2, corrections of `docs/evidence/M7-RETRO/review-round1.md`:

- F1: `TestCheckRefusesAmbiguousKeys` (keys repeated or spelled otherwise, in every part of the plan).
- F2: `TestPlanPath`, and `TestFailedDraftKeepsTheClosure` from the command line with a milestone named `v1.0`, up to the claim in the next one.
- F3, F4: `TestGapHidesEveryTaskUntilSeenAgain`, `TestSnapshotClosesAGap`. The change is in `internal/process/history.go`, delivered by AXI-033.
- F5: `TestPartialTimesAreNotCompared`. F6: M6.json corrected; both plans computed again, metrics unchanged.
- F7, F8, F11: `TestPlanIsStableAndNotOverwritten` (malformed line and unreadable commit added later, clock set back, symlinked directory). F9, F10: `TestReviewsOfOneRound`. F12: stated in the contract.
- F13 stays as a follow-up: the recorded SHA-256 is not verified again by `validate` or `doctor`.
- Mutations of the corrections: 18, all make a test fail; one survived at first and got a test.

Round 3 (authorized by the product owner), corrections of `docs/evidence/M7-RETRO/review-round2.md`:

- G1, G3: the journal is cut by position (in round 3 with a count in the plan, replaced in round 4); clocks and equal seconds no longer matter. `TestRetrospectiveStartsWhenAGateCloses` (measure closed right before `done`), `TestPlanIsStableAndNotOverwritten` (clock set back).
- G2: a task already begun when first seen has an unknown past. `TestRandomPartialHistories`.
- `TestRandomPartialHistories`: 48 random histories with lost revisions, imports at revision 0 or 1 and measures, compared with the whole history: complete metrics are the true ones, lower bounds are never higher, a plan drafted midway is computed again identically. It found two more defects, corrected: a measure at revision 0 was unreadable, and a task with lost revisions and no review seen was not counted as missing in the review metrics.
- A phase with a start and no end, or the opposite, is no longer complete: `TestHalfMeasures`.
- G4: `TestDelayWithAnUnknownBeginning`. G5: summaries of M2.json and M6.json; metrics unchanged.
- Mutations of the corrections: 10, all make a test fail.

Round 4 (solution proposed and authorized by the product owner), correction of `docs/evidence/M7-RETRO/review-round3.md`:

- H1: every draft is recorded in the journal with milestone, revision and SHA-256 of its measured part, and `check` starts from the last record instead of a number written in the plan. `TestPlanIsBoundToItsDraft`: plan drafted on a shortened journal, then the journal made whole (`unrecorded`), whole with the record appended, or with the lost lines after the record (`history_changed`); an earlier draft put back is refused; earlier records stay. `TestLastDraft`.
- `TestRandomPartialHistories` now uses the real draft and the real check.
- `internal/store/journal.go` (AXI-033): new event `draft`; `Measure` and the draft share the write under the lock.
- `.axiom/journal.jsonl` of this repository now exists, with the records of the drafts of M2 and M6; their metrics are unchanged.
- H2 and H3 stay as follow-ups.
- Mutations of the correction: 9, all make a test fail; two survived at first (records of another milestone or of the interim plan) and got a test.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
