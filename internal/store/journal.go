package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"axiom/internal/domain"
)

// JournalFile is the versioned history of the Macro backlog, one JSON event per
// line. tasks.json stays authoritative: the journal only explains how it got there.
const JournalFile = "journal.jsonl"

const (
	EventWrite   = "write"   // a new revision of tasks.json
	EventMeasure = "measure" // start or end of a phase, declared by the coordinator
	EventDraft   = "draft"   // the measured part of a retrospective was computed from the lines before
)

// TaskState is the state of a task that the history follows.
type TaskState struct {
	ID        string            `json:"id"`
	Milestone string            `json:"milestone"`
	Mode      string            `json:"execution_mode"`
	Block     string            `json:"review_block,omitempty"`
	Status    string            `json:"status"`
	Attempt   int               `json:"attempt"`
	HeadSHA   string            `json:"head_sha,omitempty"`
	ClaimedAt string            `json:"claimed_at,omitempty"`
	UpdatedAt string            `json:"updated_at,omitempty"`
	Evidence  []domain.Evidence `json:"evidence,omitempty"`
	Review    *domain.Review    `json:"review,omitempty"`
	Blocker   *domain.Blocker   `json:"blocker,omitempty"`
}

// Event is one line of the journal. A write lists the tasks it changed; it is
// logged before tasks.json is replaced, so after an interruption the same
// revision may appear again: the last one is the real one.
type Event struct {
	Version  int    `json:"v"`
	Kind     string `json:"kind"`
	At       string `json:"at"`
	Revision int    `json:"revision"` // written, or current for the other kinds

	Command string      `json:"command,omitempty"`
	Changed []TaskState `json:"changed,omitempty"`

	Tasks  []string `json:"tasks,omitempty"`
	Phase  string   `json:"phase,omitempty"`
	Mark   string   `json:"mark,omitempty"`   // start | end
	Tokens *int     `json:"tokens,omitempty"` // declared, on end

	Milestone string `json:"milestone,omitempty"`
	Interim   bool   `json:"interim,omitempty"`
	SHA256    string `json:"sha256,omitempty"` // of the measured part
}

// StateOf extracts the followed state of a task.
func StateOf(t *domain.Task) TaskState {
	s := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	return TaskState{ID: t.ID, Milestone: t.Milestone, Mode: s(t.ExecutionMode), Block: s(t.ReviewBlock), Status: t.Status, Attempt: t.Attempt,
		HeadSHA: s(t.HeadSHA), ClaimedAt: s(t.ClaimedAt), UpdatedAt: s(t.UpdatedAt), Evidence: t.Evidence, Review: t.Review, Blocker: t.Blocker}
}

// states renders every task now: a write changes tasks in place.
func states(t *domain.Tracker) map[string]string {
	out := map[string]string{}
	for _, task := range t.Tasks {
		raw, _ := json.Marshal(StateOf(task)) // strings and numbers always encode
		out[task.ID] = string(raw)
	}
	return out
}

// journalWrite logs the revision about to be written. The command line is not
// logged: the journal is versioned and arguments can hold local paths.
func journalWrite(root string, before map[string]string, t *domain.Tracker, command string) error {
	if command == "" {
		command = "write"
	}
	ev := Event{Version: 1, Kind: EventWrite, At: stamp(), Revision: t.Revision, Command: command}
	after := states(t)
	for _, task := range t.Tasks {
		if before[task.ID] != after[task.ID] {
			ev.Changed = append(ev.Changed, StateOf(task))
		}
	}
	return appendJournal(root, ev)
}

func stamp() string { return time.Now().UTC().Format("2006-01-02T15:04:05Z") }

// appendJournal runs under the lock.
// shortcut: the file is rewritten at every event, so it is never truncated or
// written through a symlink; append in place if it reaches many megabytes.
func appendJournal(root string, ev Event) error {
	if err := domain.CheckMicroDir(root); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(root, ".axiom"), 0o755); err != nil {
		return fmt.Errorf("journal: %w", err)
	}
	old, err := ReadMicroFile(root, JournalFile)
	if err != nil {
		return err
	}
	if len(old) > 0 && old[len(old)-1] != '\n' {
		old = append(old, '\n')
	}
	buf := bytes.NewBuffer(old)
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(ev); err != nil {
		return fmt.Errorf("journal: %w", err)
	}
	return WriteMicroFile(root, JournalFile, buf.Bytes())
}

// Log appends to the journal, under the lock, the event that build makes from the
// journal so far. The revision of the tracker does not change.
func Log(root string, build func(journal []byte) (Event, error)) (ev Event, err error) {
	root = filepath.Clean(root)
	lock, err := AcquireLock(root)
	if err != nil {
		return ev, err
	}
	defer func() {
		if rErr := lock.Release(); rErr != nil && err == nil {
			err = fmt.Errorf("release lock: %w", rErr)
		}
	}()
	if err := domain.CheckMicroDir(root); err != nil {
		return ev, err
	}
	raw, err := ReadMicroFile(root, JournalFile)
	if err != nil {
		return ev, err
	}
	if ev, err = build(raw); err != nil {
		return ev, err
	}
	ev.Version = 1
	return ev, appendJournal(root, ev)
}

// Measure logs the start or end of a phase. check sees the tracker and the journal.
func Measure(root string, ev Event, check func(t *domain.Tracker, journal []byte) error) (Event, error) {
	return Log(root, func(journal []byte) (Event, error) {
		t, err := domain.LoadIn(filepath.Clean(root), false)
		if err != nil {
			return ev, err
		}
		if err := check(t, journal); err != nil {
			return ev, err
		}
		ev.Kind, ev.At, ev.Revision = EventMeasure, stamp(), t.Revision
		return ev, nil
	})
}
