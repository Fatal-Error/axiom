package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"axiom/internal/domain"
	"axiom/internal/store"
)

// closableProject is a project made by `axiom init` with two milestones of one gate each.
func closableProject(t *testing.T, first string) (*microRepo, func(want int, args ...string) string) {
	t.Helper()
	r := newMicroRepo(t)
	var tr domain.Tracker
	raw, _ := os.ReadFile(r.path("tasks.json"))
	if err := json.Unmarshal(raw, &tr); err != nil || tr.ExecutionPolicy.Retrospective == nil {
		t.Fatal("a new project must have retrospectives enabled", err)
	}
	spec, _ := os.ReadFile(r.path(tr.RequirementsSource))
	text := string(spec) + "\n<a id=\"prj-001\"></a>\nx\n\n<a id=\"prj-002\"></a>\ny\n"
	mustWrite(t, r.path(tr.RequirementsSource), []byte(text))
	task := func(id, m string, deps ...string) map[string]interface{} {
		return map[string]interface{}{"id": id, "milestone": m, "title": id, "priority": "P1", "dependencies": append([]string{}, deps...),
			"specification": tr.RequirementsSource + "#" + strings.ToLower(id), "deliverable": "d", "execution_mode": "DEEP", "mode_rationale": "r",
			"review_block": "G" + m, "acceptance_criteria": []map[string]string{{"id": id + "-AC01", "description": "x"}}}
	}
	plan, _ := json.Marshal(map[string]interface{}{"format": "axiom-plan", "version": 1, "requirements_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(text))),
		"milestones": []map[string]string{{"id": first, "gate": "PRJ-001"}, {"id": "M2", "gate": "PRJ-002"}}, "tasks": []interface{}{task("PRJ-001", first), task("PRJ-002", "M2")}})
	mustWrite(t, r.path("plan.json"), plan)
	run := func(want int, args ...string) string {
		t.Helper()
		full := append([]string{}, args...)
		full = append(full, "--root", r.root)
		switch args[0] {
		case "import", "claim", "submit", "review", "done", "reopen", "retrospective", "run":
			if args[0] != "retrospective" || args[1] != "plan" && args[1] != "check" {
				now, _ := domain.Load(r.path("tasks.json"))
				full = append(full, "--expect-revision", fmt.Sprint(now.Revision))
			}
		}
		code, out := cli(t, full...)
		if code != want {
			t.Fatalf("%v: exit %d, want %d: %s", args, code, want, out)
		}
		return string(out)
	}
	run(0, "import", "--format", "plan", "--from", r.path("plan.json"), "--apply")
	raw, _ = os.ReadFile(r.path("tasks.json"))
	mustWrite(t, r.path("tasks.json"), []byte(strings.Replace(string(raw), `"authorized_milestones": []`, `"authorized_milestones": ["`+first+`", "M2"]`, 1)))
	r.git("add", "-A")
	r.git("commit", "-qm", "plan")
	run(0, "claim", "PRJ-001", "--owner", "dev")
	mustWrite(t, r.path("ev.md"), []byte("ok\n"))
	r.git("add", "ev.md")
	r.git("commit", "-qm", "work")
	now, _ := domain.Load(r.path("tasks.json"))
	run(0, "submit", "PRJ-001", "--claim", *now.Tasks[0].ClaimID, "--evidence", "PRJ-001-AC01:ev.md:PASS")
	run(0, "review", "PRJ-001", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
	return r, run
}

// AXI-034-AC04 from the command line, in a project just created.
func TestRetrospectiveStartsWhenAGateCloses(t *testing.T) {
	r, run := closableProject(t, "M1")
	if out := run(0, "ready"); strings.Contains(out, "retrospectives_due") {
		t.Fatal(out)
	}
	// measured until the second of the closure, as when commands are chained (review M7-RETRO G1)
	run(0, "measure", "start", "PRJ-001", "--phase", "review")
	run(0, "measure", "end", "PRJ-001", "--phase", "review", "--tokens", "7")
	out := run(0, "done", "PRJ-001")
	if !strings.Contains(out, `"plan": ".axiom/retrospectives/M1.json"`) || strings.Contains(out, `"error"`) {
		t.Fatal(out)
	}
	raw, err := os.ReadFile(r.path(".axiom/retrospectives/M1.json"))
	if err != nil || !strings.Contains(string(raw), `"interim": false`) {
		t.Fatal(err, string(raw))
	}
	var draft struct {
		Metrics []struct {
			ID    string   `json:"id"`
			Value *float64 `json:"value"`
		} `json:"metrics"`
	}
	_ = json.Unmarshal(raw, &draft)
	for _, m := range draft.Metrics {
		if m.ID == "tokens.total" && (m.Value == nil || *m.Value != 7) || m.ID == "time.review" && m.Value == nil {
			t.Errorf("%+v", m)
		}
	}
	for _, cmd := range [][]string{{"status"}, {"ready"}, {"handoff"}} {
		if out := run(0, cmd...); !strings.Contains(out, `"retrospectives_due": [`) || strings.Contains(out, `"kind": "ready"`) {
			t.Errorf("%v: %s", cmd, out)
		}
	}
	if out := run(0, "handoff", "--markdown"); !strings.Contains(out, "## Retrospective due\n\n- M1:") {
		t.Error(out)
	}
	run(exitReviewGate, "claim", "PRJ-002", "--owner", "dev")
	if out := run(0, "skills", "resolve", "--task", "PRJ-001", "--role", "retrospective", "--markdown"); !strings.HasPrefix(out, "---\nname: milestone-retrospective\n") {
		t.Error(out)
	}
	if out := run(exitReviewGate, "retrospective", "check", "--milestone", "M1"); !strings.Contains(out, "retrospective.incomplete") {
		t.Error(out)
	}
	run(exitReviewGate, "retrospective", "record", "--milestone", "M1", "--by", "dev")
	var p map[string]interface{}
	_ = json.Unmarshal(raw, &p)
	p["summary"], p["bottlenecks"] = "one task, nothing to change", []string{}
	raw, _ = json.Marshal(p)
	mustWrite(t, r.path(".axiom/retrospectives/M1.json"), raw)
	run(0, "retrospective", "check", "--milestone", "M1")
	if out := run(0, "retrospective", "record", "--milestone", "M1", "--by", "dev"); !strings.Contains(out, `"retrospectives_due": []`) {
		t.Error(out)
	}
	run(0, "claim", "PRJ-002", "--owner", "dev")
	for _, bad := range [][]string{{"retrospective"}, {"retrospective", "plan"}, {"retrospective", "apply-all", "--milestone", "M1"}, {"retrospective", "approve", "--milestone", "M1", "--expect-revision", "1"}, {"retrospective", "check", "--milestone", "M9"}, {"skills", "resolve", "--role", "retrospective", "--task", "PRJ-009"}} {
		if code, _ := cli(t, append(bad, "--root", r.root)...); code != exitBadInput {
			t.Errorf("%v: exit %d", bad, code)
		}
	}
}

// A draft that cannot be written never undoes the closure, and any milestone id
// can have its retrospective (review M7-RETRO F2).
func TestFailedDraftKeepsTheClosure(t *testing.T) {
	r, run := closableProject(t, "v1.0")
	mustWrite(t, r.path(".axiom/retrospectives"), []byte("not a directory\n"))
	if out := run(0, "done", "PRJ-001"); !strings.Contains(out, `"error"`) || !strings.Contains(out, `"status": "DONE"`) {
		t.Fatal(out)
	}
	if out := run(0, "status"); !strings.Contains(out, `"retrospectives_due": [`) {
		t.Fatal(out)
	}
	run(0, "validate")
	run(exitReviewGate, "claim", "PRJ-002", "--owner", "dev")
	if err := os.Remove(r.path(".axiom/retrospectives")); err != nil {
		t.Fatal(err)
	}
	if out := run(0, "retrospective", "plan", "--milestone", "v1.0"); !strings.Contains(out, `"path": ".axiom/retrospectives/v1%2E0.json"`) {
		t.Fatal(out)
	}
	raw, _ := os.ReadFile(r.path(".axiom/retrospectives/v1%2E0.json"))
	var p map[string]interface{}
	_ = json.Unmarshal(raw, &p)
	p["summary"], p["bottlenecks"] = "nothing to change", []string{}
	raw, _ = json.Marshal(p)
	mustWrite(t, r.path(".axiom/retrospectives/v1%2E0.json"), raw)
	run(0, "retrospective", "record", "--milestone", "v1.0", "--by", "dev")
	run(0, "claim", "PRJ-002", "--owner", "dev")
}

// A completed plan does not outlive the closure it was made for (review M7-RETRO
// I1), and later work elsewhere does not make it old.
func TestPlanOfAnEarlierClosureIsRefused(t *testing.T) {
	r, run := closableProject(t, "M1")
	complete := func() {
		t.Helper()
		raw, err := os.ReadFile(r.path(".axiom/retrospectives/M1.json"))
		if err != nil {
			t.Fatal(err)
		}
		var p map[string]interface{}
		_ = json.Unmarshal(raw, &p)
		p["summary"], p["bottlenecks"] = "nothing to change", []string{}
		raw, _ = json.Marshal(p)
		mustWrite(t, r.path(".axiom/retrospectives/M1.json"), raw)
	}
	run(0, "done", "PRJ-001")
	complete()
	run(0, "retrospective", "record", "--milestone", "M1", "--by", "dev")
	run(0, "reopen", "PRJ-001", "--reason", "defect")
	run(exitReviewGate, "retrospective", "check", "--milestone", "M1")
	run(0, "claim", "PRJ-001", "--owner", "dev")
	now, _ := domain.Load(r.path("tasks.json"))
	run(0, "submit", "PRJ-001", "--claim", *now.Tasks[0].ClaimID, "--evidence", "PRJ-001-AC01:ev.md:PASS")
	run(0, "review", "PRJ-001", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
	if out := run(0, "done", "PRJ-001"); !strings.Contains(out, "--replace") {
		t.Fatal(out)
	}
	if out := run(exitReviewGate, "retrospective", "check", "--milestone", "M1"); !strings.Contains(out, "retrospective.outdated") {
		t.Fatal(out)
	}
	run(exitReviewGate, "retrospective", "record", "--milestone", "M1", "--by", "dev")
	run(exitReviewGate, "claim", "PRJ-002", "--owner", "dev")

	lock, err := store.AcquireLock(r.root)
	if err != nil {
		t.Fatal(err)
	}
	run(exitState, "retrospective", "plan", "--milestone", "M1", "--replace") // like the other writers (I3, I4)
	if err := lock.Release(); err != nil {
		t.Fatal(err)
	}
	run(0, "retrospective", "plan", "--milestone", "M1", "--replace")
	complete()
	run(0, "retrospective", "record", "--milestone", "M1", "--by", "dev")
	run(0, "claim", "PRJ-002", "--owner", "dev")
	run(0, "retrospective", "check", "--milestone", "M1")
}

// D014: no new Micro plan while a Macro retrospective is due; a running one goes on.
func TestDueRetrospectiveHoldsANewMicroPlan(t *testing.T) {
	r, run := closableProject(t, "M1")
	run(0, "done", "PRJ-001")
	r.micro(0, "new")
	r.twoStepPlan()
	r.micro(exitReviewGate, "approve", "--by", "u", "--summary", "x", "--fingerprint", r.fingerprint()[:12])
	macro, _ := os.ReadFile(r.path("tasks.json"))
	for _, other := range []string{"[1]", "{\"execution_policy\": 3}", strings.Replace(string(macro), "\"due\"", "\"due_\"", 1)} {
		if err := os.WriteFile(r.path("tasks.json"), []byte(other), 0o644); err != nil {
			t.Fatal(err)
		}
		r.approve() // not a Macro backlog, or nothing due
	}
	mustWrite(t, r.path("tasks.json"), macro)
	r.micro(exitReviewGate, "approve", "--by", "u", "--summary", "x", "--fingerprint", r.fingerprint()[:12]) // approved, never started (K3)
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	r.approve() // running
}

// AXI-036 from the command line: a proposal holds the next milestone until it is
// decided, by a person or by the team of a run, and can be rolled back.
func TestDecisionsFromTheCommandLine(t *testing.T) {
	r, run := closableProject(t, "M1")
	raw, _ := os.ReadFile(r.path("tasks.json"))
	var tr domain.Tracker
	_ = json.Unmarshal(raw, &tr)
	// a second task in M2, besides its gate
	extra := *tr.Tasks[1]
	extra.ID, extra.Category, extra.Risk = "PRJ-003", "docs", "low"
	extra.Specification = strings.Replace(extra.Specification, "prj-002", "prj-003", 1)
	spec, _ := os.ReadFile(r.path(tr.RequirementsSource))
	spec = append(spec, "\n<a id=\"prj-003\"></a>\nz\n"...)
	mustWrite(t, r.path(tr.RequirementsSource), spec)
	tr.RequirementsSHA256 = fmt.Sprintf("%x", sha256.Sum256(spec))
	extra.AcceptanceCriteria = []domain.AcceptanceCriterion{{ID: "PRJ-003-AC01", Description: "x"}}
	block := "B"
	extra.ReviewBlock = &block
	tr.Tasks = append(tr.Tasks, &extra)
	for i := range tr.Milestones {
		if tr.Milestones[i].ID == "M2" {
			tr.Milestones[i].TaskCount++
		}
	}
	raw, _ = json.MarshalIndent(&tr, "", "  ")
	mustWrite(t, r.path("tasks.json"), raw)
	run(0, "done", "PRJ-001")
	raw, _ = os.ReadFile(r.path(".axiom/retrospectives/M1.json"))
	var p map[string]interface{}
	_ = json.Unmarshal(raw, &p)
	p["summary"], p["rollback"] = "s", "r"
	p["bottlenecks"] = []interface{}{map[string]interface{}{"id": "B1", "metrics": []string{"tasks.reopened"}, "evidence": "e", "cause": "c"}}
	p["acceptance"] = []interface{}{map[string]interface{}{"metric": "tasks.reopened", "op": "<=", "value": 0}}
	change := func(id string, proposed interface{}) map[string]interface{} {
		return map[string]interface{}{"id": id, "bottlenecks": []string{"B1"}, "current": "DEEP", "proposed": proposed, "rationale": "r", "risks": []string{"r"}, "benefit": "b", "quality_impact": "q"}
	}
	recal := map[string]interface{}{"kind": "review_recalibration", "category": "docs", "risk": "low", "from": "DEEP", "to": "FAST", "tasks": []string{"PRJ-003"}}
	p["changes"] = []interface{}{change("CH-1", recal), change("CH-2", "a note")}
	save := func() {
		raw, _ := json.Marshal(p)
		mustWrite(t, r.path(".axiom/retrospectives/M1.json"), raw)
	}
	save()
	run(exitReviewGate, "retrospective", "check", "--milestone", "M1") // FAST
	recal["to"] = "STANDARD"
	save()
	if out := run(0, "retrospective", "record", "--milestone", "M1", "--by", "dev"); !strings.Contains(out, `"change": "CH-2"`) {
		t.Fatal(out)
	}
	for _, cmd := range []string{"status", "ready", "handoff"} {
		if out := run(0, cmd); !strings.Contains(out, `"decisions_due": [`) {
			t.Error(cmd, out)
		}
	}
	if out := run(0, "handoff", "--markdown"); !strings.Contains(out, "## Proposals to decide\n\n- M1 CH-1: keep | proposed (no") {
		t.Error(out)
	}
	authorize := func(args ...string) {
		t.Helper()
		args = append([]string{"run", "authorize", "--agent", "dev", "--milestone", "M1", "--milestone", "M2"}, args...)
		out := run(0, args...)
		i := strings.Index(out, `"fingerprint": "`) + len(`"fingerprint": "`)
		run(0, append(args, "--by", "user", "--fingerprint", out[i:i+12])...)
	}
	authorize("--kind", "development", "--mode", "ADAPTIVE_AUTOPILOT")
	run(exitBadInput, "run", "authorize", "--agent", "dev", "--milestone", "M2", "--kind", "process", "--change", "review_recalibration", "--class", "docs/low", "--criterion", "tasks.reopened<=NaN")
	authorize("--kind", "process", "--change", "review_recalibration", "--class", "docs/low", "--criterion", "tasks.reopened<=0")
	if out := run(0, "retrospective", "config", "--max-agents", "2", "--by", "user"); !strings.Contains(out, `"max_agents": 2`) || !strings.Contains(out, `"rule": "plurality"`) {
		t.Fatal(out)
	}
	run(exitReviewGate, "retrospective", "config", "--rule", "majority", "--by", "dev")
	run(exitReviewGate, "retrospective", "convene", "--milestone", "M1", "--agent", "dev") // no run
	start := []string{"run", "start", "--agent", "dev", "--mode", "ADAPTIVE_AUTOPILOT", "--authorization", "A1", "--process-authorization", "A2"}
	run(0, append(start, "--milestone", "M2")...)
	run(exitReviewGate, "retrospective", "convene", "--milestone", "M1", "--agent", "dev") // M1 is not of this run
	run(0, "run", "stop", "--by", "dev", "--reason", "wider")
	run(0, start...)
	var got struct {
		Data struct {
			Team     domain.Team
			Decision domain.Decision
		}
	}
	if err := json.Unmarshal([]byte(run(0, "retrospective", "convene", "--milestone", "M1", "--agent", "dev")), &got); err != nil || len(got.Data.Team.Seats) != 2 {
		t.Fatal(err, got)
	}
	seats := got.Data.Team.Seats
	vote := func(code int, change, agent, option string) string {
		return run(code, "retrospective", "vote", "--milestone", "M1", "--change", change, "--agent", agent, "--option", option, "--reason", "good for the project")
	}
	if out := vote(0, "CH-1", seats[0], "proposed"); strings.Contains(out, `"decision":`) || !strings.Contains(out, `"waiting": [`) {
		t.Fatal(out)
	}
	if out := vote(0, "CH-1", seats[1], "proposed"); !strings.Contains(out, `"run": "R2"`) || !strings.Contains(out, `"to": "STANDARD"`) {
		t.Fatal(out)
	}
	vote(exitReviewGate, "CH-2", seats[0], "proposed") // it does not say what it touches
	run(exitReviewGate, "claim", "PRJ-003", "--owner", "dev")
	choose := func(code int, args ...string) string {
		return run(code, append([]string{"retrospective", "choose", "--milestone", "M1", "--change", "CH-2", "--reason", "x"}, args...)...)
	}
	choose(exitReviewGate, "--option", "keep", "--by", "dev")
	choose(exitBadInput, "--option", "keep", "--new", "x", "--by", "user")
	choose(exitBadInput, "--by", "user")
	if out := choose(0, "--new", "write shorter notes", "--by", "user"); !strings.Contains(out, `"decisions_due": []`) || !strings.Contains(out, `"option": "new"`) {
		t.Fatal(out)
	}
	if out := run(0, "retrospective", "rollback", "C1", "--by", "dev", "--reason", "worse"); !strings.Contains(out, `"restored": [`) || !strings.Contains(out, `"policy_version": 4`) {
		t.Fatal(out)
	}
	run(0, "claim", "PRJ-003", "--owner", "dev")
	run(0, "validate")
	raw, _ = os.ReadFile(r.path("tasks.json"))
	mustWrite(t, r.path("tasks.json"), []byte(strings.Replace(string(raw), `"retrospective": {`, `"retrospective": {"reopened": ["M1"],`, 1)))
	for _, cmd := range []string{"status", "ready", "handoff"} {
		if out := run(0, cmd); !strings.Contains(out, `"gates_reopened": [`) {
			t.Error(cmd, out)
		}
	}
	if out := run(0, "handoff", "--markdown"); !strings.Contains(out, "## Gates reopened\n\n- M1:") {
		t.Error(out)
	}
}
