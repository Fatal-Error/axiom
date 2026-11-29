# AXI-004 — Modello dati e validazione — evidenza

Data: 2026-11-29 · Branch: axiom/m1-core · Base: 9e4f2ce (main, M0 completa)

## Comandi eseguiti e esito

| Comando | Esito |
|---|---|
| `go build ./...` (PATH=.build/toolchain/go/bin:$PATH GOTOOLCHAIN=local GOFLAGS=-mod=readonly) | exit 0 |
| `go vet ./...` | exit 0 |
| `go test ./internal/domain/ -v` | 25/25 PASS (valida, repo reale, ciclo, duplicati, baseline alterata, unknown field, legacy DONE, milestone count, anchor mancante, read-only, shape errori, nil task, path traversal, symlink escape, determinismo, mode nil su active, priority invalido) |
| `go run ./cmd/axiom validate --root .` | exit 0, envelope JSON schema_version=1, valid=true, errors=[] |
| `python3 scripts/tasks.py validate` (parità Python vs Go) | OK — entrambi i validatori concordano sul tasks.json reale (rev al momento del submit; vedi tracker per il valore live) |

## Copertura criteri

- AC01 (fixture valide/invalide; cicli, ID duplicati, baseline alterata respinti): test in `internal/domain/validate_test.go` — ciclo DAG, duplicate ID, sha256 mismatch, unknown field, legacy DONE, milestone count, anchor mancante, status invalido.
- AC02 (errori strutturati, nessuna modifica in lettura): `domain.Error{Code, Message}`; test `TestReadDoesNotModifyFile` verifica che bytes di tasks.json restino identici dopo Load+Validate; `TestStructuredErrorShape` verifica code/message non vuoti.

## R17 (legacy_done)

Rifiuto esplicito: record DONE senza execution_mode → errore `legacy.record_rejected` invece di bypass dei controlli review/mode. Nessun record legacy presente oggi (tutti i task portano execution_mode); la migrazione resta manuale e documentata.

## R7 (strict schema)

Decoding con `DisallowUnknownFields` su tasks.json top-level e per ogni task; campi sconosciuti → errore di load. `schema_version` diverso da 2 → errore. Slice vuote normalizzate a non-nil per stabilità della scrittura.

## Limitazioni e blocker

- Solo Linux x86_64 verificato (toolchain locale); Windows/macOS nativi non testati (AXI-005/009).
- Il validatore Go è una parità funzionale del bootstrap Python, non la sua sostituzione: il tracker Python resta la fonte operativa durante M1.
- Nessun comando di scrittura implementato in questo task (claim/submit/review/done restano a AXI-007/008); `axiom validate` è la sola superficie CLI.

## Rework post CHANGES_REQUESTED (carver-subagent, mendel-subagent)

Findings corretti: Load panic su task null (errore strutturato); Ready ignora dipendenze sconosciute (task escluso dalla ready list); output validate deterministico (milestone/gate/block/cycle iterati in ordine stabile, chiavi sortate); envelope di errore vs contratto CLI (errori su stderr, stdout vuoto su fallimento); path traversal requirements_source confinato al root (baseline.path_escape); priorità invalida → schema.priority_invalid; ranking priorità sconosciuta in coda; R9 guard coperto da test dedicato; conteggi status solo statuses consentiti; Mentions rune-aware; exitState morto rimosso.

Test: `go test -race -count=2 ./...` PASS (domain + store). Nuovi test: TestReadySkipsUnknownDependency, TestReadyFastWithBlockNeverProvisional, TestLoadRejectsNullTask, TestValidateRejectsPathTraversal, TestValidateDeterministicOutput.

### Round 2 (mendel-subagent)

Findings corretti: execution_mode nil su task non-DONE → schema.mode_invalid (+ mode_rationale); priority invalida → schema.priority_invalid (fuori dal blocco mode, copre tutti i task non legacy); confinement path via EvalSymlinks root+target + file regolare (symlink escape respinto); messaggio dedicato per ID vuoto; test per ogni caso (25/25 PASS).
