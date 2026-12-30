package lifecycle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/domain"
	"axiom/internal/process"
)

const lower = `{"kind": "review_recalibration", "category": "docs", "risk": "low", "from": "DEEP", "to": "STANDARD", "tasks": ["AXI-002", "AXI-003"]}`

// proposed is a project whose first milestone was closed with a retrospective
// that proposes the given changes (CH-1, CH-2...), recorded by the coordinator.
func proposed(t *testing.T, changes ...string) string {
	t.Helper()
	return proposedWith(t, func(p map[string]interface{}) {}, changes...)
}

func proposedWith(t *testing.T, fn func(p map[string]interface{}), changes ...string) string {
	t.Helper()
	root := retroRepo(t, true)
	edit(t, root, func(tr *domain.Tracker) {
		for _, task := range tr.Tasks[1:] {
			task.ExecutionMode, task.Category, task.Risk = strPtr("DEEP"), "docs", "low"
		}
	})
	commitAll(t, root, "classes")
	closeGate(t, root)
	if _, _, err := process.Draft(root, "M0", false); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, filepath.FromSlash(process.PlanPath("M0", false)))
	raw, _ := os.ReadFile(path)
	var p map[string]interface{}
	_ = json.Unmarshal(raw, &p)
	p["summary"], p["rollback"] = "reviews found nothing", "go back if findings.gate_only grows"
	p["bottlenecks"] = []interface{}{map[string]interface{}{"id": "B1", "metrics": []string{"tasks.reopened"}, "evidence": "e", "cause": "c"}}
	p["acceptance"] = []interface{}{map[string]interface{}{"metric": "tasks.reopened", "op": "<=", "value": 0}}
	list := []interface{}{}
	for i, c := range changes {
		list = append(list, map[string]interface{}{"id": "CH-" + string(rune('1'+i)), "bottlenecks": []string{"B1"}, "current": map[string]string{"docs/low": "DEEP"},
			"proposed": json.RawMessage(c), "rationale": "r", "risks": []string{"r"}, "benefit": "b", "quality_impact": "q"})
	}
	p["changes"] = list
	fn(p)
	raw, _ = json.Marshal(p)
	writeFile(t, root, process.PlanPath("M0", false), string(raw))
	if _, err := RecordRetrospective(root, "M0", "coordinator", false, rev(t, root)); err != nil {
		t.Fatal(err)
	}
	return root
}

func levels(t *testing.T, root string) string {
	t.Helper()
	out := []string{}
	for _, task := range mustLoad(t, root).Tasks {
		out = append(out, *task.ExecutionMode)
	}
	return strings.Join(out, " ")
}

func pick(t *testing.T, root, change string, c Choice, by string) error {
	t.Helper()
	_, err := Choose(root, "M0", change, c, by, "because", rev(t, root))
	return err
}

func option1(id string) Choice { return Choice{Option: id} }

// autopilot opens a run on both milestones; process may be nil.
func autopilot(t *testing.T, root string, process *domain.Authorization) {
	t.Helper()
	r := domain.Run{Mode: domain.ModeAutopilot, Development: grant(t, root, dev("M0", "M1"))}
	if process != nil {
		r.Mode, r.Process = domain.ModeAdaptive, grant(t, root, *process)
	}
	if err := start(t, root, r); err != nil {
		t.Fatal(err)
	}
}

func convene(t *testing.T, root string) []string {
	t.Helper()
	tr, err := ConveneTeam(root, "M0", "coordinator", rev(t, root))
	if err != nil {
		t.Fatal(err)
	}
	return tr.ExecutionPolicy.Retrospective.Recorded[0].Team.Seats
}

// ballot casts one vote per agent, and returns the first error.
func ballot(t *testing.T, root, change string, seats []string, options ...string) error {
	t.Helper()
	for i, o := range options {
		if _, err := CastVote(root, "M0", change, seats[i], o, "best for "+o, rev(t, root)); err != nil {
			return err
		}
	}
	return nil
}

func last(t *testing.T, root string) *domain.Decision {
	t.Helper()
	d := mustLoad(t, root).Process.Decisions
	return d[len(d)-1]
}

// alternatives gives CH-1 two more options.
func alternatives(p map[string]interface{}) {
	p["changes"].([]interface{})[0].(map[string]interface{})["alternatives"] = []interface{}{
		map[string]interface{}{"id": "one", "description": "only AXI-002", "proposed": json.RawMessage(strings.Replace(lower, `, "AXI-003"`, "", 1))},
		map[string]interface{}{"id": "brief", "description": "shorter briefs", "proposed": "shorter briefs", "touches": []string{}},
		map[string]interface{}{"id": "skip", "description": "fewer checks", "proposed": "fewer checks", "touches": []string{"checks"}},
		map[string]interface{}{"id": "vague", "description": "something", "proposed": "something"}}
}

