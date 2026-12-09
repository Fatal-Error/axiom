# AXI-014 — Import backlog e Memento — evidenza

Branch `axiom/m3-import`, base 8f5cfc7 (main con il gate M2 DONE, rev 113). Linux x86_64, Go 1.27.4 locale (`GOTOOLCHAIN=local`, `GOFLAGS=-mod=readonly`), Python 3. Contratto: docs/CLI-CONTRACTS.md, sezione "Import".

## Modifiche

- `internal/importer`, nuovo, con il comando `axiom import` in `cmd/axiom/main.go`. Due operazioni separate:
  - `plan` aggiunge nuovi task come TODO;
  - `memento-v2` migra lo stato completo in un progetto senza `tasks.json`.
  
  Entrambe sono dry-run di default e scrivono solo con `--apply`.
- `internal/store`:
  - `Create` scrive un tracker solo se manca, sotto lock e dopo la validazione;
  - `Update` è `Write` con una tolleranza esplicita sugli errori dello stato precedente, usata solo per la baseline che il piano dichiara;
  - `Write` resta invariato (delega a `Update` senza tolleranze).
- `internal/domain`:
  - `Decode` è `Load` su byte già letti;
  - gli ID diventano `PREFISSO-NNN[SUFFISSO]` come nel tracker Lite (prima solo `AXI-NNN`, che rendeva impossibile validare in Go i backlog Gatling e Memento);
  - `number()` legge le cifre iniziali (`GAT-009W` → 9), con tie-break deterministico sull'ID nell'ordinamento di `ready`.

## AC01 — ID, dipendenze, evidenze e history conservati o errore esplicito

Test unitari in `internal/importer/importer_test.go`, con la fixture sintetica `testdata/memento-v2.json` e `SPEC.md` (prefisso SYN, revisione 42). La fixture contiene:
- un DONE con evidenza, review e `previous_attempts` (review CHANGES_REQUESTED ed evidenza FAIL del tentativo precedente);
- un BLOCKED con blocker e `continue_with`;
- un IN_PROGRESS con claim;
- un gate DEEP con ID suffissato (`SYN-003B`);
- nessun `integration_branch`, come in Memento.

| Test | Prova |
|---|---|
| `TestImportStateDryRunThenApplyPreservesEverything` | Il dry-run non scrive e conta i valori preservati. Apply: il confronto completo sorgente ↔ scritto non trova differenze (equivalenze ammesse: assente = null = vuoto). Revisione 42 e storia conservate. Il risultato è valido. |
| `TestImportStateNeverOverwrites` | `tasks.json` esistente: conflitto sia in dry-run sia in apply, file intatto byte per byte. |
| `TestImportStateRefusesLossAndAmbiguity` | Ogni caso è un errore esplicito e nessun `tasks.json` viene scritto. Il campo sconosciuto annidato (il percorso `/tasks/0/evidence/0/integrated_sha` è nominato) e quello di primo livello sono gli unici casi di possibile perdita. Gli altri casi: branch d'integrazione mancante o contraddittorio, `schema_version` 1, record DONE legacy (`legacy.record_rejected`), dipendenza inesistente (`dependency.unknown`). |
| `TestImportPlanAddsTodoTasksOnly` | Dry-run senza scritture. Revisione non corrente rifiutata. Apply: due nuovi TODO puliti, milestone M2 e gate aggiunti, task esistenti identici, `tasks.json.bak` uguale allo stato precedente. Lo stesso piano di nuovo dà collisioni (ID, milestone, gate) e nessuna scrittura. |
| `TestImportPlanRefusals` | Ogni caso è un errore esplicito con `tasks.json` intatto: ID esistente (conflitto), campo di stato nel piano, baseline errata, dipendenza inesistente, ancora mancante, ID duplicato, formato o versione diversi. |
| `TestIDPatternAnyPrefixAndNumber` (domain) | ID accettati e rifiutati; `number()` con suffisso. |

Mutazione di controllo: con `previous_attempts` azzerati prima della scrittura, `TestImportStateDryRunThenApplyPreservesEverything` fallisce indicando `/tasks/0/previous_attempts`. Il codice è stato poi ripristinato.

## AC02 — nessun overwrite automatico; prova con fixture sintetica v2 e backlog Gatling

- Nessun overwrite: la migrazione rifiuta un `tasks.json` esistente (exit 3); il piano rifiuta ID, milestone e gate già presenti (exit 3) e scrive sotto CAS con backup.
- Fixture sintetica v2: i test sopra.
- `python3 tests/import_trial.py --gatling ../gatling --memento ../memento/tasks.json`: **18/18 PASS**. Le sorgenti sono state solo lette, con SHA-256 verificato invariato alla fine.
  - Gatling (96c7632, `tasks.json` sha256 `753ce982…dea5d`, 49 task) clonato in una directory temporanea, con `tasks.json` spostato fuori.
  - Il dry-run riporta 49 task e non scrive nulla.
  - L'apply ha exit 0. Ogni valore e l'ordine dei task sono conservati, la revisione resta 1 e GAT-001 resta BLOCKED con il suo blocker.
  - Il tracker Lite e `axiom validate`, `status` e `ready` accettano il risultato.
  - Una seconda apply dà exit 3 con il file invariato. Un piano che riaggiunge GAT-001 dà exit 3 senza scritture.
  - Unica normalizzazione: `blocker.continue_with: null` viene scritto come campo assente.
