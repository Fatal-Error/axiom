# M1-LIFECYCLE — follow-up (D007)

| # | Finding | Origine | Priorità | Azione |
|---|---|---|---|---|
| L1 | Il reset (unblock/release/reopen) archivia in `previous_attempts` attempt, claim_id, status, head_sha, review, evidence ma non base_sha, branch, worktree, claimed_at (stesso schema del bootstrap Python) | Review tentativo 1 (Carson) | P3 | Estendere lo schema history con versione/migrazione dedicata |
| L2 | Controllo branch/HEAD in `Claim` eseguito prima del lock (TOCTOU con un checkout concorrente) | Review tentativo 1 (Carson) | P3 | Rileggere HEAD/branch sotto lock se il modello multi-writer cambia |
| L3 | `claim`/`unblock`/`reopen` Go non accettano `--claim` opzionale (Python lo verifica se passato) | Recupero 2026-12-08 | P3 | Allineare alla parità in AXI-009 |
