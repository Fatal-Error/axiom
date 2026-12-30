package lifecycle

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"axiom/internal/domain"
	"axiom/internal/process"
	"axiom/internal/store"
)

// Choice is what a person chooses on a change: one of its options, a new one, or
// nothing for now.
type Choice struct {
	Option   string
	New      string
	Postpone bool
}

// Choose records the choice of a person. Axiom carries out a recalibration; a
// person sees to anything else, and the reason says where.
func Choose(root, milestone, change string, c Choice, by, reason string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	by, reason, c.New = strings.TrimSpace(by), strings.TrimSpace(reason), strings.TrimSpace(c.New)
	if by == "" || reason == "" {
		return nil, failf(KindInput, "who chooses and why are required")
	}
	given := 0
	for _, one := range []bool{c.Option != "", c.New != "", c.Postpone} {
		if one {
			given++
		}
	}
	if given != 1 {
		return nil, failf(KindInput, "give one of: an option, a new one, postpone")
	}
	return write(filepath.Clean(root), in, expectRevision, func(t *domain.Tracker) error {
		rec, p, err := undecided(t, milestone, change)
		if err != nil {
			return err
		}
		if err := person(t, by, "makes a final choice"); err != nil {
			return err
		}
		d := &domain.Decision{By: by, Identity: domain.IdentityDeclared, Reason: reason}
		if rec.Team != nil {
			d.Votes = rec.Team.TakeVotes(change) // cast before the person stepped in
		}
		if c.Postpone {
			d.Outcome = domain.OutcomePostponed
			return conclude(t, rec, p, d)
		}
		o := domain.Option{ID: domain.OptionNew, Proposed: json.RawMessage(c.New)}
		var object map[string]interface{}
		if c.New == "" {
			if o, err = option(p, c.Option); err != nil {
				return err
			}
		} else if json.Unmarshal(o.Proposed, &object) != nil || object == nil {
			o.Proposed, _ = json.Marshal(c.New) // a text
		}
		if err := take(t, p, d, o); err != nil {
			return err
		}
		return conclude(t, rec, p, d)
	})
}

// ConveneTeam gives the open autopilot run a team of max_agents agents, each with
// an id of its own, to vote on the changes of a retrospective.
func ConveneTeam(root, milestone, agent string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	return write(filepath.Clean(root), in, expectRevision, func(t *domain.Tracker) error {
		rec, err := record(t, milestone)
		if err != nil {
			return err
		}
		if err := automatic(t, milestone); err != nil {
			return err
		}
		if r := t.CurrentRun(); !domain.SamePerson(agent, r.Agent) {
			return failf(KindGate, "run %s belongs to %s", r.ID, r.Agent)
		}
		if rec.Team != nil {
			return failf(KindState, "the team of %s is already convened: %s", milestone, strings.Join(rec.Team.Seats, ", "))
		}
		if len(rec.Changes) == 0 {
			return failf(KindState, "the retrospective of %s proposes nothing", milestone)
		}
		n, rule := t.ExecutionPolicy.Retrospective.TeamSettings()
		team := &domain.Team{Run: t.CurrentRun().ID, Rule: rule}
		for i := 1; i <= n; i++ {
			team.Seats = append(team.Seats, fmt.Sprintf("%s-%s-%d", milestone, rec.SHA256[:8], i))
		}
		domain.DeclareAgents(t, team.Seats...)
		rec.Team = team
		return nil
	})
}

