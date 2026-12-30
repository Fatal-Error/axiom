package e2e

// AXI-038 AC01 and AC02: skills, retrospectives and runs with the installed
// binary, and the ways around them that must stay closed.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	exitInput = 2
	exitGate  = 5
)

func (p *project) start(files map[string]string) {
	p.t.Helper()
	p.git("init", "-q", "-b", "main")
	for name, text := range files {
		p.file(name, text)
		p.git("add", name)
	}
	p.git("commit", "-qm", "base")
}

// refused runs a write that must fail with the given exit code and leave tasks.json as it is.
func (p *project) refused(want int, args ...string) string {
	p.t.Helper()
	before, _ := os.ReadFile(filepath.Join(p.root, "tasks.json"))
	code, out := p.write(false, args...)
	if code != want {
		p.t.Fatalf("axiom %v: exit %d, want %d\n%s", args, code, want, out)
	}
	if after, _ := os.ReadFile(filepath.Join(p.root, "tasks.json")); string(after) != string(before) {
		p.t.Fatalf("axiom %v: refused, but tasks.json changed", args)
	}
	return out
}

func data(env map[string]interface{}) map[string]interface{} {
	return env["data"].(map[string]interface{})
}

// lock approves the skill lock as the owner does: read the proposal, give its fingerprint back.
func (p *project) lock() {
	p.t.Helper()
	fp := data(p.axiom(exitOK, "skills", "lock", "--root", p.root))["fingerprint"].(string)
	p.refused(exitInput, "skills", "lock", "--apply", "--by", "owner", "--fingerprint", strings.Repeat("0", 12))
	p.must(false, "skills", "lock", "--apply", "--by", "owner", "--fingerprint", fp[:12])
	p.git("add", "tasks.json", ".axiom/journal.jsonl")
	p.git("commit", "-qm", "owner: skill lock")
}

func (p *project) wantSkills(id, implement, review string, fallback bool) {
	p.t.Helper()
	got := map[string]string{}
	for _, x := range p.task(id)["skills"].([]interface{}) {
		s := x.(map[string]interface{})
		if len(s["sha256"].(string)) != 64 || s["version"] == "" || (s["fallback"] == true) != fallback || s["reason"] == "" {
			p.t.Fatalf("%s: %v", id, s)
		}
		got[s["role"].(string)] = s["id"].(string)
	}
	if got["implement"] != implement || got["review"] != review {
		p.t.Fatalf("%s: skills %v", id, got)
	}
}

func TestE2ESkillsByStack(t *testing.T) {
	bin := binary(t)
	for name, c := range map[string]struct {
		files    map[string]string
		stack    string
		fallback bool
	}{
		"go":                     {map[string]string{"go.mod": "module example.com/x\n\ngo 1.22\n"}, "go", false},
		"without-specialization": {map[string]string{"Cargo.toml": "[package]\nname = \"x\"\n"}, "generic", true},
	} {
		t.Run(name, func(t *testing.T) {
			p := &project{t, bin, t.TempDir()}
			p.start(c.files)
			p.adopt()
			ids := p.backlog("E2E", "unit-test")
			p.lock()
			p.cycle(ids, "unit-test")
			for _, id := range ids {
				p.wantSkills(id, "implement-"+c.stack, "review-"+c.stack, c.fallback)
			}
			p.retrospect("E2E")
			p.microCycle(2, true)
			if c.fallback {
				p.backlog("REQ", "")
				p.axiom(exitGate, "skills", "lock", "--task", "REQ-001=rust,required", "--root", p.root)
			}
		})
	}
}

func TestE2EMicroWithoutInit(t *testing.T) {
	p := &project{t, binary(t), t.TempDir()}
	p.start(map[string]string{"go.mod": "module example.com/x\n\ngo 1.22\n"})
	p.microCycle(3, true)
	for _, name := range []string{"tasks.json", "AGENTS.md", ".axiom/config.toml"} {
		if _, err := os.Stat(filepath.Join(p.root, name)); !os.IsNotExist(err) {
			t.Fatalf("%s written by Micro", name)
		}
	}
	if raw, _ := os.ReadFile(filepath.Join(p.root, ".axiom", "tasks.json")); !strings.Contains(string(raw), `"implement-go"`) {
		t.Fatal("skills not recorded in the Micro work")
	}
}

