package domain

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Outcomes of a proposed process change (AXI-036).
const (
	OutcomeApplied   = "applied"
	OutcomeRefused   = "refused"   // the current rules were chosen
	OutcomePostponed = "postponed" // the current rules stay; a person may still choose
)

// Options that every change has, and the one a person writes.
const (
	OptionKeep     = "keep" // the current rules
	OptionProposed = "proposed"
	OptionNew      = "new"
)

// How a team decides (D015).
const (
	RulePlurality = "plurality" // the most voted option; a tie has no winner
	RuleMajority  = "majority"  // more than half of the team
	RuleUnanimity = "unanimity"

	DefaultMaxAgents = 3
	TeamName         = "team" // who decides, in a decision of a team
)

var Rules = []string{RulePlurality, RuleMajority, RuleUnanimity}

// Protected is what only a person changes: an option says what it touches.
var Protected = []string{"gates", "checks", "criteria", "scope"}

// Proposal is a change of a recorded plan, with the options besides keep.
type Proposal struct {
	ID      string          `json:"id"`
	Current json.RawMessage `json:"current"`
	Options []Option        `json:"options"`
}

type Option struct {
	ID          string          `json:"id"`
	Description string          `json:"description,omitempty"`
	Proposed    json.RawMessage `json:"proposed"`
	Touches     *[]string       `json:"touches,omitempty"` // of Protected; nil: not declared
}

// OptionIDs are the possible choices, keep first.
func (p Proposal) OptionIDs() []string {
	out := []string{OptionKeep}
	for _, o := range p.Options {
		out = append(out, o.ID)
	}
	return out
}

// Team votes on the changes of one retrospective, with the rule in force when it
// was convened.
type Team struct {
	Run   string   `json:"run"` // that convened it
	Rule  string   `json:"rule"`
	Seats []string `json:"seats"`           // the ids of its agents
	Votes []Vote   `json:"votes,omitempty"` // on changes without a decision
}

type Vote struct {
	Agent  string `json:"agent"`
	Change string `json:"change"`
	Option string `json:"option"`
	Reason string `json:"reason"`
	At     string `json:"at"`
}

// TeamSettings are the size and the rule of the next team.
func (r *Retrospectives) TeamSettings() (maxAgents int, rule string) {
	maxAgents, rule = r.MaxAgents, r.Rule
	if maxAgents == 0 {
		maxAgents = DefaultMaxAgents
	}
	if rule == "" {
		rule = RulePlurality
	}
	return maxAgents, rule
}

// Winner is the option chosen by the votes of a team, "" when there is none.
func Winner(rule string, votes []Vote) string {
	count := map[string]int{}
	for _, v := range votes {
		count[v.Option]++
	}
	best, tie := "", false
	for option, n := range count {
		switch {
		case best == "" || n > count[best]:
			best, tie = option, false
		case n == count[best]:
			tie = true
		}
	}
	if tie || rule == RuleMajority && 2*count[best] <= len(votes) || rule == RuleUnanimity && count[best] != len(votes) {
		return ""
	}
	return best
}

// Criterion compares a metric with a value.
type Criterion struct {
	Metric string   `json:"metric"`
	Op     string   `json:"op"` // <= or >=
	Value  *float64 `json:"value"`
}

// Values picks the metrics that some criteria are about.
func Values(metrics []MetricValue, criteria []Criterion) []MetricValue {
	out := []MetricValue{}
	for _, c := range criteria {
		v := MetricValue{ID: c.Metric}
		for _, m := range metrics {
			if m.ID == c.Metric {
				v = m
			}
		}
		out = append(out, v)
	}
	return out
}

// Unmet says which criterion the metrics do not show, "" when all hold.
func Unmet(metrics []MetricValue, criteria []Criterion) string {
	for i, m := range Values(metrics, criteria) {
		c := criteria[i]
		switch {
		case c.Value == nil || m.Value == nil:
			return m.ID + " was not measured completely"
		case c.Op == "<=" && *m.Value <= *c.Value, c.Op == ">=" && *m.Value >= *c.Value:
		default:
			return fmt.Sprintf("%s is %v, not %s %v", m.ID, *m.Value, c.Op, *c.Value)
		}
	}
	return ""
}

