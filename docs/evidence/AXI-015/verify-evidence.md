# AXI-015 — Profili di verifica: evidenza

Contratto: docs/CLI-CONTRACTS.md, sezione "Verify (AXI-015)". Codice in `internal/verify` (con `proc_unix.go` e `proc_windows.go`), `[[verify]]` in `internal/project/config.go`, comando in `cmd/axiom/main.go` (`cmdVerify`).

## AXI-015-AC01 — Exit code, timeout, output sintetico e log; NOT_RUN distinto da PASS

Test in `internal/verify/verify_test.go`. I profili eseguono il binario di test stesso come programma (`TestHelperProcess`), mai comandi di un repository reale.
- `TestNothingRunsWithoutApprovalOfTheExactProfile`:
  - il comando che passa dà `PASS` con `exit_code` 0, quello che fallisce `FAIL` con `exit_code` 3;
  - `tail` contiene le ultime 20 righe (`line 29`, `boom on stderr` da stderr);
  - il log contiene l'output completo (`line 0` … `line 29`).
- `TestOnlyPassIsPass`:
  - tutto `PASS` dà exit 0;
  - nessuna selezione dà exit 3;
  - `PASS` con un profilo `NOT_RUN` dà exit 3, non 0.
- `TestTimeoutKillsTheProcessTree`: con un timeout di 1 s il risultato è `TIMEOUT` con `exit_code` null, e il nipote avviato dal comando viene terminato (gruppo di processi).
- `TestMinimalEnvironmentAndMissingProgram`:
  - una variabile segreta del genitore non arriva al comando, mentre PATH sì;
  - un programma assente dà `ERROR` con exit 1.
- `TestProfilesResolution`:
  - comandi predefiniti di Go;
  - `generic` senza comandi è `NOT_RUN` ("no commands");
  - un profilo sconosciuto, una config non valida o un campo sconosciuto nel file delle approvazioni danno `ErrInput`.
- `TestProfileDirectoryMustStayInside`: una directory del profilo collegata con symlink fuori dal repository dà `ERROR`.
- CLI: `cmd/axiom/verify_test.go` (`TestVerifyExitCodes`) verifica gli exit code reali:
  - 3 se non approvato;
  - 0 dopo `--approve`;
  - 3 dopo la modifica della definizione;
  - 1 per un comando che fallisce;
  - 2 per un profilo sconosciuto;
  - 4 fuori da Git.

## AXI-015-AC02 — I test non eseguono comandi importati senza approvazione esplicita del profilo

- L'approvazione è locale (`<git-common-dir>/axiom/verify-approvals.json`) e legata all'impronta di kind, path e comandi.
- Il repository può dichiarare comandi ma non approvarli.
- In `TestNothingRunsWithoutApprovalOfTheExactProfile` un comando non approvato non crea il proprio marker. Dopo l'approvazione lo crea. Dopo una modifica della definizione torna `NOT_RUN` e il marker non viene creato.
- La suite di Axiom non esegue comandi di repository reali: usa solo il binario di test e `git --version` o un sottocomando git inesistente.

Controlli di mutazione:
- senza `killTree` il nipote sopravvive e `TestTimeoutKillsTheProcessTree` fallisce;
- con l'approvazione non legata all'impronta, il profilo modificato viene eseguito e `TestNothingRunsWithoutApprovalOfTheExactProfile` fallisce.

## Comandi eseguiti (Linux, Go 1.27.4)

`gofmt -l`, `go vet ./...` (anche con `GOOS=windows`), `go test -race -count=1 ./...`, `scripts/verify.py`, `tests/test_dist.py`, `tests/test_init_gate.py`.

**Esiti originali.** Le suite sono state eseguite dal coordinatore a ogni head inviato (aa157a1, 6750756), ma i loro esiti **non sono stati registrati** in questo file: la frase precedente, "Gli esiti sono nel commit di submit", era falsa, perché i commit di submit contengono solo `tasks.json` (finding E1). Quegli esiti non vengono ricostruiti a posteriori.

**Riesecuzioni del 2026-12-09 (round 3).** Sono nuove esecuzioni, distinte da quelle originali. Ciascuna gira in un worktree Git pulito e staccato all'head indicato, con Linux e Go 1.27.4 locale; lo script è descritto qui sotto.

Head `ebb9719`, 2026-12-09T16:51:05Z (head del codice del round 3, che contiene la correzione di N1):

| Comando | Exit | Ultima riga |
|---|---|---|
| `gofmt -l cmd internal templates` | 0 | (nessun output) |
| `go vet ./...` | 0 | (nessun output) |
| `GOOS=windows go vet ./...` | 0 | (nessun output) |
| `GOOS=darwin go vet ./...` | 0 | (nessun output) |
| `go test -race -count=1 ./...` | 0 | 9 pacchetti ok |
| `python3 scripts/verify.py` | 0 | 2/2 PASS; Go/native Windows checks not included |
| `python3 tests/test_dist.py` | 0 | OK |
| `python3 tests/test_init_gate.py` | 0 | OK |
| `python3 tests/import_trial.py --gatling ../gatling --memento ../memento/tasks.json` | 0 | PASS: 0 failed checks |

