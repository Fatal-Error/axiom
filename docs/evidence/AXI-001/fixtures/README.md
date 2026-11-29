# AXI-001 — Fixture sintetiche (lock, evidenza obsoleta, review)

Ogni fixture è un caso sintetico riproducibile su repo temporaneo con `scripts/tasks.py` del bootstrap. Nessun dato reale, nessun segreto.

## 1. Lock contention (`lock-contention-case.sh`)

Due processi concorrenti cercano di scrivere tasks.json nello stesso repo temporaneo; il secondo deve fallire con `another tasks.py write holds the lock`.

Repro: `sh fixtures/lock-contention-case.sh` (POSIX; Windows non testato — vedi R1/R15).

## 2. Evidenza obsoleta (`stale-evidence-case.json`)

Snippet di tasks.json con evidence `head_sha` diverso da `task.head_sha`: reference conta l'evidence in `covered()` (bug), bootstrap la ignora (scripts/tasks.py L122-123). Verifica: `python3 -c "..."` su un repo temporaneo con evidence stale → validate deve rifiutare DONE senza PASS sul head corrente.

## 3. Invalidazione review su rework (`review-invalidation-case.md`)

Sequenza: claim AXI-001 → submit → claim AXI-002 (provvisorio same-block) → submit AXI-002 → review APPROVED AXI-002 → review CHANGES_REQUESTED AXI-001 → AXI-002 review deve essere cleared (invalidate_dependents). Verifica: `python3 scripts/tasks.py brief AXI-002` dopo il rework mostra `review=null`.

## Limitazioni

Fixture non eseguono test automatici nel bootstrap (verify.py non discovers evidence scripts); sono artefatti di audit riproducibili a mano. I test automatici esistenti: `scripts/test_tasks.py` (block lifecycle, rework/CAS, rejected-dependency invalidation).
