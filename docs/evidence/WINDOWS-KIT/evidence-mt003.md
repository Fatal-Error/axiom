# MT-003 — gate evidence, code and documents at `0ec3972538f7a2c76f1e0b0a1936a5fc9760f0ff` (round 3)

Linux amd64, Go 1.27.4, portable PowerShell 7.7.1.

| Check | Result |
|---|---|
| gofmt; go vet for linux, windows, darwin; `go test -race ./...` | exit 0 |
| `scripts/verify.py` (tracker, 33 tests of Lite) | exit 0 |
| `tests/test_dist.py`, `tests/test_init_gate.py`, `tests/test_guides.py` | exit 0 |
| e2e with the installed 0.3.0, the released 0.2.2 and a clone of Gatling, at `6edb1dd` (product and e2e unchanged since) | 7 PASS, 0 SKIP |
| `tests/test_windows_kit.py` with PowerShell 7: package built, unpacked, run, with provoked failures | 7 tests, exit 0 |
| `git diff 7d81b32 -- cmd internal templates install scripts go.mod e2e` | two test files of `cmd/axiom` (round 2 below); without `*_test.go` empty: the product did not change |
| `axiom.exe` amd64 `9cd3face…02ff`, arm64 `ffde333a…8eef` | the same bytes as before this work |

Corrected here, with a test each: F9 and F10 (MT-001), F6, G1, G2, G4 (MT-002). Two mutations, caught: Axiom's Git with the settings of the user, PATH in the results.

## Round 1 of the review

- G1, blocking: `scripts/test_tasks.py` had never run on Windows and could not pass there. Reproduced with a model of Windows for Python on Linux (no removal of read-only files, no symlinks, CRLF, code page 1252): 32 errors. Below them the model showed a second cause that the review had not seen: a test compares the hash of a text with that of the file it wrote, which on Windows has CRLF.
- Correction: `tests/windows-kit/lite.py` starts those tests and adapts their process only (read-only bit and new attempts when removing, SKIP without the privilege for symlinks, `\n` in the texts they write). `scripts/` does not change, and the tracker under test runs in its own process, not adapted.
- With the model: 33 passed with symlinks; 29 passed and 4 skipped without. The model is now part of the whole run in `tests/test_windows_kit.py`. With code page 1252 one test fails, which is skipped on Windows (`test_names_outside_ascii_do_not_hide_who_decides`).
- G2: notes and facts are hidden before the report becomes JSON, not after. G3: LEGGIMI.
- 6 mutations, each caught: read-only files kept, no second attempt, missing privilege as an error, CRLF in the hashed text, notes not hidden before JSON, PATH filter on the JSON.
- Same class in the Go tests written after the last native run (27 files since 0.2.1): read for symlinks, permissions, shells, absolute paths and line ends; nothing found. That was wrong: see H1.

## Round 2 of the review

- H1, blocking: the helpers `cli` and `cliErr` of `cmd/axiom` read the output of a command only after it ended. A pipe holds 64 KiB on Linux and, by default, 4096 bytes on Windows: four tests written after the last native run print more and would wait until the timeout of 15 minutes.
- Reproduced on Linux with pipes of 4096 bytes: before, `TestRetrospectiveStartsWhenAGateCloses` hangs; after, the whole package passes. `TestDrainHoldsAnyOutput` writes 1 MiB and hangs without the correction on any system.
- The request excludes changes to the behaviour of Axiom in `cmd`. This one is in two `_test.go` files, and both `axiom.exe` keep the same bytes. Leaving the four tests out of the package would have hidden what the owner wants to know.
- Duration: the same 46 tests took 8 to 14 times longer in the native run of 2026-12-09 than here. So the two slowest packages need about 2 minutes each, far from the timeout, and the whole run about a quarter of an hour: corrected in LEGGIMI. It is an estimate.
- H2, P3, suspected: open, see HANDOFF.

The model is not Windows: locks (`msvcrt`), replacement of a file in use and the real code pages are still tried there for the first time.

| Criterion | Result |
|---|---|
| MT-003-AC01 | PASS, as far as Linux allows |
| MT-003-AC02 | PASS |
| MT-003-AC03 | PASS when the review of this gate approves |

NOT_RUN: native Windows (PowerShell 5.1, RUN.cmd, install.ps1, the `.exe` files, the registry, SmartScreen, Smart App Control), arm64, macOS. The owner runs the package.
