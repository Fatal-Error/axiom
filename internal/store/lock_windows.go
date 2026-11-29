//go:build windows

package store

import (
	"fmt"
	"os"
	"syscall"
)

var msvcLocking = syscall.NewLazyDLL("msvcrt.dll").NewProc("Locking")

const (
	lkNBLK = 1 // LK_NBLCK: non-blocking exclusive lock, fails immediately if held
	lkUNLK = 2 // LK_UNLCK
)

// Windows requires the locked region to be within a seekable file; mirror the
// bootstrap Python behavior: seed one byte when the file is empty.
func lockFile(h *os.File) error {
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
	r, _, err := msvcLocking.Call(h.Fd(), lkNBLK, 1)
	if r != 0 {
		return fmt.Errorf("another writer holds the lock or locking failed: %w", err)
	}
	return nil
}

func unlockFile(h *os.File) error {
	if _, err := h.Seek(0, 0); err != nil {
		return fmt.Errorf("seek lock file: %w", err)
	}
	r, _, err := msvcLocking.Call(h.Fd(), lkUNLK, 1)
	if r != 0 {
		return fmt.Errorf("unlock: %w", err)
	}
	return nil
}
