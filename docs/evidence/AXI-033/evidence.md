# AXI-033 evidence

Code commit: `7b7d0a3` (branch axiom/m7-retro). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (1s) |
| vet-windows | exit=0 (1s) |
| vet-darwin | exit=0 (1s) |
| selftest | exit=0 (8s) |
| race | exit=0 (17s) |

- AC01: `TestEveryTransitionIsJournaled` (nine kinds of transition, one event per revision, none for a refused one), `TestInterruptedWriteLeavesOneStep` (real process stopped between journal and tracker), `TestConcurrentWritersJournalOnce` (12 writers), `TestJournalFailureStopsTheWrite`, `TestHistoryMergesJournal` (malformed line, repeated revision, event never written), `TestPairMeasures`, `TestMeasure`.
- AC02: `TestHistoryFromGitOnly`; `TestHistoryOfThisRepository` on the real history up to revision 168: 97 revisions observed, 71 reported as unobserved, 9 rounds of requested changes. The design counted 98 snapshots because it included revision 0.
- Nine mutations, one at a time in separate copies: each makes a test fail.
- Limitation: the Lite tracker, which governs this repository until AXI-037, writes no journal.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
