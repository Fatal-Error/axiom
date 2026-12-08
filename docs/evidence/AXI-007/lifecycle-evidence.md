# AXI-007 — Claim e transizioni operative — evidenza

Data: 2026-11-29 · Branch: axiom/m1-lifecycle · Base: b39b884 (AXI-006 DONE)

## Comandi eseguiti e esito

| Comando | Esito |
|---|---|
| `go build ./...` + `go vet ./...` | exit 0 |
| `go test -race ./internal/lifecycle/ -v` | PASS (7 test) |
| `go test -race ./...` | PASS (domain + store + lifecycle) |
| `axiom claim AXI-007 --owner coordinator` | exit 0, envelope JSON schema_version=1; status IN_PROGRESS; attempt 2 (primo tentativo archiviato in previous_attempts — history preservata) |

## Test (internal/lifecycle/lifecycle_test.go)

- Claim: transizione TODO→IN_PROGRESS; claim_id (fencing token uuid4) registrato; attempt incrementato; owner/branch/base_sha/claimed_at registrati; revision incrementata.
- Claim respinge: task non ready (dipendenza non DONE), doppio claim sullo stesso task, task sconosciuto, branch non corrispondente alla branch corrente (git verificato, no lie).
- Block: IN_PROGRESS/REVIEW→BLOCKED con blocker record {reason, owner, unblock_condition, continue_with, since}; respinge transizioni illegali.
- Unblock: BLOCKED→TODO; history preservata (previous_attempts archiviato con claim_id vecchio preservato); claim_id/branch/worktree/base_sha/head_sha/integrated_sha/claimed_at/review/blocker/evidence azzerati; respinge se dipendenti non-resettable.
- Release: IN_PROGRESS→TODO (respinge BLOCKED); history preservata.
- Reopen: DONE→TODO (respinge non-DONE); history preservata.
- Git state invariato da claim (HEAD e branch identici prima/dopo — nessuna mutazione git implicita; git solo read-only: rev-parse HEAD, branch --show-current).
- Guard dependentsNotResettable: dipendente same-block in REVIEW blocca unblock/release/reopen del task.

## R1 — invarianti di transizione

Transizioni illegali respinte (claim su non-TODO, block su TODO, release su BLOCKED, reopen su non-DONE); history preservata via previous_attempts (attempt, claim_id, status, head_sha, review, evidence, reason, at) — nessun reset silenzioso.

## R2 — controlli Git

Nessuna mutazione git implicita: claim/block/unblock/release/reopen eseguono solo comandi git read-only (rev-parse HEAD, branch --show-current) e recordano stato; worktree rifiutato via store.Write (AcquireLock primary-checkout check, git-dir == common-dir); branch registrato deve coincidere con la branch corrente (no lie).

## Limitazioni

- La CLI Go è nuova in M1: il bootstrap Python resta la fonte operativa fino al cutover approvato (AXI-009).
- Windows/macOS nativi non testati (AXI-024, differito dal product owner).
