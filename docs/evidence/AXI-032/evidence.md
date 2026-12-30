# AXI-032 evidence

Code commit: `ab62315` (branch axiom/m7-contracts). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (1s) |
| vet-darwin | exit=0 (1s) |
| selftest | exit=0 (7s) |
| race | exit=0 (14s) |

- AC01: `TestTypedEvidence` (browser criterion with unit-test, untyped and unknown evidence), `TestStructuredFindings`, `TestLockRefusals` (missing capability, missing specialization), `TestLockDivergenceBlocksWritesUntilApproved` (claim record checked at review and done).
- AC02: the same test in Macro, `TestMicroSkillLock` in Micro, `TestLockIgnoresFinishedTasks`, `TestImportPlanUnderSkillLock`.
- AC03: one scenario of 30 commands (Macro and Micro claim, submit, review with rework, done, brief, validate, doctor on a clone of this repository) run with the released 0.2.2 and with this build: same exit codes, output, files and Micro fingerprint after normalizing times and identifiers; Lite gives the same fingerprint, also with a lock. `TestMicroSkillLock` runs without `axiom init`. Lite refusal: `test_governed_trackers_are_not_written`; 0.2.2 refuses to read a tracker with a lock.
- 15 mutations of the new checks, one at a time in separate copies: each makes a test fail.
- Existing defect found and fixed: three tests of `internal/store` used fixed paths in the temporary directory, so two concurrent suites failed (11 runs of 12, same at the base commit); now 0 of 8.
- D009: this task changes `scripts/tasks.py`; its transitions use the tracker of its `base_sha`.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