// Decision is what was decided on one change of a recorded retrospective.
type Decision struct {
	ID            string          `json:"id"`
	Milestone     string          `json:"milestone"`
	PlanSHA256    string          `json:"plan_sha256"`
	Change        string          `json:"change"`
	Outcome       string          `json:"outcome"`
	Option        string          `json:"option,omitempty"`   // "" when postponed
	By            string          `json:"by"`                 // a person, or TeamName
	Identity      string          `json:"identity,omitempty"` // of the person
	Reason        string          `json:"reason"`
	At            string          `json:"at"`
	Run           string          `json:"run,omitempty"` // decided by the team of a run
	Authorization string          `json:"authorization,omitempty"`
	Rule          string          `json:"rule,omitempty"`
	Votes         []Vote          `json:"votes,omitempty"`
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
	Person        bool     `json:"person,omitempty"` // not an agent, when it was done
	Reason        string   `json:"reason"`
	At            string   `json:"at"`
	Restored      []string `json:"restored"`
	Kept          []string `json:"kept"` // started, or changed again since
	PolicyVersion int      `json:"policy_version"`
	Identity      string   `json:"identity,omitempty"` // of the person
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

// TakesPart is the person who made a choice on the retrospective of a milestone,
// "" when nobody did: from then on the rest is theirs (D015).
func (t *Tracker) TakesPart(milestone string) string {
	if t.Process != nil {
		for _, d := range t.Process.Decisions {
			switch {
			case d == nil || d.Milestone != milestone:
			case d.Run == "":
				return d.By
			case d.Rollback != nil && d.Rollback.Person:
				return d.Rollback.By
			}
		}
	}
	return ""
}

// Undecided is a proposal of a recorded retrospective that waits for a choice.
type Undecided struct {
	Milestone string   `json:"milestone"`
	Change    string   `json:"change"`
	Options   []string `json:"options"`
	Waiting   []string `json:"waiting,omitempty"` // agents of the team that have not voted
}

// DecisionsDue lists the proposals that hold new plans (D014).
func DecisionsDue(t *Tracker) []Undecided {
	var out []Undecided
	run := t.CurrentRun()
	voting := run != nil && run.Mode != ModeSupervised
	if r := t.ExecutionPolicy.Retrospective; r != nil {
		for _, rec := range r.Recorded {
			for _, c := range rec.Changes {
				if t.DecisionOn(rec, c.ID) != nil {
					continue
				}
				u := Undecided{Milestone: rec.Milestone, Change: c.ID, Options: c.OptionIDs()}
				if voting && rec.Team != nil && t.TakesPart(rec.Milestone) == "" {
					for _, seat := range rec.Team.Seats {
						if !rec.Team.voted(seat, c.ID) {
							u.Waiting = append(u.Waiting, seat)
						}
					}
				}
				out = append(out, u)
			}
		}
	}
	return out
}

// TakeVotes removes the votes on a change from the team, to record them.
func (team *Team) TakeVotes(change string) (votes []Vote) {
	rest := []Vote{}
	for _, v := range team.Votes {
		if v.Change == change {
			votes = append(votes, v)
		} else {
			rest = append(rest, v)
		}
	}
	team.Votes = rest
	return votes
}

func (team *Team) voted(agent, change string) bool {
	for _, v := range team.Votes {
		if v.Agent == agent && v.Change == change {
			return true
		}
	}
	return false
}

// NewPlansHeld says why no new plan may start, "" when one may.
func NewPlansHeld(t *Tracker) string {
	if due := RetrospectivesDue(t); len(due) > 0 {
		return fmt.Sprintf("the retrospective of milestone %s is due: run the milestone-retrospective skill and `axiom retrospective record` it first", due[0])
	}
	if due := DecisionsDue(t); len(due) > 0 {
		return fmt.Sprintf("the retrospective of milestone %s proposes %s, which has no decision yet: a person chooses (`axiom retrospective choose`), or the team of an autopilot run votes", due[0].Milestone, due[0].Change)
	}
	if r := t.ExecutionPolicy.Retrospective; r != nil && len(r.Reopened) > 0 {
		return fmt.Sprintf("the gate of milestone %s was reopened before its retrospective was concluded: close it again first", r.Reopened[0])
	}
	return ""
}

func validateDecisions(p *Process, bad func(format string, a ...interface{})) {
	for i, d := range p.Decisions {
		if d == nil || d.ID != fmt.Sprintf("C%d", i+1) {
			bad("decision %d must have id C%d", i+1, i+1)
			continue
		}
		known := d.Outcome == OutcomeApplied && d.Option != "" && d.Option != OptionKeep || d.Outcome == OutcomeRefused && d.Option == OptionKeep || d.Outcome == OutcomePostponed && d.Option == ""
		if !known || d.Milestone == "" || len(d.PlanSHA256) != 64 || d.Change == "" || strings.TrimSpace(d.By) == "" || strings.TrimSpace(d.Reason) == "" || d.At == "" || d.PolicyVersion < 1 || d.PolicyVersion > p.PolicyVersion {
			bad("decision %s is incomplete", d.ID)
		}
		if team := d.Run != ""; team != (d.Authorization != "") || team != within([]string{d.Rule}, Rules) || team && (d.By != TeamName || len(d.Votes) == 0) {
			bad("decision %s: a run decides by the votes of a team, under its authorization", d.ID)
		} else if team && d.Option != "" && d.Option != Winner(d.Rule, d.Votes) {
			bad("decision %s is not what the team voted", d.ID)
		}
		if !knownIdentity(d.Identity) || d.Rollback != nil && !knownIdentity(d.Rollback.Identity) {
			bad("decision %s: identity is not one Axiom records", d.ID)
		}
		if d.Rollback != nil && (d.Outcome != OutcomeApplied || len(d.Tasks) == 0) {
			bad("decision %s has nothing to roll back", d.ID)
		}
	}
}
