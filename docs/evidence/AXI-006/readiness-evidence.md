# AXI-006 — Readiness e brief — evidenza

Data: 2026-11-29 · Branch: axiom/m1-core · Base: d9f7cb1 (AXI-004+005)

## Comandi eseguiti e esito

| Comando | Esito |
|---|---|
| `go build ./...` + `go vet ./...` | exit 0 |
| `go test -race ./...` | PASS (domain + store) |
| `go run ./cmd/axiom status --root .` | exit 0, envelope JSON schema_version=1 — conteggi identici a `python3 scripts/tasks.py status` (rev al momento del submit; vedi tracker per il valore live) |
| `go run ./cmd/axiom ready --root .` | exit 0; lista identica a `python3 scripts/tasks.py ready` (parità funzionale) |
| `go run ./cmd/axiom brief --root . AXI-004` | exit 0; spec section identica a Python; mentions: Go matcha righe non-tabella (R12 fix) — extra compat mention vs Python, deviazione deliberata documentata |
| `go run ./cmd/axiom brief --root . M1-CORE` | exit 0; members + range 9e4f2ce..<head al momento del submit> (vedi tracker per il valore live) — parità con Python block brief |

## Test (internal/domain/query_test.go)

- SpecSection: anchor come ultima riga senza newline finale (R16) non panic; anchor mancante → ""; anchor con newline finale OK.
- TaskRefs: range en-dash (AXI-001–003), slash (AXI-005/007), singolo — parità e robustezza (R12).
- Mentions: righe tabella E prose non-tabella matchano (R12).
- Ready: ranking P0→P1→P2, milestone, numero; provisional solo same-block REVIEW deps (AXI-002 su AXI-001 in REVIEW → provisional); FAST mai provisional (R9).
- Brief task/block: contenuto identico a Python; chiave sconosciuta → errore (exit 2).

## R9/R12/R16 — fix applicati

- R9: guard esplicito `modeOf(task) != "FAST"` per provisional start.
- R12: parser TaskRefs tollerante (en-dash, slash, mixed); Mentions matcha righe non-tabella.
- R16: SpecSection gestisce anchor in coda senza newline finale.

## Payload JSON documentati

Shape di status/ready/brief documentate in docs/CLI-CONTRACTS.md §"Payload JSON per comando (AXI-006)" — envelope versionato schema_version=1; errori su stderr con stdout vuoto, exit code stabili.

## Limitazioni e blocker

- Output JSON Go è stabile ma distinto dal testo Python (envelope versionato, schema_version=1) — parità funzionale, non byte-identica; il bootstrap Python resta la fonte operativa.
- Windows/macOS nativi non testati (AXI-005/009).

## Rework post CHANGES_REQUESTED (carver-subagent, mendel-subagent, fermat-subagent — snapshot storico; vedi tracker per il valore live)

Stessi fix di AXI-004 (Load nil task, Ready unknown deps, determinismo validate, envelope CLI, path traversal, ranking priorità, R9 test dedicato, conteggi status, Mentions rune-aware). `go test -race -count=2 ./...` PASS. Parità Python verificata: counts/ready/brief identici (rev al momento del submit; vedi tracker per il valore live).
