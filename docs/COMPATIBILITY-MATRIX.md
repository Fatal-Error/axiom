# Axiom — Matrice di parità del tracker (AXI-001)

Reference: `reference/memento/tasks.py` (snapshot originale, non modificato) vs `scripts/tasks.py` (bootstrap Axiom).
Linee riferite a `scripts/tasks.py`; equivalente reference in parentesi.
Nota: il bootstrap è transitorio (vedi `docs/BOOTSTRAP.md`); la parità con il motore Go è verificata da `tests/parity.py` (AXI-009, deviazioni esplicite in docs/evidence/AXI-009/gate-evidence.md).

## Comandi

| Comando | Memento (reference) | Bootstrap Axiom | Note / differenza |
|---|---|---|---|
| `validate` | `cmd_validate` (reference L251): errori di schema, sha256 requisiti, milestone counts, anchor, dipendenze, gate, blocchi, cicli | identico (scripts L273) + invariants aggiuntivi via pre-write check | Stesso contratto; bootstrap aggiunge validazione prima di ogni scrittura (`locked`/`write`, scripts L351-353) |
| `status` | `cmd_status` (reference L260): rev, conteggi per stato, milestone, ACTIVE/BLOCKED, top-5 ready | identico | Nessuna differenza funzionale |
| `ready` | `ready()` (reference L209): TODO + milestone autorizzata; provvisorio solo same-block REVIEW deps; max_open_blocks | identico (scripts L231) | FAST mai provvisorio? Nota: reference non proibisce FAST provvisorio esplicitamente nel codice; il protocollo lo vieta — da verificare in Go |
| `brief` | `cmd_brief` (reference L282): task o review block; spec section, decision/compat mentions | identico + AXI-NNN refs | Reference usa MEM-NNN; bootstrap AXI-NNN (scripts L257) |
| `claim` | `do_claim` (reference L351): ready check, claim_id uuid4, attempt+1, base=HEAD, branch/worktree | identico | Nessuna differenza funzionale |
| `submit` | `do_submit` (reference L363): IN_PROGRESS→REVIEW; head discende da base; artefatti esistono | identico + artefatto confinato nel root, file reale, commitato a head, evidence reset prima di aggiungere | Bootstrap aggiunge: path confinement (scripts L400-405) e `t["evidence"] = []` reset (scripts L396) — reference non resetta evidenze su resubmit |
| `review` | `do_review` (reference L382): REVIEW→(APPROVED stays / CHANGES_REQUESTED→IN_PROGRESS); reviewer≠owner; type per mode; head match | identico | Nessuna differenza funzionale |
| `done` | `do_done` (reference L407): deps DONE, PASS evidence, head⊆integrated, review APPROVED per head, gate busy check | identico + done richiede branch di integrazione corrente (scripts L438-439); gate busy = status != DONE (scripts L456) invece di ACTIVE | Bootstrap: `done` solo su main; gate blocca se qualsiasi task della milestone non è DONE |
| `block` | `do_block` (reference L438): IN_PROGRESS/REVIEW→BLOCKED + blocker record | identico | Nessuna differenza funzionale |
| `unblock` | `make_reset("BLOCKED")` (reference L448): reset a TODO, previous_attempts archived | identico | Nessuna differenza funzionale |
| `release` | `make_reset("IN_PROGRESS")` | identico | Nessuna differenza funzionale |
| `reopen` | `make_reset("DONE")` | identico | Nessuna differenza funzionale |

## Transizioni di stato

| Da → A | Comando | Guard |
|---|---|---|
| TODO → IN_PROGRESS | `claim` | task ready (DONE deps o same-block REVIEW), milestone autorizzata |
| IN_PROGRESS → REVIEW | `submit` | head discende da base; artefatti validi e commitati a head |
| REVIEW → REVIEW (review) | `review APPROVED` | reviewer ≠ owner; type per mode; head = submitted head |
| REVIEW → IN_PROGRESS | `review CHANGES_REQUESTED` | invalida review dei dependent same-block |
| REVIEW → DONE | `done` | deps DONE; PASS evidence per criterio; review approvata sul head esatto; gate solo se milestone completa |
| IN_PROGRESS/REVIEW → BLOCKED | `block` | blocker record con owner e condizione di sblocco |
| BLOCKED → TODO | `unblock` | dependents TODO/BLOCKED prima |
| IN_PROGRESS → TODO | `release` | dependents TODO/BLOCKED prima; previous_attempts archived |
| DONE → TODO | `reopen` | dependents TODO/BLOCKED prima; previous_attempts archived |

## Invarianti di dominio (validate, scripts L127-229)

- Schema: duplicate ID respinti; milestone counts match; anchor spec per ogni task (`<a id="axi-NNN"></a>`).
- Baseline requisiti SHA-256 invariata (coordinator deve resync esplicitamente).
- Milestone non autorizzate: solo TODO consentito.
- FAST ⇒ no review_block; STANDARD/DEEP ⇒ review_block obbligatorio.
- TODO ⇒ claim_id null; ACTIVE/DONE ⇒ owner, claim_id, base_sha, claimed_at (+ head_sha se non IN_PROGRESS).
- BLOCKED ⇔ blocker set exactly.
- ACTIVE: deps DONE o same-block ACTIVE (provisional start).
- Review APPROVED + REVIEW + dep IN_PROGRESS ⇒ rework invalida approvazione.
- REVIEW ⇒ evidence per ogni criterio (PASS/FAIL/NOT_RUN).
- DONE ⇒ integrated_sha; PASS evidence per criterio; deps DONE; review head = head_sha; reviewer ≠ owner; type per mode.
- Gate: DEEP, alone in review block, milestone match.
- Review block non attraversa milestone.
- max_open_blocks (1) su blocchi ACTIVE.
- Grafo dipendenze acyclic.

## Differenze chiave reference → bootstrap

| Aspetto | Memento reference | Bootstrap Axiom |
|---|---|---|
| Lock | `fcntl.flock` POSIX-only, file `memento-tasks.lock` in git-common-dir | `msvcrt`/`fcntl` per piattaforma, `axiom-tasks.lock`, primary checkout only (git-dir == common-dir) |
| Evidence | esistenza file solo | confinato nel root, file reale, commitato a head (`git cat-file -e`) |
| Resubmit evidence | append senza reset | `evidence=[]` prima di aggiungere nuove evidenze |
| Pre-write validation | validate in save() | validate anche prima di ogni write (`write` → action → save) |
| done branch | qualunque branch | solo integration_branch (main) |
| Gate busy check | ACTIVE deps | qualsiasi status != DONE |
| ID regex | MEM-NNN | AXI-NNN |

## legacy_done() — bypass protocollo v1

`legacy_done(task)` (scripts/tasks.py L117-119): DONE senza `execution_mode` è trattato come record v1 e bypassa i controlli review/mode in validate (L155, L195-209). Nessun impatto corrente (tutti i task portano execution_mode); M1 deve rifiutare o migrare i record legacy esplicitamente (R17).

## Limiti noti del bootstrap (da M1, vedi BOOTSTRAP.md)

Lock Windows non testato; no multi-process tests nativi; no crash durability; claim fencing e CAS obbligatori dal 2026-12-08 (D010, solo Python Lite; CLI Go in sola lettura); no strict schema; no cumulative review range esatto; no evidence provenance forte; no migration.
