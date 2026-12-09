package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoctorAndHandoffExitCodes(t *testing.T) {
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	if code, _ := cli(t, "doctor", "--root", root); code != exitOK {
		t.Fatalf("uninitialized repository: only warnings, exit %d", code)
	}
	if code, _ := cli(t, "handoff", "--root", root); code != exitError {
		t.Fatalf("handoff without tasks.json: exit %d", code)
	}
	mustWrite(t, filepath.Join(root, "tasks.json"), []byte("{\"schema_version\":2}\n"))
	if code, _ := cli(t, "doctor", "--root", root); code != exitError {
		t.Fatalf("invalid tracker: exit %d", code)
	}
	// readable but invalid: handoff still answers, the errors are in problems
	if code, out := cli(t, "handoff", "--root", root); code != exitOK || !strings.Contains(string(out), `"level": "fail"`) {
		t.Fatalf("handoff on an invalid tracker: exit %d %s", code, out)
	}
	mustWrite(t, filepath.Join(root, "tasks.json"), []byte("{\n"))
	if code, _ := cli(t, "handoff", "--root", root); code != exitError {
		t.Fatalf("handoff on an unreadable tracker: exit %d", code)
	}
	outside := t.TempDir()
	for _, c := range []string{"doctor", "handoff"} {
		if code, _ := cli(t, c, "--root", outside); code != exitGit {
			t.Fatalf("%s outside Git: exit %d", c, code)
		}
	}
}
