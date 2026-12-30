package process

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"axiom/internal/domain"
	"axiom/internal/store"
)

func at(min int) string { return fmt.Sprintf("2026-01-01T%02d:%02d:00Z", min/60, min%60) }

// world builds a history revision by revision, in the journal and in tasks.json.
type world struct {
	t     *testing.T
	root  string
	rev   int
	tasks map[string]*domain.Task
	order []string
	lines []string
}

func newWorld(t *testing.T) *world {
	return &world{t: t, root: repo(t), tasks: map[string]*domain.Task{}}
}

// add declares ID; the gate of a milestone has an ID ending in 9.
func (w *world) add(id, milestone, mode string, deps ...string) {
	block := id
	w.tasks[id] = &domain.Task{ID: id, Milestone: milestone, Dependencies: deps, ExecutionMode: &mode, ReviewBlock: &block, Status: "TODO",
		AcceptanceCriteria: []domain.AcceptanceCriterion{{ID: id + "-AC01"}}}
	w.order = append(w.order, id)
}

// step writes one revision that changes a task at a minute.
func (w *world) step(min int, id string, change func(x *domain.Task)) {
	w.rev++
	x, when := w.tasks[id], at(min)
	change(x)
	x.UpdatedAt = &when
	raw, _ := json.Marshal(store.Event{Version: 1, Kind: store.EventWrite, At: when, Revision: w.rev, Changed: []store.TaskState{store.StateOf(x)}})
	w.lines = append(w.lines, string(raw))
}

func (w *world) measure(phase string, from, to, tokens int, ids ...string) {
	for i, mark := range []string{"start", "end"} {
		ev := store.Event{Version: 1, Kind: store.EventMeasure, At: at([]int{from, to}[i]), Revision: w.rev, Mark: mark, Phase: phase, Tasks: ids}
		if mark == "end" && tokens > 0 {
			ev.Tokens = &tokens
		}
		raw, _ := json.Marshal(ev)
		w.lines = append(w.lines, string(raw))
	}
}

func (w *world) claim(min int, id string) {
	w.step(min, id, func(x *domain.Task) {
		when := at(min)
		x.Status, x.ClaimedAt = "IN_PROGRESS", &when
		x.Attempt++
	})
}

func (w *world) submit(min int, id string) {
	w.step(min, id, func(x *domain.Task) {
		head := fmt.Sprint(id, min)
		x.Status, x.HeadSHA, x.Review = "REVIEW", &head, nil
		x.Evidence = []domain.Evidence{{AcceptanceID: id + "-AC01", Result: "PASS", HeadSHA: head}}
	})
}

func (w *world) review(min int, id, result string, findings ...domain.Finding) {
	w.step(min, id, func(x *domain.Task) {
		x.Review = &domain.Review{Reviewer: "rev", Result: result, HeadSHA: *x.HeadSHA, ReviewedAt: at(min), Findings: findings}
		if result != "APPROVED" {
			x.Status = "IN_PROGRESS"
		}
	})
}

func (w *world) done(min int, id string) {
	w.step(min, id, func(x *domain.Task) { x.Status = "DONE" })
}

// save writes tasks.json and the journal without the lines keep refuses.
func (w *world) save(keep func(line int) bool) {
	gates, list := map[string]string{}, []*domain.Task{}
	for _, id := range w.order {
		list = append(list, w.tasks[id])
		if strings.HasSuffix(id, "9") {
			gates[w.tasks[id].Milestone] = id
		}
	}
	policy := map[string]interface{}{"gates": gates, "max_open_blocks": 1, "review_policy": map[string]string{"DEEP": "independent deep"}}
	first, _ := json.Marshal(map[string]interface{}{"revision": 0, "tasks": []string{}, "execution_policy": policy})
	put(w.t, w.root, "tasks.json", string(first))
	git(w.t, w.root, "add", "tasks.json")
	git(w.t, w.root, "commit", "-q", "--allow-empty", "-m", "before the first write")
	raw, _ := json.Marshal(map[string]interface{}{"revision": w.rev, "tasks": list, "execution_policy": policy})
	put(w.t, w.root, "tasks.json", string(raw))
	text := ""
	for i, line := range w.lines {
		if keep == nil || keep(i) {
			text += line + "\n"
		}
	}
	put(w.t, w.root, ".axiom/journal.jsonl", text)
}