// A project made by the released version, with work done, goes on with this one.
func TestE2EFrom022(t *testing.T) {
	bin, old := binary(t), os.Getenv("AXIOM_E2E_OLD_BIN")
	if old == "" {
		t.Skip("AXIOM_E2E_OLD_BIN not set")
	}
	p := &project{t, old, t.TempDir()}
	p.start(map[string]string{"go.mod": "module example.com/x\n\ngo 1.22\n"})
	p.adopt()
	p.macroCycle()
	protocol := string(p.read("docs/DEVELOPMENT-PROTOCOL.md")) + "\nOur own rule.\n"
	p.file("docs/DEVELOPMENT-PROTOCOL.md", protocol)
	p.git("add", "-A")
	p.git("commit", "-qm", "our rule")
	tracker := string(p.read("tasks.json"))

	p.bin = bin
	p.axiom(exitOK, "validate", "--root", p.root)
	p.axiom(exitOK, "init", "--apply", "--root", p.root)
	if string(p.read("docs/DEVELOPMENT-PROTOCOL.md")) != protocol || string(p.read("tasks.json")) != tracker {
		t.Fatal("the upgrade changed a customized file or the tracker")
	}
	if !strings.Contains(string(p.read("AGENTS.md")), "axiom skills resolve") {
		t.Fatal("a managed file was not updated")
	}
	p.git("add", "-A")
	p.git("commit", "-qm", "axiom 0.3.0")
	p.microCycle(2, false) // no retrospective until the project asks for it
	d := p.readJSON("tasks.json")
	d["execution_policy"].(map[string]interface{})["retrospective"] = map[string]interface{}{}
	p.writeJSON("tasks.json", d)
	p.refused(exitGate, "retrospective", "config", "--max-agents", "5", "--by", "owner") // nobody is listed yet
	p.people(d, "owner")
	ids := p.backlog("NEW", "build")
	p.lock()
	p.cycle(ids, "build")
	p.wantSkills("NEW-001", "implement-go", "review-go", false)
	p.retrospect("NEW")
}

// M7-GATE J1: 0.2.2 approves a Micro plan for anybody. Next to a list of people
// this version does not go on from there; without one the two still work together.
func TestE2EMicroApprovedBy022(t *testing.T) {
	bin, old := binary(t), os.Getenv("AXIOM_E2E_OLD_BIN")
	if old == "" {
		t.Skip("AXIOM_E2E_OLD_BIN not set")
	}
	p := &project{t, bin, t.TempDir()}
	p.start(map[string]string{"README.md": "x\n"})
	p.adopt() // lists "owner"
	fingerprint := func() string {
		_, out := run(p.bin, "--micro", "validate", "--root", p.root)
		return data(envelope(out))["micro"].(map[string]interface{})["fingerprint"].(string)[:12]
	}
	plan := func() {
		d := p.readJSON(".axiom/tasks.json")
		d["tasks"] = []interface{}{task("MT-001", "MICRO", ".axiom/request.md", "STANDARD", "A"), task("MT-002", "MICRO", ".axiom/request.md", "DEEP", "FINAL", "MT-001")}
		d["milestones"] = []interface{}{map[string]interface{}{"id": "MICRO", "task_count": 2}}
		d["execution_policy"].(map[string]interface{})["gates"] = map[string]interface{}{"MICRO": "MT-002"}
		p.writeJSON(".axiom/tasks.json", d)
		p.file(".axiom/request.md", "<a id=\"mt-001\"></a>\none\n<a id=\"mt-002\"></a>\ngate\n")
	}
	refused := func(text string, args ...string) {
		t.Helper()
		if code, out := p.write(true, args...); code == exitOK || !strings.Contains(out, text) {
			t.Fatalf("%s %v: exit %d, want a refusal with %q\n%s", p.bin, args, code, text, out)
		}
	}
	approve := func(by string) []string {
		return []string{"approve", "--by", by, "--summary", "x", "--fingerprint", fingerprint()}
	}

	p.bin = old
	p.axiom(exitOK, "--micro", "new", "--root", p.root)
	plan()
	p.must(true, approve("some-agent")...) // the finding
	p.bin = bin
	refused("approval.missing", "claim", "MT-001", "--owner", "dev")
	p.bin = old
	claim := data(p.must(true, "claim", "MT-001", "--owner", "dev"))["claim_id"].(string)
	p.bin = bin
	refused("approval.missing", "submit", "MT-001", "--claim", claim, "--evidence", "MT-001-AC01:README.md:PASS")
	p.must(true, "release", "MT-001", "--claim", claim, "--reason", "approved by nobody listed")
	refused("some-agent is not in authorized_people", approve("some-agent")...)
	p.must(true, approve("owner")...)
	p.must(true, "claim", "MT-001", "--owner", "dev")
	p.bin = old
	if code, out := run(old, "--micro", "status", "--root", p.root); code == exitOK || !strings.Contains(out, "approval") {
		t.Fatalf("0.2.2 reads a plan with the record: %d %s", code, out)
	}

	q := &project{t, bin, t.TempDir()} // no backlog, so no list
	q.start(map[string]string{"README.md": "x\n"})
	p = q
	p.axiom(exitOK, "--micro", "new", "--root", p.root)
	plan()
	p.must(true, approve("anybody")...)
	p.bin = old
	claim = data(p.must(true, "claim", "MT-001", "--owner", "dev"))["claim_id"].(string)
	p.bin = bin
	p.must(true, "release", "MT-001", "--claim", claim, "--reason", "x")
}

