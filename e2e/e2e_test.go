// Package e2e is the AXI-028 acceptance run: the axiom binary installed from
// the distribution (AXIOM_E2E_BIN) drives Macro and Micro on a new project and
// on copies of existing projects (AXIOM_E2E_EXISTING, a list of Git
// repositories separated by the OS path-list separator; only clones are
// touched), with microtasks of one request run concurrently by distinct
// processes. AXI-038 adds skills, retrospectives and runs, also on a project
// made by the released 0.2.2 (AXIOM_E2E_OLD_BIN). Without AXIOM_E2E_BIN the
// tests are skipped.
package e2e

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
)

const (
	exitOK    = 0
	exitState = 3
)

type project struct {
	t    *testing.T
	bin  string
	root string
}

func binary(t *testing.T) string {
	bin := os.Getenv("AXIOM_E2E_BIN")
	if bin == "" {
		t.Skip("AXIOM_E2E_BIN not set")
	}
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("AXIOM_E2E_BIN: %v", err)
	}
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "e2e", "GIT_AUTHOR_EMAIL": "e2e@example.invalid",
		"GIT_COMMITTER_NAME": "e2e", "GIT_COMMITTER_EMAIL": "e2e@example.invalid"} {
		t.Setenv(k, v)
	}
	return bin
}

