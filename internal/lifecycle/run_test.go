package lifecycle

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"axiom/internal/domain"
)

// grant proposes and records an authorization, as a person would.
func grant(t *testing.T, root string, a domain.Authorization) string {
	t.Helper()
	p, err := ProposeAuthorization(mustLoad(t, root), a)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Authorize(root, a, "owner", p.Fingerprint[:12], rev(t, root)); err != nil {
		t.Fatal(err)
	}
	return p.ID
}

func dev(milestones ...string) domain.Authorization {
	return domain.Authorization{Kind: domain.AuthDevelopment, Agent: "coordinator", Milestones: milestones, Modes: []string{domain.ModeAutopilot, domain.ModeAdaptive}}
}

func proc(milestones ...string) domain.Authorization {
	return domain.Authorization{Kind: domain.AuthProcess, Agent: "coordinator", Milestones: milestones, Changes: domain.ProcessChanges,
		Classes: []string{"docs/low", "docs/high"}, Criteria: []domain.Criterion{{Metric: "tasks.reopened", Op: "<=", Value: number(0)}}}
}

func number(v float64) *float64 { return &v }

func start(t *testing.T, root string, r domain.Run) error {
	t.Helper()
	if r.Agent == "" {
		r.Agent = "coordinator"
	}
	_, err := StartRun(root, r, rev(t, root))
	return err
}

func wantText(t *testing.T, err error, k Kind, text string) {
	t.Helper()
	wantKind(t, err, k, text)
	if !strings.Contains(err.Error(), text) {
		t.Fatalf("want %q, got %v", text, err)
	}
}

// AXI-035-AC01: what may be approved, and by whom.
func TestAuthorizationIsApprovedByAnotherPerson(t *testing.T) {
	root := retroRepo(t, false)
	try := func(a domain.Authorization, by, fp string) error {
		_, err := Authorize(root, a, by, fp, rev(t, root))
		return err
	}
	a := dev("M0")
	p, err := ProposeAuthorization(mustLoad(t, root), a)
	if err != nil {
		t.Fatal(err)
	}
	if mustLoad(t, root).Process != nil {
		t.Fatal("a proposal was recorded")
	}
	wantText(t, try(a, " Coordinator ", p.Fingerprint), KindGate, "cannot approve its own")
	wantKind(t, try(a, " ", p.Fingerprint), KindInput, "nobody")
	for _, fp := range []string{"", p.Fingerprint[:11], strings.Repeat("0", 64)} {
		wantText(t, try(a, "owner", fp), KindInput, "fingerprint mismatch")
	}
	wider := dev("M0", "M1")
	wantText(t, try(wider, "owner", p.Fingerprint), KindInput, "fingerprint mismatch")
	wantText(t, try(dev("M9"), "owner", p.Fingerprint), KindGate, "authorized_milestones")
	for i, bad := range []domain.Authorization{{}, dev(), dev(""), dev("M0", ""), {Kind: "x", Agent: "a", Milestones: []string{"M0"}}, {Kind: domain.AuthDevelopment, Agent: "a", Milestones: []string{"M0"}},
		{Kind: domain.AuthDevelopment, Agent: "a", Milestones: []string{"M0"}, Modes: []string{"autopilot"}}, {Kind: domain.AuthProcess, Agent: "a", Milestones: []string{"M0"}},
		{Kind: domain.AuthProcess, Agent: "a", Milestones: []string{"M0"}, Changes: []string{"skip_checks"}},
		{Kind: domain.AuthProcess, Agent: "a", Milestones: []string{"M0"}, Changes: domain.ProcessChanges},
		{Kind: domain.AuthDevelopment, Agent: "a", Milestones: []string{"M0"}, Modes: domain.RunModes, ExpiresAt: "2001-01-01T00:00:00Z"},
		{Kind: domain.AuthDevelopment, Agent: "a", Milestones: []string{"M0"}, Modes: domain.RunModes, ExpiresAt: "tomorrow"}} {
		if _, err := ProposeAuthorization(mustLoad(t, root), bad); err == nil {
			t.Errorf("%d accepted", i)
		}
	}
	if err := try(a, "owner", p.Fingerprint[:12]); err != nil {
		t.Fatal(err)
	}
	wantText(t, try(a, "owner", p.Fingerprint), KindInput, "fingerprint mismatch") // an approval counts once
}

