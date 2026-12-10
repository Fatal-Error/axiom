# AXI-016 — Doctor and handoff: evidence

Contract: docs/CLI-CONTRACTS.md, section "Doctor and handoff (AXI-016)". Code in `internal/doctor` (`doctor.go`, `handoff.go`), commands `cmdDoctor` and `cmdHandoff` in `cmd/axiom/main.go`, `store.GitCmd` (git with `GIT_*` removed) and `verify.Approvals`.

## AXI-016-AC01 — Doctor reports drift and prerequisites; JSON readable by agents

`internal/doctor/doctor_test.go`, `TestDoctorReportsDriftAndPrerequisites`:
- Right after `init` (applied and committed) doctor reports neither `warn` nor `fail`.
- Then four drifts are introduced:
  - customized `AGENTS.md` → `warn manifest.file` "customized";
  - a removed managed file → "generated file missing";
  - modified requirements → `fail tracker.baseline` "requirements drift";
  - a `generic` profile with a nonexistent program → `warn verify.profile` "not approved" and `warn env.program` "not found".
- After approval the profile is `ok`.
- Evidence artifacts: a missing artifact and a nonexistent commit give `fail evidence.artifact`; a present artifact gives no error.

`cmd/axiom/doctor_test.go` (`TestDoctorAndHandoffExitCodes`) checks the exit codes:
- 0 if there are only warnings;
- 1 with an invalid tracker;
- 4 outside Git.

The JSON is the common envelope (`data.doctor.checks[{id, level, message}]`, `counts`).

Read-only runs:
- on the Axiom repository (rev 127): 0 `fail`, 1 `warn` (`.axiom/config.toml` missing: Axiom still uses the Lite tracker), "36 evidence artifacts present at their recorded commits";
- on a temporary Gatling clone: 0 `fail`, `tasks.json` valid at revision 1 with the matching baseline.

## AXI-016-AC02 — Short handoff, resumed from the real state, no changes to human decisions

`TestHandoffFromRealStateWritesNothing` works on a repository with the state migrated from the Memento v2 fixture, an unintegrated `feature` branch, a modified file and an untracked one. It checks:
- revision 42, branch `feature`, `unmerged_branches` = `feature`;
- `dirty` with ` M notes.txt` (leading space preserved) and `?? new.txt`;
- claim of SYN-003 on branch `mem/b3`;
- SYN-002 blocked with unblock condition and `continue_with`;
- problems reported by doctor (`claim.branch`, `evidence.artifact` for the fixture SHA);
- the Markdown with these same lines.

Every file in the tree and the Git index mtime stay identical before and after `BuildHandoff`.

The handoff is not saved and does not write HANDOFF.md, DECISIONS.md or PROGRESS.md, which remain their authors'. Read-only run on a Gatling clone: GAT-001 is reported BLOCKED with the original reason and unblock condition.

## Commands run (Linux, Go 1.27.4)

`gofmt -l`, `go vet ./...` (also with `GOOS=windows` and `GOOS=darwin`), `go test -race -count=1 ./...`, `scripts/verify.py`, `tests/test_dist.py`, `tests/test_init_gate.py`, `tests/import_trial.py`.

**Original results.** The suites were run by the coordinator at every submitted head (d0443ed, 037b776), but their results **were not recorded** in this file: the previous sentence, "The results are in the submit commit", was false, because the submit commits contain only `tasks.json` (finding E1). Those results are not reconstructed after the fact.

**Reruns of 2026-12-09 (round 3).** These are new runs, distinct from the original ones. Each runs in a clean Git worktree detached at the indicated head, with Linux and local Go 1.27.4; the script is described below.

Head `037b776`, 2026-12-09T16:50:22Z (head of the code submitted in round 1, reviewed in round 2):