func (p *project) git(args ...string) string {
	p.t.Helper()
	// process-only settings: a CRLF checkout would change the bytes the baselines hash
	cmd := exec.Command("git", append([]string{"-c", "core.autocrlf=false", "-c", "core.fsmonitor=false", "-C", p.root}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		p.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// run executes the installed binary as a separate process: exit code, stdout+stderr.
func run(bin string, args ...string) (int, string) {
	out, err := exec.Command(bin, args...).CombinedOutput()
	if e, ok := err.(*exec.ExitError); ok {
		return e.ExitCode(), string(out)
	}
	if err != nil {
		return -1, err.Error()
	}
	return 0, string(out)
}

func (p *project) axiom(want int, args ...string) map[string]interface{} {
	p.t.Helper()
	code, out := run(p.bin, args...)
	if code != want {
		p.t.Fatalf("axiom %v: exit %d, want %d\n%s", args, code, want, out)
	}
	return envelope(out)
}

func envelope(out string) map[string]interface{} {
	var env map[string]interface{}
	if i := strings.Index(out, "{"); i >= 0 {
		json.NewDecoder(strings.NewReader(out[i:])).Decode(&env)
	}
	return env
}

func (p *project) revision(micro bool) string {
	p.t.Helper()
	args := []string{"status", "--root", p.root}
	if micro {
		args = append([]string{"--micro"}, args...)
	}
	env := p.axiom(exitOK, args...)
	return fmt.Sprint(int64(env["revision"].(float64)))
}

// write runs a tracker write with the current revision, retrying while another
// process holds the lock or moved the revision first (exit 3), as agents do.
func (p *project) write(micro bool, args ...string) (int, string) {
	prefix := []string{}
	if micro {
		prefix = []string{"--micro"}
	}
	for attempt := 0; attempt < 300; attempt++ {
		code, out := run(p.bin, append(append(prefix, args...), "--root", p.root, "--expect-revision", p.revisionQuiet(micro))...)
		if code != exitState || !(strings.Contains(out, "revision is") || strings.Contains(out, "lock")) {
			return code, out
		}
	}
	return -1, "gave up after 300 conflicts"
}

func (p *project) revisionQuiet(micro bool) string {
	args := []string{"status", "--root", p.root}
	if micro {
		args = append([]string{"--micro"}, args...)
	}
	_, out := run(p.bin, args...)
	if env := envelope(out); env != nil && env["revision"] != nil {
		return fmt.Sprint(int64(env["revision"].(float64)))
	}
	return "0"
}

func (p *project) must(micro bool, args ...string) map[string]interface{} {
	p.t.Helper()
	code, out := p.write(micro, args...)
	if code != exitOK {
		p.t.Fatalf("axiom %v: exit %d\n%s", args, code, out)
	}
	return envelope(out)
}

func (p *project) file(rel string, text string) {
	p.t.Helper()
	path := filepath.Join(p.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

func (p *project) readJSON(rel string) map[string]interface{} {
	p.t.Helper()
	raw, err := os.ReadFile(filepath.Join(p.root, filepath.FromSlash(rel)))
	if err != nil {
		p.t.Fatal(err)
	}
	var d map[string]interface{}
	if err := json.Unmarshal(raw, &d); err != nil {
		p.t.Fatal(err)
	}
	return d
}

func (p *project) writeJSON(rel string, d map[string]interface{}) {
	raw, _ := json.MarshalIndent(d, "", "  ")
	p.file(rel, string(raw)+"\n")
}

func task(id, milestone, spec, mode, block string, deps ...string) map[string]interface{} {
	if deps == nil {
		deps = []string{}
	}
	t := map[string]interface{}{"id": id, "milestone": milestone, "title": id, "priority": "P0", "dependencies": deps,
		"specification": spec + "#" + strings.ToLower(id), "deliverable": id,
		"acceptance_criteria": []interface{}{map[string]interface{}{"id": id + "-AC01", "description": "done"}},
		"execution_mode":      mode, "mode_rationale": "e2e", "review_block": block, "status": "TODO", "attempt": 0, "evidence": []interface{}{}}
	for _, k := range []string{"owner", "claim_id", "branch", "worktree", "base_sha", "head_sha", "integrated_sha", "claimed_at", "updated_at", "review", "blocker"} {
		t[k] = nil
	}
	return t
}

// adopt runs `axiom init` on the project and commits the result.
func (p *project) adopt() {
	p.t.Helper()
	p.axiom(exitOK, "init", "--root", p.root, "--plan", "--integration-branch", "main")
	p.axiom(exitOK, "init", "--root", p.root, "--apply", "--integration-branch", "main", "--adapters", "claude")
	if d := p.readJSON("tasks.json"); d["authorized_people"] != nil { // not in 0.2.2
		p.people(d, "owner")
	}
	p.axiom(exitOK, "validate", "--root", p.root)
	p.git("add", "-A")
	p.git("commit", "-qm", "adopt axiom")
	// AGENTS.md is the project's own file when it existed: its Micro rules are then proposed, never imposed
	for _, name := range []string{"AGENTS.md", ".axiom/proposals/AGENTS.md"} {
		if raw, err := os.ReadFile(filepath.Join(p.root, name)); err == nil && strings.Contains(string(raw), "axiom --micro") {
			return
		}
	}
	p.t.Fatal("neither AGENTS.md nor its proposal carries the Micro rules")
}

// people lists who decides as a person, as the owner does by hand.
func (p *project) people(d map[string]interface{}, names ...interface{}) {
	d["authorized_people"] = names
	p.writeJSON("tasks.json", d)
}

// backlog adds an authorized milestone (owner decision, committed) with a
// STANDARD task and its DEEP gate, both requiring evidence of the given type.
func (p *project) backlog(milestone, evidence string) []string {
	p.t.Helper()
	d := p.readJSON("tasks.json")
	source := d["requirements_source"].(string)
	raw, err := os.ReadFile(filepath.Join(p.root, filepath.FromSlash(source)))
	if err != nil {
		p.t.Fatal(err)
	}
	ids := []string{milestone + "-001", milestone + "-002"}
	spec := string(raw) + fmt.Sprintf("\n<a id=%q></a>\n### %s\nWrite a file.\n\n<a id=%q></a>\n### %s\nValidate the milestone.\n", strings.ToLower(ids[0]), ids[0], strings.ToLower(ids[1]), ids[1])
	p.file(source, spec)
	sum := sha256.Sum256([]byte(spec))
	d["requirements_sha256"] = hex.EncodeToString(sum[:])
	added := []interface{}{task(ids[0], milestone, source, "STANDARD", milestone+"-A"), task(ids[1], milestone, source, "DEEP", milestone+"-GATE", ids[0])}
	for _, x := range added {
		if evidence != "" {
			x.(map[string]interface{})["acceptance_criteria"].([]interface{})[0].(map[string]interface{})["evidence_type"] = evidence
		}
	}
	d["tasks"] = append(d["tasks"].([]interface{}), added...)
	d["milestones"] = append(d["milestones"].([]interface{}), map[string]interface{}{"id": milestone, "task_count": 2})
	d["authorized_milestones"] = append(d["authorized_milestones"].([]interface{}), milestone)
	d["execution_policy"].(map[string]interface{})["gates"].(map[string]interface{})[milestone] = ids[1]
	p.writeJSON("tasks.json", d)
	p.axiom(exitOK, "validate", "--root", p.root)
	p.git("add", "tasks.json", source)
	p.git("commit", "-qm", "owner: authorize "+milestone)
	return ids
}

// macroCycle runs a STANDARD task and its DEEP gate to DONE through review and merge.
func (p *project) macroCycle() {
	p.t.Helper()
	p.cycle(p.backlog("E2E", ""), "")
}

func (p *project) cycle(ids []string, evidence string) {
	p.t.Helper()
	pass := ":PASS"
	if evidence != "" {
		pass += ":" + evidence
	}
	for i, id := range ids {
		branch := "work/" + strings.ToLower(id)
		p.git("checkout", "-qb", branch)
		claim := p.must(false, "claim", id, "--owner", "e2e-agent", "--branch", branch)["data"].(map[string]interface{})["claim_id"].(string)
		p.file(strings.ToLower(id)+".txt", id+"\n")
		p.file("docs/evidence/"+id+".md", id+": file written and checked\n")
		p.git("add", strings.ToLower(id)+".txt", "docs/evidence/"+id+".md")
		p.git("commit", "-qm", id)
		head := p.git("rev-parse", "HEAD")
		p.must(false, "submit", id, "--claim", claim, "--head", head, "--evidence", id+"-AC01:docs/evidence/"+id+".md"+pass)
		if code, _ := p.write(false, "review", id, "--reviewer", "e2e-agent", "--result", "APPROVED", "--summary", "self", "--head", head); code == exitOK {
			p.t.Fatal("owner accepted as reviewer")
		}
		kind := []string{}
		if i == len(ids)-1 {
			kind = []string{"--type", "deep"}
		}
		p.must(false, append([]string{"review", id, "--reviewer", "e2e-reviewer", "--result", "APPROVED", "--summary", "ok", "--head", head}, kind...)...)
		p.git("checkout", "-q", "main") // the tracker state (uncommitted tasks.json) travels with the checkout
		p.git("merge", "-q", "--no-ff", "--no-edit", branch)
		p.must(false, "done", id, "--integrated", p.git("rev-parse", "HEAD"))
		p.git("add", "tasks.json")
		p.git("commit", "-qm", "tracker: "+id+" done")
	}
	for _, id := range ids {
		if t := p.task(id); t["status"] != "DONE" {
			p.t.Fatalf("%s is %v", id, t["status"])
		}
	}
	p.axiom(exitOK, "validate", "--root", p.root)
	p.axiom(exitOK, "doctor", "--root", p.root)
}

func (p *project) task(id string) map[string]interface{} {
	p.t.Helper()
	for _, x := range p.readJSON("tasks.json")["tasks"].([]interface{}) {
		if t := x.(map[string]interface{}); t["id"] == id {
			return t
		}
	}
	p.t.Fatalf("no task %s", id)
	return nil
}

// retrospect concludes the retrospective that the gate of the milestone made due.
func (p *project) retrospect(milestone string) {
	p.t.Helper()
	path := ".axiom/retrospectives/" + milestone + ".json"
	p.git("add", "tasks.json", ".axiom/journal.jsonl", path)
	p.git("commit", "-qm", "draft of the retrospective")
	d := p.readJSON(path)
	d["summary"], d["bottlenecks"] = "Short milestone: nothing to change.", []interface{}{}
	p.writeJSON(path, d)
	p.axiom(exitOK, "retrospective", "check", "--milestone", milestone, "--root", p.root)
	p.must(false, "retrospective", "record", "--milestone", milestone, "--by", "e2e-agent")
	p.git("add", "tasks.json", ".axiom/journal.jsonl", path)
	p.git("commit", "-qm", "retrospective")
}

// microCycle runs one request split in n independent microtasks plus the
// final gate; n agents claim and submit them at the same time from their own
// worktrees, while 3 more processes contend for the first microtask.
func (p *project) microCycle(n int, locked bool) {
	p.t.Helper()
	macro, _ := os.ReadFile(filepath.Join(p.root, "tasks.json"))
	status := p.git("status", "--porcelain") // e.g. the Macro backup tasks.json.bak
	p.axiom(exitOK, "--micro", "new", "--root", p.root)
	d := p.readJSON(".axiom/tasks.json")
	req := "\nE2E-REQ: add one file per agent.\n"
	tasks, ids := []interface{}{}, []string{}
	for i := 1; i <= n; i++ {
		id := fmt.Sprintf("MT-%03d", i)
		ids = append(ids, id)
		tasks = append(tasks, task(id, "MICRO", ".axiom/request.md", "STANDARD", fmt.Sprintf("B%d", i)))
		req += fmt.Sprintf("\n<a id=\"%s\"></a>\nfile %s\n", strings.ToLower(id), id)
	}
	tasks = append(tasks, task("MT-099", "MICRO", ".axiom/request.md", "DEEP", "FINAL", ids...))
	req += "\n<a id=\"mt-099\"></a>\nvalidate the result against the request\n"
	d["tasks"], d["milestones"] = tasks, []interface{}{map[string]interface{}{"id": "MICRO", "task_count": n + 1}}
	pol := d["execution_policy"].(map[string]interface{})
	pol["gates"], pol["max_open_blocks"] = map[string]interface{}{"MICRO": "MT-099"}, n
	p.writeJSON(".axiom/tasks.json", d)
	f, _ := os.OpenFile(filepath.Join(p.root, ".axiom", "request.md"), os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(req)
	f.Close()
	if code, _ := p.write(true, "claim", "MT-001", "--owner", "early"); code == exitOK {
		p.t.Fatal("draft claimed before approval")
	}
	if locked {
		p.must(true, "skills", "lock", "--apply")
	}
	fp := p.axiom(exitOK, "--micro", "validate", "--root", p.root)["data"].(map[string]interface{})["micro"].(map[string]interface{})["fingerprint"].(string)
	p.must(true, "approve", "--by", "owner", "--summary", "plan ok", "--fingerprint", fp[:12])
	start := p.readJSON(".axiom/tasks.json")["revision"].(float64)

	wts := map[string]string{}
	for _, id := range ids {
		branch := "micro/main/" + strings.ToLower(id)
		wts[id] = filepath.Join(p.t.TempDir(), strings.ToLower(id))
		p.git("worktree", "add", "-q", "-b", branch, wts[id], "main")
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	winners, claims := 0, map[string]string{}
	for i := 0; i < 3; i++ { // contenders for MT-001 without a worktree of their own
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if code, _ := p.write(true, "claim", "MT-001", "--owner", fmt.Sprint("contender-", i), "--branch", "micro/main/mt-001"); code == exitOK {
				mu.Lock()
				winners++
				mu.Unlock()
			}
		}(i)
	}
	for _, id := range ids[1:] {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			code, out := p.write(true, "claim", id, "--owner", "agent-"+id, "--worktree", wts[id])
			mu.Lock()
			defer mu.Unlock()
			if code != exitOK {
				p.t.Errorf("claim %s: %s", id, out)
				return
			}
			claims[id] = envelope(out)["data"].(map[string]interface{})["claim_id"].(string)
		}(id)
	}
	wg.Wait()
	if winners != 1 {
		p.t.Fatalf("contended claim: %d winners", winners)
	}
	for _, x := range p.readJSON(".axiom/tasks.json")["tasks"].([]interface{}) {
		if t := x.(map[string]interface{}); t["id"] == "MT-001" {
			claims["MT-001"] = t["claim_id"].(string)
		}
	}
	// every agent commits in its worktree and submits at the same time
	for _, id := range ids {
		wt := &project{p.t, p.bin, wts[id]}
		wt.file(strings.ToLower(id)+".txt", id+"\n")
		wt.git("add", strings.ToLower(id)+".txt")
		wt.git("commit", "-qm", id)
		p.file(".axiom/evidence/"+strings.ToLower(id)+".md", id+" checked\n")
	}
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			if code, out := p.write(true, "submit", id, "--claim", claims[id], "--head", "micro/main/"+strings.ToLower(id), "--evidence", id+"-AC01:.axiom/evidence/"+strings.ToLower(id)+".md:PASS"); code != exitOK {
				p.t.Errorf("submit %s: %s", id, out)
			}
		}(id)
	}
	wg.Wait()
	got := p.readJSON(".axiom/tasks.json")
	if rev := got["revision"].(float64); rev != start+float64(2*n) {
		p.t.Fatalf("revision %v after %d claims and %d submits from %v: a write was lost or duplicated", rev, n, n, start)
	}
	for _, id := range ids {
		p.must(true, "review", id, "--reviewer", "e2e-reviewer", "--result", "APPROVED", "--summary", "ok")
		p.git("merge", "-q", "--no-edit", "micro/main/"+strings.ToLower(id))
	}
	p.must(true, append([]string{"done"}, ids...)...)
	gate := p.must(true, "claim", "MT-099", "--owner", "coordinator")["data"].(map[string]interface{})["claim_id"].(string)
	p.file(".axiom/evidence/gate.md", "every file of the request is present\n")
	p.must(true, "submit", "MT-099", "--claim", gate, "--evidence", "MT-099-AC01:.axiom/evidence/gate.md:PASS")
	p.must(true, "review", "MT-099", "--reviewer", "e2e-deep-reviewer", "--result", "APPROVED", "--summary", "matches the request", "--type", "deep")
	p.must(true, "done", "MT-099")
	if state := p.axiom(exitOK, "--micro", "status", "--root", p.root)["data"].(map[string]interface{})["micro"].(map[string]interface{})["state"]; state != "completed" {
		p.t.Fatalf("Micro work %v", state)
	}
	raw, _ := os.ReadFile(filepath.Join(p.root, ".axiom", "events.jsonl"))
	if c := strings.Count(string(raw), `"command":"claim"`); c != n+1 {
		p.t.Fatalf("%d claim events, want %d", c, n+1)
	}
	if after, _ := os.ReadFile(filepath.Join(p.root, "tasks.json")); string(after) != string(macro) {
		p.t.Fatal("the Micro work changed the Macro tracker")
	}
	if st := p.git("status", "--porcelain"); st != status {
		p.t.Fatalf("Micro work left changes for Git:\n%s", st)
	}
	if macro != nil {
		p.axiom(exitOK, "validate", "--root", p.root)
	}
}

func TestE2ENewProject(t *testing.T) {
	p := &project{t, binary(t), t.TempDir()}
	p.git("init", "-q", "-b", "main")
	p.file("README.md", "new project\n")
	p.git("add", "README.md")
	p.git("commit", "-qm", "base")
	p.adopt()
	p.macroCycle()
	p.retrospect("E2E") // on in new projects: no new plan before it
	p.microCycle(4, false)
}

func TestE2EExistingProjects(t *testing.T) {
	bin := binary(t)
	sources := filepath.SplitList(os.Getenv("AXIOM_E2E_EXISTING"))
	if len(sources) == 0 || sources[0] == "" {
		t.Skip("AXIOM_E2E_EXISTING not set")
	}
	for _, src := range sources {
		t.Run(filepath.Base(src), func(t *testing.T) {
			p := &project{t, bin, filepath.Join(t.TempDir(), "copy")}
			if out, err := exec.Command("git", "-c", "core.autocrlf=false", "clone", "-q", "--no-local", "--branch", "main", src, p.root).CombinedOutput(); err != nil {
				t.Fatalf("clone %s: %v %s", src, err, out)
			}
			before := p.git("rev-parse", "HEAD")
			p.adopt()
			p.macroCycle()
			p.microCycle(3, false)
			if p.git("merge-base", "--is-ancestor", before, "HEAD") != "" {
				t.Fatal("history rewritten")
			}
		})
	}
}
