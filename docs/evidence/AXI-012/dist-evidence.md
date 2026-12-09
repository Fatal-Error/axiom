# AXI-012 — Distribuzione CLI e installer — evidenza

Branch `axiom/m2-dist`. Codice: `scripts/dist.py`, `install/install.sh`, `install/install.ps1`, comando `axiom version` (`cmd/axiom/main.go`), test `tests/test_dist.py`. Contratto: docs/CLI-CONTRACTS.md, sezione "Distribuzione e installer".

## Linux (x86_64, Go 1.27.4 locale) — eseguito

| Comando | Esito |
|---|---|
| `python3 tests/test_dist.py -v` | 3/3 OK (23 s) |
| `scripts/dist.py` due volte con stessa versione (linux/amd64, windows/amd64, darwin/arm64) | `SHA256SUMS` identici: build riproducibile |
| `file` sui binari | ELF x86-64 statico; PE32+ console x86-64; Mach-O 64-bit arm64 (PIE) |
| `go test -race -count=1 ./...`, `go vet ./...`, `gofmt -l` | OK |
| `python3 scripts/verify.py` | 2/2 PASS |

`tests/test_dist.py`:
- `test_build_all_targets_with_checksums`: 6 target, ogni hash in `SHA256SUMS` corrisponde, formato eseguibile corretto per OS (ELF/MZ/Mach-O), installer e `VERSION` inclusi; una `--out` esistente è rifiutata.
- `test_install_upgrade_uninstall_in_user_prefix`: installazione in `$HOME/.local/bin` senza privilegi, `axiom version` riporta la versione di build, reinstallazione senza file temporanei residui, `XDG_BIN_HOME` rispettato, disinstallazione che lascia la directory bin dell'utente, seconda disinstallazione innocua.
- `test_refusals_leave_everything_untouched`: binario manomesso (checksum), root (simulato), prefisso relativo, file estraneo omonimo (né sostituito né rimosso), symlink al posto del binario (mai seguito, destinazione intatta).
- In ogni test la directory corrente è un repository Git il cui albero (`.git` compreso) è verificato identico byte per byte alla fine: **installazione e disinstallazione non toccano repository** (AC01).

## Windows e macOS — da eseguire nativamente dal proprietario

`install.ps1` non è stato eseguito: questa macchina non ha PowerShell e non ci sono macchine Windows/macOS. La build macOS è verificata (Mach-O arm64 e amd64 prodotti e riproducibili); la smoke nativa no.

Procedura (dalla distribuzione costruita con `scripts/dist.py`, copiata sulla macchina; nessun download):

Windows (PowerShell utente non elevato, cwd dentro un repository Git qualsiasi):
1. `git status --porcelain` e `(Get-ItemProperty HKCU:\Environment).Path` → annotare. Ripetere i passi 2–6 anche con un PATH utente di **una sola voce** (caso tipico di un utente nuovo: `%USERPROFILE%\AppData\Local\Microsoft\WindowsApps`).
2. `powershell -ExecutionPolicy Bypass -File <dist>\install.ps1 -AddToPath` → exit 0, `installed ...\Programs\Axiom\axiom.exe`.
3. Nuovo terminale: `axiom version` → JSON con la versione della distribuzione; `(Get-ItemProperty HKCU:\Environment).Path` contiene il prefisso.
4. Manomettere una copia della distribuzione (aggiungere un byte a `windows-amd64\axiom.exe`) e rilanciare con `-Dist <copia>` → exit 1, `checksum mismatch`.
5. Da PowerShell elevata: `install.ps1` → exit 2, `refusing to run elevated`.
6. `install.ps1 -Uninstall` → `removed ...`, voce rimossa dal PATH utente, directory rimossa; `(Get-ItemProperty HKCU:\Environment).Path` identico al valore del passo 1 (voci separate da `;`, nessuna concatenazione).
7. `git status --porcelain` identico al punto 1.

macOS (Terminal, utente normale, cwd in un repository Git): `sh <dist>/install.sh` → installato in `~/.local/bin/axiom`; `~/.local/bin/axiom version`; `sh <dist>/install.sh --uninstall`; oppure direttamente `python3 tests/test_dist.py -v` con Go locale.

