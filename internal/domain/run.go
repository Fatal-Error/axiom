package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Kinds of authorization, run modes and run states (AXI-035).
const (
	AuthDevelopment = "development" // work on milestones without asking at every step
	AuthProcess     = "process"     // change the process within limits

	ModeSupervised = "SUPERVISED"
	ModeAutopilot  = "AUTOPILOT"
	ModeAdaptive   = "ADAPTIVE_AUTOPILOT"

	RunActive  = "ACTIVE"
	RunStopped = "STOPPED" // may be resumed; it still holds every claim
	RunEnded   = "ENDED"
)

// RunModes and ProcessChanges are what an authorization may allow.
var (
	RunModes       = []string{ModeSupervised, ModeAutopilot, ModeAdaptive}
	ProcessChanges = []string{"review_recalibration"}
)

// Process holds the delegations and the runs of the Macro backlog.
type Process struct {
	PolicyVersion  int              `json:"policy_version"`
	Agents         []string         `json:"agents,omitempty"` // names given as agents: they do not act as a person
	Authorizations []*Authorization `json:"authorizations,omitempty"`
	Runs           []*Run           `json:"runs,omitempty"`
	Decisions      []*Decision      `json:"decisions,omitempty"`
}

// Authorization is a delegation from a person to an agent. It never widens
// authorized_milestones.
type Authorization struct {
	ID                 string      `json:"id"`
	Kind               string      `json:"kind"`
	Agent              string      `json:"agent"`
	Milestones         []string    `json:"milestones"`
	Modes              []string    `json:"modes,omitempty"`    // development
	Changes            []string    `json:"changes,omitempty"`  // process
	Classes            []string    `json:"classes,omitempty"`  // process: category/risk
	Criteria           []Criterion `json:"criteria,omitempty"` // process: what the retrospective must show
	ExpiresAt          string      `json:"expires_at,omitempty"`
	RequirementsSHA256 string      `json:"requirements_sha256"` // the plan it was given for
	Fingerprint        string      `json:"fingerprint"`
	ApprovedBy         string      `json:"approved_by"`
	ApprovedAt         string      `json:"approved_at"`
	Identity           string      `json:"identity,omitempty"` // of who approved
	Revoked            *Revocation `json:"revoked,omitempty"`
}

type Revocation struct {
	By     string `json:"by"`
	Reason string `json:"reason"`
	At     string `json:"at"`
}

// Run is a period of work of one agent under an authorization.
type Run struct {
	ID            string     `json:"id"`
	Mode          string     `json:"mode"`
	State         string     `json:"state"`
	Agent         string     `json:"agent"`
	Milestones    []string   `json:"milestones"`
	Development   string     `json:"development_authorization"`
	Process       string     `json:"process_authorization,omitempty"`
	PolicyVersion int        `json:"policy_version"` // when it started
	History       []RunEvent `json:"history"`
}

type RunEvent struct {
	Action string `json:"action"` // start, stop, resume, end
	By     string `json:"by"`
	Reason string `json:"reason,omitempty"`
	At     string `json:"at"`

	Identity string `json:"identity,omitempty"` // of the person who ended it
}

// Digest is the fingerprint a person approves: everything the authorization
// allows, its id included, so that an old approval cannot be used again.
func (a Authorization) Digest() string {
	a.Fingerprint, a.ApprovedBy, a.ApprovedAt, a.Identity, a.Revoked = "", "", "", "", nil
	raw, _ := json.Marshal(a) // strings always encode
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// Problem says why an authorization cannot be used now, "" when it can.
func (a *Authorization) Problem(t *Tracker, now time.Time) string {
	switch end, err := time.Parse(time.RFC3339, a.ExpiresAt); {
	case a.Revoked != nil:
		return fmt.Sprintf("authorization %s was revoked by %s: %s", a.ID, a.Revoked.By, a.Revoked.Reason)
	case a.ExpiresAt != "" && (err != nil || !now.Before(end)):
		return fmt.Sprintf("authorization %s expired at %s", a.ID, a.ExpiresAt)
	case a.RequirementsSHA256 != t.RequirementsSHA256:
		return fmt.Sprintf("the requirements changed after authorization %s", a.ID)
	}
	return ""
}

// SamePerson compares declared names, ignoring case and spacing.
func SamePerson(a, b string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " "))
}

