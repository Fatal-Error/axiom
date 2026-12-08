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
