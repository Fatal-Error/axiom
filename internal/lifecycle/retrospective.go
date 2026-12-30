package lifecycle

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"

	"axiom/internal/domain"
	"axiom/internal/process"
	"axiom/internal/store"
)

// clearRetrospective forgets what was due or recorded: the milestone is closed
// again, or no longer closed.
func clearRetrospective(t *domain.Tracker, milestone string) {
	r := t.ExecutionPolicy.Retrospective
	if r == nil {
		return
	}
	due, recorded := []string{}, []domain.RetroRecord{}
	for _, m := range r.Due {
		if m != milestone {
			due = append(due, m)
		}
	}
	for _, x := range r.Recorded {
		if x.Milestone != milestone {
			recorded = append(recorded, x)
		}
	}
	reopened := []string{}
	for _, m := range r.Reopened {
		if m != milestone {
			reopened = append(reopened, m)
		}
	}
	r.Due, r.Recorded, r.Reopened = due, recorded, reopened
}

// reopenRetrospective is for a gate that is no longer closed. A retrospective not
// concluded keeps holding new plans until the milestone closes again (D014).
func reopenRetrospective(t *domain.Tracker, milestone string) {
	pending := false
	for _, m := range domain.RetrospectivesDue(t) {
		pending = pending || m == milestone
	}
	for _, u := range domain.DecisionsDue(t) {
		pending = pending || u.Milestone == milestone
	}
	keepVotes(t, milestone)
	clearRetrospective(t, milestone)
	if pending {
		r := t.ExecutionPolicy.Retrospective
		r.Reopened = append(r.Reopened, milestone)
	}
}

// keepVotes records as postponed the changes whose vote is not over, so that the
// votes cast stay on record.
func keepVotes(t *domain.Tracker, milestone string) {
	rec, err := record(t, milestone)
	if err != nil || rec.Team == nil {
		return
	}
	for i := range rec.Changes {
		p := &rec.Changes[i]
		if votes := rec.Team.TakeVotes(p.ID); len(votes) > 0 && t.DecisionOn(*rec, p.ID) == nil {
			_ = conclude(t, rec, p, &domain.Decision{By: domain.TeamName, Run: rec.Team.Run, Authorization: t.RunByID(rec.Team.Run).Development, Rule: rec.Team.Rule,
				Votes: votes, Outcome: domain.OutcomePostponed, Reason: "the gate was reopened before the vote was over"})
		}
	}
}

// RecordRetrospective checks the plan of a closed milestone and binds it to the
// tracker: new plans start once each proposal has a decision. It applies none. Who
// recorded proposals is an agent, unless it was a person.
func RecordRetrospective(root, milestone, by string, person bool, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	root = filepath.Clean(root)
	if by = strings.TrimSpace(by); by == "" {
		return nil, failf(KindInput, "who ran the retrospective is required")
	}
	return write(root, in, expectRevision, func(t *domain.Tracker) error {
		if t.ExecutionPolicy.Retrospective == nil {
			return failf(KindState, `retrospectives are not enabled: add "retrospective": {} to execution_policy in tasks.json`)
		}
		if gate := findTask(t, t.ExecutionPolicy.Gates[milestone]); gate == nil || gate.Status != "DONE" {
			return failf(KindState, "the gate of milestone %q is not DONE: an interim retrospective is checked, not recorded", milestone)
		}
		for _, x := range t.ExecutionPolicy.Retrospective.Recorded {
			if x.Milestone == milestone {
				return failf(KindState, "the retrospective of milestone %q is already recorded: its proposals are decided, not replaced", milestone)
			}
		}
		p, raw, errs, err := process.Check(root, milestone, false)
		if errors.Is(err, process.ErrInput) {
			return failf(KindInput, "%v", err)
		}
		if err != nil {
			return err
		}
		if len(errs) > 0 {
			return failf(KindGate, "the plan is not acceptable: %v", errs)
		}
		sum := sha256.Sum256(raw)
		clearRetrospective(t, milestone)
		r := t.ExecutionPolicy.Retrospective
		rec := domain.RetroRecord{Milestone: milestone, Plan: process.PlanPath(milestone, false), SHA256: hex.EncodeToString(sum[:]), By: by, At: now(), Changes: p.Proposals()}
		if len(rec.Changes) > 0 {
			rec.Metrics, rec.Acceptance = p.Measured(), p.Acceptance
			if !person {
				domain.DeclareAgents(t, by)
			}
		}
		r.Recorded = append(r.Recorded, rec)
		return nil
	})
}
