# AXI-031 evidence

Code commit: `d0fee1b` (branch axiom/m7-skills). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-darwin | exit=0 (0s) |
| vet-windows | exit=0 (0s) |
| verify.py | exit=0 (30s) |
| race | exit=0 (32s) |

- AC01: `TestBuiltinFamilies` (six valid skills, exact list of `final` sections of the two bases); `axiom skills validate` and the `compile` plan exit 0 on this repository.
- AC02: `TestSelect` (Go specialization, Java fallback with reason, every level equal to the plan's, required specialization, missing capability, browser evidence without a browser), `TestSelectProjectSkills` (project skill, ambiguity, unsupported level), `TestSkillsResolveInMicro` (CLI exit codes, Micro without `axiom init`).

race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run.

## Round 2

Code commit: `5e6a9c4`. Checks run once for the whole block on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (1s) |
| vet-darwin | exit=0 (1s) |
| selftest | exit=0 (7s) |
| race | exit=0 (36s) |

- F3: a skill must descend from the base of its role (`TestProjectSkillsDescendFromTheBase`).
- F4: capabilities and levels of required skills count (`TestRequiredSkillsCount`).
- F12: stack compared in lower case. F14: skill texts mention `--micro`.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test.

## Round 3

Code commit: `4a5f6af`. Checks run once for the whole block on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (0s) |
| vet-darwin | exit=0 (0s) |
| selftest | exit=0 (6s) |
| race | exit=0 (37s) |

- G3: `TestSkillsExplicitRootInsideAnotherRepository`, verified to fail when the regression is put back.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test.

## Round 4

Code commit: `2c811f6`. Checks run once for the whole block on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-darwin | exit=0 (0s) |
| vet-windows | exit=0 (0s) |
| selftest | exit=0 (6s) |
| race | exit=0 (9s) |

- H2: `resolve` reads the directory given or the current one, `compile` and `validate` the repository root (`TestSkillsExplicitRootInsideAnotherRepository`).

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...` with GORACE=atexit_sleep_ms=100 (the default second per process only delays exits; the gate uses the default).
