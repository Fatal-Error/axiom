# AXI-015 — Verification profiles: evidence

Contract: docs/CLI-CONTRACTS.md, section "Verify (AXI-015)". Code in `internal/verify` (with `proc_unix.go` and `proc_windows.go`), `[[verify]]` in `internal/project/config.go`, command in `cmd/axiom/main.go` (`cmdVerify`).

## AXI-015-AC01 — Exit code, timeout, summary output and log; NOT_RUN distinct from PASS

Tests in `internal/verify/verify_test.go`. The profiles run the test binary itself as the program (`TestHelperProcess`), never commands from a real repository.
- `TestNothingRunsWithoutApprovalOfTheExactProfile`:
  - the passing command gives `PASS` with `exit_code` 0, the failing one `FAIL` with `exit_code` 3;
  - `tail` contains the last 20 lines (`line 29`, `boom on stderr` from stderr);
  - the log contains the full output (`line 0` … `line 29`).
- `TestOnlyPassIsPass`:
  - all `PASS` gives exit 0;
  - no selection gives exit 3;
  - `PASS` with a `NOT_RUN` profile gives exit 3, not 0.
- `TestTimeoutKillsTheProcessTree`: with a 1 s timeout the result is `TIMEOUT` with `exit_code` null, and the grandchild started by the command is terminated (process group).
- `TestMinimalEnvironmentAndMissingProgram`:
  - a secret variable of the parent does not reach the command, while PATH does;
  - a missing program gives `ERROR` with exit 1.
- `TestProfilesResolution`:
  - Go default commands;
  - `generic` without commands is `NOT_RUN` ("no commands");
  - an unknown profile, an invalid config or an unknown field in the approvals file give `ErrInput`.
- `TestProfileDirectoryMustStayInside`: a profile directory symlinked outside the repository gives `ERROR`.
- CLI: `cmd/axiom/verify_test.go` (`TestVerifyExitCodes`) verifies the real exit codes:
  - 3 if not approved;
  - 0 after `--approve`;
  - 3 after the definition is modified;
  - 1 for a failing command;
  - 2 for an unknown profile;
  - 4 outside Git.

## AXI-015-AC02 — Tests do not run imported commands without explicit approval of the profile

- Approval is local (`<git-common-dir>/axiom/verify-approvals.json`) and bound to the fingerprint of kind, path and commands.
- The repository can declare commands but not approve them.
- In `TestNothingRunsWithoutApprovalOfTheExactProfile` an unapproved command does not create its marker. After approval it creates it. After a modification of the definition it goes back to `NOT_RUN` and the marker is not created.
- The Axiom suite does not run commands from real repositories: it uses only the test binary and `git --version` or a nonexistent git subcommand.

Mutation checks:
- without `killTree` the grandchild survives and `TestTimeoutKillsTheProcessTree` fails;
- with approval not bound to the fingerprint, the modified profile is run and `TestNothingRunsWithoutApprovalOfTheExactProfile` fails.

## Commands run (Linux, Go 1.27.4)

`gofmt -l`, `go vet ./...` (also with `GOOS=windows`), `go test -race -count=1 ./...`, `scripts/verify.py`, `tests/test_dist.py`, `tests/test_init_gate.py`.

**Original results.** The suites were run by the coordinator at each submitted head (aa157a1, 6750756), but their results **were not recorded** in this file: the previous sentence, "The results are in the submit commit", was false, because the submit commits contain only `tasks.json` (finding E1). Those results are not reconstructed after the fact.

**Reruns of 2026-12-09 (round 3).** These are new runs, distinct from the original ones. Each one runs in a clean Git worktree detached at the indicated head, with Linux and local Go 1.27.4; the script is described below.

Head `ebb9719`, 2026-12-09T16:51:05Z (code head of round 3, which contains the N1 fix):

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

The script runs each command in the indicated order and reports exit code and last non-empty line of the output. Native Windows and macOS: not run.


## Limits and checks not run

- **Native Windows: not run.** `proc_windows.go` (`taskkill /T /F`) and `alive_windows_test.go` are only compiled (`GOOS=windows go vet`). On Windows `taskkill /T` does not reach already-orphaned grandchildren; a Job Object would be more robust (shortcut declared in the code).
- **Native macOS: not run.**
- On POSIX, processes left in the background by a command that terminates normally are not killed, because the group is terminated only on timeout. `WaitDelay` (5 s) avoids getting stuck on pipes held open.
- The default commands (Go, Rust, Node, PHP, Python, Compose) are not run in the tests, which do not launch project commands. They are proposals to be approved, with the fingerprint visible before approval.

## Review round 1 (standard-reviewer-m3-verify-1, aa157a1): CHANGES_REQUESTED

**F1 — blocking P2: fixed.**
- Problem: with `Setpgid` the commands leave the terminal's foreground group. A Ctrl-C or a SIGTERM to axiom left the command tree alive and without a timeout.
- Fix: `cmdVerify` creates a context with `signal.NotifyContext(SIGINT, SIGTERM)` and passes it to `verify.Run` and `execute` as the parent context. When the context is cancelled, `Cancel` terminates the group; the interrupted command results in `ERROR` ("interrupted"), subsequent commands do not start and the remaining profiles result in `NOT_RUN`.
- Tests:
  - `TestInterruptKillsTheTreeAndStopsTheRun` (internal/verify): context cancellation during a command that started a grandchild. The grandchild is terminated, the next command does not create its marker, the following profile is `NOT_RUN` and exit 1.
  - `TestVerifySignalKillsTheCommandTree` (cmd/axiom, POSIX only): a real SIGTERM to the process during `axiom verify` with `sh -c "sleep 60 & …; wait"`. Exit 1 and the `sleep` does not survive.
- Mutation: with `signal.NotifyContext` replaced by a context without signals, the SIGTERM kills the test process (`signal: terminated`) and the `sleep` survives. The test detects the regression.

**P3 fixed:**
- F7: a repeated `--profile` now runs the profile only once; `--approve` lists only the profiles with commands.
- F2, F3, F5, F6, F8: limits and scope now documented in the contract (trust boundary of the git dir, scope of the approval, batch files on Windows, `ERROR` cases, `setsid`, SIGKILL).

**Follow-up:** F4 (`--approve --fingerprint` to bind the approval to the fingerprint seen), listed in docs/evidence/M3-VERIFY/followups.md.

## Round 2 (standard-reviewer-m3-verify-3, 6750756): CHANGES_REQUESTED → BLOCKED per D007; round 3 authorized by the owner

**N1 — blocking P2: fixed at ebb9719.**
- Problem: an interruption arriving between two commands of the same profile, or before the first, left the profile `PASS` with exit 0 and the commands not started not counted.
- Fix: after the loop, the commands not started are counted in `summary.not_started`, the profile becomes `FAIL` ("interrupted: N of M commands not started") and `ExitCode` returns 1. The contract is updated.
- Test: `TestInterruptBetweenCommandsIsNeverPass` uses a context that signals cancellation from the N-th call to `Err()` and covers both windows: before the first command and between the first and the second. The next command does not create its marker.
- Mutation: without counting the commands not started the test fails ("interrupt at check 2: status PASS exit 3").

**E1 — blocking P2: fixed.** The false sentence about the results was replaced by the reruns table (section "Commands run").

N2 (P3, possible flaky test) was not fixed: the scope of round 3 is limited to blocking findings. It remains in docs/evidence/M3-VERIFY/followups.md.