// reload takes the lines that the code added to the journal.
func (w *world) reload() {
	raw, _ := os.ReadFile(filepath.Join(w.root, ".axiom", "journal.jsonl"))
	w.lines = strings.Split(strings.TrimSpace(string(raw)), "\n")
}

func metric(t *testing.T, list []Metric, id string) Metric {
	t.Helper()
	m, ok := byID(list)[id]
	if !ok {
		t.Fatal("no metric", id)
	}
	return m
}

func show(m Metric) string {
	v := "null"
	if m.Value != nil {
		v = fmt.Sprint(*m.Value)
	}
	return fmt.Sprintf("%s %d/%d", v, m.Sample, m.Expected)
}

var blocker = domain.Finding{ID: "F1", Severity: "P1", Blocking: true, Category: "correctness", Phase: "implementation"}

// sample: milestone M1 with one rework, then its gate with one blocking finding.
func sample(t *testing.T) *world {
	w := newWorld(t)
	w.add("A-001", "M1", "STANDARD")
	w.add("A-009", "M1", "DEEP", "A-001")
	w.claim(0, "A-001")
	w.measure("implementation", 0, 8, 1000, "A-001")
	w.submit(10, "A-001")
	w.review(15, "A-001", "CHANGES_REQUESTED", blocker, domain.Finding{ID: "F2", Severity: "P3", Category: "docs", Phase: "documentation"})
	w.submit(25, "A-001")
	w.review(27, "A-001", "APPROVED")
	w.done(30, "A-001")
	w.claim(34, "A-009")
	w.submit(40, "A-009")
	w.review(50, "A-009", "CHANGES_REQUESTED", blocker)
	w.submit(52, "A-009")
	w.review(55, "A-009", "APPROVED")
	w.done(56, "A-009")
	return w
}

// AXI-034-AC02, complete history.
func TestMetricsOfACompleteHistory(t *testing.T) {
	w := sample(t)
	w.save(nil)
	m := read(t, w.root).Metrics("M1")
	for id, exp := range map[string]string{
		"time.in_progress":              "840 2/2", // (10+10)+(6+2) minutes over two tasks
		"time.in_review":                "600 2/2", // (5+2)+(10+3)
		"time.integration":              "120 2/2", // 3+1
		"time.blocked":                  "0 2/2",
		"time.start_delay":              "240 1/1",
		"time.elapsed":                  "3360 1/1",
		"time.implementation":           "480 1/2",
		"time.review":                   "null 0/2",
		"tokens.total":                  "1000 1/2",
		"tasks.delayed_by_dependencies": "1 2/2",
		"tasks.reopened":                "0 2/2",
		"rounds.correction":             "2 2/2",
		"findings.blocking":             "2 4/4",
		"findings.gate_only":            "1 2/2",
		"checks.missing":                "0 4/4",
		"levels.tasks":                  "2 2/2",
	} {
		if got := show(metric(t, m, id)); got != exp {
			t.Errorf("%s: %s, want %s", id, got, exp)
		}
	}
	if by := metric(t, m, "findings.blocking").By; by["severity:P1"] != 2 || by["category:correctness"] != 2 || by["phase:implementation"] != 2 || len(by) != 3 {
		t.Error(by)
	}
	if by := metric(t, m, "time.in_progress").By; by["STANDARD"] != 1200 || by["DEEP"] != 480 {
		t.Error(by)
	}
	for _, x := range m { // whatever is not complete says why
		if (x.Reason == "") != x.complete() {
			t.Errorf("%+v", x)
		}
	}
}

