# AXI-006 — Readiness and brief — evidence

Date: 2026-11-29 · Branch: axiom/m1-core · Base: d9f7cb1 (AXI-004+005)

## Commands run and results

| Command | Result |
|---|---|
| `go build ./...` + `go vet ./...` | exit 0 |
| `go test -race ./...` | PASS (domain + store) |
| `go run ./cmd/axiom status --root .` | exit 0, JSON envelope schema_version=1 — counts identical to `python3 scripts/tasks.py status` (rev at submit time; see the tracker for the live value) |
| `go run ./cmd/axiom ready --root .` | exit 0; list identical to `python3 scripts/tasks.py ready` (functional parity) |
| `go run ./cmd/axiom brief --root . AXI-004` | exit 0; spec section identical to Python; mentions: Go matches non-table lines (R12 fix) — extra compat mention vs Python, deliberate documented deviation |
| `go run ./cmd/axiom brief --root . M1-CORE` | exit 0; members + range 9e4f2ce..<head at submit time> (see the tracker for the live value) — parity with the Python block brief |

## Tests (internal/domain/query_test.go)

- SpecSection: anchor as the last line without a trailing newline (R16) does not panic; missing anchor → ""; anchor with trailing newline OK.
- TaskRefs: en-dash range (AXI-001–003), slash (AXI-005/007), single — parity and robustness (R12).
- Mentions: table rows AND non-table prose lines match (R12).
- Ready: ranking P0→P1→P2, milestone, number; provisional only for same-block REVIEW deps (AXI-002 on AXI-001 in REVIEW → provisional); FAST never provisional (R9).
- Brief task/block: content identical to Python; unknown key → error (exit 2).

## R9/R12/R16 — fixes applied

- R9: explicit guard `modeOf(task) != "FAST"` for provisional start.
- R12: tolerant TaskRefs parser (en-dash, slash, mixed); Mentions matches non-table lines.
- R16: SpecSection handles a trailing anchor without a trailing newline.

## Documented JSON payloads

Shapes of status/ready/brief documented in docs/CLI-CONTRACTS.md §"JSON payload per command (AXI-006)" — versioned envelope schema_version=1; errors on stderr with empty stdout, stable exit codes.

## Limitations and blockers

- Go JSON output is stable but distinct from the Python text (versioned envelope, schema_version=1) — functional parity, not byte-identical; the Python bootstrap remains the operational source.
- Native Windows/macOS untested (AXI-005/009).

## Rework after CHANGES_REQUESTED (carver-subagent, mendel-subagent, fermat-subagent — historical snapshot; see the tracker for the live value)

Same fixes as AXI-004 (Load nil task, Ready unknown deps, validate determinism, CLI envelope, path traversal, priority ranking, R9 dedicated test, status counts, Mentions rune-aware). `go test -race -count=2 ./...` PASS. Python parity verified: counts/ready/brief identical (rev at submit time; see the tracker for the live value).
