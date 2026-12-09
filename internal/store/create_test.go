package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"axiom/internal/domain"
)

func TestCreateNeverReplacesAndWritesOnlyValidState(t *testing.T) {
	dir := newTestRepo(t)
	path := filepath.Join(dir, "tasks.json")
	before, _ := os.ReadFile(path)
	tr, err := domain.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Create(dir, tr); !errors.Is(err, ErrExists) {
		t.Fatalf("existing tasks.json: want ErrExists, got %v", err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Fatal("existing tasks.json changed")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "elsewhere.json"), path); err != nil { // dangling: still "exists"
		t.Fatal(err)
	}
	if err := Create(dir, tr); !errors.Is(err, ErrExists) {
		t.Fatalf("dangling symlink: want ErrExists, got %v", err)
	}
	os.Remove(path)
	bad := *tr
	bad.RequirementsSHA256 = "0"
	if err := Create(dir, &bad); err == nil {
		t.Fatal("invalid state written")
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("invalid state left a tasks.json")
	}
	if err := Create(dir, tr); err != nil {
		t.Fatal(err)
	}
	got, err := domain.Load(path)
	if err != nil || got.Revision != tr.Revision || len(got.Tasks) != 1 {
		t.Fatalf("created tracker: %v %+v", err, got)
	}
}
