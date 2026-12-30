package lifecycle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/domain"
	"axiom/internal/skills"
)

const childSkill = "---\n{\"id\":\"%ID%\",\"version\":\"1.0.0\",\"description\":\"d\",\"extends\":\"%BASE%\"}\n---\n\n## default: House rule {#house}\n%TEXT%\n"

func writeSkill(t *testing.T, root, id, base, text string) {
	t.Helper()
	writeFile(t, root, ".axiom/skills/"+id+"/SKILL.src.md", strings.NewReplacer("%ID%", id, "%BASE%", base, "%TEXT%", text).Replace(childSkill))
}

func mustLoad(t *testing.T, root string) *domain.Tracker {
	t.Helper()
	tr, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

func lockWith(root, by string, tasks map[string]*domain.SkillTask, t *testing.T) error {
	t.Helper()
	tr, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	next, errs := skills.PlanLock(root, tr, nil, tasks)
	if len(errs) > 0 {
		return errs
	}
	_, err = LockSkills(root, LockRequest{By: by, Fingerprint: next.Fingerprint()[:12], Tasks: tasks}, rev(t, root))
	return err
}

func lockOK(t *testing.T, root string) {
	t.Helper()
	if err := lockWith(root, "owner", nil, t); err != nil {
		t.Fatal(err)
	}
}

func edit(t *testing.T, root string, fn func(tr *domain.Tracker)) {
	t.Helper()
	path := filepath.Join(root, "tasks.json")
	tr, err := domain.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	fn(tr)
	raw, _ := json.MarshalIndent(tr, "", "  ")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

// AXI-032-AC01: a PASS must be of the type its criterion names.
func TestTypedEvidence(t *testing.T) {
	root := chainRepo(t)
	edit(t, root, func(tr *domain.Tracker) { tr.Tasks[0].AcceptanceCriteria[0].EvidenceType = "browser" })
	claim := claimNext(t, root, "AXI-001")
	head := work(t, root, "AXI-001", "x")
	send := func(result, kind string) error {
		ev := pass("AXI-001")
		ev[0].Result, ev[0].Type = result, kind
		_, _, err := Submit(root, "AXI-001", claim, head, ev, rev(t, root))
		return err
	}
	wantKind(t, send("PASS", "unit-test"), KindGate, "unit-test for browser")
	err := send("PASS", "")
	wantKind(t, err, KindGate, "untyped for browser")
	if !strings.Contains(err.Error(), "requires browser evidence") {
		t.Fatal(err)
	}
	wantKind(t, send("PASS", "screenshot"), KindInput, "unknown type")
	if err := send("PASS", "browser"); err != nil {
		t.Fatal(err)
	}
	// written by hand, the wrong type is refused too
	edit(t, root, func(tr *domain.Tracker) { tr.Tasks[0].Evidence[0].Type = "unit-test" })
	tr, _ := domain.Load(filepath.Join(root, "tasks.json"))
	if errs := domain.Validate(tr, root); len(errs) != 1 || errs[0].Code != "evidence.missing" {
		t.Fatal(errs)
	}
}

func TestStructuredFindings(t *testing.T) {
	root := chainRepo(t)
	submitOK(t, root, "AXI-001", claimNext(t, root, "AXI-001"), work(t, root, "AXI-001", "x"))
	ok := domain.Finding{ID: "F1", Severity: "P2", Blocking: true, Category: "correctness", Phase: "design", Summary: "s"}
	review := func(result string, change func(f *domain.Finding)) error {
		f := ok
		change(&f)
		_, _, err := ReviewFindings(root, []string{"AXI-001"}, "reviewer", result, "s", "", "", []domain.Finding{f}, rev(t, root))
		return err
	}
	for name, change := range map[string]func(f *domain.Finding){
		"severity": func(f *domain.Finding) { f.Severity = "high" }, "category": func(f *domain.Finding) { f.Category = "" },
		"phase": func(f *domain.Finding) { f.Phase = "later" }, "summary": func(f *domain.Finding) { f.Summary = " " },
		"id": func(f *domain.Finding) { f.ID = "" }, "P1 not blocking": func(f *domain.Finding) { f.Severity, f.Blocking = "P1", false },
		"P3 blocking": func(f *domain.Finding) { f.Severity = "P3" }, "other task": func(f *domain.Finding) { f.Task = "AXI-002" },
	} {
		wantKind(t, review("CHANGES_REQUESTED", change), KindInput, name)
	}
	wantKind(t, review("APPROVED", func(*domain.Finding) {}), KindInput, "approved with a blocking finding")
	if err := review("CHANGES_REQUESTED", func(f *domain.Finding) { f.Task = "AXI-001" }); err != nil {
		t.Fatal(err)
	}
	if got := loadTask(t, root, "AXI-001").Review.Findings; len(got) != 1 || got[0] != ok {
		t.Fatalf("%+v", got)
	}
}

// AXI-032-AC02 in Macro: only the owner's approval of the new lock lets writes
// resume, and what was claimed before must be claimed again.
func TestLockDivergenceBlocksWritesUntilApproved(t *testing.T) {
	root := chainRepo(t)
	writeSkill(t, root, "house-implement", "implement-generic", "one")
	submitOK(t, root, "AXI-001", claimNext(t, root, "AXI-001"), work(t, root, "AXI-001", "x"))
	approve(t, root, "AXI-001")
	if _, err := Done(root, []string{"AXI-001"}, "", "", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	wantKind(t, lockWith(root, "coordinator", nil, t), KindGate, "an agent approves its own lock")
	edit(t, root, func(tr *domain.Tracker) { tr.StateOwner = "main agent" })
	wantKind(t, lockWith(root, "Main  agent", nil, t), KindGate, "the same name, written differently")
	if _, err := LockSkills(root, LockRequest{By: "owner", Fingerprint: "0123456789ab"}, rev(t, root)); err == nil {
		t.Fatal("wrong fingerprint accepted")
	}
	lockOK(t, root)
	claim := claimNext(t, root, "AXI-002")
	if used := loadTask(t, root, "AXI-002").Skills; len(used) != 2 || used[0].ID != "house-implement" || used[1].ID != "review-generic" || !used[0].Fallback || used[0].Reason == "" {
		t.Fatalf("%+v", used)
	}
	submitOK(t, root, "AXI-002", claim, work(t, root, "AXI-002", "x"))

	writeSkill(t, root, "house-implement", "implement-generic", "two")
	before, _ := os.ReadFile(filepath.Join(root, "tasks.json"))
	_, _, err := Review(root, []string{"AXI-002"}, "reviewer", "APPROVED", "s", "", "", rev(t, root))
	wantKind(t, err, KindGate, "review")
	if !strings.Contains(err.Error(), "lock.skill_changed") {
		t.Fatal(err)
	}
	_, err = Block(root, "AXI-002", claim, "r", "", "u", "", rev(t, root))
	wantKind(t, err, KindGate, "block")
	_, err = Reopen(root, "AXI-001", "r", rev(t, root))
	wantKind(t, err, KindGate, "reopen")
	if after, _ := os.ReadFile(filepath.Join(root, "tasks.json")); string(after) != string(before) {
		t.Fatal("a refused write changed the tracker")
	}
	lockOK(t, root)
	_, _, err = Review(root, []string{"AXI-002"}, "reviewer", "APPROVED", "s", "", "", rev(t, root))
	wantKind(t, err, KindGate, "review of work done with the old skill")
	if !strings.Contains(err.Error(), "lock.claim_outdated") {
		t.Fatal(err)
	}
	if _, err = Block(root, "AXI-002", claim, "r", "", "u", "", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if _, err = Unblock(root, "AXI-002", "r", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if task := loadTask(t, root, "AXI-002"); task.Skills != nil || len(task.PreviousAttempts[0].Skills) != 2 {
		t.Fatalf("%+v", task)
	}
	submitOK(t, root, "AXI-002", claimNext(t, root, "AXI-002"), work(t, root, "AXI-002", "y"))
	approve(t, root, "AXI-002")
	// done checks the record too
	edit(t, root, func(tr *domain.Tracker) { tr.Tasks[1].Skills = nil })
	_, err = Done(root, []string{"AXI-002"}, "", "", rev(t, root))
	wantKind(t, err, KindGate, "done without resolved skills")
}

// DONE tasks are not affected: a skill only they used may change or disappear.
func TestLockIgnoresFinishedTasks(t *testing.T) {
	root := chainRepo(t)
	writeSkill(t, root, "java-implement", "implement-generic", "one")
	path := filepath.Join(root, ".axiom/skills/java-implement/SKILL.src.md")
	raw, _ := os.ReadFile(path)
	raw = []byte(strings.Replace(string(raw), `"extends"`, `"stack":"java","extends"`, 1))
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := lockWith(root, "owner", map[string]*domain.SkillTask{"AXI-001": {Stack: "java"}}, t); err != nil {
		t.Fatal(err)
	}
	if _, known := mustLoad(t, root).ExecutionPolicy.Skills.Skills["java-implement"]; !known {
		t.Fatal("the skill under test is not in the lock")
	}
	submitOK(t, root, "AXI-001", claimNext(t, root, "AXI-001"), work(t, root, "AXI-001", "x"))
	approve(t, root, "AXI-001")
	if _, err := Done(root, []string{"AXI-001"}, "", "", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), "one", "two", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	claimNext(t, root, "AXI-002")
}

// The approved specialization is what counts: if it disappears or changes stack,
// the generic skill does not replace it, even when another task has it pinned.
func TestLockBindsEachTaskToItsSkill(t *testing.T) {
	root := chainRepo(t)
	source := strings.Replace(strings.NewReplacer("%ID%", "java-implement", "%BASE%", "implement-generic", "%TEXT%", "x").Replace(childSkill), `"extends"`, `"stack":"java","extends"`, 1)
	rel := ".axiom/skills/java-implement/SKILL.src.md"
	writeFile(t, root, rel, source)
	if err := lockWith(root, "owner", map[string]*domain.SkillTask{"AXI-001": {Stack: "java"}}, t); err != nil {
		t.Fatal(err)
	}
	refused := func(what string) {
		t.Helper()
		_, err := Claim(root, "AXI-001", "coordinator", "", "", rev(t, root))
		wantKind(t, err, KindGate, what)
		if !strings.Contains(err.Error(), "approved with java-implement, now it would use implement-generic") {
			t.Fatal(err)
		}
	}
	writeFile(t, root, rel, strings.Replace(source, `"stack":"java"`, `"stack":"kotlin"`, 1))
	refused("other stack")
	if err := os.RemoveAll(filepath.Join(root, ".axiom")); err != nil {
		t.Fatal(err)
	}
	refused("removed")
	lockOK(t, root) // the owner accepts the fallback, on purpose
	claimNext(t, root, "AXI-001")
}

// A task added, or reopened, after the lock waits for a new one without
// stopping the others; a lock lost under a live claim can be approved again.
func TestLockRecovery(t *testing.T) {
	root := chainRepo(t)
	lockOK(t, root)
	edit(t, root, func(tr *domain.Tracker) {
		l := tr.ExecutionPolicy.Skills
		delete(l.Tasks, "AXI-002")
		l.Approval.Fingerprint = l.Fingerprint()
	})
	claim := claimNext(t, root, "AXI-001")
	submitOK(t, root, "AXI-001", claim, work(t, root, "AXI-001", "x"))
	_, err := Claim(root, "AXI-002", "coordinator", "", "", rev(t, root))
	wantKind(t, err, KindGate, "not locked")
	if !strings.Contains(err.Error(), "lock.task_not_locked") {
		t.Fatal(err)
	}
	edit(t, root, func(tr *domain.Tracker) { tr.ExecutionPolicy.Skills = nil })
	lockOK(t, root)
	claimNext(t, root, "AXI-002")
	approve(t, root, "AXI-001") // its record matches the skills approved again
}

func TestLockRefusals(t *testing.T) {
	root := chainRepo(t)
	if err := lockWith(root, "owner", map[string]*domain.SkillTask{"AXI-001": {Stack: "java", Required: true}}, t); err == nil || !strings.Contains(err.Error(), "resolve.specialization_missing") {
		t.Fatal(err)
	}
	if err := lockWith(root, "owner", map[string]*domain.SkillTask{"AXI-009": {}}, t); err == nil {
		t.Fatal("unknown task accepted")
	}
	lockOK(t, root)
	// browser evidence needs a browser: found at claim, before execution
	edit(t, root, func(tr *domain.Tracker) { tr.Tasks[0].AcceptanceCriteria[0].EvidenceType = "browser" })
	_, err := Claim(root, "AXI-001", "coordinator", "", "", rev(t, root))
	wantKind(t, err, KindGate, "browser")
	if _, err := ClaimWith(root, "AXI-001", "coordinator", "", "", []string{"browser"}, rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if _, err := Release(root, "AXI-001", liveClaim(t, root, "AXI-001"), "r", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	edit(t, root, func(tr *domain.Tracker) { tr.Tasks[0].AcceptanceCriteria[0].EvidenceType = "" })
	// a lock edited by hand, and one removed under a live claim, are invalid states
	saved, _ := os.ReadFile(filepath.Join(root, "tasks.json"))
	for name, change := range map[string]func(tr *domain.Tracker){
		"lock.not_approved": func(tr *domain.Tracker) { tr.ExecutionPolicy.Skills.Stack = "go" },
		"lock.invalid":      func(tr *domain.Tracker) { tr.ExecutionPolicy.Skills.Workflow.SHA256 = "x" },
	} {
		edit(t, root, change)
		if _, err := Claim(root, "AXI-001", "coordinator", "", "", rev(t, root)); err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("%s: %v", name, err)
		}
		_ = os.WriteFile(filepath.Join(root, "tasks.json"), saved, 0o644)
	}
	edit(t, root, func(tr *domain.Tracker) {
		w := tr.ExecutionPolicy.Skills
		w.Workflow.Version = "0"
		w.Approval.Fingerprint = w.Fingerprint()
	})
	_, err = Claim(root, "AXI-001", "coordinator", "", "", rev(t, root))
	wantKind(t, err, KindGate, "workflow")
	if !strings.Contains(err.Error(), "lock.workflow_changed") {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(root, "tasks.json"), saved, 0o644)
	claim := claimNext(t, root, "AXI-001")
	edit(t, root, func(tr *domain.Tracker) { tr.ExecutionPolicy.Skills = nil })
	if _, err := Release(root, "AXI-001", claim, "r", rev(t, root)); err == nil || !strings.Contains(err.Error(), "lock.missing") {
		t.Fatal(err)
	}
}
