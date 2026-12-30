package lifecycle

import (
	"path/filepath"
	"reflect"
	"strings"

	"axiom/internal/domain"
	"axiom/internal/skills"
	"axiom/internal/store"
)

// write is store.WriteIn for transitions: refused while a skill or the workflow
// an unfinished task uses differs from the approved lock.
func write(root string, in []store.Scope, expectRevision *int, action func(t *domain.Tracker) error) (*domain.Tracker, error) {
	return store.WriteIn(root, scopeOf(in), expectRevision, func(t *domain.Tracker) error {
		if err := lockCurrent(root, t, scopeOf(in).Micro); err != nil {
			return err
		}
		return action(t)
	})
}

func lockCurrent(root string, t *domain.Tracker, micro bool) error {
	if errs := skills.CheckLock(root, t); len(errs) > 0 {
		how := "restore them, or have the owner approve `axiom skills lock`"
		if micro {
			how = "restore them, or run `axiom --micro skills lock --apply` and get the plan approved again"
		}
		return failf(KindGate, "the skills differ from the approved lock (%s): %v", how, errs)
	}
	return nil
}

func checkTaskSkills(root string, t *domain.Tracker, task *domain.Task) error {
	if errs := skills.CheckTask(root, t, task); len(errs) > 0 {
		return failf(KindGate, "%v", errs)
	}
	return nil
}

// LockRequest is what `axiom skills lock --apply` records.
type LockRequest struct {
	Stack       *string                      // nil: keep the current one
	Tasks       map[string]*domain.SkillTask // nil entry: remove it
	By          string                       // Macro only
	Fingerprint string                       // Macro only: the one the owner saw
}

// LockSkills writes the lock for the current skills. Macro: it is the owner's
// approval, given on the fingerprint. Micro: it changes the plan, so every other
// write is refused until the plan is approved again.
func LockSkills(root string, q LockRequest, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	root = filepath.Clean(root)
	sc := scopeOf(in)
	sc.PlanChange = sc.Micro
	// a broken or missing lock is replaced by the one written here
	tolerate := func(e domain.Error) bool { return strings.HasPrefix(e.Code, "lock.") }
	return store.UpdateIn(root, sc, expectRevision, tolerate, func(t *domain.Tracker) error {
		next, errs := skills.PlanLock(root, t, q.Stack, q.Tasks)
		if len(errs) > 0 {
			return failf(KindGate, "no valid lock: %v", errs)
		}
		if !sc.Micro {
			by := strings.TrimSpace(q.By)
			if by == "" {
				return failf(KindInput, "who approved the lock is required")
			}
			if err := person(t, by, "approves the lock"); err != nil {
				return err
			}
			agents := []string{t.StateOwner}
			for _, task := range t.Tasks {
				if task.Status != "DONE" {
					agents = append(agents, deref(task.Owner))
				}
			}
			for _, a := range agents {
				if domain.SamePerson(by, a) {
					return failf(KindGate, "%s works on the tasks: the owner of the project approves the lock", by)
				}
			}
			fp := next.Fingerprint()
			if len(q.Fingerprint) < 12 || !strings.HasPrefix(fp, q.Fingerprint) {
				return failf(KindInput, "the lock differs from the one the owner approved (fingerprint mismatch; give at least the 12 characters printed by `axiom skills lock`)")
			}
			next.Approval = &domain.SkillApproval{By: by, At: now(), Fingerprint: fp}
		} else if reflect.DeepEqual(next, t.ExecutionPolicy.Skills) {
			return failf(KindState, "the lock is already current")
		}
		t.ExecutionPolicy.Skills = next
		return nil
	})
}
