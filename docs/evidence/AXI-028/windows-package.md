# AXI-028-AC02 — Pacchetto unico di validazione nativa Windows

Pacchetto `axiom-windows-validation-20261209-axi028.zip` (non versionato, in `.build/windows-validation/`):

| Oggetto | Valore |
|---|---|
| Zip | SHA-256 `591dbdb1b4e3c3b83ef289edf46e5f03719d7e263a54151590d96900232a07d4`, 39 file |
| `SHA256SUMS` del pacchetto | `c54d2e6b4c74fb5ce181d6763ecb77ce679ce114a0fd26298c5b8ad35074a9e2` (38 voci: ogni file tranne sé stesso, compreso `dist/axiom-bb7cec5cff97/SHA256SUMS`; verificato con `sha256sum -c`) |
| Commit sotto test | `bb7cec5cff9790b120c5dfe936dabea4e7bb3df8`, tree `6218982a0b739d95fa8ff424a615c704ab2d2105` |
| `repo/axiom.bundle` | `main` `33a3b4b`, `axiom/m6-gate` `bb7cec5` |
| `repo/gatling.bundle` | stesso file del pacchetto AXI-017 (SHA-256 `347dab90…86d4`), `main` `96c7632` |
| Distribuzione | `dist/axiom-bb7cec5cff97`: `windows-amd64/axiom.exe` `2c2af359…42ed6`, `windows-arm64/axiom.exe` `097e7410…9842`, identici alla build della distribuzione collaudata su Linux (build riproducibile) |
| Binari di test | `native/windows-{amd64,arm64}`: 10 binari ciascuno (compreso `axiom-e2e.test.exe`), hash nei `manifest.json` |
| Istruzioni | `WINDOWS-VALIDATION.md` + `tools/winval.ps1` (helper del pacchetto AXI-017, riferimenti aggiornati) |

Scenari, gli stessi di AC01:
- installazione dalla distribuzione in un prefisso isolato e `version`;
- suite completa dei binari di test nativi, compresi i test Micro (AXI-026) e di sostituzione atomica (AXI-027);
- collaudo E2E con il binario installato: progetto nuovo e copia di Gatling, Macro e Micro, micro-task concorrenti da processi distinti;
- riesecuzioni mirate: `TestInitPartialFailureRollsBack` ×20, che falliva in modo intermittente prima di AXI-027, ed E2E ×3;
- controllo che checkout e sorgente Gatling restino intatti;
- disinstallazione.

Aggregati per AXI-026, AXI-027 e AXI-028; macOS dichiarato BLOCKED.

Esito Windows: eseguito il 2026-12-09, vedi la sezione "Esecuzione nativa Windows" in fondo (era NOT_RUN al primo submit).

Round 2 (review DEEP round 1 APPROVED con un P2 non bloccante): il `SHA256SUMS` del pacchetto ometteva `dist/axiom-bb7cec5cff97/SHA256SUMS` (un file corrotto in transito avrebbe dato FAIL invece di BLOCKED). Rigenerato escludendo solo `./SHA256SUMS` e rifatto lo zip; il resto del pacchetto è invariato. Lo zip del round 1 è conservato come `axiom-windows-validation-20261209-axi028-r1.zip`: non va usato.

## Esecuzione nativa Windows (2026-12-09) — eseguita

Il pacchetto `axiom-windows-validation-20261209-axi028.zip` (quello del round 2) è stato eseguito da un agente Claude Code sulla macchina del proprietario, dalle 21:24:14Z alle 21:28:58Z. L'evidenza restituita è `axiom-windows-evidence-20261209T212939Z.zip`, SHA-256 `b93527af7efb96be9e5a8102da2c41292c9eef669ba213d152f485b4b9dfc725`, verificato contro il `.sha256` allegato.

La copia è in `windows-20261209T212939Z/`:
- tutti i file dello zip;
- `ZIP-CONTENTS.sha256` con gli hash dei 42 file originali;
- `REDACTED.txt` con gli 8 file oscurati: nome utente Windows → `<user>`, indirizzo e nome della share SMB → `<host>` e `<share>`;
- nessun altro byte cambiato.

Il PATH utente non compare nell'evidenza. I log sono versionati nonostante la regola `*.log`.

