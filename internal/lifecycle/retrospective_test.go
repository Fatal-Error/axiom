package lifecycle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"axiom/internal/domain"
	"axiom/internal/process"
)

// retroRepo: milestone M1 with only its gate, then M2; retrospectives enabled or not.
func retroRepo(t *testing.T, enabled bool) string {
	t.Helper()
	root := chainRepo(t)
	edit(t, root, func(tr *domain.Tracker) {
		tr.Tasks[0].Milestone, tr.Tasks[0].ExecutionMode, tr.Tasks[0].ReviewBlock = "M0", strPtr("DEEP"), strPtr("G0")
		tr.Milestones = []domain.Milestone{{ID: "M0", TaskCount: 1}, {ID: "M1", TaskCount: 3}}
		tr.AuthorizedMilestones = []string{"M0", "M1"}
		tr.ExecutionPolicy.Gates["M0"] = "AXI-001"
		if enabled {
			tr.ExecutionPolicy.Retrospective = &domain.Retrospectives{}
		}
	})
	commitAll(t, root, "two milestones")
	return root
}

func closeGate(t *testing.T, root string) {
	t.Helper()
	submitOK(t, root, "AXI-001", claimNext(t, root, "AXI-001"), work(t, root, "AXI-001", "x"))
	approve(t, root, "AXI-001")
	if _, err := Done(root, []string{"AXI-001"}, "", "", rev(t, root)); err != nil {
		t.Fatal(err)
	}
}

func finishPlan(t *testing.T, root, m string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(process.PlanPath(m, false)))
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var p map[string]interface{}
	_ = json.Unmarshal(raw, &p)
	p["summary"], p["bottlenecks"] = "nothing to change", []string{}
	raw, _ = json.Marshal(p)
	writeFile(t, root, process.PlanPath(m, false), string(raw))
}

// AXI-034-AC04: closing the gate makes the retrospective due and holds the next
// milestone until a plan that passes the check is recorded.
func TestRetrospectiveHoldsTheNextMilestone(t *testing.T) {
	root := retroRepo(t, true)
	if _, err := RecordRetrospective(root, "M0", "c", false, rev(t, root)); err == nil {
		t.Fatal("recorded with the gate open")
	} else {
		wantKind(t, err, KindState, "gate open")
	}
	closeGate(t, root)
	tr := mustLoad(t, root)
	if st := domain.Status(tr); !reflect.DeepEqual(st.RetroDue, []string{"M0"}) || len(st.Ready) != 0 {
		t.Fatalf("%+v", st)
	}
	_, err := Claim(root, "AXI-002", "c", "", "", rev(t, root))
	wantKind(t, err, KindGate, "claim of the next milestone")
	_, err = RecordRetrospective(root, "M0", "c", false, rev(t, root))
	wantKind(t, err, KindInput, "no plan")
	if _, _, err := process.Draft(root, "M0", false); err != nil {
		t.Fatal(err)
	}
	_, err = RecordRetrospective(root, "M0", "c", false, rev(t, root))
	wantKind(t, err, KindGate, "draft not completed")
	finishPlan(t, root, "M0")
	_, err = RecordRetrospective(root, "M0", " ", false, rev(t, root))
	wantKind(t, err, KindInput, "anonymous")
	stale := *rev(t, root) - 1
	if _, err = RecordRetrospective(root, "M0", "c", false, &stale); err == nil {
		t.Fatal("stale revision accepted")
	}
	if _, err = RecordRetrospective(root, "M0", "c", false, rev(t, root)); err != nil {
		t.Fatal(err)
	}
	r := mustLoad(t, root).ExecutionPolicy.Retrospective
	if len(r.Due) != 0 || len(r.Recorded) != 1 || r.Recorded[0].Milestone != "M0" || len(r.Recorded[0].SHA256) != 64 {
		t.Fatalf("%+v", r)
	}
	claimNext(t, root, "AXI-002")
}

