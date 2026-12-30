package lifecycle

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"axiom/internal/domain"
	"axiom/internal/store"
)

// ProposeAuthorization completes and checks an authorization without recording
// it: its fingerprint is what a person approves.
func ProposeAuthorization(t *domain.Tracker, a domain.Authorization) (domain.Authorization, error) {
	n := 1
	if t.Process != nil {
		n += len(t.Process.Authorizations)
	}
	a.ID, a.RequirementsSHA256, a.Agent = fmt.Sprintf("A%d", n), t.RequirementsSHA256, strings.TrimSpace(a.Agent)
	if a.Agent == "" || len(a.Milestones) == 0 {
		return a, failf(KindInput, "an authorization needs an agent and at least one milestone")
	}
	if m, ok := domain.Within(a.Milestones, t.AuthorizedMilestones); !ok {
		return a, failf(KindGate, "milestone %s is not in authorized_milestones: only the owner widens it, not a delegation", m)
	}
	switch a.Kind {
	case domain.AuthDevelopment:
		if _, ok := domain.Within(a.Modes, domain.RunModes); !ok || len(a.Modes) == 0 || len(a.Changes)+len(a.Classes)+len(a.Criteria) > 0 {
			return a, failf(KindInput, "a development authorization names one or more modes (%s) and no change, class or criterion", strings.Join(domain.RunModes, ", "))
		}
	case domain.AuthProcess:
		if _, ok := domain.Within(a.Changes, domain.ProcessChanges); !ok || len(a.Changes) == 0 || len(a.Modes) > 0 {
			return a, failf(KindInput, "a process authorization names one or more changes (%s) and no mode", strings.Join(domain.ProcessChanges, ", "))
		}
		if len(a.Classes) == 0 || len(a.Criteria) == 0 {
			return a, failf(KindInput, "a process authorization names the classes of tasks (category/risk) and the criteria that a change needs")
		}
	default:
		return a, failf(KindInput, "kind must be %s or %s", domain.AuthDevelopment, domain.AuthProcess)
	}
	if a.ExpiresAt != "" {
		end, err := time.Parse(time.RFC3339, a.ExpiresAt)
		if err != nil || !end.After(time.Now()) {
			return a, failf(KindInput, "expiry %q must be a future time such as 2027-01-31T18:00:00Z", a.ExpiresAt)
		}
		a.ExpiresAt = end.UTC().Format(time.RFC3339)
	}
	a.Fingerprint = a.Digest()
	return a, nil
}

// Authorize records an authorization a person approved by its fingerprint.
func Authorize(root string, a domain.Authorization, by, fingerprint string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	if by = strings.TrimSpace(by); by == "" {
		return nil, failf(KindInput, "who approves is required")
	}
	return write(filepath.Clean(root), in, expectRevision, func(t *domain.Tracker) error {
		a, err := ProposeAuthorization(t, a)
		if err != nil {
			return err
		}
		if domain.SamePerson(by, a.Agent) {
			return failf(KindGate, "%s cannot approve its own authorization", a.Agent)
		}
		if err := person(t, by, "approves an authorization"); err != nil {
			return err
		}
		if len(fingerprint) < 12 || !strings.HasPrefix(a.Fingerprint, fingerprint) {
			return failf(KindInput, "this is not the authorization that was approved (fingerprint mismatch; give at least the 12 characters printed without --fingerprint)")
		}
		a.ApprovedBy, a.ApprovedAt = by, now()
		domain.DeclareAgents(t, a.Agent)
		t.Process.Authorizations = append(t.Process.Authorizations, &a)
		return nil
	})
}

// person refuses the names of agents where a person must act.
func person(t *domain.Tracker, name, does string) error {
	if domain.IsAgent(t, name) {
		return failf(KindGate, "only a person %s, and %s is in process.agents (if that is wrong, the owner removes the name from tasks.json in an explicit commit)", does, name)
	}
	return nil
}

// Revoke withdraws an authorization. A run that needs it for its work stops.
func Revoke(root, id, by, reason string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	by, reason = strings.TrimSpace(by), strings.TrimSpace(reason)
	if by == "" || reason == "" {
		return nil, failf(KindInput, "who revokes and why are required")
	}
	return write(filepath.Clean(root), in, expectRevision, func(t *domain.Tracker) error {
		a := t.AuthorizationByID(id)
		if a == nil {
			return failf(KindInput, "unknown authorization %q", id)
		}
		if a.Revoked != nil {
			return failf(KindState, "authorization %s is already revoked", id)
		}
		a.Revoked = &domain.Revocation{By: by, Reason: reason, At: now()}
		if r := t.CurrentRun(); r != nil && r.State == domain.RunActive && r.Development == id {
			move(r, domain.RunStopped, "stop", by, "authorization "+id+" revoked: "+reason)
		}
		return nil
	})
}

func move(r *domain.Run, state, action, by, reason string) {
	r.State = state
	r.History = append(r.History, domain.RunEvent{Action: action, By: by, Reason: reason, At: now()})
}

