package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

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
	return UpdateIn(root, Scope{}, expectRevision, tolerate, action)
}

// WriteIn is Write on the state selected by s (Macro backlog or Micro work).
func WriteIn(root string, s Scope, expectRevision *int, action func(t *domain.Tracker) error) (*domain.Tracker, error) {
	return UpdateIn(root, s, expectRevision, nil, action)
}

// UpdateIn is Update on the state selected by s. Micro: .axiom/tasks.json,
// validated against the approval fingerprint, with the event recorded in
// .axiom/events.jsonl before the state is replaced; same lock as Macro.
func UpdateIn(root string, s Scope, expectRevision *int, tolerate func(domain.Error) bool, action func(t *domain.Tracker) error) (tr *domain.Tracker, err error) {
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

	t, err := domain.LoadIn(root, s.Micro)
	if err != nil {
		return nil, err
	}
	if expectRevision != nil && *expectRevision != t.Revision {
		return nil, fmt.Errorf("revision is %d, expected %d", t.Revision, *expectRevision)
	}
	unapproved := func(e domain.Error) bool { return s.Micro && s.PlanChange && Unsettled(e) }
	accepted := func(e domain.Error) bool { return unapproved(e) || tolerate != nil && tolerate(e) }
	if errs := untolerated(Validate(root, t, s.Micro), accepted); len(errs) > 0 {
		hint := ""
		if live := live(t); s.Micro && len(live) > 0 && len(untolerated(errs, Unsettled)) > 0 {
			hint = fmt.Sprintf(" (tasks are in progress: undo the last edit of the plan, give back %s, then edit again)", strings.Join(live, ", "))
		}
		return nil, fmt.Errorf("invalid state before write: %v%s", errs, hint)
	}
	before := states(t)
	if err := action(t); err != nil {
		return nil, err
	}
	t.Revision++
	if errs := untolerated(domain.ValidateIn(t, root, s.Micro), unapproved); len(errs) > 0 {
		return nil, fmt.Errorf("refusing to write an invalid state: %v", errs)
	}
	if s.Micro {
		if err := logEvent(root, t.Revision, s.Command, s.Message); err != nil {
			return nil, err
		}
		if err := saveAtomic(filepath.Join(root, ".axiom"), t, false, false); err != nil {
			return nil, err
		}
		return t, nil
	}
	if err := journalWrite(root, before, t, s.Command); err != nil {
		return nil, err
	}
	if err := saveAtomic(root, t, false, true); err != nil {
		return nil, err
	}
	return t, nil
}

// live lists the tasks that hold a claim or wait for something.
func live(t *domain.Tracker) []string {
	var ids []string
	for _, task := range t.Tasks {
		if task != nil && (task.Status == "IN_PROGRESS" || task.Status == "REVIEW" || task.Status == "BLOCKED") {
			ids = append(ids, task.ID)
		}
	}
	return ids
}

func untolerated(errs domain.Errors, tolerate func(domain.Error) bool) domain.Errors {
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
	if err := saveAtomic(root, t, true, true); err != nil {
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

// saveAtomic writes dir/tasks.json via temp file + fsync + rename in the same
// filesystem. With backup the previous good file is kept as tasks.json.bak
// before the replace; a failed backup aborts the save rather than risk data
// loss (the Micro work has none: it is local and has no history).
// exclusive: create tasks.json, never replace it (Create).
func saveAtomic(root string, t *domain.Tracker, exclusive, backup bool) error {
	path := filepath.Join(root, "tasks.json")

	// Preserve the existing file as a recovery backup (same mode, fsynced,
	// written atomically so a crash mid-backup cannot leave a truncated .bak).
	var origMode os.FileMode = 0o644
	raw, readErr := os.ReadFile(path)
	switch {
	case readErr == nil && exclusive:
		return fs.ErrExist
	case readErr == nil:
		if st, err := os.Stat(path); err == nil {
			origMode = st.Mode().Perm()
		}
		if backup {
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
			if err := Replace(tmpBakName, bakPath); err != nil {
				return fmt.Errorf("backup replace: %w", err)
			}
			if err := syncDir(root); err != nil {
				return fmt.Errorf("fsync directory after backup: %w", err)
			}
		}
	case !os.IsNotExist(readErr):
		return fmt.Errorf("read current tasks.json for backup: %w", readErr)
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(t); err != nil {
		return fmt.Errorf("encode tasks.json: %w", err)
	}
	raw = buf.Bytes()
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
	} else if err := Replace(tmpName, path); err != nil {
		return fmt.Errorf("atomic replace: %w", err)
	}
	if err := syncDir(root); err != nil {
		return fmt.Errorf("fsync directory after rename: %w", err)
	}
	return nil
}

// SyncDir flushes a directory entry after a rename (no-op where unsupported).
func SyncDir(dir string) error { return syncDir(dir) }
