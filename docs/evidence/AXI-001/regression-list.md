# AXI-001 — Prioritized regression list (lock, stale evidence, review + others)

Priority: P1 = blocks M1/M2, P2 = to fix in M1, P3 = improvement.

| # | Priority | Area | Regression / risk | Evidence | Action |
|---|---|---|---|---|---|
| R1 | P1 | Lock | Windows: msvcrt locking untested; no native multi-process test | BOOTSTRAP.md, scripts/tasks.py L88-114 | M1: Windows + Linux multi-process test (AXI-005) |
| R2 | P1 | Evidence | Reference counts evidence from stale heads in `covered()`; bootstrap fixes it but has no hash/provenance | reference/memento/tasks.py L101 vs scripts/tasks.py L122-123 | M1: artifact SHA-256 hash + provenance (AXI-008) |
| R3 | P1 | Review | No check of real independence; cumulative review not verified by the script | reference/memento/tasks.py L382-406, scripts/tasks.py L412-435 | M1: exact cumulative range + declared and auditable reviewer identity (AXI-008) |
| R4 | P2 | Claim | claim_id not verified on submit/review/done (lost update possible if the coordinator loses track) | scripts/tasks.py L388-435 | M1: claim fencing (AXI-007) |
| R5 | P2 | Lock | Secondary worktrees are not writers — bootstrap enforces the primary checkout but does not check that the current branch matches the claim | scripts/tasks.py L88-114, L438-439 | M1: check current branch == claim.branch (AXI-007) |
| R6 | P2 | Evidence | TOCTOU between the path confinement check and `git cat-file -e`; an artifact not existing at head can pass the file check before the commit | scripts/tasks.py L400-405 | M1: close the TOCTOU window + artifact SHA-256 hash (AXI-005) |
| R7 | P2 | Schema | No strict schema: extra fields not rejected; weak types | scripts/tasks.py L127-229 | M1: DisallowUnknownFields + versioned migrations (AXI-004) |
| R8 | P2 | Done | FAST auto-records SELF_VERIFIED without verifying that the checks were run | scripts/tasks.py L437-468 | M1: evidence/test check for FAST (AXI-008) |
| R9 | P3 | Ready | FAST provisional start not prevented by the code (protocol forbids it) | scripts/tasks.py L231-245 | M1: enforce FAST no-provisional (AXI-006) |
| R10 | P3 | Status | `invalidate_dependents` clears review but does not reset the dependents' evidence (misalignment) | scripts/tasks.py L360-374 | M1: reset dependent evidence on invalidation (AXI-008) |
| R11 | P3 | CLI | Unstable exit codes for machine-readable output; no JSON output | scripts/tasks.py main() | M1: exit codes + JSON contract (AXI-002/006) |
| R12 | P3 | Brief | mentions regex fragile with different DECISIONS/COMPATIBILITY formats | scripts/tasks.py L255-271 | M1: more robust parser or declared format (AXI-006) |
| R13 | P3 | Crash | No backup/restore; no documented recovery journal | scripts/tasks.py save() | M1: documented recovery + backup (AXI-005) |
| R14 | P3 | Git | No ancestry check of base_sha vs integration branch beyond is_ancestor(base, head) | scripts/tasks.py L388-410 | M1: ancestry vs main (AXI-007) |
| R15 | P2 | Windows | msvcrt locking on a file opened 'a+b' with initial byte '0'; no native Windows test | scripts/tasks.py L88-114 | M1: native Windows multi-process test (AXI-005) |
| R16 | P3 | Brief | section() IndexError if the anchor is the last line without a trailing newline | scripts/tasks.py L247-253 | M1: one-line guard or declared spec format (AXI-006) |
| R17 | P2 | Schema | legacy_done() bypasses review/mode checks in validate for v1 DONE records | scripts/tasks.py L117-119, L155, L195-209 | M1: explicit rejection or migration of legacy records (AXI-004) |