Lo script esegue ogni comando nell'ordine indicato e riporta exit code e ultima riga non vuota dell'output. Native Windows e macOS: non eseguiti.


## Limiti e verifiche non eseguite

- **Windows nativo: non eseguito.** `proc_windows.go` (`taskkill /T /F`) e `alive_windows_test.go` sono solo compilati (`GOOS=windows go vet`). Su Windows `taskkill /T` non raggiunge i nipoti già orfani; un Job Object sarebbe più robusto (shortcut dichiarato nel codice).
- **macOS nativo: non eseguito.**
- Su POSIX i processi lasciati in background da un comando che termina normalmente non vengono uccisi, perché il gruppo è terminato solo al timeout. `WaitDelay` (5 s) evita di restare bloccati su pipe tenute aperte.
- I comandi predefiniti (Go, Rust, Node, PHP, Python, Compose) non sono eseguiti nei test, che non lanciano comandi di progetto. Sono proposte da approvare, con impronta visibile prima dell'approvazione.

## Round 1 di review (standard-reviewer-m3-verify-1, aa157a1): CHANGES_REQUESTED

**F1 — P2 bloccante: corretto.**
- Problema: con `Setpgid` i comandi escono dal gruppo in primo piano del terminale. Un Ctrl-C o un SIGTERM ad axiom lasciava l'albero del comando vivo e senza timeout.
- Correzione: `cmdVerify` crea un contesto con `signal.NotifyContext(SIGINT, SIGTERM)` e lo passa a `verify.Run` ed `execute` come contesto padre. Quando il contesto viene annullato, `Cancel` termina il gruppo; il comando interrotto risulta `ERROR` ("interrupted"), i comandi successivi non partono e i profili restanti risultano `NOT_RUN`.
- Test:
  - `TestInterruptKillsTheTreeAndStopsTheRun` (internal/verify): annullamento del contesto durante un comando che ha avviato un nipote. Il nipote viene terminato, il comando successivo non crea il proprio marker, il profilo seguente è `NOT_RUN` ed exit 1.
  - `TestVerifySignalKillsTheCommandTree` (cmd/axiom, solo POSIX): un vero SIGTERM al processo durante `axiom verify` con `sh -c "sleep 60 & …; wait"`. Exit 1 e il `sleep` non sopravvive.
- Mutazione: con `signal.NotifyContext` sostituito da un contesto senza segnali, il SIGTERM uccide il processo di test (`signal: terminated`) e il `sleep` sopravvive. Il test rileva la regressione.

**P3 corretti:**
- F7: `--profile` ripetuto ora esegue il profilo una sola volta; `--approve` elenca solo i profili con comandi.
- F2, F3, F5, F6, F8: limiti e portata ora documentati nel contratto (confine di fiducia della git dir, portata dell'approvazione, file batch su Windows, casi `ERROR`, `setsid`, SIGKILL).

**Follow-up:** F4 (`--approve --fingerprint` per legare l'approvazione all'impronta vista), elencato in docs/evidence/M3-VERIFY/followups.md.

## Round 2 (standard-reviewer-m3-verify-3, 6750756): CHANGES_REQUESTED → BLOCKED per D007; round 3 autorizzato dal proprietario

**N1 — P2 bloccante: corretto a ebb9719.**
- Problema: un'interruzione che arrivava tra due comandi dello stesso profilo, o prima del primo, lasciava il profilo `PASS` con exit 0 e i comandi non avviati non contati.
- Correzione: dopo il ciclo, i comandi non avviati sono contati in `summary.not_started`, il profilo diventa `FAIL` ("interrupted: N of M commands not started") e `ExitCode` restituisce 1. Il contratto è aggiornato.
- Test: `TestInterruptBetweenCommandsIsNeverPass` usa un contesto che segnala l'annullamento dalla N-esima chiamata a `Err()` e copre entrambe le finestre: prima del primo comando e tra il primo e il secondo. Il comando successivo non crea il proprio marker.
- Mutazione: senza il conteggio dei comandi non avviati il test fallisce ("interrupt at check 2: status PASS exit 3").

**E1 — P2 bloccante: corretto.** La frase falsa sugli esiti è stata sostituita con la tabella delle riesecuzioni (sezione "Comandi eseguiti").

N2 (P3, possibile test intermittente) non è stato corretto: lo scope del round 3 è limitato ai finding bloccanti. Resta in docs/evidence/M3-VERIFY/followups.md.
