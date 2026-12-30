# Axiom — Operational backlog

Immutable requirements source of the bootstrap tracker. Live state is only in tasks.json.

## M0 — Audit and foundations

<a id="axi-001"></a>

### AXI-001 — Audit of the reference tracker

**Mode:** STANDARD · **Block:** M0-AUDIT

**Dependencies:** None

Inventory the commands, schema, transitions and invariants of the Memento tracker; identify gaps and portability. Do not modify Memento.

**Acceptance criteria:**

- AXI-001-AC01: Parity matrix for all commands and transitions with references to the code.
- AXI-001-AC02: Synthetic fixtures and a prioritized list of regressions, including locking, stale evidence and review.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-002"></a>

### AXI-002 — Contracts and Go toolchain

**Mode:** STANDARD · **Block:** M0-AUDIT

**Dependencies:** AXI-001

Define versioned schema, exit codes, JSON output and a verified stable toolchain; bootstrap the Go module without unauthorized global installations.

**Acceptance criteria:**

- AXI-002-AC01: Versions and dependencies justified, go.mod and reproducible build.
- AXI-002-AC02: CLI contracts and schema documented; license choice left to the owner if not approved.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-003"></a>

### AXI-003 — Foundations gate

**Mode:** DEEP · **Block:** M0-GATE

**Dependencies:** AXI-001, AXI-002

Independent audit of M0 and bootstrap test.

**Acceptance criteria:**

- AXI-003-AC01: Contracts and matrix verified; bootstrap tests run.
- AXI-003-AC02: No critical blocker; evidence and limitations recorded.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

## M1 — Headless Go tracker

<a id="axi-004"></a>

### AXI-004 — Data model and validation

**Mode:** STANDARD · **Block:** M1-CORE

**Dependencies:** AXI-003

Implement schema, strict reading, validation of DAG, criteria, milestones, baseline and states.

**Acceptance criteria:**

- AXI-004-AC01: Valid and invalid fixtures; cycles, duplicate IDs and altered baseline rejected.
- AXI-004-AC02: Structured errors and no modification on read.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-005"></a>

### AXI-005 — Atomic persistence and locking

**Mode:** DEEP · **Block:** M1-CORE

**Dependencies:** AXI-004

Implement native Windows/POSIX interprocess locking, CAS, atomic saving, recovery and a single authoritative checkout.

**Acceptance criteria:**

- AXI-005-AC01: Concurrent multiprocess tests and stale CAS; a crash does not corrupt state.
- AXI-005-AC02: Lock cannot be bypassed through path/worktree aliases; Linux test (native Windows test deferred to task AXI-024, mandatory before the release).

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-006"></a>

### AXI-006 — Readiness and brief

**Mode:** STANDARD · **Block:** M1-CORE

**Dependencies:** AXI-005

Implement status, ready, brief and ranking with review blocks and dependencies.

**Acceptance criteria:**

- AXI-006-AC01: Parity on FAST/STANDARD/DEEP fixtures and provisional dependencies.
- AXI-006-AC02: Stable JSON output and brief limited to the task.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-007"></a>

### AXI-007 — Claim and operational transitions

**Mode:** DEEP · **Block:** M1-LIFECYCLE

**Dependencies:** AXI-006

Implement claim, block, unblock, release and reopen with history, claim fencing and Git checks.

**Acceptance criteria:**

- AXI-007-AC01: Illegal transitions and stale claims rejected; history preserved.
- AXI-007-AC02: No implicit Git mutation; worktree and branch verified.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-008"></a>

### AXI-008 — Submit, review and done

**Mode:** DEEP · **Block:** M1-LIFECYCLE

**Dependencies:** AXI-007

Implement SHA-bound evidence, independent review, invalidation and integrated closure.

**Acceptance criteria:**

- AXI-008-AC01: A stale PASS or an invalid artifact does not close a task; review on a wrong SHA rejected.
- AXI-008-AC02: Transitive rework, complete gate, dependencies and integration verified with temporary repos.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-009"></a>

### AXI-009 — Tracker gate and internal migration

**Mode:** DEEP · **Block:** M1-GATE

**Dependencies:** AXI-004, AXI-005, AXI-006, AXI-007, AXI-008

