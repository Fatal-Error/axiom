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
	r.Due, r.Recorded = due, recorded
}

// RecordRetrospective checks the plan of a closed milestone and binds it to the
// tracker, which lets new plans start once each
// proposal has a decision. It applies none.
func RecordRetrospective(root, milestone, by string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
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
		changes := []string{}
		for _, c := range append(p.Changes, p.Required...) {
			changes = append(changes, c.ID)
		}
		r.Recorded = append(r.Recorded, domain.RetroRecord{Milestone: milestone, Plan: process.PlanPath(milestone, false),
			SHA256: hex.EncodeToString(sum[:]), By: by, At: now(), Changes: changes})
		return nil
	})
}
