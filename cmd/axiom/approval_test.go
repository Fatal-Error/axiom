package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cliErr is cli with what went to stderr too.
func cliErr(t *testing.T, args ...string) (int, string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr := os.Stderr
	os.Stderr = w
	code, out := cli(t, args...)
	os.Stderr = stderr
	w.Close()
	text, _ := io.ReadAll(r)
	return code, string(out) + string(text)
}

func (r *microRepo) want(want int, text string, args ...string) {
	r.t.Helper()
	if code, out := cliErr(r.t, args...); code != want || !strings.Contains(out, text) {
		r.t.Fatalf("axiom %v: exit %d, want %d with %q\n%s", args, code, want, text, out)
	}
}

// work are the writes that need an approved plan, with arguments that would do.
func (r *microRepo) work() [][]string {
	id, evidence := "MT-001", ".axiom/evidence/x.txt"
	claim := fmt.Sprint(r.task(id)["claim_id"])
	head := r.git("rev-parse", "HEAD")
	cmds := [][]string{{"claim", id, "--owner", "dev"}, {"submit", id, "--claim", claim, "--evidence", id + "-AC01:" + evidence + ":PASS"},
		{"review", id, "--reviewer", "rev", "--result", "APPROVED", "--summary", "x", "--head", head}, {"done", id, "--integrated", head},
		{"reopen", id, "--reason", "x"}}
	for i, c := range cmds {
		cmds[i] = append([]string{"--micro", c[0], "--root", r.root, "--expect-revision", r.rev()}, c[1:]...)
	}
	return cmds
}

func (r *microRepo) approval() map[string]interface{} {
	a, _ := r.data()["approval"].(map[string]interface{})
	return a
}

func (r *microRepo) setApproval(a interface{}) {
	d := r.data()
	delete(d, "approval")
	if a != nil {
		d["approval"] = a
	}
	r.save(d)
}

func (r *microRepo) approveAs(who string) (int, string) {
	return cliErr(r.t, "--micro", "approve", "--root", r.root, "--expect-revision", r.rev(), "--by", who, "--summary", "x", "--fingerprint", r.fingerprint()[:12])
}

// noList makes the project one of before 0.3.0.
func (r *microRepo) noList() {
	var d map[string]interface{}
	raw, _ := os.ReadFile(r.path("tasks.json"))
	if err := json.Unmarshal(raw, &d); err != nil {
		r.t.Fatal(err)
	}
	delete(d, "authorized_people")
	raw, _ = json.MarshalIndent(d, "", "  ")
	mustWrite(r.t, r.path("tasks.json"), raw)
}

func (r *microRepo) commitBacklog() {
	r.git("add", "-A", "tasks.json")
	r.git("commit", "-qm", "owner: backlog")
}

