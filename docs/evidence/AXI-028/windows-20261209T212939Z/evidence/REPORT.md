# Axiom Windows validation - AXI-026 / AXI-027 / AXI-028

Commit `bb7cec5cff9790b120c5dfe936dabea4e7bb3df8` - Windows 11 Pro 10.0.26300 amd64, Git 2.54.0, PowerShell 5.1, Developer Mode on, Smart App Control Off, not elevated.
Run 2026-12-09T21:24:14Z - 21:28:58Z by Claude Code (claude-opus-5-5).

## Checks

| ID | Status | Reason |
|---|---|---|
| V0-ENV | PASS | not elevated, amd64, git 2.54 >= 2.31, PS 5.1 present, override ok, fsmonitor unset |
| V0-INTEGRITY | PASS | 38 files, `Bad` empty before and after |
| V0-UNBLOCK | PASS | no errors |
| V0-BUNDLE | PASS | both bundles `Match` True |
| V0-CLONE | PASS | Axiom at `$C`/`$T`, Gatling on `main` at `$G` |
| W028-INSTALL | PASS | exit 0, expected output lines, Installed = Dist hash, `version` reports 0.0.0-dev+bb7cec5cff97 / windows |
| W026-MICRO | PASS | all 12 Micro tests PASS (symlink tests ran, no SKIP) |
| W027-REPLACE | PASS | 3 Replace tests + TestInitPartialFailureRollsBack PASS |
| W027-RERUN | PASS | init rollback 20/20 PASS, exit 0 |
| W028-E2E | PASS | NewProject + ExistingProjects PASS, incl. `TestE2EExistingProjects/gatling` |
| W028-E2E-RERUN | PASS | 3/3 new, 3/3 existing, 0 fail, exit 0 |
| W-SUITE | PARTIAL | 138 pass, 0 fail, 1 allowed SKIP; runner exit 2 |
| W-CLEAN | PASS | clone diff, Gatling diff and clone status all empty |
| W028-UNINSTALL | PASS | exit 0, prefix removed |

## Aggregates

| Task | Windows | macOS |
|---|---|---|
| AXI-026 | PARTIAL | BLOCKED (nessuna macchina macOS disponibile) |
| AXI-027 | PARTIAL | BLOCKED |
| AXI-028 | PARTIAL | BLOCKED |

All three are PARTIAL only because of W-SUITE's single allowed SKIP. No FAIL, no BLOCKED.

## SKIPs

- `TestDetectReadsNoContentAndRunsNoCode` (internal/project): "relies on POSIX permissions (chmod 0) and a POSIX sh hook path". Listed as allowed.

## Deviations

- The package was run from a mapped SMB share (`Y:`), not a local folder. Clones, prefix and test working directories were local, under `%USERPROFILE%\axiom-winval-work`. Integrity was clean afterwards.
- The previous `axiom-winval-work` was renamed to `axiom-winval-work-20261209T212431Z`, as prescribed.
- No PATH redaction was needed and no helper workaround was used.
