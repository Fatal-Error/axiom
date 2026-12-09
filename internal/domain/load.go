package domain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Load reads and strictly decodes tasks.json: unknown fields are rejected,
// so a file written by a newer or corrupted writer fails loudly instead of
// being silently misread. No file is modified here.
func Load(path string) (*Tracker, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load tasks.json: %w", err)
	}
	return Decode(raw)
}

// Decode is Load on bytes already read (strict, normalized, nothing written).
func Decode(raw []byte) (*Tracker, error) {
	var t Tracker
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("load tasks.json: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF { // dec.More() misses a stray "}" or "]"
		return nil, fmt.Errorf("load tasks.json: trailing data after top-level object")
	}
	if t.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf("unsupported schema_version %d (expected %d)", t.SchemaVersion, SchemaVersion)
	}
	// Normalize empty slices to non-nil so writes stay stable.
	if t.Tasks == nil {
		t.Tasks = []*Task{}
	}
	for i, task := range t.Tasks {
		if task == nil {
			return nil, fmt.Errorf("load tasks.json: task at index %d is null", i)
		}
		if task.Dependencies == nil {
			task.Dependencies = []string{}
		}
		if task.Evidence == nil {
			task.Evidence = []Evidence{}
		}
		if task.AcceptanceCriteria == nil {
			task.AcceptanceCriteria = []AcceptanceCriterion{}
		}
		if task.PreviousAttempts == nil {
			task.PreviousAttempts = []PreviousAttempt{}
		}
	}
	return &t, nil
}
