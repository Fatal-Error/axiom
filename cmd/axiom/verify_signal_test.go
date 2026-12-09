//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"axiom/internal/project"
)

// F1 (AXI-015 round 1): SIGTERM to axiom during a run kills the command's
// process group (which a terminal's Ctrl-C would not reach) before exiting.
func TestVerifySignalKillsTheCommandTree(t *testing.T) {
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	pidFile := filepath.Join(t.TempDir(), "pid")
	c := &project.Config{SchemaVersion: 1, Project: "p", IntegrationBranch: "main", Tracker: "tasks.json", Adapters: []string{},
		Stacks: []project.ConfigStack{{Kind: "generic", Path: "."}},
		Verify: []project.ConfigVerify{{Stack: "generic", Path: ".", Name: "hang", Argv: []string{"sh", "-c", "sleep 60 & echo $! > " + pidFile + "; wait"}, TimeoutSeconds: 120}}}
	mustWrite(t, filepath.Join(root, ".axiom", "config.toml"), []byte(c.RenderTOML()))
	if code, _ := cli(t, "verify", "--root", root, "--approve"); code != exitOK {
		t.Fatalf("approve: exit %d", code)
	}
	go func() { // signal only once the command runs, i.e. after the handler is installed
		for i := 0; i < 200; i++ {
			if raw, err := os.ReadFile(pidFile); err == nil && strings.TrimSpace(string(raw)) != "" {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		syscall.Kill(os.Getpid(), syscall.SIGTERM)
	}()
	start := time.Now()
	if code, _ := cli(t, "verify", "--root", root); code != exitError || time.Since(start) > 30*time.Second {
		t.Fatalf("interrupted run: exit %d after %v", code, time.Since(start))
	}
	raw, _ := os.ReadFile(pidFile)
	pid, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
	for i := 0; syscall.Kill(pid, 0) == nil; i++ {
		if i > 50 {
			t.Fatalf("sleep %d survived SIGTERM to axiom", pid)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
