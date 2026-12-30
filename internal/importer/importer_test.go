package importer

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/domain"
	"axiom/internal/skills"
)

// project makes a Git repository holding the fixture's requirements file.
func project(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	spec, err := os.ReadFile(filepath.Join("testdata", "SPEC.md"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "docs", "SPEC.md"), spec)
	return root
}

func write(t *testing.T, path string, raw []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// source returns the fixture, optionally edited, as a file outside the project.
func source(t *testing.T, edit func(m map[string]interface{})) string {
	t.Helper()
	raw := read(t, filepath.Join("testdata", "memento-v2.json"))
	if edit != nil {
		var m map[string]interface{}
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		edit(m)
		raw, _ = json.Marshal(m)
	}
	path := filepath.Join(t.TempDir(), "source.json")
	write(t, path, raw)
	return path
}

func task(m map[string]interface{}, i int) map[string]interface{} {
	return m["tasks"].([]interface{})[i].(map[string]interface{})
}

func TestImportStateDryRunThenApplyPreservesEverything(t *testing.T) {
	root, src := project(t), source(t, nil)
	rep, err := ImportState(root, src, "main", false)
	if err != nil {
		t.Fatalf("dry-run: %v %+v", err, rep)
	}
	if _, err := os.Stat(filepath.Join(root, "tasks.json")); !os.IsNotExist(err) {
		t.Fatal("dry-run wrote tasks.json")
	}
	want := map[string]int{"evidence": 1, "reviews": 1, "previous_attempts": 1, "blockers": 1, "claims": 2, "done": 1}
	for k, v := range want {
		if rep.Preserved[k] != v {
			t.Fatalf("preserved[%s] = %d, want %d (%v)", k, rep.Preserved[k], v, rep.Preserved)
		}
	}
	if strings.Join(rep.Tasks, ",") != "SYN-001,SYN-002,SYN-003,SYN-003B,SYN-004" || rep.Revision != 42 || rep.Applied {
		t.Fatalf("report: %+v", rep)
	}

	rep, err = ImportState(root, src, "main", true)
	if err != nil || !rep.Applied {
		t.Fatalf("apply: %v %+v", err, rep)
	}
	var in, out map[string]interface{}
	_ = json.Unmarshal(read(t, src), &in)
	_ = json.Unmarshal(read(t, filepath.Join(root, "tasks.json")), &out)
	in["execution_policy"].(map[string]interface{})["integration_branch"] = "main"
	diffs := []string{}
	compare("", canon(in), canon(out), &diffs)
	if len(diffs) > 0 {
		t.Fatalf("not preserved: %v", diffs)
	}
	written, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if errs := domain.Validate(written, root); len(errs) > 0 {
		t.Fatalf("written state invalid: %v", errs)
	}
	history := written.TaskByID()["SYN-001"].PreviousAttempts
	if written.Revision != 42 || len(history) != 1 || history[0].Review.Result != "CHANGES_REQUESTED" {
		t.Fatalf("revision or history lost: rev %d, %+v", written.Revision, history)
	}
}

func TestImportStateNeverOverwrites(t *testing.T) {
	root, src := project(t), source(t, nil)
	existing := []byte("{\"ours\": true}\n")
	write(t, filepath.Join(root, "tasks.json"), existing)
	for _, apply := range []bool{false, true} {
		rep, err := ImportState(root, src, "main", apply)
		if !errors.Is(err, ErrConflict) || rep == nil || len(rep.Collisions) != 1 {
			t.Fatalf("apply=%v: want conflict, got %v %+v", apply, err, rep)
		}
	}
	if !bytes.Equal(existing, read(t, filepath.Join(root, "tasks.json"))) {
		t.Fatal("existing tasks.json changed")
	}
}

func TestImportStateRefusesLossAndAmbiguity(t *testing.T) {
	cases := []struct {
		name, branch, want string
		edit               func(m map[string]interface{})
	}{
		{"unknown nested field", "main", "/tasks/0/evidence/0/integrated_sha", func(m map[string]interface{}) {
			task(m, 0)["evidence"].([]interface{})[0].(map[string]interface{})["integrated_sha"] = "x"
		}},
		{"unknown top-level field", "main", "/extra", func(m map[string]interface{}) { m["extra"] = 1 }},
		{"no integration branch", "", "pass --integration-branch", nil},
		{"contradicting branch", "dev", "contradicts the source", func(m map[string]interface{}) {
			m["execution_policy"].(map[string]interface{})["integration_branch"] = "main"
		}},
		{"schema version 1", "main", "only 2 is supported", func(m map[string]interface{}) { m["schema_version"] = 1 }},
		{"legacy DONE record", "main", "legacy.record_rejected", func(m map[string]interface{}) {
			delete(task(m, 0), "execution_mode")
		}},
		{"dangling dependency", "main", "dependency.unknown", func(m map[string]interface{}) {
			task(m, 4)["dependencies"] = []string{"SYN-999"}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := project(t)
			rep, err := ImportState(root, source(t, c.edit), c.branch, true)
			if !errors.Is(err, ErrInput) {
				t.Fatalf("want input error, got %v", err)
			}
			msg := err.Error()
			if rep != nil {
				for _, e := range rep.Errors {
					msg += " " + e.Code
				}
			}
			if !strings.Contains(msg, c.want) {
				t.Fatalf("error %q does not name %q", msg, c.want)
			}
			if _, err := os.Stat(filepath.Join(root, "tasks.json")); !os.IsNotExist(err) {
				t.Fatal("tasks.json written despite the error")
			}
		})
	}
}

// migrated returns a project already holding the fixture state (revision 42).
func migrated(t *testing.T) string {
	t.Helper()
	root := project(t)
	if _, err := ImportState(root, source(t, nil), "main", true); err != nil {
		t.Fatal(err)
	}
	return root
}

// plan writes a plan of SYN-005 and SYN-006 (new milestone M2, gate SYN-006)
// and extends the requirements file with their anchors.
func plan(t *testing.T, root string, edit func(p map[string]interface{})) string {
	t.Helper()
	specPath := filepath.Join(root, "docs", "SPEC.md")
	spec := string(read(t, specPath)) + "<a id=\"syn-005\"></a>\n### SYN-005\n\n<a id=\"syn-006\"></a>\n### SYN-006\n\n"
	write(t, specPath, []byte(spec))
	sum := sha256.Sum256([]byte(spec))
	def := func(id, deps, mode, block string) map[string]interface{} {
		return map[string]interface{}{"id": id, "milestone": "M2", "title": id, "priority": "P1", "dependencies": strings.Fields(deps),
			"specification": "docs/SPEC.md#" + strings.ToLower(id), "deliverable": "d",
			"acceptance_criteria": []map[string]string{{"id": id + "-AC01", "description": "works"}},
			"execution_mode":      mode, "mode_rationale": "why", "review_block": block}
	}
	p := map[string]interface{}{"format": "axiom-plan", "version": 1, "requirements_sha256": hex.EncodeToString(sum[:]),
		"milestones": []map[string]string{{"id": "M2", "gate": "SYN-006"}},
		"tasks":      []interface{}{def("SYN-005", "SYN-004", "STANDARD", "B2"), def("SYN-006", "SYN-005", "DEEP", "G2")}}
	if edit != nil {
		edit(p)
	}
	raw, _ := json.Marshal(p)
	path := filepath.Join(t.TempDir(), "plan.json")
	write(t, path, raw)
	return path
}

func TestImportPlanAddsTodoTasksOnly(t *testing.T) {
	root := migrated(t)
	before := read(t, filepath.Join(root, "tasks.json"))
	src := plan(t, root, func(p map[string]interface{}) {
		first := p["tasks"].([]interface{})[0].(map[string]interface{})
		first["category"], first["risk"] = "docs", "low"
	})
	rep, err := ImportPlan(root, src, false, nil)
	if err != nil || rep.Revision != 43 || rep.Applied {
		t.Fatalf("dry-run: %v %+v", err, rep)
	}
	if !bytes.Equal(before, read(t, filepath.Join(root, "tasks.json"))) {
		t.Fatal("dry-run wrote tasks.json")
	}
	stale := 41
	if _, err := ImportPlan(root, src, true, &stale); err == nil || !strings.Contains(err.Error(), "revision is 42") {
		t.Fatalf("stale revision accepted: %v", err)
	}
	rev := 42
	rep, err = ImportPlan(root, src, true, &rev)
	if err != nil || !rep.Applied || rep.Revision != 43 {
		t.Fatalf("apply: %v %+v", err, rep)
	}
	after, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if task := after.TaskByID()["SYN-005"]; task.Class() != "docs/low" {
		t.Errorf("class lost: %q", task.Class())
	}
	if errs := domain.Validate(after, root); len(errs) > 0 {
		t.Fatalf("invalid after plan: %v", errs)
	}
	old, _ := domain.Decode(before)
	for _, was := range old.Tasks { // existing tasks untouched
		now := after.TaskByID()[was.ID]
		if !bytes.Equal(mustJSON(was), mustJSON(now)) {
			t.Fatalf("%s changed by the plan", was.ID)
		}
	}
	for _, id := range []string{"SYN-005", "SYN-006"} {
		nt := after.TaskByID()[id]
		if nt == nil || nt.Status != "TODO" || nt.ClaimID != nil || nt.Attempt != 0 || len(nt.Evidence) != 0 {
			t.Fatalf("%s not a fresh TODO: %+v", id, nt)
		}
	}
	if after.Milestones[1].ID != "M2" || after.Milestones[1].TaskCount != 2 || after.ExecutionPolicy.Gates["M2"] != "SYN-006" {
		t.Fatalf("milestone/gate not added: %+v %v", after.Milestones, after.ExecutionPolicy.Gates)
	}
	if !bytes.Equal(before, read(t, filepath.Join(root, "tasks.json.bak"))) {
		t.Fatal("backup of the previous state missing")
	}
	// importing the same plan again collides and writes nothing
	again := read(t, filepath.Join(root, "tasks.json"))
	rev = 43
	rep, err = ImportPlan(root, src, true, &rev)
	if !errors.Is(err, ErrConflict) || strings.Join(rep.Collisions, ",") != "SYN-005,SYN-006,milestone M2,gate M2" {
		t.Fatalf("want collisions, got %v %+v", err, rep)
	}
	if !bytes.Equal(again, read(t, filepath.Join(root, "tasks.json"))) {
		t.Fatal("colliding plan wrote tasks.json")
	}
}

func TestImportPlanRefusals(t *testing.T) {
	cases := []struct {
		name, want string
		kind       error
		edit       func(p map[string]interface{})
	}{
		{"existing id", "SYN-004", ErrConflict, func(p map[string]interface{}) {
			p["tasks"].([]interface{})[0].(map[string]interface{})["id"] = "SYN-004"
		}},
		{"state in a plan", `unknown field "status"`, ErrInput, func(p map[string]interface{}) {
			p["tasks"].([]interface{})[0].(map[string]interface{})["status"] = "DONE"
		}},
		{"wrong baseline", "baseline.sha256_mismatch", ErrInput, func(p map[string]interface{}) { p["requirements_sha256"] = strings.Repeat("0", 64) }},
		{"unknown dependency", "dependency.unknown", ErrInput, func(p map[string]interface{}) {
			p["tasks"].([]interface{})[0].(map[string]interface{})["dependencies"] = []string{"SYN-999"}
		}},
		{"missing anchor", "spec.anchor_missing", ErrInput, func(p map[string]interface{}) {
			p["tasks"].([]interface{})[0].(map[string]interface{})["id"] = "SYN-007"
		}},
		{"duplicate id", "twice", ErrInput, func(p map[string]interface{}) {
			p["tasks"].([]interface{})[1].(map[string]interface{})["id"] = "SYN-005"
		}},
		{"other format", "expected \"axiom-plan\" version 1", ErrInput, func(p map[string]interface{}) { p["version"] = 2 }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := migrated(t)
			before := read(t, filepath.Join(root, "tasks.json"))
			rev := 42
			rep, err := ImportPlan(root, plan(t, root, c.edit), true, &rev)
			if !errors.Is(err, c.kind) {
				t.Fatalf("want %v, got %v", c.kind, err)
			}
			msg := err.Error()
			if rep != nil {
				for _, e := range rep.Errors {
					msg += " " + e.Code
				}
			}
			if !strings.Contains(msg, c.want) {
				t.Fatalf("error %q does not name %q", msg, c.want)
			}
			if !bytes.Equal(before, read(t, filepath.Join(root, "tasks.json"))) {
				t.Fatal("tasks.json changed despite the refusal")
			}
		})
	}
}

