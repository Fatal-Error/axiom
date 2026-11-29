# Memento 2.0 — Definition of Done

Applies to every task, including analysis, docs and release gates. Task-specific acceptance criteria in the backlog are additive, not replaceable by this checklist. A check not applicable must be justified; a required check that cannot run is not a pass. Review depth follows the task's execution mode ([protocol v2](DEVELOPMENT-PROTOCOL.md#1-execution-modes)); `scripts/tasks.py done` refuses DONE when a mechanical condition below is unmet.

## Universal gate

- [ ] Dependencies DONE on integration branch; scope and task ID identified; requirements unchanged or formally revised.
- [ ] Every task criterion has an evidence reference and outcome; no unresolved required criterion.
- [ ] Changes are scoped, readable, typed where applicable, and reviewed for errors, cancellation, recovery and side effects. No unrelated changes or hidden known regressions.
- [ ] Relevant tests executed in isolated environment; commands, exit results and limitations recorded. `python3 scripts/verify.py --evidence MEM-NNN` (plus `--rust` once a workspace exists) passes on the task head and again on the integration SHA. Failing required tests or missing environment block the gate; do not mark PASS from code inspection alone.
- [ ] Legacy impact assessed; compatibility rows updated or reason no impact; behavioral differences approved and documented. No silent data loss or silent semantic downgrade.
- [ ] Security, permission, secret handling and license impact checked; no real secrets in fixtures, logs or history. No unintended mutations or unapproved external calls.
- [ ] User/developer docs and ADRs updated when contracts or behavior change; evidence reproducible from the recorded SHA.
- [ ] Review required by the mode is complete for the exact head SHA: FAST — scripted self-verification recorded as `SELF_VERIFIED`, subject to the independent milestone gate audit; STANDARD — independent cumulative review of its review block; DEEP and every gate — independent deep review. The reviewer is never the owner. A new commit invalidates the review. If the mandatory review is pending or no independent reviewer is available, the task remains REVIEW, even when the rest of its block is done.
- [ ] Integration checks passed on the resulting SHA on `2.x`; every dependency DONE. Coordinator records reviewer, integration SHA, evidence and DONE through `scripts/tasks.py`.

## Applicable verification profiles

| Area | Minimum evidence |
|---|---|
| Audit/legacy | source paths/lines or pinned blobs, baseline SHA, inventory, reproducible smoke or explicit blocker; golden traces when required |
| Rust code | targeted unit/integration tests; `cargo fmt --all -- --check`, `cargo clippy --workspace --all-targets --locked -- -D warnings`, `cargo test --workspace --locked` when workspace is available and relevant; use CI-defined feature/target matrix once established |
| Git/provider | temp repos/remotes or HTTP mock, error and timeout cases, no live credentials, no mutation of real repos/services |
| Migration | source unchanged, counts and unknown fields reconciled, plan/apply/verify/rollback as applicable, repeat apply, conflict, crash/recovery and redaction tests |
| Workflow | event order, conditions, errors, silent/nested behavior, policy and partial effect recovery; differential traces |
| MCP | schema/discovery, stdio framing, stderr logs, headless error and denial, client smoke at integration gate, same core behavior |
| TUI | keyboard, resize/cancel/terminal restoration, missing input, approval/error states; snapshots/smoke on supported targets |
| Plugins | manifest/version/capability validation, trusted execution, malformed output/timeout/crash, bridge fixture and unknown custom preservation |
| Docs/JSON | correct links, valid examples or marked proposals, graph/schema validation, reproducible instructions |

The exact Rust commands may need CI-approved feature flags or environment-specific targets. Before a Rust workspace exists they are not applicable, not failed. A task's explicit tests take precedence over generic examples. Keep PR checks focused, run the full matrix at milestones and release; no arbitrary coverage threshold substitutes for contract coverage.

## Milestone gates

Every gate is a DEEP task alone in its review block. Its independent review audits all tasks of the milestone, FAST tasks included. A gate cannot close while any task of its milestone is IN_PROGRESS or REVIEW. A gate finding against a DONE task reopens that task (`tasks.py reopen`) after its active or DONE dependents, the gate included, are blocked, released or reopened.

| Gate | Evidence required (in addition to named task criteria) |
|---|---|
| M0 / MEM-007 | pinned v1, 13 tools and extension points inventoried, golden harness, contracts/ADR approval; no unknown critical behavior hidden |
| M1 / MEM-019 | common command/policy execution verified, reproducible build, stable foundation contracts |
| M2 / MEM-029 | non-destructive migration, idempotence, failure/rollback and Features verified |
| M3 / MEM-038 | core vertical scenario, legacy parity trace and provider mocks |
| M4 / MEM-046 | workflow parity, ordering, recovery and safe alpha readiness |
| M5 / MEM-054 | client integration smoke and headless/security checks |
| M5.1 / MEM-059 | technology upgrade: workspace checks, locked release build, licence and vulnerability audit, provider/workflow/MCP-approval regressions, concurrency, redaction, real-client smoke, existing config/data compatibility, measured before/after comparison |
| M6 / MEM-065 | terminal UX and declared supported platform checks |
| M7 / MEM-080 | full compatibility matrix evidence, custom handling, no hidden deviations |
| M8 / MEM-095 | security/license review, beta real-world evidence, packaging, supported OS, upgrade/rollback guides, all required pre-GA tasks and explicit product-owner release approval |

P0 cannot be bypassed by the coordinator. P1 may only be deferred by explicit product owner exception with impact and updated baseline/dependencies; do not mark deferred work DONE. M9 excluded from GA and requires separate activation. A preserved-but-unconverted customization can be an acceptable migration outcome only if its support strategy and activation limitations are explicit and accepted; preservation alone is not behavioral parity.
