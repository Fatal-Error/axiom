# Axiom — Technical architecture v0.1

Stable Go to be verified and pinned in AXI-002. Cobra for the CLI, Bubble Tea/Huh/Lip Gloss for the TUI after the MVP; minimal dependencies, locked versions. No license choice without the owner. One executable with embedded templates; separate installers.

## Proposed modules
`cmd/axiom`, `internal/domain` (states, DAG, policy), `internal/store` (JSON, lock, CAS, atomic replace), `internal/git` (argv, SHA, branch), `internal/cli` (output/exit codes), `internal/project` (detection, config, manifest, template), `internal/importer`, `internal/verify`, `internal/tui`, `templates`, `schemas`, `tests/fixtures`. Core free of implicit I/O and UI; dependencies point to interfaces. No resident service.

As built (0.3.0): standard library only, no Cobra; no TUI (M4). `internal/domain` (states, DAG, policy, skill lock, runs, decisions), `internal/store` (lock, CAS, atomic replace, journal), `internal/lifecycle` (transitions, retrospectives, runs), `internal/skills` (source format, inheritance, resolution, compilation; built-in skills embedded), `internal/process` (history, metrics, improvement plan), `internal/project`, `internal/importer`, `internal/verify`, `internal/doctor`, `templates`, `cmd/axiom`. Skills and adapters hold no governance rule: `domain` and `lifecycle` do not read their text. Design: `docs/AXIOM-SKILLS-DESIGN.md`.

## Persistence contracts
Git repository, authoritative `tasks.json`, single coordination checkout. Secondary worktrees are not writers; a lock in git-common-dir is not enough to unify copies of the JSON. Windows/POSIX kernel locks, CAS mandatory for automated mutations, claim fencing, read after lock, validation before and after, temp write on the same filesystem, flush and atomic replace, documented recovery. Do not promise guarantees on untested network filesystems. SHA-256 requirements baseline; declared line-ending normalization (bootstrap uses exact bytes and .gitattributes). Versioned schema and migrations; preserve history. No silent reset.

## Git and review
Validate the real branch, base/head commits, ancestry and configured integration branch. PASS evidence for the exact SHA, confined relative artifact, tracked in the commit and verifiable; new commits invalidate the relevant approvals and proofs. Transitive rework within the same block; DEEP gate requires all activities of the milestone DONE. Cumulative review on the exact range; record the session and a distinct reviewer. No implicit merge from the CLI. Tests with temporary repos, no real credentials. Do not confuse metadata verification with the truth of the review.

## Init and upgrade
Plan/apply with a manifest of generated files, hash and template version; distinguish managed, customized and foreign files. Path and symlink validation, backup, explicit rollback or recovery. No override of AGENTS.md without consent. Local config and secrets outside Git; no secrets in templates. Checks with argv and timeout, minimal environment and profile authorization; process tree cancellation to be tested.

## Interfaces
Versioned JSON, stdout for data and stderr for diagnostics, documented exit codes; no parsing of human-readable text required. The TUI uses the same core; no prompts in headless mode. Orchestrator integration via local process, lock and CAS; do not promise distributed scheduling.

## Migration
The attached Python reference is audit material, not product distribution. Bootstrap adapted in scripts; notes and tests in docs/BOOTSTRAP.md. M0 freezes the parity matrix; M1 Go and trial migration; M3 Gatling adoption on a copy. Do not modify live Memento.