// IsAgent reports whether a name was given as the one of an agent.
func IsAgent(t *Tracker, name string) bool {
	if t.Process != nil {
		for _, a := range t.Process.Agents {
			if SamePerson(name, a) {
				return true
			}
		}
	}
	return false
}

// IdentityDeclared marks a decision of a person whose name was only declared by
// who ran the command. Axiom verifies no identity, so it records nothing else.
const IdentityDeclared = "declared"

func knownIdentity(s string) bool { return s == "" || s == IdentityDeclared } // "" before 0.3.0

// Listed reports whether the owner listed a name among the people who decide.
func Listed(t *Tracker, name string) bool {
	for _, p := range t.AuthorizedPeople {
		if SamePerson(name, p) {
			return true
		}
	}
	return false
}

// WorksHere says why a name cannot decide as a person, "" when nothing is known.
func WorksHere(t *Tracker, name string) string {
	if IsAgent(t, name) {
		return "is in process.agents (if that is wrong, the owner removes the name from tasks.json in an explicit commit)"
	}
	if SamePerson(name, t.StateOwner) {
		return "is the coordinator (state_owner)"
	}
	for _, task := range t.Tasks {
		if task != nil && task.Status != "DONE" && task.Owner != nil && SamePerson(name, *task.Owner) {
			return "works on " + task.ID + ", not finished yet"
		}
	}
	return ""
}

// DeclareAgents remembers names as agents. Only the owner takes one away.
func DeclareAgents(t *Tracker, names ...string) {
	if t.Process == nil {
		t.Process = &Process{PolicyVersion: 1}
	}
	for _, n := range names {
		if !IsAgent(t, n) {
			t.Process.Agents = append(t.Process.Agents, n)
		}
	}
}

// AuthorizationByID returns nil when there is none.
func (t *Tracker) AuthorizationByID(id string) *Authorization {
	if t.Process != nil {
		for _, a := range t.Process.Authorizations {
			if a != nil && a.ID == id {
				return a
			}
		}
	}
	return nil
}

// RunByID returns nil when there is none.
func (t *Tracker) RunByID(id string) *Run {
	if t.Process != nil {
		for _, r := range t.Process.Runs {
			if r != nil && r.ID == id {
				return r
			}
		}
	}
	return nil
}

// CurrentRun is the run that is not ended, or nil.
func (t *Tracker) CurrentRun() *Run {
	if t.Process != nil {
		for _, r := range t.Process.Runs {
			if r != nil && r.State != RunEnded {
				return r
			}
		}
	}
	return nil
}

// RunProblem says why nothing can be claimed under the current run, "" when
// there is no run or it is in order.
func RunProblem(t *Tracker, now time.Time) string {
	r := t.CurrentRun()
	if r == nil {
		return ""
	}
	if r.State != RunActive {
		return fmt.Sprintf("run %s is stopped: resume it, or have a person end it", r.ID)
	}
	a := t.AuthorizationByID(r.Development)
	if a == nil {
		return fmt.Sprintf("run %s has no development authorization", r.ID)
	}
	if p := a.Problem(t, now); p != "" {
		return fmt.Sprintf("run %s: %s", r.ID, p)
	}
	return ""
}

// HeldByRun says why the current run does not let a milestone be claimed.
func HeldByRun(t *Tracker, milestone string, now time.Time) string {
	if p := RunProblem(t, now); p != "" {
		return p
	}
	if r := t.CurrentRun(); r != nil && !containsString(r.Milestones, milestone) {
		return fmt.Sprintf("milestone %s is outside the scope of run %s (%s)", milestone, r.ID, strings.Join(r.Milestones, ", "))
	}
	return ""
}

// RunSummary is what a new session needs first.
type RunSummary struct {
	ID         string   `json:"id"`
	Mode       string   `json:"mode"`
	State      string   `json:"state"`
	Agent      string   `json:"agent"`
	Milestones []string `json:"milestones"`
	Problem    string   `json:"problem,omitempty"`         // no claim is possible
	Process    string   `json:"process_problem,omitempty"` // adaptive: no process change is possible
}

// SummarizeRun returns nil when no run is open.
func SummarizeRun(t *Tracker, now time.Time) *RunSummary {
	r := t.CurrentRun()
	if r == nil {
		return nil
	}
	s := &RunSummary{ID: r.ID, Mode: r.Mode, State: r.State, Agent: r.Agent, Milestones: r.Milestones, Problem: RunProblem(t, now)}
	if a := t.AuthorizationByID(r.Process); a != nil {
		s.Process = a.Problem(t, now)
	}
	return s
}

