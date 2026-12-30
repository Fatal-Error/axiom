package lifecycle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/domain"
)

// Every decision reserved to a person, tried by everybody who is not one. A new
// decision of this kind goes through person() and gets a line here.
func TestOnlyAuthorizedPeopleDecide(t *testing.T) {
	raise := strings.NewReplacer(`"from": "DEEP", "to": "STANDARD"`, `"from": "STANDARD", "to": "DEEP"`).Replace(lower)
	root := proposed(t, lower, raise, `"a note"`)
	for change, c := range map[string]Choice{"CH-1": option1("proposed"), "CH-3": {Postpone: true}} {
		if err := pick(t, root, change, c, "owner"); err != nil {
			t.Fatal(err)
		}
	}
	if err := pick(t, root, "CH-2", option1("proposed"), "owner"); err != nil {
		t.Fatal(err)
	}
	raised := last(t, root).ID
	autopilot(t, root, nil)
	if _, err := Claim(root, "AXI-002", "worker", "", "", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	// even listed by mistake, who works here is not a person who decides
	edit(t, root, func(tr *domain.Tracker) {
		tr.StateOwner, tr.AuthorizedPeople = "lead", []string{"owner", "lead", "worker", "coordinator"}
	})

	decisions := []struct {
		name string
		do   func(by string) error
	}{
		{"run authorize", func(by string) error {
			a := dev("M1")
			a.Agent = "another"
			p, err := ProposeAuthorization(mustLoad(t, root), a)
			if err != nil {
				t.Fatal(err)
			}
			_, err = Authorize(root, a, by, p.Fingerprint[:12], rev(t, root))
			return err
		}},
		{"retrospective choose", func(by string) error { return pick(t, root, "CH-3", option1("proposed"), by) }},
		{"retrospective config", func(by string) error {
			_, err := Configure(root, 5, "", by, rev(t, root))
			return err
		}},
		{"retrospective rollback", func(by string) error {
			_, err := RollbackChange(root, raised, by, "x", rev(t, root))
			return err
		}},
		{"skills lock", func(by string) error { return lockWith(root, by, nil, t) }},
		{"run stop --end", func(by string) error {
			_, err := StopRun(root, by, "x", true, rev(t, root))
			return err
		}},
	}
	path := filepath.Join(root, "tasks.json")
	before, _ := os.ReadFile(path)
	for _, d := range decisions {
		for by, why := range map[string]string{
			"coordinator":  "own run|process.agents", // the agent of the run
			"Lead":         "state_owner",
			" lead ":       "state_owner",
			"worker":       "works on AXI-002",
			"WORKER":       "works on AXI-002",
			"bob":          "authorized_people", // an alias nobody registered
			"owner2":       "authorized_people",
			"own er":       "authorized_people",
			"worker (bob)": "authorized_people",
		} {
			err := d.do(by)
			wantKind(t, err, KindGate, d.name+" by "+by)
			ok := false
			for _, w := range strings.Split(why, "|") {
				ok = ok || strings.Contains(err.Error(), w)
			}
			if !ok {
				t.Errorf("%s by %q: %v", d.name, by, err)
			}
		}
		wantKind(t, d.do(" "), KindInput, d.name+" by nobody")
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatal("a refused decision changed the tracker")
	}

	// a backlog of before 0.3.0 lists nobody: nobody is guessed
	for _, people := range [][]string{nil, {}} {
		edit(t, root, func(tr *domain.Tracker) { tr.AuthorizedPeople = people })
		for _, d := range decisions {
			wantText(t, d.do("owner"), KindGate, "authorized_people")
		}
	}

	edit(t, root, func(tr *domain.Tracker) { tr.AuthorizedPeople = []string{"Owner"} })
	for _, d := range decisions {
		if err := d.do("owner"); err != nil {
			t.Fatalf("%s by an authorized person: %v", d.name, err)
		}
	}
	// each one is recorded as declared: nothing here verified who it was
	tr := mustLoad(t, root)
	p := tr.Process
	h := p.Runs[0].History
	rolled := ""
	for _, d := range p.Decisions {
		if d.ID == raised {
			rolled = d.Rollback.Identity
		}
	}
	for what, got := range map[string]string{
		"rollback":      rolled,
		"authorization": p.Authorizations[len(p.Authorizations)-1].Identity,
		"choice":        last(t, root).Identity,
		"lock":          tr.ExecutionPolicy.Skills.Approval.Identity,
		"end of a run":  h[len(h)-1].Identity,
	} {
		if got != domain.IdentityDeclared {
			t.Errorf("%s: identity %q", what, got)
		}
	}
	for _, forge := range []func(tr *domain.Tracker){
		func(tr *domain.Tracker) { tr.Process.Authorizations[0].Identity = "verified" },
		func(tr *domain.Tracker) { tr.Process.Decisions[0].Identity = "verified" },
		func(tr *domain.Tracker) {
			for _, d := range tr.Process.Decisions {
				if d.Rollback != nil {
					d.Rollback.Identity = "verified"
				}
			}
		},
		func(tr *domain.Tracker) { tr.Process.Runs[0].History[0].Identity = "verified" },
		func(tr *domain.Tracker) { tr.ExecutionPolicy.Skills.Approval.Identity = "verified" },
		func(tr *domain.Tracker) { tr.AuthorizedPeople = []string{"ada", " ADA"} },
		func(tr *domain.Tracker) { tr.AuthorizedPeople = []string{" "} },
	} {
		x := mustLoad(t, root)
		forge(x)
		if errs := domain.Validate(x, root); len(errs) == 0 {
			t.Error("accepted a tracker with an identity Axiom cannot record, or an unusable list")
		}
	}
}

// An empty list is not a missing one: a write must not turn one into the other,
// because Micro without a list has a weaker rule.
func TestWritesKeepTheListOfPeople(t *testing.T) {
	for _, people := range [][]string{nil, {}} {
		root := chainRepo(t)
		edit(t, root, func(tr *domain.Tracker) { tr.AuthorizedPeople = people })
		claimNext(t, root, "AXI-001")
		if got := mustLoad(t, root).AuthorizedPeople; (got == nil) != (people == nil) {
			t.Fatalf("%#v became %#v", people, got)
		}
	}
}

// Who is not an authorized person still goes back to stricter reviews.
func TestAnyoneRollsBackToStricterReviews(t *testing.T) {
	root := proposed(t, lower)
	if err := pick(t, root, "CH-1", option1("proposed"), "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err := RollbackChange(root, "C1", "bob", "x", rev(t, root)); err != nil {
		t.Fatal(err)
	}
	if r := last(t, root).Rollback; r.Person || r.Identity != "" || levels(t, root) != "DEEP DEEP DEEP DEEP" {
		t.Fatalf("%+v %s", r, levels(t, root))
	}
}
