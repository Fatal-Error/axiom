# M3-IMPORT — finding e tentativi di AXI-014

## Round 1 (deep-reviewer-m3-import-1, 578b164): CHANGES_REQUESTED

- P2 bloccanti F1 e F2.
- P2 F3, F4, F5.
- P3 vari.

Tutti corretti a 1bd08e2, tranne i P3 registrati come follow-up in docs/evidence/AXI-014/import-evidence.md.

## Round 2 (deep-reviewer-m3-import-2, 1bd08e2): CHANGES_REQUESTED

F1–F5 risultano risolti.

- **N1 — P2 bloccante, introdotto dalla correzione del round 1.**
  - Problema: `cmd/axiom/main.go` (`cmdImport`) legge `--expect-revision` solo con `--apply`. In dry-run il flag è ignorato, anche se non numerico. docs/CLI-CONTRACTS.md e l'evidenza dichiarano invece che un `--expect-revision` non corrente è rifiutato anche in dry-run. La libreria (`ImportPlan`) lo fa, il comando no.
  - Rischio sui dati: nessuno, perché `--apply` ricontrolla sotto CAS.
  - Correzione pronta, non applicata: leggere `--expect-revision` ogni volta che è presente (exit 2 se non numerico), passarlo anche in dry-run, e aggiungere un controllo CLI nel trial.
- N2 — P3: il controllo della revisione dell'envelope nel trial gira solo sul percorso con collisione, dove `revision == current_revision`, quindi non distingue i due casi. Va fatto su un dry-run senza collisioni.
- N3 — P3: quattro mutanti sopravvivono ai test, anche se la logica, verificata a mano, regge:
  - `notPreserved` dopo una decodifica strict riuscita;
  - `checkText` nel percorso del piano;
  - il ricontrollo di `planChecks` sotto lock;
  - una tolleranza estesa a ogni errore prima della scrittura.
- N4 — P3:
  - `GAT-0001` è accettato (3 cifre più suffisso `1`), con `number()` e `TaskRefs` incoerenti;
  - una milestone dichiarata senza task viene scritta con `task_count` 0;
  - in un conflitto `memento-v2`, `current_revision` resta 0 anche se `tasks.json` esiste.

## Esito

Il task è BLOCCATO secondo la regola D007 (sezione Autonomy): la correzione ha introdotto un nuovo finding bloccante, quindi non c'è progresso concreto. I finding bloccanti sono scesi da 2 a 1, ma la regola vale comunque.

Per sbloccare serve la decisione del proprietario: continuare le riparazioni con un round 3 (applicare la correzione di N1 e i P3 economici N2 e N4, poi una nuova review DEEP), oppure un'altra indicazione. Il branch `axiom/m3-import` (1bd08e2 e successivi) non è integrato.

## Round 3 (autorizzato dal proprietario, 2026-12-09)

- N1 corretto.
- Il rischio di concorrenza tra `init --apply` e `import --apply` è stato verificato reale e trattato come bloccante su richiesta del proprietario; è corretto con la creazione esclusiva. I dettagli sono in docs/evidence/AXI-014/import-evidence.md, sezione Round 3.
- Restano follow-up P3: N3, N4, i P3 del round 1 e le finestre sui passi `update` di `init` (I4, senza perdita grazie al backup).

## Round 3 (deep-reviewer-m3-import-3, 6cc9a94): APPROVED

Nessun P0, P1 o P2 bloccante. Follow-up P3 (D007):
- **R3-1:** l'esclusività lato store non ha un test deterministico. Il mutante `store.Create` con rename sopravvive, perché la finestra è di microsecondi. Serve un test che crei `tasks.json` tra il controllo e la pubblicazione.
- **R3-2:** `PublishNew` restituisce errore se la rimozione del temporaneo fallisce dopo un link riuscito, cosa plausibile su Windows con antivirus. Nessuna perdita di dati, ma un esito riportato in modo errato (import "non applicato", journal di `init` "rolled-back"). Una rimozione fallita andrebbe trattata come successo.
- **R3-3:** il rollback di `init` rimuove un file creato senza verificare che sia ancora il suo (scenario: un import di piano concorrente dopo il link). Problema preesistente e molto improbabile. Va confrontato l'hash prima di rimuovere.
- **R3-4:** sui filesystem senza hard link (FAT, exFAT, alcuni SMB/FUSE) `init --apply` e la migrazione ora falliscono in modo esplicito. È una regressione di usabilità, non una perdita di dati; è documentata.
- **R3-5:**
  - l'help di `--expect-revision` è da aggiornare;
  - `--expect-revision ""` è trattato come assente;
  - import-evidence.md cita come "già validati in AXI-024" gli store, ma il percorso `os.Link` non è stato validato in nativo.
- **R3-6:** la regex `TaskRefs` estesa fa comparire `SHA-256`, `ISO-8601` e simili tra le menzioni del brief.
- **I4:** "senza perdita" è un'affermazione leggermente eccessiva. Una scrittura tra la lettura per il backup e il rename di un passo `update` va persa; la finestra è di microsecondi e riguarda solo i documenti gestiti.
