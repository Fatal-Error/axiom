package lifecycle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/domain"
)

type fixtureTask struct {
	id, mode, block string
	deps            []string
}

// chainRepo builds a git repo whose tracker holds tasks in milestone M1:
// AXI-001 → AXI-002 → AXI-003 (STANDARD, block M1-LIFE) and the gate AXI-004
// (DEEP, alone in M1-GATE, depends on all of them).
func chainRepo(t *testing.T) string {
	t.Helper()
	tasks := []fixtureTask{
		{"AXI-001", "STANDARD", "M1-LIFE", nil},
		{"AXI-002", "STANDARD", "M1-LIFE", []string{"AXI-001"}},
		{"AXI-003", "STANDARD", "M1-LIFE", []string{"AXI-002"}},
		{"AXI-004", "DEEP", "M1-GATE", []string{"AXI-001", "AXI-002", "AXI-003"}},
	}
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	spec := "# fixture spec\n"
	for _, ft := range tasks {
		spec += fmt.Sprintf("<a id=\"%s\"></a>\n### %s\n", strings.ToLower(ft.id), ft.id)
	}
	writeFile(t, dir, "docs/AXIOM-TASKS.md", spec)
	sum := sha256.Sum256([]byte(spec))
	tr := &domain.Tracker{
		SchemaVersion: 2, Project: "fixture", Revision: 1,
		RequirementsSource: "docs/AXIOM-TASKS.md", RequirementsSHA256: hex.EncodeToString(sum[:]),
		StateOwner: "coordinator", AllowedStatuses: []string{"TODO", "IN_PROGRESS", "REVIEW", "BLOCKED", "DONE"},
		AuthorizedMilestones: []string{"M1"}, AuthorizedPeople: []string{"owner"}, PostReleaseMilestones: []string{},
		ExecutionPolicy: domain.ExecutionPolicy{
			InitialTask: strPtr("AXI-001"), PriorityOrder: []string{"P0"}, DependencyRequiredStatus: "DONE",
			ReviewPolicy: map[string]string{}, ReleaseApprovalRequired: true, ReleaseTask: strPtr("AXI-023"),
			Protocol: "docs/DEVELOPMENT-PROTOCOL.md", ProtocolVersion: 2, DefaultAgentTopology: "single coordinator",
			ProvisionalStart: "same review block only", MaxOpenBlocks: 1,
			Gates: map[string]string{"M1": "AXI-004"}, IntegrationBranch: "main",
		},
		Milestones: []domain.Milestone{{ID: "M1", TaskCount: len(tasks)}},
	}
	for _, ft := range tasks {
		mode, block := ft.mode, ft.block
		deps := ft.deps
		if deps == nil {
			deps = []string{}
		}
		tr.Tasks = append(tr.Tasks, &domain.Task{
			ID: ft.id, Milestone: "M1", Title: ft.id, Priority: "P0", Dependencies: deps,
			Specification: "docs/AXIOM-TASKS.md#" + strings.ToLower(ft.id), Deliverable: "d",
			AcceptanceCriteria: []domain.AcceptanceCriterion{{ID: ft.id + "-AC01", Description: "c"}},
			ExecutionMode:      &mode, ModeRationale: strPtr("r"), ReviewBlock: &block,
			Status: "TODO", Evidence: []domain.Evidence{},
		})
	}
	raw, err := json.MarshalIndent(tr, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "tasks.json", string(raw))
	commitAll(t, dir, "fixture init")
	return dir
}

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.com"}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commitAll(t *testing.T, dir, msg string) string {
	t.Helper()
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-q", "--allow-empty", "-m", msg)
	return gitRun(t, dir, "rev-parse", "HEAD")
}

func rev(t *testing.T, root string) *int {
	t.Helper()
	tr, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	n := tr.Revision
	return &n
}

func claimNext(t *testing.T, root, id string) string {
	t.Helper()
	if _, err := Claim(root, id, "coordinator", "", "", rev(t, root)); err != nil {
		t.Fatalf("claim %s: %v", id, err)
	}
	return liveClaim(t, root, id)
}

// work commits an evidence file for id and returns the new head.
func work(t *testing.T, root, id, note string) string {
	t.Helper()
	writeFile(t, root, "docs/evidence/"+id+".md", note)
	return commitAll(t, root, "work "+id+" "+note)
}

