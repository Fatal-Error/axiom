//go:build windows

package store

import (
	"fmt"
	"os"
	"syscall"
)

var (
	kernel32     = syscall.NewLazyDLL("kernel32.dll")
	lockFileEx   = kernel32.NewProc("LockFileEx")
	unlockFileEx = kernel32.NewProc("UnlockFileEx")
)

// LockFileEx flags: LOCKFILE_FAIL_IMMEDIATELY | LOCKFILE_EXCLUSIVE_LOCK.
const (
	lockFileFailImmediately = 1
	lockFileExclusiveLock   = 2
	lockFlags               = lockFileFailImmediately | lockFileExclusiveLock
)

// Lock one byte at offset 0 of the raw Win32 handle. Go's os.File.Fd() returns
// the kernel-level HANDLE on Windows, which is exactly what LockFileEx expects —
// unlike msvcrt.Locking, which expects a CRT fd index that Go does not expose.
func lockFile(h *os.File) error {
	r, _, err := lockFileEx.Call(h.Fd(), uintptr(lockFlags), 0, 1, 0, 0)
	if r == 0 {
		return fmt.Errorf("another writer holds the lock or locking failed: %w", err)
	}
	return nil
}

func unlockFile(h *os.File) error {
	r, _, err := unlockFileEx.Call(h.Fd(), 0)
	if r == 0 {
		return fmt.Errorf("unlock: %w", err)
	}
	return nil
}
