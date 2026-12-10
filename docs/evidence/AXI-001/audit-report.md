# AXI-001 — Audit of the reference tracker (Memento) and Axiom bootstrap

Date: 2026-11-29 · Branch: axiom/m0-audit · Base: 7f9b39110f07a1a7083a4278e77223d9a0c6db6f
Scope: `reference/memento/` (snapshot, unmodified) vs `scripts/tasks.py` + `scripts/test_tasks.py` + `scripts/verify.py`.

## 1. Functional contracts

12 commands: `validate status ready brief claim submit review done block unblock release reopen`. Reads (`validate/status/ready/brief`) without a lock; writes under an exclusive lock, pre-write validation, `revision++`, atomic replace. No command commits/merges/pushes: Git is read-only (rev-parse, merge-base, branch, cat-file). Exit codes: 0 ok; error → SystemExit with message `ERROR ...` (no stable numeric code — gap for the M1 Go CLI).

## 2. State transitions

TODO→IN_PROGRESS (claim), IN_PROGRESS→REVIEW (submit), REVIEW→DONE (done), REVIEW→IN_PROGRESS (review CHANGES_REQUESTED), IN_PROGRESS/REVIEW→BLOCKED (block), BLOCKED→TODO (unblock), IN_PROGRESS→TODO (release), DONE→TODO (reopen). No SKIPPED. `previous_attempts` archived on reset; `evidence` reset on release/reopen/reset (reference: only in `reset()`; bootstrap also adds a reset in submit).

## 3. Domain invariants

See matrix §Invariants. Critical points: requirements SHA-256 baseline; spec anchor; FAST⇒no block; DEEP gate alone; max_open_blocks=1; DAG acyclic; DONE ⇒ deps DONE + PASS evidence + review head match + reviewer≠owner.

## 4. Dependency management

`dependencies` listed per task; ready = TODO + authorized milestone + deps DONE (or same-block REVIEW provisional). `validate` rejects ACTIVE with a dep that is not DONE/not same-block-ACTIVE. Transitive rework: review invalidation of same-block dependents in `invalidate_dependents` (reference L335, bootstrap L360; identical) — transitive propagation via frontier loop. Gate does not close if the milestone is incomplete (bootstrap: status != DONE; reference: ACTIVE).

## 5. Claim, ownership and concurrency

`claim` generates a uuid4 claim_id, attempt+1, base_sha=HEAD, branch/worktree recorded. Owner is a free string (no identity check — gap: declared reviewer identity not verified). Concurrency: exclusive file lock in git-common-dir; bootstrap requires the primary checkout (git-dir == common-dir) to prevent worktree writers. `--expect-revision` CAS for external automation.

## 6. Locking and atomic persistence

Reference: fcntl.flock (POSIX-only, documented shortcut) on `memento-tasks.lock` in git-common-dir; lock cannot be bypassed via a worktree (shared) but files are not unified across checkouts — the JSON is per-checkout. Bootstrap: msvcrt/fcntl per platform, `axiom-tasks.lock`, primary checkout enforcement, temp write + preserved chmod + atomic os.replace; pre and post validation (save). Known gaps: Windows lock untested; no crash durability test; no claim fencing token (claim_id is a uuid but is not verified on submit/review — a stale write can overwrite a newer state if the coordinator loses track).

## 7. Revisions and compare-and-set

`revision` increments once per write; `--expect-revision N` rejects if divergent (CAS). Evidence: reference only checks file existence; bootstrap checks confinement + commit at head. Review: bound to the submitted head (`--head` match); done requires an APPROVED review on the same head. Gap: no check that the review is cumulative over the exact range — the protocol mandates it but the script does not verify it (M1: exact cumulative review range).

## 8. Specification integrity

`requirements_sha256` + anchor `<a id="axi-NNN"></a>` for each task; milestone counts vs tasks; missing spec anchor ⇒ error. Baseline cannot be modified without an explicit resync (coordinator).

## 9. Evidence and acceptance criteria

Evidence per criterion: `{acceptance_id, artifact, result, head_sha}`; submit requires every criterion to have evidence (REVIEW) or PASS (DONE). Reference: artifact only needs to exist; bootstrap: confined + committed at head. Stale evidence: reference does NOT filter by head_sha — `covered()` counts evidence from any head (potentially relevant bug); bootstrap filters `e["head_sha"] == task["head_sha"]` (scripts L122-123). Residual gap: evidence has no strong provenance (who created it), no hash of the artifact.

## 10. Independent reviews

Reviewer ≠ owner (claim owner vs reviewer); type per mode (FAST self/block/deep; STANDARD block/deep; DEEP deep); head match. DEEP gate alone in block. FAST: SELF_VERIFIED self-verification at done, audited by the milestone gate. Gap: no check of real independence (declared identity only); cumulative review not verified by the script.

## 11. Review blocks

STANDARD/DEEP share a review_block; max 1 open block; provisional start same-block; transitive invalidation on rework. FAST without block (self + gate audit).

## 12. Milestone gates

Gate = DEEP task alone in the milestone's review block; gate done requires all milestone tasks DONE (bootstrap) / non-ACTIVE (reference). Gate M0 = AXI-003, M1 = AXI-009, M2 = AXI-013, M3 = AXI-017, M4 = AXI-020, M5 = AXI-023.

## 13. Rework, reopen and recovery

