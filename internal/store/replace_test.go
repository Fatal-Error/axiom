package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReplaceSwapsContentAndFailsFastOnPermanentErrors(t *testing.T) {
	dir := t.TempDir()
	path, tmp := filepath.Join(dir, "f"), filepath.Join(dir, "f.tmp")
	os.WriteFile(path, []byte("old"), 0o644)
	os.WriteFile(tmp, []byte("new"), 0o644)
	if err := Replace(tmp, path); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "new" {
		t.Fatalf("content %q", got)
	}
	start := time.Now()
	if err := Replace(filepath.Join(dir, "missing"), path); err == nil {
		t.Fatal("missing source must fail")
	}
	if time.Since(start) > ReplaceTimeout/2 {
		t.Fatalf("a permanent error was retried for %v", time.Since(start))
	}
	if got, _ := os.ReadFile(path); string(got) != "new" {
		t.Fatalf("failed replace changed the target: %q", got)
	}
}
