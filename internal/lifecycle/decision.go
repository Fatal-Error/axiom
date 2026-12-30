package lifecycle

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"axiom/internal/domain"
	"axiom/internal/process"
	"axiom/internal/store"
)

// Decide records what a person decided on a proposed change. A recalibration
// that is approved is carried out here; any other change is carried out by a
// person, and the reason says where. Only approving needs the plan: a proposal
// whose file was lost can still be refused or postponed.
func Decide(root, milestone, change, outcome, by, reason string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	return decide(root, milestone, change, outcome, by, reason, expectRevision, in, func(t *domain.Tracker, rec domain.RetroRecord, p *process.ProcessImprovementPlan, d *domain.Decision, rc *process.Recalibration) error {
		if domain.IsAgent(t, by) {
			return failf(KindGate, "%s proposed the change or works under an authorization: a person decides, or an adaptive run applies it", by)
		}
		if p != nil {
			d.Metrics = p.Values(p.Acceptance)
		}
		return nil
	})
}

// ApplyChange lets the active adaptive run carry out a change within the limits
// of its process authorization. When one does not hold the proposal stays pending.
func ApplyChange(root, milestone, change, agent, reason string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	return decide(root, milestone, change, domain.OutcomeApplied, agent, reason, expectRevision, in, func(t *domain.Tracker, rec domain.RetroRecord, p *process.ProcessImprovementPlan, d *domain.Decision, rc *process.Recalibration) error {
		pending := func(format string, a ...interface{}) error {
			return failf(KindGate, "%s stays pending: "+format, append([]interface{}{change}, a...)...)
		}
		r := t.CurrentRun()
		if r == nil || r.Mode != domain.ModeAdaptive {
			return pending("no adaptive run is open")
		}
		if why := domain.RunProblem(t, time.Now()); why != "" {
			return pending("%s", why)
		}
		if !domain.SamePerson(agent, r.Agent) {
			return pending("run %s belongs to %s", r.ID, r.Agent)
		}
		a := t.AuthorizationByID(r.Process)
		if why := a.Problem(t, time.Now()); why != "" {
			return pending("%s", why)
		}
		if rc == nil {
			return pending("an adaptive run applies only a %s", process.RecalibrationKind)
		}
		if _, ok := domain.Within([]string{rc.Kind}, a.Changes); !ok {
			return pending("authorization %s does not allow %s", a.ID, rc.Kind)
		}
		if _, ok := domain.Within([]string{rc.Category + "/" + rc.Risk}, a.Classes); !ok {
			return pending("authorization %s does not cover the class %s/%s", a.ID, rc.Category, rc.Risk)
		}
		if rc.To == "STANDARD" && rc.Risk != "low" {
			return pending("only a person lowers the review of %s risk tasks", rc.Risk)
		}
		if by := settledByPerson(t, milestone, change, rc); by != "" {
			return pending("%s already decided otherwise on this change or its tasks: a person decides", by)
		}
		worse := len(p.Required) > 0
		for _, u := range domain.DecisionsDue(t) {
			worse = worse || u.Change == process.RestoreID
		}
		if rc.To == "STANDARD" && worse {
			return pending("quality got worse: only a person lowers reviews now")
		}
		if why := p.Unmet(a.Criteria); why != "" {
			return pending("%s", why)
		}
		for _, id := range rc.Tasks {
			if task := findTask(t, id); task != nil {
				if _, ok := domain.Within([]string{task.Milestone}, r.Milestones); !ok {
					return pending("%s is outside the scope of run %s", id, r.ID)
				}
			}
		}
		d.Run, d.Authorization, d.Metrics = r.ID, a.ID, p.Values(a.Criteria)
		return nil
	})
}

// settledByPerson returns who refused, postponed or rolled back this change, or
// the same move of one of its tasks, in this retrospective or an earlier one.
func settledByPerson(t *domain.Tracker, milestone, change string, rc *process.Recalibration) string {
	for _, d := range t.Process.Decisions {
		by := ""
		if d.Outcome != domain.OutcomeApplied {
			by = d.By
		} else if d.Rollback != nil && !domain.IsAgent(t, d.Rollback.By) {
			by = d.Rollback.By
		}
		if by == "" {
			continue
		}
		if d.Milestone == milestone && d.Change == change {
			return by
		}
		if old, _ := (process.Change{Proposed: d.After}).Recalibration(); old != nil && old.To == rc.To {
			for _, id := range old.Tasks {
				if _, ok := domain.Within([]string{id}, rc.Tasks); ok {
					return by
				}
			}
		}
	}
	return ""
}

type allow func(t *domain.Tracker, rec domain.RetroRecord, p *process.ProcessImprovementPlan, d *domain.Decision, rc *process.Recalibration) error