// AXI-034-AC02, partial and empty histories: never a zero that was not observed.
func TestMetricsOfPartialAndEmptyHistories(t *testing.T) {
	w := sample(t)
	w.save(func(i int) bool { return i != 4 }) // the rework of A-001 was not observed
	m := read(t, w.root).Metrics("M1")
	for id, exp := range map[string]string{"time.in_progress": "480 1/2", "tasks.reopened": "null 1/2", "rounds.correction": "1 1/2", "findings.blocking": "1 3/4"} {
		if got := show(metric(t, m, id)); got != exp || metric(t, m, id).Reason == "" {
			t.Errorf("%s: %s, want %s", id, got, exp)
		}
	}
	w.save(func(int) bool { return false }) // only the final tasks.json
	m = read(t, w.root).Metrics("M1")
	for _, id := range []string{"time.in_progress", "time.in_review", "time.blocked", "time.implementation", "tasks.blocked", "tasks.reopened", "rounds.correction", "findings.blocking", "tokens.total"} {
		if x := metric(t, m, id); x.Value != nil || x.Reason == "" {
			t.Errorf("%+v", x)
		}
	}
	e := newWorld(t)
	e.add("A-001", "M1", "FAST")
	e.save(nil)
	for _, x := range read(t, e.root).Metrics("M1") {
		if x.ID != "levels.tasks" && (x.Value != nil || x.Reason == "") {
			t.Errorf("empty milestone: %+v", x)
		}
	}
	// changes requested without structured findings: the count is unknown
	n := newWorld(t)
	n.add("A-009", "M1", "DEEP")
	n.claim(0, "A-009")
	n.submit(1, "A-009")
	n.review(2, "A-009", "CHANGES_REQUESTED")
	n.save(nil)
	if got := show(metric(t, read(t, n.root).Metrics("M1"), "findings.blocking")); got != "null 0/1" {
		t.Error(got)
	}
}

func load(t *testing.T, w *world, m string) (string, *ProcessImprovementPlan) {
	t.Helper()
	path := filepath.Join(w.root, filepath.FromSlash(PlanPath(m, false)))
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	return path, p
}

func complete(p *ProcessImprovementPlan) {
	v := 600.0
	p.Summary, p.Rollback = "s", "restore the current configuration if tasks.reopened increases"
	for i := range p.Bottlenecks {
		p.Bottlenecks[i].Cause = "review of A-001"
	}
	p.Changes = []Change{{ID: "C1", Bottlenecks: []string{"B1"}, Current: raw("a"), Proposed: raw("b"), Rationale: "r", Risks: []string{"x"}, Benefit: "b", QualityImpact: "none"}}
	p.Acceptance = []Target{{Metric: "time.in_review", Op: "<=", Value: &v}}
}

