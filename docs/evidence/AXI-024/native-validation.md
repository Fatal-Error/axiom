# AXI-024 — Compatibilità multipiattaforma nativa — evidenza

Branch `axiom/m3-compat`. Stato: Windows eseguito nativamente il 2026-12-09 (sezione "Validazione nativa Windows"); macOS **BLOCKED** per decisione del proprietario (nessuna macchina disponibile).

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
- `TestDetectReadsNoContentAndRunsNoCode` sempre in SKIP su Windows: manca una variante Windows della verifica "nessun hook eseguito" (review DEEP AXI-024, 2026-12-09).
- `TestSubmitRejectsInvalidEvidenceAndHeads`: `symlinkOrSkip` precede la tabella dei casi, quindi senza Modalità sviluppatore salta anche i casi senza symlink (review DEEP AXI-024).
- `run-native.ps1`: quoting di `cmd.exe /c` verificato solo per ragionamento; `$PSNativeCommandArgumentPassing='Standard'` lo romperebbe (`-NoProfile` lo evita).

## Validazione nativa Windows (2026-12-09) — eseguita

Pacchetto `axiom-windows-validation-20261208` eseguito da un agente sulla macchina del proprietario; evidenza restituita `axiom-windows-evidence-20261209T141652Z.zip`, SHA-256 `7663a65aa72b601b1aadd7081e1128bdc4324c1e66c3c8dd82f16be1c2ed70de` (verificato). Copia verbatim in `windows-20261209/` (byte identici: `ZIP-CONTENTS.sha256` elenca gli hash di tutti i file dello zip). Nel repository: prerequisiti, `summary.json`, `REPORT.md`, `commands.log`, `steps/` e tutti i file AXI-024 (log del runner e dello stress inclusi, aggiunti nonostante la regola `*.log` di `.gitignore`). Esclusi di proposito, perché contengono il PATH utente completo del proprietario o riguardano solo AXI-012: `final-state.json` e `evidence/AXI-012/*` (registrati sul branch di AXI-012 senza i file con il PATH); restano verificabili tramite gli hash in `ZIP-CONTENTS.sha256` e lo zip originale conservato dal proprietario. I percorsi nei file contengono il nome utente Windows del proprietario.

Macchina: Windows 11 Pro 10.0.26300 amd64, Windows PowerShell 5.1.26100, Git 2.54.0, utente non elevato, Modalità sviluppatore attiva, Smart App Control off (`windows-20261209/machine.json`). Clone dal bundle al commit **18243be40a6f4b85c8714aedcf599f56ee2e8518** (tree 6dca599a, `clone.json`); integrità del pacchetto 31/31 prima e dopo.

| Controllo | Esito del validatore | Evidenza |
|---|---|---|
| `run-native.ps1` windows-amd64 | **PARTIAL**, exit 2: 67 pass, 0 fail, 1 skip | `runner-amd64-output.txt`, `results-windows-amd64/report.json` |
| store (suite completa) | 8/8 PASS, 0 skip, exit 0 | `results-windows-amd64/axiom-internal-store.test.exe.log` |
| test chiave (TestMultiProcessLockContention, TestCASRejectsStaleRevision, TestSecondAcquireIsRefusedInProcess) | PASS; contesa: 1 successo, 5 lock-contention, 0 other | `key-tests.json`, log store |
| nessun crash | nessun marcatore, nessun log vuoto | `crash-markers.txt`, `empty-logs.json` |
| stress (3 test chiave × 20) | 20/20 exit 0, 3 pass ciascuno | `stress.json`, `stress/` |
| skip | unico: `TestDetectReadsNoContentAndRunsNoCode` (internal/project, permessi POSIX e hook sh) | `skips.json` |
| clone pulito dopo i test | status vuoto, HEAD 18243be | `clean-status.txt`, `clean-head.txt` |

Il risultato del runner resta **PARTIAL** (non modificato, nessun test alterato): lo skip è strutturale su Windows e riguarda `internal/project`, non il lock. Il proprietario ha accettato il PARTIAL come esito Windows (2026-12-09) purché i criteri Windows siano confermati: lo sono (suite store completa senza skip, test chiave e stress PASS, nessun crash). Il codice sotto `internal/`, `cmd/`, `tests/` è invariato da 18243be all'head sottomesso.

## macOS — BLOCKED

Nessuna macchina macOS disponibile; il proprietario ha deciso (2026-12-09) che la validazione macOS resta BLOCKED. AC02 ammette la dichiarazione esplicita di blocco. Pacchetti darwin-arm64/amd64 e procedura sopra restano validi per 18243be. La prova macOS nativa resta obbligatoria prima della release multipiattaforma (AXIOM-SPEC, Accettazione MVP).

## Mappatura criteri

- AXI-024-AC01 — PASS: lock Windows (`LockFileEx`/`UnlockFileEx` con OVERLAPPED valido) testato nativamente a 18243be; TestMultiProcessLockContention, TestCASRejectsStaleRevision e suite store completa PASS, nessun crash nativo.
- AXI-024-AC02 — PASS per dichiarazione esplicita: suite nativa macOS **non eseguita, BLOCKED** (decisione del proprietario); evidenze registrate per SHA esatto 18243be.
