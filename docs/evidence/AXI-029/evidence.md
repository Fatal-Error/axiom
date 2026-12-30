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

- F1: `scanner` in `parse.go` refuses every heading form, fence and HTML that could hide or imitate a section; metadata is one plain line. `TestRefused` has 20 new cases, `TestAllowedMarkdown` keeps ordinary Markdown valid.
- F6, F7, F11, F13: encoding, key, dot-file and cache tests (`TestDeepRequirementsStayFast`).
- F15: the seven mutations named by the review were applied one at a time: each now makes a test fail (the cache one by timeout).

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

- G1, G2: `hidden` refuses every character Go trims but Markdown keeps; open fences in metadata and HTML outside inline code are refused (new cases in `TestRefused`). G4: repeated titles. G5: nested keys. G6: autolinks and comments in inline code allowed (`TestAllowedMarkdown`).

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

- H1 (scanner), H3, H4: backticks whose pairing is uncertain, also across lines, no longer hide HTML; titles are plain text, unique and not reserved (new cases in `TestRefused`).
- Seven mutations of the round 4 changes across the block, one at a time: each makes a test fail.

selftest = the checks of `scripts/verify.py` (tracker validate and every test of `scripts/test_tasks.py`), one process per test. race = `go test -race ./...` with GORACE=atexit_sleep_ms=100 (the default second per process only delays exits; the gate uses the default).
