# M3-COMPAT — follow-ups (AXI-024, DEEP review 2026-12-09)

AXI-024 DONE: native Windows at 18243be (runner PARTIAL accepted by the owner, only POSIX skip), macOS BLOCKED by owner decision. Native macOS proof remains mandatory before the cross-platform release.

- P2 non-blocking: `native-validation.md` cites the AXI-012 evidence of the same run as "recorded on the AXI-012 branch"; the recording happens with the resumption of AXI-012 (docs/evidence/AXI-012/).
- P3: section "Expected result" of `native-validation.md` outdated ("with Developer Mode everything PASS"): on Windows the best possible result is PARTIAL because of `TestDetectReadsNoContentAndRunsNoCode`.
- P3: `tools/winval.ps1` and `manifest.json` of the validation package are neither in the zip nor in the repository; the committed raw logs nonetheless allow re-verification.
- P3: Windows variant of `TestDetectReadsNoContentAndRunsNoCode` ("no hook executed").
- P3: `symlinkOrSkip` in `TestSubmitRejectsInvalidEvidenceAndHeads` precedes the case table.
- P3 (already known): label "another writer holds the lock" for every `LockFileEx` error; race on the first creation of the lock file.
