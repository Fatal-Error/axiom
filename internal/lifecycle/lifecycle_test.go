package lifecycle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/domain"
)

// newLifecycleRepo creates a fresh git repo with a valid tracker containing:
// AXI-001 (TODO, no deps, M1, block M1-CORE) and AXI-002 (TODO, depends on AXI-001, same block).
func newLifecycleRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-b", "main", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	spec := `# fixture spec
<a id="axi-001"></a>
### AXI-001 — task one
**Modalità:** STANDARD · **Blocco:** M1-CORE
**Dipendenze:** Nessuna

<a id="axi-002"></a>
### AXI-002 — task two
**Modalità:** STANDARD · **Blocco:** M1-CORE
**Dipendenze:** AXI-001
`
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "AXIOM-TASKS.md"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(spec))
	str := func(s string) *string { return &s }
	tr := &domain.Tracker{
		SchemaVersion:         2,
		Project:               "fixture",
		Revision:              1,
		RequirementsSource:    "docs/AXIOM-TASKS.md",
		RequirementsSHA256:    hex.EncodeToString(sum[:]),
		StateOwner:            "coordinator",
		AllowedStatuses:       []string{"TODO", "IN_PROGRESS", "REVIEW", "BLOCKED", "DONE"},
		AuthorizedMilestones:  []string{"M1"},
		PostReleaseMilestones: []string{},
		ExecutionPolicy: domain.ExecutionPolicy{
			InitialTask:              strPtr("AXI-001"),
			PriorityOrder:            []string{"P0"},
			DependencyRequiredStatus: "DONE",
			ReviewPolicy:             map[string]string{},
			ReleaseApprovalRequired:  true,
			ReleaseTask:              strPtr("AXI-023"),
			Protocol:                 "docs/DEVELOPMENT-PROTOCOL.md",
			ProtocolVersion:          2,
			DefaultAgentTopology:     "single coordinator",
			ProvisionalStart:         "same review block only",
			MaxOpenBlocks:            1,
			Gates:                    map[string]string{},
			IntegrationBranch:        "main",
		},
		Milestones: []domain.Milestone{{ID: "M1", TaskCount: 2}},
		Tasks: []*domain.Task{
			{
				ID: "AXI-001", Milestone: "M1", Title: "task one", Priority: "P0",
				Dependencies: []string{}, Specification: "docs/AXIOM-TASKS.md#axi-001", Deliverable: "d",
				AcceptanceCriteria: []domain.AcceptanceCriterion{{ID: "AXI-001-AC01", Description: "c"}},
				ExecutionMode:      str("STANDARD"), ModeRationale: str("r"), ReviewBlock: str("M1-CORE"),
				Status: "TODO", Attempt: 0, Evidence: []domain.Evidence{},
			},
			{
				ID: "AXI-002", Milestone: "M1", Title: "task two", Priority: "P0",
				Dependencies: []string{"AXI-001"}, Specification: "docs/AXIOM-TASKS.md#axi-002", Deliverable: "d",
				AcceptanceCriteria: []domain.AcceptanceCriterion{{ID: "AXI-002-AC01", Description: "c"}},
				ExecutionMode:      str("STANDARD"), ModeRationale: str("r"), ReviewBlock: str("M1-CORE"),
				Status: "TODO", Attempt: 0, Evidence: []domain.Evidence{},
			},
		},
	}
	raw, err := json.MarshalIndent(tr, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tasks.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	// Initial commit so HEAD resolves (claim records base_sha=HEAD).
	if out, err := exec.Command("git", "-C", dir, "add", "-A").CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}
	if out, err := exec.Command("git", "-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "fixture init").CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
	return dir
}

func loadTask(t *testing.T, root, id string) *domain.Task {
	t.Helper()
	tr, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range tr.Tasks {
		if task.ID == id {
			return task
		}
	}
	t.Fatalf("task %s not found", id)
	return nil
}

func liveClaim(t *testing.T, root, id string) string {
	t.Helper()
	task := loadTask(t, root, id)
	if task.ClaimID == nil {
		t.Fatalf("%s has no live claim", id)
	}
	return *task.ClaimID
}

func TestClaimTransitionsAndRecordsFencingToken(t *testing.T) {
	root := newLifecycleRepo(t)
	tr, err := Claim(root, "AXI-001", "coordinator", "", "", nil)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	task := loadTask(t, root, "AXI-001")
	if task.Status != "IN_PROGRESS" {
		t.Fatalf("expected IN_PROGRESS, got %s", task.Status)
	}
	if task.ClaimID == nil || *task.ClaimID == "" {
		t.Fatal("claim_id must be recorded (fencing token)")
	}
	if task.Attempt != 1 {
		t.Fatalf("expected attempt 1, got %d", task.Attempt)
	}
	if task.Owner == nil || *task.Owner != "coordinator" {
		t.Fatalf("expected owner coordinator, got %v", task.Owner)
	}
	if task.Branch == nil || *task.Branch != "main" {
		t.Fatalf("expected branch main, got %v", task.Branch)
	}
	if task.BaseSHA == nil || *task.BaseSHA == "" {
		t.Fatal("base_sha must be recorded")
	}
	if tr.Revision != 2 {
		t.Fatalf("expected revision 2 after claim, got %d", tr.Revision)
	}
}

func TestClaimRejectsNotReadyAndIllegalTransitions(t *testing.T) {
	root := newLifecycleRepo(t)
	// AXI-002 is not ready (AXI-001 TODO) → reject.
	if _, err := Claim(root, "AXI-002", "coordinator", "", "", nil); err == nil {
		t.Fatal("claim on non-ready task must be rejected")
	}
	// Claim AXI-001 → second claim of the same task must be rejected (status != TODO).
	if _, err := Claim(root, "AXI-001", "coordinator", "", "", nil); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	if _, err := Claim(root, "AXI-001", "coordinator", "", "", nil); err == nil {
		t.Fatal("double claim must be rejected")
	}
	// Unknown task → reject.
	if _, err := Claim(root, "AXI-999", "coordinator", "", "", nil); err == nil {
		t.Fatal("unknown task must be rejected")
	}
}

func TestClaimRejectsBranchMismatch(t *testing.T) {
	root := newLifecycleRepo(t)
	if _, err := Claim(root, "AXI-001", "coordinator", "some-other-branch", "", nil); err == nil {
		t.Fatal("claim with mismatched branch must be rejected")
	}
}

func TestBlockUnblockHistoryPreserved(t *testing.T) {
	root := newLifecycleRepo(t)
	if _, err := Claim(root, "AXI-001", "coordinator", "", "", nil); err != nil {
		t.Fatalf("claim: %v", err)
	}
	if _, err := Block(root, "AXI-001", liveClaim(t, root, "AXI-001"), "waiting on reviewer", "coordinator", "review approved", "", nil); err != nil {
		t.Fatalf("block: %v", err)
	}
	task := loadTask(t, root, "AXI-001")
	if task.Status != "BLOCKED" {
		t.Fatalf("expected BLOCKED, got %s", task.Status)
	}
	if task.Blocker == nil || task.Blocker.Reason != "waiting on reviewer" {
		t.Fatalf("blocker record missing: %+v", task.Blocker)
	}
	if task.Blocker.UnblockCondition != "review approved" {
		t.Fatalf("unblock condition missing: %+v", task.Blocker)
	}
	// Unblock → TODO, history archived with the old claim_id preserved.
	if _, err := Unblock(root, "AXI-001", "review done", nil); err != nil {
		t.Fatalf("unblock: %v", err)
	}
	task = loadTask(t, root, "AXI-001")
	if task.Status != "TODO" {
		t.Fatalf("expected TODO after unblock, got %s", task.Status)
	}
	if len(task.PreviousAttempts) != 1 {
		t.Fatalf("expected 1 previous attempt archived, got %d", len(task.PreviousAttempts))
	}
	prev := task.PreviousAttempts[0]
	if prev.Status != "BLOCKED" {
		t.Fatalf("previous attempt status: expected BLOCKED, got %s", prev.Status)
	}
	if prev.ClaimID == nil || *prev.ClaimID == "" {
		t.Fatal("previous attempt must preserve the old claim_id (fencing token history)")
	}
	if task.ClaimID != nil {
		t.Fatal("claim_id must be cleared after unblock")
	}
}

func TestReleaseAndReopenHistoryPreserved(t *testing.T) {
	root := newLifecycleRepo(t)
	if _, err := Claim(root, "AXI-001", "coordinator", "", "", nil); err != nil {
		t.Fatalf("claim: %v", err)
	}
	// Illegal: release on REVIEW (not IN_PROGRESS) — claim leaves us at IN_PROGRESS; block then release → reject.
	if _, err := Block(root, "AXI-001", liveClaim(t, root, "AXI-001"), "r", "coordinator", "u", "", nil); err != nil {
		t.Fatalf("block: %v", err)
	}
	if _, err := Release(root, "AXI-001", liveClaim(t, root, "AXI-001"), "x", nil); err == nil {
		t.Fatal("release on BLOCKED task must be rejected")
	}
	// Unblock → release (IN_PROGRESS after re-claim) — full cycle.
	if _, err := Unblock(root, "AXI-001", "r", nil); err != nil {
		t.Fatalf("unblock: %v", err)
	}
	if _, err := Claim(root, "AXI-001", "coordinator", "", "", nil); err != nil {
		t.Fatalf("re-claim: %v", err)
	}
	if _, err := Release(root, "AXI-001", liveClaim(t, root, "AXI-001"), "superseded", nil); err != nil {
		t.Fatalf("release: %v", err)
	}
	task := loadTask(t, root, "AXI-001")
	if task.Status != "TODO" {
		t.Fatalf("expected TODO after release, got %s", task.Status)
	}
	if len(task.PreviousAttempts) != 2 {
		t.Fatalf("expected 2 previous attempts archived, got %d", len(task.PreviousAttempts))
	}
	// Reopen on non-DONE task → reject.
	if _, err := Reopen(root, "AXI-001", "x", nil); err == nil {
		t.Fatal("reopen on non-DONE task must be rejected")
	}
}

func TestGitStateUnchangedByClaim(t *testing.T) {
	root := newLifecycleRepo(t)
	// Capture git state before claim (HEAD + branch).
	headBefore, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("git rev-parse: %v", err)
	}
	branchBefore, err := exec.Command("git", "-C", root, "branch", "--show-current").Output()
	if err != nil {
		t.Fatalf("git branch: %v", err)
	}
	if _, err := Claim(root, "AXI-001", "coordinator", "", "", nil); err != nil {
		t.Fatalf("claim: %v", err)
	}
	headAfter, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("git rev-parse after: %v", err)
	}
	branchAfter, err := exec.Command("git", "-C", root, "branch", "--show-current").Output()
	if err != nil {
		t.Fatalf("git branch after: %v", err)
	}
	if string(headBefore) != string(headAfter) || string(branchBefore) != string(branchAfter) {
		t.Fatal("claim must not mutate git state (HEAD/branch unchanged)")
	}
}

func TestDependentsNotResettableGuard(t *testing.T) {
	root := newLifecycleRepo(t)
	tr, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	// Simulate: AXI-001 BLOCKED, AXI-002 REVIEW (same block) depending on AXI-001.
	for _, task := range tr.Tasks {
		if task.ID == "AXI-001" {
			task.Status = "BLOCKED"
			task.Blocker = &domain.Blocker{Reason: "r", Owner: "o", UnblockCondition: "u", Since: "2026-01-01T00:00:00Z"}
		}
		if task.ID == "AXI-002" {
			task.Status = "REVIEW"
			task.Owner = strPtr("coordinator")
			task.ClaimID = strPtr("c1")
			task.BaseSHA = strPtr("abc")
			task.HeadSHA = strPtr("def")
			task.ClaimedAt = strPtr("2026-01-01T00:00:00Z")
		}
	}
	deps := dependentsNotResettable(tr, "AXI-001")
	if len(deps) != 1 || deps[0] != "AXI-002" {
		t.Fatalf("expected AXI-002 as unresettable dependent, got %v", deps)
	}
}

func TestClaimRejectsDetachedHead(t *testing.T) {
	root := newLifecycleRepo(t)
	if out, err := exec.Command("git", "-C", root, "checkout", "--detach").CombinedOutput(); err != nil {
		t.Fatalf("git checkout --detach: %v\n%s", err, out)
	}
	if _, err := Claim(root, "AXI-001", "coordinator", "", "", nil); err == nil {
		t.Fatal("claim on detached HEAD must be rejected")
	} else if !strings.Contains(err.Error(), "detached HEAD") {
		t.Fatalf("expected detached-HEAD rejection, got %v", err)
	}
}

// setTaskState loads tasks.json, mutates the named task and persists the result.
// It bypasses CAS/validation on purpose: it builds a fixture for end-to-end guard
// tests, not a state transition.
func setTaskState(t *testing.T, root, id string, fn func(task *domain.Task)) {
	t.Helper()
	tr, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, task := range tr.Tasks {
		if task.ID == id {
			fn(task)
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("task %s not found", id)
	}
	raw, err := json.MarshalIndent(tr, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "tasks.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

// markDependentReview sets AXI-002 (dependent of AXI-001, same block) to a
// non-resettable state: REVIEW with PASS evidence covering its criterion.
func markDependentReview(t *testing.T, root string) {
	t.Helper()
	setTaskState(t, root, "AXI-002", func(task *domain.Task) {
		task.Status = "REVIEW"
		task.Owner = strPtr("coordinator")
		task.ClaimID = strPtr("c1")
		task.BaseSHA = strPtr("abc")
		task.HeadSHA = strPtr("def")
		task.ClaimedAt = strPtr("2026-01-01T00:00:00Z")
		task.Evidence = []domain.Evidence{{AcceptanceID: "AXI-002-AC01", Artifact: "docs/evidence/x.md", Result: "PASS", HeadSHA: "def"}}
	})
}

// TestGuardDependentsEndToEnd exercises the dependentsNotResettable guard through
// store.Write (the full transition path), not just the helper in isolation. The
// unblock case is covered by the same wiring: release and reopen call the identical
// guard with the same error message; the BLOCKED-dependent fixture is invalid under
// domain validation (dependency must be DONE or active in the same block), so it
// cannot be staged end-to-end — the helper test covers that case.
func TestGuardDependentsEndToEnd(t *testing.T) {
	// Release: AXI-001 IN_PROGRESS + dependent REVIEW → rejected, state unchanged.
	root := newLifecycleRepo(t)
	setTaskState(t, root, "AXI-001", func(task *domain.Task) {
		task.Status = "IN_PROGRESS"
		task.Owner = strPtr("coordinator")
		task.ClaimID = strPtr("c1")
		task.BaseSHA = strPtr("abc")
		task.ClaimedAt = strPtr("2026-01-01T00:00:00Z")
	})
	markDependentReview(t, root)
	if _, err := Release(root, "AXI-001", "c1", "r", nil); err == nil || !strings.Contains(err.Error(), "dependents first") {
		t.Fatalf("release with unresettable dependent must be rejected, got %v", err)
	}
	if task := loadTask(t, root, "AXI-001"); task.Status != "IN_PROGRESS" {
		t.Fatalf("state must be unchanged after rejected release, got %s", task.Status)
	}

	// Reopen: AXI-001 DONE + dependent REVIEW → rejected, state unchanged.
	root = newLifecycleRepo(t)
	setTaskState(t, root, "AXI-001", func(task *domain.Task) {
		task.Status = "DONE"
		task.Owner = strPtr("coordinator")
		task.ClaimID = strPtr("c1")
		task.BaseSHA = strPtr("abc")
		task.HeadSHA = strPtr("def")
		task.IntegratedSHA = strPtr("ghi")
		task.ClaimedAt = strPtr("2026-01-01T00:00:00Z")
		task.Review = &domain.Review{Type: "block", Block: "M1-CORE", Reviewer: "r", Result: "APPROVED", HeadSHA: "def", Summary: "s", ReviewedAt: "2026-01-01T00:00:00Z"}
		task.Evidence = []domain.Evidence{{AcceptanceID: "AXI-001-AC01", Artifact: "docs/evidence/x.md", Result: "PASS", HeadSHA: "def"}}
	})
	markDependentReview(t, root)
	if _, err := Reopen(root, "AXI-001", "r", nil); err == nil || !strings.Contains(err.Error(), "dependents first") {
		t.Fatalf("reopen with unresettable dependent must be rejected, got %v", err)
	}
	if task := loadTask(t, root, "AXI-001"); task.Status != "DONE" {
		t.Fatalf("state must be unchanged after rejected reopen, got %s", task.Status)
	}
}

// TestStaleClaimRejected: block and release are fenced by the live claim_id; a
// missing, wrong or superseded claim is refused and the state is unchanged.
func TestStaleClaimRejected(t *testing.T) {
	root := newLifecycleRepo(t)
	if _, err := Claim(root, "AXI-001", "coordinator", "", "", nil); err != nil {
		t.Fatalf("claim: %v", err)
	}
	old := liveClaim(t, root, "AXI-001")
	for _, bad := range []string{"", "wrong"} {
		if _, err := Block(root, "AXI-001", bad, "r", "coordinator", "u", "", nil); err == nil || !strings.Contains(err.Error(), "claim does not match") {
			t.Fatalf("block with claim %q must be rejected, got %v", bad, err)
		}
		if _, err := Release(root, "AXI-001", bad, "r", nil); err == nil || !strings.Contains(err.Error(), "claim does not match") {
			t.Fatalf("release with claim %q must be rejected, got %v", bad, err)
		}
	}
	if task := loadTask(t, root, "AXI-001"); task.Status != "IN_PROGRESS" {
		t.Fatalf("state must be unchanged after rejected writes, got %s", task.Status)
	}
	if _, err := Release(root, "AXI-001", old, "r", nil); err != nil {
		t.Fatalf("release with live claim: %v", err)
	}
	if _, err := Claim(root, "AXI-001", "coordinator", "", "", nil); err != nil {
		t.Fatalf("re-claim: %v", err)
	}
	if _, err := Release(root, "AXI-001", old, "r", nil); err == nil || !strings.Contains(err.Error(), "claim does not match") {
		t.Fatalf("superseded claim must be rejected, got %v", err)
	}
}

// TestClaimRejectsWorktree: a recorded worktree cannot be verified (secondary
// worktrees are not writers), so claims refuse it instead of storing it unchecked.
func TestClaimRejectsWorktree(t *testing.T) {
	root := newLifecycleRepo(t)
	if _, err := Claim(root, "AXI-001", "coordinator", "", "/nonexistent/worktree", nil); err == nil || !strings.Contains(err.Error(), "--worktree is not supported") {
		t.Fatalf("claim with --worktree must be rejected, got %v", err)
	}
	if task := loadTask(t, root, "AXI-001"); task.Status != "TODO" {
		t.Fatalf("state must be unchanged, got %s", task.Status)
	}
}
