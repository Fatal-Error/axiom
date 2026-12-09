# AXI-012 — validazione nativa Windows (seconda esecuzione)

Commit `73a5de1bdf134692f2e167a72c2ff12f35bba0a5` · distribuzione `0.0.0-dev+73a5de1bdf13` · Windows 11 Pro 10.0.26300 amd64, Windows PowerShell 5.1.26100, utente non elevato, Smart App Control Off · agente Claude Code · 2026-12-09 15:00–15:06 UTC. AXI-024 non eseguito (già chiuso).

| ID | Stato | Motivazione |
|---|---|---|
| V0-REPAIR / ENV / INTEGRITY / UNBLOCK / BUNDLE | PASS (prereq) | Nessun tentativo precedente di questo pacchetto; ambiente conforme; 15 file integri; bundle con head attese |
| V012-A-INSTALL | PASS | exit 0, `installed … (0.0.0-dev+73a5de1bdf13)` + `added …`; hash = dist; nessun residuo |
| V012-A-PATH | PASS | ExpandString; voci originali + Prefix in coda, una volta |
| V012-A-NEWTERM | PASS | nuovo terminale risolve `<Prefix>\axiom.exe`; `version` corretto |
| V012-A-REINSTALL | PASS | nessun nuovo `added`; Prefix una volta |
| V012-TAMPER | PASS | exit 1 `checksum mismatch for windows-amd64/axiom.exe`; installazione intatta |
| V012-REL-PREFIX | PASS | exit 2 `-Prefix must be an absolute path`; nessuna `rel` nel clone |
| V012-FOREIGN | PASS | install/uninstall exit 1 `not Axiom`; file estraneo invariato |
| V012-ELEVATED | PASS | eseguito dal proprietario: exit 2 `refusing to run elevated` |
| V012-A-UNINSTALL | PASS | `removed …` ×2; Prefix assente; voci = originali (raw senza il `;` finale dell'originale: differenza prevista) |
| V012-A-UNINSTALL-AGAIN | PASS | exit 0 `axiom is not installed in …`; PATH invariato |
| V012-B-INSTALL | PASS | PATH a una voce: installazione + `added` |
| V012-B-PATH | PASS | raw esattamente `%USERPROFILE%\AppData\Local\Microsoft\WindowsApps;<Prefix>` (P1 assente) |
| V012-B-NEWTERM | PASS | come A |
| V012-B-UNINSTALL | PASS | raw esattamente la voce singola; Prefix rimosso |
| V012-PATH-RESTORED | PASS | PATH originale ripristinato byte per byte |
| **V012-CWD-REL** | **PASS** | **regressione `$PSScriptRoot` corretta**: script relativo, cwd `dist\`, senza `-Dist` → installa (hash = dist) e disinstalla |
| **V012-CWD-OTHER** | **PASS** | idem con cwd e prefisso con spazio e `è` |
| V012-REPO | PASS | `repo-diff.txt` vuoto (AC01) |

**Aggregato AXI-012:** Windows **PASS** (18/18 obbligatori PASS); macOS **BLOCKED** (nessuna macchina macOS).

Stato finale: PATH utente identico al backup, prefisso `%LOCALAPPDATA%\Programs\Axiom` assente, integrità del pacchetto invariata, backup archiviato in `%LOCALAPPDATA%\axiom-winval-backup-done-20261209T150548Z`.

Deviazioni (solo procedurali, nessuna sugli helper né sui programmi sotto test): verifica aggiuntiva degli hash del §1 (`02-refs`, rilanciata dopo un difetto di serializzazione dello script del validatore); giro A diviso attorno a V012-ELEVATED; `24-cwd` eseguito prima di `23-repo` così V012-REPO è l'ultimo; eventi CodeIntegrity allegati. Note: lo stderr di `*-NEWTERM` contiene solo un record CLIXML di avanzamento di PowerShell, non un errore.

**Cosa resta:** review indipendente e decisione di chiusura del coordinatore; smoke nativa macOS (BLOCKED).