| Command | Exit | Last line |
|---|---|---|
| `gofmt -l cmd internal templates` | 0 | (no output) |
| `go vet ./...` | 0 | (no output) |
| `GOOS=windows go vet ./...` | 0 | (no output) |
| `GOOS=darwin go vet ./...` | 0 | (no output) |
| `go test -race -count=1 ./...` | 0 | 9 packages ok |
| `python3 scripts/verify.py` | 0 | 2/2 PASS; Go/native Windows checks not included |
| `python3 tests/test_dist.py` | 0 | OK |
| `python3 tests/test_init_gate.py` | 0 | OK |
| `python3 tests/import_trial.py --gatling ../gatling --memento ../memento/tasks.json` | 0 | PASS: 0 failed checks |

Head `ebb9719`, 2026-12-09T16:51:05Z (head of the round 3 code: the AXI-016 code is unchanged, only `internal/verify` changes):

| Command | Exit | Last line |
|---|---|---|
| `gofmt -l cmd internal templates` | 0 | (no output) |
| `go vet ./...` | 0 | (no output) |
| `GOOS=windows go vet ./...` | 0 | (no output) |
| `GOOS=darwin go vet ./...` | 0 | (no output) |
| `go test -race -count=1 ./...` | 0 | 9 packages ok |
| `python3 scripts/verify.py` | 0 | 2/2 PASS; Go/native Windows checks not included |
| `python3 tests/test_dist.py` | 0 | OK |
| `python3 tests/test_init_gate.py` | 0 | OK |
| `python3 tests/import_trial.py --gatling ../gatling --memento ../memento/tasks.json` | 0 | PASS: 0 failed checks |

The script runs each command in the order shown and reports the exit code and the last non-empty line of output. Native Windows and macOS: not run.


## Limitations

- Native Windows and macOS: not run.
- Doctor does not check the toolchain of each stack beyond the first argument of each verification command (`exec.LookPath`), nor the versions.
- `claim.branch` checks only local branches.

## Review round 1 (standard-reviewer-m3-verify-2, d0443ed): CHANGES_REQUESTED

**F1 — P2 blocking: fixed.**
- Problem: with a detached HEAD, `unmerged_branches` contained the textual entry from `git branch` ("(HEAD scollegato su …)"), which is not a branch and depends on the locale.
- Fix: the list now comes from `git for-each-ref --no-merged=<integration> refs/heads/`.
- Test: `TestHandoffFromRealStateWritesNothing` switches to a detached HEAD and checks empty `branch` and `unmerged_branches` equal to `["feature"]`. With the old command the test fails ("detached HEAD: …").

**F2 — P2 blocking: fixed in the contract, with a test.**
- Problem: `handoff` exited with 0 for a readable but invalid `tasks.json`, while the contract said exit 1.
- Choice: the handoff stays available, because an invalid state, like requirements drift, is exactly what one resumes from. The contract now says exit 1 only if `tasks.json` is missing or unreadable; validation errors appear in `problems` with level `fail`.
- Test: `TestDoctorAndHandoffExitCodes`:
  - tracker `{"schema_version":2}`: doctor exit 1, handoff exit 0 with `"level": "fail"`;
  - unreadable tracker: handoff exit 1.

**P3 fixed:**
- evidence check: a path containing a newline is rejected as `fail`, and if the number of `git cat-file` lines does not match the artifacts the check gives `fail` instead of possibly reporting `ok`;
- an absolute `argv[0]` is looked up as is;
- the `store.GitCmd` comment is relocated.

**Follow-ups** in docs/evidence/M3-VERIFY/followups.md: symlink evidence and non-normalized paths, manifest following symlinks, `revision` in the doctor envelope, partial clone.

## Round 2 (standard-reviewer-m3-verify-4, 037b776): CHANGES_REQUESTED, result arrived after the block; round 3 authorized by the owner

F1 and F2 confirmed fixed, with the mutations detected.

**E1 — P2 blocking: fixed.** The false sentence "The results are in the submit commit" was replaced with the statement that the original results were not recorded and with the tables of the reruns at 037b776 and ebb9719 (section "Commands run").

No changes to the AXI-016 code in round 3. The P3 on the wording "JSON or schema" and the P3 on `head_sha` remain follow-ups (scope frozen).
