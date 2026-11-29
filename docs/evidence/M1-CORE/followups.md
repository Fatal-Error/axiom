# M1-CORE — Follow-up P3 (non bloccanti)

Registrato per la direttiva del product owner (2026-11-29): finding P3 non bloccano il ciclo di review; non vanno corretti in codice già approvato. Associati a task, commit e review di riferimento. Il gate M1 (AXI-009) deve verificare che i follow-up siano tracciati o risolti.

| # | Task | Finding | Commit / Review | Priorità | Azione |
|---|---|---|---|---|---|
| F1 | AXI-004 | `validate.go` + `query.go`: loop dereferenzi task senza nil check (latent only; Load rifiuta null tasks) | d0329b0 / ohm-subagent (block, APPROVED) | P3 | Backlog tecnico: nil guard nei loop di validazione/query |
| F2 | AXI-004 | `requirements_source` vuoto riportato come `baseline.path_escape` (code mislabeled; messaggio chiaro) | d0329b0 / ohm-subagent (block, APPROVED) | P3 | Backlog tecnico: code distinto per path_escape vs empty source |
| F3 | AXI-006 | AC01 cita parità DEEP fixture; nessun test DEEP-mode in query_test.go (FAST/STANDARD coperti) | d0329b0 / ohm-subagent (block, APPROVED) | P3 | Backlog tecnico: test parità DEEP in Ready/brief |
| F4 | AXI-005 | crash worker load-failure path exits 3 (collide con crash hook exit 3) | d0329b0 / bohr-subagent (deep, APPROVED AC01) | P3 | Backlog tecnico: exit code distinto per load failure (es. 5) + assert dedicato |
| F5 | AXI-005 | `TestCrashAfterTempWrite` è var package-level esportata mutabile in produzione | d0329b0 / bohr-subagent (deep, APPROVED AC01) | P3 | Backlog tecnico: unexported name o build-tagged helper |
| F6 | AXI-005 | `sanitizedEnv()` strips all `GIT_*` (più ampio dei repo-discovery overrides; trade-off di sicurezza documentato) | d0329b0 / bohr-subagent (deep, APPROVED AC01) | P3 | Documentato; rivedere a AXI-009 se l'operatore dipende da GIT_CONFIG_* |
| F7 | AXI-005 | syncDir no-op su Windows → durability rename/backup su Windows rests solely on temp file fsync | d0329b0 / bohr-subagent (deep, APPROVED AC01) | P3 | Documentato; verificare a AXI-009 con prova Windows nativa |

## Stato blocco M1-CORE

- AXI-004: DONE (integrata a b071689, review ohm-subagent block APPROVED, evidenze PASS).
- AXI-005: OPEN — AC01 APPROVATO (bohr-subagent deep); AC02 FAIL/OPEN — prova Windows nativa mancante in questo ambiente (R1/R15). Non DONE per regole tracker.
- AXI-006: OPEN — codice approvato (ohm-subagent block); non DONE — dipendenza AXI-005 non DONE.

## Politica di chiusura review (direttiva product owner 2026-11-29)

P0/P1 = correzione obbligatoria; P2 = correzione obbligatoria se compromette requisiti/criteri/sicurezza/correttezza/invarianti, altrimenti debito tecnico documentato; P3 non bloccante = follow-up, nessuna modifica di codice approvato. Ciclo di review concluso a APPROVED con soli finding non bloccanti; i finding residui sono registrati in questo documento e associati a task/commit/review.

## Follow-up di processo (direttiva product owner 2026-11-29)

| # | Finding | Commit / Review | Priorità | Azione |
|---|---|---|---|---|
| F8 | Rendere la politica di classificazione finding e chiusura review (D007) una funzionalità nativa e configurabile di Axiom (es. sezione `review_policy` in config, validazione al done gate) | docs/DECISIONS.md D007 / product owner | P2 | Development task dedicato fuori perimetro M1; non alterare la baseline requisiti di M1 senza resync esplicito |
