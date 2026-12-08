# M1-GATE — follow-up (D007)

Review DEEP del gate AXI-009: deep-gate-reviewer-m1-1 (fresh context), APPROVED a ff53d8e.

| # | Finding | Priorità | Azione |
|---|---|---|---|
| G1 | AXI-005 è DONE con due risultati per AXI-005-AC02 allo stesso head d0329b0: FAIL (b071689) e PASS aggiunto dal proprietario in ca1ad29 (D008, differimento Windows ad AXI-024); il riepilogo della review di chiusura dice ancora "AC02 OPEN". La riga di audit in gate-evidence lo presenta come pulito. Se P2-A viene risolto rifiutando `acceptance_id` duplicati, Go rifiuterebbe lo stato vivo | P2 non bloccante (chiusura autorizzata dal proprietario) | Prima del cutover: regola esplicita per i record storici (es. esenzione dei task DONE prima della regola, o annotazione approvata dal proprietario). Mai riscrivere la history a mano. Integra P2-A e la precondizione 5 di gate-evidence |
| G2 | `tests/parity.py`: `KNOWN` accetta qualsiasi differenza a un passo nominato | P3 | Asserire la differenza attesa specifica |
| G3 | `tests/parity.py`: valori di claim_id e timestamp mascherati; un mancato rinnovo del claim o di `updated_at` passerebbe | P3 | Confronto strutturale (claim archiviato = claim vivo precedente) |
| G4 | `tests/parity.py` compila Go dal working tree, non da `--ref` | P3 | Compilare da un worktree a `--ref` |
| G5 | `tests/migration_trial.py` verifica su AXI-024 solo status e previous_attempts | P3 | Confronto campo per campo |
| G6 | Elenco deviazioni incompleto: Go rifiuta chiavi JSON sconosciute e record DONE legacy senza execution_mode (R17, documentati in AXI-004 e COMPATIBILITY-MATRIX), ordina le chiavi di `review_policy`; comandi di lettura (status/ready/brief) non confrontati dall'harness (concordano sullo stato reale nel controllo del reviewer) | P3 | Aggiungere all'elenco e all'harness |
| G7 | Follow-up indirizzati ad AXI-009 senza esito: F6 (`GIT_CONFIG_*`, M1-CORE), L10 (CAS opzionale in `store.Write`); F4, L3, L6, L17 restano debito per il cutover | P3 | Riassegnati alle precondizioni del cutover |
| G8 | docs/evidence/M1-CORE/followups.md, sezione "Stato blocco M1-CORE", superata (AXI-005/006 indicati OPEN, ora DONE) | P3 | Aggiornare alla prossima modifica del file |
| G9 | Parità e migrazione non eseguite da `verify.py` | P3 | Con L17 |

Il replay del reviewer copre anche il caso fixture `docs/evidence/AXI-001/fixtures/review-invalidation-case.md` (claim provvisorio, CHANGES_REQUESTED, resubmit): esito e stato identici nei due motori.
