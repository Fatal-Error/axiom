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
