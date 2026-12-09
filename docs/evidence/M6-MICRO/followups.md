# M6-MICRO — follow-up non bloccanti (review DEEP AXI-026, round 1)

Finding P3 della review indipendente di `119982e`: non corretti (decisione del proprietario: niente P3 opzionali), registrati qui.

1. `claimAt`: `task.Worktree` conserva il valore grezzo di `--worktree` (può essere relativo alla cartella di chi scrive); conviene registrare il percorso risolto.
2. In Micro il messaggio per `--expect-revision` mancante suggerisce `axiom status` invece di `axiom --micro status`.
3. Protocollo Micro: dire esplicitamente che gli agenti nei worktree scrivono le evidenze in `.axiom/evidence/` del checkout principale; `--micro` senza `--root` dentro un worktree segnala "nessuna lavorazione Micro" (sicuro ma fuorviante).
4. `Fingerprint` è calcolata dalla struttura Go: un `tasks.json` Lite privo di una chiave darebbe un'impronta diversa da Lite (i piani creati da `new` hanno tutte le chiavi).
5. Il `tasks.json` Macro ora accetta `evidence[].sha256` (ignorato dal Macro, documentato nei contratti).
6. Confronto dei percorsi di worktree ed evidenze su Windows basato su `EvalSymlinks` (maiuscole, nomi 8.3): verifica nativa in AXI-028.

## Review DEEP round 2 (APPROVED, head `0914b0b`)

7. Un agente che reclama dal proprio worktree con solo `--root` (senza `--worktree`/`--branch`) registra il branch del checkout principale; il suo lavoro non è accettato senza `--head` discendente dalla base. Possibile avviso futuro quando la cartella corrente è un altro worktree.
8. Differenza voluta da Lite: in Micro `submit` senza `--head` usa la punta del branch del claim (Lite: `HEAD`); documentata nei contratti.
9. L'intestazione di `micro-cycle-no-python.sh` potrebbe elencare gli strumenti POSIX richiesti (`wc`, ...).
