//go:build windows

package store

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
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
	// Seed one byte when the file is empty: LockFileEx on an empty region may fail.
	st, err := h.Stat()
	if err != nil {
		return fmt.Errorf("stat lock file: %w", err)
	}
	if st.Size() == 0 {
		if _, err := h.WriteString("0"); err != nil {
			return fmt.Errorf("seed lock file: %w", err)
		}
	}
	if _, err := h.Seek(0, 0); err != nil {
		return fmt.Errorf("seek lock file: %w", err)
	}
	// lpOverlapped is mandatory: it carries the lock offset (0). A NULL pointer made
	// LockFileEx read address 0x10 and crash (AXI-005 native failure, D008).
	ol := new(syscall.Overlapped)
	r, _, err := lockFileEx.Call(h.Fd(), uintptr(lockFlags), 0, 1, 0, uintptr(unsafe.Pointer(ol)))
	if r == 0 {
		return fmt.Errorf("another writer holds the lock or locking failed: %w", err)
	}
	return nil
}

func unlockFile(h *os.File) error {
	if _, err := h.Seek(0, 0); err != nil {
		return fmt.Errorf("seek lock file: %w", err)
	}
	ol := new(syscall.Overlapped) // same region as lockFile: offset 0, one byte
	r, _, err := unlockFileEx.Call(h.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(ol)))
	if r == 0 {
		return fmt.Errorf("unlock: %w", err)
	}
	return nil
}
