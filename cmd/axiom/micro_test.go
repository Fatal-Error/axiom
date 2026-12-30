package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// AXI-026: Micro mode in the Go CLI (port of the Lite tracker, AXI-025).

// TestMain lets the test binary act as the axiom CLI, so the concurrency test
// runs real separate processes without a build step.
func TestMain(m *testing.M) {
	if os.Getenv("AXIOM_TEST_AS_CLI") == "1" {
		os.Exit(run(os.Args[1:]))
	}
	os.Exit(m.Run())
}

type microRepo struct {
	t    *testing.T
	root string
}

func newMicroRepo(t *testing.T) *microRepo {
	t.Helper()
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@example.invalid",
		"GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.invalid", "GIT_CONFIG_NOSYSTEM": "1"} {
		t.Setenv(k, v)
	}
	r := &microRepo{t, t.TempDir()}
	r.git("init", "-q", "-b", "main")
	mustWrite(t, filepath.Join(r.root, "README.md"), []byte("x\n"))
	r.git("add", "README.md")
	r.git("commit", "-qm", "base")
	if code, out := cli(t, "init", "--root", r.root, "--apply", "--integration-branch", "main"); code != 0 {
		t.Fatalf("init: %d %s", code, out)
	}
	r.people(`["user", "owner", "u"]`)
	r.git("add", "-A")
	r.git("commit", "-qm", "adopt")
	return r
}

// people writes the list of who decides, as the owner does by hand.
func (r *microRepo) people(list string) {
	r.t.Helper()
	raw, _ := os.ReadFile(r.path("tasks.json"))
	field := regexp.MustCompile(`"authorized_people": \[[^\]]*\]`)
	if !field.Match(raw) {
		r.t.Fatal("no authorized_people in tasks.json")
	}
	mustWrite(r.t, r.path("tasks.json"), field.ReplaceAll(raw, []byte(`"authorized_people": `+list)))
}