// Within reports whether all holds every item of list, or the first it does not.
func Within(list, all []string) (outside string, ok bool) {
	for _, x := range list {
		if !containsString(all, x) {
			return x, false
		}
	}
	return "", true
}

func within(list, all []string) bool {
	_, ok := Within(list, all)
	return ok
}

func validatePeople(t *Tracker, micro bool, err func(code, msg string)) {
	if !micro && t.Approval != nil {
		err("approval.invalid", "approval belongs to a Micro plan")
	}
	if micro && t.AuthorizedPeople != nil {
		err("people.invalid", "authorized_people belongs to the Macro backlog")
	}
	for i, p := range t.AuthorizedPeople {
		if strings.TrimSpace(p) == "" || Listed(&Tracker{AuthorizedPeople: t.AuthorizedPeople[:i]}, p) {
			err("people.invalid", fmt.Sprintf("authorized_people: %q is empty or repeated", p))
		}
	}
}

func validateProcess(t *Tracker, micro bool, err func(code, msg string)) {
	p := t.Process
	if p == nil {
		return
	}
	bad := func(format string, a ...interface{}) { err("run.invalid", fmt.Sprintf(format, a...)) }
	if micro {
		bad("a Micro work has no runs or delegations")
		return
	}
	if p.PolicyVersion < 1 {
		bad("process.policy_version must be at least 1")
	}
	for i, a := range p.Authorizations {
		if a == nil || a.ID != fmt.Sprintf("A%d", i+1) {
			bad("authorization %d must have id A%d", i+1, i+1)
			continue
		}
		okKind := a.Kind == AuthDevelopment && len(a.Modes) > 0 && len(a.Changes)+len(a.Classes)+len(a.Criteria) == 0 && within(a.Modes, RunModes) ||
			a.Kind == AuthProcess && len(a.Changes) > 0 && len(a.Classes) > 0 && len(a.Criteria) > 0 && len(a.Modes) == 0 && within(a.Changes, ProcessChanges)
		if !okKind || len(a.Milestones) == 0 || strings.TrimSpace(a.Agent) == "" || strings.TrimSpace(a.ApprovedBy) == "" || a.ApprovedAt == "" {
			bad("authorization %s is incomplete, or allows something unknown", a.ID)
		}
		if !knownIdentity(a.Identity) {
			bad("authorization %s: identity %q is not one Axiom records", a.ID, a.Identity)
		}
		if SamePerson(a.Agent, a.ApprovedBy) {
			bad("authorization %s was approved by its own agent", a.ID)
		}
		if a.Fingerprint != a.Digest() {
			bad("authorization %s is not the one that was approved (fingerprint mismatch)", a.ID)
		}
	}
	validateDecisions(p, bad)
	open := 0
	for i, r := range p.Runs {
		if r == nil || r.ID != fmt.Sprintf("R%d", i+1) {
			bad("run %d must have id R%d", i+1, i+1)
			continue
		}
		switch r.State {
		case RunActive, RunStopped:
			open++
		case RunEnded:
		default:
			bad("run %s: unknown state %q", r.ID, r.State)
		}
		dev, proc := t.AuthorizationByID(r.Development), t.AuthorizationByID(r.Process)
		if dev == nil || dev.Kind != AuthDevelopment || !containsString(dev.Modes, r.Mode) || len(r.Milestones) == 0 || !within(r.Milestones, dev.Milestones) || !SamePerson(r.Agent, dev.Agent) {
			bad("run %s goes beyond its development authorization", r.ID)
		}
		if (r.Mode == ModeAdaptive) != (r.Process != "") || r.Process != "" && (proc == nil || proc.Kind != AuthProcess || !within(r.Milestones, proc.Milestones) || !SamePerson(r.Agent, proc.Agent)) {
			bad("run %s: mode %s and process authorization %q do not agree", r.ID, r.Mode, r.Process)
		}
		if len(r.History) == 0 || r.PolicyVersion < 1 {
			bad("run %s is incomplete", r.ID)
		}
		for _, e := range r.History {
			if !knownIdentity(e.Identity) {
				bad("run %s: identity %q is not one Axiom records", r.ID, e.Identity)
			}
		}
	}
	if open > 1 {
		bad("more than one run is open")
	}
}
