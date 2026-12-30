package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"axiom/internal/domain"
)

// AXI-035 from the command line: propose, approve, start, and find everything
// again from another process.
func TestRunFromTheCommandLine(t *testing.T) {
	r, plain := closableProject(t, "M1")
	run := func(want int, args ...string) string {
		t.Helper()
		now, _ := domain.Load(r.path("tasks.json"))
		code, out := cli(t, append(append([]string{"run"}, args...), "--root", r.root, "--expect-revision", fmt.Sprint(now.Revision))...)
		if code != want {
			t.Fatalf("%v: exit %d, want %d: %s", args, code, want, out)
		}
		return string(out)
	}
	if out := plain(0, "status"); strings.Contains(out, `"run"`) {
		t.Fatal("a project without runs shows one: " + out)
	}
	before, _ := os.ReadFile(r.path("tasks.json"))
	ask := []string{"authorize", "--kind", "development", "--agent", "dev", "--milestone", "M1", "--mode", "AUTOPILOT", "--expires", "2101-01-01T01:00:00+01:00"}
	var got struct {
		Data struct {
			Proposal domain.Authorization `json:"proposal"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(run(0, ask...)), &got); err != nil || got.Data.Proposal.ExpiresAt != "2101-01-01T00:00:00Z" {
		t.Fatal(err, got)
	}
	if after, _ := os.ReadFile(r.path("tasks.json")); string(after) != string(before) {
		t.Fatal("a proposal changed the tracker")
	}
	fp := got.Data.Proposal.Fingerprint
	if code, _ := cli(t, append(append([]string{"run"}, ask...), "--by", "user", "--fingerprint", fp, "--root", r.root)...); code != exitBadInput {
		t.Fatal("recorded without --expect-revision")
	}
	run(exitReviewGate, "start", "--agent", "dev", "--mode", "AUTOPILOT", "--authorization", "A1")
	run(exitReviewGate, append(ask, "--by", "dev", "--fingerprint", fp)...)
	run(exitBadInput, append(ask, "--by", "user")...)
	run(0, append(ask, "--by", "user", "--fingerprint", fp)...)
	run(0, "start", "--agent", "dev", "--mode", "AUTOPILOT", "--authorization", "A1")
	run(exitState, "start", "--agent", "dev", "--mode", "AUTOPILOT", "--authorization", "A1")
	if code, out := cli(t, "run", "status", "--root", r.root); code != 0 || !strings.Contains(string(out), `"action": "start"`) || !strings.Contains(string(out), `"policy_version": 1`) || !strings.Contains(string(out), `"approved_by": "user"`) {
		t.Fatal(code, string(out))
	}
	for _, cmd := range []string{"status", "ready", "handoff"} {
		if out := plain(0, cmd); !strings.Contains(out, `"mode": "AUTOPILOT"`) {
			t.Error(cmd, out)
		}
	}
	run(0, "stop", "--by", "user", "--reason", "pause")
	if out := plain(0, "handoff", "--markdown"); !strings.Contains(out, "## Run\n\n- R1 AUTOPILOT STOPPED agent=dev milestones=M1") {
		t.Error(out)
	}
	run(0, "resume", "--agent", "dev")
	run(0, "revoke", "A1", "--by", "user", "--reason", "enough")
	run(exitReviewGate, "resume", "--agent", "dev")
	run(exitReviewGate, "stop", "--end", "--by", "dev", "--reason", "x")
	run(0, "stop", "--end", "--by", "user", "--reason", "x")
	for _, bad := range [][]string{{}, {"x"}, {"stop", "x", "--by", "a", "--reason", "b"}, {"revoke", "--by", "a", "--reason", "b"}, {"revoke", "A9", "--by", "a", "--reason", "b"}, {"start", "x"}, {"authorize", "x"}} {
		run(exitBadInput, bad...)
	}
	if code, _ := cli(t, "--micro", "run", "status", "--root", r.root); code != exitBadInput {
		t.Error("runs are Macro only")
	}
}

// G1 and G2 of the M7 gate: a name given as an agent approves neither the skills
// it works with nor a Micro plan outside its run, however the name is written.
func TestAnAgentApprovesNoLockAndNoPlan(t *testing.T) {
	r, plain := closableProject(t, "M1")
	fingerprint := func(out string) string {
		found := regexp.MustCompile(`"fingerprint": "([0-9a-f]{64})"`).FindStringSubmatch(out)
		if found == nil {
			t.Fatal("no fingerprint: " + out)
		}
		return found[1][:12]
	}
	revision := func() string {
		now, err := domain.Load(r.path("tasks.json"))
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(now.Revision)
	}
	ask := []string{"run", "authorize", "--kind", "development", "--agent", "agent one", "--milestone", "M1", "--mode", "AUTOPILOT"}
	fp := fingerprint(plain(0, ask...))
	plain(0, append(ask, "--by", "user", "--fingerprint", fp)...)

	lock := func(by string) int {
		_, out := cli(t, "skills", "lock", "--root", r.root)
		code, _ := cli(t, "skills", "lock", "--root", r.root, "--apply", "--by", by, "--fingerprint", fingerprint(string(out)), "--expect-revision", revision())
		return code
	}
	r.micro(0, "new")
	r.twoStepPlan()
	for _, name := range []string{"agent one", "Agent One", " agent  one ", "agent 1"} {
		before, _ := os.ReadFile(r.path("tasks.json"))
		if code := lock(name); code != exitReviewGate {
			t.Fatalf("lock approved by %q: exit %d", name, code)
		}
		if after, _ := os.ReadFile(r.path("tasks.json")); string(after) != string(before) {
			t.Fatal("a refused approval changed the tracker")
		}
		r.micro(exitReviewGate, "approve", "--by", name, "--summary", "x", "--fingerprint", r.fingerprint()[:12])
	}
	if code := lock("user"); code != 0 {
		t.Fatalf("lock approved by a person: exit %d", code)
	}
	r.micro(0, "approve", "--by", "user", "--summary", "x", "--fingerprint", r.fingerprint()[:12])
}

// Who may approve a Micro plan, with and without a list in the Macro backlog.
func TestWhoApprovesAMicroPlan(t *testing.T) {
	r := newMicroRepo(t)
	r.micro(0, "new")
	r.twoStepPlan()
	try := func(want int, by string) string {
		t.Helper()
		return string(r.micro(want, "approve", "--by", by, "--summary", "x", "--fingerprint", r.fingerprint()[:12]))
	}
	for _, name := range []string{"bob", "Coordinator"} {
		try(exitReviewGate, name)
	}
	try(exitBadInput, " ")
	plan, _ := os.ReadFile(r.path(".axiom/tasks.json")) // a list of its own does not help
	mustWrite(t, r.path(".axiom/tasks.json"), []byte(strings.Replace(string(plan), "{", `{"authorized_people": ["bob"],`, 1)))
	if out := string(r.micro(1, "validate")); !strings.Contains(out, "people.invalid") {
		t.Fatal(out)
	}
	mustWrite(t, r.path(".axiom/tasks.json"), plan)
	r.people(`[]`) // a new project: the owner has listed nobody yet
	try(exitReviewGate, "user")
	r.people(`["User", "dev"]`)
	if out := try(0, "user"); !strings.Contains(out, "declared") {
		t.Fatal("the output does not say that the identity is only declared: " + out)
	}
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	try(exitReviewGate, "dev") // changes its own plan
	try(0, "user")

	// I3: the list committed on the work's branch holds, whatever is checked out
	raw, _ := os.ReadFile(r.path("tasks.json"))
	r.git("add", "tasks.json")
	r.git("commit", "-qm", "who decides")
	for _, broken := range []string{"", "<<<<<<< HEAD\n" + string(raw), strings.Replace(string(raw), "authorized_people", "authorised_people", 1),
		regexp.MustCompile(`"authorized_people": \[[^\]]*\]`).ReplaceAllString(string(raw), `"authorized_people": "bob"`),
		regexp.MustCompile(`"authorized_people": \[[^\]]*\]`).ReplaceAllString(string(raw), `"authorized_people": null`)} {
		mustWrite(t, r.path("tasks.json"), []byte(broken))
		try(exitReviewGate, "bob")
		try(0, "user")
	}
	r.git("checkout", "-q", "--", "tasks.json")
	r.git("checkout", "-q", "HEAD~2") // before axiom init
	try(exitReviewGate, "bob")
	try(0, "user")
	r.git("checkout", "-q", "main")

	// who works in the Macro backlog does not approve either, even if listed
	d, _ := domain.Load(r.path("tasks.json"))
	who := "User"
	d.Tasks = append(d.Tasks, &domain.Task{ID: "X-1", Status: "REVIEW", Owner: &who})
	with, _ := json.Marshal(d)
	mustWrite(t, r.path("tasks.json"), with)
	try(exitReviewGate, "user")

	// a backlog of before 0.3.0, or none: nobody is listed, who works here is refused
	old := regexp.MustCompile(`(?s)"authorized_people": \[[^\]]*\],\s*`).ReplaceAll(raw, nil)
	for _, macro := range [][]byte{old, nil} {
		if macro == nil {
			if err := os.Remove(r.path("tasks.json")); err != nil {
				t.Fatal(err)
			}
		} else {
			mustWrite(t, r.path("tasks.json"), macro)
		}
		r.git("add", "-A", "tasks.json")
		r.git("commit", "-qm", "backlog without a list")
		try(exitReviewGate, "dev")
		try(exitReviewGate, "coordinator")
		try(0, "bob")
	}
}