**Macchina.** Windows 11 Pro 10.0.26300 amd64, PowerShell 5.1.26100, Git 2.54.0, utente non elevato, Modalità sviluppatore attiva, Smart App Control off (`machine.json`).

**Clone.** Dal bundle a `bb7cec5cff9790b120c5dfe936dabea4e7bb3df8` (tree `6218982a`). Gatling su `main` `96c7632`. Integrità del pacchetto 38/38 prima e dopo.

**Codice invariato.** Il codice sotto test è invariato da `bb7cec5` a `main` `166e390`: `git diff --stat bb7cec5 166e390` su `cmd internal e2e templates tests scripts install.sh install.ps1 go.mod` è vuoto.

| Controllo | Esito originale del runner/agente | Evidenza |
|---|---|---|
| W028-INSTALL | PASS: exit 0; hash installato = dist = `2c2af359…42ed6`; `version` riporta `0.0.0-dev+bb7cec5cff97` e `windows` | `evidence/cli/install.json` |
| W026-MICRO | PASS: 12/12 test Micro, compresi i 3 con symlink (nessuno SKIP) | `evidence/native/outcomes.json`, log `cmd-axiom` |
| W027-REPLACE | PASS: 3 test `Replace*` e `TestInitPartialFailureRollsBack` | log `store` e `project` |
| W027-RERUN | PASS: `TestInitPartialFailureRollsBack` 20/20 | `evidence/rerun/` |
| W028-E2E | PASS: `TestE2ENewProject` e `TestE2EExistingProjects`, compreso `/gatling`, con Macro, Micro e micro-task concorrenti | log `e2e` |
| W028-E2E-RERUN | PASS: 3/3 su progetto nuovo e 3/3 su progetti esistenti | `evidence/rerun/counts.json` |
| W-SUITE | **PARTIAL**, exit 2: 138 pass, 0 fail, 1 skip | `evidence/native/runner-output.txt`, `evidence/native/results/report.json` |
| W-CLEAN | PASS: diff del clone, diff del sorgente Gatling e status del clone vuoti | `evidence/*-diff.txt`, `evidence/axiom-clone-status.txt` |
| W028-UNINSTALL | PASS: exit 0, prefisso rimosso, PATH utente non toccato | `evidence/cli/uninstall.json` |

**Verifica indipendente del coordinatore (Linux).**
- I conteggi `--- PASS`/`--- FAIL`/`--- SKIP` nei 10 log coincidono con `report.json`: 138/0/1.
- L'unico SKIP è `TestDetectReadsNoContentAndRunsNoCode` (`internal/project`), che usa permessi POSIX e un hook `sh`: è lo stesso SKIP strutturale di AXI-024.
- Nessun panic e nessun 0xc0000005 nei log.

**Aggregati originali.** AXI-026, AXI-027 e AXI-028 risultano Windows **PARTIAL** e macOS **BLOCKED**. Gli esiti del runner sono preservati: nessun test è stato alterato e nessuno stato è stato riclassificato.

**Decisione del proprietario (2026-12-09).** Il proprietario accetta formalmente il PARTIAL come esito Windows, con lo stesso precedente di AXI-024: dipende esclusivamente dallo SKIP POSIX, non applicabile a Windows.

**Deviazione documentata: share SMB.**
- Il pacchetto è stato eseguito da una share di rete SMB mappata (`Y:`, NTFS), non da una cartella locale come chiedono le istruzioni.
- Clone, prefisso isolato e cartelle di lavoro dei test erano locali, sotto `%USERPROFILE%\axiom-winval-work`. Binari di test e installer sono stati eseguiti dalla share.
- L'integrità del pacchetto è risultata pulita prima e dopo, e l'installato coincide byte per byte con la dist.
- Effetto sull'esito: nessuno. Una riesecuzione da cartella locale non è stata richiesta.
- Il precedente `axiom-winval-work` è stato rinominato, non cancellato, come prescritto.

**macOS — BLOCKED.** Nessuna macchina macOS è disponibile (decisione del proprietario, come per AXI-024).

**Mappatura AC02.** PASS con PARTIAL Windows accettato. Il pacchetto unico, gli stessi scenari di AC01 e la suite completa sono stati eseguiti nativamente. L'esito è registrato senza risultati non eseguiti; macOS è dichiarato BLOCKED.
