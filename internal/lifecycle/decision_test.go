package lifecycle

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/domain"
	"axiom/internal/process"
)

const lower = `{"kind": "review_recalibration", "category": "docs", "risk": "low", "from": "DEEP", "to": "STANDARD", "tasks": ["AXI-002", "AXI-003"]}`

// proposed is a project whose first milestone was closed with a retrospective
// that proposes the given changes (CH-1, CH-2...), recorded by the coordinator.
func proposed(t *testing.T, changes ...string) string {
	t.Helper()
	root := retroRepo(t, true)
	edit(t, root, func(tr *domain.Tracker) {
		for _, task := range tr.Tasks[1:] {
			task.ExecutionMode, task.Category, task.Risk = strPtr("DEEP"), "docs", "low"
		}
	})
	commitAll(t, root, "classes")
	closeGate(t, root)
	if _, _, err := process.Draft(root, "M0", false); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, filepath.FromSlash(process.PlanPath("M0", false)))
	raw, _ := os.ReadFile(path)
	var p map[string]interface{}
	_ = json.Unmarshal(raw, &p)
	p["summary"], p["rollback"] = "reviews found nothing", "go back if findings.gate_only grows"
	p["bottlenecks"] = []interface{}{map[string]interface{}{"id": "B1", "metrics": []string{"tasks.reopened"}, "evidence": "e", "cause": "c"}}
	p["acceptance"] = []interface{}{map[string]interface{}{"metric": "tasks.reopened", "op": "<=", "value": 0}}
	list := []interface{}{}
	for i, c := range changes {
		list = append(list, map[string]interface{}{"id": "CH-" + string(rune('1'+i)), "bottlenecks": []string{"B1"}, "current": map[string]string{"docs/low": "DEEP"},
			"proposed": json.RawMessage(c), "rationale": "r", "risks": []string{"r"}, "benefit": "b", "quality_impact": "q"})
	}
	p["changes"] = list
	raw, _ = json.Marshal(p)
	writeFile(t, root, process.PlanPath("M0", false), string(raw))
	if _, err := RecordRetrospective(root, "M0", "coordinator", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	return root
}

func adaptive(t *testing.T, root string, p domain.Authorization) {
	t.Helper()
	if err := start(t, root, domain.Run{Mode: domain.ModeAdaptive, Development: grant(t, root, dev("M0", "M1")), Process: grant(t, root, p), Milestones: []string{"M1"}}); err != nil {
		t.Fatal(err)
	}
}

func apply(t *testing.T, root, change string) error {
	t.Helper()
	_, err := ApplyChange(root, "M0", change, "coordinator", "within the limits", rev(t, root))
	return err
}

func levels(t *testing.T, root string) string {
	t.Helper()
	out := []string{}
	for _, task := range mustLoad(t, root).Tasks {
		out = append(out, *task.ExecutionMode)
	}
	return strings.Join(out, " ")
}

// AXI-036-AC01, AC03, AC04: an adaptive run applies a change, records why, and
// the change can be taken back.
func TestAdaptiveRunAppliesAndRollsBack(t *testing.T) {
	root := proposed(t, lower)
	adaptive(t, root, proc("M1"))
	_, err := Claim(root, "AXI-002", "coordinator", "", "", rev(t, root))
	wantText(t, err, KindGate, "proposes CH-1, which has no decision yet")
	if st := domain.Status(mustLoad(t, root)); len(st.Ready) != 0 || len(st.Undecided) != 1 {
		t.Fatalf("%+v", st)
	}
	if err := apply(t, root, "CH-1"); err != nil {
		t.Fatal(err)
	}
	tr := mustLoad(t, root)
	d := tr.Process.Decisions[0]
	if levels(t, root) != "DEEP STANDARD STANDARD DEEP" || tr.Process.PolicyVersion != 2 || len(domain.DecisionsDue(tr)) != 0 {
		t.Fatal(levels(t, root), tr.Process.PolicyVersion)
	}
	if d.Run != "R1" || d.Authorization != "A2" || d.PolicyVersion != 2 || d.Reason != "within the limits" || !strings.Contains(string(d.Before), "DEEP") || !strings.Contains(string(d.After), "STANDARD") ||
		len(d.Metrics) != 1 || d.Metrics[0].ID != "tasks.reopened" || *d.Metrics[0].Value != 0 || len(d.Tasks) != 2 || d.Tasks[0].From != "DEEP" {
		t.Fatalf("%+v", d)
	}
	wantText(t, apply(t, root, "CH-1"), KindState, "already applied")
	claimNext(t, root, "AXI-002")
	back := func(id, by, why string) error {
		_, err := RollbackChange(root, id, by, why, rev(t, root))
		return err
	}
	wantKind(t, back("C1", "coordinator", " "), KindInput, "no reason")
	wantKind(t, back("C9", "coordinator", "x"), KindInput, "unknown")
	if err := back("C1", "coordinator", "findings grew"); err != nil { // to the stricter level: the agent may
		t.Fatal(err)
	}
	tr = mustLoad(t, root)
	r := tr.Process.Decisions[0].Rollback
	if levels(t, root) != "DEEP STANDARD DEEP DEEP" || strings.Join(r.Restored, " ") != "AXI-003" || strings.Join(r.Kept, " ") != "AXI-002" || r.Reason != "findings grew" || r.PolicyVersion != 3 || tr.Process.PolicyVersion != 3 {
		t.Fatalf("%s %+v", levels(t, root), r)
	}
	if strings.Contains(*tr.Tasks[2].ModeRationale, "C1") || !strings.Contains(*tr.Tasks[1].ModeRationale, "[C1: DEEP to STANDARD]") {
		t.Fatal(*tr.Tasks[2].ModeRationale)
	}
	wantText(t, back("C1", "owner", "x"), KindState, "already rolled back")
}

