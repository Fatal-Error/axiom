# AXI-024 — Compatibilità multipiattaforma nativa — evidenza

Branch `axiom/m3-compat`. Stato: correzione pronta, **validazione nativa Windows/macOS da eseguire sulle macchine del proprietario** (task BLOCKED).

## Causa e correzione

Il crash nativo di AXI-005 (0xc0000005, lettura a 0x10 in `lockFile`) era causato dal puntatore OVERLAPPED nullo passato a `LockFileEx`: il parametro è obbligatorio e `Offset` sta a 0x10 nella struttura. `internal/store/lock_windows.go` passa ora un `syscall.Overlapped` azzerato (offset 0) a `LockFileEx` e `UnlockFileEx`, nella stessa espressione della chiamata (`//go:uintptrescapes`). Il "nessun worker acquisisce il lock" era lo stesso crash: i worker uscivano con 2, codice che il runtime usa anche per le eccezioni.

Test rafforzati (pre-review DEEP indipendente, CHANGES_REQUESTED → corretto):
- `TestMultiProcessLockContention`: la contesa usa l'exit 10 e lo stderr dei worker finisce nel log; un crash conta come "other" e fa fallire il test.
- `TestSecondAcquireIsRefusedInProcess`: percorso occupato deterministico senza symlink né processi figli (messaggio "another writer holds the lock", lock libero dopo `Release`).
- Test con symlink in skip dove il privilegio manca (Windows senza Modalità sviluppatore); `TestDetectReadsNoContentAndRunsNoCode` in skip su Windows (permessi POSIX e hook sh).

## Verifiche su Linux (eseguite)

| Comando | Esito |
|---|---|
| `GOOS=windows go vet ./...`, `GOOS=darwin go vet ./...` (amd64, arm64) | OK |
| `go test -race -count=1 ./...` | OK |
| `tests/native_package.py --goos linux` + `run-native.sh` sul checkout a 18243be | PASS 68/0/0; worker 1 successo, 5 contesa |
| Runner con binario manomesso / commit diverso | FAIL / exit 3 |

## Pacchetti nativi (commit 18243be40a6f)

Costruiti con `python3 tests/native_package.py --goos <os> --goarch <arch> --out .build/native-validation/18243be40a6f/<os>-<arch>` da `git archive` del commit (nessun file non tracciato). Ogni pacchetto: `bin/` (binari di test di domain, lifecycle, project, store, templates), `manifest.json` e `binaries.tsv` con SHA-256 e commit, runner.

Prerequisiti: Git; un checkout pulito del repository al commit **18243be40a6f** (i test leggono `tasks.json` e `docs/`): `git checkout 18243be40a6f` (detached). Nessun privilegio di amministratore, nessun Go/Python.

Windows (PowerShell utente):
```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File <pacchetto>\windows-amd64\run-native.ps1 -RepoRoot C:\percorso\axiom
```
Esito atteso: store PASS senza crash (`TestLockWorksViaSymlinkedPath` e i test con symlink in SKIP senza Modalità sviluppatore → complessivo PARTIAL, exit 2; con Modalità sviluppatore tutto PASS). Smart App Control può bloccare gli .exe non firmati.

macOS (Terminal):
```sh
xattr -dr com.apple.quarantine <pacchetto>/darwin-arm64   # solo se copiato da browser/AirDrop
sh <pacchetto>/darwin-arm64/run-native.sh /percorso/axiom    # darwin-amd64 su Intel
```
Esito atteso: PASS completo.

Restituire `results/` (report.json e un log per pacchetto). Con `commit.gpgsign=true` globale i commit dei fixture falliscono: disattivarlo per la sessione (`GIT_CONFIG_GLOBAL` vuoto o `git config --global commit.gpgsign false` temporaneo).

## Follow-up (P3)

- Corsa alla creazione del file di lock su Windows (Go e Python): il secondo processo può fallire con "seed lock file" (exit 1) invece del conflitto (exit 3); solo alla prima creazione.
- Ogni errore di lock è etichettato "another writer holds the lock" anche se non è contesa: distinguere ERROR_LOCK_VIOLATION/EWOULDBLOCK come fa il bootstrap Python.
- `run-native.ps1`: quoting di `cmd.exe /c` verificato solo per ragionamento; `$PSNativeCommandArgumentPassing='Standard'` lo romperebbe (`-NoProfile` lo evita).