- Memento live (`tasks.json` sha256 `7c9eb4d8…412c`, copiato) è **rifiutato esplicitamente** (exit 2) e non scrive nulla.
  - I task MEM-001..004 sono record legacy: DONE senza `execution_mode`, review ed evidenze incomplete e un campo `integrated_sha` dentro le evidenze, che lo schema Axiom non ha.
  - L'errore elenca i percorsi, 48 in totale.
  - Migrare Memento richiede una conversione esplicita di quei record, non prevista dal criterio ("o errore esplicito").

## Suite eseguita

| Comando | Esito |
|---|---|
| `gofmt -l cmd internal templates` | nessun file |
| `go vet ./...` | exit 0 |
| `go test -race -count=1 ./...` | exit 0 (domain, importer, lifecycle, project, store, templates) |
| `python3 scripts/verify.py` | 2/2 PASS |
| `python3 tests/test_dist.py` / `tests/test_init_gate.py` | OK / OK |
| `python3 tests/import_trial.py --gatling ../gatling --memento ../memento/tasks.json` | 18/18 PASS |
| `python3 tests/parity.py --ref <HEAD>` | exit 0, nessuna deviazione inattesa |

## Limitazioni e follow-up

- Normalizzazione della migrazione: assente, `null` e lista o oggetto vuoti sono equivalenti. Un `null` della sorgente può quindi essere scritto come campo assente (`continue_with`, `previous_attempts`).
- Il tracker Lite di Gatling (`scripts/tasks.py`, `number()`) va in errore su `GAT-009W` (`int("009W")`) quando ordina i task pronti. Il problema è nel repository Gatling, che non va modificato: è da segnalare al proprietario per AXI-017. Il Go lo gestisce.
- Il Lite di Axiom (`scripts/tasks.py`) non ha l'import: il comando è solo nella CLI Go.
- Nessuna prova nativa Windows/macOS dell'import (codice senza dipendenze di piattaforma oltre a lock e store, già validati in AXI-024).

## Round 2 — correzioni della review DEEP round 1 (deep-reviewer-m3-import-1, CHANGES_REQUESTED su 578b164)

| Finding | Correzione | Test |
|---|---|---|
| F1 P2 bloccante: UTF-8 non valido e surrogati spaiati diventavano U+FFFD in silenzio | `checkText`: entrambe le operazioni rifiutano le sorgenti che il decoder altererebbe | `TestImportStateRefusesTextTheDecoderWouldAlter`: rifiutati UTF-8 non valido, surrogato alto o basso isolato e alto seguito da un altro escape; accettati coppia valida, backslash con escape e U+FFFD letterale |
| F2 P2 bloccante: task del piano in una milestone non dichiarata o vuota | `planChecks` rifiuta la milestone se non è nel tracker né nel piano, e le milestone senza ID | `TestImportPlanMilestoneRules` |
| F3 P2: task aggiunti a milestone chiuse o autorizzate senza segnalazione | Una milestone con gate DONE è rifiutata; il report elenca `in_authorized_milestones` | `TestImportPlanMilestoneRules` (`planChecks` con gate DONE; report) |
| F4 P2: `revision` dell'envelope = revisione futura | L'envelope usa `current_revision`, la base CAS; `revision` resta nel report | `TestImportPlanMilestoneRules`; trial: envelope = revisione corrente |
| F5 P2: `tests/parity.py` vacuo a questo head | Vedi sotto | — |

P3 corretti:
- **Trailing data:** `}` e `]` sono ora rifiutati da `domain.Decode` e dall'importer (`dec.Token() == io.EOF`). Test: `TestDecodeRejectsTrailingData` e il trailing nella migrazione.
- **`store.Create`:** test diretto `TestCreateNeverReplacesAndWritesOnlyValidState`, che copre un file esistente, un symlink pendente, uno stato non valido e la creazione.
- **`--expect-revision` in dry-run:** ora è verificato.
- **Cambio di baseline:** è riportato (`baseline_resync`).
- **Report sui rifiuti:** la documentazione è corretta.

Mutazioni di controllo, con codice ripristinato dopo ciascuna: senza `checkText`, senza il controllo della milestone dichiarata, senza il controllo della milestone chiusa e senza il controllo del trailing data, i test di `internal/importer` falliscono in tutti e 4 i casi.

