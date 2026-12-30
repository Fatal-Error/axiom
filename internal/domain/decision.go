package domain

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Outcomes of a proposed process change (AXI-036).
const (
	OutcomeApplied   = "applied"
	OutcomeRefused   = "refused"
	OutcomePostponed = "postponed" // decided for now: it may be decided again
)

// Criterion compares a metric with a value.
type Criterion struct {
	Metric string   `json:"metric"`
	Op     string   `json:"op"` // <= or >=
	Value  *float64 `json:"value"`
}

// Decision is what was decided on one change of a recorded retrospective.
type Decision struct {
	ID            string          `json:"id"`
	Milestone     string          `json:"milestone"`
	PlanSHA256    string          `json:"plan_sha256"`
	Change        string          `json:"change"`
	ProposedBy    string          `json:"proposed_by"` // who recorded the retrospective
	Outcome       string          `json:"outcome"`
	By            string          `json:"by"`
	Reason        string          `json:"reason"`
	At            string          `json:"at"`
	Run           string          `json:"run,omitempty"` // decided by an adaptive run
	Authorization string          `json:"authorization,omitempty"`
	Before        json.RawMessage `json:"before,omitempty"`
	After         json.RawMessage `json:"after,omitempty"`
	Tasks         []TaskChange    `json:"tasks,omitempty"` // changed by Axiom
	Metrics       []MetricValue   `json:"metrics,omitempty"`
	PolicyVersion int             `json:"policy_version"` // in force after the decision
	Rollback      *Rollback       `json:"rollback,omitempty"`
}

type TaskChange struct {
	ID        string `json:"id"`
	From      string `json:"from"`
	To        string `json:"to"`
	Rationale string `json:"rationale"` // the one before
}

type MetricValue struct {
	ID    string   `json:"id"`
	Value *float64 `json:"value"` // null: missing
}

type Rollback struct {
	By            string   `json:"by"`
	Reason        string   `json:"reason"`
	At            string   `json:"at"`
	Restored      []string `json:"restored"`
	Kept          []string `json:"kept"` // started, or changed again since
	PolicyVersion int      `json:"policy_version"`
}

// Started reports whether a task was ever claimed.
func (t *Task) Started() bool {
	return t.Status != "TODO" || t.Attempt > 0 || len(t.PreviousAttempts) > 0
}

// Class is the category and risk of a task, "" when it has none.
func (t *Task) Class() string {
	if t.Category == "" {
		return ""
	}
	return t.Category + "/" + t.Risk
}

// DecisionOn is the last decision on a change of a recorded plan, or nil.
func (t *Tracker) DecisionOn(rec RetroRecord, change string) (last *Decision) {
	if t.Process != nil {
		for _, d := range t.Process.Decisions {
			if d != nil && d.Milestone == rec.Milestone && d.PlanSHA256 == rec.SHA256 && d.Change == change {
				last = d
			}
		}
	}
	return last
}

// Undecided is a proposal of a recorded retrospective that waits for a decision.
type Undecided struct {
	Milestone string `json:"milestone"`
	Change    string `json:"change"`
}

// DecisionsDue lists the proposals that hold new plans (D014).
func DecisionsDue(t *Tracker) []Undecided {
	var out []Undecided
	if r := t.ExecutionPolicy.Retrospective; r != nil {
		for _, rec := range r.Recorded {
			for _, c := range rec.Changes {
				if t.DecisionOn(rec, c) == nil {
					out = append(out, Undecided{rec.Milestone, c})
				}
			}
		}
	}
	return out
}

// NewPlansHeld says why no new plan may start, "" when one may.
func NewPlansHeld(t *Tracker) string {
	if due := RetrospectivesDue(t); len(due) > 0 {
		return fmt.Sprintf("the retrospective of milestone %s is due: run the milestone-retrospective skill and `axiom retrospective record` it first", due[0])
	}
	if due := DecisionsDue(t); len(due) > 0 {
		return fmt.Sprintf("the retrospective of milestone %s proposes %s, which has no decision yet: `axiom retrospective approve|refuse|postpone`", due[0].Milestone, due[0].Change)
	}
	if r := t.ExecutionPolicy.Retrospective; r != nil && len(r.Reopened) > 0 {
		return fmt.Sprintf("the gate of milestone %s was reopened before its retrospective was concluded: close it again first", r.Reopened[0])
	}
	return ""
}

// IsAgent reports whether a name belongs to somebody who works under an
// authorization or proposed a process change: they decide nothing in the place
// of a person, not even for each other.
func IsAgent(t *Tracker, name string) bool {
	if r := t.ExecutionPolicy.Retrospective; r != nil {
		for _, rec := range r.Recorded {
			if SamePerson(name, rec.By) {
				return true
			}
		}
	}
	if t.Process != nil {
		for _, a := range t.Process.Authorizations {
			if a != nil && SamePerson(name, a.Agent) {
				return true
			}
		}
		for _, d := range t.Process.Decisions {
			if d != nil && SamePerson(name, d.ProposedBy) {
				return true
			}
		}
	}
	return false
}

func validateDecisions(p *Process, bad func(format string, a ...interface{})) {
	for i, d := range p.Decisions {
		if d == nil || d.ID != fmt.Sprintf("C%d", i+1) {
			bad("decision %d must have id C%d", i+1, i+1)
			continue
		}
		known := d.Outcome == OutcomeApplied || d.Outcome == OutcomeRefused || d.Outcome == OutcomePostponed
		if !known || d.Milestone == "" || len(d.PlanSHA256) != 64 || d.Change == "" || d.ProposedBy == "" || strings.TrimSpace(d.By) == "" || strings.TrimSpace(d.Reason) == "" || d.At == "" || d.PolicyVersion < 1 || d.PolicyVersion > p.PolicyVersion {
			bad("decision %s is incomplete", d.ID)
		}
		if (d.Run == "") != (d.Authorization == "") || d.Run != "" && d.Outcome != OutcomeApplied {
			bad("decision %s: a run decides only by applying, under its authorization", d.ID)
		}
		if d.Rollback != nil && (d.Outcome != OutcomeApplied || len(d.Tasks) == 0) {
			bad("decision %s has nothing to roll back", d.ID)
		}
	}
}
