package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"axiom/internal/domain"
)

// TestCrashAfterTempWrite simulates a crash after the temp write but before the
// rename. Test-only: never set outside tests.
var TestCrashAfterTempWrite bool

// Write runs action under the authoritative lock: load, CAS check, full
// validation, action, atomic save. No other writer may be active; worktrees
// are refused. The tracker is returned in its post-write (persisted) state.
func Write(root string, expectRevision *int, action func(t *domain.Tracker) error) (tr *domain.Tracker, err error) {
	return Update(root, expectRevision, nil, action)
}

// Update is Write with one escape hatch: tolerate may accept specific errors of
// the state found before the write (for example a requirements baseline the
// action is about to resync). The state written is always fully valid.
func Update(root string, expectRevision *int, tolerate func(domain.Error) bool, action func(t *domain.Tracker) error) (tr *domain.Tracker, err error) {
	root = filepath.Clean(root)
	lock, err := AcquireLock(root)
	if err != nil {
		return nil, err
	}
	defer func() {
		if rErr := lock.Release(); rErr != nil && err == nil {
			err = fmt.Errorf("release lock: %w", rErr)
		}
	}()

	t, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		return nil, err
	}
	if expectRevision != nil && *expectRevision != t.Revision {
		return nil, fmt.Errorf("revision is %d, expected %d", t.Revision, *expectRevision)
	}
	if errs := untolerated(domain.Validate(t, root), tolerate); len(errs) > 0 {
		return nil, fmt.Errorf("invalid state before write: %v", errs)
	}
	if err := action(t); err != nil {
		return nil, err
	}
	t.Revision++
	if errs := domain.Validate(t, root); len(errs) > 0 {
		return nil, fmt.Errorf("refusing to write an invalid state: %v", errs)
	}
	if err := saveAtomic(root, t, false); err != nil {
		return nil, err
	}
	return t, nil
}

func untolerated(errs domain.Errors, tolerate func(domain.Error) bool) domain.Errors {
	if tolerate == nil {
		return errs
	}
	var out domain.Errors
	for _, e := range errs {
		if !tolerate(e) {
			out = append(out, e)
		}
	}
	return out
}

// ErrExists: Create never replaces a tracker.
var ErrExists = errors.New("tasks.json already exists: not overwritten")

// Create writes a new tasks.json under the lock, only if none exists, only if
// t is fully valid; t is written as given (revision included).
func Create(root string, t *domain.Tracker) (err error) {
	root = filepath.Clean(root)
	lock, err := AcquireLock(root)
	if err != nil {
		return err
	}
	defer func() {
		if rErr := lock.Release(); rErr != nil && err == nil {
			err = fmt.Errorf("release lock: %w", rErr)
		}
	}()
	if _, err := os.Lstat(filepath.Join(root, "tasks.json")); err == nil {
		return ErrExists
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("check tasks.json: %w", err)
	}
	if errs := domain.Validate(t, root); len(errs) > 0 {
		return fmt.Errorf("refusing to write an invalid state: %v", errs)
	}
	if err := saveAtomic(root, t, true); err != nil {
		if errors.Is(err, fs.ErrExist) { // appeared after the check above (a concurrent `axiom init`)
			return ErrExists
		}
		return err
	}
	return nil
}

// PublishNew moves a finished temporary file to path only if path does not
// exist yet. A hard link is atomic and exclusive (it fails with fs.ErrExist and
// never replaces), unlike a rename.
// shortcut: needs hard links (POSIX filesystems, NTFS); elsewhere the create is
// refused with an error, nothing replaced; add an O_EXCL fallback if such
// filesystems must be supported.
func PublishNew(tmp, path string) error {
	if err := os.Link(tmp, path); err != nil {
		return err
	}
	return os.Remove(tmp)
}

// saveAtomic writes tasks.json via temp file + fsync + rename in the same
// filesystem. The previous good file is kept as tasks.json.bak before the
// replace; a failed backup aborts the save rather than risk data loss.
// exclusive: create tasks.json, never replace it (Create).
func saveAtomic(root string, t *domain.Tracker, exclusive bool) error {
	path := filepath.Join(root, "tasks.json")

	// Preserve the existing file as a recovery backup (same mode, fsynced,
	// written atomically so a crash mid-backup cannot leave a truncated .bak).
	var origMode os.FileMode = 0o644
	if raw, err := os.ReadFile(path); err == nil && exclusive {
		return fs.ErrExist
	} else if err == nil {
		if st, err := os.Stat(path); err == nil {
			origMode = st.Mode().Perm()
		}
		bakPath := path + ".bak"
		tmpBak, err := os.CreateTemp(root, ".tasks.bak.*.tmp")
		if err != nil {
			return fmt.Errorf("backup before replace: %w", err)
		}
		tmpBakName := tmpBak.Name()
		defer os.Remove(tmpBakName)
		if _, err := tmpBak.Write(raw); err != nil {
			tmpBak.Close()
			return fmt.Errorf("backup before replace: %w", err)
		}
		if err := tmpBak.Sync(); err != nil {
			tmpBak.Close()
			return fmt.Errorf("backup fsync: %w", err)
		}
		if err := tmpBak.Close(); err != nil {
			return fmt.Errorf("backup close: %w", err)
		}
		if err := os.Chmod(tmpBakName, origMode); err != nil {
			return fmt.Errorf("preserve backup mode: %w", err)
		}
		if err := os.Rename(tmpBakName, bakPath); err != nil {
			return fmt.Errorf("backup replace: %w", err)
		}
		if err := syncDir(root); err != nil {
			return fmt.Errorf("fsync directory after backup: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("read current tasks.json for backup: %w", err)
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(t); err != nil {
		return fmt.Errorf("encode tasks.json: %w", err)
	}
	raw := buf.Bytes()
	if len(raw) == 0 || raw[len(raw)-1] != '\n' {
		raw = append(raw, '\n')
	}

	tmp, err := os.CreateTemp(root, ".tasks.*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	// Test-only hook (never set outside tests): simulate a crash after the temp
	// write but before rename. Leaves an orphaned .tasks.*.tmp, which Load ignores.
	if TestCrashAfterTempWrite {
		fmt.Fprintln(os.Stderr, "simulated crash after temp write")
		os.Exit(3)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("fsync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	// Preserve the original file's mode.
	if err := os.Chmod(tmpName, origMode); err != nil {
		return fmt.Errorf("preserve mode: %w", err)
	}
	if exclusive {
		if err := PublishNew(tmpName, path); err != nil {
			return fmt.Errorf("exclusive create: %w", err)
		}
	} else if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("atomic replace: %w", err)
	}
	if err := syncDir(root); err != nil {
		return fmt.Errorf("fsync directory after rename: %w", err)
	}
	return nil
}

// SyncDir flushes a directory entry after a rename (no-op where unsupported).
func SyncDir(dir string) error { return syncDir(dir) }