// AXI-036-AC02: outside the limits nothing changes and the proposal stays pending.
func TestApplyStaysWithinItsLimits(t *testing.T) {
	with := func(old, new string) string { return strings.Replace(lower, old, new, 1) }
	other := func(fn func(a *domain.Authorization)) domain.Authorization {
		a := proc("M1")
		fn(&a)
		return a
	}
	cases := []struct {
		name, change string
		auth         domain.Authorization
		prepare      func(tr *domain.Tracker)
		kind         Kind
		text         string
	}{
		{"gate", with(`"AXI-003"`, `"AXI-004"`), proc("M1"), nil, KindGate, "AXI-004 is a gate"},
		{"closed", with(`"AXI-003"`, `"AXI-001"`), proc("M1"), nil, KindGate, "outside the scope"},
		{"unknown", with(`"AXI-003"`, `"AXI-999"`), proc("M1"), nil, KindInput, "unknown task"},
		{"twice", with(`"AXI-003"`, `"AXI-002"`), proc("M1"), nil, KindGate, "AXI-002 is not DEEP"},
		{"started", lower, proc("M1"), func(tr *domain.Tracker) { tr.Tasks[2].Attempt = 1 }, KindGate, "AXI-003 has already started"},
		{"class of the task", lower, proc("M1"), func(tr *domain.Tracker) { tr.Tasks[2].Category = "core" }, KindGate, "not of class"},
		{"class of the authorization", lower, other(func(a *domain.Authorization) { a.Classes = []string{"docs/high"} }), nil, KindGate, "does not cover the class"},
		{"risk", with(`"low"`, `"high"`), proc("M1"), nil, KindGate, "only a person lowers"},
		{"unmet", lower, other(func(a *domain.Authorization) { a.Criteria[0].Op, a.Criteria[0].Value = ">=", number(1) }), nil, KindGate, "tasks.reopened is 0 in M0, not >= 1"},
		{"unmeasured", lower, other(func(a *domain.Authorization) { a.Criteria[0].Metric = "tokens.total" }), nil, KindGate, "not measured completely"},
		{"unknown metric", lower, other(func(a *domain.Authorization) { a.Criteria[0].Metric = "x" }), nil, KindGate, "not measured completely"},
		{"other kind", `{"kind": "skip_checks"}`, proc("M1"), nil, KindGate, "applies only a review_recalibration"},
	}
	for _, x := range cases {
		x := x
		t.Run(x.name, func(t *testing.T) {
			t.Parallel()
			root := proposed(t, x.change)
			adaptive(t, root, x.auth)
			if x.prepare != nil {
				edit(t, root, x.prepare)
			}
			before := levels(t, root)
			wantText(t, apply(t, root, "CH-1"), x.kind, x.text)
			if tr := mustLoad(t, root); levels(t, root) != before || len(domain.DecisionsDue(tr)) != 1 || tr.Process.PolicyVersion != 1 || tr.CurrentRun().State != domain.RunActive {
				t.Fatal("something changed", levels(t, root))
			}
		})
	}
	t.Run("authorization", func(t *testing.T) {
		root := proposed(t, lower)
		wantText(t, apply(t, root, "CH-1"), KindGate, "no adaptive run")
		adaptive(t, root, proc("M1"))
		_, err := ApplyChange(root, "M0", "CH-1", "somebody", "x", rev(t, root))
		wantText(t, err, KindGate, "belongs to")
		if _, err := Revoke(root, "A2", "owner", "no", rev(t, root)); err != nil {
			t.Fatal(err)
		}
		wantText(t, apply(t, root, "CH-1"), KindGate, "was revoked")
		if _, err := StopRun(root, "owner", "pause", false, rev(t, root)); err != nil {
			t.Fatal(err)
		}
		wantText(t, apply(t, root, "CH-1"), KindGate, "is stopped")
	})
	t.Run("plan", func(t *testing.T) {
		root := proposed(t, lower)
		adaptive(t, root, proc("M1"))
		path := process.PlanPath("M0", false)
		raw, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		writeFile(t, root, path, strings.Replace(string(raw), "AXI-003", "AXI-002", 1))
		wantText(t, apply(t, root, "CH-1"), KindGate, "not the plan that was recorded")
		writeFile(t, root, path, string(raw))
		wantText(t, apply(t, root, "CH-7"), KindInput, "has no change")
		_, err := ApplyChange(root, "M1", "CH-1", "coordinator", "x", rev(t, root))
		wantKind(t, err, KindState, "not recorded")
	})
}

