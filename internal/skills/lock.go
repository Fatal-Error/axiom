package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"axiom/internal/domain"
)

// WorkflowPin identifies the steps and contracts of this version of Axiom.
func WorkflowPin() domain.SkillPin {
	type step struct{ Supplied, Needed []ContractRef }
	all := map[string]step{}
	for role, s := range steps {
		all[role] = step{s.supplied, s.needed}
	}
	raw, err := json.Marshal(map[string]interface{}{"version": WorkflowVersion, "contracts": Contracts, "steps": all}) // maps are sorted
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(raw)
	return domain.SkillPin{Version: WorkflowVersion, SHA256: hex.EncodeToString(sum[:])}
}

// TaskRequest is the request for one role of a task as the plan states it: level
// and evidence from the task, stack and required flag from the lock if there is
// one, otherwise the stack of the project.
func TaskRequest(root string, t *domain.Tracker, task *domain.Task, role string) (Request, error) {
	q := Request{Role: role}
	if task.ExecutionMode != nil {
		q.Level = *task.ExecutionMode
	}
	for _, ac := range task.AcceptanceCriteria {
		q.Evidence = append(q.Evidence, ac.EvidenceType)
	}
	lock := t.ExecutionPolicy.Skills
	if lock == nil {
		var err error
		q.Stack, q.StackSource, err = ProjectStack(root)
		return q, err
	}
	own := lock.Tasks[task.ID]
	q.Stack, q.StackSource, q.Required = lock.Stack, "skill lock", own.Required
	if own.Stack != "" {
		q.Stack = own.Stack
	}
	if q.Stack == "" {
		q.StackSource = "none in the skill lock"
	}
	return q, nil
}

// uses resolves both roles of a task from the plan alone, whatever this machine has.
func uses(root string, set *Set, t *domain.Tracker, task *domain.Task) ([]domain.SkillUse, domain.Errors) {
	out := []domain.SkillUse{}
	for _, role := range []string{"implement", "review"} {
		q, err := TaskRequest(root, t, task, role)
		if err != nil {
			return nil, domain.Errors{e("resolve.stack", "%v", err)}
		}
		q.PlanOnly = true
		sel, errs := set.Select(root, q)
		if len(errs) > 0 {
			for i := range errs {
				errs[i].Message = task.ID + ": " + errs[i].Message
			}
			return nil, errs
		}
		out = append(out, domain.SkillUse{Role: role, ID: sel.ID, Version: sel.Version, SHA256: sel.SHA256, Fallback: sel.Fallback, Reason: sel.Reason})
	}
	return out, nil
}

func load(root string) (*Set, domain.Errors) {
	set, errs, err := Load(root)
	if err != nil {
		errs = append(errs, e("skill.source", "%v", err))
	}
	return set, errs
}

// TaskSkills resolves the skills of one task under the lock.
func TaskSkills(root string, t *domain.Tracker, task *domain.Task) ([]domain.SkillUse, domain.Errors) {
	set, errs := load(root)
	if len(errs) > 0 {
		return nil, errs
	}
	return uses(root, set, t, task)
}

// CheckCapabilities verifies that whoever claims the task can run its
// implementation skill here: programs on PATH plus the declared capabilities.
func CheckCapabilities(root string, t *domain.Tracker, task *domain.Task, declared []string) domain.Errors {
	set, errs := load(root)
	if len(errs) > 0 {
		return errs
	}
	q, err := TaskRequest(root, t, task, "implement")
	if err != nil {
		return domain.Errors{e("resolve.stack", "%v", err)}
	}
	q.Capabilities = declared
	_, errs = set.Select(root, q)
	return errs
}