// CastVote records the vote of one agent of the team on a change. The last vote
// decides it.
func CastVote(root, milestone, change, agent, choice, reason string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	if reason = strings.TrimSpace(reason); reason == "" {
		return nil, failf(KindInput, "why is required")
	}
	return write(filepath.Clean(root), in, expectRevision, func(t *domain.Tracker) error {
		rec, p, err := undecided(t, milestone, change)
		if err != nil {
			return err
		}
		if err := automatic(t, milestone); err != nil {
			return err
		}
		if d := t.DecisionOn(*rec, change); d != nil {
			return failf(KindState, "%s was already decided by a team (%s): a person may still choose", change, d.ID)
		}
		if rec.Team == nil {
			return failf(KindState, "no team is convened for %s: `axiom retrospective convene`", milestone)
		}
		if _, ok := domain.Within([]string{agent}, rec.Team.Seats); !ok {
			return failf(KindGate, "%q is not an agent of the team (%s)", agent, strings.Join(rec.Team.Seats, ", "))
		}
		for _, v := range rec.Team.Votes {
			if v.Change == change && v.Agent == agent {
				return failf(KindState, "%s already voted on %s", agent, change)
			}
		}
		o, err := option(p, choice)
		if err != nil {
			return err
		}
		if _, err := teamMay(t, rec, p, o); err != nil {
			return err
		}
		votes := append(rec.Team.TakeVotes(change), domain.Vote{Agent: agent, Change: change, Option: o.ID, Reason: reason, At: now()})
		if len(votes) < len(rec.Team.Seats) {
			rec.Team.Votes = append(rec.Team.Votes, votes...)
			return nil
		}
		r := t.CurrentRun()
		d := &domain.Decision{By: domain.TeamName, Run: r.ID, Authorization: r.Development, Rule: rec.Team.Rule, Votes: votes, Outcome: domain.OutcomePostponed}
		won := domain.Winner(d.Rule, votes)
		if won == "" {
			d.Reason = "no option won by " + d.Rule
			return conclude(t, rec, p, d)
		}
		if reserved := reservedOptions(t, rec, p); won == domain.OptionKeep && len(reserved) > 0 {
			d.Reason = fmt.Sprintf("%s won by %s; a person may still adopt %s", won, d.Rule, strings.Join(reserved, ", "))
			return conclude(t, rec, p, d)
		}
		o, _ = option(p, won)
		auth, err := teamMay(t, rec, p, o) // since the first votes a task may have started
		if err == nil {
			d.Authorization, d.Reason = auth, "voted by "+d.Rule
			err = take(t, p, d, o)
		}
		if err != nil {
			d.Outcome, d.Option, d.Reason = domain.OutcomePostponed, "", fmt.Sprintf("%s won by %s, but: %v", won, d.Rule, err)
		}
		return conclude(t, rec, p, d)
	})
}

// Configure changes how the teams convened from now on are made and decide.
func Configure(root string, maxAgents int, rule, by string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	if by = strings.TrimSpace(by); by == "" || maxAgents < 0 || maxAgents == 0 && rule == "" {
		return nil, failf(KindInput, "who decides, and a positive number of agents or a rule, are required")
	}
	if _, ok := domain.Within([]string{rule}, append([]string{""}, domain.Rules...)); !ok {
		return nil, failf(KindInput, "rule must be one of %s", strings.Join(domain.Rules, ", "))
	}
	return write(filepath.Clean(root), in, expectRevision, func(t *domain.Tracker) error {
		r := t.ExecutionPolicy.Retrospective
		if r == nil {
			return failf(KindState, "retrospectives are not enabled")
		}
		if err := person(t, by, "changes the settings"); err != nil {
			return err
		}
		if maxAgents > 0 {
			r.MaxAgents = maxAgents
		}
		if rule != "" {
			r.Rule = rule
		}
		return nil
	})
}

func record(t *domain.Tracker, milestone string) (*domain.RetroRecord, error) {
	if r := t.ExecutionPolicy.Retrospective; r != nil {
		for i := range r.Recorded {
			if r.Recorded[i].Milestone == milestone {
				return &r.Recorded[i], nil
			}
		}
	}
	return nil, failf(KindState, "no retrospective of milestone %q is recorded", milestone)
}

// undecided finds a change on which a choice is still possible.
func undecided(t *domain.Tracker, milestone, change string) (*domain.RetroRecord, *domain.Proposal, error) {
	rec, err := record(t, milestone)
	if err != nil {
		return nil, nil, err
	}
	if old := t.DecisionOn(*rec, change); old != nil && old.Outcome != domain.OutcomePostponed {
		return nil, nil, failf(KindState, "%s was already %s (%s)", change, old.Outcome, old.ID)
	}
	for i := range rec.Changes {
		if rec.Changes[i].ID == change {
			return rec, &rec.Changes[i], nil
		}
	}
	return nil, nil, failf(KindInput, "the recorded plan of %s has no change %q", milestone, change)
}