Compare the Go engine with the reference fixtures; test import of the Axiom state without losing history.

**Acceptance criteria:**

- AXI-009-AC01: Parity or explicit deviations; Linux suite actually run (Windows suite deferred to task AXI-024).
- AXI-009-AC02: Reversible trial migration, bootstrap remains available until an approved cutover.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

## M2 — Installer and configuration

<a id="axi-010"></a>

### AXI-010 — Repository discovery and configuration

**Mode:** STANDARD · **Block:** M2-INIT

**Dependencies:** AXI-009

Detect Git root, branch, stack, documents and agents; define versioned config and manifest.

**Acceptance criteria:**

- AXI-010-AC01: Detection of Go/Rust/Node/PHP/Python and mixed monorepo; explicit ambiguities.
- AXI-010-AC02: No reading of secrets or execution of project code for detection.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-011"></a>

### AXI-011 — Safe init and templates

**Mode:** DEEP · **Block:** M2-INIT

**Dependencies:** AXI-010

Implement init --plan and --apply, agent and document templates, handling of pre-existing files.

**Acceptance criteria:**

- AXI-011-AC01: Second run idempotent; customizations and tasks intact.
- AXI-011-AC02: Collisions, symlinks, path traversal and partial failure tested; backup and recovery documented.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-012"></a>

### AXI-012 — CLI distribution and installer

**Mode:** STANDARD · **Block:** M2-DIST

**Dependencies:** AXI-011

Produce Windows/Linux/macOS binaries and explicit PowerShell/shell installers, with checksums and a user path.

**Acceptance criteria:**

- AXI-012-AC01: Installation and uninstallation do not touch repositories; no admin by default.
- AXI-012-AC02: Windows/Linux smoke; macOS build verified and native smoke recorded or blocked.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-013"></a>

### AXI-013 — Initialization gate

**Mode:** DEEP · **Block:** M2-GATE

**Dependencies:** AXI-010, AXI-011, AXI-012

Verify init on new and already populated repositories.

**Acceptance criteria:**

- AXI-013-AC01: Before/after diff and idempotency/restore tests.
- AXI-013-AC02: CLI installable and headless; no data loss.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

## M3 — Import, checks and first Gatling adoption

<a id="axi-014"></a>

### AXI-014 — Backlog and Memento import

**Mode:** DEEP · **Block:** M3-IMPORT

**Dependencies:** AXI-013

Import versioned JSON and the Memento v2 format; separate new plan and state migration; dry-run.

**Acceptance criteria:**

- AXI-014-AC01: IDs, dependencies, evidence and history preserved, or an explicit error.
- AXI-014-AC02: No automatic overwrite; test with a synthetic v2 fixture and the Gatling backlog.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-015"></a>

### AXI-015 — Verification profiles

**Mode:** STANDARD · **Block:** M3-VERIFY

**Dependencies:** AXI-014

Implement configurable verify with Go, Rust, Node, PHP, Python, generic and Compose profiles; argv without a shell by default.

**Acceptance criteria:**

- AXI-015-AC01: Exit code, timeout, concise output and log; NOT_RUN distinct from PASS.
- AXI-015-AC02: Tests do not run imported commands without explicit approval of the profile.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-016"></a>

### AXI-016 — Doctor and handoff

**Mode:** STANDARD · **Block:** M3-VERIFY

**Dependencies:** AXI-015

Verify configuration, baseline, environment, artifacts and generate status/progress without duplicating state.

**Acceptance criteria:**

- AXI-016-AC01: Doctor reports drift and prerequisites; JSON readable by agents.
- AXI-016-AC02: Short handoff, resume from real state, no change to human decisions.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-017"></a>

### AXI-017 — MVP gate on Gatling

**Mode:** DEEP · **Block:** M3-GATE

**Dependencies:** AXI-014, AXI-015, AXI-016

Install in a copy of Gatling, import 49 tasks, preserve any GAT-001 already started through explicit reconciliation.

**Acceptance criteria:**

- AXI-017-AC01: Dry-run and integration tested on Windows/Linux; no state reset.
- AXI-017-AC02: A real task or end-to-end fixture with review and merge verified; owner approval before the real cutover.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-024"></a>

