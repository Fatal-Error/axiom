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
