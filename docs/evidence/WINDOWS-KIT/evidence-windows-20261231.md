# Native Windows run of 0.3.0, 2026-12-31

Run by the owner with the package built from `de59a021d20d25ed3b794c32cb80f2d077681d57`. The results, unchanged, are in `windows-20261231/`, with the hash of the zip they came in.

- Machine: Windows NT 10.0.26300 amd64, Windows PowerShell 5.1, Git 2.54.0, Python 3.13, Italian culture (code pages 1252 and 850), Developer Mode on, Smart App Control off.
- `axiom.exe` in that package: sha256 `9cd3face9b8444bbad9203af7aa63ac7e8ffc4f8c3b80bef5f84f39810ee02ff`. The run checked the package against its own list of hashes first (INTEGRITY).
- Outcome: **PARTIAL** in 436 seconds: 23 PASS, 0 FAIL, 4 SKIP, 1 NOT_RUN.

| What | Result |
|---|---|
| `install.ps1` into a folder of its own, uninstall, PATH of the user unchanged | PASS |
| Go tests, 12 packages, end-to-end ones with the installed binary and with 0.2.2 included | 357 PASS (subtests counted), 0 FAIL, 2 not run (below) |
| Tests of the Lite tracker, first time on Windows, started by `tests/windows-kit/lite.py`, which adapts the test process and not the tracker | 30 PASS, 3 SKIP |
| Micro in a project of a subdirectory with a space and an accent in the path, a worktree refused, a plan approved by 0.2.2 refused until a listed person approves | PASS |
| Source left as it was | PASS |

`exit 2` of NATIVE is the code of `run-native.ps1` for "no failure, something skipped".

## Not run

| Test | Reason |
|---|---|
| `TestE2EExistingProjects` (NOT_RUN) | the package holds no existing project, by the owner's choice |
| `TestDetectReadsNoContentAndRunsNoCode` (SKIP) | POSIX permissions and shell |
| Lite, concurrent writer (SKIP) | probe made with POSIX `flock` |
| Lite, names outside ASCII (SKIP) | the test is turned off on Windows, where names of files are always Unicode; it also covers accented branches and folders, which exist there (below) |
| Lite, unreadable live work (SKIP) | removing the read permission has no effect there |
| `TestVerifySignalKillsTheCommandTree` | not built for Windows (`//go:build !windows`), so not in the counts |

## What this run does not show

- arm64; Smart App Control turned on; a machine without Developer Mode; `install.ps1 -AddToPath`; an existing project.
- Lite with accented branches and folders. The Go CLI was tried in folders with an accent, not on a branch with one.
- The settings of the user and a real Go toolchain: the package runs with a HOME and a Git configuration of its own, and with a stand-in for `go.exe` that the tests look for and never start.
- H2 (Python of the Microsoft Store) and I1 (`core.fsmonitor`) did not appear, but the results do not say whether the machine has those settings: both stay open.
- In `commands.log` the accents in the output of `axiom` are wrong (`caff├¿`): PowerShell 5.1 reads UTF-8 with code page 850 when the kit records it. The paths are right, as the checks on them passed.
