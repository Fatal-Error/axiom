# AXI-025 — Evidenze di verifica (Modalità Micro in Axiom Lite)

Commit verificati: `db2877b` (primo submit) e rework dopo review deepcheck-subagent CHANGES_REQUESTED (branch `axiom/m3-micro`, base `9a1ff1f`). Ambiente: Linux x86_64, Python 3, Git. Tracker che governa il task: versione stabile al base (`git show 9a1ff1f:scripts/tasks.py | python3 - --root . …`, regola D009).

## Comandi ed esiti

| Comando | Exit | Esito |
|---|---|---|
| `python3 scripts/test_tasks.py` | 0 | 13 test OK (3 Macro esistenti + 10 Micro) |
| `python3 scripts/verify.py` | 0 | 2/2 PASS (tracker, selftest) |
| `python3 scripts/tasks.py validate` | 0 | OK rev 62, Macro invariata |
| `go test -count=1 ./...` (toolchain locale) | 0 | domain/store OK; nessun file Go modificato |
| procedura README "Updating an already initialized project" su progetto generato da `axiom.py` @9a1ff1f | 0 | prima `--micro` non riconosciuto; dopo copia: validate OK, verify 1/1, `--micro new` OK, `.axiom/` assente da `git status` |

## AXI-025-AC01 — Ciclo di vita, reset, concorrenza

Test in `scripts/test_tasks.py`, classe `MicroMode`:
- `test_lifecycle_and_macro_untouched`: bozza vuota attiva (`new` ripetuto rifiutato), `.axiom/` ignorata da Git, bozza non eseguibile (`ready` vuoto, `claim` rifiutato), `approve` rifiutato senza gate e senza `--expect-revision`, ciclo completo FAST + gate DEEP, `events.jsonl` con un evento per scrittura, `new` su lavorazione completata senza `--cancel`, revision crescente, `tasks.json` Macro byte-identico.
- `test_plan_change_needs_new_approval`: modifica di un criterio in `tasks.json` o di `request.md` dopo l'approvazione blocca claim/release/validate fino a nuova `approve`.
- `test_reset_guards_and_stale_agents`: `new --cancel` rifiutato con claim vivo; `--claim` errato rifiutato; `--expect-revision` obsoleta rifiutata; dopo il reset, un agente con revision e claim della lavorazione precedente non può fare submit.
- `test_interrupted_or_broken_reset_is_recoverable`: reset interrotto (evidenze e request già cancellate, tasks.json vecchio) completato rieseguendo `new`; `tasks.json` illeggibile richiede `--cancel` e poi torna valido.
- `test_concurrent_writer_is_refused`: con il lock interprocesso tenuto da un altro processo la scrittura Micro è rifiutata.
- Regressione Macro: `test_block_lifecycle`, `test_rework_and_cas`, `test_rejected_dependency_invalidates_dependent_review` invariati e verdi.

## AXI-025-AC02 — Evidenze

- `test_lifecycle_and_macro_untouched`: SHA-256 registrato al submit; evidenza alterata respinge `review --result APPROVED` e `done`; ripristinata, passa.
- `test_evidence_paths`: respinti file fuori da `.axiom/evidence/` non committati, `../` traversal, file mancante, percorso assoluto, symlink interno al repo ma esterno a `evidence/`, symlink verso l'esterno, directory `evidence/` sostituita da symlink.
- `test_macro_evidence_rules_unchanged`: in Macro un file in `.axiom/evidence/` o non committato è respinto; le evidenze Macro non ricevono `sha256`.

## AXI-025-AC03 — Dogfooding e istruzioni

- `test_generated_project_and_dogfooding_on_axiom_clone`: ciclo Micro completo (new → approve → FAST → gate DEEP con review → completed) sul progetto generato da `axiom.py init` e su un clone temporaneo del repository Axiom con il tracker committato; `tasks.json` Macro del clone byte-identico e `validate` OK.
- Istruzioni aggiornate: `AGENTS.md` (letto da Codex, importato da `CLAUDE.md`, `GEMINI.md`, `.github/copilot-instructions.md`), `docs/DEVELOPMENT-PROTOCOL.md` (Micro mode, self-hosting), `docs/DEFINITION-OF-DONE.md`, template di `axiom.py`, `README.md` (uso e procedura di aggiornamento).

## Rework dopo review (D007)

- F1 (P2, bloccante): `approve` richiede che ogni gate dipenda transitivamente da tutti gli altri microtask; `done` del gate Micro rifiuta un head validato che non contiene gli `integrated_sha` degli altri. Test `test_gate_validates_the_whole_work`.
- F2/F3 (P3): stato `.axiom/tasks.json` parsabile ma malformato recuperabile con `new --cancel`; `status` Macro non si interrompe. Test `test_malformed_micro_file_is_recoverable`.
- F4 (P3): protocollo: modificare solo microtask TODO, rilasciare prima quelli interessati, niente modifiche manuali con agenti attivi.
- F5 (P3): `--micro validate` mostra l'impronta del piano; `approve --fingerprint` la verifica. Test in `test_gate_validates_the_whole_work`.
- F6 (P3): `new` rimuove un `.gitignore` symlink invece di scriverci attraverso. Test `test_malformed_micro_file_is_recoverable`.
- F7 (P3): README `new` con `--expect-revision`, messaggio validate in bozza corretto, `claim=` visibile in `--micro status`, `--claim` rifiutato sui comandi multi-task.

## Limitazioni

- Solo Linux; Windows/macOS non eseguiti (test lock POSIX saltato su Windows per costruzione; D008/AXI-024).
- Core Go non aggiornato (fuori perimetro D009): non conosce `--micro`, l'impronta Micro né il campo `sha256` delle evidenze locali.
- `events.jsonl` è informativo: un crash tra salvataggio e append può perdere una riga; l'append segue eventuali symlink piantati (bootstrap non è un confine di sicurezza).
- L'approvazione (`approve --by`) è dichiarata, non verificata crittograficamente, come l'identità del reviewer.
- Dati Micro locali al checkout: `git clean -x`, clone nuovo o cancellazione di `.axiom/` perdono la lavorazione corrente.
- Scritture solo dal checkout principale (limite esistente): agenti in worktree secondari non possono scrivere.
