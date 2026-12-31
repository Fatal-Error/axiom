# MT-003 — gate evidence, code and documents at `6edb1ddbdef5f352216b5e3ce2d7b83ca4e868af`

Linux amd64, Go 1.27.4, portable PowerShell 7.7.1.

| Check | Result |
|---|---|
| gofmt; go vet for linux, windows, darwin; `go test -race ./...` (Go sources unchanged: partly from the cache) | exit 0 |
| `scripts/verify.py` (tracker, 33 tests of Lite) | exit 0 |
| `tests/test_dist.py`, `tests/test_init_gate.py`, `tests/test_guides.py` | exit 0 |
| e2e with the installed 0.3.0, the released 0.2.2 and a clone of Gatling | 7 PASS, 0 SKIP |
| `tests/test_windows_kit.py` with PowerShell 7: package built, unpacked, run, with provoked failures | 7 tests, exit 0 |
| `git diff 7d81b32 -- cmd internal templates install scripts go.mod e2e` | empty: the product did not change |
| `axiom.exe` amd64 `9cd3face…02ff`, arm64 `ffde333a…8eef` | the same bytes as before this work |

Corrected here, with a test each: F9 and F10 (MT-001), F6, G1, G2, G4 (MT-002). Two mutations, caught: Axiom's Git with the settings of the user, PATH in the results.

| Criterion | Result |
|---|---|
| MT-003-AC01 | PASS, as far as Linux allows |
| MT-003-AC02 | PASS |
| MT-003-AC03 | PASS when the review of this gate approves |

NOT_RUN: native Windows (PowerShell 5.1, RUN.cmd, install.ps1, the `.exe` files, the registry, SmartScreen, Smart App Control), arm64, macOS. The owner runs the package.