func pass(id string) []EvidenceInput {
	return []EvidenceInput{{AcceptanceID: id + "-AC01", Artifact: "docs/evidence/" + id + ".md", Result: "PASS"}}
}

func submitOK(t *testing.T, root, id, claim, head string) {
	t.Helper()
	if _, _, err := Submit(root, id, claim, head, pass(id), rev(t, root)); err != nil {
		t.Fatalf("submit %s: %v", id, err)
	}
}

func approve(t *testing.T, root string, ids ...string) {
	t.Helper()
	if _, _, err := Review(root, ids, "reviewer", "APPROVED", "ok", "", "", rev(t, root)); err != nil {
		t.Fatalf("review %v: %v", ids, err)
	}
}

func reject(t *testing.T, root string, ids ...string) {
	t.Helper()
	if _, _, err := Review(root, ids, "reviewer", "CHANGES_REQUESTED", "fix", "", "", rev(t, root)); err != nil {
		t.Fatalf("review %v: %v", ids, err)
	}
}

func wantKind(t *testing.T, err error, k Kind, what string) {
	t.Helper()
	var f *Failure
	if !errors.As(err, &f) || f.Kind != k {
		t.Fatalf("%s: want failure kind %d, got %v", what, k, err)
	}
}

func TestSubmitReviewDoneFullCycle(t *testing.T) {
	root := chainRepo(t)
	claim := claimNext(t, root, "AXI-001")
	head := work(t, root, "AXI-001", "v1")
	submitOK(t, root, "AXI-001", claim, head)
	if _, _, err := Review(root, []string{"AXI-001"}, "reviewer", "APPROVED", "ok", "", head, rev(t, root)); err != nil {
		t.Fatalf("review: %v", err)
	}
	if _, err := Done(root, []string{"AXI-001"}, "HEAD", "", rev(t, root)); err != nil {
		t.Fatalf("done: %v", err)
	}
	task := loadTask(t, root, "AXI-001")
	if task.Status != "DONE" || deref(task.IntegratedSHA) != head || task.Review.Reviewer != "reviewer" {
		t.Fatalf("unexpected closed task: %+v", task)
	}
	if got := gitRun(t, root, "rev-parse", "HEAD"); got != head {
		t.Fatalf("transitions must not move HEAD: %s != %s", got, head)
	}
}

