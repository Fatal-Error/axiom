# AXI-009 — Gate M1 tracker e migrazione interna — evidenza

Branch `axiom/m1-gate`, base 1edb67c (main con M1-LIFECYCLE DONE, tracker rev 77). Linux x86_64, Go 1.27.4 locale (GOTOOLCHAIN=local, GOFLAGS=-mod=readonly), Python 3. Windows/macOS differiti ad AXI-024 (D008).

## Audit della milestone M1 (tutti i task, gate escluso)

| Task | Modo | Stato | Integrato | Review |
|---|---|---|---|---|
| AXI-004 Modello dati e validazione | STANDARD | DONE | b071689 | block, ohm-subagent, head d0329b0 |
| AXI-005 Persistenza atomica e lock | DEEP | DONE | b071689 | deep, bohr-subagent, head d0329b0 (AC02 Windows → AXI-024, D008) |
| AXI-006 Readiness e brief | STANDARD | DONE | b071689 | block, ohm-subagent, head d0329b0 |
| AXI-007 Claim e transizioni operative | DEEP | DONE | 75e5405 | deep, deep-reviewer-m1-lifecycle-2, head bfccd06 (round 1 CHANGES_REQUESTED) |
| AXI-008 Submit, review e done | DEEP | DONE | 75e5405 | deep, deep-reviewer-m1-lifecycle-2, head 10fe9b9 (round 1 CHANGES_REQUESTED) |

Follow-up aperti: docs/evidence/M1-CORE/followups.md (F1–F8), docs/evidence/M1-LIFECYCLE/followups.md (L1–L17, F4, P2-A).

## Suite Linux eseguita (AC01)

| Comando | Esito |
|---|---|
| `gofmt -l cmd internal` | nessun file |
| `go vet ./...` | exit 0 |
| `go test -race -count=1 ./...` | exit 0 (domain, lifecycle, store; cmd/axiom senza test) |
| `python3 scripts/verify.py` | 2/2 PASS (validate + test_tasks.py) |
| `python3 tests/parity.py --ref 1edb67cb282c` | exit 0, nessuna deviazione inattesa |
| `python3 tests/migration_trial.py --ref 1edb67cb282c` | exit 0, nessun controllo fallito |

## Parità Go/Python (AC01)

`tests/parity.py` clona due volte il repository reale a 1edb67c, esegue lo stesso scenario con `scripts/tasks.py` e con `cmd/axiom` (commit con identità e date fisse, quindi SHA identici) e dopo ogni passo confronta esito (successo/rifiuto) e `tasks.json` normalizzato (claim_id e timestamp esclusi). I passi "probe" girano su copie usa e getta. Gli exit code differiscono per contratto: il bootstrap usa 1 per i rifiuti e 3 per i conflitti, Go usa 2/3/4/5 (docs/CLI-CONTRACTS.md); il confronto è sull'esito.

| # | Step | Python exit | Go exit | Result |
|---|---|---|---|---|
| 1 | claim not ready (M2) | 1 | 3 | same outcome and state |
| 2 | claim stale revision | 3 | 3 | same outcome and state |
| 3 | claim --worktree (probe) | 0 | 2 | known deviation — Go refuses --worktree (unverifiable, AXI-007 F3); Python records it |
| 4 | task branch | - | - | same outcome and state |
| 5 | claim | 0 | 0 | same outcome and state |
| 6 | double claim | 1 | 3 | same outcome and state |
| 7 | release stale claim | 3 | 3 | same outcome and state |
| 8 | block missing claim | 3 | 2 | same outcome and state |
| 9 | work v1 | - | - | same outcome and state |
| 10 | submit missing criterion | 1 | 5 | same outcome and state |
| 11 | submit uncommitted artifact | 1 | 5 | same outcome and state |
| 12 | submit duplicate evidence (probe) | 0 | 2 | known deviation — Go refuses two results for one criterion (AXI-008 F2); Python accepts them |
| 13 | submit | 0 | 0 | same outcome and state |
| 14 | review by owner | 1 | 5 | same outcome and state |
| 15 | review wrong head | 1 | 5 | same outcome and state |
| 16 | review block type for DEEP | 1 | 5 | same outcome and state |
| 17 | done before review | 1 | 4 | same outcome and state |
| 18 | review changes requested | 0 | 0 | same outcome and state |
| 19 | work v2 | - | - | same outcome and state |
| 20 | resubmit | 0 | 0 | same outcome and state |
| 21 | review approved at head | 0 | 0 | same outcome and state |
| 22 | done off integration branch | 1 | 4 | same outcome and state |
| 23 | integrate | - | - | same outcome and state |
| 24 | done integrated without head | 1 | 4 | same outcome and state |
| 25 | done | 0 | 0 | same outcome and state |
| 26 | done twice | 1 | 3 | same outcome and state |
| 27 | reopen keeps history | 0 | 0 | same outcome and state |
| 28 | claim again | 0 | 0 | same outcome and state |
| 29 | block default owner (probe) | 0 | 0 | known deviation — blocker owner defaults to 'coordinator' in Go, to the task owner in Python (L6) |
| 30 | block | 0 | 0 | known deviation — format only: without --continue-with Python writes continue_with null, Go omits the key (L11) |
| 31 | release blocked | 1 | 3 | known deviation — same refusal; state still carries the blocker of the previous step (L11 format) |
| 32 | unblock keeps history | 0 | 0 | same outcome and state |
| 33 | claim gate | 0 | 0 | same outcome and state |
| 34 | work gate | - | - | same outcome and state |
| 35 | submit gate | 0 | 0 | same outcome and state |
| 36 | review gate | 0 | 0 | same outcome and state |
| 37 | done gate | 0 | 0 | same outcome and state |

