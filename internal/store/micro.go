package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Scope selects the state a write acts on: the Macro backlog (zero value) or
// the single Micro work in .axiom/.
type Scope struct {
	Micro   bool
	Command string // recorded in .axiom/journal.jsonl (Macro) or, with Message, in .axiom/events.jsonl (Micro)
	Message string
	// PlanChange: Micro, the write changes the approved plan or passes on a changed
	// one; it is saved with the old fingerprint, so the work waits for an approval.
	PlanChange bool
}

// ReadMicroFile returns the bytes of .axiom/<name>, nil if absent. A file that
// is not regular, or cannot be read, is an error: what cannot be read may be live.
func ReadMicroFile(root, name string) ([]byte, error) {
	path := filepath.Join(root, ".axiom", name)
	st, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read .axiom/%s (%v): fix access and retry", name, err)
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf(".axiom/%s is not a regular file: inspect it, remove it and retry", name)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read .axiom/%s (%v): fix access and retry", name, err)
	}
	return raw, nil
}

// WriteMicroFile replaces .axiom/<name> atomically (temporary file in .axiom
// renamed over it): never written through a symlink at that path.
func WriteMicroFile(root, name string, raw []byte) error {
	dir := filepath.Join(root, ".axiom")
	tmp, err := os.CreateTemp(dir, ".tasks.*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	if err := Replace(tmp.Name(), filepath.Join(dir, name)); err != nil {
		return err
	}
	return syncDir(dir)
}

// EventLine is one line of .axiom/events.jsonl.
func EventLine(revision int, command, message string) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(struct {
		At       string `json:"at"`
		Revision int    `json:"revision"`
		Command  string `json:"command"`
		Message  string `json:"message"`
	}{time.Now().UTC().Format("2006-01-02T15:04:05Z"), revision, command, message})
	return buf.Bytes()
}

// logEvent appends the event before .axiom/tasks.json is replaced, so the
// events never lag behind it: an event bounds revisions (a later `new` starts
// above it), it does not prove the write happened; tasks.json is authoritative.
func logEvent(root string, revision int, command, message string) error {
	old, err := ReadMicroFile(root, "events.jsonl")
	if err != nil {
		return err
	}
	if len(old) > 0 && old[len(old)-1] != '\n' {
		old = append(old, '\n')
	}
	return WriteMicroFile(root, "events.jsonl", append(old, EventLine(revision, command, message)...))
}
