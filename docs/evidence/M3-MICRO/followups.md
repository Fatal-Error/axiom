# M3-MICRO — Follow-up (D007)

Review DEEP indipendente deepcheck-subagent: CHANGES_REQUESTED a 24ec19a (F1 P2 risolto), APPROVED a 9aacb57. Finding residui non bloccanti, nessuna modifica al codice approvato:

- FM1 (P3): revision ripetibile tra lavorazioni quando `.axiom/tasks.json` precedente è illeggibile o cancellato (`micro_new` riparte da `int(time.time())`); un agente obsoleto con quella revision potrebbe superare il CAS su review/done/claim (submit/block/release restano protetti da `--claim`). Correzione proposta: partire dal massimo tra revision recuperabile da `events.jsonl` + 1 e `time()`.
- FM2 (P3): `except Exception` in `micro_new` include OSError: una lavorazione valida ma non leggibile (permessi) è trattata come illeggibile e con `--cancel` viene azzerata senza controllo di revision e claim. Correzione proposta: catturare solo ValueError/TypeError/KeyError/AttributeError/SystemExit.
- FM3: parità core Go della modalità Micro (`--micro`, impronta di approvazione, campo `sha256` delle evidenze locali, regola gate) — fuori perimetro D009.
- FM4: `events.jsonl` informativo: append non atomico rispetto al salvataggio e segue symlink piantati.