### AXI-024 — Native multiplatform compatibility (Windows/macOS)

**Mode:** DEEP · **Block:** M3-COMPAT

**Dependencies:** AXI-005

Fix and natively validate the multiplatform compatibility of the Go tracker: Windows locking (LockFileEx/UnlockFileEx), native Windows and macOS tests, evidence recorded for the exact SHA. Mandatory before the release.

**Acceptance criteria:**

- AXI-024-AC01: Windows lock fixed and tested natively (TestMultiProcessLockContention, TestCASRejectsStaleRevision and complete store suite); no native crash.
- AXI-024-AC02: Native macOS suite run or explicitly declared blocked; evidence recorded for the exact SHA.

**Verification:** run the targeted tests indicated by the criteria on the native machines and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-025"></a>

### AXI-025 — Micro mode in Axiom Lite

**Mode:** DEEP · **Block:** M3-MICRO

**Dependencies:** none

Extend the Lite tracker (`scripts/tasks.py`) with a Micro mode for single requests (issue tracker or user), reusing the existing engine without duplicating it (D009). Only one active work per project in `.axiom/` (`request.md`, `tasks.json` with the Macro schema, `events.jsonl`, `evidence/`), excluded from Git by default, no history. Interfaces: `--micro` option, `new [--cancel]` and `approve` commands. A draft plan is not executable until approved; substantial changes after approval require a new approval; final validation through the work's DEEP gate. Multiple agents through the existing claims, locks and CAS. No change to the Go core, no plugin, service or database; Macro mode unchanged. During this task the tracker governing the work is the stable version at the claim's `base_sha`.

**Acceptance criteria:**

- AXI-025-AC01: Micro lifecycle: draft (even empty) active and not executable; `approve` binds the fingerprint of request and plan and requires a gate; a plan change after approval blocks writes until a new approval; `new` under lock, refused on an active work without `--cancel` and with live claims, idempotent if interrupted; revision monotonic across works, mandatory CAS and `--claim` fencing reject agents of previous works. Specific tests and Macro regression unchanged.
- AXI-025-AC02: Uncommitted evidence allowed only under `.axiom/evidence/`, SHA-256 recorded at submit and verified at review and done; path traversal and symlinks pointing outside rejected; Macro behavior for evidence unchanged.
- AXI-025-AC03: Dogfooding: complete Micro cycle run with the integrated tracker on a temporary clone of the Axiom repository without altering the Macro backlog; agent instructions (AGENTS.md, protocol, `axiom.py` template) and the update procedure for already initialized projects documented.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Independent DEEP review. Do not declare DONE in the absence of mandatory evidence.

## M4 — Terminal UX

<a id="axi-018"></a>

### AXI-018 — Interactive CLI and dashboard

**Mode:** STANDARD · **Block:** M4-UX

**Dependencies:** AXI-017

Implement Bubble Tea/Huh/Lip Gloss with status, navigation and init wizard.

**Acceptance criteria:**

- AXI-018-AC01: Keyboard, resize, cancel and terminal restoration; no-color and headless output.
- AXI-018-AC02: No state logic duplicated in the TUI.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-019"></a>

### AXI-019 — Interactive workflows

**Mode:** STANDARD · **Block:** M4-UX

**Dependencies:** AXI-018

Add brief, filters, configuration and confirmations for mutating actions.

**Acceptance criteria:**

- AXI-019-AC01: Operations identical to the headless CLI; clear confirmations.
- AXI-019-AC02: Terminal snapshots and smoke, basic accessibility.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-020"></a>

### AXI-020 — UX gate

**Mode:** DEEP · **Block:** M4-GATE

**Dependencies:** AXI-018, AXI-019

Visual and functional audit on target terminals.

**Acceptance criteria:**

- AXI-020-AC01: Native smoke and reproducible snapshots.
- AXI-020-AC02: Explicit aesthetic approval before declaring the gate DONE.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

## M5 — Updates and release

<a id="axi-021"></a>

### AXI-021 — Upgrade and uninstall

**Mode:** DEEP · **Block:** M5-UPDATE

**Dependencies:** AXI-020

Manifest with hashes, versioned migrations, backup and conflict handling; non-destructive uninstall.

**Acceptance criteria:**