// AXI-036-AC01, AC03, AC05: the team of a run votes, the record says who and
// why, and the change can be taken back.
func TestTeamVotes(t *testing.T) {
	root := proposedWith(t, alternatives, lower)
	_, err := ConveneTeam(root, "M0", "coordinator", rev(t, root))
	wantText(t, err, KindGate, "a person chooses")
	autopilot(t, root, nil)
	wantText(t, ballot(t, root, "CH-1", []string{"x"}, "keep"), KindState, "no team is convened")
	edit(t, root, func(tr *domain.Tracker) { // whatever was authorized, a person chooses here
		tr.Process.Runs[0].Mode = domain.ModeSupervised
		tr.Process.Authorizations[0].Modes = domain.RunModes
		tr.Process.Authorizations[0].Fingerprint = tr.Process.Authorizations[0].Digest()
	})
	_, err = ConveneTeam(root, "M0", "coordinator", rev(t, root))
	wantText(t, err, KindGate, "a person chooses")
	edit(t, root, func(tr *domain.Tracker) { tr.Process.Runs[0].Mode = domain.ModeAutopilot })
	defer func() { // nobody waits for the team where a person chooses
		edit(t, root, func(tr *domain.Tracker) {
			tr.Process.Runs[0].Mode = domain.ModeSupervised
			tr.ExecutionPolicy.Retrospective.Recorded[0].Changes[0].ID = "CH-0"
			if due := domain.DecisionsDue(tr); len(due) != 1 || len(due[0].Waiting) != 0 {
				t.Errorf("%+v", due)
			}
			tr.Process.Runs[0].Mode = domain.ModeAutopilot
		})
	}()
	_, err = ConveneTeam(root, "M0", "somebody", rev(t, root))
	wantText(t, err, KindGate, "belongs to")
	seats := convene(t, root)
	if len(seats) != 3 || seats[0] == seats[1] || !strings.HasPrefix(seats[2], "M0-") {
		t.Fatal(seats)
	}
	_, err = ConveneTeam(root, "M0", "coordinator", rev(t, root))
	wantText(t, err, KindState, "already convened")
	wantText(t, ballot(t, root, "CH-1", []string{"coordinator"}, "keep"), KindGate, "not an agent of the team")
	for option, text := range map[string]string{"skip": "only a person changes checks", "vague": "does not say what it touches"} {
		wantText(t, ballot(t, root, "CH-1", seats, option), KindGate, text)
	}
	wantText(t, ballot(t, root, "CH-1", seats, "new"), KindInput, "has no option")
	wantKind(t, ballot(t, root, "CH-9", seats, "keep"), KindInput, "unknown change")
	_, err = CastVote(root, "M0", "CH-1", seats[0], "keep", " ", rev(t, root))
	wantKind(t, err, KindInput, "no reason")
	if err := ballot(t, root, "CH-1", seats, "one", "brief"); err != nil {
		t.Fatal(err)
	}
	wantText(t, ballot(t, root, "CH-1", seats, "keep"), KindState, "already voted")
	if due := domain.DecisionsDue(mustLoad(t, root)); len(due) != 1 || strings.Join(due[0].Waiting, "") != seats[2] || strings.Join(due[0].Options, " ") != "keep proposed one brief skip vague" {
		t.Fatalf("%+v", due)
	}
	_, err = Claim(root, "AXI-002", "coordinator", "", "", rev(t, root))
	wantText(t, err, KindGate, "proposes CH-1, which has no decision yet")
	if err := ballot(t, root, "CH-1", seats[2:], "one"); err != nil {
		t.Fatal(err)
	}
	d, tr := last(t, root), mustLoad(t, root)
	if levels(t, root) != "DEEP STANDARD DEEP DEEP" || tr.Process.PolicyVersion != 2 || len(domain.DecisionsDue(tr)) != 0 || len(tr.ExecutionPolicy.Retrospective.Recorded[0].Team.Votes) != 0 {
		t.Fatal(levels(t, root))
	}
	if d.By != "team" || d.Option != "one" || d.Run != "R1" || d.Authorization != "A1" || d.Rule != "plurality" || len(d.Votes) != 3 || d.Votes[1].Reason != "best for brief" || !strings.Contains(string(d.Before), "DEEP") ||
		!strings.Contains(string(d.After), "AXI-002") || len(d.Metrics) != 1 || *d.Metrics[0].Value != 0 || d.PolicyVersion != 2 {
		t.Fatalf("%+v", d)
	}
	wantText(t, ballot(t, root, "CH-1", seats, "keep"), KindState, "already applied")
	wantText(t, pick(t, root, "CH-1", option1("keep"), "owner"), KindState, "already applied")
	if _, err := RollbackChange(root, "C1", "coordinator", "findings grew", rev(t, root)); err != nil { // to the stricter level: the agent may
		t.Fatal(err)
	}
	if r := last(t, root).Rollback; levels(t, root) != "DEEP DEEP DEEP DEEP" || r.Person || r.PolicyVersion != 3 {
		t.Fatalf("%+v", r)
	}
	claimNext(t, root, "AXI-002")
}