// usable checks that the authorizations of a run hold now.
func usable(t *domain.Tracker, r *domain.Run) error {
	check := func(id, kind string) error {
		a := t.AuthorizationByID(id)
		if a == nil || a.Kind != kind {
			return failf(KindGate, "%s needs a %s authorization: a start command is not one (`axiom run authorize`)", r.Mode, kind)
		}
		if p := a.Problem(t, time.Now()); p != "" {
			return failf(KindGate, "%s", p)
		}
		if !domain.SamePerson(a.Agent, r.Agent) {
			return failf(KindGate, "authorization %s was given to %s, not to %s", a.ID, a.Agent, r.Agent)
		}
		if m, ok := domain.Within(r.Milestones, a.Milestones); !ok {
			return failf(KindGate, "milestone %s is beyond authorization %s (%s)", m, a.ID, strings.Join(a.Milestones, ", "))
		}
		return nil
	}
	if err := check(r.Development, domain.AuthDevelopment); err != nil {
		return err
	}
	dev := t.AuthorizationByID(r.Development)
	if _, ok := domain.Within([]string{r.Mode}, dev.Modes); !ok {
		return failf(KindGate, "authorization %s does not allow %s (%s)", dev.ID, r.Mode, strings.Join(dev.Modes, ", "))
	}
	if r.Mode == domain.ModeAdaptive {
		if err := check(r.Process, domain.AuthProcess); err != nil {
			return err
		}
	} else if r.Process != "" {
		return failf(KindInput, "%s takes no process authorization", r.Mode)
	}
	if m, ok := domain.Within(r.Milestones, t.AuthorizedMilestones); !ok {
		return failf(KindGate, "milestone %s is not in authorized_milestones", m)
	}
	return nil
}

// StartRun opens a run within its authorizations. Without milestones it takes
// those of the development authorization. A stopped run is ended by the new one.
func StartRun(root string, r domain.Run, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	return write(filepath.Clean(root), in, expectRevision, func(t *domain.Tracker) error {
		r := r
		r.Agent = strings.TrimSpace(r.Agent)
		if _, ok := domain.Within([]string{r.Mode}, domain.RunModes); !ok || r.Agent == "" {
			return failf(KindInput, "a run needs an agent and a mode (%s)", strings.Join(domain.RunModes, ", "))
		}
		if a := t.AuthorizationByID(r.Development); a != nil && len(r.Milestones) == 0 {
			r.Milestones = append([]string{}, a.Milestones...)
		}
		if err := usable(t, &r); err != nil {
			return err
		}
		id := fmt.Sprintf("R%d", len(t.Process.Runs)+1)
		if open := t.CurrentRun(); open != nil {
			if open.State == domain.RunActive {
				return failf(KindState, "run %s is active: one run at a time", open.ID)
			}
			move(open, domain.RunEnded, "end", r.Agent, "replaced by "+id)
		}
		r.ID, r.PolicyVersion, r.History = id, t.Process.PolicyVersion, nil
		move(&r, domain.RunActive, "start", r.Agent, "")
		t.Process.Runs = append(t.Process.Runs, &r)
		return nil
	})
}

// StopRun suspends the current run, or ends it. A stopped run still holds the
// claims, so agents cannot leave the limits of a run: only a person ends it.
func StopRun(root, by, reason string, end bool, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	by, reason = strings.TrimSpace(by), strings.TrimSpace(reason)
	if by == "" || reason == "" {
		return nil, failf(KindInput, "who stops the run and why are required")
	}
	return write(filepath.Clean(root), in, expectRevision, func(t *domain.Tracker) error {
		r := t.CurrentRun()
		switch {
		case r == nil:
			return failf(KindState, "no run is open")
		case end && domain.SamePerson(by, r.Agent):
			return failf(KindGate, "%s cannot end its own run: stop it, a person ends it", r.Agent)
		case end:
			if err := person(t, by, "ends a run"); err != nil {
				return err
			}
			move(r, domain.RunEnded, "end", by, reason)
		case r.State != domain.RunActive:
			return failf(KindState, "run %s is already stopped", r.ID)
		default:
			move(r, domain.RunStopped, "stop", by, reason)
		}
		return nil
	})
}

// ResumeRun continues a stopped run if its authorizations still hold.
func ResumeRun(root, agent string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	return write(filepath.Clean(root), in, expectRevision, func(t *domain.Tracker) error {
		r := t.CurrentRun()
		if r == nil || r.State != domain.RunStopped {
			return failf(KindState, "no run is stopped")
		}
		if !domain.SamePerson(agent, r.Agent) {
			return failf(KindGate, "run %s belongs to %s", r.ID, r.Agent)
		}
		if err := usable(t, r); err != nil {
			return err
		}
		move(r, domain.RunActive, "resume", r.Agent, "")
		return nil
	})
}

// checkRun refuses a claim that the current run does not cover.
func checkRun(t *domain.Tracker, task *domain.Task, owner string) error {
	if why := domain.HeldByRun(t, task.Milestone, time.Now()); why != "" {
		return failf(KindGate, "%s: %s", task.ID, why)
	}
	if r := t.CurrentRun(); r != nil {
		if a := t.AuthorizationByID(r.Development); domain.SamePerson(owner, a.ApprovedBy) {
			return failf(KindGate, "%s: %s approved the authorization of run %s and cannot work under it", task.ID, owner, r.ID)
		}
	}
	return nil
}
