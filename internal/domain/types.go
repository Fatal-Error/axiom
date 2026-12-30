package domain

const SchemaVersion = 2

type AcceptanceCriterion struct {
	ID           string `json:"id"`
	Description  string `json:"description"`
	EvidenceType string `json:"evidence_type,omitempty"` // a PASS must be of this type
}

type Evidence struct {
	AcceptanceID string `json:"acceptance_id"`
	Artifact     string `json:"artifact"`
	Result       string `json:"result"`
	HeadSHA      string `json:"head_sha"`
	Type         string `json:"type,omitempty"`
	SHA256       string `json:"sha256,omitempty"` // Micro: uncommitted evidence under .axiom/evidence/
}

type Review struct {
	Type       string    `json:"type"`
	Block      string    `json:"block"`
	Reviewer   string    `json:"reviewer"`
	Result     string    `json:"result"`
	HeadSHA    string    `json:"head_sha"`
	Summary    string    `json:"summary"`
	ReviewedAt string    `json:"reviewed_at"`
	Findings   []Finding `json:"findings,omitempty"`
}

type Blocker struct {
	Reason           string `json:"reason"`
	Owner            string `json:"owner"`
	UnblockCondition string `json:"unblock_condition"`
	ContinueWith     string `json:"continue_with,omitempty"`
	Since            string `json:"since"`
}

type PreviousAttempt struct {
	Attempt  int        `json:"attempt"`
	ClaimID  *string    `json:"claim_id"`
	Status   string     `json:"status"`
	HeadSHA  *string    `json:"head_sha"`
	Review   *Review    `json:"review"`
	Evidence []Evidence `json:"evidence"`
	Reason   string     `json:"reason"`
	At       string     `json:"at"`
	Skills   []SkillUse `json:"skills,omitempty"`
}

type Task struct {
	ID                 string                `json:"id"`
	Milestone          string                `json:"milestone"`
	Title              string                `json:"title"`
	Priority           string                `json:"priority"`
	Dependencies       []string              `json:"dependencies"`
	Specification      string                `json:"specification"`
	Deliverable        string                `json:"deliverable"`
	AcceptanceCriteria []AcceptanceCriterion `json:"acceptance_criteria"`
	ExecutionMode      *string               `json:"execution_mode"`
	ModeRationale      *string               `json:"mode_rationale"`
	ReviewBlock        *string               `json:"review_block"`
	Category           string                `json:"category,omitempty"` // with risk: the class a process change is about
	Risk               string                `json:"risk,omitempty"`     // low, medium or high
	Status             string                `json:"status"`
	Attempt            int                   `json:"attempt"`
	Evidence           []Evidence            `json:"evidence"`
	Owner              *string               `json:"owner"`
	ClaimID            *string               `json:"claim_id"`
	Branch             *string               `json:"branch"`
	Worktree           *string               `json:"worktree"`
	BaseSHA            *string               `json:"base_sha"`
	HeadSHA            *string               `json:"head_sha"`
	IntegratedSHA      *string               `json:"integrated_sha"`
	ClaimedAt          *string               `json:"claimed_at"`
	UpdatedAt          *string               `json:"updated_at"`
	Review             *Review               `json:"review"`
	Blocker            *Blocker              `json:"blocker"`
	PreviousAttempts   []PreviousAttempt     `json:"previous_attempts,omitempty"`
	Skills             []SkillUse            `json:"skills,omitempty"` // resolved at claim under the lock
}

type Milestone struct {
	ID        string `json:"id"`
	TaskCount int    `json:"task_count"`
}

type ExecutionPolicy struct {
	InitialTask              *string           `json:"initial_task"`
	PriorityOrder            []string          `json:"priority_order"`
	DependencyRequiredStatus string            `json:"dependency_required_status"`
	ReviewPolicy             map[string]string `json:"review_policy"`
	ReleaseApprovalRequired  bool              `json:"release_approval_required"`
	ReleaseTask              *string           `json:"release_task"`
	Protocol                 string            `json:"protocol"`
	ProtocolVersion          int               `json:"protocol_version"`
	DefaultAgentTopology     string            `json:"default_agent_topology"`
	ProvisionalStart         string            `json:"provisional_start"`
	MaxOpenBlocks            int               `json:"max_open_blocks"`
	Gates                    map[string]string `json:"gates"`
	IntegrationBranch        string            `json:"integration_branch"`
	Skills                   *SkillLock        `json:"skills,omitempty"`
	Retrospective            *Retrospectives   `json:"retrospective,omitempty"` // nil: not enabled
}

// Retrospectives tracks the retrospective of each milestone. Closing a gate adds
// the milestone to Due; recording its plan moves it to Recorded.
type Retrospectives struct {
	MaxAgents int           `json:"max_agents,omitempty"` // of a team; 0: DefaultMaxAgents
	Rule      string        `json:"rule,omitempty"`       // of a vote; "": RulePlurality
	Due       []string      `json:"due,omitempty"`
	Recorded  []RetroRecord `json:"recorded,omitempty"`
	Reopened  []string      `json:"reopened,omitempty"` // gate reopened before the retrospective was concluded
}

// RetroRecord binds a milestone to the exact plan that was checked.
type RetroRecord struct {
	Milestone string `json:"milestone"`
	Plan      string `json:"plan"`
	SHA256    string `json:"sha256"`
	By        string `json:"by"`
	At        string `json:"at"`

	// What was proposed and measured, so that a choice does not need the plan.
	Changes    []Proposal    `json:"changes,omitempty"` // each needs a decision (D014)
	Metrics    []MetricValue `json:"metrics,omitempty"`
	Acceptance []Criterion   `json:"acceptance,omitempty"`
	Team       *Team         `json:"team,omitempty"` // convened by an autopilot run (D015)
}

type Tracker struct {
	SchemaVersion         int             `json:"schema_version"`
	Project               string          `json:"project"`
	Revision              int             `json:"revision"`
	RequirementsSource    string          `json:"requirements_source"`
	RequirementsSHA256    string          `json:"requirements_sha256"`
	StateOwner            string          `json:"state_owner"`
	AllowedStatuses       []string        `json:"allowed_statuses"`
	AuthorizedMilestones  []string        `json:"authorized_milestones"`
	AuthorizedPeople      []string        `json:"authorized_people,omitzero"` // who decides as a person; nil before 0.3.0
	Approval              *SkillApproval  `json:"approval,omitempty"`         // Micro, next to a list of people: who approved the plan
	PostReleaseMilestones []string        `json:"post_release_milestones"`
	ExecutionPolicy       ExecutionPolicy `json:"execution_policy"`
	Milestones            []Milestone     `json:"milestones"`
	Tasks                 []*Task         `json:"tasks"`
	Process               *Process        `json:"process,omitempty"` // delegations and runs (AXI-035)
}

func (t *Tracker) TaskByID() map[string]*Task {
	out := make(map[string]*Task, len(t.Tasks))
	for _, task := range t.Tasks {
		if task == nil || task.ID == "" {
			continue
		}
		out[task.ID] = task
	}
	return out
}