func decide(root, milestone, change, outcome, by, reason string, expectRevision *int, in []store.Scope, check allow) (*domain.Tracker, error) {
	root, by, reason = filepath.Clean(root), strings.TrimSpace(by), strings.TrimSpace(reason)
	if by == "" || reason == "" {
		return nil, failf(KindInput, "who decides and why are required")
	}
	return write(root, in, expectRevision, func(t *domain.Tracker) error {
		var rec *domain.RetroRecord
		if r := t.ExecutionPolicy.Retrospective; r != nil {
			for i := range r.Recorded {
				if r.Recorded[i].Milestone == milestone {
					rec = &r.Recorded[i]
				}
			}
		}
		if rec == nil {
			return failf(KindState, "no retrospective of milestone %q is recorded", milestone)
		}
		if _, ok := domain.Within([]string{change}, rec.Changes); !ok {
			return failf(KindInput, "the recorded plan of %s has no change %q", milestone, change)
		}
		if old := t.DecisionOn(*rec, change); old != nil && old.Outcome != domain.OutcomePostponed {
			return failf(KindState, "%s was already %s (%s)", change, old.Outcome, old.ID)
		}
		p, c, err := recordedChange(root, rec, change)
		if err != nil {
			if outcome == domain.OutcomeApplied {
				return err
			}
			p, c = nil, &process.Change{}
		}
		rc, err := c.Recalibration()
		if err != nil {
			return failf(KindInput, "%s: %v", change, err)
		}
		if t.Process == nil {
			t.Process = &domain.Process{PolicyVersion: 1}
		}
		d := &domain.Decision{ID: fmt.Sprintf("C%d", len(t.Process.Decisions)+1), Milestone: milestone, PlanSHA256: rec.SHA256, Change: change, ProposedBy: rec.By,
			Outcome: outcome, By: by, Reason: reason, At: now(), Before: c.Current, After: c.Proposed}
		if err := check(t, *rec, p, d, rc); err != nil {
			return err
		}
		if outcome == domain.OutcomeApplied {
			if rc != nil {
				if err := recalibrate(t, d, rc); err != nil {
					return err
				}
			}
			t.Process.PolicyVersion++
		}
		d.PolicyVersion = t.Process.PolicyVersion
		t.Process.Decisions = append(t.Process.Decisions, d)
		return nil
	})
}

// recordedChange reads a change from the plan, if it still is the recorded one.
func recordedChange(root string, rec *domain.RetroRecord, change string) (*process.ProcessImprovementPlan, *process.Change, error) {
	p, raw, err := process.ReadPlan(root, rec.Milestone, false)
	if errors.Is(err, process.ErrInput) {
		return nil, nil, failf(KindInput, "%v", err)
	}
	if err != nil {
		return nil, nil, err
	}
	if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != rec.SHA256 {
		return nil, nil, failf(KindGate, "%s is not the plan that was recorded: restore it from Git", rec.Plan)
	}
	for _, c := range p.Proposals() {
		if c.ID == change {
			return p, &c, nil
		}
	}
	return nil, nil, failf(KindInput, "the plan of %s has no change %q", rec.Milestone, change)
}

func marked(rationale, id, from, to string) string {
	return fmt.Sprintf("%s [%s: %s to %s]", rationale, id, from, to)
}

// recalibrate changes the review level of the named tasks, all or none. These
// limits hold for everybody.
func recalibrate(t *domain.Tracker, d *domain.Decision, rc *process.Recalibration) error {
	gates := map[string]bool{}
	for _, id := range t.ExecutionPolicy.Gates {
		gates[id] = true
	}
	for _, id := range rc.Tasks {
		task := findTask(t, id)
		switch {
		case task == nil:
			return failf(KindInput, "%s: unknown task %q", d.Change, id)
		case gates[id]:
			return failf(KindGate, "%s: %s is a gate", d.Change, id)
		case task.Started():
			return failf(KindGate, "%s: %s has already started", d.Change, id)
		case task.Class() != rc.Category+"/"+rc.Risk:
			return failf(KindGate, "%s: %s is not of class %s/%s", d.Change, id, rc.Category, rc.Risk)
		case task.ExecutionMode == nil || *task.ExecutionMode != rc.From: // listed twice, too
			return failf(KindGate, "%s: %s is not %s", d.Change, id, rc.From)
		}
		old := ""
		if task.ModeRationale != nil {
			old = *task.ModeRationale
		}
		d.Tasks = append(d.Tasks, domain.TaskChange{ID: id, From: rc.From, To: rc.To, Rationale: old})
		task.ExecutionMode, task.ModeRationale = strPtr(rc.To), strPtr(marked(old, d.ID, rc.From, rc.To))
	}
	return nil
}

// RollbackChange restores the previous level of the tasks of a decision that have
// not started. An agent may only go back to the stricter review.
func RollbackChange(root, id, by, reason string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	root, by, reason = filepath.Clean(root), strings.TrimSpace(by), strings.TrimSpace(reason)
	if by == "" || reason == "" {
		return nil, failf(KindInput, "who rolls back and why are required")
	}
	return write(root, in, expectRevision, func(t *domain.Tracker) error {
		var d *domain.Decision
		if t.Process != nil {
			for _, x := range t.Process.Decisions {
				if x.ID == id {
					d = x
				}
			}
		}
		if d == nil {
			return failf(KindInput, "unknown decision %q", id)
		}
		if d.Rollback != nil || len(d.Tasks) == 0 {
			return failf(KindState, "%s changed no task, or was already rolled back", id)
		}
		back := &domain.Rollback{By: by, Reason: reason, At: now(), Restored: []string{}, Kept: []string{}}
		for _, c := range d.Tasks {
			if c.From != "DEEP" && domain.IsAgent(t, by) {
				return failf(KindGate, "rolling back %s lowers reviews: a person does it", id)
			}
			task := findTask(t, c.ID)
			if task == nil || task.Started() || task.ModeRationale == nil || *task.ModeRationale != marked(c.Rationale, id, c.From, c.To) {
				back.Kept = append(back.Kept, c.ID)
				continue
			}
			task.ExecutionMode, task.ModeRationale = strPtr(c.From), strPtr(c.Rationale)
			back.Restored = append(back.Restored, c.ID)
		}
		if len(back.Restored) == 0 {
			return failf(KindState, "every task of %s has started or changed since: nothing to restore", id)
		}
		t.Process.PolicyVersion++
		back.PolicyVersion = t.Process.PolicyVersion
		d.Rollback = back
		return nil
	})
}
