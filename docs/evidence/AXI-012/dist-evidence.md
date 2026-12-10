# AXI-012 — CLI distribution and installer — evidence

Branch `axiom/m2-dist`. Code: `scripts/dist.py`, `install/install.sh`, `install/install.ps1`, `axiom version` command (`cmd/axiom/main.go`), tests `tests/test_dist.py`. Contract: docs/CLI-CONTRACTS.md, section "Distribution and installer".

## Linux (x86_64, local Go 1.27.4) — run

| Command | Result |
|---|---|
| `python3 tests/test_dist.py -v` | 3/3 OK (23 s) |
| `scripts/dist.py` twice with the same version (linux/amd64, windows/amd64, darwin/arm64) | identical `SHA256SUMS`: reproducible build |
| `file` on the binaries | static ELF x86-64; PE32+ console x86-64; Mach-O 64-bit arm64 (PIE) |
| `go test -race -count=1 ./...`, `go vet ./...`, `gofmt -l` | OK |
| `python3 scripts/verify.py` | 2/2 PASS |

`tests/test_dist.py`:
- `test_build_all_targets_with_checksums`: 6 targets, every hash in `SHA256SUMS` matches, correct executable format per OS (ELF/MZ/Mach-O), installers and `VERSION` included; an existing `--out` is refused.
- `test_install_upgrade_uninstall_in_user_prefix`: installation in `$HOME/.local/bin` without privileges, `axiom version` reports the build version, reinstallation without leftover temporary files, `XDG_BIN_HOME` honored, uninstallation that leaves the user's bin directory, harmless second uninstallation.
- `test_refusals_leave_everything_untouched`: tampered binary (checksum), root (simulated), relative prefix, foreign file with the same name (neither replaced nor removed), symlink in place of the binary (never followed, target intact).
- In every test the current directory is a Git repository whose tree (`.git` included) is verified identical byte for byte at the end: **installation and uninstallation do not touch repositories** (AC01).

## Windows and macOS — to be run natively by the owner

`install.ps1` was not run: this machine has no PowerShell and there are no Windows/macOS machines. The macOS build is verified (Mach-O arm64 and amd64 produced and reproducible); the native smoke is not.

Procedure (from the distribution built with `scripts/dist.py`, copied to the machine; no download):

Windows (non-elevated user PowerShell, cwd inside any Git repository):
1. `git status --porcelain` and `(Get-ItemProperty HKCU:\Environment).Path` → note them down. Repeat steps 2–6 also with a user PATH of **a single entry** (typical case of a new user: `%USERPROFILE%\AppData\Local\Microsoft\WindowsApps`).
2. `powershell -ExecutionPolicy Bypass -File <dist>\install.ps1 -AddToPath` → exit 0, `installed ...\Programs\Axiom\axiom.exe`.
3. New terminal: `axiom version` → JSON with the distribution version; `(Get-ItemProperty HKCU:\Environment).Path` contains the prefix.
4. Tamper with a copy of the distribution (append a byte to `windows-amd64\axiom.exe`) and rerun with `-Dist <copy>` → exit 1, `checksum mismatch`.
5. From an elevated PowerShell: `install.ps1` → exit 2, `refusing to run elevated`.
6. `install.ps1 -Uninstall` → `removed ...`, entry removed from the user PATH, directory removed; `(Get-ItemProperty HKCU:\Environment).Path` identical to the value from step 1 (entries separated by `;`, no concatenation).
7. `git status --porcelain` identical to step 1.

macOS (Terminal, normal user, cwd in a Git repository): `sh <dist>/install.sh` → installed in `~/.local/bin/axiom`; `~/.local/bin/axiom version`; `sh <dist>/install.sh --uninstall`; or directly `python3 tests/test_dist.py -v` with local Go.

Record commands, exit codes, commit SHA and version in this file.

## Independent pre-review (before the native smoke)

Fresh-context STANDARD reviewer on 539ace5: CHANGES_REQUESTED, fixed before handing over to the owner.
- P1 `install.ps1`: a user PATH with a single entry came back as a string (`return @(...)` unrolled) and `-AddToPath` concatenated the two entries. Fixed with `@(Get-UserPathEntries)`; dedicated step in the Windows smoke (not runnable here).
- P2 distribution built on Windows unusable on Linux/macOS (CRLF in `install.sh` and `SHA256SUMS`). Fixed: `*.sh text eol=lf`, `VERSION`/`SHA256SUMS` written in LF, `install.sh` tolerates CRLF; test `test_distribution_built_on_windows_installs`.
- P3 fixed: hash computed on the installed copy (both installers), `sha256sum` from stdin (paths with backslashes), duplicate targets, `--out` file, message for a relative `XDG_BIN_HOME`, 32-bit PowerShell on 64-bit Windows, drive-relative prefix, `Test-Axiom` run from `%SystemRoot%`, test for a missing entry in `SHA256SUMS`. Documented: reproducibility only with the same toolchain and environment; Axiom binary without `version`; difference on the empty directory.
- P3 open: EXIT trap not run by dash on SIGINT (harmless temporary file in the prefix); `%VAR%` entries equivalent to the prefix not recognized; no Go unit test of `axiom version` and `tests/test_dist.py` is not in `scripts/verify.py` (requires Go).