func option(p *domain.Proposal, id string) (domain.Option, error) {
	if id == domain.OptionKeep {
		return domain.Option{ID: id, Proposed: p.Current}, nil
	}
	for _, o := range p.Options {
		if o.ID == id {
			return o, nil
		}
	}
	return domain.Option{}, failf(KindInput, "%s has no option %q (%s)", p.ID, id, strings.Join(p.OptionIDs(), ", "))
}

// automatic refuses a team where a person chooses (D015).
func automatic(t *domain.Tracker, milestone string) error {
	if by := t.TakesPart(milestone); by != "" {
		return failf(KindGate, "%s takes part in the retrospective of %s: the choices left are theirs", by, milestone)
	}
	if r := t.CurrentRun(); r == nil || r.Mode == domain.ModeSupervised {
		return failf(KindGate, "only an autopilot run decides with a team: a person chooses (`axiom retrospective choose`)")
	}
	if why := domain.HeldByRun(t, milestone, time.Now()); why != "" {
		return failf(KindGate, "%s", why)
	}
	return nil
}

// teamMay says whether a team may adopt an option, and under which authorization:
// never what is protected, nothing outside the run, and what is already running
// only under the process authorization of an adaptive run.
func teamMay(t *domain.Tracker, rec *domain.RetroRecord, p *domain.Proposal, o domain.Option) (string, error) {
	r := t.CurrentRun()
	if o.ID == domain.OptionKeep {
		return r.Development, nil
	}
	no := func(format string, a ...interface{}) (string, error) {
		return "", failf(KindGate, "%s, option %s: "+format, append([]interface{}{p.ID, o.ID}, a...)...)
	}
	rc, err := process.ParseRecalibration(o.Proposed)
	if err != nil {
		return no("%v", err)
	}
	if o.Touches != nil && len(*o.Touches) > 0 {
		return no("only a person changes %s", strings.Join(*o.Touches, ", "))
	}
	if rc == nil {
		if o.Touches == nil {
			return no("it does not say what it touches (%s): a person chooses", strings.Join(domain.Protected, ", "))
		}
		return r.Development, nil
	}
	if err := possible(t, p.ID, rc); err != nil {
		return "", err
	}
	for _, u := range domain.DecisionsDue(t) {
		if u.Change == process.RestoreID && rc.From == "DEEP" {
			return no("quality got worse in %s: %s is decided first", u.Milestone, u.Change)
		}
	}
	auth, started := r.Development, domain.StartedMilestones(t)
	for _, id := range rc.Tasks {
		m := findTask(t, id).Milestone
		if _, ok := domain.Within([]string{m}, r.Milestones); !ok {
			return no("%s is outside the scope of run %s", id, r.ID)
		}
		if started[m] {
			auth = r.Process
		}
	}
	if auth == r.Development {
		return auth, nil
	}
	a := t.AuthorizationByID(auth)
	if a == nil {
		return no("milestones already running keep their rules: only an adaptive run, with a process authorization, changes them")
	}
	if why := a.Problem(t, time.Now()); why != "" {
		return no("%s", why)
	}
	if _, ok := domain.Within([]string{rc.Kind}, a.Changes); !ok {
		return no("authorization %s does not allow %s", a.ID, rc.Kind)
	}
	if _, ok := domain.Within([]string{rc.Category + "/" + rc.Risk}, a.Classes); !ok {
		return no("authorization %s does not cover the class %s/%s", a.ID, rc.Category, rc.Risk)
	}
	if why := domain.Unmet(rec.Metrics, a.Criteria); why != "" {
		return no("authorization %s: %s", a.ID, why)
	}
	return auth, nil
}

// reservedOptions are those a team may not adopt: its vote does not close them
// for a person (D016).
func reservedOptions(t *domain.Tracker, rec *domain.RetroRecord, p *domain.Proposal) (out []string) {
	for _, o := range p.Options {
		if _, err := teamMay(t, rec, p, o); err != nil {
			out = append(out, o.ID)
		}
	}
	return out
}

