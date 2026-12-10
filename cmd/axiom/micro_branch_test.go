package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The Micro work runs on the branch checked out at `new`, never on the Macro
// integration branch, and closes only there (0.2.2).

func (r *microRepo) workBranch() string {
	return r.data()["execution_policy"].(map[string]interface{})["integration_branch"].(string)
}

// refs lists every local branch with its tip.
func (r *microRepo) refs() string {
	return r.git("for-each-ref", "--format=%(refname) %(objectname)", "refs/heads")
}

func TestMicroWorkRunsOnItsOwnBranch(t *testing.T) {
	r := newMicroRepo(t) // Macro integration branch: main
	r.git("checkout", "-q", "-b", "feature/a")
	r.git("branch", "release")
	r.micro(0, "new")
	if got := r.workBranch(); got != "feature/a" {
		t.Fatalf("work branch %q, want the current branch feature/a (Macro says main)", got)
	}
	main, release := r.git("rev-parse", "main"), r.git("rev-parse", "release")
	r.twoStepPlan()
	r.approve()
	// 0.2.2 gate P2-1: a foreign branch at the very commit of the work's tip does not belong to the work
	state, _ := os.ReadFile(r.path(".axiom/tasks.json"))
	r.micro(4, "claim", "MT-001", "--owner", "dev", "--branch", "main")
	r.git("checkout", "-q", "main")
	r.micro(4, "claim", "MT-001", "--owner", "dev")
	r.git("checkout", "-q", "-b", "other")
	r.micro(4, "claim", "MT-001", "--owner", "dev")
	r.git("checkout", "-q", "feature/a")
	r.git("branch", "micro/feature/b/x")
	r.micro(4, "claim", "MT-001", "--owner", "dev", "--branch", "micro/feature/b/x") // another work's namespace
	if now, _ := os.ReadFile(r.path(".axiom/tasks.json")); string(now) != string(state) {
		t.Fatal("refused claims changed the work")
	}
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	r.commit("MT-001")
	r.submit(0, "MT-001", r.evidence("mt1.md", "ok\n"))
	r.git("checkout", "-q", "main") // accidental switch
	r.micro(4, "done", "MT-001")
	r.git("checkout", "-q", "feature/a")
	r.micro(0, "done", "MT-001")
	r.git("checkout", "-q", "release")
	r.micro(4, "claim", "MT-002", "--owner", "dev") // release does not contain the work
	r.git("checkout", "-q", "feature/a")
	r.micro(0, "claim", "MT-002", "--owner", "dev")
	r.commit("MT-002")
	r.submit(0, "MT-002", r.evidence("mt2.md", "ok\n"))
	r.micro(0, "review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x")
	r.git("checkout", "-q", "-b", "copy") // same commits, foreign branch
	r.micro(4, "done", "MT-002")
	r.git("checkout", "-q", "feature/a")
	r.git("branch", "-D", "copy")
	r.micro(0, "done", "MT-002")
	if out := r.micro(0, "status"); !strings.Contains(string(out), `"state": "completed"`) {
		t.Fatalf("not completed: %s", out)
	}
	if r.git("rev-parse", "main") != main || r.git("rev-parse", "release") != release {
		t.Fatal("branches outside the work changed")
	}
	// next work on another branch: recorded afresh
	r.git("checkout", "-q", "-b", "feature/b", "main")
	before := r.refs()
	r.micro(0, "new", "--expect-revision", r.rev())
	if got := r.workBranch(); got != "feature/b" {
		t.Fatalf("second work branch %q, want feature/b", got)
	}
	if r.refs() != before {
		t.Fatal("new must not touch any branch")
	}
	// detached HEAD: refused, previous work kept
	state, _ = os.ReadFile(r.path(".axiom/tasks.json"))
	r.git("checkout", "-q", "--detach")
	r.micro(4, "new", "--expect-revision", r.rev(), "--cancel", "x")
	if now, _ := os.ReadFile(r.path(".axiom/tasks.json")); string(now) != string(state) {
		t.Fatal("refused new changed the work")
	}
}

// Micro needs no Macro tracker and no init at all.
func TestMicroWithoutMacro(t *testing.T) {
	r := &microRepo{t, t.TempDir()}
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@example.invalid",
		"GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.invalid", "GIT_CONFIG_NOSYSTEM": "1"} {
		t.Setenv(k, v)
	}
	r.git("init", "-q", "-b", "develop")
	mustWrite(t, filepath.Join(r.root, "README.md"), []byte("x\n"))
	r.git("add", "README.md")
	r.git("commit", "-qm", "base")
	r.git("checkout", "-q", "-b", "JIRA-1-fix")
	r.micro(0, "new")
	if got := r.workBranch(); got != "JIRA-1-fix" {
		t.Fatalf("work branch %q", got)
	}
	develop := r.git("rev-parse", "develop")
	r.plan("MT-001", microtask("MT-001", "DEEP", "FINAL"))
	r.approve()
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	r.commit("fix")
	r.submit(0, "MT-001", r.evidence("gate.md", "ok\n"))
	r.micro(0, "review", "MT-001", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x")
	r.micro(0, "done", "MT-001")
	if r.git("rev-parse", "develop") != develop {
		t.Fatal("develop changed")
	}
	if _, err := os.Stat(r.path("tasks.json")); !os.IsNotExist(err) {
		t.Fatal("Micro must not create a Macro tracker")
	}
}