- AXI-021-AC01: Upgrade preserves state and customizations; rollback/recovery tested.
- AXI-021-AC02: No implicit remote execution; checksums verified.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-022"></a>

### AXI-022 — Orchestrator contract

**Mode:** STANDARD · **Block:** M5-API

**Dependencies:** AXI-021

Stabilize JSON output, fencing and protocols for Gatling/Beacon, without introducing servers.

**Acceptance criteria:**

- AXI-022-AC01: Contract tests and documentation for integration.
- AXI-022-AC02: No dependency on AI providers or the network.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

<a id="axi-023"></a>

### AXI-023 — Packaging and release gate

**Mode:** DEEP · **Block:** M5-GATE

**Dependencies:** AXI-021, AXI-022

Security audit, dependencies, approved license, multiplatform packaging and local release.

**Acceptance criteria:**

- AXI-023-AC01: Windows/Linux/macOS matrix verified; no mandatory requirement left unexecuted.
- AXI-023-AC02: Release/push only with explicit authorization; backup and reproducible instructions.

**Verification:** run the targeted tests indicated by the criteria and `scripts/verify.py`; record command, outcome, SHA and limitations. Review according to protocol. Do not declare DONE in the absence of mandatory evidence.

## M6 — Native Micro, Windows robustness and final acceptance test

Milestone authorized by the owner on 2026-12-09 (D011). It is independent of M4 and M5, which remain unauthorized, and of the Gatling cutover.

<a id="axi-026"></a>

### AXI-026 — Native Micro mode in the Go CLI

**Mode:** DEEP · **Block:** M6-MICRO

**Dependencies:** none

Bring the Micro mode of the Lite tracker (AXI-025, D009/D010) into the Go CLI, preserving its contracts, features and guarantees and reusing the existing Go engine: lifecycle, store, lock, CAS, fencing and evidence. Only one active work per project in `.axiom/` (`request.md`, `tasks.json` with the Macro schema, `events.jsonl`, `evidence/`), excluded from Git. Interfaces: `--micro` option, `new [--cancel]` and `approve` commands with the plan fingerprint. The plan is split into microtasks with dependencies, executable concurrently by multiple agents: exclusive claims, locks, CAS revisions, evidence under `.axiom/evidence/` with SHA-256, independent reviews and a final gate. The instructions installed by `axiom init` use only the Go CLI: no dependency on Python and no manual copy of scripts. No redesign of the architecture; Macro unchanged.

**Acceptance criteria:**

- AXI-026-AC01: Parity with the Micro lifecycle of AXI-025-AC01 and AXI-025-AC02 in the Go CLI: draft not executable; `approve` binds the fingerprint of request and plan and requires a DEEP gate that depends on every other microtask; a plan changed after approval blocks writes; `new` is under lock, idempotent and refused with an active work without `--cancel` or with live claims; monotonic revision, CAS and fencing; evidence confined to `.axiom/evidence/` with SHA-256 verified at review and done. Specific tests, including a test of multiple microtasks of the same request run concurrently by distinct processes; Macro regression unchanged.
- AXI-026-AC02: The installed instructions (`AGENTS.md` template, protocol, `CLAUDE.md`) and those of the repository describe Micro mode only with the Go CLI, for Claude Code and Codex. A project initialized with `axiom init`, without Python, completes a Micro cycle.

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent DEEP review.

<a id="axi-027"></a>

### AXI-027 — Windows robustness of atomic replacements

**Mode:** DEEP · **Block:** M6-WIN

**Dependencies:** none

Analyze the intermittent `Access is denied` failure on atomic file replacement on Windows (AXI-017 evidence of 2026-12-09, `TestInitPartialFailureRollsBack`) and, if the defect is confirmed, fix it at the shared point, preserving atomicity, integrity and rollback.

**Acceptance criteria:**

- AXI-027-AC01: Cause analyzed and documented. If confirmed: replacement made robust to transient sharing violations with bounded retries, never leaving the destination file partial or missing, with a test that reproduces the condition. Rollback and exclusive-creation guarantees unchanged.

**Verification:** targeted tests, `go test -race ./...`, `GOOS=windows go vet ./...`; native validation in the single package of AXI-028. Independent DEEP review.

