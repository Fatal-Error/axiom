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
func Write(root string, expectRevision *int, action func(t *domain.Tracker) error) (*domain.Tracker, error) {
	root = filepath.Clean(root)
	lock, err := AcquireLock(root)
	if err != nil {
		return nil, err
	}
	defer lock.Release()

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

	// Preserve the existing file as a recovery backup.
	if raw, err := os.ReadFile(path); err == nil {
		if err := os.WriteFile(path+".bak", raw, 0o644); err != nil {
			return fmt.Errorf("backup before replace: %w", err)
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
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("fsync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	// Preserve the original file's mode.
	if st, err := os.Stat(path); err == nil {
		os.Chmod(tmpName, st.Mode().Perm())
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("atomic replace: %w", err)
	}
	return nil
}
