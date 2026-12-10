# AXI-007 — Claim and operational transitions — evidence

Branch `axiom/m1-lifecycle` (resumed from main 2f6daeb). Attempt 1 (2026-11-29) interrupted by the product owner's stop, kept in `axiom/m1-lifecycle-suspended` (46d91fb code, 099563b submit, 8ee4849 suspension).

## Recovery (2026-12-08)

- Choice: recover the code, not restart from scratch. From b39b884 (base of the attempt) to main no Go file changed (only `scripts/`), so `cmd/axiom/main.go`, `internal/lifecycle/`, `internal/store/lock.go` from 8ee4849 apply without conflicts.
- Discarded: the branch's `tasks.json` (rev 64, stale compared to main rev 67, written by the Go engine with `review_policy` reordered) and the branch's `docs/HANDOFF.md` (superseded). The claim was redone on main with the current tracker (rev 68).
- Review of attempt 1 (Carson, fresh context, CHANGES_REQUESTED, never recorded in the tracker): P2-1 worktree refusal exit 1 → exit 4 (already fixed in 8ee4849, verified); P2-2 claim on detached HEAD → refused (8ee4849, verified); P2-3 end-to-end dependents guard → reopen test failed because of a DONE fixture without review, fixed. P3 in `docs/evidence/M1-LIFECYCLE/followups.md`.
- Additional fix (AC01 "stale claims rejected"): in attempt 1 `block`/`release` did not check the `claim_id`. They now require `--claim` equal to the live claim (parity with `scripts/tasks.py`, D010); `--expect-revision` mandatory for every Go write; busy lock and stale claim → exit 3.

## Commands run (Linux x86_64, local Go 1.27.4, GOTOOLCHAIN=local GOFLAGS=-mod=readonly)

| Command | Result |
|---|---|
| `gofmt -l cmd internal` | no files |
| `go vet ./...` | exit 0 |
| `go test -race -count=2 ./...` | exit 0 (domain, lifecycle, store) |
| `python3 scripts/verify.py` | 2/2 PASS |
| CLI smoke on a temporary clone (binary `go build ./cmd/axiom`) | see table |

| Case | Exit |
|---|---|
| claim without `--expect-revision` | 2 |
| claim with stale revision | 3 |
| valid claim | 0 |
| block without `--claim` | 2 |
| block with wrong claim | 3 |
| release with live claim | 0 |
| reopen on a non-DONE task | 3 |
| claim from a secondary worktree | 4 |
| claim on detached HEAD | 4 |

Git state of the clone after the smoke: only `tasks.json` modified and `tasks.json.bak` (saveAtomic backup, now in `.gitignore`); HEAD unchanged.

## AC01 — illegal transitions and stale claims rejected; history preserved

`internal/lifecycle` tests: `TestClaimRejectsNotReadyAndIllegalTransitions`, `TestReleaseAndReopenHistoryPreserved`, `TestBlockUnblockHistoryPreserved`, `TestStaleClaimRejected` (missing, wrong and superseded claim rejected on block and release, state unchanged), `TestGuardDependentsEndToEnd` (release and reopen with a dependent in REVIEW rejected, state unchanged), `TestDependentsNotResettableGuard`. History: each reset archives attempt, claim_id, status, head_sha, review, evidence, reason in `previous_attempts`.

## AC02 — no implicit Git mutation; worktree and branch verified

`TestGitStateUnchangedByClaim` (HEAD and branch identical before/after), `TestClaimRejectsBranchMismatch`, `TestClaimRejectsDetachedHead`; CLI smoke worktree and detached HEAD cases (exit 4). Git invoked read-only through `store.GitOut` with a sanitized environment.

## Round 2 (after DEEP review CHANGES_REQUESTED, F3)

`claim --worktree` rejected (exit 2): secondary worktrees are not writers, so a recorded worktree could not be verified against the branch. AC02 is understood as follows: a single primary checkout writes, the recorded branch is the current one, secondary worktrees are rejected (exit 4). Test `TestClaimRejectsWorktree`. `go test -race -count=2 ./...` exit 0.

## Limitations

- The Python bootstrap remains the operational tracker until the approved cutover (AXI-009); the Go engine is not used for the repository's real state.
- Native Windows/macOS not verified (AXI-024, D008).
- Error → exit code mapping by message substring (pre-existing CLI pattern).
