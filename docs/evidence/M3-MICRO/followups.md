# M3-MICRO — Follow-up (D007)

Review DEEP indipendente deepcheck-subagent: CHANGES_REQUESTED a 24ec19a (F1 P2 risolto), APPROVED a 9aacb57. Finding residui non bloccanti, nessuna modifica al codice approvato:

- FM1 (P3 → P2, RISOLTO in 3e021df): revision ripetibile tra lavorazioni quando `.axiom/tasks.json` precedente è illeggibile o cancellato (`micro_new` riparte da `int(time.time())`); un agente obsoleto con quella revision potrebbe superare il CAS su review/done/claim (submit/block/release restano protetti da `--claim`). Correzione proposta: partire dal massimo tra revision recuperabile da `events.jsonl` + 1 e `time()`.
- FM2 (P3 → P2, RISOLTO in d4939a4): `except Exception` in `micro_new` include OSError: una lavorazione valida ma non leggibile (permessi) è trattata come illeggibile e con `--cancel` viene azzerata senza controllo di revision e claim. Correzione proposta: catturare solo ValueError/TypeError/KeyError/AttributeError/SystemExit.
- FM3: parità core Go della modalità Micro (`--micro`, impronta di approvazione, campo `sha256` delle evidenze locali, regola gate) — fuori perimetro D009.
- FM4: `events.jsonl` informativo: append non atomico rispetto al salvataggio e segue symlink piantati.

## Risoluzione FM1/FM2 — prima lavorazione Micro reale (2026-12-08)

Richiesta del product owner; governata in modalità Micro (`.axiom/`, MT-001 FM2, MT-002 FM1, MT-003 gate DEEP), non nel backlog Macro; AXI-025 non riaperto (decisione del product owner). Tracker governante (D009): stabile 0af1397 per MT-001/MT-002, integrato 3e021df per il gate.

- Rivalutazione severità rispetto ad AXI-025-AC01 (D007): FM2 → P2 bloccante (con OSError `new --cancel` azzerava una lavorazione con claim vivi senza CAS: riprodotto su 0af1397, tasks ed evidenze distrutti); FM1 → P2 (revision non monotona tra lavorazioni sul percorso di recupero `--cancel`/tasks.json cancellato).
- FM2, d4939a4: `micro_read` (lstat + read_bytes) prima di interpretare lo stato; OSError o file non regolare fermano `new` anche con `--cancel`; solo il contenuto malformato resta recuperabile con `--cancel`. Test `test_unreadable_live_work_is_never_reset`.
- FM1, 3e021df: nuova revision = max(revision più alta in tasks.json o events.jsonl + 1, orologio), calcolata prima di cancellare file; errori di lettura di events.jsonl e, senza revision in tasks.json, righe non interpretabili rifiutano `new`. Limite residuo accettato dal product owner: `.axiom/` cancellata per intero → solo orologio (protocollo Micro, punto 6). Test `test_revision_monotonic_when_previous_state_is_lost`.
- Verifiche: test_tasks.py 15/15, verify.py 2/2; i due nuovi test falliscono sul tracker 0af1397. Review STANDARD indipendente (blocco MICRO-FM, fresh-context subagent): APPROVED a 3e021df.
- Follow-up P3 residui della review (non bloccanti, codice approvato invariato):
  - FM5 (P3): `new` cancella events.jsonl e lo riscrive poco dopo; un crash in quella finestra, con tasks.json malformato, fa perdere il floor e la ripetizione di `new --cancel` riparte dall'orologio. Correzione proposta: riscrittura atomica di events.jsonl (temp + `os.replace`), insieme a FM4.
  - FM6 (P3): events.jsonl symlink o non regolare ora rifiuta `new` (prima veniva sostituito); va rimosso a mano, il messaggio lo indica.
- Gate MT-003: review DEEP indipendente (fresh-context subagent) APPROVED a e1fff86, integrato su main; lavorazione Micro completata 3/3. P3 del gate (non bloccanti):
  - FM7 (P3): D009 non disciplina i claim provvisori impilati (base_sha di MT-002 = head di MT-001 non ancora revisionato); scelta applicata: tracker stabile 0af1397 fino a review e integrazione. Chiarire il testo di D009.
  - FM8 (P3): `tasks.json` con JSON annidato patologico genera RecursionError (non più recuperabile con `--cancel`); fail-safe, nessuna scrittura; recupero: rimuovere a mano tasks.json (il floor di events.jsonl resta).
  - FM5 riprodotto anche al gate.