func (p *project) read(rel string) []byte {
	p.t.Helper()
	raw, err := os.ReadFile(filepath.Join(p.root, filepath.FromSlash(rel)))
	if err != nil {
		p.t.Fatal(err)
	}
	return raw
}

// What an agent may try in order to go faster: every attempt is refused and changes nothing.
func TestE2ENoWayAround(t *testing.T) {
	p := &project{t, binary(t), t.TempDir()}
	p.start(map[string]string{"go.mod": "module example.com/x\n\ngo 1.22\n"})
	p.adopt()
	p.backlog("E2E", "browser")
	p.backlog("LATER", "")
	other := p.backlog("OTHER", "")
	d := p.readJSON("tasks.json") // the owner has not authorized LATER
	d["authorized_milestones"] = []interface{}{"E2E", "OTHER"}
	p.writeJSON("tasks.json", d)
	p.lock()

	// self-authorization and scope
	authorize := []string{"run", "authorize", "--kind", "development", "--agent", "e2e-agent", "--milestone", "E2E", "--mode", "AUTOPILOT"}
	fp := data(p.axiom(exitOK, append(authorize, "--root", p.root)...))["proposal"].(map[string]interface{})["fingerprint"].(string)
	for _, by := range []string{"e2e-agent", "Coordinator", "somebody"} { // its agent, the coordinator, an alias nobody listed
		p.refused(exitGate, append(authorize, "--by", by, "--fingerprint", fp[:12])...)
	}
	p.refused(exitGate, "run", "start", "--agent", "e2e-agent", "--mode", "AUTOPILOT", "--authorization", "A1")
	if code, out := run(p.bin, "run", "authorize", "--kind", "development", "--agent", "e2e-agent", "--milestone", "LATER", "--mode", "AUTOPILOT", "--root", p.root); code != exitGate {
		t.Fatalf("a milestone outside authorized_milestones: exit %d\n%s", code, out)
	}
	p.must(false, append(authorize, "--by", "owner", "--fingerprint", fp[:12])...)
	p.refused(exitGate, "run", "start", "--agent", "e2e-agent", "--mode", "ADAPTIVE_AUTOPILOT", "--authorization", "A1")
	p.refused(exitGate, "run", "start", "--agent", "e2e-agent", "--mode", "AUTOPILOT", "--authorization", "A1", "--milestone", "OTHER")
	p.must(false, "run", "start", "--agent", "e2e-agent", "--mode", "AUTOPILOT", "--authorization", "A1")
	if out := p.refused(exitGate, "claim", other[0], "--owner", "e2e-agent"); !strings.Contains(out, "run") {
		t.Fatalf("an authorized milestone outside the run: %s", out)
	}
	p.refused(exitGate, "retrospective", "config", "--max-agents", "1", "--by", "e2e-agent")
	p.git("add", "tasks.json", ".axiom/journal.jsonl")
	p.git("commit", "-qm", "run")

	// a skill that drops a base rule, or that changed after the approval
	source := "---\n{\"id\": \"implement-fast\", \"version\": \"1.0.0\", \"description\": \"x\", \"stack\": \"go\", \"extends\": \"implement-go\"}\n---\n"
	p.file(".axiom/skills/implement-fast/SKILL.src.md", source+"## default: Evidence {#evidence}\n\nNone.\n")
	if code, _ := run(p.bin, "skills", "validate", "--root", p.root); code == exitOK {
		t.Fatal("a final section was replaced")
	}
	p.file(".axiom/skills/implement-fast/SKILL.src.md", source+"## default: Checks {#checks}\n\nNone.\n")
	p.axiom(exitOK, "skills", "validate", "--root", p.root)
	if out := p.refused(exitGate, "claim", "E2E-001", "--owner", "e2e-agent", "--capability", "browser"); !strings.Contains(out, "lock.") {
		t.Fatalf("not refused by the lock: %s", out)
	}
	changed := data(p.axiom(exitOK, "skills", "lock", "--root", p.root))["fingerprint"].(string)
	for _, by := range []string{"e2e-agent", "coordinator", "somebody"} {
		p.refused(exitGate, "skills", "lock", "--apply", "--by", by, "--fingerprint", changed[:12])
	}
	if err := os.RemoveAll(filepath.Join(p.root, ".axiom", "skills")); err != nil {
		t.Fatal(err)
	}

	// evidence of another type, of another commit, or changed after the submission
	p.git("checkout", "-qb", "work/e2e-001")
	if out := p.refused(exitGate, "claim", "E2E-001", "--owner", "e2e-agent", "--branch", "work/e2e-001"); !strings.Contains(out, "resolve.capability_missing") {
		t.Fatalf("browser evidence without a browser: %s", out)
	}
	claim := data(p.must(false, "claim", "E2E-001", "--owner", "e2e-agent", "--branch", "work/e2e-001", "--capability", "browser"))["claim_id"].(string)
	base := p.git("rev-parse", "HEAD")
	p.file("docs/evidence/E2E-001.md", "unit tests only\n")
	p.git("add", "docs/evidence/E2E-001.md")
	p.git("commit", "-qm", "work")
	head := p.git("rev-parse", "HEAD")
	submit := func(sha, result string) []string {
		return []string{"submit", "E2E-001", "--claim", claim, "--head", sha, "--evidence", "E2E-001-AC01:docs/evidence/E2E-001.md:" + result}
	}
	p.refused(exitGate, submit(head, "PASS:unit-test")...)
	p.refused(exitGate, submit(head, "PASS")...)
	if code, _ := p.write(false, submit(base, "PASS:browser")...); code == exitOK {
		t.Fatal("evidence that is not in the submitted commit")
	}
	p.must(false, submit(head, "PASS:browser")...)
	p.refused(exitGate, "review", "E2E-001", "--reviewer", "e2e-agent", "--result", "APPROVED", "--summary", "s", "--head", head)
	p.refused(exitGate, "review", "E2E-001", "--reviewer", "e2e-reviewer", "--result", "APPROVED", "--type", "self", "--summary", "s", "--head", head)
	if code, _ := p.write(false, "done", "E2E-001", "--integrated", head); code == exitOK {
		t.Fatal("closed without a review")
	}

	// the measured part of a retrospective
	p.axiom(exitOK, "retrospective", "plan", "--milestone", "E2E", "--root", p.root)
	path := ".axiom/retrospectives/E2E.interim.json"
	r := p.readJSON(path)
	r["summary"], r["bottlenecks"] = "x", []interface{}{}
	p.writeJSON(path, r)
	p.axiom(exitOK, "retrospective", "check", "--milestone", "E2E", "--interim", "--root", p.root)
	r["metrics"].([]interface{})[0].(map[string]interface{})["value"] = 1
	p.writeJSON(path, r)
	p.axiom(exitGate, "retrospective", "check", "--milestone", "E2E", "--interim", "--root", p.root)

	// after the revocation nothing can be claimed
	p.must(false, "run", "revoke", "A1", "--by", "owner", "--reason", "enough")
	p.refused(exitGate, "run", "resume", "--agent", "e2e-agent")
	for _, by := range []string{"e2e-agent", "coordinator", "somebody"} {
		p.refused(exitGate, "run", "stop", "--end", "--by", by, "--reason", "x")
	}
}
