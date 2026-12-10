# AXI-027 — Windows robustness of atomic replacements

## Observation (AXI-017 evidence, 2026-12-09T17:32Z)

In the native Windows suite (Windows 11, NTFS, `%TEMP%`), `TestInitPartialFailureRollsBack` failed once:

```
rename …\005\.axiom\.axiom-tmp-3958862438 …\005\.axiom\manifest.json: Access is denied.
```

The file is `docs/evidence/AXI-017/windows-20261209T173513Z/evidence/native/results/axiom-internal-project.test.exe.log`. The 5 isolated reruns are all PASS. `init` rolled back the work from its own journal, as expected.

## Analysis

- **On Windows, `os.Rename` uses `MoveFileEx(MOVEFILE_REPLACE_EXISTING)`.** The call fails with `ERROR_ACCESS_DENIED` (5) or `ERROR_SHARING_VIOLATION` (32) if another process holds the destination open without `FILE_SHARE_DELETE`. Antivirus, indexer and backup open freshly written files this way, for brief moments. On POSIX `rename` also replaces an open file, so the case does not exist.
- **The `manifest.json` path** is used by a single test, in its own temporary directory. A handle left open by Axiom would make the failure deterministic, and the 5 isolated reruns rule that out. What remains is an external, transient handle.
- **The code did not tolerate this condition at any replacement point:**
  - backup and save of `tasks.json` (`internal/store/save.go`): every tracker write;
  - files managed by `init`, including rollback and recovery (`internal/project/init.go`);
  - `verify` approvals (`internal/verify/verify.go`).

  On Windows any writing command could therefore fail intermittently. The state nonetheless stayed intact: the replacement is atomic, CAS prevents lost writes, `init` has rollback.

**Result:** robustness defect confirmed in the code. The condition is reproduced deterministically by the Windows test below. Confirmation that this is indeed the cause observed on Windows will come from the native AXI-028 package, which runs the reproduction check.

## Fix

`store.Replace(tmp, path)` (`internal/store/replace.go`) replaces `os.Rename` at the four points listed above:
- On Windows, `ERROR_ACCESS_DENIED` and `ERROR_SHARING_VIOLATION` are retried with backoff (from 1 ms to 100 ms) for at most `ReplaceTimeout` (2 s). Any other error is returned immediately.
- On POSIX `Replace` is equivalent to `os.Rename`.

Unchanged guarantees:
- the rename is all or nothing: a retry never leaves the destination partial or missing;
- if the timeout expires, the destination stays as it was and the temporary file is left to the caller, which removes it (`defer os.Remove`);
- exclusive creation (`PublishNew`, hard link) and `init`'s rollback journals do not change;
- the tracker lock and CAS still surround the whole write.

## Tests

| Test | Platform | What it proves |
|---|---|---|
| `TestReplaceSwapsContentAndFailsFastOnPermanentErrors` | all | The replacement succeeds. A permanent error (missing source) is not retried and leaves the destination intact. |
| `TestReplaceWaitsOutATransientHandleOnTheTarget` | Windows | A handle on the destination without `FILE_SHARE_DELETE` reproduces the condition: the check verifies that `os.Rename` fails with the transient error. Once the handle is released after 300 ms, `Replace` succeeds. |
| `TestReplaceGivesUpWithTargetIntact` | Windows | If the handle is never released, `Replace` gives up within the timeout, with destination and temporary file intact. |

## Linux runs (2026-12-09, Go 1.27.4)

| Command | Exit |
|---|---|
| `gofmt -l internal cmd` | 0 (no output) |
| `go vet ./...`, `GOOS=windows go vet ./...`, `GOOS=darwin go vet ./...` | 0 |
| `GOOS=windows go test -c ./internal/store` (compilation of the Windows tests) | 0 |
| `go test -race -count=1 ./...` | 0 (9 packages ok) |

The two Windows tests cannot run on Linux. Their native run is in the single AXI-028 package; until then it is not claimed.
