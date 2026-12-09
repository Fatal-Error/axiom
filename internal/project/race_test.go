package project

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// A file that appears between plan and apply (a concurrent `axiom import`, an
// editor, another init) is never replaced by a "create" step: the apply fails,
// rolls back its own writes and leaves that file intact.
func TestApplyNeverReplacesAFileCreatedAfterThePlan(t *testing.T) {
	for _, rel := range []string{"tasks.json", "AGENTS.md", "docs/PROGRESS.md"} {
		t.Run(rel, func(t *testing.T) {
			root := newRepo(t, "main")
			p, err := PlanInit(root, InitOptions{})
			if err != nil {
				t.Fatal(err)
			}
			theirs := []byte("written by someone else after the plan\n")
			full := filepath.Join(root, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, theirs, 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := ApplyInit(p); err == nil {
				t.Fatal("apply succeeded over a file created after the plan")
			}
			if got, _ := os.ReadFile(full); !bytes.Equal(theirs, got) {
				t.Fatalf("%s replaced: %q", rel, got)
			}
		})
	}
}
