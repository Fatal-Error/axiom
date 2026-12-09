# Dati personali nella storia Git (inventario, 2026-12-09)

Decisione del proprietario (2026-12-09): documentare, non riscrivere ancora la storia. La bonifica avverrà separatamente, prima del primo push. Questo file non riporta il dato stesso.

## Nome utente Windows del proprietario (percorsi `C:\Users\<user>\...`)

Commit che lo introducono:

| Commit | Data | Oggetto |
|---|---|---|
| e627c1e | 2026-12-09 | evidence(AXI-024): risultati nativi Windows al commit 18243be (verbatim) |
| 94d89d7 | 2026-12-09 | evidence(AXI-024): log nativi verbatim (ignorati da .gitignore) e resume.json; esclusioni documentate |
| 73a5de1 | 2026-12-09 | evidence(AXI-012): prima esecuzione nativa Windows (FAIL), causa e correzione |

File che lo contengono ancora (su main e sui branch che li includono):
- `docs/evidence/AXI-024/windows-20261209/`: `summary.json`, `commands.log`, `clone.json`, `runner-amd64-output.txt`, `steps/21e-axi012-a-elevated-uninstall.ps1`.
- `docs/evidence/AXI-012/windows-20261209/`: `clone.json`, `DIAG-dist-default.json`, `elevated-output.txt`, `V012-A-INSTALL.json`, `V012-A-REINSTALL.json`, `V012-A-UNINSTALL-AGAIN.json`, `V012-B-INSTALL.json`, `V012-B-PATH.json`, `V012-B-UNINSTALL.json`, `V012-FOREIGN.json`, `V012-TAMPER.json`.

La copia della seconda esecuzione (`docs/evidence/AXI-012/windows-20261209T150703Z/`) è oscurata e non lo contiene.

## PATH utente completo

Non è mai stato versionato. Le voci caratteristiche del PATH non compaiono in nessun commit di nessun ref (`git log --all -S`). I file che lo contenevano sono stati esclusi (prima esecuzione) o oscurati (seconda).

## Altri dati

I metadati Git (autore e committer di ogni commit) contengono nome ed e-mail del proprietario. Una bonifica della storia dovrà decidere anche su questi.

Ricerca ripetibile, senza stampare il dato: `git log --all -S"<nome utente>"` e `git grep -il "<nome utente>" <ref>`.