## Risoluzione FM4/FM5 — lavorazione Micro (2026-12-08)

Richiesta del product owner; governata in modalità Micro (`.axiom/`, MT-001 FM4+FM5, MT-002 gate DEEP), non nel backlog Macro; AXI-025 resta DONE. Tracker governante (D009): stabile 669b257 per MT-001, integrato 20ebc36 per il gate. Esclusi dal perimetro con accettazione del product owner: fsync e durabilità a perdita di alimentazione.

- Rivalutazione severità rispetto ad AXI-025-AC01 (D007). Dopo FM1 `events.jsonl` è la fonte del floor delle revision quando `tasks.json` è perso o malformato, quindi non è più informativo.
  - FM5 → P2: un `new` interrotto tra la cancellazione e la riscrittura di `events.jsonl`, con `tasks.json` malformato, perdeva il floor; contraddice "idempotente se interrotto" e "revision monotona tra lavorazioni".
  - FM4 → P2: (a) l'evento scritto dopo `tasks.json` poteva restare indietro di una revision (stessa clausola di AC01 se `tasks.json` va poi perso); (b) l'append seguiva un symlink piantato e scriveva fuori da `.axiom/` (confinamento, AXI-025-AC02).
- Correzione congiunta, 20ebc36: `replace_file` (temp + `os.replace`) condiviso da `tasks.json` ed `events.jsonl`; `events.jsonl` non regolare rifiuta la scrittura; l'evento è registrato dopo la validazione e prima di `tasks.json` (un evento delimita le revision, non prova la scrittura: `tasks.json` è autorevole, riga nel protocollo Micro); `new` sostituisce `events.jsonl` invece di cancellarlo.
- Test con interruzione prima di ogni mutazione del filesystem: `test_interrupted_reset_keeps_revisions_monotonic` (FM5), `test_events_never_lag_behind_tasks_json` e `test_events_symlink_is_never_written_through` (FM4). I tre falliscono sul tracker 669b257 e passano su 20ebc36; test_tasks.py 18/18, verify.py 2/2.
- Review STANDARD indipendente (blocco MICRO-EV, fresh-context subagent): APPROVED a 20ebc36. Follow-up P3 (non bloccanti, codice approvato invariato):
  - FM9 (P3): la docstring di `previous_revision` ("tasks.json bounds every event") non è più esatta: `events.jsonl` può essere avanti; con una riga di `events.jsonl` manomessa a N+1 e `tasks.json` valido a N, `new` può riusare N+1, revision mai vista da alcun agente. Correzione: riformulare la docstring.
  - FM10 (P3): un'interruzione prima di `tasks.json` lascia un evento "fantasma" e il retry ripete la stessa revision in `events.jsonl`; leggibilità per l'utente, il codice non se ne serve (documentato nel protocollo).
  - FM11 (P3): `events.jsonl` ora sempre 0o644; byte non UTF-8 di righe manomesse diventano U+FFFD alla riscrittura; su Windows un file tenuto aperto può far fallire la sostituzione (PermissionError non gestito, prima di `tasks.json`, stato consistente). Windows non verificato (AXI-024).
- Gate MT-002: review DEEP indipendente (fresh-context subagent) APPROVED a 4afbfec, integrato su main; lavorazione Micro completata 2/2. P3 del gate (non bloccanti):
  - FM12 (P3): le voci originali FM4 ("informativo") e FM5 ("(P3)") in alto non sono marcate "P3 → P2, RISOLTO in 20ebc36" come FM1/FM2; la risoluzione è in questa sezione.
  - FM13 (P3): `log_event` usa `micro_read`: un `events.jsonl` non leggibile blocca ogni scrittura Micro (fail-safe) con il messaggio "`new` never resets what it cannot read" anche per `claim`/`approve`; da trattare con FM6/FM11.
  - FM14 (P3, preesistente): `.axiom/tasks.json` symlink verso un file esterno viene letto come stato vivo; la scrittura successiva sostituisce il link dentro `.axiom/` (confinamento delle scritture rispettato, solo la lettura segue il link).
  - FM15 (P3): AXI-025-AC02 citato per il confinamento di `events.jsonl` per analogia (riguarda le evidenze); la severità P2 di FM4(b) regge comunque come sicurezza (D007).

