# M1-LIFECYCLE — follow-up (D007)

| # | Finding | Origine | Priorità | Azione |
|---|---|---|---|---|
| L1 | Il reset (unblock/release/reopen) archivia in `previous_attempts` attempt, claim_id, status, head_sha, review, evidence ma non base_sha, branch, worktree, claimed_at (stesso schema del bootstrap Python) | Review tentativo 1 (Carson) | P3 | Estendere lo schema history con versione/migrazione dedicata |
| L2 | Controllo branch/HEAD in `Claim` eseguito prima del lock (TOCTOU con un checkout concorrente) | Review tentativo 1 (Carson) | P3 | Rileggere HEAD/branch sotto lock se il modello multi-writer cambia |
| L3 | `claim`/`unblock`/`reopen` Go non accettano `--claim` opzionale (Python lo verifica se passato) | Recupero 2026-12-08 | P3 | Allineare alla parità in AXI-009 |

## Review DEEP round 1 (deep-reviewer-m1-lifecycle-1, CHANGES_REQUESTED a e02ec9f)

| # | Finding | Esito |
|---|---|---|
| F1 | P2 bloccante: artefatto verificato sul working tree; symlink committato all'head chiudeva il task | Risolto: `committedArtifact` legge il blob all'head (`git ls-tree -z`), solo 100644/100755; test committed symlink, head senza artefatto, directory, escape lessicale, done su artefatto assente |
| F2 | P2 bloccante: più evidenze per lo stesso criterio (FAIL+PASS chiudeva) | Risolto: evidenza duplicata respinta a submit (exit 2), test |
| F3 | P2 bloccante: `--worktree` registrato senza verifica | Risolto con l'opzione (a): `--worktree` respinto (exit 2), test; supporto verificato rinviato se il modello multi-writer cambia |
| F4 | P2 non bloccante: `review --head` opzionale e non ammesso per più task; le review di blocco non vincolano uno SHA dichiarato dal reviewer | Debito tecnico: decidere in AXI-009 (head obbligatorio o uno per task) |

| # | Follow-up P3 | Azione |
|---|---|---|
| L4 | Il reset non archivia blocker e integrated_sha (estende L1) | Con L1 |
| L5 | `review A B --result CHANGES_REQUESTED` con B dipendente da A: l'invalidazione cancella il record appena scritto per B (uguale in Python) | Conservare il verdetto nei dipendenti revisionati nella stessa chiamata |
| L6 | `block` usa "coordinator" come owner predefinito del blocker; Python usa l'owner del task | Parità in AXI-009 |
| L7 | `review --type` con valori arbitrari → exit 5 invece di 2 | Validare l'argomento nella CLI |
| L8 | Ogni errore di flock (non solo lock occupato) → exit 3 | Distinguere EWOULDBLOCK |
| L9 | Approvazione obsoleta respinta dalla validazione esce con 1, non 5 | Classificare gli errori di validazione |
| L10 | CAS opzionale nella libreria `store.Write` (obbligatorio solo nella CLI) | Valutare in AXI-009 |
| L11 | Serializzazione: `review.block` "" invece di null per self-review FAST; `continue_with` omitempty | Parità di formato prima del cutover (AXI-009) |
| L12 | I test "nessuna mutazione Git" confrontano solo HEAD e branch, non ref, indice e status | Estendere il confronto |

**Tracker Python (live) — P2 da trattare fuori da AXI-008:** F1 e F2 sono presenti anche in `scripts/tasks.py` (artefatto verificato sul working tree; evidenze duplicate). Modificarlo richiede una lavorazione dedicata governata dal tracker stabile (D009). Nel motore Go `submit` non ne è affetto; `done` sì, per stati scritti da altri writer (P2-A sotto).

## Review DEEP round 2 (deep-reviewer-m1-lifecycle-2, APPROVED a bfccd06 / 10fe9b9)

F1, F2, F3 verificati risolti; nessuna regressione. Finding non bloccanti:

| # | Finding | Priorità | Azione |
|---|---|---|---|
| P2-A | `done` Go chiude un task con FAIL e PASS per lo stesso criterio all'head se lo stato è stato scritto da un altro writer (oggi `scripts/tasks.py`); la validazione del dominio non vieta evidenze duplicate | P2 non bloccante (Go non è ancora il writer operativo) | Da risolvere entro il cutover AXI-009: regola di validazione contro `acceptance_id` duplicati all'head, o ogni risultato all'head deve essere PASS |
| L13 | Artefatto con pathspec magic non supportata da `ls-tree` (`:(glob)…`) respinto con exit 4 invece di 2 | P3 | Classificare l'errore di `ls-tree` come input |
| L14 | `review` stampa `reviews_cleared: null` invece di `[]` | P3 | Con L11 |
| L15 | Rifiuti di validazione che sono transizioni illegali escono con 1 invece di 3 (es. block di un predecessore con dipendente attivo) | P3 | Con L9 |
| L16 | Un dipendente FAST si chiude con self-verifica anche dopo il rework del predecessore (come in Python) | P3 | Annotare nel protocollo |
| L17 | `cmd/axiom` senza test automatici; mappatura errori→exit verificata a mano | P3 | Test CLI in AXI-009 |
