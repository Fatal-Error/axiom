# AXI-001 — Synthetic fixtures (lock, stale evidence, review)

Each fixture is a reproducible synthetic case on a temporary repo with the bootstrap's `scripts/tasks.py`. No real data, no secrets.

## 1. Lock contention (`lock-contention-case.sh`)

Two concurrent processes contend for the flock on the temporary repo's lock file; the second must be refused (the fixture does not write tasks.json, it probes the flock directly).

Repro: `sh fixtures/lock-contention-case.sh` (POSIX; Windows untested — see R1/R15).

## 2. Stale evidence (`stale-evidence-case.json`)

tasks.json snippet with evidence `head_sha` different from `task.head_sha`: reference counts the evidence in `covered()` (bug), bootstrap ignores it (scripts/tasks.py L122-123). Check: `python3 -c "..."` on a temporary repo with stale evidence → validate must reject DONE without PASS on the current head.

## 3. Review invalidation on rework (`review-invalidation-case.md`)

Sequence: claim AXI-001 → submit → claim AXI-002 (provisional same-block) → submit AXI-002 → review APPROVED AXI-002 → review CHANGES_REQUESTED AXI-001 → AXI-002 review must be cleared (invalidate_dependents). Check: `python3 scripts/tasks.py brief AXI-002` after the rework shows `review=null`.

## Limitations

The fixtures are not run as automated tests in the bootstrap (verify.py does not discover evidence scripts); they are audit artifacts reproducible by hand. Existing automated tests: `scripts/test_tasks.py` (block lifecycle, rework/CAS, rejected-dependency invalidation).