// rawSource writes the fixture with one string replaced at the byte level.
func rawSource(t *testing.T, old, new string) string {
	t.Helper()
	raw := bytes.Replace(read(t, filepath.Join("testdata", "memento-v2.json")), []byte(old), []byte(new), 1)
	path := filepath.Join(t.TempDir(), "source.json")
	write(t, path, raw)
	return path
}

func TestImportStateRefusesTextTheDecoderWouldAlter(t *testing.T) {
	for name, title := range map[string]string{
		"invalid UTF-8": "Task \xff", "lone high surrogate": `Task \ud800`, "lone low surrogate": `Task \udc00 x`,
		"high surrogate then other escape": `Task \ud800\u0041`,
	} {
		t.Run(name, func(t *testing.T) {
			root := project(t)
			if _, err := ImportState(root, rawSource(t, `"Task SYN-001"`, `"`+title+`"`), "main", true); !errors.Is(err, ErrInput) {
				t.Fatalf("want input error, got %v", err)
			}
			if _, err := os.Stat(filepath.Join(root, "tasks.json")); !os.IsNotExist(err) {
				t.Fatal("tasks.json written")
			}
		})
	}
	root := project(t)
	src := source(t, nil)
	write(t, src, append(read(t, src), ']'))
	if _, err := ImportState(root, src, "main", true); !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "trailing data") {
		t.Fatalf("trailing data accepted: %v", err)
	}
	for name, title := range map[string]string{"surrogate pair": `\ud83d\ude00 ok`, "escaped backslash": `C:\\ud800 is text`, "U+FFFD itself": "\ufffd \\ufffd"} {
		t.Run(name, func(t *testing.T) {
			root := project(t)
			if _, err := ImportState(root, rawSource(t, `"Task SYN-001"`, `"`+title+`"`), "main", true); err != nil {
				t.Fatalf("valid text refused: %v", err)
			}
		})
	}
}