## Limitations

- Unsigned binaries (Authenticode/notarization): signing and publication require the owner's decisions and credentials. darwin/arm64 receives the Go linker's ad-hoc signature; files downloaded from the Internet would be quarantined (not applicable to the local copy).
- The Go tracker's Windows lock has known defects (D008, AXI-024): the Windows smoke verifies the installer and `axiom version`, not the tracker.

## First native Windows run (2026-12-09, commit 73882c7) — FAIL

Package `axiom-windows-validation-20261208` run by an agent on the owner's machine (Windows 11 Pro 10.0.26300 amd64, Windows PowerShell 5.1.26100, non-elevated user). Evidence `axiom-windows-evidence-20261209T141652Z.zip`, SHA-256 `7663a65aa72b601b1aadd7081e1128bdc4324c1e66c3c8dd82f16be1c2ed70de` (verified); common files in `docs/evidence/AXI-024/windows-20261209/` (`summary.json`, `REPORT.md`, `commands.log`, `steps/`, `ZIP-CONTENTS.sha256`), AXI-012 files verbatim in `windows-20261209/`. Excluded because they contain the owner's full user PATH: `user-path-backup.json`, `path-restored.json`, `V012-A-PATH.json`, `V012-A-UNINSTALL.json` (and `final-state.json`); verifiable through `ZIP-CONTENTS.sha256` and the owner's zip.

AXI-012 Windows result: **FAIL**; macOS BLOCKED.
- FAIL: V012-A-INSTALL, A-PATH, A-NEWTERM, A-REINSTALL, TAMPER (exit 1 but `not found` instead of `checksum mismatch`), FOREIGN (install: `not found` instead of `not Axiom`), A-UNINSTALL (nothing installed), B-INSTALL, B-PATH, B-NEWTERM. All for the same cause.
- PASS: V012-REL-PREFIX, V012-ELEVATED (run by the owner, exit 2 `refusing to run elevated`), A-UNINSTALL-AGAIN, B-UNINSTALL (vacuous), PATH-RESTORED, REPO (repository intact, AC01).
- Validator diagnostics (`windows-20261209/DIAG-dist-default.json`): with an explicit `-Dist`, or with current directory = distribution, installation and uninstallation succeed and the installed hash matches the distribution.

**Cause.** `install.ps1` declared `[CmdletBinding()]` and `param([string]$Dist = $PSScriptRoot, ...)`. In Windows PowerShell 5.1 `$PSScriptRoot` is empty in the `param()` default of an advanced script launched with `-File` (probe: empty with `[CmdletBinding()]`, set without it; always set in the body). The empty `$Dist` was then resolved against the current directory: the documented flow (current directory inside a repository) always failed. The Linux tests could not detect it (no PowerShell here).

**Fix.** `$Dist` without a default in `param()`; in the body, after `param()`, `if (-not $Dist) { $Dist = $PSScriptRoot }`. `[CmdletBinding()]` and explicit `-Dist` unchanged (an explicit relative path is still resolved against the current directory). Contract updated in docs/CLI-CONTRACTS.md.

**Other PowerShell scripts.** Versioned: `install/install.ps1` and `tests/native/run-native.ps1` (AXI-024); in the validation package `tools/winval.ps1` and the `steps/*.ps1`. Only `install.ps1` used `$PSScriptRoot` in a `param()` default; the others use it in the body (`run-native.ps1`: `$here = $PSScriptRoot`, run successfully on the same machine). No similar defect.

**Regression tests** (`tests/test_dist.py`, 7/7 OK on Linux):
- `PowerShellScripts.test_no_script_location_in_param_defaults`: no versioned `*.ps1` script uses `$PSScriptRoot`, `$PSCommandPath` or `$MyInvocation` in `param()` defaults; fails on `install.ps1` at 73882c7 (verified), passes with the fix.
- `PowerShellScripts.test_check_detects_the_original_defect`: the check recognizes the original defective fragment and accepts the fixed one.
- `Dist.test_install_from_another_directory`: `install.sh` invoked with a relative path from a directory other than the distribution installs and uninstalls.
- Native proof: the new Windows validation package (AXI-012 only) repeats all V012-* and adds V012-CWD-REL (relative script, current directory different from the distribution) and V012-CWD-OTHER (current directory and prefix with a space and a non-ASCII letter), both without `-Dist`.

## Independent review of the fix and the new package (2026-12-09)

Fresh-context STANDARD reviewer (`standard-reviewer-axi012-fix-1`) on 7cd0919..73a5de1 and on the package `axiom-windows-validation-20261209-axi012`: **APPROVED**, no P0/P1/P2. Verified: tests 7/7, verify 2/2, go vet/test, the static test detects the defect at 73882c7, distribution rebuilt with identical `SHA256SUMS`, package references, bundle, zip = directory. Windows/macOS execution not verifiable here.