func (r *microRepo) git(args ...string) string {
	r.t.Helper()
	out, err := exec.Command("git", append([]string{"-C", r.root}, args...)...).CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (r *microRepo) path(p string) string { return filepath.Join(r.root, filepath.FromSlash(p)) }

func (r *microRepo) data() map[string]interface{} {
	r.t.Helper()
	var d map[string]interface{}
	raw, err := os.ReadFile(r.path(".axiom/tasks.json"))
	if err != nil {
		r.t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		r.t.Fatal(err)
	}
	return d
}

func (r *microRepo) save(d map[string]interface{}) {
	raw, _ := json.MarshalIndent(d, "", "  ")
	mustWrite(r.t, r.path(".axiom/tasks.json"), raw)
}

func (r *microRepo) rev() string { return fmt.Sprint(int64(r.data()["revision"].(float64))) }

func (r *microRepo) task(id string) map[string]interface{} {
	for _, x := range r.data()["tasks"].([]interface{}) {
		if t := x.(map[string]interface{}); t["id"] == id {
			return t
		}
	}
	r.t.Fatalf("no task %s", id)
	return nil
}

// micro runs `axiom --micro <cmd> --root R [--expect-revision current] args...` and checks the exit code.
func (r *microRepo) micro(want int, cmd string, args ...string) []byte {
	r.t.Helper()
	argv := []string{"--micro", cmd, "--root", r.root}
	if cmd != "validate" && cmd != "status" && cmd != "ready" && cmd != "new" {
		argv = append(argv, "--expect-revision", r.rev())
	}
	code, out := cli(r.t, append(argv, args...)...)
	if code != want {
		r.t.Fatalf("axiom --micro %s %v: exit %d, want %d\n%s", cmd, args, code, want, out)
	}
	return out
}

func (r *microRepo) fingerprint() string {
	r.t.Helper()
	var env struct {
		Data struct {
			Micro struct{ Fingerprint string } `json:"micro"`
		} `json:"data"`
	}
	_, out := cli(r.t, "--micro", "validate", "--root", r.root)
	_ = json.Unmarshal(out, &env)
	return env.Data.Micro.Fingerprint
}

func microtask(id, mode, block string, deps ...string) map[string]interface{} {
	t := map[string]interface{}{"id": id, "milestone": "MICRO", "title": id, "priority": "P1", "dependencies": deps,
		"specification": ".axiom/request.md#" + strings.ToLower(id), "deliverable": "x",
		"acceptance_criteria": []interface{}{map[string]interface{}{"id": id + "-AC01", "description": "x"}},
		"execution_mode":      mode, "mode_rationale": "test", "review_block": nil, "status": "TODO", "attempt": 0, "evidence": []interface{}{}}
	if deps == nil {
		t["dependencies"] = []string{}
	}
	if block != "" {
		t["review_block"] = block
	}
	for _, k := range []string{"owner", "claim_id", "branch", "worktree", "base_sha", "head_sha", "integrated_sha", "claimed_at", "updated_at", "review", "blocker"} {
		t[k] = nil
	}
	return t
}

// plan writes a plan of the given microtasks with gate (if any) and their request sections.
func (r *microRepo) plan(gate string, tasks ...map[string]interface{}) {
	d := r.data()
	list := []interface{}{}
	req := "\nPROJ-1: add a thing.\n"
	for _, t := range tasks {
		list = append(list, t)
		req += fmt.Sprintf("\n<a id=\"%s\"></a>\nstep %s\n", strings.ToLower(t["id"].(string)), t["id"])
	}
	d["tasks"] = list
	d["milestones"] = []interface{}{map[string]interface{}{"id": "MICRO", "task_count": len(tasks)}}
	gates := map[string]interface{}{}
	if gate != "" {
		gates["MICRO"] = gate
	}
	d["execution_policy"].(map[string]interface{})["gates"] = gates
	d["execution_policy"].(map[string]interface{})["max_open_blocks"] = 8
	r.save(d)
	f, _ := os.OpenFile(r.path(".axiom/request.md"), os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(req)
	f.Close()
}

func (r *microRepo) twoStepPlan() {
	r.plan("MT-002", microtask("MT-001", "FAST", ""), microtask("MT-002", "DEEP", "FINAL", "MT-001"))
}

func (r *microRepo) approve() {
	r.micro(0, "approve", "--by", "user", "--summary", "plan ok", "--fingerprint", r.fingerprint()[:12])
}

func (r *microRepo) evidence(name, text string) string {
	mustWrite(r.t, r.path(".axiom/evidence/"+name), []byte(text))
	return ".axiom/evidence/" + name
}

func (r *microRepo) commit(msg string) {
	name := "work-" + strings.ReplaceAll(msg, " ", "-") + ".txt"
	mustWrite(r.t, r.path(name), []byte(msg+"\n"))
	r.git("add", name)
	r.git("commit", "-qm", msg)
}

func (r *microRepo) submit(want int, id, artifact string) {
	r.t.Helper()
	r.micro(want, "submit", id, "--claim", fmt.Sprint(r.task(id)["claim_id"]), "--evidence", id+"-AC01:"+artifact+":PASS")
}

func TestMicroLifecycleAndMacroUntouched(t *testing.T) {
	r := newMicroRepo(t)
	macro, _ := os.ReadFile(r.path("tasks.json"))
	r.micro(1, "status") // nothing started
	if code, _ := cli(t, "new", "--root", r.root); code != exitBadInput {
		t.Fatal("new needs --micro")
	}
	if code, _ := cli(t, "--micro", "init", "--root", r.root); code != exitBadInput {
		t.Fatal("init does not take --micro")
	}
	r.micro(0, "new")
	if st := r.git("status", "--porcelain", "--untracked-files=all", "--", ".axiom"); st != "" {
		t.Fatalf("Micro data must be ignored: %q", st)
	}
	if _, out := cli(t, "status", "--root", r.root); !strings.Contains(string(out), `"state": "draft 0/0"`) && !strings.Contains(string(out), `"state": "draft`) {
		t.Fatalf("macro status must point at the Micro work: %s", out)
	}
	cli(t, "--micro", "new", "--root", r.root, "--expect-revision", r.rev()) // an empty draft is active work
	if r.data()["tasks"] == nil {
		t.Fatal("draft lost")
	}
	r.plan("", microtask("MT-001", "FAST", ""), microtask("MT-002", "DEEP", "FINAL", "MT-001"))
	r.micro(3, "claim", "MT-001", "--owner", "dev")                                             // not approved
	r.micro(5, "approve", "--by", "u", "--summary", "x", "--fingerprint", r.fingerprint()[:12]) // gate missing
	d := r.data()
	d["execution_policy"].(map[string]interface{})["gates"] = map[string]interface{}{"MICRO": "MT-002"}
	r.save(d)
	fp := r.fingerprint()
	if code, _ := cli(t, "--micro", "approve", "--root", r.root, "--by", "u", "--summary", "x", "--fingerprint", fp); code != exitBadInput {
		t.Fatal("CAS is mandatory")
	}
	wrong := strings.Repeat("0", 12)
	if fp[0] == '0' {
		wrong = strings.Repeat("1", 12)
	}
	for _, bad := range []string{fp[:11], wrong} {
		r.micro(2, "approve", "--by", "u", "--summary", "x", "--fingerprint", bad)
	}
	r.approve()
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	r.commit("MT-001")
	r.micro(2, "submit", "MT-001", "--evidence", "MT-001-AC01:"+r.evidence("mt1.md", "ok\n")+":PASS") // no --claim
	r.submit(0, "MT-001", ".axiom/evidence/mt1.md")
	ev := r.task("MT-001")["evidence"].([]interface{})[0].(map[string]interface{})
	if sum := sha256.Sum256([]byte("ok\n")); ev["sha256"] != hex.EncodeToString(sum[:]) {
		t.Fatalf("evidence hash not recorded: %v", ev)
	}
	r.micro(0, "done", "MT-001")
	r.micro(0, "claim", "MT-002", "--owner", "dev")
	r.commit("MT-002")
	r.submit(0, "MT-002", r.evidence("mt2.md", "ok\n"))
	r.evidence("mt2.md", "tampered\n")
	r.micro(5, "review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x")
	r.evidence("mt2.md", "ok\n")
	r.micro(0, "review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "matches request")
	r.evidence("mt2.md", "tampered\n")
	r.micro(5, "done", "MT-002") // integrity checked again at the final validation
	r.evidence("mt2.md", "ok\n")
	r.micro(0, "done", "MT-002")
	if out := r.micro(0, "status"); !strings.Contains(string(out), `"state": "completed"`) {
		t.Fatalf("not completed: %s", out)
	}
	raw, _ := os.ReadFile(r.path(".axiom/events.jsonl"))
	commands := []string{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var e struct{ Command string }
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatal(err)
		}
		commands = append(commands, e.Command)
	}
	if got := strings.Join(commands, " "); got != "new approve claim submit done claim submit review done" {
		t.Fatalf("events: %s", got)
	}
	old := r.data()["revision"].(float64)
	r.micro(2, "new") // CAS required once a work exists
	if code, out := cli(t, "--micro", "new", "--root", r.root, "--expect-revision", r.rev()); code != 0 {
		t.Fatalf("completed work is replaced without --cancel: %s", out)
	}
	if r.data()["revision"].(float64) <= old || len(r.data()["tasks"].([]interface{})) != 0 {
		t.Fatal("new work must start empty above the previous revision")
	}
	if entries, _ := os.ReadDir(r.path(".axiom/evidence")); len(entries) != 0 {
		t.Fatal("evidence of the previous work kept")
	}
	if now, _ := os.ReadFile(r.path("tasks.json")); string(now) != string(macro) {
		t.Fatal("Macro tracker touched")
	}
	if code, _ := cli(t, "validate", "--root", r.root); code != 0 {
		t.Fatal("Macro no longer valid")
	}
}

func TestMicroPlanChangeNeedsNewApproval(t *testing.T) {
	r := newMicroRepo(t)
	r.micro(0, "new")
	r.twoStepPlan()
	old := r.fingerprint()
	r.approve()
	d := r.data()
	d["tasks"].([]interface{})[0].(map[string]interface{})["acceptance_criteria"] = []interface{}{map[string]interface{}{"id": "MT-001-AC01", "description": "else"}}
	r.save(d)
	r.micro(1, "claim", "MT-001", "--owner", "dev")
	r.micro(1, "validate")
	if r.fingerprint() == old {
		t.Fatal("fingerprint must follow the plan and stay visible while writes are refused")
	}
	r.micro(2, "approve", "--by", "u", "--summary", "old", "--fingerprint", old[:12])
	r.approve()
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	f, _ := os.OpenFile(r.path(".axiom/request.md"), os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString("scope creep\n")
	f.Close()
	for _, c := range r.work() { // reopen included (M7-GATE J5)
		r.want(1, "baseline.fingerprint_mismatch", c...)
	}
	claim := fmt.Sprint(r.task("MT-001")["claim_id"])
	r.micro(1, "submit", "MT-001", "--claim", claim, "--evidence", "MT-001-AC01:"+r.evidence("x.txt", "x")+":PASS")
	r.micro(3, "release", "MT-001", "--claim", "wrong", "--reason", "x")
	r.micro(0, "release", "MT-001", "--claim", claim, "--reason", "x")
	r.micro(1, "claim", "MT-001", "--owner", "dev") // it gave back the task, it approved nothing
}

// Review M7-GATE I1: one person who approves the plan and works on it can always
// approve again, from every state, with and without a skill lock.
func TestWhoWorksOnAMicroPlanCanApproveItAgain(t *testing.T) {
	for _, state := range []string{"IN_PROGRESS", "REVIEW", "BLOCKED"} {
		for _, locked := range []bool{false, true} {
			r := newMicroRepo(t)
			r.micro(0, "new")
			r.twoStepPlan()
			lock := func() {
				if code, out := cli(t, "--micro", "skills", "lock", "--root", r.root, "--stack", "go", "--apply", "--expect-revision", r.rev()); locked && code != 0 {
					t.Fatalf("%s: %d %s", state, code, out)
				}
			}
			if locked {
				lock()
			}
			r.approve()
			r.micro(0, "claim", "MT-001", "--owner", "user")
			claim := fmt.Sprint(r.task("MT-001")["claim_id"])
			if state == "REVIEW" {
				r.submit(0, "MT-001", r.evidence("one.txt", "ok"))
			}
			if state == "BLOCKED" {
				r.micro(0, "block", "MT-001", "--claim", claim, "--reason", "x", "--unblock", "y")
			}
			f, _ := os.OpenFile(r.path(".axiom/request.md"), os.O_APPEND|os.O_WRONLY, 0)
			f.WriteString("more\n")
			f.Close()
			if locked {
				mustWrite(t, r.path(".axiom/skills/house/SKILL.src.md"), []byte("---\n{\"id\":\"house\",\"version\":\"1.0.0\",\"description\":\"d\",\"stack\":\"go\",\"extends\":\"implement-go\"}\n---\n\n## default: House {#house}\nx\n"))
				lock()
			}
			r.micro(exitReviewGate, "approve", "--by", "user", "--summary", "x", "--fingerprint", r.fingerprint()[:12])
			switch state {
			case "IN_PROGRESS":
				r.micro(0, "release", "MT-001", "--claim", claim, "--reason", "x")
			case "REVIEW":
				r.micro(0, "block", "MT-001", "--claim", claim, "--reason", "x", "--unblock", "y")
				fallthrough
			case "BLOCKED":
				r.micro(0, "unblock", "MT-001", "--reason", "x")
			}
			r.micro(1, "claim", "MT-001", "--owner", "user")
			r.approve()
			r.micro(0, "claim", "MT-001", "--owner", "user")
		}
	}
}

func TestMicroResetGuardsAndStaleAgents(t *testing.T) {
	r := newMicroRepo(t)
	r.micro(0, "new")
	r.twoStepPlan()
	r.approve()
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	oldClaim, oldRev := fmt.Sprint(r.task("MT-001")["claim_id"]), r.rev()
	r.micro(3, "new", "--cancel", "dropped", "--expect-revision", oldRev) // live claim
	r.micro(3, "release", "MT-001", "--claim", "wrong", "--reason", "x")
	r.micro(0, "release", "MT-001", "--claim", oldClaim, "--reason", "cancel")
	r.micro(3, "new", "--cancel", "x", "--expect-revision", oldRev) // stale CAS
	r.micro(0, "new", "--cancel", "dropped by the user", "--expect-revision", r.rev())
	if raw, _ := os.ReadFile(r.path(".axiom/events.jsonl")); !strings.Contains(string(raw), "cancelled: dropped by the user") {
		t.Fatalf("cancel reason not recorded: %s", raw)
	}
	r.twoStepPlan()
	r.approve()
	r.micro(0, "claim", "MT-001", "--owner", "dev2")
	r.commit("next")
	artifact := r.evidence("e.md", "ok\n")
	// an agent of the previous work: its revision and its claim are both stale
	if code, _ := cli(t, "--micro", "submit", "MT-001", "--root", r.root, "--expect-revision", oldRev, "--claim", oldClaim, "--evidence", "MT-001-AC01:"+artifact+":PASS"); code != exitState {
		t.Fatal("stale revision accepted")
	}
	r.micro(3, "submit", "MT-001", "--claim", oldClaim, "--evidence", "MT-001-AC01:"+artifact+":PASS")
	if r.task("MT-001")["owner"] != "dev2" {
		t.Fatal("stale agent changed the work")
	}
}

func TestMicroBrokenOrLostStateIsRecoverable(t *testing.T) {
	r := newMicroRepo(t)
	r.micro(0, "new")
	for _, broken := range []string{"{broken", "[]", `{"revision": 1}`, `{"requirements_source": ".axiom/request.md", "tasks": null}`} {
		mustWrite(t, r.path(".axiom/tasks.json"), []byte(broken))
		if _, out := cli(t, "status", "--root", r.root); !strings.Contains(string(out), "unreadable") {
			t.Fatalf("Macro status must survive a broken Micro work: %s", out)
		}
		r.micro(3, "new")
		r.micro(0, "new", "--cancel", "broken draft")
	}
	// a revision that outran the clock, then lost: the next work still starts above it
	r.twoStepPlan()
	d := r.data()
	d["revision"] = 4_000_000_000
	r.save(d)
	r.approve() // recorded in events.jsonl
	stale := r.rev()
	os.Remove(r.path(".axiom/tasks.json"))
	r.micro(0, "new")
	if r.rev() <= stale {
		t.Fatalf("revision %s not above the lost %s", r.rev(), stale)
	}
	// without a revision in tasks.json, a malformed event leaves no safe bound: refuse, wipe nothing
	f, _ := os.OpenFile(r.path(".axiom/events.jsonl"), os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString("{\"revision\": tru\n")
	f.Close()
	mustWrite(t, r.path(".axiom/tasks.json"), []byte("[]"))
	r.evidence("kept.md", "x")
	r.micro(3, "new", "--cancel", "x")
	if _, err := os.Stat(r.path(".axiom/evidence/kept.md")); err != nil {
		t.Fatal("refused reset wiped evidence")
	}
	// not a regular file: refused, never treated as absent
	os.Remove(r.path(".axiom/tasks.json"))
	if err := os.Symlink(r.path("elsewhere.json"), r.path(".axiom/tasks.json")); err != nil {
		t.Skip("symlinks unavailable")
	}
	r.micro(3, "new", "--cancel", "x")
}

func TestMicroSymlinksAreNeverWrittenThrough(t *testing.T) {
	r := newMicroRepo(t)
	r.micro(0, "new")
	r.twoStepPlan()
	outside := filepath.Join(t.TempDir(), "victim.txt")
	mustWrite(t, outside, []byte("keep\n"))
	os.Remove(r.path(".axiom/events.jsonl"))
	if err := os.Symlink(outside, r.path(".axiom/events.jsonl")); err != nil {
		t.Skip("symlinks unavailable")
	}
	before, _ := os.ReadFile(r.path(".axiom/tasks.json"))
	r.micro(1, "approve", "--by", "u", "--summary", "ok", "--fingerprint", r.fingerprint()[:12])
	if got, _ := os.ReadFile(outside); string(got) != "keep\n" {
		t.Fatal("wrote through the symlink")
	}
	if after, _ := os.ReadFile(r.path(".axiom/tasks.json")); string(after) != string(before) {
		t.Fatal("state changed after a refused write")
	}
	os.Remove(r.path(".axiom/events.jsonl"))
	planted := filepath.Join(t.TempDir(), "planted")
	os.Remove(r.path(".axiom/.gitignore"))
	os.Symlink(planted, r.path(".axiom/.gitignore"))
	r.micro(0, "new", "--cancel", "again", "--expect-revision", r.rev())
	if _, err := os.Stat(planted); err == nil {
		t.Fatal(".gitignore written through a symlink")
	}
	if st, _ := os.Lstat(r.path(".axiom/.gitignore")); st.Mode()&os.ModeSymlink != 0 {
		t.Fatal(".gitignore still a symlink")
	}
	// a symlinked .axiom is refused outright
	other := t.TempDir()
	os.Rename(r.path(".axiom"), filepath.Join(other, "moved"))
	os.Symlink(filepath.Join(other, "moved"), r.path(".axiom"))
	r.micro(2, "new", "--cancel", "x")
}

func TestMicroEvidencePaths(t *testing.T) {
	r := newMicroRepo(t)
	r.micro(0, "new")
	r.twoStepPlan()
	r.approve()
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	r.commit("x")
	mustWrite(t, r.path("loose.md"), []byte("x"))
	for _, bad := range []string{"loose.md", ".axiom/evidence/../request.md", ".axiom/evidence/missing.md", "/etc/hostname"} {
		if code, _ := cli(t, "--micro", "submit", "MT-001", "--root", r.root, "--expect-revision", r.rev(), "--claim", fmt.Sprint(r.task("MT-001")["claim_id"]), "--evidence", "MT-001-AC01:"+bad+":PASS"); code == 0 {
			t.Fatalf("evidence %s accepted", bad)
		}
	}
	outside := t.TempDir()
	mustWrite(t, filepath.Join(outside, "x.md"), []byte("x"))
	if err := os.Symlink(r.path("README.md"), r.path(".axiom/evidence/in.md")); err != nil {
		t.Skip("symlinks unavailable")
	}
	os.Symlink(filepath.Join(outside, "x.md"), r.path(".axiom/evidence/out.md"))
	r.submit(2, "MT-001", ".axiom/evidence/in.md") // inside the repo, outside evidence/
	r.submit(2, "MT-001", ".axiom/evidence/out.md")
	os.RemoveAll(r.path(".axiom/evidence"))
	os.Symlink(outside, r.path(".axiom/evidence"))
	r.submit(2, "MT-001", ".axiom/evidence/x.md") // evidence dir itself redirected
}

func TestMacroEvidenceRulesUnchanged(t *testing.T) {
	r := newMicroRepo(t)
	r.micro(0, "new")
	// a minimal authorized Macro backlog next to the Micro work
	var d map[string]interface{}
	raw, _ := os.ReadFile(r.path("tasks.json"))
	json.Unmarshal(raw, &d)
	spec := "# Tasks\n\n<a id=\"t-001\"></a>\nspec\n"
	mustWrite(t, r.path(d["requirements_source"].(string)), []byte(spec))
	task := microtask("T-001", "FAST", "")
	task["milestone"], task["specification"] = "M1", d["requirements_source"].(string)+"#t-001"
	sum := sha256.Sum256([]byte(spec))
	d["tasks"], d["milestones"], d["authorized_milestones"] = []interface{}{task}, []interface{}{map[string]interface{}{"id": "M1", "task_count": 1}}, []string{"M1"}
	d["requirements_sha256"] = hex.EncodeToString(sum[:])
	raw, _ = json.MarshalIndent(d, "", "  ")
	mustWrite(t, r.path("tasks.json"), raw)
	if code, _ := cli(t, "validate", "--root", r.root); code != 0 {
		t.Fatal("fixture backlog invalid")
	}
	r.git("add", "-A")
	r.git("commit", "-qm", "backlog")
	rev := fmt.Sprint(int(d["revision"].(float64)))
	if code, out := cli(t, "claim", "T-001", "--root", r.root, "--owner", "dev", "--expect-revision", rev); code != 0 {
		t.Fatalf("claim: %s", out)
	}
	r.commit("x")
	raw, _ = os.ReadFile(r.path("tasks.json"))
	json.Unmarshal(raw, &d)
	claim := fmt.Sprint(d["tasks"].([]interface{})[0].(map[string]interface{})["claim_id"])
	rev = fmt.Sprint(int(d["revision"].(float64)))
	mustWrite(t, r.path(".axiom/evidence/m.md"), []byte("x"))
	if code, _ := cli(t, "submit", "T-001", "--root", r.root, "--claim", claim, "--expect-revision", rev, "--evidence", "T-001-AC01:.axiom/evidence/m.md:PASS"); code != exitReviewGate {
		t.Fatalf("Macro must refuse uncommitted evidence (exit %d)", code)
	}
	mustWrite(t, r.path("ev.md"), []byte("x"))
	r.git("add", "ev.md")
	r.git("commit", "-qm", "evidence")
	if code, out := cli(t, "submit", "T-001", "--root", r.root, "--claim", claim, "--expect-revision", rev, "--evidence", "T-001-AC01:ev.md:PASS"); code != 0 {
		t.Fatalf("submit: %s", out)
	}
	raw, _ = os.ReadFile(r.path("tasks.json"))
	if strings.Contains(string(raw), `"sha256"`) {
		t.Fatal("Macro evidence must not carry sha256")
	}
}

func TestMicroGateValidatesTheWholeWork(t *testing.T) {
	r := newMicroRepo(t)
	r.micro(0, "new")
	r.plan("MT-002", microtask("MT-001", "FAST", ""), microtask("MT-003", "FAST", ""), microtask("MT-002", "DEEP", "FINAL", "MT-001"))
	r.micro(5, "approve", "--by", "u", "--summary", "x", "--fingerprint", r.fingerprint()[:12]) // MT-003 not under the gate
	d := r.data()
	d["tasks"].([]interface{})[2].(map[string]interface{})["dependencies"] = []string{"MT-001", "MT-003"}
	r.save(d)
	r.approve()
	base := r.git("rev-parse", "HEAD")
	for _, id := range []string{"MT-001", "MT-003"} {
		r.micro(0, "claim", id, "--owner", "dev")
		r.commit(id)
		r.submit(0, id, r.evidence(id+".md", "ok\n"))
		r.micro(0, "done", id)
	}
	// a gate branch that does not contain the implementation (not started from the work's branch) cannot be claimed
	r.git("checkout", "-q", "-b", "micro/main/gate", base)
	r.micro(4, "claim", "MT-002", "--owner", "dev")
	r.micro(4, "claim", "MT-002", "--owner", "dev", "--branch", "micro/main/gate")
	r.git("checkout", "-q", "main")
	r.micro(0, "claim", "MT-002", "--owner", "dev")
	r.commit("gate")
	r.submit(0, "MT-002", r.evidence("gate.md", "ok\n"))
	r.micro(0, "review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x")
	r.micro(0, "done", "MT-002")
}

func TestMicroClaimsInRegisteredWorktrees(t *testing.T) {
	r := newMicroRepo(t)
	r.git("checkout", "-q", "-b", "feature/w") // the work's branch, not the Macro integration branch
	r.commit("feature start")
	r.micro(0, "new")
	r.plan("MT-003", microtask("MT-001", "STANDARD", "A"), microtask("MT-002", "STANDARD", "B"), microtask("MT-003", "DEEP", "FINAL", "MT-001", "MT-002"))
	r.approve()
	main := r.git("rev-parse", "main")
	r.git("branch", "from-main", "main")
	r.micro(4, "claim", "MT-001", "--owner", "a", "--branch", "from-main") // not started from the work's branch
	wt := filepath.Join(t.TempDir(), "wt1")
	r.git("branch", "micro/feature/w/mt-001") // secondary branches live in the work's namespace
	r.git("branch", "micro/feature/w/mt-002")
	r.git("worktree", "add", "-q", wt, "micro/feature/w/mt-001")
	unregistered := t.TempDir()
	r.micro(4, "claim", "MT-001", "--owner", "a", "--worktree", unregistered)
	r.micro(4, "claim", "MT-001", "--owner", "a", "--worktree", wt, "--branch", "micro/feature/w/mt-002") // not that worktree's branch
	r.micro(4, "claim", "MT-001", "--owner", "a", "--branch", "no-such-branch")
	out := r.micro(0, "claim", "MT-001", "--owner", "a", "--worktree", wt)
	if !strings.Contains(string(out), `"branch": "micro/feature/w/mt-001"`) || !strings.Contains(string(out), `"claim_id": "`) {
		t.Fatalf("claim must report branch and claim_id: %s", out)
	}
	r.micro(0, "claim", "MT-002", "--owner", "b", "--branch", "micro/feature/w/mt-002")
	// review P1: a submit without --head from a worktree records the claimed branch's tip, never the primary HEAD
	out2, err := exec.Command("git", "-C", wt, "commit", "-q", "--allow-empty", "-m", "work in wt").CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, out2)
	}
	tip := r.git("rev-parse", "refs/heads/micro/feature/w/mt-001")
	r.commit("primary moved") // the primary checkout's HEAD descends from the base too
	r.micro(0, "submit", "MT-001", "--claim", fmt.Sprint(r.task("MT-001")["claim_id"]), "--evidence", "MT-001-AC01:"+r.evidence("wt.md", "ok\n")+":PASS")
	if got := r.task("MT-001")["head_sha"]; got != tip {
		t.Fatalf("head %v, want the worktree branch tip %s", got, tip)
	}
	if code, _ := cli(t, "claim", "AXI-001", "--root", r.root, "--owner", "x", "--worktree", wt, "--expect-revision", "1"); code == 0 {
		t.Fatal("Macro must keep refusing --worktree")
	}
	// integration only into the work's branch: merged elsewhere it cannot close
	r.micro(0, "review", "MT-001", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x")
	r.git("checkout", "-q", "from-main")
	r.git("merge", "-q", "--no-ff", "-m", "wrong target", "micro/feature/w/mt-001")
	r.micro(4, "done", "MT-001")
	r.git("checkout", "-q", "feature/w")
	r.git("merge", "-q", "--no-ff", "-m", "integrate MT-001", "micro/feature/w/mt-001")
	r.micro(0, "done", "MT-001")
	if r.git("rev-parse", "main") != main {
		t.Fatal("main changed")
	}
}

// AC01: several real processes work on microtasks of the same request at once;
// every write is serialized by the lock and fenced by CAS, none is lost, and a
// contended claim has exactly one winner.
func TestMicroConcurrentAgentProcesses(t *testing.T) {
	r := newMicroRepo(t)
	main := r.git("rev-parse", "main")
	r.git("checkout", "-q", "-b", "feature/team") // agents branch off the work's branch
	r.micro(0, "new")
	const n = 6
	tasks, deps := []map[string]interface{}{}, []string{}
	for i := 1; i <= n; i++ {
		id := fmt.Sprintf("MT-%03d", i)
		tasks = append(tasks, microtask(id, "STANDARD", fmt.Sprintf("B%d", i)))
		deps = append(deps, id)
		r.git("branch", "micro/feature/team/"+strings.ToLower(id))
	}
	r.plan("MT-099", append(tasks, microtask("MT-099", "DEEP", "FINAL", deps...))...)
	r.approve()
	start := r.data()["revision"].(float64)
	self, _ := os.Executable()
	axiom := func(args ...string) (int, string) {
		cmd := exec.Command(self, append([]string{"--micro"}, args...)...)
		cmd.Env = append(os.Environ(), "AXIOM_TEST_AS_CLI=1")
		out, err := cmd.CombinedOutput()
		if e, ok := err.(*exec.ExitError); ok {
			return e.ExitCode(), string(out)
		}
		if err != nil {
			t.Error(err)
		}
		return 0, string(out)
	}
	revision := func() string {
		_, out := axiom("status", "--root", r.root)
		var env struct{ Revision int }
		json.Unmarshal([]byte(out[strings.Index(out, "{"):]), &env)
		return fmt.Sprint(env.Revision)
	}
	// retry on CONFLICT (exit 3: lock busy or revision moved), as agents do
	write := func(args ...string) (int, string) {
		for attempt := 0; attempt < 200; attempt++ {
			code, out := axiom(append(args, "--expect-revision", revision())...)
			if code != exitState || !(strings.Contains(out, "revision is") || strings.Contains(out, "lock")) {
				return code, out
			}
		}
		return -1, "gave up"
	}
	var wg sync.WaitGroup
	winners := make(chan string, 4)
	for i := 0; i < 4; i++ { // four agents race for the same microtask
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if code, _ := write("claim", "MT-001", "--root", r.root, "--owner", fmt.Sprint("racer", i), "--branch", "micro/feature/team/mt-001"); code == 0 {
				winners <- fmt.Sprint("racer", i)
			}
		}(i)
	}
	wg.Wait()
	close(winners)
	if len(winners) != 1 {
		t.Fatalf("contended claim: %d winners", len(winners))
	}
	errs := make(chan string, n)
	for i := 2; i <= n; i++ {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			if code, out := write("claim", id, "--root", r.root, "--owner", "agent-"+id, "--branch", "micro/feature/team/"+strings.ToLower(id)); code != 0 {
				errs <- id + ": " + out
			}
		}(fmt.Sprintf("MT-%03d", i))
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
	// each agent commits on its own branch, then all submit at once with local evidence
	tree := r.git("rev-parse", "HEAD^{tree}")
	for i := 1; i <= n; i++ {
		id := fmt.Sprintf("MT-%03d", i)
		branch := "micro/feature/team/" + strings.ToLower(id)
		r.git("update-ref", "refs/heads/"+branch, r.git("commit-tree", tree, "-p", branch, "-m", id))
		r.evidence(branch+".md", id+" ok\n")
		wg.Add(1)
		go func(id, branch string) {
			defer wg.Done()
			claim := fmt.Sprint(r.task(id)["claim_id"])
			if code, out := write("submit", id, "--root", r.root, "--claim", claim, "--head", branch, "--evidence", id+"-AC01:.axiom/evidence/"+branch+".md:PASS"); code != 0 {
				t.Errorf("%s: %s", id, out)
			}
		}(id, branch)
	}
	wg.Wait()
	got := r.data()
	for _, x := range got["tasks"].([]interface{}) {
		task := x.(map[string]interface{})
		if task["id"] != "MT-099" && (task["status"] != "REVIEW" || len(task["evidence"].([]interface{})) != 1) {
			t.Errorf("%s lost: %v", task["id"], task["status"])
		}
	}
	if got["revision"].(float64) != start+2*n {
		t.Fatalf("revision %v, want %v: a write was lost or duplicated", got["revision"], start+2*n)
	}
	raw, _ := os.ReadFile(r.path(".axiom/events.jsonl"))
	if c, s := strings.Count(string(raw), `"command":"claim"`), strings.Count(string(raw), `"command":"submit"`); c != n || s != n {
		t.Fatalf("%d claim and %d submit events, want %d each", c, s, n)
	}
	if r.git("rev-parse", "main") != main {
		t.Fatal("main changed")
	}
}