// AXI-036-AC05: the rule is the one in force when the team was convened.
func TestVotingRules(t *testing.T) {
	for _, x := range []struct{ rule, votes, want string }{
		{domain.RulePlurality, "a", "a"}, {domain.RulePlurality, "a b", ""}, {domain.RulePlurality, "a a b b c", ""}, {domain.RulePlurality, "a a b c d", "a"},
		{domain.RuleMajority, "a a b c d", ""}, {domain.RuleMajority, "a a b b", ""}, {domain.RuleMajority, "a a b c", ""}, {domain.RuleMajority, "a a b", "a"},
		{domain.RuleUnanimity, "a a b", ""}, {domain.RuleUnanimity, "a a a", "a"},
	} {
		votes := []domain.Vote{}
		for _, o := range strings.Fields(x.votes) {
			votes = append(votes, domain.Vote{Option: o})
		}
		for i := 0; i < 8; i++ { // whatever the order of a map
			if got := domain.Winner(x.rule, votes); got != x.want {
				t.Errorf("%s %s: %q", x.rule, x.votes, got)
			}
		}
	}

	root := proposed(t, lower, lower)
	autopilot(t, root, nil)
	set := func(n int, rule, by string) error {
		_, err := Configure(root, n, rule, by, rev(t, root))
		return err
	}
	wantText(t, set(5, "", "coordinator"), KindGate, "only a person")
	for _, bad := range []error{set(0, "", "owner"), set(-1, "", "owner"), set(1, "loudest", "owner"), set(1, "", " ")} {
		wantKind(t, bad, KindInput, "settings")
	}
	if err := set(2, "", "owner"); err != nil {
		t.Fatal(err)
	}
	if err := set(0, domain.RuleUnanimity, "owner"); err != nil {
		t.Fatal(err)
	}
	seats := convene(t, root)
	if err := set(1, domain.RulePlurality, "owner"); err != nil { // for the next team
		t.Fatal(err)
	}
	if len(seats) != 2 {
		t.Fatal(seats)
	}
	if err := ballot(t, root, "CH-1", seats, "proposed", "keep"); err != nil {
		t.Fatal(err)
	}
	if d := last(t, root); d.Outcome != domain.OutcomePostponed || d.Option != "" || levels(t, root) != "DEEP DEEP DEEP DEEP" || !strings.Contains(d.Reason, "unanimity") {
		t.Fatalf("%+v", d)
	}
	wantText(t, ballot(t, root, "CH-1", seats, "proposed"), KindState, "already decided by a team")
	if err := ballot(t, root, "CH-2", seats, "keep", "keep"); err != nil {
		t.Fatal(err)
	}
	if d := last(t, root); d.Outcome != domain.OutcomeRefused || d.PolicyVersion != 1 {
		t.Fatalf("%+v", d)
	}
	if err := pick(t, root, "CH-1", option1("proposed"), "owner"); err != nil { // postponed: a person still may
		t.Fatal(err)
	}
}