// AXI-034-AC01: a complete plan passes; altered metrics, causes on missing data
// and missing parts are refused.
func TestCheckPlan(t *testing.T) {
	w := sample(t)
	w.save(nil)
	if _, _, err := Draft(w.root, "M1", false); err != nil {
		t.Fatal(err)
	}
	check := func(want string, change func(p *ProcessImprovementPlan)) {
		t.Helper()
		path, p := load(t, w, "M1")
		original, _ := os.ReadFile(path)
		defer os.WriteFile(path, original, 0o644)
		complete(p)
		change(p)
		text, _ := json.MarshalIndent(p, "", " ")
		if err := os.WriteFile(path, text, 0o644); err != nil {
			t.Fatal(err)
		}
		_, _, errs, err := Check(w.root, "M1", false)
		if err != nil {
			t.Fatal(err)
		}
		if want == "" && len(errs) > 0 || want != "" && (len(errs) == 0 || !strings.Contains(errs.Error(), want)) {
			t.Errorf("want %q, got %v", want, errs)
		}
	}
	check("", func(p *ProcessImprovementPlan) {})
	check("", func(p *ProcessImprovementPlan) {
		p.Bottlenecks, p.Changes, p.Acceptance, p.Rollback = nil, nil, nil, ""
	})
	for i, change := range []func(p *ProcessImprovementPlan){
		func(p *ProcessImprovementPlan) { *p.Metrics[3].Value = 1 },
		func(p *ProcessImprovementPlan) { v := 0.0; p.Metrics[2].Value = &v }, // missing turned into zero
		func(p *ProcessImprovementPlan) { p.Metrics = p.Metrics[1:] },
		func(p *ProcessImprovementPlan) { p.Coverage.Observed-- },
		func(p *ProcessImprovementPlan) { p.Configuration.Levels["DEEP"]++ },
	} {
		t.Log(i)
		check("retrospective.altered", change)
	}
	check("retrospective.missing_data", func(p *ProcessImprovementPlan) { p.Bottlenecks[0].Metrics = []string{"time.review"} })
	check("retrospective.unknown_metric", func(p *ProcessImprovementPlan) { p.Bottlenecks[0].Metrics = []string{"mood"} })
	check("retrospective.unknown_metric", func(p *ProcessImprovementPlan) { p.Acceptance[0].Metric = "mood" })
	for _, change := range []func(p *ProcessImprovementPlan){
		func(p *ProcessImprovementPlan) { p.Summary = " " },
		func(p *ProcessImprovementPlan) { p.Bottlenecks[0].Cause = "" },
		func(p *ProcessImprovementPlan) { p.Changes[0].Current = nil },
		func(p *ProcessImprovementPlan) { p.Changes[0].Proposed = raw(map[string]string{}) },
		func(p *ProcessImprovementPlan) { p.Changes[0].Rationale = "" },
		func(p *ProcessImprovementPlan) { p.Changes[0].Risks = nil },
		func(p *ProcessImprovementPlan) { p.Changes[0].Benefit = "" },
		func(p *ProcessImprovementPlan) { p.Changes[0].QualityImpact = "" },
		func(p *ProcessImprovementPlan) { p.Changes[0].Bottlenecks = []string{"B99"} },
		func(p *ProcessImprovementPlan) { p.Changes[0].ID = RestoreID },
		func(p *ProcessImprovementPlan) { p.Changes[0].Touches = &[]string{"tests"} },
		func(p *ProcessImprovementPlan) {
			p.Changes[0].Alternatives = []domain.Option{{ID: "keep", Description: "d", Proposed: raw("x")}}
		},
		func(p *ProcessImprovementPlan) {
			p.Changes[0].Alternatives = []domain.Option{{ID: "new", Description: "d", Proposed: raw("x")}}
		},
		func(p *ProcessImprovementPlan) {
			p.Changes[0].Alternatives = []domain.Option{{ID: "a", Description: "d", Proposed: raw("x")}, {ID: "a", Description: "d", Proposed: raw("x")}}
		},
		func(p *ProcessImprovementPlan) {
			p.Changes[0].Alternatives = []domain.Option{{ID: "a", Proposed: raw("x")}}
		},
		func(p *ProcessImprovementPlan) {
			p.Changes[0].Alternatives = []domain.Option{{ID: "a", Description: "d", Proposed: raw("")}}
		},
		func(p *ProcessImprovementPlan) {
			p.Changes[0].Alternatives = []domain.Option{{ID: "a", Description: "d", Proposed: raw(map[string]string{"kind": RecalibrationKind, "to": "FAST"})}}
		},
		func(p *ProcessImprovementPlan) { p.Acceptance = nil },
		func(p *ProcessImprovementPlan) { p.Acceptance[0].Op = "<" },
		func(p *ProcessImprovementPlan) { p.Acceptance[0].Value = nil },
		func(p *ProcessImprovementPlan) { p.Rollback = "" },
	} {
		check("retrospective.incomplete", change)
	}
}

// What a reader sees is what was checked: a key repeated or spelled otherwise,
// which the decoder accepts, is refused (review M7-RETRO F1).
func TestCheckRefusesAmbiguousKeys(t *testing.T) {
	w := sample(t)
	w.save(nil)
	if _, _, err := Draft(w.root, "M1", false); err != nil {
		t.Fatal(err)
	}
	path, p := load(t, w, "M1")
	complete(p)
	p.Changes[0].Current = raw(map[string]string{"DEEP": "x", "Any key": "y"}) // data, not fields
	good, _ := json.MarshalIndent(p, "", " ")
	for from, to := range map[string]string{
		"":                       "",
		`"metrics": [`:           `"metrics": [], "METRICS": [`,
		"\"metrics\": [\n  {":    `"metrics": [], "metrics": [{`,
		`"id": "tasks.reopened"`: `"id": "tasks.reopened", "Value": 0`,
		`"summary":`:             `"Summary":`,
		`"DEEP": "x"`:            `"DEEP": "z", "DEEP": "x"`,
		`"risks":`:               `"ri\u017fks":`, // folded to s by the decoder
	} {
		if !strings.Contains(string(good), from) {
			t.Fatal("no", from)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(good), from, to, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		_, _, errs, err := Check(w.root, "M1", false)
		if from == "" && (err != nil || len(errs) > 0) || from != "" && (!errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "misspelled key")) {
			t.Errorf("%s: %v %v", to, err, errs)
		}
	}
}

