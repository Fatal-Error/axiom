# AXI-005 AC02 — Windows native validation FAIL (2026-11-29)

Date: 2026-11-29 · Branch: main e4b033e · Package: .build/windows-validation/axiom-ac02-windows-validation.zip

## Result of the native Windows validation (AC02 package)

The cross-compiled Windows binary (GOOS=windows/amd64, from commit d0329b0, tree 3a6e2213) starts correctly and test enumeration via `-test.list=.` works. However:

- TestMultiProcessLockContention FAILS: none of the six workers manages to acquire the lock (exit code 2 = lock error for all workers).
- TestCASRejectsStaleRevision causes a native crash with Exception 0xc0000005 (STATUS_ACCESS_VIOLATION, read at 0x10) in the path cgocall → syscalln → Proc.Call → internal/store.lockFile (internal/store/lock_windows.go:41).
- The five subsequent tests are not run.

Relevant stack trace:

```text
runtime.cgocall
syscall.syscalln
syscall.SyscallN
syscall.(*Proc).Call
axiom/internal/store.lockFile
    internal/store/lock_windows.go:41
axiom/internal/store.AcquireLock
    internal/store/lock.go:74
axiom/internal/store.Write
    internal/store/save.go:22
axiom/internal/store.TestCASRejectsStaleRevision
    internal/store/lock_test.go:191
```

## Diagnostic hypotheses (documented, not confirmed)

Static analysis of the code (without native reproduction available in this environment — Linux x86_64, no Wine):

- The manual invocation `syscall.NewLazyDLL("kernel32.dll")` + `Proc.Call(h.Fd(), flags, 0, 1, 0, 0)` passes a literal `0` for the OVERLAPPED pointer: no typed structure, no guaranteed lifetime, undocumented layout. It is a fragile native call, not idiomatic compared to the typed APIs of `golang.org/x/sys/windows` (LockFileEx/UnlockFileEx with *Overlapped).
- The exception (read at 0x10) coincides with the offset of the Offset field in an OVERLAPPED structure — consistent with LockFileEx dereferencing lpOverlapped even when passed as NULL.
- The official signature (from x/sys, generated from the Windows headers): `LockFileEx(HANDLE hFile, DWORD dwFlags, DWORD dwReserved, DWORD nNumberOfBytesToLockLow, DWORD nNumberOfBytesToLockHigh, LPOVERLAPPED lpOverlapped)` and `UnlockFileEx(HANDLE hFile, DWORD dwReserved, DWORD nNumberOfBytesToUnlockLow, DWORD nNumberOfBytesToUnlockHigh, LPOVERLAPPED lpOverlapped)`.
- UnlockFileEx: called with 5 arguments (HANDLE, dwReserved=0, nLow=1, nHigh=0, lpOverlapped=0) — correct order and count, same fragility of the OVERLAPPED pointer.
- Not verified: the exact cause of the native exception could not be confirmed without a Windows machine or Wine; the hypothesis is documented as such.

## Decision (product owner, 2026-11-29)

The fix and native Windows validation are deferred to an agent operating directly on a native Windows machine. The Windows component of AXI-005 AC02 is transferred to the dedicated task AXI-024 (mandatory before release). Do not declare the failed Windows test PASS; the defect remains documented here and in DECISIONS.md (D008).
