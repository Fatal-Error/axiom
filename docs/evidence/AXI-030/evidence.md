# AXI-030 evidence

Code commit: `fcb7c62` (branch axiom/m7-skills). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-darwin | exit=0 (1s) |
| vet-windows | exit=0 (1s) |
| verify.py | exit=0 (30s) |
| race | exit=0 (34s) |

- AC01: `TestCompileDeterministicAndIdempotent` (two roots byte-identical, second apply writes nothing, manifest content).
- AC02: `TestCompilePreservesForeignAndCustomized`, `TestCompileUpdateBackupAndRollback` (failure injected before each write, tree identical afterwards), `TestCompileRefusesUnsafeTargets`; the existing `internal/project` init tests pass unchanged. `TestSkillsDrift` covers doctor.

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

- F2: the manifest is validated as input (`TestCompileManifestIsInput`: outside, absolute, foreign, repeated and malformed entries).
- F5: CRLF checkout neither rewritten nor treated as customized (same test). F8: `TestSkillsDrift`. F9: `TestCompileAdaptersFollowConfig`. F10: repository root resolved as `init` does.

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

- G1, G2, root cause: `Render` lists the `final` sections and puts them first, base before child, before any text of a child (`TestFinalSectionsComeFirst` renders an open fence and checks the order).
- An explicit `--root` is taken as given.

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

- H1, root cause: `Render` orders `final` sections by author along the inheritance chain and names only base rules before them. `TestFinalSectionsComeFirst` uses both built-in bases with a child that fills every slot as `final`, plus a grandchild.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...` with GORACE=atexit_sleep_ms=100 (the default second per process only delays exits; the gate uses the default).