// AXI-036-AC02: a running milestone keeps its rules, unless a process
// authorization covers the change.
func TestTeamLimits(t *testing.T) {
	with := func(old, new string) string { return strings.Replace(lower, old, new, 1) }
	auth := func(fn func(a *domain.Authorization)) *domain.Authorization {
		a := proc("M0", "M1")
		if fn != nil {
			fn(&a)
		}
		return &a
	}
	running := func(tr *domain.Tracker) { // M1 has started, with another task
		gate := tr.Tasks[3]
		gate.PreviousAttempts = append(gate.PreviousAttempts, tr.Tasks[0].PreviousAttempts...)
		gate.Attempt = 1
	}
	for _, x := range []struct {
		name, change string
		auth         *domain.Authorization
		prepare      func(tr *domain.Tracker)
		kind         Kind
		text         string // "": it is adopted
	}{
		{"new milestone", lower, nil, nil, 0, ""},
		{"running, adaptive", lower, auth(func(a *domain.Authorization) { a.Criteria[0].Metric = "tasks.blocked" }), running, 0, ""},
		{"running, autopilot", lower, nil, running, KindGate, "already running keep their rules"},
		{"class", lower, auth(func(a *domain.Authorization) { a.Classes = []string{"docs/high"} }), running, KindGate, "does not cover the class"},
		{"unmet", lower, auth(func(a *domain.Authorization) { a.Criteria[0].Op, a.Criteria[0].Value = ">=", number(1) }), running, KindGate, "tasks.reopened is 0, not >= 1"},
		{"unmeasured", lower, auth(func(a *domain.Authorization) { a.Criteria[0].Metric = "tokens.total" }), running, KindGate, "not measured completely"},
		{"unknown metric", lower, auth(func(a *domain.Authorization) { a.Criteria[0].Metric = "x" }), running, KindGate, "not measured completely"},
		{"revoked", lower, auth(nil), func(tr *domain.Tracker) {
			running(tr)
			tr.Process.Authorizations[1].Revoked = &domain.Revocation{By: "owner", Reason: "no", At: "t"}
		}, KindGate, "was revoked"},
		{"gate", with(`"AXI-003"`, `"AXI-004"`), nil, nil, KindGate, "AXI-004 is a gate"},
		{"closed", with(`"AXI-003"`, `"AXI-001"`), nil, nil, KindGate, "AXI-001 is a gate"},
		{"unknown", with(`"AXI-003"`, `"AXI-999"`), nil, nil, KindInput, "unknown task"},
		{"twice", with(`"AXI-003"`, `"AXI-002"`), nil, nil, KindInput, "listed twice"},
		{"started", lower, auth(nil), func(tr *domain.Tracker) { tr.Tasks[2].Attempt = 1 }, KindGate, "AXI-003 has already started"},
		{"class of the task", lower, nil, func(tr *domain.Tracker) { tr.Tasks[2].Category = "core" }, KindGate, "not of class"},
		{"level", lower, nil, func(tr *domain.Tracker) { tr.Tasks[2].ExecutionMode = strPtr("STANDARD") }, KindGate, "AXI-003 is not DEEP"},
		{"scope", lower, nil, func(tr *domain.Tracker) { tr.Process.Runs[0].Milestones = []string{"M0"} }, KindGate, "outside the scope of run R1"},
		{"undeclared", `"a note"`, nil, nil, KindGate, "does not say what it touches"},
	} {
		x := x
		t.Run(x.name, func(t *testing.T) {
			t.Parallel()
			root := proposed(t, x.change)
			autopilot(t, root, x.auth)
			seats := convene(t, root)
			if x.prepare != nil {
				edit(t, root, x.prepare)
			}
			before := levels(t, root)
			err := ballot(t, root, "CH-1", seats, "proposed", "proposed", "proposed")
			if x.text == "" {
				if d := last(t, root); err != nil || d.Outcome != domain.OutcomeApplied || (d.Authorization == "A2") != (x.auth != nil) || x.auth != nil && d.Metrics[0].ID != "tasks.blocked" || levels(t, root) != "DEEP STANDARD STANDARD DEEP" {
					t.Fatal(err, levels(t, root))
				}
				return
			}
			wantText(t, err, x.kind, x.text)
			if tr := mustLoad(t, root); levels(t, root) != before || len(domain.DecisionsDue(tr)) != 1 || len(tr.Process.Decisions) != 0 || tr.CurrentRun().State != domain.RunActive {
				t.Fatal("something changed")
			}
			if err := ballot(t, root, "CH-1", seats, "keep", "keep", "keep"); err != nil { // never a dead end
				t.Fatal(err)
			}
		})
	}
	t.Run("run", func(t *testing.T) {
		root := proposed(t, lower)
		autopilot(t, root, nil)
		seats := convene(t, root)
		if err := ballot(t, root, "CH-1", seats, "proposed", "proposed"); err != nil {
			t.Fatal(err)
		}
		// a task starts between two votes: what won is no longer possible
		edit(t, root, func(tr *domain.Tracker) { tr.Tasks[2].Attempt = 1 })
		if err := ballot(t, root, "CH-1", seats[2:], "keep"); err != nil {
			t.Fatal(err)
		}
		if d := last(t, root); d.Outcome != domain.OutcomePostponed || !strings.Contains(d.Reason, "has already started") || len(d.Tasks) != 0 || levels(t, root) != "DEEP DEEP DEEP DEEP" {
			t.Fatalf("%+v", d)
		}

		root = proposed(t, lower)
		autopilot(t, root, nil)
		seats = convene(t, root)
		if _, err := Revoke(root, "A1", "owner", "enough", rev(t, root)); err != nil {
			t.Fatal(err)
		}
		wantText(t, ballot(t, root, "CH-1", seats, "keep"), KindGate, "is stopped")
	})
}

