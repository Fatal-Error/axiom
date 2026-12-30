package main

import (
	"encoding/json"
	"fmt"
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

// AXI-032 in Micro, without `axiom init`: the lock is part of the plan, so it is
// approved with it and a new one stops every write until the next approval.
func TestMicroSkillLock(t *testing.T) {
	r := newMicroRepo(t)
	r.git("switch", "-q", "-c", "bare", "HEAD~1")
	r.micro(0, "new")
	browser := microtask("MT-001", "FAST", "")
	browser["acceptance_criteria"].([]interface{})[0].(map[string]interface{})["evidence_type"] = "unit-test"
	r.plan("MT-002", browser, microtask("MT-002", "DEEP", "FINAL", "MT-001"))
	lock := func(want int, args ...string) string {
		t.Helper()
		code, out := cli(t, append([]string{"--micro", "skills", "lock", "--root", r.root}, args...)...)
		if code != want {
			t.Fatalf("lock %v: exit %d %s", args, code, out)
		}
		return string(out)
	}
	bare := r.fingerprint()
	if out := lock(0, "--stack", "java"); !strings.Contains(out, `"applied": false`) || r.fingerprint() != bare {
		t.Fatal(out)
	}
	lock(exitBadInput, "--apply")
	lock(exitBadInput, "--apply", "--expect-revision", r.rev(), "--by", "x", "--fingerprint", "0123456789ab")
	lock(0, "--stack", "java", "--apply", "--expect-revision", r.rev())
	lock(exitState, "--apply", "--expect-revision", r.rev()) // nothing to change
	if r.fingerprint() == bare {
		t.Fatal("the fingerprint does not cover the lock")
	}
	// a microtask added after the lock: approve asks for a new lock, which also
	// drops the settings of deleted tasks
	d := r.data()
	bound := d["execution_policy"].(map[string]interface{})["skills"].(map[string]interface{})["tasks"].(map[string]interface{})
	delete(bound, "MT-002")
	bound["MT-009"] = map[string]interface{}{"stack": "go"}
	r.save(d)
	r.micro(exitBadInput, "approve", "--by", "user", "--summary", "s", "--fingerprint", r.fingerprint()[:12]) // MT-009 is unknown
	delete(bound, "MT-009")
	r.save(d)
	r.micro(exitReviewGate, "approve", "--by", "user", "--summary", "s", "--fingerprint", r.fingerprint()[:12])
	bound["MT-009"] = map[string]interface{}{"stack": "go"}
	r.save(d)
	lock(0, "--apply", "--expect-revision", r.rev())
	r.approve()
	out := r.micro(0, "claim", "MT-001", "--owner", "a", "--branch", "bare")
	if !strings.Contains(string(out), `"id": "implement-generic"`) {
		t.Fatalf("%s", out)
	}
	code, brief := cli(t, "--micro", "brief", "--root", r.root, "MT-001")
	if code != 0 || !strings.Contains(string(brief), `"required_evidence"`) || !strings.Contains(string(brief), `"review-generic"`) {
		t.Fatalf("%s", brief)
	}
	if code, out := cli(t, "--micro", "skills", "resolve", "--root", r.root, "--task", "MT-002", "--role", "review", "--stack", "go"); code != exitBadInput {
		t.Fatalf("a stack other than the locked one: exit %d %s", code, out)
	}
	artifact := r.evidence("one.txt", "ok\n")
	r.submit(exitReviewGate, "MT-001", artifact) // untyped PASS
	r.micro(0, "submit", "MT-001", "--claim", r.task("MT-001")["claim_id"].(string), "--evidence", "MT-001-AC01:"+artifact+":PASS:unit-test")
	r.micro(0, "done", "MT-001")

	src := "---\n{\"id\":\"house-review\",\"version\":\"1.0.0\",\"description\":\"d\",\"extends\":\"review-generic\"}\n---\n\n## default: House {#house}\nx\n"
	mustWrite(t, r.path(".axiom/skills/house-review/SKILL.src.md"), []byte(src))
	r.micro(exitReviewGate, "claim", "MT-002", "--owner", "a", "--branch", "bare")
	if code, out := cli(t, "--micro", "validate", "--root", r.root); code != exitError || !strings.Contains(string(out), "lock.skill_changed") {
		t.Fatalf("exit %d %s", code, out)
	}
	r.micro(exitReviewGate, "approve", "--by", "user", "--summary", "s", "--fingerprint", r.fingerprint()[:12]) // of a stale lock
	if _, out := cli(t, "--micro", "brief", "--root", r.root, "MT-002"); !strings.Contains(string(out), `"skill_errors"`) || !strings.Contains(string(out), "now it would use house-review") {
		t.Fatalf("brief hides an unapproved skill: %s", out)
	}
	lock(0, "--apply", "--expect-revision", r.rev())
	if out := string(r.micro(exitError, "claim", "MT-002", "--owner", "a", "--branch", "bare")); out != "" {
		t.Fatal(out)
	}
	r.approve()
	r.micro(0, "claim", "MT-002", "--owner", "a", "--branch", "bare")
	r.commit("two")
	r.submit(0, "MT-002", artifact)
	verdict := func(want int, findings string) {
		t.Helper()
		mustWrite(t, r.path("findings.json"), []byte(findings))
		r.micro(want, "review", "MT-002", "--reviewer", "r", "--result", "CHANGES_REQUESTED", "--summary", "s", "--findings", r.path("findings.json"))
	}
	verdict(exitBadInput, `[{"id":"F1","gravity":"P1"}]`)
	verdict(exitBadInput, `[] []`)
	verdict(exitBadInput, `[{"id":"F1","severity":"P1","severity":"P3","blocking":false,"category":"correctness","phase":"design","summary":"s"}]`)
	verdict(exitBadInput, `[{"id":"F1","severity":"P1","Severity":"P3","blocking":false,"category":"correctness","phase":"design","summary":"s"}]`)
	verdict(exitBadInput, `[{"id":"F1","severity":"P2","category":"correctness","phase":"design","summary":"s"}]`)
	verdict(0, `[{"id":"F1","severity":"P1","blocking":true,"category":"correctness","phase":"design","summary":"s"}]`)
	if !strings.Contains(fmt.Sprint(r.task("MT-002")["review"]), "phase:design") {
		t.Fatal(r.task("MT-002")["review"])
	}
}

// An explicit stack does not need the project configuration.
func TestSkillsResolveIgnoresConfigWithStack(t *testing.T) {
	r := newMicroRepo(t)
	r.micro(0, "new")
	r.twoStepPlan()
	mustWrite(t, r.path(".axiom/config.toml"), []byte("bad = 1\n"))
	args := []string{"--micro", "skills", "resolve", "--root", r.root, "--task", "MT-001", "--role", "review"}
	if code, out := cli(t, append(args, "--stack", "java")...); code != exitOK {
		t.Fatalf("exit %d %s", code, out)
	}
	if code, _ := cli(t, args...); code != exitError {
		t.Fatal("an invalid config was ignored when it was needed", code)
	}
}

// In Macro the owner approves the fingerprint shown by the plan of the lock.
func TestMacroSkillLock(t *testing.T) {
	r := newMicroRepo(t)
	run := func(want int, args ...string) map[string]interface{} {
		t.Helper()
		code, out := cli(t, append([]string{"skills", "lock", "--root", r.root}, args...)...)
		if code != want {
			t.Fatalf("%v: exit %d %s", args, code, out)
		}
		var env struct {
			Revision int
			Data     map[string]interface{}
		}
		_ = json.Unmarshal(out, &env)
		if env.Data != nil {
			env.Data["rev"] = fmt.Sprint(env.Revision)
		}
		return env.Data
	}
	plan := run(0, "--stack", "go")
	apply := []string{"--stack", "go", "--apply", "--expect-revision", plan["rev"].(string), "--fingerprint", plan["fingerprint"].(string)[:12]}
	run(exitBadInput, apply...)
	run(exitReviewGate, append(apply, "--by", "Coordinator")...)
	if done := run(0, append(apply, "--by", "owner")...); done["fingerprint"] != plan["fingerprint"] || done["needs_approval"] != false {
		t.Fatal(done)
	}
	if again := run(0); again["current"] != true {
		t.Fatal(again)
	}
	if code, out := cli(t, "validate", "--root", r.root); code != 0 {
		t.Fatalf("%s", out)
	}
}
