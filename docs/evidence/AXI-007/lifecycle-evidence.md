# AXI-007 — Claim e transizioni operative — evidenza

Branch `axiom/m1-lifecycle` (ripreso da main 2f6daeb). Tentativo 1 (2026-11-29) interrotto per stop del product owner, conservato in `axiom/m1-lifecycle-suspended` (46d91fb codice, 099563b submit, 8ee4849 sospensione).

## Recupero (2026-12-08)

- Scelta: recupero del codice, non ripartenza da zero. Da b39b884 (base del tentativo) a main nessun file Go è cambiato (solo `scripts/`), quindi `cmd/axiom/main.go`, `internal/lifecycle/`, `internal/store/lock.go` di 8ee4849 si applicano senza conflitti.
- Scartati: `tasks.json` del branch (rev 64, obsoleto rispetto a main rev 67, scritto dal motore Go con riordino di `review_policy`) e `docs/HANDOFF.md` del branch (superato). Il claim è stato rifatto su main con il tracker vigente (rev 68).
- Review del tentativo 1 (Carson, fresh context, CHANGES_REQUESTED, mai registrata nel tracker): P2-1 worktree refusal exit 1 → exit 4 (già corretto in 8ee4849, verificato); P2-2 claim su HEAD staccato → rifiutato (8ee4849, verificato); P2-3 guard dipendenti end-to-end → test reopen falliva per fixture DONE senza review, corretto. P3 in `docs/evidence/M1-LIFECYCLE/followups.md`.
- Correzione aggiuntiva (AC01 "claim obsoleti respinti"): nel tentativo 1 `block`/`release` non verificavano il `claim_id`. Ora richiedono `--claim` uguale al claim vivo (parità con `scripts/tasks.py`, D010); `--expect-revision` obbligatorio per ogni scrittura Go; lock occupato e claim obsoleto → exit 3.

## Comandi eseguiti (Linux x86_64, Go 1.27.4 locale, GOTOOLCHAIN=local GOFLAGS=-mod=readonly)

| Comando | Esito |
|---|---|
| `gofmt -l cmd internal` | nessun file |
| `go vet ./...` | exit 0 |
| `go test -race -count=2 ./...` | exit 0 (domain, lifecycle, store) |
| `python3 scripts/verify.py` | 2/2 PASS |
| Smoke CLI su clone temporaneo (binario `go build ./cmd/axiom`) | vedi tabella |

| Caso | Exit |
|---|---|
| claim senza `--expect-revision` | 2 |
| claim con revisione obsoleta | 3 |
| claim valido | 0 |
| block senza `--claim` | 2 |
| block con claim errato | 3 |
| release con claim vivo | 0 |
| reopen su task non DONE | 3 |
| claim da worktree secondario | 4 |
| claim su HEAD staccato | 4 |

Stato Git del clone dopo lo smoke: solo `tasks.json` modificato e `tasks.json.bak` (backup di saveAtomic, ora in `.gitignore`); HEAD invariato.

## AC01 — transizioni illegali e claim obsoleti respinti; history preservata

Test `internal/lifecycle`: `TestClaimRejectsNotReadyAndIllegalTransitions`, `TestReleaseAndReopenHistoryPreserved`, `TestBlockUnblockHistoryPreserved`, `TestStaleClaimRejected` (claim mancante, errato e superato respinti su block e release, stato invariato), `TestGuardDependentsEndToEnd` (release e reopen con dipendente in REVIEW respinti, stato invariato), `TestDependentsNotResettableGuard`. History: ogni reset archivia attempt, claim_id, status, head_sha, review, evidence, reason in `previous_attempts`.

## AC02 — nessuna mutazione Git implicita; worktree e branch verificati

`TestGitStateUnchangedByClaim` (HEAD e branch identici prima/dopo), `TestClaimRejectsBranchMismatch`, `TestClaimRejectsDetachedHead`; smoke CLI casi worktree e HEAD staccato (exit 4). Git invocato solo in lettura tramite `store.GitOut` con ambiente sanitizzato.

## Round 2 (dopo review DEEP CHANGES_REQUESTED, F3)

`claim --worktree` respinto (exit 2): i worktree secondari non sono writer, quindi un worktree registrato non sarebbe verificabile rispetto al branch. AC02 si intende così: un solo checkout primario scrive, il branch registrato è quello corrente, i worktree secondari sono respinti (exit 4). Test `TestClaimRejectsWorktree`. `go test -race -count=2 ./...` exit 0.

## Limitazioni

- Il bootstrap Python resta il tracker operativo fino al cutover approvato (AXI-009); il motore Go non è usato per lo stato reale del repository.
- Windows/macOS nativi non verificati (AXI-024, D008).
- Mappatura errori → exit code per sottostringa del messaggio (pattern preesistente della CLI).
