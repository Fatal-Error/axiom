package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"axiom/internal/domain"
)

// newTestRepo creates a minimal valid tracker in a fresh git repo.
func newTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-b", "main", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	spec := "# fixture spec\n<a id=\"axi-001\"></a>\n### AXI-001 — task one\n"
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
		Milestones: []domain.Milestone{{ID: "M1", TaskCount: 1}},
		Tasks: []*domain.Task{
			{
				ID: "AXI-001", Milestone: "M1", Title: "task one", Priority: "P0",
				Dependencies: []string{}, Specification: "docs/AXIOM-TASKS.md#axi-001", Deliverable: "d",
				AcceptanceCriteria: []domain.AcceptanceCriterion{{ID: "AXI-001-AC01", Description: "c"}},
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
	return dir
}

func str(s string) *string { return &s }

// lockBusyExit is the worker exit code for "lock held by another writer". It must
// differ from 2, which the Go runtime also uses for panics and native exceptions
// (the AXI-005 Windows crash was miscounted as contention that way).
const lockBusyExit = 10

// lockWorker is the child-process entry point for multi-process tests.
func lockWorker() {
	root := os.Getenv("AXIOM_LOCK_WORKER_ROOT")
	lock, err := AcquireLock(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "lock:", err)
		if strings.Contains(err.Error(), "another writer holds the lock") {
			os.Exit(lockBusyExit)
		}
		os.Exit(4)
	}
	defer lock.Release()
	// Hold the lock briefly so concurrent workers genuinely contend.
	time.Sleep(150 * time.Millisecond)
	t, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "load:", err)
		os.Exit(3)
	}
	t.Revision++
	if err := saveAtomic(root, t, false, true); err != nil {
		fmt.Fprintln(os.Stderr, "save:", err)
		os.Exit(3)
	}
	os.Exit(0)
}

func TestMultiProcessLockContention(t *testing.T) {
	if os.Getenv("AXIOM_LOCK_WORKER") == "1" {
		lockWorker()
		return
	}
	root := newTestRepo(t)
	const workers = 6
	type result struct {
		code   int
		stderr string
	}
	results := make(chan result, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=TestMultiProcessLockContention", "-test.v")
			cmd.Env = append(os.Environ(), "AXIOM_LOCK_WORKER=1", "AXIOM_LOCK_WORKER_ROOT="+root)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			err := cmd.Run()
			code := 0
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					code = exitErr.ExitCode()
				} else {
					code = -1
				}
			}
			results <- result{code, stderr.String()}
		}()
	}
	wg.Wait()
	close(results)
	success, lockFail, other := 0, 0, 0
	for r := range results {
		switch r.code {
		case 0:
			success++
		case lockBusyExit:
			lockFail++
		default:
			other++
			t.Logf("worker exit %d, stderr:\n%s", r.code, r.stderr)
		}
	}
	if other > 0 {
		t.Fatalf("unexpected worker exit codes: %d workers failed for another reason", other)
	}
	if success == 0 {
		t.Fatal("no worker succeeded; lock must allow at least one writer")
	}
	// The final file must be valid JSON and parse cleanly — no torn writes.
	raw, err := os.ReadFile(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("tasks.json is corrupt after concurrent writes: %v", err)
	}
	t.Logf("workers: %d success, %d lock-contention, %d other", success, lockFail, other)
	// No temp files left behind.
	left, _ := filepath.Glob(filepath.Join(root, ".tasks.*.tmp"))
	if len(left) > 0 {
		t.Fatalf("temp files left behind: %v", left)
	}
	// Every successful worker incremented the revision exactly once.
	finalTr, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatalf("final load: %v", err)
	}
	if finalTr.Revision != 1+success {
		t.Fatalf("expected revision %d after %d successful workers, got %d", 1+success, success, finalTr.Revision)
	}
	// Backup exists and is valid JSON (previous good state).
	bakRaw, err := os.ReadFile(filepath.Join(root, "tasks.json.bak"))
	if err != nil {
		t.Fatalf("backup missing: %v", err)
	}
	var bak map[string]interface{}
	if err := json.Unmarshal(bakRaw, &bak); err != nil {
		t.Fatalf("backup is corrupt: %v", err)
	}
}

func TestCASRejectsStaleRevision(t *testing.T) {
	root := newTestRepo(t)
	// Bump revision through a real write.
	if _, err := Write(root, nil, func(tr *domain.Tracker) error {
		return nil
	}); err != nil {
		t.Fatalf("first write: %v", err)
	}
	// Now a stale CAS must fail.
	stale := 1 // revision after first write is 2
	_, err := Write(root, &stale, func(tr *domain.Tracker) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "revision is") {
		t.Fatalf("expected stale CAS rejection, got %v", err)
	}
}

func TestPrimaryCheckoutEnforced(t *testing.T) {
	root := newTestRepo(t)
	wt := filepath.Join(os.TempDir(), "axiom-wt-test")
	os.RemoveAll(wt)
	defer os.RemoveAll(wt)
	out, err := exec.Command("git", "-C", root, "worktree", "add", wt, "-b", "wt-branch").CombinedOutput()
	if err != nil {
		t.Fatalf("git worktree add: %v\n%s", err, out)
	}
	_, err = AcquireLock(wt)
	if err == nil || !strings.Contains(err.Error(), "primary checkout") {
		t.Fatalf("worktree must be refused as writer, got %v", err)
	}
}