// take makes an option the decision, and carries it out if Axiom can.
func take(t *domain.Tracker, p *domain.Proposal, d *domain.Decision, o domain.Option) error {
	d.Outcome, d.Option, d.After = domain.OutcomeApplied, o.ID, o.Proposed
	if o.ID == domain.OptionKeep {
		d.Outcome = domain.OutcomeRefused
		return nil
	}
	rc, err := process.ParseRecalibration(o.Proposed)
	if err != nil {
		return failf(KindInput, "%s: %v", p.ID, err)
	}
	if rc == nil {
		return nil
	}
	return possible(t, p.ID, rc)
}

// conclude records a decision; nothing can fail after it changes the tasks.
func conclude(t *domain.Tracker, rec *domain.RetroRecord, p *domain.Proposal, d *domain.Decision) error {
	if t.Process == nil {
		t.Process = &domain.Process{PolicyVersion: 1}
	}
	d.ID, d.Milestone, d.PlanSHA256, d.Change = fmt.Sprintf("C%d", len(t.Process.Decisions)+1), rec.Milestone, rec.SHA256, p.ID
	d.At, d.Before, d.Metrics = now(), p.Current, domain.Values(rec.Metrics, rec.Acceptance)
	if d.Run != "" && d.Authorization == t.RunByID(d.Run).Process {
		d.Metrics = domain.Values(rec.Metrics, t.AuthorizationByID(d.Authorization).Criteria)
	}
	if d.Outcome == domain.OutcomeApplied {
		if rc, _ := process.ParseRecalibration(d.After); rc != nil {
			recalibrate(t, d, rc)
		}
		t.Process.PolicyVersion++
	}
	d.PolicyVersion = t.Process.PolicyVersion
	t.Process.Decisions = append(t.Process.Decisions, d)
	return nil
}

func marked(rationale, id, from, to string) string {
	return fmt.Sprintf("%s [%s: %s to %s]", rationale, id, from, to)
}

// possible checks a recalibration. These limits hold for everybody.
func possible(t *domain.Tracker, change string, rc *process.Recalibration) error {
	gates, seen := map[string]bool{}, map[string]bool{}
	for _, id := range t.ExecutionPolicy.Gates {
		gates[id] = true
	}
	for _, id := range rc.Tasks {
		task := findTask(t, id)
		switch {
		case task == nil:
			return failf(KindInput, "%s: unknown task %q", change, id)
		case seen[id]:
			return failf(KindInput, "%s: %s is listed twice", change, id)
		case gates[id]:
			return failf(KindGate, "%s: %s is a gate", change, id)
		case task.Started():
			return failf(KindGate, "%s: %s has already started", change, id)
		case task.Class() != rc.Category+"/"+rc.Risk:
			return failf(KindGate, "%s: %s is not of class %s/%s", change, id, rc.Category, rc.Risk)
		case task.ExecutionMode == nil || *task.ExecutionMode != rc.From:
			return failf(KindGate, "%s: %s is not %s", change, id, rc.From)
		}
		seen[id] = true
	}
	return nil
}

// recalibrate changes the review level of the named tasks, already checked.
func recalibrate(t *domain.Tracker, d *domain.Decision, rc *process.Recalibration) {
	for _, id := range rc.Tasks {
		task, old := findTask(t, id), ""
		if task.ModeRationale != nil {
			old = *task.ModeRationale
		}
		d.Tasks = append(d.Tasks, domain.TaskChange{ID: id, From: rc.From, To: rc.To, Rationale: old})
		task.ExecutionMode, task.ModeRationale = strPtr(rc.To), strPtr(marked(old, d.ID, rc.From, rc.To))
	}
}

// RollbackChange restores the previous level of the tasks of a decision that have
// not started. Who is not an authorized person may only go back to the stricter
// review.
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
		notPerson := person(t, by, "rolls back to lighter reviews")
		back := &domain.Rollback{By: by, Person: notPerson == nil, Reason: reason, At: now(), Restored: []string{}, Kept: []string{}}
		if back.Person {
			back.Identity = domain.IdentityDeclared
		}
		for _, c := range d.Tasks {
			if c.From != "DEEP" && !back.Person {
				return notPerson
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
