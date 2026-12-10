# AXI-014 — Backlog and Memento import — evidence

Branch `axiom/m3-import`, base 8f5cfc7 (main with the M2 gate DONE, rev 113). Linux x86_64, local Go 1.27.4 (`GOTOOLCHAIN=local`, `GOFLAGS=-mod=readonly`), Python 3. Contract: docs/CLI-CONTRACTS.md, section "Import".

## Changes

- `internal/importer`, new, with the `axiom import` command in `cmd/axiom/main.go`. Two separate operations:
  - `plan` adds new tasks as TODO;
  - `memento-v2` migrates the complete state into a project without `tasks.json`.
  
  Both are dry-run by default and write only with `--apply`.
- `internal/store`:
  - `Create` writes a tracker only if it is missing, under lock and after validation;
  - `Update` is `Write` with an explicit tolerance for errors of the previous state, used only for the baseline that the plan declares;
  - `Write` stays unchanged (delegates to `Update` without tolerances).
- `internal/domain`:
  - `Decode` is `Load` on already-read bytes;
  - IDs become `PREFIX-NNN[SUFFIX]` as in the Lite tracker (previously only `AXI-NNN`, which made it impossible to validate the Gatling and Memento backlogs in Go);
  - `number()` reads the leading digits (`GAT-009W` → 9), with a deterministic tie-break on the ID in the `ready` ordering.

## AC01 — IDs, dependencies, evidence and history preserved or explicit error

Unit tests in `internal/importer/importer_test.go`, with the synthetic fixture `testdata/memento-v2.json` and `SPEC.md` (prefix SYN, revision 42). The fixture contains:
- a DONE with evidence, review and `previous_attempts` (CHANGES_REQUESTED review and FAIL evidence from the previous attempt);
- a BLOCKED with blocker and `continue_with`;
- an IN_PROGRESS with claim;
- a DEEP gate with a suffixed ID (`SYN-003B`);
- no `integration_branch`, as in Memento.

| Test | Proof |
|---|---|
| `TestImportStateDryRunThenApplyPreservesEverything` | The dry-run does not write and counts the preserved values. Apply: the full source ↔ written comparison finds no differences (allowed equivalences: absent = null = empty). Revision 42 and history preserved. The result is valid. |
| `TestImportStateNeverOverwrites` | Existing `tasks.json`: conflict both in dry-run and in apply, file intact byte for byte. |
| `TestImportStateRefusesLossAndAmbiguity` | Each case is an explicit error and no `tasks.json` is written. The nested unknown field (the path `/tasks/0/evidence/0/integrated_sha` is named) and the top-level one are the only possible-loss cases. The other cases: missing or contradictory integration branch, `schema_version` 1, legacy DONE record (`legacy.record_rejected`), nonexistent dependency (`dependency.unknown`). |
| `TestImportPlanAddsTodoTasksOnly` | Dry-run without writes. Non-current revision refused. Apply: two new clean TODOs, milestone M2 and gate added, existing tasks identical, `tasks.json.bak` equal to the previous state. The same plan again gives collisions (ID, milestone, gate) and no write. |
| `TestImportPlanRefusals` | Each case is an explicit error with `tasks.json` intact: existing ID (conflict), state field in the plan, wrong baseline, nonexistent dependency, missing anchor, duplicate ID, different format or version. |
| `TestIDPatternAnyPrefixAndNumber` (domain) | Accepted and refused IDs; `number()` with suffix. |

Control mutation: with `previous_attempts` cleared before the write, `TestImportStateDryRunThenApplyPreservesEverything` fails pointing to `/tasks/0/previous_attempts`. The code was then restored.

## AC02 — no automatic overwrite; proof with synthetic v2 fixture and Gatling backlog

- No overwrite: the migration refuses an existing `tasks.json` (exit 3); the plan refuses IDs, milestones and gates already present (exit 3) and writes under CAS with backup.
- Synthetic v2 fixture: the tests above.
- `python3 tests/import_trial.py --gatling ../gatling --memento ../memento/tasks.json`: **18/18 PASS**. The sources were only read, with SHA-256 verified unchanged at the end.
  - Gatling (96c7632, `tasks.json` sha256 `753ce982…dea5d`, 49 tasks) cloned into a temporary directory, with `tasks.json` moved out.
  - The dry-run reports 49 tasks and writes nothing.
  - The apply has exit 0. Every value and the task order are preserved, the revision stays 1 and GAT-001 stays BLOCKED with its blocker.
  - The Lite tracker and `axiom validate`, `status` and `ready` accept the result.
  - A second apply gives exit 3 with the file unchanged. A plan that re-adds GAT-001 gives exit 3 without writes.
  - Only normalization: `blocker.continue_with: null` is written as an absent field.
