# M1-LIFECYCLE — follow-ups (D007)

| # | Finding | Origin | Priority | Action |
|---|---|---|---|---|
| L1 | The reset (unblock/release/reopen) archives attempt, claim_id, status, head_sha, review, evidence in `previous_attempts` but not base_sha, branch, worktree, claimed_at (same schema as the Python bootstrap) | Review attempt 1 (Carson) | P3 | Extend the history schema with a dedicated version/migration |
| L2 | Branch/HEAD check in `Claim` performed before the lock (TOCTOU with a concurrent checkout) | Review attempt 1 (Carson) | P3 | Reread HEAD/branch under the lock if the multi-writer model changes |
| L3 | Go `claim`/`unblock`/`reopen` do not accept an optional `--claim` (Python checks it if passed) | Recovery 2026-12-08 | P3 | Align for parity in AXI-009 |

## DEEP review round 1 (deep-reviewer-m1-lifecycle-1, CHANGES_REQUESTED at e02ec9f)

| # | Finding | Result |
|---|---|---|
| F1 | P2 blocking: artifact verified on the working tree; a symlink committed at the head closed the task | Resolved: `committedArtifact` reads the blob at the head (`git ls-tree -z`), only 100644/100755; tests for committed symlink, head without artifact, directory, lexical escape, done on missing artifact |
| F2 | P2 blocking: multiple evidence entries for the same criterion (FAIL+PASS closed the task) | Resolved: duplicate evidence rejected at submit (exit 2), test |
| F3 | P2 blocking: `--worktree` recorded without verification | Resolved with option (a): `--worktree` rejected (exit 2), test; verified support deferred until the multi-writer model changes |
| F4 | P2 non-blocking: `review --head` optional and not allowed for multiple tasks; block reviews do not bind a SHA declared by the reviewer | Technical debt: decide in AXI-009 (mandatory head or one per task) |

| # | P3 follow-up | Action |
|---|---|---|
| L4 | The reset does not archive blocker and integrated_sha (extends L1) | With L1 |
| L5 | `review A B --result CHANGES_REQUESTED` with B depending on A: the invalidation deletes the record just written for B (same in Python) | Keep the verdict in dependents reviewed in the same call |
| L6 | `block` uses "coordinator" as the default blocker owner; Python uses the task owner | Parity in AXI-009 |
| L7 | `review --type` with arbitrary values → exit 5 instead of 2 | Validate the argument in the CLI |
| L8 | Every flock error (not only a busy lock) → exit 3 | Distinguish EWOULDBLOCK |
| L9 | Stale approval rejected by validation exits with 1, not 5 | Classify the validation errors |
| L10 | Optional CAS in the `store.Write` library (mandatory only in the CLI) | Evaluate in AXI-009 |
| L11 | Serialization: `review.block` "" instead of null for FAST self-review; `continue_with` omitempty | Format parity before the cutover (AXI-009) |
| L12 | The "no Git mutation" tests compare only HEAD and branch, not refs, index and status | Extend the comparison |

**Python tracker (live) — P2 to be handled outside AXI-008:** F1 and F2 are also present in `scripts/tasks.py` (artifact verified on the working tree; duplicate evidence). Changing it requires dedicated work governed by the stable tracker (D009). In the Go engine `submit` is not affected; `done` is, for states written by other writers (P2-A below).

## DEEP review round 2 (deep-reviewer-m1-lifecycle-2, APPROVED at bfccd06 / 10fe9b9)

F1, F2, F3 verified resolved; no regressions. Non-blocking findings:

| # | Finding | Priority | Action |
|---|---|---|---|
| P2-A | Go `done` closes a task with FAIL and PASS for the same criterion at the head if the state was written by another writer (today `scripts/tasks.py`); domain validation does not forbid duplicate evidence | P2 non-blocking (Go is not yet the operational writer) | To be resolved by the AXI-009 cutover: validation rule against duplicate `acceptance_id`s at the head, or every result at the head must be PASS |
| L13 | Artifact with pathspec magic not supported by `ls-tree` (`:(glob)…`) rejected with exit 4 instead of 2 | P3 | Classify the `ls-tree` error as input |
| L14 | `review` prints `reviews_cleared: null` instead of `[]` | P3 | With L11 |
| L15 | Validation rejections that are illegal transitions exit with 1 instead of 3 (e.g. block of a predecessor with an active dependent) | P3 | With L9 |
| L16 | A FAST dependent closes with self-verification even after the predecessor's rework (as in Python) | P3 | Note in the protocol |
| L17 | `cmd/axiom` without automated tests; error→exit mapping verified by hand | P3 | CLI tests in AXI-009 |