// Any milestone id has its own file (F2).
func TestPlanPath(t *testing.T) {
	seen := map[string]bool{}
	for _, id := range []string{"M1", "v1.0", "v1%2E0", "M1.interim", "../x", "a b", "à", "a/b", `a\b`} {
		for _, interim := range []bool{false, true} {
			p := PlanPath(id, interim)
			name := strings.TrimPrefix(p, ".axiom/retrospectives/")
			if seen[p] || strings.ContainsAny(name, `/\ `) || strings.HasPrefix(name, ".") {
				t.Errorf("%q: %s", id, p)
			}
			seen[p] = true
		}
	}
	if !seen[".axiom/retrospectives/M1.json"] || !seen[".axiom/retrospectives/M1.interim.json"] || !seen[".axiom/retrospectives/v1%2E0.json"] {
		t.Error(seen)
	}
}

// Revisions 2-4 and the first claim are lost, and the first write after the gap
// is of another task: nothing of A-009 is a zero (F3, F4).
func TestGapHidesEveryTaskUntilSeenAgain(t *testing.T) {
	w := newWorld(t)
	w.add("A-009", "M1", "DEEP")
	w.add("B-001", "M2", "STANDARD")
	w.claim(0, "A-009")
	w.step(1, "A-009", func(x *domain.Task) { x.Status = "BLOCKED" })
	w.step(5, "A-009", func(x *domain.Task) { x.Status, x.ClaimedAt = "TODO", nil })
	w.claim(6, "A-009")
	w.claim(10, "B-001")
	w.submit(11, "A-009")
	w.review(12, "A-009", "APPROVED")
	w.done(13, "A-009")
	for name, keep := range map[string]func(int) bool{"known": func(i int) bool { return i == 0 || i > 3 }, "never seen": func(i int) bool { return i > 3 }} {
		w.save(keep)
		h := read(t, w.root)
		m := h.Metrics("M1")
		for _, id := range []string{"time.in_progress", "time.blocked", "tasks.blocked", "tasks.reopened", "rounds.correction"} {
			if x := metric(t, m, id); x.Value != nil || x.Reason == "" {
				t.Errorf("%s: %+v", name, x)
			}
		}
		if x := metric(t, m, "time.elapsed"); name == "known" && show(x) != "780 1/1" || name != "known" && x.Value != nil {
			t.Errorf("%s: %+v", name, x)
		}
		// a first claim proves that nothing happened before
		if name == "known" && metric(t, h.Metrics("M2"), "tasks.blocked").Value == nil {
			t.Error("B-001 lost nothing")
		}
	}
	// drafted when the last thing known of A-009 precedes the gap
	w.save(func(i int) bool { return i == 0 || i == 4 })
	h, err := ReadAt(w.root, Point{Revision: 5, Lines: -1})
	if err != nil {
		t.Fatal(err)
	}
	if x := metric(t, h.Metrics("M1"), "tasks.blocked"); x.Value != nil {
		t.Errorf("%+v", x)
	}
}

// F9 and F10: two verdicts in one second are two; one round over two tasks has
// its findings on either of them.
func TestReviewsOfOneRound(t *testing.T) {
	w := newWorld(t)
	w.add("A-001", "M1", "DEEP")
	w.add("A-009", "M1", "DEEP")
	block := "B"
	w.tasks["A-001"].ReviewBlock, w.tasks["A-009"].ReviewBlock = &block, &block
	w.claim(0, "A-001")
	w.claim(0, "A-009")
	w.submit(1, "A-001")
	w.submit(1, "A-009")
	w.review(2, "A-001", "CHANGES_REQUESTED")
	w.review(2, "A-009", "CHANGES_REQUESTED", blocker)
	w.submit(2, "A-009")
	w.review(2, "A-009", "APPROVED")
	w.save(nil)
	m := read(t, w.root).Metrics("M1")
	for id, exp := range map[string]string{"rounds.correction": "1 2/2", "findings.blocking": "1 3/3", "findings.gate_only": "1 2/2"} {
		if got := show(metric(t, m, id)); got != exp {
			t.Errorf("%s: %s, want %s", id, got, exp)
		}
	}
}