// Reopening the gate cancels the retrospective, closing it again asks for a new one.
func TestReopenedGateNeedsANewRetrospective(t *testing.T) {
	root := retroRepo(t, true)
	closeGate(t, root)
	if _, err := Reopen(root, "AXI-001", "r", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if due := domain.RetrospectivesDue(mustLoad(t, root)); len(due) != 0 {
		t.Fatal(due)
	}
	closeGate(t, root)
	if _, _, err := process.Draft(root, "M0", false); err != nil {
		t.Fatal(err)
	}
	finishPlan(t, root, "M0")
	if _, err := RecordRetrospective(root, "M0", "c", false, rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if _, err := Reopen(root, "AXI-001", "r", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if r := mustLoad(t, root).ExecutionPolicy.Retrospective; len(r.Recorded) != 0 {
		t.Fatalf("%+v", r)
	}
}

// A project that did not opt in behaves as before.
func TestRetrospectiveIsOptIn(t *testing.T) {
	root := retroRepo(t, false)
	closeGate(t, root)
	if mustLoad(t, root).ExecutionPolicy.Retrospective != nil {
		t.Fatal("enabled by itself")
	}
	_, err := RecordRetrospective(root, "M0", "c", false, rev(t, root))
	wantKind(t, err, KindState, "not enabled")
	claimNext(t, root, "AXI-002")
}

func TestRetrospectiveStateIsValidated(t *testing.T) {
	record := domain.RetroRecord{Milestone: "M0", Plan: "p", SHA256: string(make([]byte, 64)), By: "c", At: "t"}
	for i, r := range []domain.Retrospectives{{Due: []string{"M0"}}, {Due: []string{"M7"}}, {Recorded: []domain.RetroRecord{record, record}}, {Recorded: []domain.RetroRecord{{Milestone: "M0"}}}} {
		root := retroRepo(t, true)
		edit(t, root, func(tr *domain.Tracker) { *tr.ExecutionPolicy.Retrospective = r })
		if errs := domain.Validate(mustLoad(t, root), root); len(errs) == 0 || errs[0].Code != "retrospective.invalid" {
			t.Errorf("%d: %v", i, errs)
		}
	}
}

// D014: nothing new starts, wherever it is in the list; what already runs goes on.
func TestDueRetrospectiveHoldsWhatHasNotStarted(t *testing.T) {
	tr := &domain.Tracker{Milestones: []domain.Milestone{{ID: "new"}, {ID: "running"}, {ID: "released"}, {ID: "closed"}, {ID: "next"}, {ID: "ahead"}},
		Tasks: []*domain.Task{{Milestone: "new", Status: "TODO"}, {Milestone: "running", Status: "TODO"}, {Milestone: "running", Status: "REVIEW"},
			{Milestone: "released", Status: "TODO", Attempt: 1}, {Milestone: "closed", Status: "DONE"}, {Milestone: "next", Status: "TODO"},
			{Milestone: "ahead", Status: "TODO"}, {Milestone: "ahead", Status: "IN_PROGRESS"}}}
	tr.ExecutionPolicy.Retrospective = &domain.Retrospectives{}
	if held := domain.HeldByRetrospective(tr); len(held) != 0 {
		t.Fatal(held)
	}
	tr.ExecutionPolicy.Retrospective.Due = []string{"closed"}
	for _, text := range []string{"retrospective of milestone closed is due", "proposes X"} {
		if held := domain.HeldByRetrospective(tr); len(held) != 2 || !strings.Contains(held["new"], text) || !strings.Contains(held["next"], text) {
			t.Fatal(held)
		}
		*tr.ExecutionPolicy.Retrospective = domain.Retrospectives{Recorded: []domain.RetroRecord{{Milestone: "closed", SHA256: "s", Changes: []domain.Proposal{{ID: "X"}}}}}
	}
	for outcome, held := range map[string]int{domain.OutcomeRefused: 0, domain.OutcomePostponed: 0, "": 2} {
		d := &domain.Decision{Milestone: "closed", PlanSHA256: "s", Change: "X", Outcome: outcome}
		if outcome == "" {
			d.PlanSHA256 = "of an earlier plan"
		}
		tr.Process = &domain.Process{Decisions: []*domain.Decision{d}}
		if got := domain.HeldByRetrospective(tr); len(got) != held {
			t.Fatal(outcome, got)
		}
	}
}