func TestSubmitRejectsInvalidEvidenceAndHeads(t *testing.T) {
	root := chainRepo(t)
	claim := claimNext(t, root, "AXI-001")
	head := work(t, root, "AXI-001", "v1")
	writeFile(t, root, "uncommitted.md", "x")
	outsideDir := t.TempDir()
	outside := filepath.Join(outsideDir, "outside.md")
	writeFile(t, outsideDir, "outside.md", "x")
	symlinkOrSkip(t, outside, filepath.Join(root, "link.md"))
	cases := []struct {
		name  string
		claim string
		head  string
		ev    []EvidenceInput
		kind  Kind
		state bool
	}{
		{"uncommitted artifact", claim, head, []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: "uncommitted.md", Result: "PASS"}}, KindGate, false},
		{"absolute artifact", claim, head, []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: outside, Result: "PASS"}}, KindInput, false},
		{"escaping artifact", claim, head, []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: "../outside.md", Result: "PASS"}}, KindInput, false},
		{"uncommitted symlink", claim, head, []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: "link.md", Result: "PASS"}}, KindGate, false},
		{"duplicate criterion", claim, head, []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: "docs/evidence/AXI-001.md", Result: "FAIL"}, {AcceptanceID: "AXI-001-AC01", Artifact: "docs/evidence/AXI-001.md", Result: "PASS"}}, KindInput, false},
		{"directory artifact", claim, head, []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: "docs/evidence", Result: "PASS"}}, KindInput, false},
		{"lexical escape inside", claim, head, []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: "docs/../../outside.md", Result: "PASS"}}, KindInput, false},
		{"unknown criterion", claim, head, []EvidenceInput{{AcceptanceID: "AXI-009-AC01", Artifact: "docs/evidence/AXI-001.md", Result: "PASS"}}, KindInput, false},
		{"bad result", claim, head, []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: "docs/evidence/AXI-001.md", Result: "OK"}}, KindInput, false},
		{"missing criterion", claim, head, nil, KindGate, false},
		{"unknown head", claim, "deadbeef", pass("AXI-001"), KindGit, false},
		{"stale claim", "wrong", head, pass("AXI-001"), 0, true},
	}
	for _, c := range cases {
		_, _, err := Submit(root, "AXI-001", c.claim, c.head, c.ev, rev(t, root))
		if c.state {
			if err == nil || !strings.Contains(err.Error(), "claim does not match") {
				t.Fatalf("%s: want claim rejection, got %v", c.name, err)
			}
		} else {
			wantKind(t, err, c.kind, c.name)
		}
		if task := loadTask(t, root, "AXI-001"); task.Status != "IN_PROGRESS" {
			t.Fatalf("%s: state must be unchanged, got %s", c.name, task.Status)
		}
	}
	// A symlink committed at the head is refused even when the work tree holds a
	// regular file at that path: only the committed blob counts.
	symlinkOrSkip(t, outside, filepath.Join(root, "docs/evidence/link.md"))
	gitRun(t, root, "add", "docs/evidence/link.md")
	gitRun(t, root, "commit", "-q", "-m", "symlink evidence")
	symHead := gitRun(t, root, "rev-parse", "HEAD")
	if err := os.Remove(filepath.Join(root, "docs/evidence/link.md")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "docs/evidence/link.md", "looks fine")
	_, _, err := Submit(root, "AXI-001", claim, symHead, []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: "docs/evidence/link.md", Result: "PASS"}}, rev(t, root))
	wantKind(t, err, KindInput, "committed symlink artifact")
	// An artifact checked against another head: the work tree file is irrelevant.
	_, _, err = Submit(root, "AXI-001", claim, gitRun(t, root, "rev-parse", "HEAD~1"), []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: "docs/evidence/link.md", Result: "PASS"}}, rev(t, root))
	wantKind(t, err, KindGate, "artifact absent at the submitted head")
	if err := os.Remove(filepath.Join(root, "docs/evidence/link.md")); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "checkout", "--", "docs/evidence/link.md")

	// A head that does not descend from the claim base is refused.
	gitRun(t, root, "stash", "-q", "-u")
	gitRun(t, root, "checkout", "-q", "--orphan", "side")
	side := work(t, root, "AXI-001", "side")
	gitRun(t, root, "checkout", "-q", "main")
	gitRun(t, root, "stash", "pop", "-q")
	_, _, err = Submit(root, "AXI-001", claim, side, pass("AXI-001"), rev(t, root))
	wantKind(t, err, KindGit, "non-descendant head")
	// Submit on a task that is not IN_PROGRESS is an illegal transition.
	if _, _, err := Submit(root, "AXI-002", "x", head, pass("AXI-002"), rev(t, root)); err == nil {
		t.Fatal("submit on TODO task must be rejected")
	}
}

func TestReviewRejectsOwnerWrongHeadAndType(t *testing.T) {
	root := chainRepo(t)
	claim := claimNext(t, root, "AXI-001")
	head := work(t, root, "AXI-001", "v1")
	submitOK(t, root, "AXI-001", claim, head)
	_, _, err := Review(root, []string{"AXI-001"}, "coordinator", "APPROVED", "self", "", "", rev(t, root))
	wantKind(t, err, KindGate, "owner review")
	prev := gitRun(t, root, "rev-parse", "HEAD~1")
	_, _, err = Review(root, []string{"AXI-001"}, "reviewer", "APPROVED", "ok", "", prev, rev(t, root))
	wantKind(t, err, KindGate, "review on wrong SHA")
	_, _, err = Review(root, []string{"AXI-001"}, "reviewer", "APPROVED", "ok", "self", "", rev(t, root))
	wantKind(t, err, KindGate, "self review for STANDARD")
	_, _, err = Review(root, []string{"AXI-001"}, "reviewer", "MAYBE", "ok", "", "", rev(t, root))
	wantKind(t, err, KindInput, "bad result")
	if _, _, err := Review(root, []string{"AXI-002"}, "reviewer", "APPROVED", "ok", "", "", rev(t, root)); err == nil {
		t.Fatal("review on a task not in REVIEW must be rejected")
	}
	if task := loadTask(t, root, "AXI-001"); task.Review != nil {
		t.Fatalf("rejected reviews must not be recorded: %+v", task.Review)
	}
}

