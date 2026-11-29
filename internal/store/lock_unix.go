//go:build !windows

package store

import (
	"fmt"
	"os"
	"syscall"
)

func lockFile(h *os.File) error {
	if err := syscall.Flock(int(h.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("another writer holds the lock or locking failed: %w", err)
	}
	return nil
}

func unlockFile(h *os.File) error {
	if err := syscall.Flock(int(h.Fd()), syscall.LOCK_UN); err != nil {
		return fmt.Errorf("unlock: %w", err)
	}
	return nil
}