Registrare comandi, exit code, SHA del commit e versione in questo file.

## Pre-review indipendente (prima della smoke nativa)

Reviewer fresh-context STANDARD su 539ace5: CHANGES_REQUESTED, corretto prima della consegna al proprietario.
- P1 `install.ps1`: un PATH utente di una sola voce tornava come stringa (`return @(...)` srotolato) e `-AddToPath` concatenava le due voci. Corretto con `@(Get-UserPathEntries)`; passo dedicato nella smoke Windows (non eseguibile qui).
- P2 distribuzione costruita su Windows inutilizzabile su Linux/macOS (CRLF in `install.sh` e `SHA256SUMS`). Corretto: `*.sh text eol=lf`, `VERSION`/`SHA256SUMS` scritti in LF, `install.sh` tollera CRLF; test `test_distribution_built_on_windows_installs`.
- P3 corretti: hash calcolato sulla copia installata (entrambi gli installer), `sha256sum` da stdin (percorsi con backslash), target duplicati, `--out` file, messaggio per `XDG_BIN_HOME` relativo, PowerShell a 32 bit su Windows a 64 bit, prefisso relativo al drive, `Test-Axiom` eseguito da `%SystemRoot%`, test per voce mancante in `SHA256SUMS`. Documentati: riproducibilità solo a parità di toolchain e ambiente; binario Axiom senza `version`; differenza sulla directory vuota.
- P3 aperti: trap EXIT non eseguita da dash su SIGINT (file temporaneo innocuo nel prefisso); voci `%VAR%` equivalenti al prefisso non riconosciute; nessun test Go unitario di `axiom version` e `tests/test_dist.py` non è in `scripts/verify.py` (richiede Go).

## Limitazioni

- Binari non firmati (Authenticode/notarizzazione): firma e pubblicazione richiedono decisioni e credenziali del proprietario. darwin/arm64 riceve la firma ad-hoc del linker Go; file scaricati da Internet sarebbero in quarantena (non applicabile alla copia locale).
- Il lock Windows del tracker Go ha difetti noti (D008, AXI-024): la smoke Windows verifica l'installer e `axiom version`, non il tracker.

## Prima esecuzione nativa Windows (2026-12-09, commit 73882c7) — FAIL

Pacchetto `axiom-windows-validation-20261208` eseguito da un agente sulla macchina del proprietario (Windows 11 Pro 10.0.26300 amd64, Windows PowerShell 5.1.26100, utente non elevato). Evidenza `axiom-windows-evidence-20261209T141652Z.zip`, SHA-256 `7663a65aa72b601b1aadd7081e1128bdc4324c1e66c3c8dd82f16be1c2ed70de` (verificato); file comuni in `docs/evidence/AXI-024/windows-20261209/` (`summary.json`, `REPORT.md`, `commands.log`, `steps/`, `ZIP-CONTENTS.sha256`), file AXI-012 verbatim in `windows-20261209/`. Esclusi perché contengono il PATH utente completo del proprietario: `user-path-backup.json`, `path-restored.json`, `V012-A-PATH.json`, `V012-A-UNINSTALL.json` (e `final-state.json`); verificabili tramite `ZIP-CONTENTS.sha256` e lo zip del proprietario.

Esito AXI-012 Windows: **FAIL**; macOS BLOCKED.
- FAIL: V012-A-INSTALL, A-PATH, A-NEWTERM, A-REINSTALL, TAMPER (exit 1 ma `not found` invece di `checksum mismatch`), FOREIGN (install: `not found` invece di `not Axiom`), A-UNINSTALL (nulla installato), B-INSTALL, B-PATH, B-NEWTERM. Tutti per la stessa causa.
- PASS: V012-REL-PREFIX, V012-ELEVATED (eseguito dal proprietario, exit 2 `refusing to run elevated`), A-UNINSTALL-AGAIN, B-UNINSTALL (vacuo), PATH-RESTORED, REPO (repository intatto, AC01).
- Diagnostica del validatore (`windows-20261209/DIAG-dist-default.json`): con `-Dist` esplicito, o con directory corrente = distribuzione, installazione e disinstallazione riescono e l'hash installato coincide con la distribuzione.

