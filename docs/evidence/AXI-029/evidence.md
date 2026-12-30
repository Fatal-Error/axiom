# AXI-029 evidence

Code commit: `f2de1e8` (branch axiom/m7-skills). Linux amd64, Go 1.27.4. Commands run on a clean tree.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (1s) |
| vet-darwin | exit=0 (7s) |
| vet-windows | exit=0 (8s) |
| verify.py | exit=0 (34s) |
| race | exit=0 (44s) |

- AC01: `TestInheritance`, `TestRefused` (21 refusals, each matched by stable code and message), `TestSourceSafetyAndHash`.
- AC02: `TestContractsBeforeExecution`: missing input, missing output, evidence type the skill cannot produce.

race = `go test -race ./...`; vet-* = `go vet ./...` with that GOOS. Limitations: no native Windows or macOS run; no built-in skill yet (AXI-031).
