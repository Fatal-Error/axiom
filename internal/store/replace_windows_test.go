//go:build windows

package store

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// holdWithoutDeleteShare opens path the way a scanner or indexer may: readers and
// writers allowed, delete/rename not (no FILE_SHARE_DELETE).
func holdWithoutDeleteShare(t *testing.T, path string) syscall.Handle {
	t.Helper()
	p, _ := syscall.UTF16PtrFromString(path)
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil,
		syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// AXI-027: the condition behind the intermittent "Access is denied", reproduced
// deterministically. A plain rename fails while the handle is held; Replace waits
// it out, and never leaves the target partial or missing.
func TestReplaceWaitsOutATransientHandleOnTheTarget(t *testing.T) {
	dir := t.TempDir()
	path, tmp := filepath.Join(dir, "manifest.json"), filepath.Join(dir, ".axiom-tmp")
	os.WriteFile(path, []byte("old"), 0o644)
	os.WriteFile(tmp, []byte("new"), 0o644)
	h := holdWithoutDeleteShare(t, path)

	err := os.Rename(tmp, path)
	if err == nil || !transientReplaceError(err) {
		syscall.CloseHandle(h)
		t.Fatalf("control: plain rename over a held file: %v (want Access is denied or sharing violation)", err)
	}
	t.Logf("control: plain rename: %v", err)

	released := make(chan struct{})
	go func() { time.Sleep(300 * time.Millisecond); syscall.CloseHandle(h); close(released) }()
	if err := Replace(tmp, path); err != nil {
		t.Fatalf("Replace with a handle released after 300ms: %v", err)
	}
	<-released
	if got, _ := os.ReadFile(path); string(got) != "new" {
		t.Fatalf("content %q", got)
	}
}

func TestReplaceGivesUpWithTargetIntact(t *testing.T) {
	old := ReplaceTimeout
	ReplaceTimeout = 200 * time.Millisecond
	defer func() { ReplaceTimeout = old }()
	dir := t.TempDir()
	path, tmp := filepath.Join(dir, "tasks.json"), filepath.Join(dir, ".tasks.tmp")
	os.WriteFile(path, []byte("old"), 0o644)
	os.WriteFile(tmp, []byte("new"), 0o644)
	h := holdWithoutDeleteShare(t, path)
	defer syscall.CloseHandle(h)
	if err := Replace(tmp, path); err == nil || !transientReplaceError(err) {
		t.Fatalf("held for good: %v", err)
	}
	if got, _ := os.ReadFile(path); string(got) != "old" {
		t.Fatalf("target changed: %q", got)
	}
	if got, _ := os.ReadFile(tmp); string(got) != "new" {
		t.Fatalf("temp lost: %q", got)
	}
}