// A phase with a start and no end, or the opposite, is not complete.
func TestHalfMeasures(t *testing.T) {
	w := sample(t)
	w.measure("implementation", 9, 10, 50, "A-001")
	w.save(func(i int) bool { return i != len(w.lines)-1 })
	m := read(t, w.root).Metrics("M1")
	for id, exp := range map[string]string{"time.implementation": "null 0/2", "tokens.total": "1000 0/2"} {
		if got := metric(t, m, id); show(got) != exp || got.Reason == "" {
			t.Errorf("%s: %+v, want %s", id, got, exp)
		}
	}
}

// The milestone may have begun before the first claim seen: whether A-009 waited
// for A-001 is then unknown (G4).
func TestDelayWithAnUnknownBeginning(t *testing.T) {
	w := newWorld(t)
	w.add("A-001", "M0", "DEEP")
	w.add("A-002", "M1", "DEEP")
	w.add("A-009", "M1", "DEEP", "A-001")
	w.claim(0, "A-002")
	w.claim(1, "A-001")
	w.step(2, "A-002", func(x *domain.Task) { x.Status, x.ClaimedAt = "TODO", nil })
	w.submit(3, "A-001")
	w.review(4, "A-001", "APPROVED")
	w.done(5, "A-001")
	w.claim(6, "A-009")
	for i, exp := range map[int]string{0: "1 2/2", 6: "null 1/2"} { // what precedes the claim of A-009 is lost
		w.save(func(line int) bool { return line >= i })
		if got := show(metric(t, read(t, w.root).Metrics("M1"), "tasks.delayed_by_dependencies")); got != exp {
			t.Errorf("without %d lines: %s, want %s", i, got, exp)
		}
	}
}

// Partial times are not compared (F5).
func TestPartialTimesAreNotCompared(t *testing.T) {
	five, three := 5.0, 3.0
	c := compare("M1", []Metric{{ID: "time.review", Value: &five, Sample: 1, Expected: 2}, {ID: "time.blocked", Value: &five, Sample: 2, Expected: 2}},
		[]Metric{{ID: "time.review", Value: &three, Sample: 2, Expected: 2}, {ID: "time.blocked", Value: &three, Sample: 2, Expected: 2}})
	if len(c.Faster) != 1 || c.Faster[0].Metric != "time.blocked" {
		t.Fatalf("%+v", c)
	}
}

// A plan is bound to the record of its draft: one computed from a shortened
// journal does not pass once the journal is whole again (review M7-RETRO H1).
func TestPlanIsBoundToItsDraft(t *testing.T) {
	w := sample(t)
	w.save(nil)
	journal := filepath.Join(w.root, ".axiom", "journal.jsonl")
	whole, _ := os.ReadFile(journal)
	lines := strings.SplitAfter(string(whole), "\n")
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(journal, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want string) {
		t.Helper()
		_, _, errs, err := Check(w.root, "M1", false)
		if err != nil {
			t.Fatal(err)
		}
		if want == "" && len(errs) > 0 || want != "" && (len(errs) == 0 || !strings.Contains(errs.Error(), want)) {
			t.Errorf("want %q, got %v", want, errs)
		}
	}
	draft := func() (event string) { // drafts, completes and returns the record
		t.Helper()
		if _, _, err := Draft(w.root, "M1", true); err != nil {
			t.Fatal(err)
		}
		path, p := load(t, w, "M1")
		complete(p)
		text, _ := json.Marshal(p)
		if err := os.WriteFile(path, text, 0o644); err != nil {
			t.Fatal(err)
		}
		now, _ := os.ReadFile(journal)
		all := strings.SplitAfter(string(now), "\n")
		return all[len(all)-2]
	}
	short, rest := strings.Join(lines[:9], ""), strings.Join(lines[9:], "")
	write(short)
	record := draft()
	check("")
	write(string(whole))
	check("retrospective.unrecorded")
	write(string(whole) + record)
	check("retrospective.history_changed")
	write(short + record + rest)
	check("retrospective.history_changed")
	write(string(whole))
	first := draft()
	check("")
	path, _ := load(t, w, "M1")
	old, _ := os.ReadFile(path)
	time.Sleep(1100 * time.Millisecond) // another second, another draft
	draft()
	if now, _ := os.ReadFile(journal); !strings.Contains(string(now), first) {
		t.Error("the record of the first draft is lost")
	}
	if err := os.WriteFile(path, old, 0o644); err != nil {
		t.Fatal(err)
	}
	check("as_of differs") // the last draft is the one that counts
}