func TestImportPlanMilestoneRules(t *testing.T) {
	setTask := func(k string, v interface{}) func(p map[string]interface{}) {
		return func(p map[string]interface{}) { p["tasks"].([]interface{})[0].(map[string]interface{})[k] = v }
	}
	for name, c := range map[string]struct {
		edit func(p map[string]interface{})
		want string
	}{
		"undeclared milestone": {setTask("milestone", "ZZ"), `milestone "ZZ"`},
		"empty milestone":      {setTask("milestone", ""), `milestone ""`},
		"milestone without id": {func(p map[string]interface{}) { p["milestones"] = []map[string]string{{"id": ""}} }, "without id"},
	} {
		t.Run(name, func(t *testing.T) {
			root := migrated(t)
			rev := 42
			if _, err := ImportPlan(root, plan(t, root, c.edit), true, &rev); !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want input error naming %q, got %v", c.want, err)
			}
		})
	}

	// closed milestone: its gate is DONE
	done := &domain.Tracker{Milestones: []domain.Milestone{{ID: "M1"}}, ExecutionPolicy: domain.ExecutionPolicy{Gates: map[string]string{"M1": "X-009"}},
		Tasks: []*domain.Task{{ID: "X-009", Milestone: "M1", Status: "DONE"}}}
	if _, err := planChecks(done, &Plan{Tasks: []PlanTask{{ID: "X-010", Milestone: "M1"}}}); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("task added to a closed milestone: %v", err)
	}

	// report: current revision (CAS base), authorized milestones, baseline move; stale CAS refused in dry-run too
	root := migrated(t)
	src := plan(t, root, setTask("milestone", "M1"))
	rep, err := ImportPlan(root, src, false, nil)
	if err != nil || rep.Current != 42 || rep.Revision != 43 || strings.Join(rep.InAuthorized, ",") != "SYN-005" ||
		rep.Baseline == nil || rep.Baseline.Before == rep.Baseline.After {
		t.Fatalf("report: %v %+v", err, rep)
	}
	stale := 41
	if _, err := ImportPlan(root, src, false, &stale); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale --expect-revision accepted in dry-run: %v", err)
	}
}

