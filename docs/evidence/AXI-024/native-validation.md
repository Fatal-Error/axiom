# AXI-024 — Native cross-platform compatibility — evidence

Branch `axiom/m3-compat`. Status: Windows run natively on 2026-12-09 (section "Native Windows validation"); macOS **BLOCKED** by owner decision (no machine available).

## Cause and fix

The native crash of AXI-005 (0xc0000005, read at 0x10 in `lockFile`) was caused by the null OVERLAPPED pointer passed to `LockFileEx`: the parameter is mandatory and `Offset` sits at 0x10 in the structure. `internal/store/lock_windows.go` now passes a zeroed `syscall.Overlapped` (offset 0) to `LockFileEx` and `UnlockFileEx`, in the same expression as the call (`//go:uintptrescapes`). The "no worker acquires the lock" was the same crash: the workers exited with 2, a code the runtime also uses for exceptions.

Strengthened tests (independent DEEP pre-review, CHANGES_REQUESTED → fixed):
- `TestMultiProcessLockContention`: contention uses exit 10 and the workers' stderr ends up in the log; a crash counts as "other" and makes the test fail.
- `TestSecondAcquireIsRefusedInProcess`: deterministic busy path without symlinks or child processes (message "another writer holds the lock", lock free after `Release`).
- Symlink tests skipped where the privilege is missing (Windows without Developer Mode); `TestDetectReadsNoContentAndRunsNoCode` skipped on Windows (POSIX permissions and sh hooks).

## Checks on Linux (run)

| Command | Result |
|---|---|
| `GOOS=windows go vet ./...`, `GOOS=darwin go vet ./...` (amd64, arm64) | OK |
| `go test -race -count=1 ./...` | OK |
| `tests/native_package.py --goos linux` + `run-native.sh` on the checkout at 18243be | PASS 68/0/0; workers 1 success, 5 contention |
| Runner with tampered binary / different commit | FAIL / exit 3 |

## Native packages (commit 18243be40a6f)

Built with `python3 tests/native_package.py --goos <os> --goarch <arch> --out .build/native-validation/18243be40a6f/<os>-<arch>` from `git archive` of the commit (no untracked files). Each package: `bin/` (test binaries of domain, lifecycle, project, store, templates), `manifest.json` and `binaries.tsv` with SHA-256 and commit, runner.

Prerequisites: Git; a clean checkout of the repository at commit **18243be40a6f** (the tests read `tasks.json` and `docs/`): `git checkout 18243be40a6f` (detached). No administrator privileges, no Go/Python.

Windows (user PowerShell):
```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File <package>\windows-amd64\run-native.ps1 -RepoRoot C:\path\to\axiom
```
Expected result: store PASS without crashes (`TestLockWorksViaSymlinkedPath` and the symlink tests SKIP without Developer Mode → overall PARTIAL, exit 2; with Developer Mode everything PASS). Smart App Control may block unsigned .exe files.

macOS (Terminal):
```sh
xattr -dr com.apple.quarantine <package>/darwin-arm64   # only if copied from a browser/AirDrop
sh <package>/darwin-arm64/run-native.sh /path/to/axiom    # darwin-amd64 on Intel
```
Expected result: full PASS.

Return `results/` (report.json and one log per package). With a global `commit.gpgsign=true` the fixture commits fail: disable it for the session (empty `GIT_CONFIG_GLOBAL` or a temporary `git config --global commit.gpgsign false`).

## Follow-ups (P3)

- Race on lock file creation on Windows (Go and Python): the second process can fail with "seed lock file" (exit 1) instead of the conflict (exit 3); only on first creation.
- Every lock error is labeled "another writer holds the lock" even when it is not contention: distinguish ERROR_LOCK_VIOLATION/EWOULDBLOCK as the Python bootstrap does.
- `TestDetectReadsNoContentAndRunsNoCode` always SKIP on Windows: a Windows variant of the "no hook executed" check is missing (DEEP review AXI-024, 2026-12-09).
- `TestSubmitRejectsInvalidEvidenceAndHeads`: `symlinkOrSkip` precedes the case table, so without Developer Mode it also skips the cases without symlinks (DEEP review AXI-024).
- `run-native.ps1`: `cmd.exe /c` quoting verified only by reasoning; `$PSNativeCommandArgumentPassing='Standard'` would break it (`-NoProfile` avoids it).

