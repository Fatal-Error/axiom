# AXI-028-AC02 — Single native Windows validation package

Package `axiom-windows-validation-20261209-axi028.zip` (not versioned, in `.build/windows-validation/`):

| Item | Value |
|---|---|
| Zip | SHA-256 `591dbdb1b4e3c3b83ef289edf46e5f03719d7e263a54151590d96900232a07d4`, 39 files |
| Package `SHA256SUMS` | `c54d2e6b4c74fb5ce181d6763ecb77ce679ce114a0fd26298c5b8ad35074a9e2` (38 entries: every file except itself, including `dist/axiom-bb7cec5cff97/SHA256SUMS`; verified with `sha256sum -c`) |
| Commit under test | `bb7cec5cff9790b120c5dfe936dabea4e7bb3df8`, tree `6218982a0b739d95fa8ff424a615c704ab2d2105` |
| `repo/axiom.bundle` | `main` `33a3b4b`, `axiom/m6-gate` `bb7cec5` |
| `repo/gatling.bundle` | same file as the AXI-017 package (SHA-256 `347dab90…86d4`), `main` `96c7632` |
| Distribution | `dist/axiom-bb7cec5cff97`: `windows-amd64/axiom.exe` `2c2af359…42ed6`, `windows-arm64/axiom.exe` `097e7410…9842`, identical to the build of the distribution tested on Linux (reproducible build) |
| Test binaries | `native/windows-{amd64,arm64}`: 10 binaries each (including `axiom-e2e.test.exe`), hashes in the `manifest.json` files |
| Instructions | `WINDOWS-VALIDATION.md` + `tools/winval.ps1` (helper from the AXI-017 package, references updated) |

Scenarios, the same as AC01:
- installation from the distribution into an isolated prefix and `version`;
- full suite of the native test binaries, including the Micro (AXI-026) and atomic replacement (AXI-027) tests;
- E2E acceptance test with the installed binary: new project and copy of Gatling, Macro and Micro, concurrent micro-tasks from distinct processes;
- targeted reruns: `TestInitPartialFailureRollsBack` ×20, which failed intermittently before AXI-027, and E2E ×3;
- check that the checkout and the Gatling source stay intact;
- uninstallation.

Aggregates for AXI-026, AXI-027 and AXI-028; macOS declared BLOCKED.

Windows result: run on 2026-12-09, see the section "Native Windows run" at the end (it was NOT_RUN at the first submit).

Round 2 (DEEP review round 1 APPROVED with a non-blocking P2): the package `SHA256SUMS` omitted `dist/axiom-bb7cec5cff97/SHA256SUMS` (a file corrupted in transit would have given FAIL instead of BLOCKED). Regenerated excluding only `./SHA256SUMS` and the zip rebuilt; the rest of the package is unchanged. The round 1 zip is kept as `axiom-windows-validation-20261209-axi028-r1.zip`: it must not be used.

## Native Windows run (2026-12-09) — run

The package `axiom-windows-validation-20261209-axi028.zip` (the round 2 one) was run by a Claude Code agent on the owner's machine, from 21:24:14Z to 21:28:58Z. The returned evidence is `axiom-windows-evidence-20261209T212939Z.zip`, SHA-256 `b93527af7efb96be9e5a8102da2c41292c9eef669ba213d152f485b4b9dfc725`, verified against the attached `.sha256`.

The copy is in `windows-20261209T212939Z/`:
- all the files in the zip;
- `ZIP-CONTENTS.sha256` with the hashes of the 42 original files;
- `REDACTED.txt` with the 8 redacted files: Windows user name → `<user>`, address and name of the SMB share → `<host>` and `<share>`;
- no other byte changed.

The user PATH does not appear in the evidence. The logs are versioned despite the `*.log` rule.

**Machine.** Windows 11 Pro 10.0.26300 amd64, PowerShell 5.1.26100, Git 2.54.0, non-elevated user, Developer Mode on, Smart App Control off (`machine.json`).

**Clone.** From the bundle at `bb7cec5cff9790b120c5dfe936dabea4e7bb3df8` (tree `6218982a`). Gatling on `main` `96c7632`. Package integrity 38/38 before and after.

**Code unchanged.** The code under test is unchanged from `bb7cec5` to `main` `166e390`: `git diff --stat bb7cec5 166e390` on `cmd internal e2e templates tests scripts install.sh install.ps1 go.mod` is empty.

| Check | Original runner/agent result | Evidence |
|---|---|---|
| W028-INSTALL | PASS: exit 0; installed hash = dist = `2c2af359…42ed6`; `version` reports `0.0.0-dev+bb7cec5cff97` and `windows` | `evidence/cli/install.json` |
| W026-MICRO | PASS: 12/12 Micro tests, including the 3 with symlinks (no SKIP) | `evidence/native/outcomes.json`, `cmd-axiom` log |
| W027-REPLACE | PASS: 3 `Replace*` tests and `TestInitPartialFailureRollsBack` | `store` and `project` logs |
| W027-RERUN | PASS: `TestInitPartialFailureRollsBack` 20/20 | `evidence/rerun/` |
| W028-E2E | PASS: `TestE2ENewProject` and `TestE2EExistingProjects`, including `/gatling`, with Macro, Micro and concurrent micro-tasks | `e2e` log |
| W028-E2E-RERUN | PASS: 3/3 on the new project and 3/3 on existing projects | `evidence/rerun/counts.json` |
| W-SUITE | **PARTIAL**, exit 2: 138 pass, 0 fail, 1 skip | `evidence/native/runner-output.txt`, `evidence/native/results/report.json` |
| W-CLEAN | PASS: clone diff, Gatling source diff and clone status empty | `evidence/*-diff.txt`, `evidence/axiom-clone-status.txt` |
| W028-UNINSTALL | PASS: exit 0, prefix removed, user PATH not touched | `evidence/cli/uninstall.json` |

**Independent check by the coordinator (Linux).**
- The `--- PASS`/`--- FAIL`/`--- SKIP` counts in the 10 logs match `report.json`: 138/0/1.
- The only SKIP is `TestDetectReadsNoContentAndRunsNoCode` (`internal/project`), which uses POSIX permissions and an `sh` hook: it is the same structural SKIP as AXI-024.
- No panic and no 0xc0000005 in the logs.

**Original aggregates.** AXI-026, AXI-027 and AXI-028 are Windows **PARTIAL** and macOS **BLOCKED**. The runner results are preserved: no test was altered and no status was reclassified.

**Owner decision (2026-12-09).** The owner formally accepts PARTIAL as the Windows result, with the same precedent as AXI-024: it depends exclusively on the POSIX SKIP, not applicable to Windows.

**Documented deviation: SMB share.**
- The package was run from a mapped SMB network share (`Y:`, NTFS), not from a local folder as the instructions require.
- Clone, isolated prefix and test working folders were local, under `%USERPROFILE%\axiom-winval-work`. Test binaries and installer were run from the share.
- Package integrity was clean before and after, and the installed binary matches the dist byte for byte.
- Effect on the result: none. A rerun from a local folder was not requested.
- The previous `axiom-winval-work` was renamed, not deleted, as prescribed.

**macOS — BLOCKED.** No macOS machine is available (owner decision, as for AXI-024).

**AC02 mapping.** PASS with Windows PARTIAL accepted. The single package, the same scenarios as AC01 and the full suite were run natively. The result is recorded without unexecuted results; macOS is declared BLOCKED.