// AXI-032: under a lock new work can always be added, also when nothing was
// pinned; an existing task whose skills changed stops the import.
func TestImportPlanUnderSkillLock(t *testing.T) {
	root := migrated(t)
	path := filepath.Join(root, "tasks.json")
	lock := func(change func(l *domain.SkillLock)) {
		tr, err := domain.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		l, errs := skills.PlanLock(root, tr, nil, nil)
		if len(errs) > 0 {
			t.Fatal(errs)
		}
		change(l)
		l.Approval = &domain.SkillApproval{By: "owner", At: "2026-01-01T00:00:00Z", Fingerprint: l.Fingerprint()}
		tr.ExecutionPolicy.Skills = l
		raw, _ := json.MarshalIndent(tr, "", "  ")
		write(t, path, raw)
	}
	src := plan(t, root, nil)
	lock(func(l *domain.SkillLock) {
		p := l.Skills["implement-generic"]
		p.Version = "0.0.1"
		l.Skills["implement-generic"] = p
	})
	rep, err := ImportPlan(root, src, false, nil)
	if !errors.Is(err, ErrInput) || rep == nil || !strings.Contains(rep.Errors.Error(), "lock.skill_changed") {
		t.Fatalf("%v %+v", err, rep)
	}
	lock(func(l *domain.SkillLock) { // as after an upgrade of Axiom between two milestones
		l.Skills, l.Tasks, l.Workflow.Version = map[string]domain.SkillPin{}, nil, "0"
	})
	tr, _ := domain.Load(path)
	if _, err := ImportPlan(root, src, true, &tr.Revision); err != nil {
		t.Fatal(err)
	}
	if tr, _ = domain.Load(path); !contains(skills.Unbound(tr), "SYN-005") {
		t.Fatal(skills.Unbound(tr))
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