## Native Windows validation (2026-12-09) — run

Package `axiom-windows-validation-20261208` run by an agent on the owner's machine; returned evidence `axiom-windows-evidence-20261209T141652Z.zip`, SHA-256 `7663a65aa72b601b1aadd7081e1128bdc4324c1e66c3c8dd82f16be1c2ed70de` (verified). Verbatim copy in `windows-20261209/` (byte-identical: `ZIP-CONTENTS.sha256` lists the hashes of all the files in the zip). In the repository: prerequisites, `summary.json`, `REPORT.md`, `commands.log`, `steps/` and all the AXI-024 files (runner and stress logs included, added despite the `*.log` rule in `.gitignore`). Deliberately excluded, because they contain the owner's full user PATH or concern only AXI-012: `final-state.json` and `evidence/AXI-012/*` (recorded on the AXI-012 branch without the files containing the PATH); they remain verifiable through the hashes in `ZIP-CONTENTS.sha256` and the original zip kept by the owner. The paths in the files contain the owner's Windows user name.

Machine: Windows 11 Pro 10.0.26300 amd64, Windows PowerShell 5.1.26100, Git 2.54.0, non-elevated user, Developer Mode on, Smart App Control off (`windows-20261209/machine.json`). Clone from the bundle at commit **18243be40a6f4b85c8714aedcf599f56ee2e8518** (tree 6dca599a, `clone.json`); package integrity 31/31 before and after.

| Check | Validator result | Evidence |
|---|---|---|
| `run-native.ps1` windows-amd64 | **PARTIAL**, exit 2: 67 pass, 0 fail, 1 skip | `runner-amd64-output.txt`, `results-windows-amd64/report.json` |
| store (full suite) | 8/8 PASS, 0 skip, exit 0 | `results-windows-amd64/axiom-internal-store.test.exe.log` |
| key tests (TestMultiProcessLockContention, TestCASRejectsStaleRevision, TestSecondAcquireIsRefusedInProcess) | PASS; contention: 1 success, 5 lock-contention, 0 other | `key-tests.json`, store log |
| no crash | no markers, no empty logs | `crash-markers.txt`, `empty-logs.json` |
| stress (3 key tests × 20) | 20/20 exit 0, 3 pass each | `stress.json`, `stress/` |
| skip | only one: `TestDetectReadsNoContentAndRunsNoCode` (internal/project, POSIX permissions and sh hooks) | `skips.json` |
| clean clone after the tests | empty status, HEAD 18243be | `clean-status.txt`, `clean-head.txt` |

The runner result stays **PARTIAL** (not modified, no test altered): the skip is structural on Windows and concerns `internal/project`, not the lock. The owner accepted PARTIAL as the Windows result (2026-12-09) provided the Windows criteria are confirmed: they are (full store suite without skips, key tests and stress PASS, no crash). The code under `internal/`, `cmd/`, `tests/` is unchanged from 18243be to the submitted head.

## macOS — BLOCKED

No macOS machine available; the owner decided (2026-12-09) that macOS validation stays BLOCKED. AC02 allows the explicit declaration of a block. The darwin-arm64/amd64 packages and the procedure above remain valid for 18243be. Native macOS proof remains mandatory before the cross-platform release (AXIOM-SPEC, MVP Acceptance).

## Criteria mapping

- AXI-024-AC01 — PASS: Windows lock (`LockFileEx`/`UnlockFileEx` with valid OVERLAPPED) tested natively at 18243be; TestMultiProcessLockContention, TestCASRejectsStaleRevision and full store suite PASS, no native crash.
- AXI-024-AC02 — PASS by explicit declaration: native macOS suite **not run, BLOCKED** (owner decision); evidence recorded for exact SHA 18243be.
