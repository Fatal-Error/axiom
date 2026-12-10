# AXI-005 — Atomic persistence and lock — evidence

Date: 2026-11-29 · Branch: axiom/m1-core · Base: 0bdf289 (AXI-004)

## Commands run and results

| Command | Result |
|---|---|
| `go build ./...` + `go vet ./...` (GOTOOLCHAIN=local GOFLAGS=-mod=readonly) | exit 0 |
| `go test -race ./...` | PASS domain + store (race detector active, Linux x86_64) |
| `go test -count=2 ./...` | PASS |
| `GOOS=windows go build ./...` / `GOOS=darwin go build ./...` | exit 0 (cross-compilation only; no native run) |

## Concurrency and recovery tests (internal/store/lock_test.go)

- Real multi-process: 6 worker child processes, non-blocking lock — 1 success + 5 lock-contention, final file valid JSON, no leftover .tmp, valid backup. Mutual exclusion demonstrated; writers serialize.
- CAS: stale expect-revision rejected ("revision is 2, expected 1").
- Primary checkout: worktree refuses AcquireLock ("primary checkout" required).
- Symlink alias: lock via a symlinked path works; second writer on the same common dir refused.
- Backup/recovery: tasks.json.bak created before the replace; corrupted main file → Load fails with a clear error, backup intact; restore from backup → valid.

## R13 (documented recovery)

Before each atomic replace, the current file is copied to `tasks.json.bak`. If the process dies between temp-write and rename, tasks.json stays unchanged (atomic rename); if the process dies while writing the backup, the save aborts without touching tasks.json. Manual restore: `cp tasks.json.bak tasks.json` (documented in docs/evidence/AXI-005/persistence-evidence.md and to be reported in HANDOFF).

## R1/R15 (Windows lock) — NOT VERIFIED natively

POSIX lock tested (flock, non-blocking). Windows lock: kernel32 `LockFileEx`/`UnlockFileEx` via stdlib `syscall.NewLazyDLL` (zero external dependencies; raw Win32 handle from `os.File.Fd()`, flags FAIL_IMMEDIATELY|EXCLUSIVE_LOCK=3) but **not run on native Windows** — cross-compilation only. They remain explicitly open; AXI-009 must report the real Windows proof or declare the gap.

### Rev 32 (round 3, sartre/lorentz-subagent)

Findings fixed: gitOut sanitizes the child environment (GIT_* removed) — worktree refusal cannot be bypassed via a GIT_DIR leak (dedicated test); syncDir platform-split (unix fsync dir, windows documented no-op — os.File.Sync on a directory handle fails on Windows); backup written atomically (temp+fsync+rename); package-level crash hook var (TestCrashAfterTempWrite) instead of an env var; R1/R15 doc updated to kernel32.

Tests: `go test -race -count=2 ./...` PASS; GOOS=windows go build OK (cross-compilation only — AC02 remains open).

## Limitations and blockers

- Linux x86_64 only for runtime tests; native Windows/macOS not verified (R1/R15).
- No Go write command exposed in the CLI yet: the store is covered by unit/integration tests; operational use remains with the Python bootstrap until cutover (AXI-009).

## Rework after CHANGES_REQUESTED (sartre-subagent — superseded by Rev 32; historical)

Findings fixed: Windows lock rewritten via kernel32 LockFileEx/UnlockFileEx (raw Win32 handle, flags FAIL_IMMEDIATELY|EXCLUSIVE_LOCK=3; msvcrt.Locking removed — wrong constants and wrong fd); real mid-save crash test (package-level hook TestCrashAfterTempWrite → exit 3, tasks.json unchanged, backup intact); directory fsync post-rename and post-backup; chmod verified; backup with original mode + fsync; Release error propagated in Write; gitOut captures stderr; multi-process test asserts final revision == 1 + successes.

Tests: `go test -race -count=2 ./...` PASS; GOOS=windows go build OK (cross-compilation only). AC02 remains NOT_RUN/FAIL: no native Windows proof available in this environment — R1/R15 remain open, not turned into PASS.

### Rev 26 (second sartre-subagent round — superseded by Rev 32; historical)

Findings fixed: unlockFileEx called with 5 arguments (HANDLE, dwReserved, nLow, nHigh, lpOverlapped); seed byte restored for an empty lock file; syncDir propagates Sync/Close errors (dir fsync post-backup and post-rename verified); backup mode enforced via chmod post-write; crash hook documented as test-only (TestCrashAfterTempWrite, never set outside tests; leaves orphan tmp files ignored by Load). Tests: `go test -race -count=2 ./...` PASS; GOOS=windows go build OK (cross-compilation only — AC02 remains open).

### Review notes (raman-subagent, round 4)

sanitizedEnv strips all `GIT_*` variables (broader than repo-discovery overrides): security trade-off — an operator relying on GIT_CONFIG_GLOBAL/GIT_CONFIG_PARAMETERS would see lock acquisition fail with "cannot resolve git directories". Defensible and documented; keep as-is.
