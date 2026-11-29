# AXI-001 — Lista di regressioni prioritizzata (lock, evidenza obsoleta, review + altri)

Priorità: P1 = blocca M1/M2, P2 = da correggere in M1, P3 = miglioramento.

| # | Priorità | Area | Regressione / rischio | Evidenza | Azione |
|---|---|---|---|---|---|
| R1 | P1 | Lock | Windows: msvcrt locking non testato; nessun test multiprocesso nativo | BOOTSTRAP.md, scripts/tasks.py L88-114 | M1: test multiprocesso Windows + Linux (AXI-005) |
| R2 | P1 | Evidence | Reference conta evidenze di head obsoleti in `covered()`; bootstrap fissa ma non ha hash/provenance | reference/memento/tasks.py L101 vs scripts/tasks.py L122-123 | M1: hash SHA-256 artefatto + provenance (AXI-008) |
| R3 | P1 | Review | Nessun controllo di indipendenza reale; review cumulativa non verificata dallo script | reference/memento/tasks.py L382-406, scripts/tasks.py L412-435 | M1: cumulative range esatto + reviewer identity dichiarata e auditabile (AXI-008) |
| R4 | P2 | Claim | claim_id non verificato su submit/review/done (lost update possibile se coordinator perde traccia) | scripts/tasks.py L388-435 | M1: claim fencing (AXI-007) |
| R5 | P2 | Lock | Worktree secondari non writer — bootstrap enforce primary checkout ma non verifica che il branch corrente corrisponda al claim | scripts/tasks.py L88-114, L438-439 | M1: controllo branch corrente == claim.branch (AXI-007) |
| R6 | P2 | Evidence | TOCTOU tra path confinement check e `git cat-file -e`; artefatto non esistente a head può passare il check di file prima del commit | scripts/tasks.py L400-405 | M1: chiusura della finestra TOCTOU + hash SHA-256 dell'artefatto (AXI-005) |
| R7 | P2 | Schema | No strict schema: campi extra non respinti; tipi deboli | scripts/tasks.py L127-229 | M1: DisallowUnknownFields + migrazioni versionate (AXI-004) |
| R8 | P2 | Done | FAST auto-registra SELF_VERIFIED senza verifica che i check siano eseguiti | scripts/tasks.py L437-468 | M1: controllo evidence/test per FAST (AXI-008) |
| R9 | P3 | Ready | FAST provisional start non impedito dal codice (protocollo lo vieta) | scripts/tasks.py L231-245 | M1: enforce FAST no-provisional (AXI-006) |
| R10 | P3 | Status | `invalidate_dependents` clear review ma non reset evidence dei dependent (disallineamento) | scripts/tasks.py L360-374 | M1: reset evidence dependent su invalidazione (AXI-008) |
| R11 | P3 | CLI | Exit code non stabile per machine-readable output; nessun JSON output | scripts/tasks.py main() | M1: exit codes + JSON contract (AXI-002/006) |
| R12 | P3 | Brief | mentions regex fragile su formati DECISIONS/COMPATIBILITY diversi | scripts/tasks.py L255-271 | M1: parser più robusto o formato dichiarato (AXI-006) |
| R13 | P3 | Crash | No backup/restore; no journal di recovery documentato | scripts/tasks.py save() | M1: recovery documentata + backup (AXI-005) |
| R14 | P3 | Git | Nessun ancestry check base_sha vs integration branch oltre is_ancestor(base, head) | scripts/tasks.py L388-410 | M1: ancestry vs main (AXI-007) |
| R15 | P2 | Windows | msvcrt locking su file 'a+b' con byte iniziale '0'; nessun test nativo Windows | scripts/tasks.py L88-114 | M1: test multiprocesso nativo Windows (AXI-005) |
| R16 | P3 | Brief | section() IndexError se anchor è ultima riga senza newline finale | scripts/tasks.py L247-253 | M1: guard one-line o formato dichiarato spec (AXI-006) |
| R17 | P2 | Schema | legacy_done() bypassa controlli review/mode in validate per record v1 DONE | scripts/tasks.py L117-119, L155, L195-209 | M1: rifiuto esplicito o migrazione dei record legacy (AXI-004) |
