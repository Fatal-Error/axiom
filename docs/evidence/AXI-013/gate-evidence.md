# AXI-013 — M2 initialization gate — evidence

Branch `axiom/m2-gate`, base 3fcf4c9 (main with AXI-012 DONE, tracker rev 109). Environment: Linux x86_64, local Go 1.27.4 (`GOTOOLCHAIN=local`, `GOFLAGS=-mod=readonly`), Python 3.

## M2 milestone audit (gate excluded)

| Task | Mode | Status | Integrated | Review |
|---|---|---|---|---|
| AXI-010 Repository discovery and configuration | STANDARD | DONE | 728893a | deep (M2-INIT block), deep-reviewer-m2-init-1, head a606101 |
| AXI-011 Safe init and templates | DEEP | DONE | 728893a | deep, deep-reviewer-m2-init-2, head 02ac9e1. Round 1 CHANGES_REQUESTED (P2-1 non-deterministic render), fixed |
| AXI-012 CLI distribution and installer | STANDARD | DONE | 63cda47 | block, standard-reviewer-axi012-2, head e85970b. Native Windows 18/18 PASS, macOS BLOCKED |

Open follow-ups, none blocking:
- docs/evidence/M2-INIT/followups.md: I1–I8;
- docs/evidence/AXI-012/dist-evidence.md: P3 from the reviews;
- docs/evidence/M2-DIST/followups.md: one P2 on personal data in the copies of the first run, which is up to the owner, plus the P3s.

## End-to-end proof with the installed CLI (`tests/test_init_gate.py`)

The test builds the distribution for the host with `scripts/dist.py` and installs it with `install.sh` into a temporary HOME. It then runs the **installed** binary, in headless mode (stdin closed, no TERM, 60 s timeout per command), on temporary Git repositories. At the end it uninstalls it and verifies that the binary was removed. The before/after comparison (`tree()` from `tests/test_dist.py`) covers every entry, `.git` included, byte for byte.

- `test_new_repository`, on a new repository with a space and `è` in the path:
  - `--plan` writes nothing;
  - `--apply` writes only files declared in `data.result.written` (plus the backup in `.axiom/backup/`), includes every planned `create` and leaves all pre-existing entries identical;
  - a second `--apply` has an empty `written` and leaves the tree identical (idempotence);
  - the generated `tasks.json` is valid both for `scripts/tasks.py validate` and for `axiom validate`.
- `test_populated_repository_loses_nothing`, on an already populated repository: its own `AGENTS.md`, `CLAUDE.md`, `docs/PROGRESS.md` and `tasks.json`, Go plus `web/package.json`, an uncommitted change to `main.go`, an untracked file.
  - No pre-existing file changes: index, objects and uncommitted working tree are intact.
  - `AGENTS.md` and `CLAUDE.md` stay unchanged, with the proposals in `.axiom/proposals/`.
  - The project's `tasks.json` and `docs/PROGRESS.md` are not rewritten.
  - The second apply writes nothing.
- `test_missing_input_is_refused_headless`: with the branches `main` and `master` and without `--integration-branch` the result is exit 2, empty stdout, the diagnostics on stderr point to `--integration-branch` and nothing is written. With the explicit option, apply and idempotence succeed.
- `test_failed_apply_rolls_back_and_restore_from_journal` (restore):
  - The failure is real, not injected: `docs/` read-only. The proposal is written before `docs/` refuses the next file. Result: exit 1, journal `rolled-back` with recorded steps, all pre-existing entries identical, no undeclared file outside `.axiom/backup/`.
  - After a complete apply, the documented manual procedure (docs/CLI-CONTRACTS.md, Init) is applied to every journal entry: `create` → remove, `update` → copy back from `files/`. It brings the project files back exactly to the initial state (excluding `.axiom/`).

## Suite run

| Command | Result |
|---|---|
| `gofmt -l cmd internal templates` | no files |
| `go vet ./...` | exit 0 |
| `go test -race -count=1 ./...` | exit 0 (domain, lifecycle, project, store, templates) |
| `python3 scripts/verify.py` | 2/2 PASS |
| `python3 tests/test_dist.py` | 7/7 OK |
| `python3 tests/test_init_gate.py -v` | 4/4 OK |
| `python3 tests/parity.py --ref <HEAD>` | exit 0 |

Go unit tests covering the same criteria (AXI-011):
- `TestInitIdempotentAndPreservesCustomizations`;
- `TestInitUpdatesUnmodifiedManagedFilesWithBackup`;
- `TestInitPartialFailureRollsBack`, with failure injected before each write;
- `TestInitRefusesSymlinksAndUnsafePaths`;
- `TestInitCollisionsAndForeignFiles`.

## Criteria

- **AXI-013-AC01** (before/after diff and idempotence and restore tests): PASS. The proofs are `tests/test_init_gate.py` and the unit tests above.
- **AXI-013-AC02** (installable and headless CLI; no data loss): PASS.
  - Installation and uninstallation with `install.sh` are proven on Linux by this test. Windows is covered by the AXI-012 native smoke, 18/18 PASS at 73a5de1.
  - Every command runs without prompts with stdin closed. Missing input gives exit 2 without writes.
  - No pre-existing file changes, neither on a populated repository nor after a failure.

## Limitations

- The end-to-end proof of `init` with the installed CLI is run only on Linux.
  - On native Windows the `internal/project` unit tests were run at 18243be (AXI-024): 14 PASS, 1 allowed SKIP (`TestDetectReadsNoContentAndRunsNoCode`, POSIX permissions). The code of `internal/project` and `templates` is unchanged since then; `cmd/axiom/main.go` only adds `version`.
  - The installer and `axiom version` are verified natively on Windows (AXI-012).
  - macOS: no native run (BLOCKED, as in AXI-012 and AXI-024). The proof remains mandatory before release.
- Restore after a process interruption (journal `in-progress`) remains manual (I6). The test runs the procedure on a `complete` journal, not after a real crash.
- The rollback test requires a non-root user: as root it is skipped (explicit skip).
- New P3 follow-up: `scripts/tasks.py validate` on a foreign `tasks.json` (without `tasks`) ends with a `KeyError` traceback instead of a validation error. It concerns only the Lite tracker; `init` does not rewrite that file (keep-project, I3).
