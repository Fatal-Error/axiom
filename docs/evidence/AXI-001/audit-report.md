# AXI-001 — Audit del tracker di riferimento (Memento) e bootstrap Axiom

Data: 2026-11-29 · Branch: axiom/m0-audit · Base: 7f9b39110f07a1a7083a4278e77223d9a0c6db6f
Scope: `reference/memento/` (snapshot, non modificato) vs `scripts/tasks.py` + `scripts/test_tasks.py` + `scripts/verify.py`.

## 1. Contratti funzionali

12 comandi: `validate status ready brief claim submit review done block unblock release reopen`. Lettura (`validate/status/ready/brief`) senza lock; scritture sotto lock esclusivo, validazione pre-scrittura, `revision++`, replace atomico. Nessun comando committa/mergea/push: Git è solo lettura (rev-parse, merge-base, branch, cat-file). Exit code: 0 ok; errore → SystemExit con messaggio `ERROR ...` (non codice numerico stabile — gap per la CLI Go di M1).

## 2. Transizioni di stato

TODO→IN_PROGRESS (claim), IN_PROGRESS→REVIEW (submit), REVIEW→DONE (done), REVIEW→IN_PROGRESS (review CHANGES_REQUESTED), IN_PROGRESS/REVIEW→BLOCKED (block), BLOCKED→TODO (unblock), IN_PROGRESS→TODO (release), DONE→TODO (reopen). Nessuno SKIPPED. `previous_attempts` archiviato su reset; `evidence` resettato su release/reopen/reset (reference: solo in `reset()`; bootstrap aggiunge reset anche in submit).

## 3. Invarianti del dominio

Vedi matrice §Invarianti. Punti critici: baseline SHA-256 requisiti; anchor spec; FAST⇒no block; gate DEEP alone; max_open_blocks=1; DAG acyclic; DONE ⇒ deps DONE + PASS evidence + review head match + reviewer≠owner.

## 4. Gestione delle dipendenze

`dependencies` listato per task; ready = TODO + milestone autorizzata + deps DONE (o same-block REVIEW provisional). `validate` rifiuta ACTIVE con dep non DONE/non-same-block-ACTIVE. Rework transitivo: invalidazione review dei dependent same-block in `invalidate_dependents` (reference L335, bootstrap L360; identico) — propagazione transitiva via frontier loop. Gate non chiude se milestone incompleto (bootstrap: status != DONE; reference: ACTIVE).

## 5. Claim, ownership e concorrenza

`claim` genera uuid4 claim_id, attempt+1, base_sha=HEAD, branch/worktree registrati. Owner è stringa libera (nessun controllo di identità — gap: identità reviewer dichiarata non verificata). Concorrenza: lock esclusivo su file in git-common-dir; bootstrap richiede primary checkout (git-dir == common-dir) per evitare worktree writer. `--expect-revision` CAS per automazione esterna.

## 6. Locking e persistenza atomica

Reference: fcntl.flock (POSIX-only, shortcut documentato) su `memento-tasks.lock` in git-common-dir; lock non aggirabile via worktree (condiviso) ma file non unificati tra checkout — il JSON è per-checkout. Bootstrap: msvcrt/fcntl per piattaforma, `axiom-tasks.lock`, primary checkout enforcement, write temp + chmod preservato + os.replace atomico; validazione pre e post (save). Gap noti: lock Windows non testato; no crash durability test; no fencing token del claim (claim_id è uuid ma non viene verificato su submit/review — una scrittura stale può sovrascrivere uno stato nuovo se il coordinator perde la traccia).

## 7. Revisioni e compare-and-set

`revision` incrementa una volta per write; `--expect-revision N` rifiuta se divergente (CAS). Evidence: reference verifica solo esistenza file; bootstrap verifica confinement + commit a head. Review: bound al submitted head (`--head` match); done richiede review APPROVED sullo stesso head. Gap: nessun controllo che la revisione sia cumulativa su range esatto — il protocollo lo impone ma lo script non lo verifica (M1: cumulative review range esatto).