// AXI-035-AC01: a run stays within valid authorizations.
func TestRunNeedsItsAuthorizations(t *testing.T) {
	root := retroRepo(t, false)
	wantText(t, start(t, root, domain.Run{Mode: domain.ModeAutopilot}), KindGate, "a start command is not one")
	a1 := grant(t, root, dev("M0"))
	a2 := grant(t, root, proc("M0"))
	other := proc("M0")
	other.Agent = "somebody"
	a3 := grant(t, root, other)
	a4 := grant(t, root, dev("M0", "M1"))
	for _, x := range []struct {
		r    domain.Run
		k    Kind
		text string
	}{
		{domain.Run{Mode: "", Development: a1}, KindInput, "mode"},
		{domain.Run{Mode: domain.ModeAutopilot, Development: a2}, KindGate, "needs a development"},
		{domain.Run{Mode: domain.ModeSupervised, Development: a1}, KindGate, "does not allow SUPERVISED"},
		{domain.Run{Mode: domain.ModeAutopilot, Development: a1, Milestones: []string{"M0", "M1"}}, KindGate, "beyond authorization"},
		{domain.Run{Mode: domain.ModeAutopilot, Development: a1, Agent: "somebody"}, KindGate, "was given to"},
		{domain.Run{Mode: domain.ModeAutopilot, Development: a1, Process: a2}, KindInput, "takes no process"},
		{domain.Run{Mode: domain.ModeAdaptive, Development: a1}, KindGate, "needs a process"},
		{domain.Run{Mode: domain.ModeAdaptive, Development: a1, Process: a1}, KindGate, "needs a process"},
		{domain.Run{Mode: domain.ModeAdaptive, Development: a1, Process: a3}, KindGate, "was given to"},
		{domain.Run{Mode: domain.ModeAdaptive, Development: a4, Process: a2}, KindGate, "beyond authorization"},
	} {
		wantText(t, start(t, root, x.r), x.k, x.text)
	}
	if err := start(t, root, domain.Run{Mode: domain.ModeAdaptive, Development: a1, Process: a2}); err != nil {
		t.Fatal(err)
	}
	wantText(t, start(t, root, domain.Run{Mode: domain.ModeAutopilot, Development: a1}), KindState, "one run at a time")

	// the owner narrows: neither an old authorization nor an old run widens it again
	edit(t, root, func(tr *domain.Tracker) { tr.AuthorizedMilestones = []string{"M1"} })
	if _, err := StopRun(root, "coordinator", "pause", false, rev(t, root)); err != nil {
		t.Fatal(err)
	}
	_, err := ResumeRun(root, "coordinator", rev(t, root))
	wantText(t, err, KindGate, "authorized_milestones")
}

