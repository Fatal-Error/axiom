# AXI-032 evidence

Code commit: `a67bf93` (branch axiom/m7-contracts). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (1s) |
| vet-windows | exit=0 (1s) |
| vet-darwin | exit=0 (1s) |
| selftest | exit=0 (8s) |
| race | exit=0 (18s) |

Round 2.

- AC01: `TestTypedEvidence`, `TestStructuredFindings`, `TestLockRefusals`, `TestLockDivergenceBlocksWritesUntilApproved`.
- AC02: the last one in Macro, `TestMicroSkillLock` in Micro, `TestLockIgnoresFinishedTasks`, `TestImportPlanUnderSkillLock`.
- AC03: a scenario of 30 commands (Macro and Micro) with the released 0.2.2 and with this build, repeated on this version: same exit codes, output, files and Micro fingerprint; Lite agrees. `TestMicroSkillLock` runs without `axiom init`; `test_governed_trackers_are_not_written`.
- F1: the lock records the implementation and review skill of each unfinished task; a different one, generic fallback included, is a divergence (`TestLockBindsEachTaskToItsSkill`: specialization removed, and moved to another stack).
- F2: tasks added after the lock do not block the others and cannot be claimed until a new lock (`TestLockRecovery`; import after an upgrade with nothing pinned in `TestImportPlanUnderSkillLock`); `--micro approve` refuses a plan with such tasks.
- F4, F5, F6, F7 fixed with tests, except F6 (`brief` uses the same check as `claim`; not covered by a test of its own). F3, F8, F9 documented in `docs/CLI-CONTRACTS.md`.
- 15 mutations in round 1 and 8 in round 2, one at a time in separate copies: each makes a test fail.
- D009: the transitions of this task use the tracker of its `base_sha`.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
