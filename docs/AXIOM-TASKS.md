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