- Live Memento (`tasks.json` sha256 `7c9eb4d8…412c`, copied) is **explicitly refused** (exit 2) and writes nothing.
  - Tasks MEM-001..004 are legacy records: DONE without `execution_mode`, incomplete reviews and evidence, and an `integrated_sha` field inside the evidence, which the Axiom schema does not have.
  - The error lists the paths, 48 in total.
  - Migrating Memento requires an explicit conversion of those records, not provided for by the criterion ("or explicit error").

## Suite run

| Command | Result |
|---|---|
| `gofmt -l cmd internal templates` | no files |
| `go vet ./...` | exit 0 |
| `go test -race -count=1 ./...` | exit 0 (domain, importer, lifecycle, project, store, templates) |
| `python3 scripts/verify.py` | 2/2 PASS |
| `python3 tests/test_dist.py` / `tests/test_init_gate.py` | OK / OK |
| `python3 tests/import_trial.py --gatling ../gatling --memento ../memento/tasks.json` | 18/18 PASS |
| `python3 tests/parity.py --ref <HEAD>` | exit 0, no unexpected deviation |

## Limitations and follow-ups

- Migration normalization: absent, `null` and empty list or object are equivalent. A source `null` can therefore be written as an absent field (`continue_with`, `previous_attempts`).
- Gatling's Lite tracker (`scripts/tasks.py`, `number()`) errors on `GAT-009W` (`int("009W")`) when sorting ready tasks. The problem is in the Gatling repository, which must not be modified: to be reported to the owner for AXI-017. The Go engine handles it.
- Axiom's Lite (`scripts/tasks.py`) has no import: the command is only in the Go CLI.
- No native Windows/macOS proof of the import (code without platform dependencies beyond lock and store, already validated in AXI-024).

## Round 2 — fixes from DEEP review round 1 (deep-reviewer-m3-import-1, CHANGES_REQUESTED on 578b164)

| Finding | Fix | Test |
|---|---|---|
| F1 P2 blocking: invalid UTF-8 and unpaired surrogates silently became U+FFFD | `checkText`: both operations refuse sources that the decoder would alter | `TestImportStateRefusesTextTheDecoderWouldAlter`: refused invalid UTF-8, isolated high or low surrogate and high followed by another escape; accepted valid pair, escaped backslash and literal U+FFFD |
| F2 P2 blocking: plan task in an undeclared or empty milestone | `planChecks` refuses the milestone if it is neither in the tracker nor in the plan, and milestones without IDs | `TestImportPlanMilestoneRules` |
| F3 P2: tasks added to closed or authorized milestones without notice | A milestone with a DONE gate is refused; the report lists `in_authorized_milestones` | `TestImportPlanMilestoneRules` (`planChecks` with DONE gate; report) |
| F4 P2: envelope `revision` = future revision | The envelope uses `current_revision`, the CAS base; `revision` stays in the report | `TestImportPlanMilestoneRules`; trial: envelope = current revision |
| F5 P2: `tests/parity.py` vacuous at this head | See below | — |

P3 fixed:
- **Trailing data:** `}` and `]` are now refused by `domain.Decode` and by the importer (`dec.Token() == io.EOF`). Tests: `TestDecodeRejectsTrailingData` and the trailing case in the migration.
- **`store.Create`:** direct test `TestCreateNeverReplacesAndWritesOnlyValidState`, which covers an existing file, a dangling symlink, an invalid state and the creation.
- **`--expect-revision` in dry-run:** now verified.
- **Baseline change:** it is reported (`baseline_resync`).
- **Report on refusals:** the documentation is correct.

Control mutations, with code restored after each one: without `checkText`, without the declared-milestone check, without the closed-milestone check and without the trailing-data check, the `internal/importer` tests fail in all 4 cases.

