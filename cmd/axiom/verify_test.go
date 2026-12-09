package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"axiom/internal/project"
)

func TestVerifyExitCodes(t *testing.T) {
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	config := func(argv ...string) {
		c := &project.Config{SchemaVersion: 1, Project: "p", IntegrationBranch: "main", Tracker: "tasks.json", Adapters: []string{},
			Stacks: []project.ConfigStack{{Kind: "generic", Path: "."}},
			Verify: []project.ConfigVerify{{Stack: "generic", Path: ".", Name: "git", Argv: argv}}}
		mustWrite(t, filepath.Join(root, ".axiom", "config.toml"), []byte(c.RenderTOML()))
	}
	config("git", "--version")
	v := []string{"verify", "--root", root}
	var env struct {
		Data struct {
			Verify struct {
				Profiles []struct{ Status string } `json:"profiles"`
			} `json:"verify"`
		} `json:"data"`
	}
	code, out := cli(t, v...)
	if json.Unmarshal(out, &env); code != exitState || env.Data.Verify.Profiles[0].Status != "NOT_RUN" {
		t.Fatalf("unapproved: exit %d %s", code, out)
	}
	if code, _ := cli(t, append(v, "--approve")...); code != exitOK {
		t.Fatalf("approve: exit %d", code)
	}
	if code, out := cli(t, v...); code != exitOK {
		t.Fatalf("approved run: exit %d %s", code, out)
	}
	config("git", "no-such-subcommand-xyz") // new definition: NOT_RUN until approved, then FAIL
	if code, _ := cli(t, v...); code != exitState {
		t.Fatalf("changed definition: exit %d", code)
	}
	cli(t, append(v, "--approve")...)
	if code, _ := cli(t, v...); code != exitError {
		t.Fatalf("failing command: exit %d", code)
	}
	if code, _ := cli(t, append(v, "--profile", "go@.")...); code != exitBadInput {
		t.Fatalf("unknown profile: exit %d", code)
	}
	if code, _ := cli(t, "verify", "--root", t.TempDir()); code != exitGit {
		t.Fatalf("outside Git: exit %d", code)
	}
}