## 8. Integrità delle specifiche

`requirements_sha256` + anchor `<a id="axi-NNN"></a>` per ogni task; milestone counts vs tasks; spec anchor mancante ⇒ errore. Baseline non modificabile senza resync esplicito (coordinator).

## 9. Evidenze e acceptance criteria

Evidence per criterio: `{acceptance_id, artifact, result, head_sha}`; submit richiede ogni criterio con evidence (REVIEW) o PASS (DONE). Reference: artefatto solo esistente; bootstrap: confinato + commitato a head. Evidence obsoleta: reference NON filtra per head_sha — `covered()` conta evidenze di qualsiasi head (bug potenzialmente rilevante); bootstrap filtra `e["head_sha"] == task["head_sha"]` (scripts L122-123). Gap residuo: evidence non ha provenance forte (chi l'ha creata), no hash dell'artefatto.

## 10. Review indipendenti

Reviewer ≠ owner (claim owner vs reviewer); type per mode (FAST self/block/deep; STANDARD block/deep; DEEP deep); head match. Gate DEEP alone in block. FAST: self-verification SELF_VERIFIED al done, auditato dal gate milestone. Gap: nessun controllo di indipendenza reale (identità dichiarata solo); review cumulativa non verificata dallo script.

## 11. Review blocks

STANDARD/DEEP condividono review_block; max 1 open block; provisional start same-block; invalidazione transitiva su rework. FAST senza block (self + gate audit).

## 12. Milestone gates

Gate = task DEEP alone in review block della milestone; done del gate richiede tutti i task della milestone DONE (bootstrap) / non-ACTIVE (reference). Gate M0 = AXI-003, M1 = AXI-009, M2 = AXI-013, M3 = AXI-017, M4 = AXI-020, M5 = AXI-023.

## 13. Rework, reopen e recovery

Rework: review CHANGES_REQUESTED → IN_PROGRESS + invalidazione dependents; submit ri-aggiunge evidence (bootstrap resetta); done richiede nuova review. Release/unblock/reopen: reset a TODO con previous_attempts archiviato, dependents must be TODO/BLOCKED. Recovery: nessuna transazione di recovery automatica oltre al lock + replace atomico; crash durante save ⇒ file temporaneo orfane ma tasks.json intatto (atomic replace). Gap: no backup/restore; no journal.

## 14. Integrazione con Git

Solo lettura: rev-parse --verify, merge-base --is-ancestor, branch --show-current, cat-file -e. done richiede branch di integrazione (bootstrap) + integrated SHA ancestor di HEAD + head ⊆ integrated. Nessun merge/push implicito. Gap: nessun controllo che il branch corrente corrisponda al branch registrato nel claim; nessun controllo ancestry del base_sha vs main oltre is_ancestor(base, head).

## 15. Limitazioni e vulnerabilità (reference → bootstrap)

1. fcntl POSIX-only (reference) — risolto in bootstrap ma Windows non testato.
2. Lock file in git-common-dir: non unifica checkout separati; JSON per-checkout (bootstrap: primary checkout enforced).
3. Evidence senza provenance/hash (bootstrap aggiunge commit check solo).
4. `covered()` reference conta evidenze di head obsoleti — bootstrap fissa.
5. Nessun claim fencing (claim_id non verificato su submit/review/done).
6. Review cumulativa non verificata dallo script.
7. Exit code non stabile per CLI machine-readable.
8. `revision` CAS solo opzionale; scritture concorrenti senza --expect-revision possono sovrascriversi (lost update se due coordinator ignorano il lock — lock lo previene, ma nessun controllo claim_id).
9. No schema strict: campi extra non respinti; validazione debole su tipi.
10. `ready()` ranking non tiene conto di FAST provisional (protocollo vieta, codice non impone).
11. `brief` mentions legge DECISIONS/COMPATIBILITY-MATRIX con regex MEM/AXI — fragile a formati diversi.
12. Windows: msvcrt locking su file aperto 'a+b' con byte iniziale '0'; non testato; nessun test multiprocesso nativo.
13. No timestamps di validità dell'evidence oltre head_sha; no hash del contenuto.
14. `done` FAST auto-registra SELF_VERIFIED senza controllo che i check siano stati eseguiti (protocollo impone, script non verifica).
15. `invalidate_dependents` clear review ma non reset evidence dei dependent — evidenze stale restano (bootstrap filtra per head_sha, quindi non conta, ma è disallineamento di stato).

## 16. Differenze Windows / Linux / macOS

Reference: fcntl (POSIX) — rotto su Windows. Bootstrap: msvcrt su nt, fcntl altrimenti; lock file con byte iniziale '0' per msvcrt (byte-range locking richiede lunghezza ≥ 1). macOS: flock/fcntl OK (POSIX). Line endings: .gitattributes forza LF per md/json/py/go, CRLF per ps1. Path separators: pathlib cross-platform; bootstrap usa `as_posix()` per git cat-file. Test suite usa tempdir + git init — portabile ma Windows non verificato qui.

## 17. Possibili regressioni durante il porting in Go (M1)

- Lock: msvcrt/fcntl → syscall nativo Go (golang.org/x/sys) o file lock cross-platform; test multiprocesso Windows/Linux obbligatori.
- Atomic replace: os.replace → rename atomico + fsync directory per durability.
- Evidence confinement: path resolution + symlink check (bootstrap risolve il path e rifiuta escape fuori root; residuo TOCTOU tra check e `git cat-file -e` — Go deve chiudere la finestra in M1).
- Evidence head_sha filter: preservare; aggiungere hash SHA-256 dell'artefatto.
- CAS: --expect-revision obbligatorio per automazione, claim fencing via claim_id verificato su submit/review/done.
- Schema strict: JSON decode con DisallowUnknownFields; migrazioni versionate.
- Review cumulativa: range esatto (base..head) verificato dallo script.
- Exit codes stabili + JSON output per CLI headless.
- Git integration: controllo branch corrente == claim.branch; ancestry base vs main.
- Gate busy check: status != DONE (bootstrap) non ACTIVE (reference) — preservare bootstrap.
- Windows: test multiprocesso nativo; macOS: flock OK ma testare.

## 17b. legacy_done() — path di bypass protocollo v1

`legacy_done(task)` (scripts/tasks.py L117-119): DONE sotto protocollo v1, prima dell'introduzione degli execution modes. Gatea i controlli review/mode in `validate()` (L155, L195-209): un task con status DONE e senza `execution_mode` è trattato come legacy e bypassa i controlli FAST/STANDARD/DEEP (review type allowed, mode_rationale, block requirement). Nessun impatto corrente (tutti e 23 i task portano execution_mode) ma è un path di validazione che l'audit non deve ignorare: se un record v1 DONE appare, la validazione si allenta silenziosamente. M1: rifiuto esplicito o migrazione obbligatoria dei record legacy (AXI-004).

## 17c. section() — edge case crash

`section(text, anchor)` (scripts/tasks.py L247-253): `text[start:end].split("\n", 1)[1]` lancia IndexError quando l'anchor è l'ultima riga del file di spec senza newline finale. Gap documentato; fix in M1 (guard one-line) o formato dichiarato per il spec (AXI-006).

## 17d. ready() — ranking e provisional

`ready()` (scripts/tasks.py L231-245): filtra TODO + milestone autorizzata; waiting = deps non DONE; provisional solo se tutte le waiting sono REVIEW same-block; max_open_blocks su blocchi ACTIVE. Ranking: PRIORITY (P0<P1<P2), poi milestone, poi numero di task; i provisional vengono ordinati insieme ai ready. FAST mai provvisorio è vietato dal protocollo ma non dal codice (R9).

## 18. Fixture sintetiche e regressioni prioritizzate

Vedi `regression-list.md` (stesso directory) e `fixtures/` per i casi sintetici.