Rework: review CHANGES_REQUESTED → IN_PROGRESS + dependents invalidation; submit re-adds evidence (bootstrap resets); done requires a new review. Release/unblock/reopen: reset to TODO with previous_attempts archived, dependents must be TODO/BLOCKED. Recovery: no automatic recovery transaction beyond lock + atomic replace; crash during save ⇒ orphan temporary file but tasks.json intact (atomic replace). Gap: no backup/restore; no journal.

## 14. Git integration

Read-only: rev-parse --verify, merge-base --is-ancestor, branch --show-current, cat-file -e. done requires the integration branch (bootstrap) + integrated SHA ancestor of HEAD + head ⊆ integrated. No implicit merge/push. Gap: no check that the current branch matches the branch recorded in the claim; no ancestry check of base_sha vs main beyond is_ancestor(base, head).

## 15. Limitations and vulnerabilities (reference → bootstrap)

1. fcntl POSIX-only (reference) — fixed in bootstrap but Windows untested.
2. Lock file in git-common-dir: does not unify separate checkouts; JSON per-checkout (bootstrap: primary checkout enforced).
3. Evidence without provenance/hash (bootstrap adds commit check only).
4. Reference `covered()` counts evidence from stale heads — bootstrap fixes it.
5. No claim fencing (claim_id not verified on submit/review/done).
6. Cumulative review not verified by the script.
7. Unstable exit codes for a machine-readable CLI.
8. `revision` CAS only optional; concurrent writes without --expect-revision can overwrite each other (lost update if two coordinators ignore the lock — the lock prevents it, but no claim_id check).
9. No strict schema: extra fields not rejected; weak type validation.
10. `ready()` ranking does not account for FAST provisional (protocol forbids it, code does not enforce it).
11. `brief` mentions reads DECISIONS/COMPATIBILITY-MATRIX with a MEM/AXI regex — fragile with different formats.
12. Windows: msvcrt locking on a file opened 'a+b' with initial byte '0'; untested; no native multi-process test.
13. No evidence validity timestamps beyond head_sha; no content hash.
14. FAST `done` auto-records SELF_VERIFIED without checking that the checks were run (protocol mandates it, script does not verify).
15. `invalidate_dependents` clears review but does not reset the dependents' evidence — stale evidence remains (bootstrap filters by head_sha, so it does not count, but it is a state misalignment).

## 16. Windows / Linux / macOS differences

Reference: fcntl (POSIX) — broken on Windows. Bootstrap: msvcrt on nt, fcntl otherwise; lock file with initial byte '0' for msvcrt (byte-range locking requires length ≥ 1). macOS: flock/fcntl OK (POSIX). Line endings: .gitattributes forces LF for md/json/py/go, CRLF for ps1. Path separators: pathlib cross-platform; bootstrap uses `as_posix()` for git cat-file. Test suite uses tempdir + git init — portable but Windows not verified here.

## 17. Possible regressions during the Go port (M1)

- Lock: msvcrt/fcntl → native Go syscall (golang.org/x/sys) or cross-platform file lock; Windows/Linux multi-process tests mandatory.
- Atomic replace: os.replace → atomic rename + directory fsync for durability.
- Evidence confinement: path resolution + symlink check (bootstrap resolves the path and rejects escapes outside root; residual TOCTOU between check and `git cat-file -e` — Go must close the window in M1).
- Evidence head_sha filter: preserve; add SHA-256 hash of the artifact.
- CAS: --expect-revision mandatory for automation, claim fencing via claim_id verified on submit/review/done.
- Strict schema: JSON decode with DisallowUnknownFields; versioned migrations.
- Cumulative review: exact range (base..head) verified by the script.
- Stable exit codes + JSON output for headless CLI.
- Git integration: check current branch == claim.branch; ancestry base vs main.
- Gate busy check: status != DONE (bootstrap) not ACTIVE (reference) — preserve bootstrap.
- Windows: native multi-process test; macOS: flock OK but test it.

## 17b. legacy_done() — protocol v1 bypass path

`legacy_done(task)` (scripts/tasks.py L117-119): DONE under protocol v1, before execution modes were introduced. It gates the review/mode checks in `validate()` (L155, L195-209): a task with status DONE and without `execution_mode` is treated as legacy and bypasses the FAST/STANDARD/DEEP checks (review type allowed, mode_rationale, block requirement). No current impact (all 23 tasks carry execution_mode) but it is a validation path the audit must not ignore: if a v1 DONE record appears, validation silently loosens. M1: explicit rejection or mandatory migration of legacy records (AXI-004).

## 17c. section() — crash edge case

`section(text, anchor)` (scripts/tasks.py L247-253): `text[start:end].split("\n", 1)[1]` raises IndexError when the anchor is the last line of the spec file without a trailing newline. Documented gap; fix in M1 (one-line guard) or declared format for the spec (AXI-006).

## 17d. ready() — ranking and provisional

`ready()` (scripts/tasks.py L231-245): filters TODO + authorized milestone; waiting = deps not DONE; provisional only if all waiting deps are REVIEW same-block; max_open_blocks on ACTIVE blocks. Ranking: PRIORITY (P0<P1<P2), then milestone, then task number; provisional tasks are sorted together with ready ones. FAST never provisional is forbidden by the protocol but not by the code (R9).

## 18. Synthetic fixtures and prioritized regressions

See `regression-list.md` (same directory) and `fixtures/` for the synthetic cases.