<a id="axi-028"></a>

### AXI-028 — Final acceptance test of Macro and Micro

**Mode:** DEEP · **Block:** M6-GATE

**Dependencies:** AXI-026, AXI-027

End-to-end acceptance test with the Go CLI installed from the distribution: Macro and Micro on a new project and on an existing one (temporary copies, never the real repositories), truly concurrent execution of multiple microtasks of the same request, absence of Macro regressions. All native Windows validations grouped into a single final package.

**Acceptance criteria:**

- AXI-028-AC01: On Linux, with the distribution binary: Macro and Micro completed on a new project and on an existing one; at least two microtasks of the same request run concurrently by distinct processes, with exclusive claims and no lost writes; complete suite without regressions.
- AXI-028-AC02: Single native Windows validation package with the same scenarios and the complete suite; outcome recorded without declaring results that were not run. macOS declared BLOCKED.

**Verification:** record command, outcome, SHA and limitations. Independent DEEP review.

## M7 — Axiom Skills

Requested by the owner on 2026-12-30. Not authorized until the owner approves this plan (D013). Independent of M4, M5 and the Gatling cutover, which remain unauthorized. Design: `docs/AXIOM-SKILLS-DESIGN.md`.

<a id="axi-029"></a>

### AXI-029 — Skill model, validation and inheritance

**Mode:** STANDARD · **Block:** M7-SKILLS

**Dependencies:** AXI-028

New package `internal/skills`: source format, strict parsing, single inheritance, `final`/`abstract`/`default` sections, dependencies, typed contracts, capabilities, evidence types and review levels. Command `axiom skills validate`. No I/O outside the repository, no new dependency.

**Acceptance criteria:**

- AXI-029-AC01: Valid skills are accepted; tests refuse an overridden or removed `final` section, an unfilled `abstract` section at resolution, a dropped parent requirement, unknown keys, and cycles in `extends` and `requires`, each with a stable error code.
- AXI-029-AC02: Contract check before execution: an input no earlier step produces, or an evidence type the skill cannot produce, is reported as an incompatibility with the names involved.

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent block review.

<a id="axi-030"></a>

### AXI-030 — Deterministic compilation and non-destructive apply

**Mode:** DEEP · **Block:** M7-SKILLS

**Dependencies:** AXI-029

`axiom skills compile` (plan by default, `--apply` explicit) writes standard `SKILL.md` files and `.axiom/skills.manifest.json`, reusing the plan/apply engine of `internal/project`. Output locations follow the selected adapters. `doctor` reports drift.

**Acceptance criteria:**

- AXI-030-AC01: Two compilations of the same sources are byte-identical; a second apply writes nothing; the manifest records id, version, origin and hashes.
- AXI-030-AC02: Foreign and customized skills are never overwritten (proposal written instead); failure injection proves rollback; symlinks and paths outside the repository are refused; `axiom init` behaviour and its manifest are unchanged.

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent DEEP review.

<a id="axi-031"></a>

### AXI-031 — Initial skill families and resolver

**Mode:** STANDARD · **Block:** M7-SKILLS

**Dependencies:** AXI-029, AXI-030

Built-in skills `implement-task`, `implement-generic`, `implement-go`, `review-task`, `review-generic`, `review-go`. `axiom skills resolve --task ID --role implement|review` with explicit fallback. The stack specialization is independent of FAST/STANDARD/DEEP.

**Acceptance criteria:**

- AXI-031-AC01: The six skills validate and compile; the base skills hold claim, authorized branch, scope, criteria, verification, evidence, reviewer independence, finding tracking and exact-commit rules as `final` sections; `implement-go` and `review-go` match the toolchain and conventions Axiom uses.
- AXI-031-AC02: Tests: Go resolves to the specialization; Java falls back to the generic skill with a stated reason; a required missing specialization, a missing capability or an unsupported review level stops with exit 5; the resolved level always equals the level of the plan.

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent block review.

<a id="axi-032"></a>

### AXI-032 — Contracts, typed evidence, findings and skill lock

**Mode:** DEEP · **Block:** M7-CONTRACTS

**Dependencies:** AXI-031