P3 follow-ups (non-blocking, approved code and package not modified):
- P3-1: the static check also analyzes the scripts copied into the evidence (`docs/evidence/**/*.ps1`); better to exclude `docs/evidence/`.
- P3-2: in the prompt the step `24-axi012-cwd` (§3.3) precedes `23-axi012-repo` (§3.4); independent steps, reading order only.
- P3-3: the tolerance for mis-decoded non-ASCII characters applies only with `profile_non_ascii`; V012-CWD-OTHER uses "è" in the prefix (hash and `PrefixRemoved` are decisive anyway).
- P3-4: explicit relative `-Dist` not exercised natively; with an empty `$PSScriptRoot` (execution via `iex`/pipe, outside the supported flow) no explicit error.

## New Windows validation package (AXI-012 only)

`.build/windows-validation/axiom-windows-validation-20261209-axi012.zip` (ignored by Git), SHA-256 `90c71c2401af099e5135e358e5bdbb8735a8a30f8e4f0d6faca9c4673ef7fea6`, also in the `.zip.sha256` next to it. Commit under test 73a5de1bdf134692f2e167a72c2ff12f35bba0a5, distribution `axiom-73a5de1bdf13` (`0.0.0-dev+73a5de1bdf13`) rebuilt from a clean checkout; bundle with `main` and `axiom/m2-dist`; prompt `WINDOWS-VALIDATION.md` and helper `tools/winval.ps1` derived from the reviewed package of 2026-12-08 (AXI-024 removed: already validated, code unchanged). macOS remains BLOCKED.

## Second native Windows run (2026-12-09, commit 73a5de1) — PASS

Package `axiom-windows-validation-20261209-axi012` run by an agent on the owner's machine (Windows 11 Pro 10.0.26300 amd64, Windows PowerShell 5.1.26100, non-elevated user, Smart App Control Off), 15:00–15:06 UTC. Evidence `axiom-windows-evidence-20261209T150703Z.zip`, SHA-256 `5db662c8f39e349a92350155093e95d1179efbc49f91aac5b6af0fc83e1dd9be` (verified against the `.zip.sha256`; `testzip` without errors, no path outside the extraction folder, extraction with `python3 -I`). Distribution `axiom-73a5de1bdf13` (`0.0.0-dev+73a5de1bdf13`); bundle with `main` 5ac453e and `axiom/m2-dist` 73a5de1.

**Completeness.** 51 files; `summary.json` lists 24 checks (18 mandatory), every cited evidence file exists, `open_questions` empty. Checked with a script on the 18 mandatory ones: all **PASS**. V012-A-INSTALL, A-PATH, A-NEWTERM, A-REINSTALL, TAMPER (exit 1 `checksum mismatch`), REL-PREFIX (exit 2), FOREIGN (exit 1 `not Axiom`), ELEVATED (run by the owner, exit 2 `refusing to run elevated`), A-UNINSTALL, A-UNINSTALL-AGAIN, B-INSTALL, B-PATH (single-entry PATH, P1 absent), B-NEWTERM, B-UNINSTALL, PATH-RESTORED (user PATH identical to the backup), CWD-REL and CWD-OTHER (`$PSScriptRoot` regression absent, also with a space and `è`), REPO (`repo-diff.txt` empty: **AC01**). Procedural deviations only (step order, additional read-only checks), listed in `summary.json`.

**Copy in the repository.** It is in `windows-20261209T150703Z/`, without personal data. List of modified files: `REDACTED.txt`, 20 files. The changes are of two kinds:
- the Windows user name in profile paths is replaced by `<user>`;
- the 8 values with the full user PATH are replaced by `<redacted: user PATH, N entries>`. The affected files are `user-path-backup.json`, `path-restored.json`, `V012-A-PATH.json`, `V012-A-REINSTALL.json`, `V012-A-UNINSTALL.json`, `V012-A-UNINSTALL-AGAIN.json` and `final-state.json`.

The booleans computed on the machine remain unchanged: `EntriesEqualOriginalPlusPrefix`, `PrefixCount`, `Restored`. `ZIP-CONTENTS.sha256` reports the hashes of the **original** files, so integrity remains verifiable on the zip kept by the owner; the redacted files have different hashes. The original zip is not versioned.

**Code.** Between 73a5de1 and the submitted head only `docs/` and `tasks.json` change, including the merge of main: `git diff --stat 73a5de1 HEAD -- . ':!docs' ':!tasks.json'` is empty.

**AC02 result.** Windows smoke **PASS**, Linux smoke **PASS** (Linux section), macOS build verified (reproducible Mach-O arm64/amd64). Native macOS smoke **BLOCKED**: there is no macOS machine and it was neither run nor considered passed. The criterion allows it as "recorded or blocked"; the owner confirmed the block on 2026-12-09. The macOS proof remains mandatory before the multi-platform release (AXIOM-SPEC).
