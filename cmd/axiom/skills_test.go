package main

import (
	"os"
	"strings"
	"testing"
)

// Micro without `axiom init`: built-in skills resolve, nothing is written.
func TestSkillsResolveInMicro(t *testing.T) {
	r := newMicroRepo(t)
	r.git("switch", "-q", "-c", "bare", "HEAD~1") // the commit before `axiom init`
	r.micro(0, "new")
	r.twoStepPlan()
	resolve := func(args ...string) (int, string) {
		code, out := cli(t, append([]string{"--micro", "skills", "resolve", "--root", r.root, "--capability", "go"}, args...)...)
		return code, string(out)
	}
	code, out := resolve("--task", "MT-002", "--role", "review", "--stack", "java")
	if code != exitOK || !strings.Contains(out, `"id": "review-generic"`) || !strings.Contains(out, `"fallback": true`) || !strings.Contains(out, `"review_level": "DEEP"`) {
		t.Fatalf("exit %d %s", code, out)
	}
	if code, out = resolve("--task", "MT-002", "--role", "review", "--stack", "java", "--require-specialization"); code != exitReviewGate || !strings.Contains(out, "resolve.specialization_missing") {
		t.Fatalf("exit %d %s", code, out)
	}
	if code, out = resolve("--task", "MT-001", "--role", "implement", "--stack", "go", "--markdown"); code != exitOK || !strings.HasPrefix(out, "---\nname: implement-go\n") {
		t.Fatalf("exit %d %s", code, out)
	}
	for _, bad := range [][]string{{"--role", "review"}, {"--task", "MT-001"}, {"--task", "MT-009", "--role", "review"}, {"--task", "MT-001", "--role", "retrospective"}} {
		if code, _ := resolve(bad...); code != exitBadInput {
			t.Errorf("%v: exit %d", bad, code)
		}
	}
	if code, _ := cli(t, "--micro", "skills", "compile", "--root", r.root); code != exitBadInput {
		t.Error("compile accepted --micro")
	}
	if _, err := os.Stat(r.path(".agents")); !os.IsNotExist(err) {
		t.Error("resolve wrote files")
	}
	if code, _ := cli(t, "skills", "compile", "--root", r.root, "--apply"); code != exitOK {
		t.Fatal("compile without init", code)
	}
	if code, out = resolve("--task", "MT-001", "--role", "implement", "--stack", "go"); code != exitOK || !strings.Contains(out, `"compiled": "current"`) {
		t.Fatalf("exit %d %s", code, out)
	}
	if code, _ := cli(t, "skills", "validate", "--root", r.root); code != exitOK {
		t.Fatal("validate", code)
	}
}

// The directory given, or the current one, wins over the enclosing repository: the level must come from the tracker asked for.
func TestSkillsExplicitRootInsideAnotherRepository(t *testing.T) {
	outer := newMicroRepo(t)
	outer.micro(0, "new")
	outer.plan("MT-002", microtask("MT-001", "FAST", ""), microtask("MT-002", "DEEP", "FINAL", "MT-001"))
	raw, _ := os.ReadFile(outer.path(".axiom/tasks.json"))
	inner := outer.path("pkg")
	mustWrite(t, inner+"/.axiom/tasks.json", []byte(strings.Replace(strings.Replace(string(raw), `"execution_mode": "FAST"`, `"execution_mode": "STANDARD"`, 1), `"review_block": null`, `"review_block": "B"`, 1)))
	code, out := cli(t, "--micro", "skills", "resolve", "--root", inner, "--task", "MT-001", "--role", "review", "--stack", "java")
	if code != exitOK || !strings.Contains(string(out), `"review_level": "STANDARD"`) {
		t.Fatalf("exit %d %s", code, out)
	}
	t.Chdir(inner) // and so does the current directory, as for the tracker commands
	code, out = cli(t, "--micro", "skills", "resolve", "--task", "MT-001", "--role", "review", "--stack", "java")
	if code != exitOK || !strings.Contains(string(out), `"review_level": "STANDARD"`) {
		t.Fatalf("exit %d %s", code, out)
	}
	if code, _ = cli(t, "skills", "compile", "--apply"); code != exitOK {
		t.Fatal("compile", code)
	}
	if _, err := os.Stat(outer.path(".agents/skills/review-go/SKILL.md")); err != nil {
		t.Fatal("compile without --root must use the repository root", err)
	}
}