**Causa.** `install.ps1` dichiarava `[CmdletBinding()]` e `param([string]$Dist = $PSScriptRoot, ...)`. In Windows PowerShell 5.1 `$PSScriptRoot` è vuoto nel default di `param()` di uno script avanzato avviato con `-File` (probe: vuoto con `[CmdletBinding()]`, valorizzato senza; sempre valorizzato nel corpo). `$Dist` vuoto veniva poi risolto rispetto alla directory corrente: il flusso documentato (directory corrente dentro un repository) falliva sempre. I test Linux non potevano rilevarlo (nessun PowerShell qui).

**Correzione.** `$Dist` senza default in `param()`; nel corpo, dopo `param()`, `if (-not $Dist) { $Dist = $PSScriptRoot }`. `[CmdletBinding()]` e `-Dist` esplicito invariati (un percorso relativo esplicito resta risolto rispetto alla directory corrente). Contratto aggiornato in docs/CLI-CONTRACTS.md.

**Altri script PowerShell.** Versionati: `install/install.ps1` e `tests/native/run-native.ps1` (AXI-024); nel pacchetto di validazione `tools/winval.ps1` e gli `steps/*.ps1`. Solo `install.ps1` usava `$PSScriptRoot` in un default di `param()`; gli altri lo usano nel corpo (`run-native.ps1`: `$here = $PSScriptRoot`, eseguito con successo sulla stessa macchina). Nessun difetto analogo.

**Test di regressione** (`tests/test_dist.py`, 7/7 OK su Linux):
- `PowerShellScripts.test_no_script_location_in_param_defaults`: nessuno script `*.ps1` versionato usa `$PSScriptRoot`, `$PSCommandPath` o `$MyInvocation` nei default di `param()`; fallisce su `install.ps1` a 73882c7 (verificato), passa con la correzione.
- `PowerShellScripts.test_check_detects_the_original_defect`: il controllo riconosce il frammento difettoso originale e accetta quello corretto.
- `Dist.test_install_from_another_directory`: `install.sh` invocato con percorso relativo da una directory diversa dalla distribuzione installa e disinstalla.
- Prova nativa: il nuovo pacchetto di validazione Windows (solo AXI-012) ripete tutti i V012-* e aggiunge V012-CWD-REL (script relativo, directory corrente diversa dalla distribuzione) e V012-CWD-OTHER (directory corrente e prefisso con spazio e lettera non ASCII), entrambi senza `-Dist`.

## Review indipendente della correzione e del nuovo pacchetto (2026-12-09)

Reviewer fresh-context STANDARD (`standard-reviewer-axi012-fix-1`) su 7cd0919..73a5de1 e sul pacchetto `axiom-windows-validation-20261209-axi012`: **APPROVED**, nessun P0/P1/P2. Verificati: test 7/7, verify 2/2, go vet/test, il test statico rileva il difetto a 73882c7, distribuzione ricostruita con `SHA256SUMS` identico, riferimenti del pacchetto, bundle, zip = directory. Esecuzione Windows/macOS non verificabile qui.

Follow-up P3 (non bloccanti, codice e pacchetto approvati non modificati):
- P3-1: il controllo statico analizza anche gli script copiati nelle evidenze (`docs/evidence/**/*.ps1`); conviene escludere `docs/evidence/`.
- P3-2: nel prompt il passo `24-axi012-cwd` (§3.3) precede `23-axi012-repo` (§3.4); passi indipendenti, solo ordine di lettura.
- P3-3: la tolleranza sui caratteri non ASCII mal decodificati vale solo con `profile_non_ascii`; V012-CWD-OTHER usa "è" nel prefisso (decisivi comunque hash e `PrefixRemoved`).
- P3-4: `-Dist` relativo esplicito non esercitato nativamente; con `$PSScriptRoot` vuoto (esecuzione via `iex`/pipe, fuori dal flusso supportato) nessun errore esplicito.

## Nuovo pacchetto di validazione Windows (solo AXI-012)

