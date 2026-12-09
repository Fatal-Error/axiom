# AXI-016 — Doctor e handoff: evidenza

Contratto: docs/CLI-CONTRACTS.md, sezione "Doctor e handoff (AXI-016)". Codice in `internal/doctor` (`doctor.go`, `handoff.go`), comandi `cmdDoctor` e `cmdHandoff` in `cmd/axiom/main.go`, `store.GitCmd` (git con `GIT_*` rimossi) e `verify.Approvals`.

## AXI-016-AC01 — Doctor segnala deriva e prerequisiti; JSON leggibile da agenti

`internal/doctor/doctor_test.go`, `TestDoctorReportsDriftAndPrerequisites`:
- Subito dopo `init` (applicato e committato) doctor non dà né `warn` né `fail`.
- Poi vengono introdotte quattro derive:
  - `AGENTS.md` personalizzato → `warn manifest.file` "customized";
  - un file gestito rimosso → "generated file missing";
  - requisiti modificati → `fail tracker.baseline` "requirements drift";
  - un profilo `generic` con un programma inesistente → `warn verify.profile` "not approved" e `warn env.program` "not found".
- Dopo l'approvazione il profilo è `ok`.
- Artefatti di evidenza: un artefatto assente e un commit inesistente danno `fail evidence.artifact`; un artefatto presente non dà alcun errore.

`cmd/axiom/doctor_test.go` (`TestDoctorAndHandoffExitCodes`) verifica gli exit code:
- 0 se ci sono solo avvisi;
- 1 con un tracker non valido;
- 4 fuori da Git.

Il JSON è l'envelope comune (`data.doctor.checks[{id, level, message}]`, `counts`).

Esecuzioni in sola lettura:
- sul repository Axiom (rev 127): 0 `fail`, 1 `warn` (`.axiom/config.toml` assente: Axiom usa ancora il tracker Lite), "36 evidence artifacts present at their recorded commits";
- su un clone temporaneo di Gatling: 0 `fail`, `tasks.json` valido alla revisione 1 con la baseline corrispondente.

## AXI-016-AC02 — Handoff breve, ripresa dallo stato reale, nessuna modifica a decisioni umane

`TestHandoffFromRealStateWritesNothing` lavora su un repository con lo stato migrato dalla fixture Memento v2, un branch `feature` non integrato, un file modificato e uno non tracciato. Verifica:
- revisione 42, branch `feature`, `unmerged_branches` = `feature`;
- `dirty` con ` M notes.txt` (spazio iniziale conservato) e `?? new.txt`;
- claim di SYN-003 sul branch `mem/b3`;
- SYN-002 bloccato con condizione di sblocco e `continue_with`;
- problemi riportati da doctor (`claim.branch`, `evidence.artifact` per lo SHA della fixture);
- il Markdown con queste stesse righe.

Ogni file dell'albero e l'mtime dell'indice Git restano identici prima e dopo `BuildHandoff`.

L'handoff non è salvato e non scrive HANDOFF.md, DECISIONS.md o PROGRESS.md, che restano dei loro autori. Esecuzione in sola lettura su un clone di Gatling: GAT-001 è riportato BLOCKED con motivo e condizione di sblocco originali.

## Comandi eseguiti (Linux, Go 1.27.4)

`gofmt -l`, `go vet ./...` (anche con `GOOS=windows` e `GOOS=darwin`), `go test -race -count=1 ./...`, `scripts/verify.py`, `tests/test_dist.py`, `tests/test_init_gate.py`, `tests/import_trial.py`. Gli esiti sono nel commit di submit.

## Limiti

- Windows e macOS nativi: non eseguiti.
- Doctor non verifica la toolchain di ogni stack oltre al primo argomento di ciascun comando di verifica (`exec.LookPath`), né le versioni.
- `claim.branch` controlla solo i branch locali.

## Round 1 di review (standard-reviewer-m3-verify-2, d0443ed): CHANGES_REQUESTED

**F1 — P2 bloccante: corretto.**
- Problema: con HEAD staccato, `unmerged_branches` conteneva la voce testuale di `git branch` ("(HEAD scollegato su …)"), che non è un branch e dipende dalla lingua.
- Correzione: ora la lista viene da `git for-each-ref --no-merged=<integrazione> refs/heads/`.
- Test: `TestHandoffFromRealStateWritesNothing` passa a HEAD staccato e verifica `branch` vuoto e `unmerged_branches` uguale a `["feature"]`. Con il vecchio comando il test fallisce ("detached HEAD: …").

**F2 — P2 bloccante: corretto nel contratto, con test.**
- Problema: `handoff` usciva con 0 per un `tasks.json` leggibile ma non valido, mentre il contratto diceva exit 1.
- Scelta: l'handoff resta disponibile, perché uno stato non valido, come la deriva dei requisiti, è proprio quello da cui si riprende. Il contratto ora dice exit 1 solo se `tasks.json` manca o non è leggibile; gli errori di validazione compaiono in `problems` con livello `fail`.
- Test: `TestDoctorAndHandoffExitCodes`:
  - tracker `{"schema_version":2}`: doctor exit 1, handoff exit 0 con `"level": "fail"`;
  - tracker illeggibile: handoff exit 1.

**P3 corretti:**
- controllo delle evidenze: un percorso con a capo è rifiutato come `fail`, e se il numero di righe di `git cat-file` non corrisponde agli artefatti il controllo dà `fail` invece di poter riportare `ok`;
- `argv[0]` assoluto è cercato com'è;
- il commento di `store.GitCmd` è ricollocato.

**Follow-up** in docs/evidence/M3-VERIFY/followups.md: evidenze symlink e percorsi non normalizzati, manifest che segue i symlink, `revision` nell'envelope di doctor, partial clone.