// AXI-036-AC04, D015: without an autopilot run a person chooses, and once a
// person takes part the choices left are theirs.
func TestAPersonChooses(t *testing.T) {
	root := proposedWith(t, alternatives, lower, `{"guide": "x"}`, lower, lower)
	for by, text := range map[string]string{"Coordinator": "is in process.agents", "owner": ""} {
		if text != "" {
			wantText(t, pick(t, root, "CH-1", option1("keep"), by), KindGate, text)
		}
	}
	for _, c := range []Choice{{}, {Option: "keep", New: "x"}, {Option: "keep", Postpone: true}, {New: " "}, {Option: "nothing"}, {Option: "new"}, {New: strings.Replace(lower, "STANDARD", "FAST", 1)}, {New: strings.Replace(lower, "AXI-003", "AXI-999", 1)}} {
		wantKind(t, pick(t, root, "CH-1", c, "owner"), KindInput, "choice")
	}
	wantKind(t, pick(t, root, "CH-1", option1("keep"), " "), KindInput, "nobody")
	wantText(t, pick(t, root, "CH-1", Choice{New: strings.Replace(lower, "AXI-003", "AXI-004", 1)}, "owner"), KindGate, "is a gate")

	autopilot(t, root, nil)
	seats := convene(t, root)
	if err := ballot(t, root, "CH-1", seats, "keep"); err != nil {
		t.Fatal(err)
	}
	// the plan file is not needed any more
	writeFile(t, root, process.PlanPath("M0", false), "{}")
	if err := pick(t, root, "CH-1", Choice{New: strings.Replace(lower, `"AXI-002", `, "", 1)}, "owner"); err != nil {
		t.Fatal(err)
	}
	if d := last(t, root); d.Option != "new" || d.Run != "" || len(d.Votes) != 1 || levels(t, root) != "DEEP DEEP STANDARD DEEP" {
		t.Fatalf("%+v", d)
	}
	wantText(t, ballot(t, root, "CH-2", seats, "keep"), KindGate, "owner takes part")
	if due := domain.DecisionsDue(mustLoad(t, root)); len(due) != 3 || len(due[0].Waiting) != 0 {
		t.Fatalf("%+v", due)
	}
	for change, c := range map[string]Choice{"CH-2": {New: "null"}, "CH-3": {Option: "keep"}, "CH-4": {Postpone: true}} {
		if err := pick(t, root, change, c, "owner"); err != nil {
			t.Fatal(change, err)
		}
	}
	for _, d := range mustLoad(t, root).Process.Decisions {
		if want := map[string]string{"CH-1": "applied", "CH-2": "applied", "CH-3": "refused", "CH-4": "postponed"}[d.Change]; d.Outcome != want || d.Change == "CH-2" && string(d.After) != `"null"` {
			t.Errorf("%+v", d)
		}
	}
	wantText(t, pick(t, root, "CH-3", option1("proposed"), "owner"), KindState, "already refused")
	claimNext(t, root, "AXI-002")
}

// Review M7-RUN, rounds 1 and 2: the retrospective of the same milestone, made
// again, does not go around the person who took part in it.
func TestAPersonStillTakesPartAfterReopening(t *testing.T) {
	for _, how := range []string{"refused", "rolled back"} {
		root := proposed(t, lower)
		autopilot(t, root, nil)
		if how == "refused" {
			if err := pick(t, root, "CH-1", option1("keep"), "owner"); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := ballot(t, root, "CH-1", convene(t, root), "proposed", "proposed", "proposed"); err != nil {
				t.Fatal(err)
			}
			if _, err := RollbackChange(root, "C1", "owner", "keep DEEP", rev(t, root)); err != nil {
				t.Fatal(err)
			}
		}
		_, err := RecordRetrospective(root, "M0", "helper", false, rev(t, root))
		wantText(t, err, KindState, "already recorded")
		edit(t, root, func(tr *domain.Tracker) { // redone, and the owner recorded it
			tr.ExecutionPolicy.Retrospective.Recorded[0].SHA256 = strings.Repeat("0", 64)
			tr.Process.Agents = append(tr.Process.Agents, "owner")
		})
		_, err = ConveneTeam(root, "M0", "coordinator", rev(t, root))
		wantText(t, err, KindGate, "owner takes part")
	}
}