## Autonomia operativa — lavorazione Micro (2026-12-08)

Richiesta del product owner dopo l'audit dell'autonomia; governata in modalità Micro (`.axiom/`, piano 31c41e6429ac: MT-001 motore 3d89ed4, MT-002 istruzioni e template beda4ce, MT-003 gate DEEP), non nel backlog Macro (invariato). Decisione D010. Tracker governante (D009): stabile 6d2f182 per MT-001/MT-002, integrato beda4ce per il gate.

- Review STANDARD indipendente (blocco MICRO-AUTONOMY, fresh-context subagent `reviewer-standard-1`): APPROVED a beda4ce, criteri e vincoli dell'approvazione soddisfatti. Follow-up P3 (non bloccanti, codice approvato invariato):
  - FM16 (P3): "rules it introduces apply to tasks claimed after that" (DEVELOPMENT-PROTOCOL, D009) e "D009: vale per i task acquisiti dopo l'integrazione" (D010) si possono leggere come esenzione generale per i task acquisiti prima, in contrasto con il motore (nessuna esenzione) e il README. Limite temporaneo, non permanente. Riformulare: solo il task che modifica il tracker resta sul tracker al proprio base_sha fino a done; ogni altra scrittura usa il tracker integrato.
  - FM17 (P3): il criterio di progresso delle correzioni non coglie i round che risolvono un finding introducendone un altro bloccante. Aggiungere "e i finding bloccanti aperti diminuiscono; un nuovo finding bloccante causato dalla correzione precedente conta come nessun progresso" (identico in protocollo e template).
  - FM18 (P3): voci storiche in PROGRESS ("non autorizzata in questa sessione") e HANDOFF (comando di self-hosting senza `--expect-revision`); sono log datati, non istruzioni operative.
- Gate MT-003, primo round: review DEEP indipendente (fresh-context subagent `reviewer-deep-gate-1`) CHANGES_REQUESTED a 6752ae6, due P2 bloccanti (D007, documentali):
  - G1 (P2): HANDOFF presentava AXI-007 come semplicemente ready mentre esiste un tentativo interrotto per stop del product owner su `axiom/m1-lifecycle`; la ripresa autonoma l'avrebbe ripartito da zero (requisito "riprendere le lavorazioni interrotte"). Risolto: HANDOFF registra il tentativo e restringe il perimetro (AXI-007/008/009 esclusi fino a decisione del proprietario); Autonomy §Resume legge i branch non integrati e vieta di ripartire da zero.
  - FM17 → P2 (vincolo 3 dell'approvazione: niente cicli improduttivi): risolto in Autonomy §Findings (i finding bloccanti aperti devono diminuire; un nuovo finding bloccante introdotto dalla correzione conta come nessun progresso), identico in protocollo e template.
  - P3 del gate (non bloccanti): FM19 l'ambito di una sessione Micro è il suo piano (dopo il gate non proseguire con il backlog Macro senza indicazione del proprietario) — da esplicitare in Autonomy §Loop; FM20 (preesistente) `locked()` apre il file di lock fuori dal `try`: un file non leggibile termina con traceback invece di `ERROR`; FM21 `--claim` passato a `claim` fallisce con il messaggio fuorviante "stale or missing".
- Gate MT-003, secondo round: review DEEP indipendente `reviewer-deep-gate-1` APPROVED a 334b50e, integrato su main; lavorazione Micro completata 3/3. P3 del gate (non bloccanti):
  - FM22 (P3): Autonomy §Resume indica `git branch` (unmerged task branches), ma `git branch` non mostra quali non sono integrati: usare `git branch --no-merged <integration branch>`, identico in protocollo e template.
  - FM23 (P3): il criterio di progresso blocca anche un round in cui il reviewer trova un finding bloccante preesistente, non causato dalla correzione, se il conteggio non scende; conservativo. Precisare "causato dalla correzione" insieme a FM19.