Optional tracker fields: `evidence_type` on criteria, type on evidence, structured findings on reviews, `execution_policy.skills` lock, resolved skills recorded on the task at claim. `axiom skills lock`. `brief` shows resolved skills and expected evidence. The Lite tracker refuses to write trackers that use these fields.

**Acceptance criteria:**

- AXI-032-AC01: A PASS of the wrong type is refused (browser criterion with unit-test evidence); findings carry severity, category and phase; claim, review and done refuse a task whose skill is unresolved or differs from the lock.
- AXI-032-AC02: A changed locked skill or workflow used by an unfinished task blocks writes until a new approval, in Macro and in Micro; DONE tasks are unaffected.
- AXI-032-AC03: Trackers without the new fields give the same fingerprints and the same results as 0.2.2 (Macro, Micro, Lite and initialized projects); Micro works without `axiom init`; Lite fails closed on the new fields.

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent DEEP review.

<a id="axi-033"></a>

### AXI-033 — Process journal and measurements

**Mode:** STANDARD · **Block:** M7-RETRO

**Dependencies:** AXI-032

Macro writes append structured events to `.axiom/journal.jsonl` before `tasks.json` is replaced. `axiom measure` records start and end of implementation, verification and review, with optional declared tokens. A reader merges journal, tracker and Git history of `tasks.json`.

**Acceptance criteria:**

- AXI-033-AC01: Every Macro transition leaves one event per revision; tests cover interruption between journal and tracker, concurrent writers, a malformed line and an unmatched start or end.
- AXI-033-AC02: The reader rebuilds the transitions of this repository from Git history without a journal and reports unobserved revisions as missing.

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent block review.

<a id="axi-034"></a>

### AXI-034 — Skill milestone-retrospective and ProcessImprovementPlan

**Mode:** DEEP · **Block:** M7-RETRO

**Dependencies:** AXI-033

Built-in skill `milestone-retrospective`; `axiom retrospective plan`, `check` and `record`. Metrics: implementation, verification, review and waiting time; correction rounds; blocking findings by severity, category and phase; defects found only at the gate; tasks delayed by dependencies and blocks; distribution and cost per level; tokens; mandatory checks executed against expected.

**Acceptance criteria:**

- AXI-034-AC01: The plan contains bottlenecks with evidence, changes with current and proposed configuration, rationale, risks, benefit, quality impact, acceptance metrics and rollback; `check` refuses altered metrics and causes that rely on missing data.
- AXI-034-AC02: Missing data is reported as missing with a reason, never as zero; tests use complete, partial and empty histories.
- AXI-034-AC03: If times improve but regressions, missing checks or blocking findings at the gate increase, the plan proposes restoring the previous policy.
- AXI-034-AC04: Closing a milestone gate with `done` starts the retrospective without a request: the core computes the metrics and writes the draft plan, and `status`, `ready` and `handoff` show it as due; the protocol requires the coordinator to run the skill at once, in every run mode and without asking. Until it is recorded no new plan starts: claims of a milestone not started and the approval of a new Micro plan are refused; plans already running go on (D014). On by default for new projects and enabled in this repository; existing projects opt in. A failed draft never undoes the closure and stays due. A pending proposal does not block running plans.
- AXI-034-AC05: Real retrospectives of closed milestones of this repository are produced and versioned.

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent DEEP review.

<a id="axi-035"></a>

### AXI-035 — Delegations and development runs

**Mode:** DEEP · **Block:** M7-RUN

**Dependencies:** AXI-034

`axiom run authorize`, `revoke`, `start`, `status`, `stop` and `resume`. Separate development and process authorizations, approved by fingerprint. Modes SUPERVISED, AUTOPILOT and ADAPTIVE_AUTOPILOT. State and history persist in `tasks.json`. Axiom starts no agent.

**Acceptance criteria:**

- AXI-035-AC01: Refused with tests: start without authorization, scope beyond the authorization or `authorized_milestones`, adaptive mode without process authorization, an agent approving its own authorization, use after revocation or expiry.
- AXI-035-AC02: A new process recovers id, scope, mode, state, policy version, authorizations and history, and resumes only if the authorization is still valid; claims outside the scope of the active run are refused; projects without runs behave as before.

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent DEEP review.

<a id="axi-036"></a>

### AXI-036 — Controlled self-correction