func (r *microRepo) editRequest() {
	f, _ := os.OpenFile(r.path(".axiom/request.md"), os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString("more\n")
	f.Close()
}

// start brings MT-001 to a state, with the plan approved.
func (r *microRepo) start(state string) {
	r.micro(0, "new")
	r.twoStepPlan()
	r.approve()
	r.evidence("x.txt", "ok")
	if state == "TODO" {
		return
	}
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	switch state {
	case "BLOCKED":
		r.micro(0, "block", "MT-001", "--claim", fmt.Sprint(r.task("MT-001")["claim_id"]), "--reason", "x", "--unblock", "y")
	case "REVIEW", "DONE":
		r.submit(0, "MT-001", ".axiom/evidence/x.txt")
	}
	if state == "DONE" {
		head := r.git("rev-parse", "HEAD")
		r.micro(0, "review", "MT-001", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x", "--head", head)
		r.micro(0, "done", "MT-001", "--integrated", head)
	}
}

// M7-GATE J1 (docs/evidence/M7-FOLLOWUPS/approval-table.md): next to a list of
// people an approval counts only with the record of who gave it.
func TestMicroApprovalWithoutItsRecordIsWorthNothing(t *testing.T) {
	forms := map[string]func(map[string]interface{}) interface{}{
		"made by 0.2.2":       func(a map[string]interface{}) interface{} { return nil },
		"of another plan":     func(a map[string]interface{}) interface{} { a["fingerprint"] = strings.Repeat("0", 64); return a },
		"without a name":      func(a map[string]interface{}) interface{} { a["by"] = " "; return a },
		"without a time":      func(a map[string]interface{}) interface{} { a["at"] = ""; return a },
		"of another identity": func(a map[string]interface{}) interface{} { a["identity"] = "verified"; return a },
		"without identity":    func(a map[string]interface{}) interface{} { delete(a, "identity"); return a },
	}
	states := []string{"TODO", "IN_PROGRESS", "REVIEW", "BLOCKED", "DONE"}
	n := 0
	for form, change := range forms {
		for _, changed := range []bool{false, true} {
			state := states[n%len(states)] // every form changed and not, every state at least twice
			n++
			t.Run(fmt.Sprintf("%s/%s/changed=%v", form, state, changed), func(t *testing.T) {
				r := newMicroRepo(t)
				r.start(state)
				if a := r.approval(); a["by"] != "user" || a["identity"] != "declared" || a["at"] == "" || a["fingerprint"] != r.data()["requirements_sha256"] {
					t.Fatalf("record: %v", a)
				}
				r.want(0, `"approved": true`, "--micro", "validate", "--root", r.root)
				r.setApproval(change(r.approval()))
				if changed {
					r.editRequest()
				}
				before := r.data()
				for _, c := range r.work() {
					r.want(1, "approval.missing", c...)
				}
				if fmt.Sprint(r.data()) != fmt.Sprint(before) {
					t.Fatal("a refused write changed the state")
				}
				r.want(1, `"approved": false`, "--micro", "validate", "--root", r.root)
				done := map[bool]int{true: 1}[state == "DONE"]
				r.want(0, fmt.Sprintf(`"state": "draft %d/2 DONE"`, done), "--micro", "status", "--root", r.root)
				r.want(0, fmt.Sprintf(`"state": "draft %d/2 DONE"`, done), "status", "--root", r.root)
				r.want(0, `"items": []`, "--micro", "ready", "--root", r.root)
				r.want(0, "WARN: Micro: the approval", "--micro", "ready", "--root", r.root)
				r.want(0, "WARN: Micro: the approval", "--micro", "brief", "--root", r.root, "MT-001")
				r.want(0, `"implement-generic"`, "--micro", "skills", "resolve", "--task", "MT-001", "--role", "implement", "--root", r.root)

				claim := fmt.Sprint(r.task("MT-001")["claim_id"])
				switch state {
				case "IN_PROGRESS":
					r.micro(0, "release", "MT-001", "--claim", claim, "--reason", "x")
				case "REVIEW":
					r.micro(0, "block", "MT-001", "--claim", claim, "--reason", "x", "--unblock", "y")
					fallthrough
				case "BLOCKED":
					r.micro(0, "unblock", "MT-001", "--reason", "x")
				}
				for _, c := range r.work() {
					r.want(1, "approval.missing", c...) // giving back approved nothing
				}
				if code, out := r.approveAs("mallory"); code != exitReviewGate {
					t.Fatalf("mallory: %d %s", code, out)
				}
				if n%2 == 0 && state != "DONE" { // the skill lock changes the plan and approves nothing
					r.want(0, `"needs_approval": true`, "--micro", "skills", "lock", "--root", r.root, "--stack", "go", "--apply", "--expect-revision", r.rev())
					r.want(1, "approval.missing", r.work()[0]...)
				}
				r.approve()
				r.micro(0, "validate")
				if state == "DONE" {
					r.micro(0, "reopen", "MT-001", "--reason", "x")
				}
				r.micro(0, "claim", "MT-001", "--owner", "dev")
			})
		}
	}
}

// Without a list everything is as in 0.2.2: no record, and none is asked for.
func TestMicroApprovalWithoutAList(t *testing.T) {
	r := newMicroRepo(t)
	r.noList()
	r.commitBacklog()
	r.start("TODO")
	if _, there := r.data()["approval"]; there {
		t.Fatal("a record without a list: 0.2.2 could not read the plan")
	}
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	r.micro(0, "release", "MT-001", "--claim", fmt.Sprint(r.task("MT-001")["claim_id"]), "--reason", "x")
	r.setApproval(map[string]interface{}{"by": "", "at": "", "fingerprint": "x"}) // left from when there was a list
	r.want(0, `"approved": true`, "--micro", "validate", "--root", r.root)
	r.micro(0, "claim", "MT-001", "--owner", "dev")
	r.micro(0, "release", "MT-001", "--claim", fmt.Sprint(r.task("MT-001")["claim_id"]), "--reason", "x")
	if code, out := r.approveAs("anybody"); code != 0 || r.approval() != nil {
		t.Fatalf("%d %s %v", code, out, r.approval())
	}

	// a list that appears asks for one new approval
	var d map[string]interface{}
	raw, _ := os.ReadFile(r.path("tasks.json"))
	_ = json.Unmarshal(raw, &d)
	d["authorized_people"] = []string{"ada"}
	raw, _ = json.MarshalIndent(d, "", "  ")
	mustWrite(t, r.path("tasks.json"), raw)
	r.want(1, "approval.missing", r.work()[0]...)
	if code, out := r.approveAs("ada"); code != 0 {
		t.Fatal(out)
	}
	r.micro(0, "claim", "MT-001", "--owner", "dev")

	d["approval"] = r.approval()
	raw, _ = json.MarshalIndent(d, "", "  ")
	mustWrite(t, r.path("tasks.json"), raw)
	r.want(1, "approval.invalid", "validate", "--root", r.root) // it belongs to a Micro plan
}

// M7-GATE J3 and the unreadable lists of the table.
func TestMicroApproverIsInEveryListThatCounts(t *testing.T) {
	list := func(names string) string {
		return `{"execution_policy": {}, "authorized_people": ` + names + `}`
	}
	conflict := "<<<<<<< HEAD\n" + list(`["ada"]`)
	const here, there = "tasks.json", "tasks.json committed on main"
	for _, c := range []struct{ name, file, committed, by, refused string }{
		{"both", list(`["ada"]`), list(`["bob", "Ada"]`), "ada", ""},
		{"only checked out", list(`["ada", "bob"]`), list(`["ada"]`), "bob", there},
		{"only committed", list(`["ada"]`), list(`["ada", "bob"]`), "bob", "bob is not in authorized_people of " + here},
		{"nobody in both", list(`["ada"]`), list(`["bob"]`), "bob", here},
		{"empty list committed", list(`["ada"]`), list(`[]`), "ada", there},
		{"empty list checked out", list(`[]`), list(`["ada"]`), "ada", here},
		{"no list committed", list(`["ada"]`), `{"execution_policy": {}}`, "ada", ""},
		{"no list committed, alias", list(`["ada"]`), `{"execution_policy": {}}`, "bob", here},
		{"no list checked out", `{"execution_policy": {}}`, list(`["ada"]`), "ada", ""},
		{"no list checked out, alias", `{"execution_policy": {}}`, list(`["ada"]`), "bob", there},
		{"missing", "", list(`["ada"]`), "bob", there},
		{"damaged, the committed one speaks", conflict, list(`["ada"]`), "ada", ""},
		{"damaged, alias", conflict, list(`["ada"]`), "bob", there},
		{"damaged in both", conflict, conflict, "ada", "cannot be read: repair"},
		{"damaged, no list committed", conflict, `{"execution_policy": {}}`, "ada", "cannot be read: repair"},
		{"damaged when committed", list(`["ada"]`), conflict, "ada", there + " cannot be read"},
		{"byte order mark", "\ufeff" + list(`["ada"]`), "x", "ada", "cannot be read"},
		{"a string", list(`"ada"`), "x", "ada", "cannot be read"},
		{"null", list(`null`), "x", "ada", "cannot be read"},
		{"another field of the wrong type", `{"revision": "2", "execution_policy": {}, "authorized_people": ["ada"]}`, "x", "ada", "cannot be read"},
		{"of something else", `[{"task": "buy milk"}]`, "not JSON", "anybody", ""},
		{"named in a text", `{"execution_policy": {}, "project": "\"authorized_people\": [\"ada\"]"}`, "x", "anybody", ""},
		{"works here says the committed one", "", `{"state_owner": "ada", "execution_policy": {}, "authorized_people": ["ada"]}`, "ada", "is the coordinator"},
		{"works here in spite of the list", `{"state_owner": "ada", "execution_policy": {}, "authorized_people": ["ada"]}`, "x", "ada", "is the coordinator"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newMicroRepo(t)
			mustWrite(t, r.path("tasks.json"), []byte(c.committed))
			r.commitBacklog()
			mustWrite(t, r.path("tasks.json"), []byte(c.file))
			if c.file == "" {
				os.Remove(r.path("tasks.json"))
			}
			r.micro(0, "new")
			r.twoStepPlan()
			code, out := r.approveAs(c.by)
			if c.refused != "" {
				if code != exitReviewGate || !strings.Contains(out, c.refused) {
					t.Fatalf("exit %d, want a refusal with %q: %s", code, c.refused, out)
				}
				// nor does an approval made elsewhere open the work
				d := r.data()
				d["authorized_milestones"], d["requirements_sha256"] = []string{"MICRO"}, r.fingerprint()
				r.save(d)
				if strings.Contains(c.refused, "coordinator") {
					return
				}
				r.want(1, "approval.missing", r.work()[0]...)
				return
			}
			if code != 0 {
				t.Fatalf("exit %d: %s", code, out)
			}
			if signed := r.approval() != nil; signed == (c.by == "anybody") {
				t.Fatalf("record %v for %s", r.approval(), c.by)
			}
			r.micro(0, "claim", "MT-001", "--owner", "dev")
		})
	}
}

// The list does not depend on the branch checked out (case 8 of the table).
func TestMicroApprovalFollowsTheWorkBranch(t *testing.T) {
	r := newMicroRepo(t)
	r.noList()
	r.commitBacklog()
	r.git("branch", "before-the-list")
	raw, _ := os.ReadFile(r.path("tasks.json"))
	mustWrite(t, r.path("tasks.json"), []byte(strings.Replace(string(raw), "{", `{"authorized_people": ["ada"],`, 1)))
	r.commitBacklog()
	r.micro(0, "new")
	r.twoStepPlan()
	if code, out := r.approveAs("ada"); code != 0 {
		t.Fatal(out)
	}
	r.setApproval(nil)
	r.git("checkout", "-q", "before-the-list")
	r.want(1, "tasks.json committed on main", r.work()[0]...)
	if code, out := r.approveAs("bob"); code != exitReviewGate {
		t.Fatalf("%d %s", code, out)
	}
}

// M7-GATE J5: from inside the project, with a relative and an absolute root, and
// not taking the backlog at the top of the repository for the project's own.
func TestMicroInAProjectOfASubdirectory(t *testing.T) {
	r := newMicroRepo(t)
	top := r.root
	raw, _ := os.ReadFile(r.path("tasks.json"))
	mustWrite(t, r.path("app/tasks.json"), []byte(strings.Replace(string(raw), `"user"`, `"ada"`, 1)))
	r.git("add", "app")
	r.git("commit", "-qm", "project in app/")
	r.root = filepath.Join(top, "app")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(top, link); err != nil {
		link = top // not allowed on this system
	}
	os.Remove(r.path("tasks.json")) // only the committed one is left
	for _, c := range []struct{ dir, root string }{{r.root, "."}, {top, "app"}, {top, r.root}, {top, filepath.Join(link, "app")}} {
		t.Chdir(c.dir)
		again := []string{}
		if _, err := os.Stat(r.path(".axiom/tasks.json")); err == nil {
			again = []string{"--cancel", "again", "--expect-revision", r.rev()}
		}
		r.want(0, "", append([]string{"--micro", "new", "--root", c.root}, again...)...)
		r.twoStepPlan()
		approve := func(who string) []string {
			return []string{"--micro", "approve", "--root", c.root, "--expect-revision", r.rev(), "--by", who, "--summary", "x", "--fingerprint", r.fingerprint()[:12]}
		}
		r.want(exitReviewGate, "tasks.json committed on main", approve("user")...)
		r.want(0, "", approve("ada")...)
		r.want(0, "", "--micro", "claim", "MT-001", "--root", c.root, "--owner", "dev", "--expect-revision", r.rev())
		r.want(0, "", "--micro", "release", "MT-001", "--root", c.root, "--claim", fmt.Sprint(r.task("MT-001")["claim_id"]), "--reason", "x", "--expect-revision", r.rev())
	}
	r.git("worktree", "add", "-q", "--detach", filepath.Join(top, "wt"))
	r.want(exitGit, "worktrees are not writers", "--micro", "new", "--root", filepath.Join(top, "wt", "app"))
}

// M7-GATE J4: the refusal says how to give the tasks back.
func TestMicroInvalidEditSaysHowToGoOn(t *testing.T) {
	r := newMicroRepo(t)
	r.start("IN_PROGRESS")
	claim := fmt.Sprint(r.task("MT-001")["claim_id"])
	good := r.data()
	d := r.data()
	d["milestones"].([]interface{})[0].(map[string]interface{})["task_count"] = 3
	r.save(d)
	const hint = "undo the last edit of the plan, give back MT-001, then edit again"
	r.want(1, hint, "--micro", "release", "MT-001", "--root", r.root, "--claim", claim, "--reason", "x", "--expect-revision", r.rev())
	if _, out := r.approveAs("user"); !strings.Contains(out, hint) {
		t.Fatal(out)
	}
	r.save(good)
	r.editRequest()
	if code, out := cliErr(t, r.work()[0]...); code != 1 || strings.Contains(out, "undo the last edit") {
		t.Fatalf("a changed plan needs an approval, not an undo: %d %s", code, out)
	}
	r.micro(0, "release", "MT-001", "--claim", claim, "--reason", "x")
	d = r.data()
	d["milestones"].([]interface{})[0].(map[string]interface{})["task_count"] = 3
	r.save(d)
	if _, out := r.approveAs("user"); strings.Contains(out, "undo the last edit") {
		t.Fatalf("nothing to give back: %s", out)
	}
}
