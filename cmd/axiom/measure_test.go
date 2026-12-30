package main

import (
	"os"
	"strings"
	"testing"
)

func TestMeasure(t *testing.T) {
	r := newMicroRepo(t)
	macro, _ := os.ReadFile(r.path("tasks.json"))
	task := `{"id": "PRJ-001", "milestone": "M1", "title": "t", "priority": "P1", "dependencies": [], "specification": "s", "deliverable": "d", "acceptance_criteria": [], "execution_mode": "FAST", "mode_rationale": "r", "review_block": null, "status": "TODO", "attempt": 0, "evidence": [], "owner": null, "claim_id": null, "branch": null, "worktree": null, "base_sha": null, "head_sha": null, "integrated_sha": null, "claimed_at": null, "updated_at": null, "review": null, "blocker": null}`
	macro = []byte(strings.Replace(string(macro), `"tasks": []`, `"tasks": [`+task+`]`, 1))
	mustWrite(t, r.path("tasks.json"), macro)
	run := func(want int, args ...string) {
		t.Helper()
		if code, out := cli(t, append([]string{"measure"}, append(args, "--root", r.root)...)...); code != want {
			t.Fatalf("%v: exit %d %s", args, code, out)
		}
	}
	for _, bad := range [][]string{{}, {"start"}, {"start", "PRJ-001"}, {"stop", "PRJ-001", "--phase", "review"}, {"start", "PRJ-001", "--phase", "rest"},
		{"start", "PRJ-002", "--phase", "review"}, {"start", "PRJ-001", "PRJ-001", "--phase", "review"},
		{"start", "PRJ-001", "--phase", "review", "--tokens", "5"}, {"end", "PRJ-001", "--phase", "review", "--tokens", "-5"}} {
		run(exitBadInput, bad...)
	}
	run(exitState, "end", "PRJ-001", "--phase", "review")
	run(0, "start", "PRJ-001", "--phase", "review")
	run(exitState, "end", "PRJ-001", "--phase", "verification")
	run(0, "end", "PRJ-001", "--phase", "review", "--tokens", "120")
	run(exitState, "end", "PRJ-001", "--phase", "review")
	raw, err := os.ReadFile(r.path(".axiom/journal.jsonl"))
	if err != nil || strings.Count(string(raw), "\n") != 2 || !strings.Contains(string(raw), `"tokens":120`) {
		t.Fatalf("%v %s", err, raw)
	}
	if after, _ := os.ReadFile(r.path("tasks.json")); string(after) != string(macro) {
		t.Fatal("measure changed the tracker")
	}
}