func TestDoneRejectsStaleOrInvalidClosure(t *testing.T) {
	root := chainRepo(t)
	claim := claimNext(t, root, "AXI-001")
	head1 := work(t, root, "AXI-001", "v1")
	submitOK(t, root, "AXI-001", claim, head1)

	_, err := Done(root, []string{"AXI-001"}, "HEAD", "", rev(t, root))
	wantKind(t, err, KindGate, "done without review")

	// Approval at head1, then rework and resubmit at head2: the old approval no longer holds.
	approve(t, root, "AXI-001")
	reject(t, root, "AXI-001")
	head2 := work(t, root, "AXI-001", "v2")
	submitOK(t, root, "AXI-001", claim, head2)
	_, err = Done(root, []string{"AXI-001"}, "HEAD", "", rev(t, root))
	wantKind(t, err, KindGate, "done with approval cleared by resubmit")

	// FAIL evidence never closes a task, even when approved.
	reject(t, root, "AXI-001")
	fail := []EvidenceInput{{AcceptanceID: "AXI-001-AC01", Artifact: "docs/evidence/AXI-001.md", Result: "FAIL"}}
	if _, _, err := Submit(root, "AXI-001", claim, head2, fail, rev(t, root)); err != nil {
		t.Fatal(err)
	}
	approve(t, root, "AXI-001")
	_, err = Done(root, []string{"AXI-001"}, "HEAD", "", rev(t, root))
	wantKind(t, err, KindGate, "done with FAIL evidence")

	// PASS approved at head2, but the integrated SHA does not contain head2.
	reject(t, root, "AXI-001")
	submitOK(t, root, "AXI-001", claim, head2)
	approve(t, root, "AXI-001")
	_, err = Done(root, []string{"AXI-001"}, head1, "", rev(t, root))
	wantKind(t, err, KindGit, "integrated SHA without the head")

	// Not on the integration branch.
	gitRun(t, root, "stash", "-q")
	gitRun(t, root, "checkout", "-q", "-b", "feature")
	gitRun(t, root, "stash", "pop", "-q")
	_, err = Done(root, []string{"AXI-001"}, "HEAD", "", rev(t, root))
	wantKind(t, err, KindGit, "done off the integration branch")

	// Integrated SHA not on the current (integration) branch.
	gitRun(t, root, "stash", "-q")
	other := commitAll(t, root, "elsewhere")
	gitRun(t, root, "checkout", "-q", "main")
	gitRun(t, root, "stash", "pop", "-q")
	_, err = Done(root, []string{"AXI-001"}, other, "", rev(t, root))
	wantKind(t, err, KindGit, "integrated SHA off the branch")

	// The artifact is re-checked at done against the committed tree: a tracker
	// whose evidence names a path absent at the head does not close.
	setTaskState(t, root, "AXI-001", func(task *domain.Task) { task.Evidence[0].Artifact = "docs/evidence/missing.md" })
	_, err = Done(root, []string{"AXI-001"}, "HEAD", "", rev(t, root))
	wantKind(t, err, KindGate, "done with an artifact absent at the head")
	setTaskState(t, root, "AXI-001", func(task *domain.Task) { task.Evidence[0].Artifact = "docs/evidence/AXI-001.md" })

	if task := loadTask(t, root, "AXI-001"); task.Status != "REVIEW" {
		t.Fatalf("rejected closures must leave REVIEW, got %s", task.Status)
	}
	if _, err := Done(root, []string{"AXI-001"}, "HEAD", "", rev(t, root)); err != nil {
		t.Fatalf("valid closure: %v", err)
	}
}

