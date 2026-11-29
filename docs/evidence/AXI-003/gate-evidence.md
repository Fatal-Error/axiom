# AXI-003 — Gate M0 fondazioni — evidenza

Data: 2026-11-29 · Branch: axiom/m0-gate · Base: 3203beb69c1b (main, AXI-001+AXI-002 DONE)

## Comandi eseguiti e esito

| Comando | Esito |
|---|---|
| `python3 scripts/verify.py` | PASS tracker + selftest (2/2), exit 0 |
| `python3 scripts/tasks.py validate` | OK rev 9: 23 tasks, graph acyclic, requirements sha256 match, policy invariants hold |
| `PATH=.build/toolchain/go/bin:$PATH GOTOOLCHAIN=local GOFLAGS=-mod=readonly go build ./...` | exit 0 |
| `GOTOOLCHAIN=local GOFLAGS=-mod=readonly go vet ./...` | exit 0 |
| `python3 scripts/test_tasks.py -q` (incluso in verify) | 3 tests OK |

## Contratti e matrice verificati

- docs/COMPATIBILITY-MATRIX.md: 12 comandi + 9 transizioni con riferimenti a reference/memento/tasks.py (L251/260/209/282/351/363/382/407/438/448) e scripts/tasks.py — verificati da review indipendente (nietzsche-subagent, APPROVED).
- docs/CLI-CONTRACTS.md: exit code 0–6, envelope JSON versionato (schema_version/command/revision/data), schema tasks.json v2, toolchain pinning Go 1.27.4 locale, licenza NON scelta (D004 aperto).
- go.mod: module axiom, go 1.27.4, zero dipendenze esterne; build riproducibile con GOTOOLCHAIN=local + GOFLAGS=-mod=readonly.

## Limitazioni e blocker

- Bootstrap Python transitorio non è una boundary di sicurezza (docs/BOOTSTRAP.md): lock Windows non testato, no multi-process nativo, no crash durability, no claim fencing, no strict schema, no cumulative review range esatto, no evidence provenance forte — tutti M1 deliverable (AXI-004..008).
- Go build/vet verificati su Linux x86_64 solo; Windows/macOS nativi non testati.
- Licenza NON scelta: resta al proprietario (D004 aperto). Nessuna pubblicazione finché non approvata.
- Review indipendente cumulativa del blocco M0-AUDIT: APPROVED (nietzsche-subagent); review DEEP di questo gate: in corso (questo documento è l'evidenza pre-review).
- Nessun blocker critico: i gap noti sono tutti tracciati come R1–R15 in docs/evidence/AXI-001/regression-list.md e assegnati a M1 (AXI-004..008).

## Risoluzione findings review DEEP (carson-subagent, CHANGES_REQUESTED)

| Finding | Severity | Azione |
|---|---|---|
| legacy_done() non documentato nell'audit | P2 | Documentato in audit-report §17b + regression list R17 + matrice (legacy_done section) |
| section() IndexError edge case | P3 | Documentato in audit-report §17c + regression list R16 |
| binary axiom non gitignored | P3 | rimosso; `/axiom` aggiunto a .gitignore |
| submit state AXI-003 non committato | P3 | commit amministrativo sul branch di gate |
| ready() ranking non documentato | P3 | Documentato in audit-report §17d |

Nessun blocker critico emerso; R1–R17 restano tracciati e assegnati a M1 (AXI-004..008).
