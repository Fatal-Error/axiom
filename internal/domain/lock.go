package domain

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

// SkillPin fixes one skill, or the workflow, to the content that was approved.
type SkillPin struct {
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
}

// SkillTask is what the plan says about the skills of one task: the settings of
// the owner and, while it is not DONE, the skills approved for it.
type SkillTask struct {
	Stack     string `json:"stack,omitempty"`    // instead of the stack of the lock
	Required  bool   `json:"required,omitempty"` // no generic fallback
	Implement string `json:"implement,omitempty"`
	Review    string `json:"review,omitempty"`
}

// SkillApproval records who approved a Macro lock. A Micro lock has none: the
// plan fingerprint covers it.
type SkillApproval struct { // also of a Micro plan
	By          string `json:"by"`
	At          string `json:"at"`
	Fingerprint string `json:"fingerprint"`
	Identity    string `json:"identity,omitempty"`
}

// SkillLock binds the plan to the skills and the workflow its tasks use.
type SkillLock struct {
	Workflow SkillPin             `json:"workflow"`
	Stack    string               `json:"stack,omitempty"`
	Skills   map[string]SkillPin  `json:"skills"`
	Tasks    map[string]SkillTask `json:"tasks,omitempty"`
	Approval *SkillApproval       `json:"approval,omitempty"`
}

// SkillUse is a skill resolved for a role of a task, recorded at claim.
type SkillUse struct {
	Role     string `json:"role"`
	ID       string `json:"id"`
	Version  string `json:"version"`
	SHA256   string `json:"sha256"`
	Fallback bool   `json:"fallback,omitempty"`
	Reason   string `json:"reason"`
}

// Fingerprint is what the owner approves in Macro: the lock without its approval.
func (l *SkillLock) Fingerprint() string {
	c := *l
	c.Approval = nil
	v, err := generic(c)
	if err != nil {
		panic(err) // strings, booleans and maps of them always encode
	}
	var buf bytes.Buffer
	pyDump(&buf, v)
	sum := sha256.Sum256(buf.Bytes())
	return hex.EncodeToString(sum[:])
}

// Finding is one structured result of a review (D007).
type Finding struct {
	Task     string `json:"task,omitempty"` // input only: the task it belongs to
	ID       string `json:"id"`
	Severity string `json:"severity"`
	Blocking bool   `json:"blocking"`
	Category string `json:"category"`
	Phase    string `json:"phase"` // where the defect was introduced
	Summary  string `json:"summary"`
}

// FindingPhases are the phases a finding can come from.
var FindingPhases = []string{"requirements", "design", "implementation", "verification", "documentation"}

var (
	categoryRe = regexp.MustCompile(`^[a-z][a-z-]{1,39}$`)
	sha256Re   = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// CheckFindings validates the findings of one review of one task.
func CheckFindings(findings []Finding, result string) error {
	seen := map[string]bool{}
	for _, f := range findings {
		switch {
		case f.ID == "" || seen[f.ID]:
			return fmt.Errorf("finding %q: id missing or repeated", f.ID)
		case !containsString([]string{"P0", "P1", "P2", "P3"}, f.Severity):
			return fmt.Errorf("finding %s: severity must be P0, P1, P2 or P3", f.ID)
		case !categoryRe.MatchString(f.Category):
			return fmt.Errorf("finding %s: category must be a lowercase word such as correctness or contract", f.ID)
		case !containsString(FindingPhases, f.Phase):
			return fmt.Errorf("finding %s: phase must be one of %s", f.ID, strings.Join(FindingPhases, ", "))
		case strings.TrimSpace(f.Summary) == "":
			return fmt.Errorf("finding %s: summary missing", f.ID)
		case (f.Severity == "P0" || f.Severity == "P1") && !f.Blocking, f.Severity == "P3" && f.Blocking:
			return fmt.Errorf("finding %s: P0 and P1 are always blocking, P3 never", f.ID)
		case f.Blocking && result != "CHANGES_REQUESTED":
			return fmt.Errorf("finding %s is blocking: the result cannot be %s", f.ID, result)
		}
		seen[f.ID] = true
	}
	return nil
}

// validateGovernance checks the optional fields of M7; without them it finds nothing.
func validateGovernance(t *Tracker, micro bool, err func(code, msg string)) {
	lock := t.ExecutionPolicy.Skills
	if lock != nil {
		byID := t.TaskByID()
		pin := func(name string, p SkillPin) {
			if p.Version == "" || !sha256Re.MatchString(p.SHA256) {
				err("lock.invalid", name+": version or sha256 missing or malformed in execution_policy.skills")
			}
		}
		pin("workflow", lock.Workflow)
		for _, id := range sortedKeys(lock.Skills) {
			pin(id, lock.Skills[id])
		}
		for _, id := range sortedKeys(lock.Tasks) {
			if byID[id] == nil {
				err("lock.invalid", id+": unknown task in execution_policy.skills")
			}
			for _, used := range []string{lock.Tasks[id].Implement, lock.Tasks[id].Review} {
				if _, known := lock.Skills[used]; used != "" && !known {
					err("lock.invalid", fmt.Sprintf("%s: %s is not among the locked skills", id, used))
				}
			}
		}
		switch a := lock.Approval; {
		case a != nil && !knownIdentity(a.Identity):
			err("lock.invalid", "the identity of who approved the lock is not one Axiom records")
		case micro && a != nil:
			err("lock.not_approved", "a Micro lock is approved with the plan, not on its own")
		case !micro && (a == nil || a.By == "" || a.Fingerprint != lock.Fingerprint()):
			err("lock.not_approved", "execution_policy.skills differs from what the owner approved: `axiom skills lock`")
		}
	}
	for _, task := range t.Tasks {
		if lock == nil && task.Skills != nil && isActive(task.Status) {
			err("lock.missing", task.ID+": claimed under a skill lock that is no longer in execution_policy")
		}
		for _, ac := range task.AcceptanceCriteria {
			if ac.EvidenceType != "" && !ValidEvidenceType(ac.EvidenceType) {
				err("evidence.type_unknown", fmt.Sprintf("%s: unknown evidence type %q", ac.ID, ac.EvidenceType))
			}
		}
		for _, x := range task.Evidence {
			if x.Type != "" && !ValidEvidenceType(x.Type) {
				err("evidence.type_unknown", fmt.Sprintf("%s: unknown evidence type %q", x.AcceptanceID, x.Type))
			}
		}
		if task.Review != nil {
			if e := CheckFindings(task.Review.Findings, task.Review.Result); e != nil {
				err("review.findings", task.ID+": "+e.Error())
			}
		}
	}
}