// What the plan measured decides, and what the owner approved elsewhere holds.
func TestApplyReadsTheRecordedPlan(t *testing.T) {
	recorded := func(fn func(p map[string]interface{})) string { // a project whose recorded plan says so
		root := proposed(t, lower)
		adaptive(t, root, proc("M1"))
		path := process.PlanPath("M0", false)
		raw, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		var p map[string]interface{}
		_ = json.Unmarshal(raw, &p)
		fn(p)
		raw, _ = json.Marshal(p)
		writeFile(t, root, path, string(raw))
		edit(t, root, func(tr *domain.Tracker) {
			tr.ExecutionPolicy.Retrospective.Recorded[0].SHA256 = fmt.Sprintf("%x", sha256.Sum256(raw))
		})
		return root
	}
	root := recorded(func(p map[string]interface{}) {
		p["required_changes"] = []interface{}{map[string]interface{}{"id": process.RestoreID, "current": "a", "proposed": "b"}}
	})
	wantText(t, apply(t, root, "CH-1"), KindGate, "quality got worse")
	root = recorded(func(p map[string]interface{}) {
		for _, m := range p["metrics"].([]interface{}) {
			if m := m.(map[string]interface{}); m["id"] == "tasks.reopened" {
				m["expected"] = 5 // a lower bound
			}
		}
	})
	wantText(t, apply(t, root, "CH-1"), KindGate, "not measured completely")

	root = proposed(t, lower)
	if err := start(t, root, domain.Run{Mode: domain.ModeAutopilot, Development: grant(t, root, dev("M1"))}); err != nil {
		t.Fatal(err)
	}
	wantText(t, apply(t, root, "CH-1"), KindGate, "no adaptive run")

}

// AXI-036-AC04 (D014): every proposal needs the decision of a person who did not
// make it; then new plans start.
func TestEveryProposalIsDecidedByAPerson(t *testing.T) {
	root := proposed(t, lower, `{"guide": "shorter briefs"}`, strings.Replace(strings.Replace(lower, `"DEEP"`, `"X"`, 1), "review_recalibration", "other", 1))
	say := func(change, outcome, by string) error {
		_, err := Decide(root, "M0", change, outcome, by, "because", rev(t, root))
		return err
	}
	wantText(t, say("CH-1", domain.OutcomeApplied, "Coordinator"), KindGate, "a person decides")
	wantKind(t, say("CH-1", domain.OutcomeApplied, " "), KindInput, "nobody")
	grant(t, root, domain.Authorization{Kind: domain.AuthDevelopment, Agent: "helper", Milestones: []string{"M1"}, Modes: domain.RunModes})
	wantText(t, say("CH-1", domain.OutcomeRefused, "helper"), KindGate, "a person decides")
	for i, x := range [][2]string{{"CH-1", domain.OutcomePostponed}, {"CH-2", domain.OutcomeApplied}, {"CH-3", domain.OutcomeRefused}} {
		_, err := Claim(root, "AXI-002", "coordinator", "", "", rev(t, root))
		wantText(t, err, KindGate, "has no decision yet")
		if err := say(x[0], x[1], "owner"); err != nil {
			t.Fatal(i, err)
		}
	}
	wantText(t, say("CH-3", domain.OutcomeApplied, "owner"), KindState, "already refused")
	if levels(t, root) != "DEEP DEEP DEEP DEEP" {
		t.Fatal(levels(t, root))
	}
	if err := say("CH-1", domain.OutcomeApplied, "owner"); err != nil { // postponed: decided again
		t.Fatal(err)
	}
	if levels(t, root) != "DEEP STANDARD STANDARD DEEP" || mustLoad(t, root).Process.PolicyVersion != 3 {
		t.Fatal(levels(t, root))
	}
	_, err := RollbackChange(root, "C2", "owner", "x", rev(t, root))
	wantKind(t, err, KindState, "a change made by a person")
	claimNext(t, root, "AXI-002")
}