// AXI-035-AC01, AC02: revoked, expired or given for other requirements.
func TestInvalidAuthorizationHoldsTheRun(t *testing.T) {
	for name, spoil := range map[string]func(t *testing.T, root string){
		"was revoked by owner": func(t *testing.T, root string) {
			if _, err := Revoke(root, "A1", "owner", "enough", rev(t, root)); err != nil {
				t.Fatal(err)
			}
			if r := mustLoad(t, root).CurrentRun(); r.State != domain.RunStopped || r.History[1].By != "owner" {
				t.Fatalf("%+v", r)
			}
			_, err := Revoke(root, "A1", "owner", "again", rev(t, root))
			wantKind(t, err, KindState, "revoked twice")
		},
		"expired at": func(t *testing.T, root string) {
			edit(t, root, func(tr *domain.Tracker) {
				a := tr.Process.Authorizations[0]
				a.ExpiresAt = "2001-01-01T00:00:00Z"
				a.Fingerprint = a.Digest()
			})
		},
		"requirements changed": func(t *testing.T, root string) {
			edit(t, root, func(tr *domain.Tracker) {
				a := tr.Process.Authorizations[0]
				a.RequirementsSHA256 = strings.Repeat("0", 64)
				a.Fingerprint = a.Digest()
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := retroRepo(t, false)
			run := domain.Run{Mode: domain.ModeAutopilot, Development: grant(t, root, dev("M0"))}
			if err := start(t, root, run); err != nil {
				t.Fatal(err)
			}
			spoil(t, root)
			_, err := Claim(root, "AXI-001", "coordinator", "", "", rev(t, root))
			wantKind(t, err, KindGate, "claim")
			if st := domain.Status(mustLoad(t, root)); len(st.Ready) != 0 || st.Run == nil || st.Run.Problem == "" {
				t.Fatalf("%+v", st)
			}
			if mustLoad(t, root).CurrentRun().State == domain.RunActive {
				if _, err := StopRun(root, "coordinator", "pause", false, rev(t, root)); err != nil {
					t.Fatal(err)
				}
			}
			_, err = ResumeRun(root, "coordinator", rev(t, root))
			wantText(t, err, KindGate, name)
			wantText(t, start(t, root, run), KindGate, name)
			_, err = StopRun(root, "coordinator", "free me", true, rev(t, root))
			wantText(t, err, KindGate, "cannot end its own run")
			// a new authorization, and only that, lets the work go on
			if err := start(t, root, domain.Run{Mode: domain.ModeAutopilot, Development: grant(t, root, dev("M0"))}); err != nil {
				t.Fatal(err)
			}
			if r := mustLoad(t, root).Process.Runs[0]; r.State != domain.RunEnded || r.History[len(r.History)-1].Reason != "replaced by R2" {
				t.Fatalf("%+v", r)
			}
			claimNext(t, root, "AXI-001")
		})
	}
}

// AXI-035-AC02: scope of the claims, and a session that only has the files.
func TestRunScopeAndRecovery(t *testing.T) {
	root := retroRepo(t, false)
	a1, a2 := grant(t, root, dev("M0", "M1")), grant(t, root, proc("M1"))
	if err := start(t, root, domain.Run{Mode: domain.ModeAdaptive, Development: a1, Process: a2, Milestones: []string{"M1"}}); err != nil {
		t.Fatal(err)
	}
	if ready := domain.Ready(mustLoad(t, root)); len(ready) != 0 {
		t.Fatal(ready)
	}
	_, err := Claim(root, "AXI-001", "coordinator", "", "", rev(t, root))
	wantText(t, err, KindGate, "outside the scope of run R1")
	if _, err := StopRun(root, "coordinator", "end of the day", false, rev(t, root)); err != nil {
		t.Fatal(err)
	}
	_, err = StopRun(root, "coordinator", "again", false, rev(t, root))
	wantKind(t, err, KindState, "stopped twice")
	_, err = Claim(root, "AXI-001", "coordinator", "", "", rev(t, root))
	wantText(t, err, KindGate, "run R1 is stopped")

	r := mustLoad(t, root).CurrentRun()
	actions := []string{}
	for _, h := range r.History {
		actions = append(actions, h.Action)
	}
	r.History = nil
	want := &domain.Run{ID: "R1", Mode: domain.ModeAdaptive, State: domain.RunStopped, Agent: "coordinator", Milestones: []string{"M1"}, Development: "A1", Process: "A2", PolicyVersion: 1}
	if !reflect.DeepEqual(r, want) || !reflect.DeepEqual(actions, []string{"start", "stop"}) {
		t.Fatalf("%+v %v", r, actions)
	}
	_, err = ResumeRun(root, "somebody", rev(t, root))
	wantText(t, err, KindGate, "belongs to")
	if _, err := ResumeRun(root, "coordinator", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	// without its process authorization the run works on, but changes nothing
	if _, err := Revoke(root, a2, "owner", "no more changes", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if s := domain.SummarizeRun(mustLoad(t, root), time.Now()); s.State != domain.RunActive || s.Problem != "" || !strings.Contains(s.Process, "revoked") {
		t.Fatalf("%+v", s)
	}
	if _, err := StopRun(root, "owner", "done", true, rev(t, root)); err != nil {
		t.Fatal(err)
	}
	_, err = StopRun(root, "owner", "done", true, rev(t, root))
	wantKind(t, err, KindState, "no open run")
	claimNext(t, root, "AXI-001") // no run: as before
}

func TestApproverDoesNotWorkUnderTheRun(t *testing.T) {
	root := retroRepo(t, false)
	if err := start(t, root, domain.Run{Mode: domain.ModeAutopilot, Development: grant(t, root, dev("M0"))}); err != nil {
		t.Fatal(err)
	}
	_, err := Claim(root, "AXI-001", "Owner", "", "", rev(t, root))
	wantText(t, err, KindGate, "cannot work under it")
	claimNext(t, root, "AXI-001")
}

// What was recorded cannot be widened by editing the tracker unnoticed.
func TestProcessStateIsValidated(t *testing.T) {
	root := retroRepo(t, false)
	a1, a2 := grant(t, root, dev("M0")), grant(t, root, proc("M0"))
	if err := start(t, root, domain.Run{Mode: domain.ModeAdaptive, Development: a1, Process: a2}); err != nil {
		t.Fatal(err)
	}
	for i, change := range []func(p *domain.Process){
		func(p *domain.Process) { p.PolicyVersion = 0 },
		func(p *domain.Process) { p.Authorizations[0].Milestones = []string{"M0", "M1"} },
		func(p *domain.Process) { p.Authorizations[0].ExpiresAt = "2101-01-01T00:00:00Z" },
		func(p *domain.Process) { p.Authorizations[0].ApprovedBy = "COORDINATOR" },
		func(p *domain.Process) {
			p.Authorizations[1].Changes = []string{"x"}
			p.Authorizations[1].Fingerprint = p.Authorizations[1].Digest()
		},
		func(p *domain.Process) { p.Authorizations = p.Authorizations[1:] },
		func(p *domain.Process) { p.Authorizations[0] = nil },
		func(p *domain.Process) { p.Runs[0].Milestones = []string{"M1"} },
		func(p *domain.Process) { p.Runs[0].Mode = domain.ModeSupervised },
		func(p *domain.Process) { p.Runs[0].Process = "" },
		func(p *domain.Process) { p.Runs[0].Process = "A1" },
		func(p *domain.Process) { p.Runs[0].State = "RUNNING" },
		func(p *domain.Process) { p.Runs[0].Agent = "somebody" },
		func(p *domain.Process) { p.Runs[0].History = nil },
		func(p *domain.Process) { p.Runs[0] = nil },
		func(p *domain.Process) { r := *p.Runs[0]; r.ID = "R2"; p.Runs = append(p.Runs, &r) },
	} {
		tr := mustLoad(t, root)
		if errs := domain.Validate(tr, root); len(errs) != 0 {
			t.Fatal(errs)
		}
		change(tr.Process)
		if errs := domain.Validate(tr, root); len(errs) == 0 || errs[0].Code != "run.invalid" {
			t.Errorf("%d: %v", i, errs)
		}
	}
	tr := mustLoad(t, root)
	if errs := domain.ValidateMicro(tr, root); !strings.Contains(errs.Error(), "a Micro work has no runs") {
		t.Error(errs)
	}
}

// Review M7-RUN G1, G6: no agent of the project acts as a person, also after its
// authorization was revoked, until the owner corrects the list.
func TestAgentsDoNotActAsPersons(t *testing.T) {
	root := retroRepo(t, false)
	id := grant(t, root, dev("M0"))
	helper := dev("M0")
	helper.Agent = "Helper"
	wrong := grant(t, root, helper)
	if err := start(t, root, domain.Run{Mode: domain.ModeAutopilot, Development: id}); err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{id, wrong} {
		if _, err := Revoke(root, x, "owner", "no", rev(t, root)); err != nil {
			t.Fatal(err)
		}
	}
	end := func() error {
		_, err := StopRun(root, "helper", "done", true, rev(t, root))
		return err
	}
	wantText(t, end(), KindGate, "is in process.agents")
	third := dev("M0")
	third.Agent = "third"
	p, err := ProposeAuthorization(mustLoad(t, root), third)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Authorize(root, third, "helper", p.Fingerprint, rev(t, root))
	wantText(t, err, KindGate, "is in process.agents")
	edit(t, root, func(tr *domain.Tracker) {
		if strings.Join(tr.Process.Agents, " ") != "coordinator Helper" {
			t.Fatal(tr.Process.Agents)
		}
		tr.Process.Agents = tr.Process.Agents[:1] // "Helper" was a person
		tr.AuthorizedPeople = append(tr.AuthorizedPeople, "Helper")
	})
	if err := end(); err != nil {
		t.Fatal(err)
	}
}
