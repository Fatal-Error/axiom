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
