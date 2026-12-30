# AXI-032 evidence

Code commit: `d01a50f` (branch axiom/m7-contracts). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (1s) |
| vet-darwin | exit=0 (1s) |
| selftest | exit=0 (9s) |
| race | exit=0 (13s) |

Round 3.

- AC01: `TestTypedEvidence`, `TestStructuredFindings`, `TestLockRefusals`, `TestLockDivergenceBlocksWritesUntilApproved`.
- AC02: the last one in Macro, `TestMicroSkillLock` in Micro, `TestLockBindsEachTaskToItsSkill`, `TestLockRecovery`, `TestLockIgnoresFinishedTasks`, `TestImportPlanUnderSkillLock`.
- AC03: compared with the released 0.2.2 on this version: 30 commands on a clone of this repository (Macro and Micro), and init, import, validate, status, ready, doctor and brief on a new project. Same exit codes, output, files and Micro fingerprint, times and identifiers aside. Lite: `test_governed_trackers_are_not_written`.
- N1: `test_hand_written_plan_may_omit_optional_lists` (missing or null lists; approve, claim, new --cancel) passes with the Lite tracker of 0.2.2 and with this one, and fails with the one of round 2.
- N2: `TestSkillsResolveIgnoresConfigWithStack`. N3: contract and design updated. `skill_errors` of `brief` now has a test (in `TestMicroSkillLock`).
- Mutations of rounds 1 and 2 (23) not repeated: the only checks touched are `governed` in Lite and the source of the stack in `skills resolve`.
- D009: the transitions of this task use the tracker of its `base_sha`.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.