// Who records proposals is an agent, a person says so (review M7-RUN G1).
func TestAPersonRecords(t *testing.T) {
	for _, person := range []bool{false, true} {
		root := proposed(t, lower)
		edit(t, root, func(tr *domain.Tracker) {
			tr.ExecutionPolicy.Retrospective.Recorded, tr.ExecutionPolicy.Retrospective.Due, tr.Process = nil, []string{"M0"}, nil
		})
		if _, err := RecordRetrospective(root, "M0", "owner", person, rev(t, root)); err != nil {
			t.Fatal(err)
		}
		err := pick(t, root, "CH-1", option1("keep"), "owner")
		if person && err != nil {
			t.Fatal(err)
		}
		if !person {
			wantText(t, err, KindGate, "is in process.agents")
		}
	}
}

// A rollback that lowers reviews is for a person, it does not undo a later
// change and keeps what has started.
func TestRollbackLimits(t *testing.T) {
	raise := strings.NewReplacer(`"from": "DEEP", "to": "STANDARD"`, `"from": "STANDARD", "to": "DEEP"`).Replace(lower)
	root := proposed(t, lower, raise, `"a note"`)
	for _, c := range []string{"CH-1", "CH-2", "CH-3"} {
		if err := pick(t, root, c, option1("proposed"), "owner"); err != nil {
			t.Fatal(err)
		}
	}
	back := func(id, by, why string) error {
		_, err := RollbackChange(root, id, by, why, rev(t, root))
		return err
	}
	wantKind(t, back("C1", "owner", " "), KindInput, "no reason")
	wantKind(t, back("C9", "owner", "x"), KindInput, "unknown")
	wantText(t, back("C1", "owner", "x"), KindState, "nothing to restore")
	wantText(t, back("C3", "owner", "x"), KindState, "changed no task")
	wantText(t, back("C2", "coordinator", "x"), KindGate, "lighter reviews") // it recorded the proposal
	claimNext(t, root, "AXI-002")
	if err := back("C2", "owner", "x"); err != nil {
		t.Fatal(err)
	}
	tr := mustLoad(t, root)
	r := tr.Process.Decisions[1].Rollback
	if levels(t, root) != "DEEP DEEP STANDARD DEEP" || strings.Join(r.Restored, " ") != "AXI-003" || strings.Join(r.Kept, " ") != "AXI-002" || !r.Person || r.PolicyVersion != 5 {
		t.Fatalf("%s %+v", levels(t, root), r)
	}
	if strings.Contains(*tr.Tasks[2].ModeRationale, "C2") || !strings.Contains(*tr.Tasks[1].ModeRationale, "[C2: STANDARD to DEEP]") {
		t.Fatal(*tr.Tasks[2].ModeRationale)
	}
	wantText(t, back("C2", "owner", "x"), KindState, "already rolled back")
}

