# Axiom - validazione nativa Windows (AXI-012, AXI-024)

Macchina: Windows 11 Pro 10.0.26300, amd64, PS 5.1.26100, Git 2.54.0, non elevato, Smart App Control Off, Modalita sviluppatore ON.
Agente: Claude Code (claude-opus-5-5). Esecuzione: 2026-12-09 14:04-14:15 UTC.

## Aggregati

| Task | Windows | macOS |
|---|---|---|
| AXI-012 (73882c7) | **FAIL** | BLOCKED (nessuna macchina macOS) |
| AXI-024 (18243be) | **PARTIAL** | BLOCKED (nessuna macchina macOS) |

## Controlli

| ID | Stato | Motivazione |
|---|---|---|
| V0-ENV / INTEGRITY / UNBLOCK / BUNDLE | PASS | prerequisiti ok; integrita 31/31 prima e dopo |
| V024-CLONE | PASS | head/tree corretti |
| V024-RUN-amd64 | PARTIAL | exit 2: 67 pass, 0 fail, 1 skip (solo POSIX) |
| V024-KEYTESTS | PASS | i tre test chiave passano |
| V024-NOCRASH | PASS | nessun marcatore di crash, nessun log vuoto |
| V024-SKIPS | PARTIAL | unico skip ammesso: TestDetectReadsNoContentAndRunsNoCode (POSIX) |
| V024-STRESS | PASS | 20/20 run, 3 pass ciascuno |
| V024-CLEAN | PASS | clone pulito, HEAD corretto |
| V024-RUN-amd64-emulated, V024-DEVMODE | N/A | macchina x64; devmode gia attiva nel run 1 |
| V012-A-INSTALL | FAIL | exit 1 `<cwd>\windows-amd64\axiom.exe not found` |
| V012-A-PATH / A-NEWTERM / A-REINSTALL | FAIL | conseguenze dell'installazione mancata |
| V012-TAMPER | FAIL | exit 1 ma messaggio `not found`, non `checksum mismatch` |
| V012-REL-PREFIX | PASS | exit 2, prefisso relativo rifiutato |
| V012-FOREIGN | FAIL | install: messaggio `not found` invece di `not Axiom: not replaced`; uninstall corretto; hash invariato |
| V012-ELEVATED | PASS | proprietario: `refusing to run elevated`, exit 2 |
| V012-A-UNINSTALL | FAIL | `axiom is not installed` invece di `removed ...` (nulla installato) |
| V012-A-UNINSTALL-AGAIN | PASS | not installed, PATH invariato |
| V012-B-INSTALL / B-PATH / B-NEWTERM | FAIL | stesso difetto; regressione P1 non esercitata |
| V012-B-UNINSTALL | PASS (vacuo) | esiti osservati, ma nulla da rimuovere |
| V012-PATH-RESTORED | PASS | PATH utente identico al backup |
| V012-REPO | PASS | repo-diff vuoto |

## Difetto AXI-012 (riproduzione)

`install.ps1` dichiara `[CmdletBinding()]` e `param([string]$Dist = $PSScriptRoot, ...)`. In Windows PowerShell 5.1 `$PSScriptRoot` e **vuoto nel default del param() di uno script avanzato** avviato con `-File`. `$Dist` diventa quindi la directory corrente (riga 56). Riproduzione:

```
cd <qualsiasi cartella diversa da dist>
powershell -NoProfile -ExecutionPolicy Bypass -File <dist>\install.ps1 -AddToPath
-> ERROR: <cwd>\windows-amd64\axiom.exe not found ... (exit 1)
```

Probe minimale (`AXI-012/DIAG-dist-default.json`, `steps/21d-*`): con `[CmdletBinding()]` default vuoto, senza valorizzato. Con `-Dist <dist>` esplicito, oppure con cwd = dist, installazione e disinstallazione riescono (hash = distribuzione).

## Cosa resta da fare

- Correggere AXI-012 (lo sviluppatore, non il validatore) e rieseguire tutti i V012-*, in particolare TAMPER, FOREIGN e il giro B (regressione P1).
- AXI-024: decidere se lo skip solo POSIX, strutturale su Windows, rende accettabile il PARTIAL come esito Windows.
- macOS: smoke e suite nativa ancora da eseguire (BLOCKED).