// CheckLock verifies that the skills and the workflow unfinished tasks use are
// the approved ones. No lock, or nothing unfinished: nothing to check.
func CheckLock(root string, t *domain.Tracker) domain.Errors {
	lock := t.ExecutionPolicy.Skills
	open := unfinished(t)
	if lock == nil || len(open) == 0 {
		return nil
	}
	var errs domain.Errors
	if w := WorkflowPin(); w != lock.Workflow {
		errs = append(errs, e("lock.workflow_changed", "the workflow changed since approval (%s, now %s)", describe(lock.Workflow), describe(w)))
	}
	set, serrs := load(root)
	if len(serrs) > 0 {
		return append(errs, serrs...)
	}
	seen := map[string]bool{}
	for _, task := range open {
		used, uerrs := uses(root, set, t, task)
		errs = append(errs, uerrs...)
		for _, u := range used {
			now := domain.SkillPin{Version: u.Version, SHA256: u.SHA256}
			pin, known := lock.Skills[u.ID]
			if seen[u.ID] || known && pin == now {
				continue
			}
			seen[u.ID] = true
			if !known {
				errs = append(errs, e("lock.skill_not_locked", "%s: %s is not in the approved skill lock", task.ID, u.ID))
			} else {
				errs = append(errs, e("lock.skill_changed", "%s changed since approval (%s, now %s)", u.ID, describe(pin), describe(now)))
			}
		}
	}
	return errs
}

// PlanLock builds the lock for the current skills. stack and tasks replace the
// settings of the existing lock when given; a nil task entry removes one.
func PlanLock(root string, t *domain.Tracker, stack *string, tasks map[string]*domain.SkillTask) (*domain.SkillLock, domain.Errors) {
	next := &domain.SkillLock{Workflow: WorkflowPin(), Skills: map[string]domain.SkillPin{}, Tasks: map[string]domain.SkillTask{}}
	if old := t.ExecutionPolicy.Skills; old != nil {
		next.Stack = old.Stack
		for id, x := range old.Tasks {
			next.Tasks[id] = x
		}
	} else if stack == nil {
		s, _, err := ProjectStack(root)
		if err != nil {
			return nil, domain.Errors{e("resolve.stack", "%v", err)}
		}
		next.Stack = s
	}
	if stack != nil {
		next.Stack = *stack
	}
	byID := t.TaskByID()
	for id, x := range tasks {
		if byID[id] == nil {
			return nil, domain.Errors{e("lock.invalid", "unknown task %s", id)}
		}
		delete(next.Tasks, id)
		if x != nil {
			next.Tasks[id] = *x
		}
	}
	set, errs := load(root)
	if len(errs) > 0 {
		return nil, errs
	}
	trial := *t
	trial.ExecutionPolicy.Skills = next
	for _, task := range unfinished(t) {
		used, uerrs := uses(root, set, &trial, task)
		errs = append(errs, uerrs...)
		for _, u := range used {
			next.Skills[u.ID] = domain.SkillPin{Version: u.Version, SHA256: u.SHA256}
		}
	}
	if len(next.Tasks) == 0 {
		next.Tasks = nil // omitted: the same lock always has the same fingerprint
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return next, nil
}

// NeedsReclaim lists active tasks whose recorded skills differ from what the
// lock resolves to now: they were claimed under another plan.
func NeedsReclaim(root string, t *domain.Tracker) []string {
	out := []string{}
	for _, task := range t.Tasks {
		if (task.Status == "IN_PROGRESS" || task.Status == "REVIEW") && len(CheckTask(root, t, task)) > 0 {
			out = append(out, task.ID)
		}
	}
	return out
}

// CheckTask verifies that the skills recorded at claim are the ones the lock
// resolves to now. No lock: nothing to check.
func CheckTask(root string, t *domain.Tracker, task *domain.Task) domain.Errors {
	if t.ExecutionPolicy.Skills == nil {
		return nil
	}
	now, errs := TaskSkills(root, t, task)
	if len(errs) > 0 {
		return errs
	}
	same := len(now) == len(task.Skills)
	for i := 0; same && i < len(now); i++ {
		a, b := now[i], task.Skills[i]
		same = a.Role == b.Role && a.ID == b.ID && a.Version == b.Version && a.SHA256 == b.SHA256
	}
	if !same {
		return domain.Errors{e("lock.claim_outdated", "%s was claimed without the skills approved now: release it, or block and unblock it, then claim it again", task.ID)}
	}
	return nil
}

func unfinished(t *domain.Tracker) []*domain.Task {
	out := []*domain.Task{}
	for _, task := range t.Tasks {
		if task.Status != "DONE" {
			out = append(out, task)
		}
	}
	return out
}

func describe(p domain.SkillPin) string { return fmt.Sprintf("%s %.12s", p.Version, p.SHA256) }