- python clone, final `tasks.py validate`: exit 0 — OK rev 91: 25 tasks, graph acyclic, requirements sha256 match, policy invariants hold
- go clone, final `tasks.py validate`: exit 0 — OK rev 91: 25 tasks, graph acyclic, requirements sha256 match, policy invariants hold
- AXI-024 previous_attempts after reopen/unblock: {'python': 2, 'go': 2}
- unexpected deviations: none

Deviazioni esplicite (tutte volute o di solo formato):
- `claim --worktree`: Go lo respinge (AXI-007 F3), il bootstrap lo registra.
- Evidenza duplicata per un criterio: Go la respinge (AXI-008 F2), il bootstrap la accetta (difetto aperto nel bootstrap).
- Owner predefinito del blocker: "coordinator" in Go, owner del task nel bootstrap (L6).
- `continue_with` assente: il bootstrap scrive null, Go omette la chiave (L11); nessuna perdita di dati (la validazione dei due motori accetta entrambe le forme).
- Exit code dei rifiuti (contratto distinto, vedi sopra).
- Altre differenze note non coperte dallo scenario: artefatto verificato sul blob committato in Go e sul working tree nel bootstrap (AXI-008 F1); serializzazione `review.block` "" vs null per self-review FAST (L11); `--claim` opzionale su claim/unblock/reopen solo nel bootstrap (L3); Micro mode solo nel bootstrap (D009).

## Migrazione di prova (AC02)

`tests/migration_trial.py` lavora su un clone usa e getta dello stato reale (mai sul checkout vivo):

ref 1edb67cb282c: revision 77, 25 tasks

- PASS Go validate of the bootstrap state: exit 0
- PASS Go status reads the state: exit 0
- PASS Go claim AXI-024: exit 0 
- PASS Go release AXI-024: exit 0
- PASS top-level fields unchanged
- PASS revision advanced by exactly two writes: 79
- PASS every other task unchanged (status, history, evidence, reviews): 24 tasks compared
- PASS AXI-024 back to TODO with the attempt archived: [{"attempt": 1, "claim_id": "dbbb3731-ce7d-416d-9971-702bc5952ead", "status": "IN_PROGRESS", "head_sha": null, "review": null, "evidence": [], "reason": "migration trial", "at": "2026-12-08T19:01:55Z"
- PASS Go backup holds the exact state before its last write
- PASS bootstrap validate on the Go-written state: OK rev 79: 25 tasks, graph acyclic, requirements sha256 match, policy invariants hold
- PASS bootstrap still writes after Go (claim): claimed AXI-024 (ready) claim=2b3f01e7-ed18-4870-8bd0-5dad6d9c7074 base=1edb67cb282c (rev 80)
- PASS bootstrap release keeps both archived attempts: AXI-024 returned to TODO (rev 81)
- PASS original state restored from Git byte for byte
- PASS restored state validates with the bootstrap: OK rev 77: 25 tasks, graph acyclic, requirements sha256 match, policy invariants hold
- PASS restored state validates with Go: exit 0

failed checks: none

Reversibilità: il backup `tasks.json.bak` di Go contiene esattamente lo stato precedente all'ultima scrittura, e lo stato originale si ripristina da Git byte per byte e resta valido per entrambi i motori. Il ripristino abbassa la revisione: va fatto solo senza altri writer attivi (un agente con revisione superiore riceverebbe CONFLICT solo se il CAS è rispettato).

Bootstrap disponibile: nessun cutover eseguito. `scripts/tasks.py` e `scripts/verify.py` sono invariati in questo task; AGENTS.md, il protocollo e il template continuano a indicare il bootstrap come tracker operativo. Il cutover a Go richiede l'approvazione del proprietario.

## Precondizioni del cutover (non parte di questo gate)

1. Approvazione del proprietario.
2. P2-A: `done` Go su evidenze duplicate scritte da altri writer → regola di validazione (followups M1-LIFECYCLE).
3. F4: `review --head` obbligatorio o uno per task.
4. Parità di formato (L11) e test CLI automatici (L17).
5. Correzione nel bootstrap di F1/F2 o migrazione che respinga stati con evidenze duplicate.
6. Prova nativa Windows/macOS (AXI-024) prima della release.

## Limitazioni

- Solo Linux x86_64; Windows/macOS differiti ad AXI-024 (D008).
- Lo scenario di parità copre un percorso Macro con una catena DEEP singola e il gate; dipendenze provvisorie nello stesso blocco e invalidazione transitiva sono coperte dai test Go (`TestTransitiveReworkAndDependencies`), non dal confronto incrociato.
- `verify.py` non include i controlli Go né gli script in `tests/`: vanno eseguiti a parte (comandi sopra).