func TestLockWorksViaSymlinkedPath(t *testing.T) {
	root := newTestRepo(t)
	link := filepath.Join(os.TempDir(), "axiom-link-test")
	os.RemoveAll(link)
	defer os.RemoveAll(link)
	if err := os.Symlink(root, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	lock, err := AcquireLock(link)
	if err != nil {
		t.Fatalf("lock via symlinked path must work: %v", err)
	}
	// A second lock on the same common dir (via real path) must fail.
	_, err = AcquireLock(root)
	if err == nil {
		t.Fatal("second writer must be refused while first holds the lock")
	}
	lock.Release()
}

func TestBackupRestorePath(t *testing.T) {
	root := newTestRepo(t)
	if _, err := Write(root, nil, func(tr *domain.Tracker) error { return nil }); err != nil {
		t.Fatalf("write: %v", err)
	}
	bakRaw, err := os.ReadFile(filepath.Join(root, "tasks.json.bak"))
	if err != nil {
		t.Fatalf("backup missing: %v", err)
	}
	var bak map[string]interface{}
	if err := json.Unmarshal(bakRaw, &bak); err != nil {
		t.Fatalf("backup corrupt: %v", err)
	}
	// Corrupt the main file; Load must fail with a clear error, backup intact.
	if err := os.WriteFile(filepath.Join(root, "tasks.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = domain.Load(filepath.Join(root, "tasks.json"))
	if err == nil {
		t.Fatal("corrupt main file must fail Load")
	}
	if _, err := os.Stat(filepath.Join(root, "tasks.json.bak")); err != nil {
		t.Fatalf("backup must survive corruption: %v", err)
	}
	// Restore from backup and validate.
	if err := os.WriteFile(filepath.Join(root, "tasks.json"), bakRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	tr, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatalf("restored file must load: %v", err)
	}
	if errs := domain.Validate(tr, root); len(errs) > 0 {
		t.Fatalf("restored file must validate: %v", errs)
	}
}

func TestCrashMidSaveLeavesStateIntact(t *testing.T) {
	if os.Getenv("AXIOM_CRASH_WORKER") == "1" {
		root := os.Getenv("AXIOM_LOCK_WORKER_ROOT")
		lock, err := AcquireLock(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, "lock:", err)
			os.Exit(2)
		}
		defer lock.Release()
		t, err := domain.Load(filepath.Join(root, "tasks.json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, "load:", err)
			os.Exit(3)
		}
		t.Revision++
		TestCrashAfterTempWrite = true
		if err := saveAtomic(root, t, false, true); err != nil {
			fmt.Fprintln(os.Stderr, "save:", err)
			os.Exit(4) // save-error path (distinct from the crash hook's exit 3)
		}
		os.Exit(0)
	}
	root := newTestRepo(t)
	before, err := os.ReadFile(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestCrashMidSaveLeavesStateIntact", "-test.v")
	cmd.Env = append(os.Environ(), "AXIOM_CRASH_WORKER=1", "AXIOM_LOCK_WORKER_ROOT="+root)
	err = cmd.Run()
	code := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			t.Fatalf("spawn crash worker: %v", err)
		}
	}
	if code != 3 {
		t.Fatalf("expected simulated crash (exit 3), got %d", code)
	}
	after, err := os.ReadFile(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("tasks.json must be unchanged after a crash mid-save")
	}
	// Backup must exist and remain byte-identical to the pre-crash state
	// (it is the previous good state).
	bakRaw, err := os.ReadFile(filepath.Join(root, "tasks.json.bak"))
	if err != nil {
		t.Fatalf("backup missing after crash: %v", err)
	}
	if string(bakRaw) != string(before) {
		t.Fatal("backup must be byte-identical to the pre-crash state")
	}
}

func TestWorktreeRefusalSurvivesGitEnvLeak(t *testing.T) {
	root := newTestRepo(t)
	wt := filepath.Join(os.TempDir(), "axiom-wt-env-test")
	os.RemoveAll(wt)
	defer os.RemoveAll(wt)
	out, err := exec.Command("git", "-C", root, "worktree", "add", wt, "-b", "wt-env-branch").CombinedOutput()
	if err != nil {
		t.Fatalf("git worktree add: %v\n%s", err, out)
	}
	// Leak a git override into the environment: repo discovery must still be
	// derived from -C root, not from the leaked variable.
	t.Setenv("GIT_DIR", filepath.Join(root, ".git"))
	t.Setenv("GIT_WORK_TREE", wt)
	_, err = AcquireLock(wt)
	if err == nil || !strings.Contains(err.Error(), "primary checkout") {
		t.Fatalf("worktree must be refused even with GIT_DIR leaked, got %v", err)
	}
}

// TestSecondAcquireIsRefusedInProcess exercises the busy path natively without
// symlinks or child processes: a second handle on the lock must be refused with
// the contention message, and the lock must be free again after Release.
func TestSecondAcquireIsRefusedInProcess(t *testing.T) {
	root := newTestRepo(t)
	first, err := AcquireLock(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AcquireLock(root); err == nil || !strings.Contains(err.Error(), "another writer holds the lock") {
		t.Fatalf("second writer: want contention error, got %v", err)
	}
	if err := first.Release(); err != nil {
		t.Fatal(err)
	}
	again, err := AcquireLock(root)
	if err != nil {
		t.Fatalf("lock must be free after release: %v", err)
	}
	if err := again.Release(); err != nil {
		t.Fatal(err)
	}
}

func strPtr(s string) *string { return &s }