`.build/windows-validation/axiom-windows-validation-20261209-axi012.zip` (ignorato da Git), SHA-256 `90c71c2401af099e5135e358e5bdbb8735a8a30f8e4f0d6faca9c4673ef7fea6`, anche nel `.zip.sha256` accanto. Commit sotto test 73a5de1bdf134692f2e167a72c2ff12f35bba0a5, distribuzione `axiom-73a5de1bdf13` (`0.0.0-dev+73a5de1bdf13`) ricostruita da un checkout pulito; bundle con `main` e `axiom/m2-dist`; prompt `WINDOWS-VALIDATION.md` e helper `tools/winval.ps1` derivati dal pacchetto revisionato del 2026-12-08 (AXI-024 rimosso: già validato, codice invariato). macOS resta BLOCKED.

## Seconda esecuzione nativa Windows (2026-12-09, commit 73a5de1) — PASS

Pacchetto `axiom-windows-validation-20261209-axi012` eseguito da un agente sulla macchina del proprietario (Windows 11 Pro 10.0.26300 amd64, Windows PowerShell 5.1.26100, utente non elevato, Smart App Control Off), 15:00–15:06 UTC. Evidenza `axiom-windows-evidence-20261209T150703Z.zip`, SHA-256 `5db662c8f39e349a92350155093e95d1179efbc49f91aac5b6af0fc83e1dd9be` (verificato contro il `.zip.sha256`; `testzip` senza errori, nessun percorso fuori dalla cartella di estrazione, estrazione con `python3 -I`). Distribuzione `axiom-73a5de1bdf13` (`0.0.0-dev+73a5de1bdf13`); bundle con `main` 5ac453e e `axiom/m2-dist` 73a5de1.

**Completezza.** 51 file; `summary.json` elenca 24 controlli (18 obbligatori), ogni file di evidenza citato esiste, `open_questions` vuoto. Controllato con uno script sui 18 obbligatori: tutti **PASS**. V012-A-INSTALL, A-PATH, A-NEWTERM, A-REINSTALL, TAMPER (exit 1 `checksum mismatch`), REL-PREFIX (exit 2), FOREIGN (exit 1 `not Axiom`), ELEVATED (eseguito dal proprietario, exit 2 `refusing to run elevated`), A-UNINSTALL, A-UNINSTALL-AGAIN, B-INSTALL, B-PATH (PATH a voce singola, P1 assente), B-NEWTERM, B-UNINSTALL, PATH-RESTORED (PATH utente identico al backup), CWD-REL e CWD-OTHER (regressione `$PSScriptRoot` assente, anche con spazio e `è`), REPO (`repo-diff.txt` vuoto: **AC01**). Deviazioni solo procedurali (ordine dei passi, verifiche aggiuntive in sola lettura), elencate in `summary.json`.

**Copia nel repository.** Si trova in `windows-20261209T150703Z/`, senza dati personali. Elenco dei file modificati: `REDACTED.txt`, 20 file. Le modifiche sono di due tipi:
- il nome utente Windows nei percorsi del profilo è sostituito da `<user>`;
- gli 8 valori con il PATH utente completo sono sostituiti da `<redacted: user PATH, N entries>`. I file interessati sono `user-path-backup.json`, `path-restored.json`, `V012-A-PATH.json`, `V012-A-REINSTALL.json`, `V012-A-UNINSTALL.json`, `V012-A-UNINSTALL-AGAIN.json` e `final-state.json`.

I booleani calcolati sulla macchina restano invariati: `EntriesEqualOriginalPlusPrefix`, `PrefixCount`, `Restored`. `ZIP-CONTENTS.sha256` riporta gli hash dei file **originali**, quindi l'integrità resta verificabile sullo zip conservato dal proprietario; i file oscurati hanno hash diversi. Lo zip originale non è versionato.

**Codice.** Tra 73a5de1 e l'head sottomesso cambiano solo `docs/` e `tasks.json`, compreso il merge di main: `git diff --stat 73a5de1 HEAD -- . ':!docs' ':!tasks.json'` è vuoto.

**Esito AC02.** Smoke Windows **PASS**, smoke Linux **PASS** (sezione Linux), build macOS verificata (Mach-O arm64/amd64 riproducibili). Smoke nativa macOS **BLOCKED**: non c'è nessuna macchina macOS e non è stata eseguita né considerata superata. Il criterio la ammette come "registrata o bloccata"; il proprietario ha confermato il blocco il 2026-12-09. La prova macOS resta obbligatoria prima della release multipiattaforma (AXIOM-SPEC).