**Mode:** DEEP · **Block:** M7-RUN

**Dependencies:** AXI-035

`axiom retrospective choose`, `convene`, `vote`, `config` and `rollback`. Versioned process policy with task category and risk. The only change Axiom carries out itself is the DEEP/STANDARD recalibration of a category and risk class, on never-started tasks.

**Acceptance criteria:**

- AXI-036-AC01: When a change that Axiom can carry out is chosen, it is applied; the record holds who chose (a person, or the run, its authorization, the rule and every vote), option, before, after, reason, metrics and policy version.
- AXI-036-AC02: Refused with tests, for everybody: gates, started or closed tasks, FAST, tasks of another class or level. For a team also: options that touch gates, mandatory checks, acceptance criteria or scope, or do not say what they touch (not needed for a review recalibration, which Axiom checks); tasks out of the scope of the run; tasks of a milestone already running without a valid process authorization that covers them, or with unmet or unmeasurable criteria. Nothing changes and the running plan continues with the current policy.
- AXI-036-AC03: Rollback restores the previous values of tasks that have not started and records the reason.
- AXI-036-AC04: Until every change proposed by a recorded retrospective has a recorded decision (applied, refused or postponed, with who and why), no new milestone and no new Micro plan starts; `status`, `ready` and `handoff` show what is waiting and running plans go on (D014). Each change is a choice between options: keep the current rules, what is proposed, its alternatives; a person may also write a new one. Without a run, or in a SUPERVISED one, a person chooses; once a person takes part, the rest of that retrospective is theirs; the retrospective of a later milestone starts from new data and may choose otherwise (D015, D016).
- AXI-036-AC05: In an AUTOPILOT or ADAPTIVE_AUTOPILOT run the retrospective is automatic: a team of as many agents as `max_agents` (default 3), each with a unique id given by Axiom, votes once per change with a reason. The rule is `plurality` (default), `majority` or `unanimity`; without a winner the current rules stay and the change is postponed; so it is when the team keeps the current rules on a change with an option that only a person may adopt, which a person may still choose later (D016). A person changes both settings at any time, and they hold from the next team on (D015).

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent DEEP review.

<a id="axi-037"></a>

### AXI-037 — Documentation, templates and adoption in Axiom

**Mode:** STANDARD · **Block:** M7-DOCS

**Dependencies:** AXI-036

Guide to installing, using, customizing, extending and verifying skills, adding a specialization, fallbacks, autonomous and adaptive runs. Update CLI contracts, protocol, templates, spec and architecture; version 0.3.0. This repository adopts compiled skills and moves its governance from the Lite tracker to the Go CLI. This task itself is executed with skills resolved by the Go CLI built from integrated code.

**Acceptance criteria:**

- AXI-037-AC01: Every documented command is executed and its result recorded; new and existing projects initialize and upgrade without losing customizations.
- AXI-037-AC02: The task records the resolved `implement-go` and `review-go` skills with version and hash, typed evidence, a review by an independent agent using the compiled skill, and phase measurements.

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent block review.

<a id="axi-038"></a>

### AXI-038 — Axiom Skills gate

**Mode:** DEEP · **Block:** M7-GATE

**Dependencies:** AXI-029, AXI-030, AXI-031, AXI-032, AXI-033, AXI-034, AXI-035, AXI-036, AXI-037

Independent audit of M7 with the distribution binary built locally. No push and no release.

**Acceptance criteria:**

- AXI-038-AC01: End to end on temporary projects: new, already initialized with 0.2.2, Micro without `axiom init`, Go, and a stack without specialization; full suite, race detector, Lite tests and `go vet` for linux, windows and darwin without regressions.
- AXI-038-AC02: The use of skills in the real work of AXI-037 is verified from tracker, journal and commits; an adversarial review tries silent downgrades, self-authorization, scope widening and altered evidence.
- AXI-038-AC03: An interim retrospective of M7 with observed data is produced and checked before closure; the final one is recorded right after the gate, before any new milestone. Native Windows and macOS results are declared NOT_RUN unless executed.

**Verification:** targeted tests, `go test -race ./...`, `scripts/verify.py`; record command, outcome, SHA and limitations. Independent DEEP review.