// Review M7-RUN F2: a gate reopened too early keeps holding what is new, and
// says so (G7).
func TestReopenedGateStillHoldsNewPlans(t *testing.T) {
	for _, concluded := range []bool{false, true} {
		root := proposed(t, lower)
		edit(t, root, func(tr *domain.Tracker) { tr.Tasks[1].Dependencies = []string{} }) // M1 does not depend on the gate of M0
		if concluded {
			if err := pick(t, root, "CH-1", option1("keep"), "owner"); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := Reopen(root, "AXI-001", "defect", rev(t, root)); err != nil {
			t.Fatal(err)
		}
		if concluded {
			claimNext(t, root, "AXI-002")
			continue
		}
		if st := domain.Status(mustLoad(t, root)); strings.Join(st.Reopened, "") != "M0" {
			t.Fatalf("%+v", st)
		}
		_, err := Claim(root, "AXI-002", "coordinator", "", "", rev(t, root))
		wantText(t, err, KindGate, "was reopened before its retrospective was concluded")
		closeGate(t, root)
		if r := mustLoad(t, root).ExecutionPolicy.Retrospective; len(r.Reopened) != 0 || len(r.Due) != 1 {
			t.Fatalf("%+v", r)
		}
		if _, err := Reopen(root, "AXI-001", "again", rev(t, root)); err != nil { // due, not recorded
			t.Fatal(err)
		}
		_, err = Claim(root, "AXI-002", "coordinator", "", "", rev(t, root))
		wantText(t, err, KindGate, "was reopened")
	}
}

func TestDecisionsAreValidated(t *testing.T) {
	root := proposed(t, lower, lower)
	autopilot(t, root, nil)
	seats := convene(t, root)
	if err := ballot(t, root, "CH-1", seats, "proposed", "proposed", "keep"); err != nil {
		t.Fatal(err)
	}
	if err := ballot(t, root, "CH-2", seats, "keep"); err != nil {
		t.Fatal(err)
	}
	refused := func(name, code string, change func(tr *domain.Tracker, d *domain.Decision)) {
		t.Helper()
		tr := mustLoad(t, root)
		change(tr, tr.Process.Decisions[0])
		if errs := domain.Validate(tr, root); len(errs) == 0 || errs[0].Code != code {
			t.Errorf("%s: %v", name, errs)
		}
	}
	for name, change := range map[string]func(d *domain.Decision){
		"id": func(d *domain.Decision) { d.ID = "C7" }, "outcome": func(d *domain.Decision) { d.Outcome = "maybe" }, "by": func(d *domain.Decision) { d.By = " " },
		"reason": func(d *domain.Decision) { d.Reason = "" }, "policy": func(d *domain.Decision) { d.PolicyVersion = 9 }, "authorization": func(d *domain.Decision) { d.Authorization = "" },
		"refused": func(d *domain.Decision) { d.Outcome = domain.OutcomeRefused }, "kept": func(d *domain.Decision) { d.Option = "keep" }, "not voted": func(d *domain.Decision) { d.Option = "other" },
		"votes": func(d *domain.Decision) { d.Votes = nil }, "vote": func(d *domain.Decision) { d.Votes[0].Option = "keep" }, "rule": func(d *domain.Decision) { d.Rule = "" }, "name": func(d *domain.Decision) { d.By = "owner" },
		"rollback": func(d *domain.Decision) { d.Tasks, d.Rollback = nil, &domain.Rollback{} },
	} {
		refused(name, "run.invalid", func(_ *domain.Tracker, d *domain.Decision) { change(d) })
	}
	for name, change := range map[string]func(r *domain.Retrospectives){
		"size": func(r *domain.Retrospectives) { r.MaxAgents = -1 }, "rule": func(r *domain.Retrospectives) { r.Rule = "x" }, "team rule": func(r *domain.Retrospectives) { r.Recorded[0].Team.Rule = "" },
		"team run": func(r *domain.Retrospectives) { r.Recorded[0].Team.Run = "R9" }, "no agent": func(r *domain.Retrospectives) { r.Recorded[0].Team.Seats = nil }, "stranger": func(r *domain.Retrospectives) { r.Recorded[0].Team.Votes[0].Agent = "x" },
		"twice": func(r *domain.Retrospectives) {
			r.Recorded[0].Team.Votes = append(r.Recorded[0].Team.Votes, r.Recorded[0].Team.Votes[0])
		},
	} {
		refused(name, "retrospective.invalid", func(tr *domain.Tracker, _ *domain.Decision) { change(tr.ExecutionPolicy.Retrospective) })
	}
	for _, class := range [][2]string{{"docs", ""}, {"", "low"}, {"a/b", "low"}, {"docs", "none"}} {
		refused(strings.Join(class[:], "/"), "schema.class", func(tr *domain.Tracker, _ *domain.Decision) {
			tr.Tasks[3].Category, tr.Tasks[3].Risk = class[0], class[1]
		})
	}
}

// FAST, or anything malformed, does not even reach a decision.
func TestRecalibrationIsStrict(t *testing.T) {
	for _, bad := range []string{strings.Replace(lower, `"STANDARD"`, `"FAST"`, 1), strings.Replace(lower, `"STANDARD"`, `"DEEP"`, 1), strings.Replace(lower, `["AXI-002", "AXI-003"]`, `[]`, 1),
		strings.Replace(lower, `"tasks"`, `"Tasks": ["AXI-004"], "tasks"`, 1), strings.Replace(lower, `"risk": "low"`, `"risk": "low", "checks": "none"`, 1), strings.Replace(lower, `"docs"`, `""`, 1)} {
		if r, err := process.ParseRecalibration(json.RawMessage(bad)); err == nil {
			t.Errorf("%s: %+v", bad, r)
		}
	}
	if r, err := process.ParseRecalibration(json.RawMessage(lower)); err != nil || r == nil || len(r.Tasks) != 2 {
		t.Error(r, err)
	}
	if r, err := process.ParseRecalibration(json.RawMessage(`["x"]`)); err != nil || r != nil {
		t.Error(r, err)
	}
}

// D016: the vote of a team does not close what only a person may adopt, and the
// team of a later milestone may choose otherwise than a person did.
func TestWhatATeamLeavesToAPerson(t *testing.T) {
	root := proposed(t, `"fewer checks"`, lower)
	autopilot(t, root, nil)
	seats := convene(t, root)
	for i := range seats { // each agent votes on everything
		for _, c := range []string{"CH-1", "CH-2"} {
			if err := ballot(t, root, c, seats[i:], "keep"); err != nil {
				t.Fatal(err)
			}
		}
	}
	d := mustLoad(t, root).Process.Decisions
	if d[0].Outcome != domain.OutcomePostponed || !strings.Contains(d[0].Reason, "a person may still adopt proposed") || d[1].Outcome != domain.OutcomeRefused {
		t.Fatalf("%+v %+v", d[0], d[1])
	}
	if held := domain.NewPlansHeld(mustLoad(t, root)); held != "" {
		t.Fatal(held)
	}
	if err := pick(t, root, "CH-1", option1("proposed"), "owner"); err != nil {
		t.Fatal(err)
	}

	root = proposed(t, lower)
	autopilot(t, root, nil)
	if err := pick(t, root, "CH-1", option1("keep"), "owner"); err != nil {
		t.Fatal(err)
	}
	edit(t, root, func(tr *domain.Tracker) { // as if it was of an earlier milestone
		tr.Process.Decisions[0].Milestone, tr.Process.Decisions[0].PlanSHA256 = "M1", strings.Repeat("0", 64)
	})
	if err := ballot(t, root, "CH-1", convene(t, root), "proposed", "proposed", "proposed"); err != nil || levels(t, root) != "DEEP STANDARD STANDARD DEEP" {
		t.Fatal(err, levels(t, root))
	}
}

// Review M7-RUN H3, H4, H6.
func TestVotesStayOnRecord(t *testing.T) {
	root := proposed(t, lower, `"a note"`)
	autopilot(t, root, nil)
	seats := convene(t, root)
	if err := ballot(t, root, "CH-1", seats, "keep", "keep"); err != nil {
		t.Fatal(err)
	}
	if _, err := StopRun(root, "owner", "x", true, rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if _, err := Reopen(root, "AXI-001", "defect", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	tr := mustLoad(t, root)
	if d := last(t, root); len(tr.Process.Decisions) != 1 || d.Change != "CH-1" || d.Outcome != domain.OutcomePostponed || len(d.Votes) != 2 || d.Run != "R1" || tr.TakesPart("M0") != "" || len(domain.GatesReopened(tr)) != 1 {
		t.Fatalf("%+v", d)
	}
	for _, seat := range seats {
		if !domain.IsAgent(tr, seat) {
			t.Errorf("%s could act as a person", seat)
		}
	}

	root = proposed(t, lower)
	autopilot(t, root, nil)
	seats = convene(t, root)
	edit(t, root, func(tr *domain.Tracker) { // the retrospective of M1 asks for the previous policy
		r := tr.ExecutionPolicy.Retrospective
		r.Recorded = append(r.Recorded, domain.RetroRecord{Milestone: "M1", Plan: "p", SHA256: strings.Repeat("0", 64), By: "coordinator", At: "t",
			Changes: []domain.Proposal{{ID: process.RestoreID, Current: json.RawMessage(`"a"`), Options: []domain.Option{{ID: "proposed", Proposed: json.RawMessage(`"b"`), Touches: &[]string{}}}}}})
	})
	wantText(t, ballot(t, root, "CH-1", seats, "proposed"), KindGate, "quality got worse in M1")
	if _, err := Choose(root, "M1", process.RestoreID, option1("keep"), "owner", "x", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if err := ballot(t, root, "CH-1", seats, "proposed", "proposed", "proposed"); err != nil {
		t.Fatal(err)
	}
	if _, err := RollbackChange(root, "C2", "coordinator", "x", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if by := mustLoad(t, root).TakesPart("M0"); by != "" { // the rollback of an agent
		t.Fatal(by)
	}
}
