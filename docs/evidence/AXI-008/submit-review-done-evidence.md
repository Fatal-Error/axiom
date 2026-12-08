# AXI-008 — Submit, review e done — evidenza

Branch `axiom/m1-lifecycle`, claim provvisorio (AXI-007 in REVIEW, stesso blocco M1-LIFECYCLE). Codice: `internal/lifecycle/review.go`, CLI `cmd/axiom/main.go` (`submit`, `review`, `done`), test `internal/lifecycle/review_test.go`. Parità con `scripts/tasks.py` (do_submit, do_review, do_done, invalidate_dependents), Macro soltanto (Micro escluso, D009).

## Comandi eseguiti (Linux x86_64, Go 1.27.4 locale, GOTOOLCHAIN=local GOFLAGS=-mod=readonly)

| Comando | Esito |
|---|---|
| `gofmt -l cmd internal` | nessun file |
| `go vet ./...` | exit 0 |
| `go test -race -count=2 ./...` | exit 0 (domain, lifecycle, store) |
| `python3 scripts/verify.py` | 2/2 PASS |
| Smoke CLI su clone temporaneo di main (binario da d4f7ae0) | vedi tabella |

| Caso smoke | Exit |
|---|---|
| submit senza evidenza per AC02 | 5 |
| submit con `--evidence` malformata | 2 |
| submit valido (envelope `head_sha`, `reviews_cleared`) | 0 |
| review dell'owner | 5 |
| review su head diverso da quello inviato | 5 |
| review valida | 0 |
| done dal branch di feature | 4 |
| done con SHA integrato che non contiene l'head | 4 |
| done valido su main dopo fast-forward | 0 |
| done ripetuto | 3 |

Dopo lo smoke `python3 scripts/tasks.py validate` sul clone: OK rev 71 (lo stato scritto dal motore Go è valido per il bootstrap).

## AC01 — PASS obsoleto o artefatto non valido non chiude; review su SHA errato respinta

- `TestSubmitRejectsInvalidEvidenceAndHeads`: artefatto non committato all'head (5), assoluto, `../`, symlink fuori dal repository, criterio sconosciuto, risultato non ammesso (2), criterio senza evidenza (5), head sconosciuto o non discendente dal base del claim (4), claim obsoleto (3); stato invariato a ogni rifiuto.
- `TestReviewRejectsOwnerWrongHeadAndType`: owner come reviewer, head revisionato diverso, tipo `self` per STANDARD (5); risultato non ammesso (2); task non in REVIEW; nessuna review registrata.
- `TestDoneRejectsStaleOrInvalidClosure`: review assente; approvazione superata dal rework e nuovo submit; evidenza FAIL anche se approvata; SHA integrato senza l'head; branch diverso da quello di integrazione; SHA integrato fuori dal branch; (round 2) evidenza su percorso assente all'head. Ogni rifiuto lascia REVIEW; poi la chiusura valida riesce.

## AC02 — rework transitivo, gate completo, dipendenze e integrazione con repo temporanei

- `TestTransitiveReworkAndDependencies`: catena AXI-001→002→003 nello stesso blocco; done del dipendente prima della dipendenza respinto; CHANGES_REQUESTED su AXI-001 azzera le review di AXI-002 e AXI-003 (transitivo) e riporta AXI-001 a IN_PROGRESS; approvazione di un dipendente durante il rework respinta (`review.stale_approval`); chiusura del blocco in una sola chiamata in ordine di dipendenza.
- `TestGateRequiresCompleteMilestone`: il gate DEEP rifiuta review `block`; con AXI-003 non finito il done del gate è respinto e nomina il task.
- `TestSubmitReviewDoneFullCycle`: claim→submit→review→done, `integrated_sha` registrato, HEAD invariato (nessuna mutazione Git).
- Tutti i test usano repository Git temporanei (`t.TempDir`), nessuna credenziale.

## Round 2 (dopo review DEEP CHANGES_REQUESTED, F1 e F2)

- F1: l'artefatto è verificato nell'albero committato all'head (`git ls-tree -z`, solo blob 100644/100755), a submit e a done; il working tree non conta. Nuovi casi in `TestSubmitRejectsInvalidEvidenceAndHeads`: symlink committato con file regolare nel working tree (2), artefatto assente all'head dichiarato (5), directory (2), `docs/../../outside.md` (2). `TestDoneRejectsStaleOrInvalidClosure`: evidenza che nomina un percorso assente all'head non chiude (5).
- F2: evidenza duplicata per lo stesso criterio respinta (2), caso FAIL+PASS.
- Comandi: `gofmt -l cmd internal` nessun file; `go vet ./...` exit 0; `go test -race -count=2 ./...` exit 0; `python3 scripts/verify.py` 2/2 PASS.

## Limitazioni

- L'azzeramento delle review dei dipendenti in `submit` è difensivo: con la validazione del dominio un dipendente non può avere review APPROVED mentre il predecessore è in rework, quindi il ramo non ha un caso end-to-end che azzeri qualcosa (coperto dal percorso CHANGES_REQUESTED, stessa funzione).
- Il bootstrap Python resta il tracker operativo fino al cutover (AXI-009). Windows/macOS non verificati (AXI-024).