// TestTransitiveReworkAndDependencies: a rejected or resubmitted predecessor
// clears the reviews of every same-block dependent down the chain, and a
// dependent cannot close before its dependencies.
func TestTransitiveReworkAndDependencies(t *testing.T) {
	root := chainRepo(t)
	c1 := claimNext(t, root, "AXI-001")
	submitOK(t, root, "AXI-001", c1, work(t, root, "AXI-001", "v1"))
	c2 := claimNext(t, root, "AXI-002") // provisional: same block, predecessor in REVIEW
	submitOK(t, root, "AXI-002", c2, work(t, root, "AXI-002", "v1"))
	c3 := claimNext(t, root, "AXI-003")
	submitOK(t, root, "AXI-003", c3, work(t, root, "AXI-003", "v1"))
	approve(t, root, "AXI-001", "AXI-002", "AXI-003")

	_, err := Done(root, []string{"AXI-002"}, "HEAD", "", rev(t, root))
	wantKind(t, err, KindGate, "done before dependencies")

	_, hit, err := Review(root, []string{"AXI-001"}, "reviewer", "CHANGES_REQUESTED", "fix", "", "", rev(t, root))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(hit, ",") != "AXI-002,AXI-003" {
		t.Fatalf("expected transitive invalidation of AXI-002,AXI-003, got %v", hit)
	}
	for _, id := range []string{"AXI-002", "AXI-003"} {
		if task := loadTask(t, root, id); task.Review != nil || task.Status != "REVIEW" {
			t.Fatalf("%s: review must be cleared and status kept, got %s %+v", id, task.Status, task.Review)
		}
	}
	if task := loadTask(t, root, "AXI-001"); task.Status != "IN_PROGRESS" {
		t.Fatalf("rejected task returns to IN_PROGRESS, got %s", task.Status)
	}

	// Approving a dependent during the predecessor's rework is refused by validation.
	if _, _, err := Review(root, []string{"AXI-002"}, "reviewer", "APPROVED", "ok", "", "", rev(t, root)); err == nil {
		t.Fatal("approval during predecessor rework must be refused")
	}
	submitOK(t, root, "AXI-001", c1, work(t, root, "AXI-001", "v2"))
	approve(t, root, "AXI-001", "AXI-002", "AXI-003")
	if _, err := Done(root, []string{"AXI-003", "AXI-001", "AXI-002"}, "HEAD", "", rev(t, root)); err != nil {
		t.Fatalf("closing the block in dependency order: %v", err)
	}
}

// TestGateRequiresCompleteMilestone: the gate needs a deep review and closes
// only when every other task of its milestone is DONE.
func TestGateRequiresCompleteMilestone(t *testing.T) {
	root := chainRepo(t)
	for _, id := range []string{"AXI-001", "AXI-002"} {
		c := claimNext(t, root, id)
		submitOK(t, root, id, c, work(t, root, id, "v1"))
		approve(t, root, id)
		if _, err := Done(root, []string{id}, "HEAD", "", rev(t, root)); err != nil {
			t.Fatalf("done %s: %v", id, err)
		}
	}
	gateHead := work(t, root, "AXI-004", "gate")
	setTaskState(t, root, "AXI-004", func(task *domain.Task) {
		// fixture: the gate reached REVIEW while AXI-003 is unfinished (dependency dropped on purpose)
		task.Dependencies = []string{"AXI-001", "AXI-002"}
		task.Status = "REVIEW"
		task.Owner = strPtr("coordinator")
		task.ClaimID = strPtr("g1")
		task.Attempt = 1
		task.BaseSHA = &gateHead
		task.HeadSHA = &gateHead
		task.ClaimedAt = strPtr("2026-01-01T00:00:00Z")
		task.Evidence = []domain.Evidence{{AcceptanceID: "AXI-004-AC01", Artifact: "docs/evidence/AXI-004.md", Result: "PASS", HeadSHA: gateHead}}
	})
	_, _, err := Review(root, []string{"AXI-004"}, "reviewer", "APPROVED", "ok", "block", "", rev(t, root))
	wantKind(t, err, KindGate, "block review for DEEP gate")
	approve(t, root, "AXI-004")
	_, err = Done(root, []string{"AXI-004"}, "HEAD", "", rev(t, root))
	wantKind(t, err, KindGate, "gate with unfinished milestone")
	if !strings.Contains(err.Error(), "AXI-003") {
		t.Fatalf("gate refusal must name the unfinished task: %v", err)
	}
}

// symlinkOrSkip creates a symlink or skips the test where symlinks need a
// privilege the user lacks (Windows without Developer Mode).
func symlinkOrSkip(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}

func TestOwnerCannotReviewUnderAVariantOfTheName(t *testing.T) {
	root := chainRepo(t)
	submitOK(t, root, "AXI-001", claimNext(t, root, "AXI-001"), work(t, root, "AXI-001", "x"))
	owner := deref(loadTask(t, root, "AXI-001").Owner)
	for _, name := range []string{owner, strings.ToUpper(owner), " " + owner + " "} {
		_, _, err := Review(root, []string{"AXI-001"}, name, "APPROVED", "ok", "", "", rev(t, root))
		wantKind(t, err, KindGate, name)
	}
	_, _, err := Review(root, []string{"AXI-001"}, " ", "APPROVED", "ok", "", "", rev(t, root))
	wantKind(t, err, KindInput, "nobody")
	approve(t, root, "AXI-001")
}
