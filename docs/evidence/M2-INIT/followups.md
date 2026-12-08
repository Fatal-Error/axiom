# M2-INIT — follow-up dalla review DEEP (round 1)

Non bloccanti (D007 P3); da valutare prima del cutover o in AXI-012/AXI-024.

- I1 — Limite di profondità della discovery silenzioso (`detect.go`, MaxDepth=4): segnalare le directory tagliate.
- I2 — Flag monorepo con solo `compose.yaml` in una sottodirectory; repository senza commit: il branch corrente diventa integration branch senza ambiguità (documentato).
- I3 — Il campo `tracker` della config è ignorato da init (`tasks.json` fisso); un `tasks.json` estraneo è tenuto come keep-project senza avviso.
- I4 — Finestra plan/apply: un `create` non ricontrolla che il target sia ancora assente; nessun lock contro due `--apply` concorrenti (solo processi locali concorrenti).
- I5 — Un commento aggiunto a `.axiom/config.toml` la rende keep-customized con proposta a ogni run (rumore, nessuna perdita).
- I6 — Nessun test automatico per recovery dopo crash (journal `in-progress`) né per `rollback-failed`; procedura manuale documentata.

## Round 2 (APPROVED)

- I7 — Se `ensureBackupDir` o il primo salvataggio del journal falliscono, restano directory vuote e `.axiom/backup/.gitignore` (area di Axiom, nessun file di progetto scritto).
- I8 — `templates.Render` costruisce le coppie in ordine di mappa: oggi è deterministico perché nessuna chiave è prefisso di un'altra; ordinare le chiavi se se ne aggiungono.
- Incidente di review: il reviewer del round 2 ha eseguito per errore `axiom init --apply` nella radice del repository Axiom (cd fallito in uno script). Solo operazioni `create` (proposte, `docs/TASKS.md`, `docs/evidence/README.md`, config, manifest, backup); nessun file esistente modificato. File spostati nello scratchpad, stato verificato dal coordinatore con `git status --short --ignored` identico all'iniziale. Esito utile: su un repository reale i file preesistenti sono rimasti intatti con proposte separate.