**F5 — parità.** Lo scenario di `tests/parity.py` usa AXI-024 e AXI-009, entrambi DONE a questo head: ogni passo fallisce in entrambi i motori. "exit 0, nessuna deviazione" non prova quindi la parità delle transizioni per questo task.
- Il reviewer ha confrontato a parte i binari c63233a e 578b164 sul tracker reale: `validate`, `status`, `ready` e `brief` per tutti i 25 task danno output identico.
- Il dominio cambia solo nel pattern degli ID, in `number()` e nel tie-break, e i test di dominio passano.
- Aggiornare lo scenario di `parity.py` (task non DONE di una fixture) è un follow-up.

Follow-up P3 aperti:
- `taskRefRe` è senza prefisso, come nel Lite generico (Gatling): `GAT-014` o `SHA-256` contano come menzioni del numero in `brief`. Il Lite di Axiom (`scripts/tasks.py`) usa solo AXI.
- `number()` del Lite di Axiom e di Gatling va in errore su un ID con suffisso tra i task pronti.
- Una chiave duplicata nella sorgente vale per l'ultima occorrenza, come in Python.
- `store.Create` controlla e poi rinomina, senza creazione esclusiva, e `axiom init` scrive `tasks.json` senza il lock del tracker. Un `init --apply` concorrente con `import --apply` può sostituire il file (l'altro resta in `.bak` solo se presente).

Suite del round 2: gofmt pulito, `go vet` exit 0, `go test -race -count=1 ./...` exit 0 (domain, importer, lifecycle, project, store, templates), `verify.py` 2/2 PASS, `test_dist.py` OK, `test_init_gate.py` OK, `import_trial.py --gatling ../gatling --memento ../memento/tasks.json` **19/19 PASS** (aggiunto il controllo sulla revisione dell'envelope).

## Round 3 — autorizzato dal proprietario (2026-12-09) dopo il blocco D007

Correzioni:
- **N1 (P2 bloccante del round 2).** `cmdImport` legge `--expect-revision` ogni volta che è presente: non numerico → exit 2; non corrente → exit 3, anche in dry-run. `plan --apply` lo richiede; `memento-v2` lo rifiuta. Implementazione, contratto (docs/CLI-CONTRACTS.md) ed evidenza ora coincidono.
  - Test di regressione: `cmd/axiom/import_test.go`, `TestImportExpectRevisionCheckedInDryRun`. Esegue il CLI in-process e controlla, per ogni caso, exit code e `tasks.json` invariato: revisione non corrente in dry-run e in apply, valore non numerico in dry-run e in apply, apply senza CAS, `memento-v2` con `--expect-revision`.
  - Sul dry-run riuscito verifica che l'envelope porti la revisione corrente (42) e il report quella futura (43); questo copre anche il P3 N2.
  - Sul CLI del round 2 il test fallisce (`[--expect-revision 41]: exit 0, want 3`), con la correzione passa.
- **Concorrenza tra `init --apply` e `import --apply`: finding bloccante (richiesta del proprietario), corretto.**
  - Causa: il passo `create` di `init` scriveva con un rename, che sostituisce qualsiasi file comparso dopo il piano. `store.Create` controllava l'esistenza e poi rinominava.
  - Riprodotto prima della correzione:
    - `TestApplyNeverReplacesAFileCreatedAfterThePlan` (internal/project): `init` sostituiva un `tasks.json`, un `AGENTS.md` e un `docs/PROGRESS.md` comparsi dopo il piano.
    - `TestInitAndImportRaceNeverLoseTheTracker` (internal/importer, 40 round di `ApplyInit` e `ImportState` concorrenti): "both init and import report writing tasks.json" già al round 0, in 3 esecuzioni su 3. L'import riportava `applied` mentre il tracker migrato poteva essere sostituito da un template vuoto.
  - Correzione: `store.PublishNew` pubblica un file temporaneo con un hard link, che è atomico ed esclusivo e fallisce con `fs.ErrExist` senza sostituire. La usano `store.Create` (con `saveAtomic(..., exclusive)`) e ogni passo `create` di `init` (`createFile`). Un file comparso dopo il piano fa fallire l'apply, che annulla solo le proprie scritture.
  - Dopo la correzione entrambi i test passano, anche con `-race` e con `-count=10` (400 corse concorrenti).
  - Limite: servono hard link (POSIX, NTFS); su altri filesystem la creazione è rifiutata con errore, senza sostituire nulla. Su Windows nativo non è verificato.
  - Restano aperte le finestre sui passi `update` di `init` (file gestito modificato tra piano e apply): l'originale letto subito prima viene comunque salvato nel backup, quindi senza perdita (I4).

P3 lasciati come follow-up (D007), elencati in docs/evidence/M3-IMPORT/followups.md:
- N3: mutanti sopravvissuti;
- N4: `GAT-0001`, milestone dichiarata vuota, `current_revision` in un conflitto `memento-v2`;
- i P3 del round 1.

Dati personali nella storia Git: inventario in docs/evidence/PRIVACY-HISTORY.md (nessuna riscrittura, per decisione del proprietario).

Validazioni native: Windows e macOS dell'import **non eseguite**. Restano non verificate e non sono dichiarate superate.
