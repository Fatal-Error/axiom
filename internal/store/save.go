package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"axiom/internal/domain"
)

// Write runs action under the authoritative lock: load, CAS check, full
// validation, action, atomic save. No other writer may be active; worktrees
// are refused. The tracker is returned in its post-write (persisted) state.
func Write(root string, expectRevision *int, action func(t *domain.Tracker) error) (tr *domain.Tracker, err error) {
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
	if errs := domain.Validate(t, root); len(errs) > 0 {
		return nil, fmt.Errorf("invalid state before write: %v", errs)
	}
	if err := action(t); err != nil {
		return nil, err
	}
	t.Revision++
	if errs := domain.Validate(t, root); len(errs) > 0 {
		return nil, fmt.Errorf("refusing to write an invalid state: %v", errs)
	}
	if err := saveAtomic(root, t); err != nil {
		return nil, err
	}
	return t, nil
}

// saveAtomic writes tasks.json via temp file + fsync + rename in the same
// filesystem. The previous good file is kept as tasks.json.bak before the
// replace; a failed backup aborts the save rather than risk data loss.
func saveAtomic(root string, t *domain.Tracker) error {
	path := filepath.Join(root, "tasks.json")

	// Preserve the existing file as a recovery backup (same mode, fsynced).
	var origMode os.FileMode = 0o644
	if raw, err := os.ReadFile(path); err == nil {
		if st, err := os.Stat(path); err == nil {
			origMode = st.Mode().Perm()
		}
		bakPath := path + ".bak"
		bak, err := os.OpenFile(bakPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, origMode)
		if err != nil {
			return fmt.Errorf("backup before replace: %w", err)
		}
		if _, err := bak.Write(raw); err != nil {
			bak.Close()
			return fmt.Errorf("backup before replace: %w", err)
		}
		if err := bak.Sync(); err != nil {
			bak.Close()
			return fmt.Errorf("backup fsync: %w", err)
		}
		if err := bak.Close(); err != nil {
			return fmt.Errorf("backup close: %w", err)
		}
		if err := os.Chmod(bakPath, origMode); err != nil {
			return fmt.Errorf("preserve backup mode: %w", err)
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
	if os.Getenv("AXIOM_TEST_CRASH_AFTER_TEMP_WRITE") == "1" {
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
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("atomic replace: %w", err)
	}
	if err := syncDir(root); err != nil {
		return fmt.Errorf("fsync directory after rename: %w", err)
	}
	return nil
}

// syncDir fsyncs the parent directory so the rename/backup survive a crash.
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("open directory: %w", err)
	}
	defer d.Close()
	if err := d.Sync(); err != nil {
		return fmt.Errorf("sync directory: %w", err)
	}
	return nil
}
