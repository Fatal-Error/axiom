# M2-GATE — follow-up della review DEEP (deep-gate-reviewer-m2-1, head c6a0f2a, APPROVED)

Nessun P0, P1 o P2 bloccante. I seguenti P3 non bloccano la chiusura (D007); il codice e il test approvati non sono stati modificati.

- G2-1: in `tests/test_init_gate.py:144` l'asserzione "rollback esercitato" passa sempre, perché il journal elenca i passi pianificati prima di scrivere (init.go:429-434). Oggi il rollback è comunque provato da `assert_only_added` (mutazione M1 catturata). Un riordino dei passi (M3) però svuoterebbe il test. Correzione: verificare che la proposta sia stata scritta e poi rimossa, oppure registrare nel journal i passi completati.
- G2-2: in `tests/test_init_gate.py:65-66` un prompt non resterebbe appeso con `stdin=DEVNULL` (EOF immediato), quindi il docstring è impreciso. M5 non viene catturata. Correzione: asserire stderr vuoto in caso di successo. Oggi l'assenza di letture da stdin in `cmd/` e `internal/` è verificata per ispezione.
- G2-3: `tree()` (tests/test_dist.py) non confronta i permessi (M4). L'evidenza "nessun file preesistente cambia" vale per il contenuto. Il reviewer ha verificato a parte che i permessi restano invariati.
- G2-4: il ripristino nel gate copre solo i passi `create`: `update` (backup) è coperto dai test Go (M6). Il confronto ignora le directory vuote rimaste (per esempio `docs/evidence/`).
- G2-5, nuovo: una cartella senza Git dentro un repository esterno risolve alla radice di quello esterno (detect.go:75), che viene quindi inizializzata. È coerente con il contratto di `--root` e non comporta perdita di dati (solo aggiunte). Suggerimento: avvisare quando `--root` non è il top level.
- Ancora aperti: I4 (finestra plan/apply, `--apply` concorrenti), I6 (recovery dopo un crash), P2 di M2-DIST (nome utente Windows nelle copie di evidenza, decisione del proprietario prima di qualsiasi push). Nuovo P3 dal coordinatore: `scripts/tasks.py validate` su un `tasks.json` estraneo termina con un traceback `KeyError`.