**F5 — parity.** The `tests/parity.py` scenario uses AXI-024 and AXI-009, both DONE at this head: every step fails in both engines. "exit 0, no deviation" therefore does not prove transition parity for this task.
- The reviewer separately compared the binaries c63233a and 578b164 on the real tracker: `validate`, `status`, `ready` and `brief` for all 25 tasks give identical output.
- The domain changes only in the ID pattern, in `number()` and in the tie-break, and the domain tests pass.
- Updating the `parity.py` scenario (non-DONE tasks from a fixture) is a follow-up.

Open P3 follow-ups:
- `taskRefRe` has no prefix, as in the generic Lite (Gatling): `GAT-014` or `SHA-256` count as mentions of the number in `brief`. Axiom's Lite (`scripts/tasks.py`) uses only AXI.
- `number()` in Axiom's and Gatling's Lite errors on a suffixed ID among the ready tasks.
- A duplicate key in the source takes the last occurrence, as in Python.
- `store.Create` checks and then renames, without exclusive creation, and `axiom init` writes `tasks.json` without the tracker lock. A concurrent `init --apply` with `import --apply` can replace the file (the other one remains in `.bak` only if present).

Round 2 suite: gofmt clean, `go vet` exit 0, `go test -race -count=1 ./...` exit 0 (domain, importer, lifecycle, project, store, templates), `verify.py` 2/2 PASS, `test_dist.py` OK, `test_init_gate.py` OK, `import_trial.py --gatling ../gatling --memento ../memento/tasks.json` **19/19 PASS** (added the check on the envelope revision).

## Round 3 — authorized by the owner (2026-12-09) after the D007 block

Fixes:
- **N1 (blocking P2 from round 2).** `cmdImport` reads `--expect-revision` whenever it is present: non-numeric → exit 2; non-current → exit 3, even in dry-run. `plan --apply` requires it; `memento-v2` refuses it. Implementation, contract (docs/CLI-CONTRACTS.md) and evidence now match.
  - Regression test: `cmd/axiom/import_test.go`, `TestImportExpectRevisionCheckedInDryRun`. It runs the CLI in-process and checks, for each case, exit code and `tasks.json` unchanged: non-current revision in dry-run and in apply, non-numeric value in dry-run and in apply, apply without CAS, `memento-v2` with `--expect-revision`.
  - On the successful dry-run it verifies that the envelope carries the current revision (42) and the report the future one (43); this also covers P3 N2.
  - On the round 2 CLI the test fails (`[--expect-revision 41]: exit 0, want 3`), with the fix it passes.
- **Concurrency between `init --apply` and `import --apply`: blocking finding (owner's request), fixed.**
  - Cause: the `create` step of `init` wrote with a rename, which replaces any file that appeared after the plan. `store.Create` checked existence and then renamed.
  - Reproduced before the fix:
    - `TestApplyNeverReplacesAFileCreatedAfterThePlan` (internal/project): `init` replaced a `tasks.json`, an `AGENTS.md` and a `docs/PROGRESS.md` that appeared after the plan.
    - `TestInitAndImportRaceNeverLoseTheTracker` (internal/importer, 40 rounds of concurrent `ApplyInit` and `ImportState`): "both init and import report writing tasks.json" already at round 0, in 3 runs out of 3. The import reported `applied` while the migrated tracker could be replaced by an empty template.
  - Fix: `store.PublishNew` publishes a temporary file with a hard link, which is atomic and exclusive and fails with `fs.ErrExist` without replacing. It is used by `store.Create` (with `saveAtomic(..., exclusive)`) and by every `create` step of `init` (`createFile`). A file that appeared after the plan makes the apply fail, which undoes only its own writes.
  - After the fix both tests pass, also with `-race` and with `-count=10` (400 concurrent runs).
  - Limit: hard links are required (POSIX, NTFS); on other filesystems creation is refused with an error, without replacing anything. Not verified on native Windows.
  - The windows on the `update` steps of `init` remain open (managed file modified between plan and apply): the original read right before is still saved in the backup, so no loss (I4).

P3 left as follow-ups (D007), listed in docs/evidence/M3-IMPORT/followups.md:
- N3: surviving mutants;
- N4: `GAT-0001`, declared empty milestone, `current_revision` in a `memento-v2` conflict;
- the round 1 P3s.

Personal data in the Git history: inventory in docs/evidence/PRIVACY-HISTORY.md (no rewriting, by owner decision).

Native validations: Windows and macOS of the import **not run**. They remain unverified and are not declared passed.