// The measured part stays the same when the history goes on, and a plan somebody
// worked on is not lost.
func TestPlanIsStableAndNotOverwritten(t *testing.T) {
	w := sample(t)
	w.add("B-001", "M2", "STANDARD")
	w.save(nil)
	if _, _, err := Draft(w.root, "M1", false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Draft(w.root, "M1", false); err != nil { // untouched: refreshed
		t.Fatal(err)
	}
	path, p := load(t, w, "M1")
	complete(p)
	text, _ := json.Marshal(p)
	if err := os.WriteFile(path, text, 0o644); err != nil {
		t.Fatal(err)
	}
	w.reload()
	w.claim(100, "B-001")
	w.measure("review", 1, 2, 5, "A-001")       // the clock went back before the draft
	w.step(0, "B-001", func(x *domain.Task) {}) // a clock set back
	w.lines = append(w.lines, "not json")
	w.save(nil)
	good, _ := os.ReadFile(filepath.Join(w.root, "tasks.json"))
	for _, text := range []string{"not json", string(good)} { // broken in one commit, fixed in the next
		put(t, w.root, "tasks.json", text)
		git(t, w.root, "commit", "-qam", "x")
	}
	if _, _, errs, err := Check(w.root, "M1", false); err != nil || len(errs) > 0 {
		t.Fatal(err, errs)
	}
	if _, _, err := Draft(w.root, "M1", false); !errors.Is(err, ErrInput) {
		t.Fatal("a completed plan was overwritten", err)
	}
	dir := filepath.Dir(path) // a plan outside the project is not read (F11)
	if err := os.Rename(dir, dir+"-real"); err != nil {
		t.Fatal(err)
	}
	if os.Symlink(dir+"-real", dir) == nil {
		if _, _, _, err := Check(w.root, "M1", false); err == nil {
			t.Error("symlink followed")
		}
		_ = os.Remove(dir)
	}
	if err := os.Rename(dir+"-real", dir); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(path); string(now) != string(text) {
		t.Fatal("changed")
	}
	if _, _, err := Draft(w.root, "M1", true); err != nil {
		t.Fatal(err)
	}
	if p, rel, err := Draft(w.root, "M2", false); err != nil || !p.Interim || rel != ".axiom/retrospectives/M2.interim.json" {
		t.Fatal(rel, err)
	}
	for _, bad := range []string{"../M1", "", "M9", "a/b", "v1.0"} { // no such milestones
		if _, _, err := Draft(w.root, bad, false); !errors.Is(err, ErrInput) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

// AXI-034-AC03: faster but worse proposes the previous policy, and the agent
// cannot drop the proposal; faster alone, or worse data that are missing, do not.
func TestRestoreIsProposedWhenQualityWorsens(t *testing.T) {
	build := func(second func(w *world)) *world {
		w := sample(t) // M1: 14 minutes of work per task, 1 blocking finding at the gate
		w.add("B-001", "M2", "STANDARD", "A-009")
		w.add("B-009", "M2", "DEEP", "B-001")
		second(w)
		w.save(nil)
		return w
	}
	quick := func(w *world, from int, id string) {
		w.claim(from, id)
		w.submit(from+1, id)
		w.review(from+2, id, "APPROVED")
		w.done(from+3, id)
	}
	required := func(w *world) ([]Change, *Comparison) {
		c, err := Compute(w.root, "M2", Now)
		if err != nil {
			t.Fatal(err)
		}
		if c.Comparison.Baseline != "M1" || len(c.Comparison.Faster) == 0 {
			t.Fatalf("%+v", c.Comparison)
		}
		return c.Required, c.Comparison
	}
	if got, _ := required(build(func(w *world) { quick(w, 60, "B-001"); quick(w, 70, "B-009") })); len(got) != 0 {
		t.Fatal("restore without a quality loss", got)
	}
	w := build(func(w *world) { quick(w, 60, "B-001"); quick(w, 70, "B-009") })
	if c, err := Compute(w.root, "M1", Now); err != nil || c.Comparison != nil {
		t.Fatalf("M1 compared with a milestone closed after it: %+v %v", c, err)
	}
	// B-001 waited 4 minutes for M1, before its own milestone began; B-009 waited 7 for B-001
	if got := show(metric(t, read(t, w.root).Metrics("M2"), "time.start_delay")); got != "210 2/2" {
		t.Fatal(got)
	}
	worse := map[string]func(w *world){
		"tasks.reopened": func(w *world) {
			quick(w, 60, "B-001")
			w.step(64, "B-001", func(x *domain.Task) { x.Status, x.Review = "TODO", nil })
			quick(w, 65, "B-001")
			quick(w, 70, "B-009")
		},
		"findings.gate_only": func(w *world) {
			quick(w, 60, "B-001")
			w.claim(70, "B-009")
			w.submit(71, "B-009")
			w.review(72, "B-009", "CHANGES_REQUESTED", blocker, blocker)
			w.submit(73, "B-009")
			w.review(74, "B-009", "APPROVED")
			w.done(75, "B-009")
		},
		"checks.missing": func(w *world) {
			quick(w, 60, "B-001")
			w.step(64, "B-001", func(x *domain.Task) { x.Evidence = nil })
			quick(w, 70, "B-009")
		},
	}
	for id, second := range worse {
		w := build(second)
		got, cmp := required(w)
		if len(got) != 1 || got[0].ID != RestoreID || len(cmp.QualityWorse) != 1 || cmp.QualityWorse[0].Metric != id {
			t.Fatalf("%s: %+v %+v", id, got, cmp)
		}
		var to Config
		if json.Unmarshal(got[0].Proposed, &to) != nil || to.Milestone != "M1" || to.MaxOpenBlocks == nil || *to.MaxOpenBlocks != 1 || to.ReviewPolicy["DEEP"] == "" || to.Levels["STANDARD"] != 1 {
			t.Fatalf("%+v", to)
		}
	}
	w = build(worse["tasks.reopened"])
	if _, _, err := Draft(w.root, "M2", false); err != nil {
		t.Fatal(err)
	}
	path, p := load(t, w, "M2")
	complete(p)
	p.Required = []Change{}
	text, _ := json.Marshal(p)
	if err := os.WriteFile(path, text, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, errs, _ := Check(w.root, "M2", false); !strings.Contains(errs.Error(), "required_changes differs") {
		t.Fatal(errs)
	}
}

// Both kinds of change need a decision (review M7-RUN F6).
func TestProposalsIncludeTheRequiredOnes(t *testing.T) {
	p := ProcessImprovementPlan{Changes: []Change{{ID: "CH-1"}}, Computed: Computed{Required: []Change{{ID: RestoreID}}}}
	if all := p.Proposals(); len(all) != 2 || all[0].ID != "CH-1" || all[1].ID != RestoreID {
		t.Fatal(all)
	}
}

// A lower bound does not show that a criterion holds.
func TestMeasuredLeavesOutPartialData(t *testing.T) {
	two := 2.0
	p := ProcessImprovementPlan{Computed: Computed{Metrics: []Metric{{ID: "a", Value: &two, Sample: 3, Expected: 3}, {ID: "b", Value: &two, Sample: 1, Expected: 3}}}}
	if m := p.Measured(); len(m) != 2 || m[0].Value == nil || m[1].Value != nil {
		t.Fatal(m)
	}
}