// A rollback that lowers reviews is for a person, and it does not undo a later change.
func TestRollbackLimits(t *testing.T) {
	raise := strings.NewReplacer(`"from": "DEEP", "to": "STANDARD"`, `"from": "STANDARD", "to": "DEEP"`).Replace(lower)
	root := proposed(t, lower, raise)
	for _, c := range []string{"CH-1", "CH-2"} {
		if _, err := Decide(root, "M0", c, domain.OutcomeApplied, "owner", "x", rev(t, root)); err != nil {
			t.Fatal(err)
		}
	}
	grant(t, root, dev("M1"))
	_, err := RollbackChange(root, "C1", "owner", "x", rev(t, root))
	wantText(t, err, KindState, "nothing to restore")
	_, err = RollbackChange(root, "C2", "coordinator", "x", rev(t, root))
	wantText(t, err, KindGate, "lowers reviews")
	if _, err := RollbackChange(root, "C2", "owner", "x", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if levels(t, root) != "DEEP STANDARD STANDARD DEEP" {
		t.Fatal(levels(t, root))
	}
}

// FAST, or anything malformed, does not even reach a decision.
func TestRecalibrationIsStrict(t *testing.T) {
	for _, bad := range []string{strings.Replace(lower, `"STANDARD"`, `"FAST"`, 1), strings.Replace(lower, `"STANDARD"`, `"DEEP"`, 1), strings.Replace(lower, `["AXI-002", "AXI-003"]`, `[]`, 1),
		strings.Replace(lower, `"tasks"`, `"Tasks": ["AXI-004"], "tasks"`, 1), strings.Replace(lower, `"risk": "low"`, `"risk": "low", "checks": "none"`, 1), strings.Replace(lower, `"docs"`, `""`, 1)} {
		if r, err := (process.Change{Proposed: json.RawMessage(bad)}).Recalibration(); err == nil {
			t.Errorf("%s: %+v", bad, r)
		}
	}
	if r, err := (process.Change{Proposed: json.RawMessage(lower)}).Recalibration(); err != nil || r == nil || len(r.Tasks) != 2 {
		t.Error(r, err)
	}
	if r, err := (process.Change{Proposed: json.RawMessage(`["x"]`)}).Recalibration(); err != nil || r != nil {
		t.Error(r, err)
	}
}

func TestDecisionsAreValidated(t *testing.T) {
	root := proposed(t, lower)
	adaptive(t, root, proc("M1"))
	if err := apply(t, root, "CH-1"); err != nil {
		t.Fatal(err)
	}
	for i, change := range []func(d *domain.Decision){
		func(d *domain.Decision) { d.ID = "C7" }, func(d *domain.Decision) { d.Outcome = "maybe" }, func(d *domain.Decision) { d.By = " " }, func(d *domain.Decision) { d.Reason = "" },
		func(d *domain.Decision) { d.PolicyVersion = 9 }, func(d *domain.Decision) { d.Authorization = "" }, func(d *domain.Decision) { d.Outcome = domain.OutcomeRefused },
		func(d *domain.Decision) { d.Tasks, d.Rollback = nil, &domain.Rollback{} },
	} {
		tr := mustLoad(t, root)
		change(tr.Process.Decisions[0])
		if errs := domain.Validate(tr, root); len(errs) == 0 || errs[0].Code != "run.invalid" {
			t.Errorf("%d: %v", i, errs)
		}
	}
	for _, class := range [][2]string{{"docs", ""}, {"", "low"}, {"a/b", "low"}, {"docs", "none"}} {
		tr := mustLoad(t, root)
		tr.Tasks[3].Category, tr.Tasks[3].Risk = class[0], class[1]
		if errs := domain.Validate(tr, root); len(errs) == 0 || errs[0].Code != "schema.class" {
			t.Errorf("%v: %v", class, errs)
		}
	}
}
