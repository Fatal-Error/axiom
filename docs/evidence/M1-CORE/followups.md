# M1-CORE — P3 follow-ups (non-blocking)

Recorded per the product owner's directive (2026-11-29): P3 findings do not block the review cycle; they must not be fixed in already approved code. Associated with the reference task, commit and review. The M1 gate (AXI-009) must verify that the follow-ups are tracked or resolved.

| # | Task | Finding | Commit / Review | Priority | Action |
|---|---|---|---|---|---|
| F1 | AXI-004 | `validate.go` + `query.go`: loops dereference tasks without a nil check (latent only; Load rejects null tasks) | d0329b0 / ohm-subagent (block, APPROVED) | P3 | Technical backlog: nil guard in the validation/query loops |
| F2 | AXI-004 | empty `requirements_source` reported as `baseline.path_escape` (code mislabeled; clear message) | d0329b0 / ohm-subagent (block, APPROVED) | P3 | Technical backlog: distinct code for path_escape vs empty source |
| F3 | AXI-006 | AC01 cites DEEP fixture parity; no DEEP-mode test in query_test.go (FAST/STANDARD covered) | d0329b0 / ohm-subagent (block, APPROVED) | P3 | Technical backlog: DEEP parity test in Ready/brief |
| F4 | AXI-005 | crash worker load-failure path exits 3 (collides with crash hook exit 3) | d0329b0 / bohr-subagent (deep, APPROVED AC01) | P3 | Technical backlog: distinct exit code for load failure (e.g. 5) + dedicated assert |
| F5 | AXI-005 | `TestCrashAfterTempWrite` is an exported, mutable package-level var in production | d0329b0 / bohr-subagent (deep, APPROVED AC01) | P3 | Technical backlog: unexported name or build-tagged helper |
| F6 | AXI-005 | `sanitizedEnv()` strips all `GIT_*` (broader than the repo-discovery overrides; documented security trade-off) | d0329b0 / bohr-subagent (deep, APPROVED AC01) | P3 | Documented; review at AXI-009 if the operator depends on GIT_CONFIG_* |
| F7 | AXI-005 | syncDir no-op on Windows → rename/backup durability on Windows rests solely on temp file fsync | d0329b0 / bohr-subagent (deep, APPROVED AC01) | P3 | Documented; verify at AXI-009 with native Windows proof |

## M1-CORE block status

- AXI-004: DONE (integrated at b071689, review ohm-subagent block APPROVED, evidence PASS).
- AXI-005: OPEN — AC01 APPROVED (bohr-subagent deep); AC02 FAIL/OPEN — native Windows proof missing in this environment (R1/R15). Not DONE per tracker rules.
- AXI-006: OPEN — code approved (ohm-subagent block); not DONE — dependency AXI-005 not DONE.

## Review closure policy (product owner directive 2026-11-29)

P0/P1 = mandatory fix; P2 = mandatory fix if it compromises requirements/criteria/security/correctness/invariants, otherwise documented technical debt; non-blocking P3 = follow-up, no change to approved code. Review cycle concluded at APPROVED with only non-blocking findings; the residual findings are recorded in this document and associated with task/commit/review.

## Process follow-ups (product owner directive 2026-11-29)

| # | Finding | Commit / Review | Priority | Action |
|---|---|---|---|---|
| F8 | Make the finding classification and review closure policy (D007) a native, configurable Axiom feature (e.g. `review_policy` section in config, validation at the done gate) | docs/DECISIONS.md D007 / product owner | P2 | Dedicated development task outside the M1 perimeter; do not alter the M1 requirements baseline without an explicit resync |
