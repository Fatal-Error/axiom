// Package lifecycle implements the operative state transitions of the tracker:
// claim, block, unblock, release and reopen. Every transition runs under the
// authoritative lock via store.Write (CAS + validation); no git mutation is
// performed — git is only read (rev-parse HEAD, branch --show-current).
package lifecycle

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"axiom/internal/domain"
	"axiom/internal/skills"
	"axiom/internal/store"
)

func now() string {
	return time.Now().UTC().Truncate(time.Second).Format("2006-01-02T15:04:05Z")
}

func uuid4() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	hexStr := hex.EncodeToString(b[:])
	return fmt.Sprintf("%s-%s-%s-%s-%s", hexStr[0:8], hexStr[8:12], hexStr[12:16], hexStr[16:20], hexStr[20:32])
}

func findTask(t *domain.Tracker, id string) *domain.Task {
	for _, task := range t.Tasks {
		if task != nil && task.ID == id {
			return task
		}
	}
	return nil
}

func isReady(t *domain.Tracker, id string) bool {
	for _, r := range domain.Ready(t) {
		if r.ID == id {
			return true
		}
	}
	return false
}

func dependentsNotResettable(t *domain.Tracker, id string) []string {
	out := []string{}
	for _, task := range t.Tasks {
		if task == nil {
			continue
		}
		for _, dep := range task.Dependencies {
			if dep == id && task.Status != "TODO" && task.Status != "BLOCKED" {
				out = append(out, task.ID)
				break
			}
		}
	}
	return out
}

// checkClaim fences owner writes: only the live claim may change its task.
func checkClaim(task *domain.Task, claimID string) error {
	if claimID == "" || task.ClaimID == nil || *task.ClaimID != claimID {
		return fmt.Errorf("%s: claim does not match the live claim (stale or missing; see `axiom status`)", task.ID)
	}
	return nil
}

func resetTask(task *domain.Task, reason string) {
	stamp := now()
	task.PreviousAttempts = append(task.PreviousAttempts, domain.PreviousAttempt{
		Attempt:  task.Attempt,
		ClaimID:  task.ClaimID,
		Status:   task.Status,
		HeadSHA:  task.HeadSHA,
		Review:   task.Review,
		Evidence: append([]domain.Evidence{}, task.Evidence...),
		Reason:   reason,
		At:       stamp,
		Skills:   task.Skills,
	})
	task.Skills = nil
	task.Owner = nil
	task.ClaimID = nil
	task.Branch = nil
	task.Worktree = nil
	task.BaseSHA = nil
	task.HeadSHA = nil
	task.IntegratedSHA = nil
	task.ClaimedAt = nil
	task.Review = nil
	task.Blocker = nil
	task.Evidence = []domain.Evidence{}
	task.Status = "TODO"
	task.UpdatedAt = &stamp
}

// Claim transitions TODO→IN_PROGRESS. The task must be ready (deps DONE or
// same-block REVIEW, milestone authorized, open block cap) and the recorded
// branch must match the actual current branch — no implicit git mutation is
// performed (git is only read).
func Claim(root, taskID, owner, branch, worktree string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	return ClaimWith(root, taskID, owner, branch, worktree, nil, expectRevision, in...)
}

// ClaimWith is Claim by an agent that declares capabilities. Under a skill lock
// the skills of the task are resolved and recorded; if they cannot be, or this
// machine lacks a capability, the task does not start.
func ClaimWith(root, taskID, owner, branch, worktree string, capabilities []string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	root = filepath.Clean(root)
	if owner == "" {
		return nil, fmt.Errorf("owner is required")
	}
	if scopeOf(in).Micro && (worktree != "" || branch != "") {
		branch, head, err := microClaimBranch(root, branch, worktree)
		if err != nil {
			return nil, err
		}
		return claimAt(root, taskID, owner, branch, worktree, head, capabilities, expectRevision, in)
	}
	if worktree != "" {
		// shortcut: secondary worktrees are not writers, so a recorded worktree cannot be verified against
		// the branch; support it (git worktree list, same common dir, recorded branch) if the model changes.
		return nil, &Failure{Kind: KindInput, Msg: "--worktree is not supported: claims are recorded from the primary checkout on its current branch"}
	}
	head, err := store.GitOut(root, "rev-parse", "HEAD")
	if err != nil {
		return nil, fmt.Errorf("cannot resolve HEAD: %w", err)
	}
	curBranch, err := store.GitOut(root, "branch", "--show-current")
	if err != nil {
		return nil, fmt.Errorf("cannot resolve current branch: %w", err)
	}
	if curBranch == "" {
		return nil, fmt.Errorf("cannot resolve current branch: detached HEAD (claim requires a named branch)")
	}
	if branch == "" {
		branch = curBranch
	}
	if branch != curBranch {
		return nil, fmt.Errorf("branch %q does not match current branch %q", branch, curBranch)
	}
	return claimAt(root, taskID, owner, branch, "", head, capabilities, expectRevision, in)
}

func claimAt(root, taskID, owner, branch, worktree, head string, capabilities []string, expectRevision *int, in []store.Scope) (*domain.Tracker, error) {
	return write(root, in, expectRevision, func(t *domain.Tracker) error {
		task := findTask(t, taskID)
		if task == nil {
			return fmt.Errorf("unknown task %s", taskID)
		}
		if task.Status != "TODO" {
			return fmt.Errorf("%s is %s, expected TODO", taskID, task.Status)
		}
		if due := domain.HeldByRetrospective(t)[task.Milestone]; due != "" {
			return failf(KindGate, "%s: the retrospective of milestone %s is due: run the milestone-retrospective skill and `axiom retrospective record` it first", taskID, due)
		}
		if err := checkRun(t, task, owner); err != nil {
			return err
		}
		if !isReady(t, taskID) {
			return fmt.Errorf("%s is not ready (status %s; see `axiom ready`)", taskID, task.Status)
		}
		if scopeOf(in).Micro {
			if err := checkFromWorkBranch(root, t, branch, head); err != nil {
				return err
			}
		}
		if t.ExecutionPolicy.Skills != nil {
			used, errs := skills.LockedSkills(root, t, task)
			if len(errs) == 0 {
				errs = skills.CheckCapabilities(root, t, task, capabilities)
			}
			if len(errs) > 0 {
				return failf(KindGate, "%s: %v", taskID, errs)
			}
			task.Skills = used
		}
		stamp := now()
		task.Status = "IN_PROGRESS"
		task.Owner = &owner
		task.ClaimID = strPtr(uuid4())
		task.Attempt++
		task.Branch = &branch
		task.Worktree = nil
		if worktree != "" {
			task.Worktree = &worktree
		}
		task.BaseSHA = &head
		task.HeadSHA = nil
		task.ClaimedAt = &stamp
		task.UpdatedAt = &stamp
		return nil
	})
}

// Block transitions IN_PROGRESS or REVIEW→BLOCKED with a blocker record;
// claimID must be the live claim.
func Block(root, taskID, claimID, reason, owner, unblock, continueWith string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	root = filepath.Clean(root)
	if reason == "" {
		return nil, fmt.Errorf("reason is required")
	}
	if unblock == "" {
		return nil, fmt.Errorf("unblock condition is required")
	}
	if owner == "" {
		owner = "coordinator"
	}
	return write(root, in, expectRevision, func(t *domain.Tracker) error {
		task := findTask(t, taskID)
		if task == nil {
			return fmt.Errorf("unknown task %s", taskID)
		}
		if err := checkClaim(task, claimID); err != nil {
			return err
		}
		if task.Status != "IN_PROGRESS" && task.Status != "REVIEW" {
			return fmt.Errorf("%s is %s; only IN_PROGRESS or REVIEW can be blocked", taskID, task.Status)
		}
		stamp := now()
		task.Blocker = &domain.Blocker{
			Reason:           reason,
			Owner:            owner,
			UnblockCondition: unblock,
			ContinueWith:     continueWith,
			Since:            stamp,
		}
		task.Status = "BLOCKED"
		task.UpdatedAt = &stamp
		return nil
	})
}

// Unblock transitions BLOCKED→TODO, archiving the attempt in history and
// requiring dependents to be TODO or BLOCKED first.
func Unblock(root, taskID, reason string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	root = filepath.Clean(root)
	if reason == "" {
		return nil, fmt.Errorf("reason is required")
	}
	return write(root, in, expectRevision, func(t *domain.Tracker) error {
		task := findTask(t, taskID)
		if task == nil {
			return fmt.Errorf("unknown task %s", taskID)
		}
		if task.Status != "BLOCKED" {
			return fmt.Errorf("%s is %s, expected BLOCKED", taskID, task.Status)
		}
		if deps := dependentsNotResettable(t, taskID); len(deps) > 0 {
			return fmt.Errorf("%s: block, release or reopen dependents first: %s", taskID, strings.Join(deps, ", "))
		}
		resetTask(task, reason)
		return nil
	})
}

// Release transitions IN_PROGRESS→TODO, archiving the attempt in history;
// claimID must be the live claim.
func Release(root, taskID, claimID, reason string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	root = filepath.Clean(root)
	if reason == "" {
		return nil, fmt.Errorf("reason is required")
	}
	return write(root, in, expectRevision, func(t *domain.Tracker) error {
		task := findTask(t, taskID)
		if task == nil {
			return fmt.Errorf("unknown task %s", taskID)
		}
		if err := checkClaim(task, claimID); err != nil {
			return err
		}
		if task.Status != "IN_PROGRESS" {
			return fmt.Errorf("%s is %s, expected IN_PROGRESS", taskID, task.Status)
		}
		if deps := dependentsNotResettable(t, taskID); len(deps) > 0 {
			return fmt.Errorf("%s: block, release or reopen dependents first: %s", taskID, strings.Join(deps, ", "))
		}
		resetTask(task, reason)
		return nil
	})
}

// Reopen transitions DONE→TODO, archiving the attempt in history.
func Reopen(root, taskID, reason string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	root = filepath.Clean(root)
	if reason == "" {
		return nil, fmt.Errorf("reason is required")
	}
	return write(root, in, expectRevision, func(t *domain.Tracker) error {
		task := findTask(t, taskID)
		if task == nil {
			return fmt.Errorf("unknown task %s", taskID)
		}
		if task.Status != "DONE" {
			return fmt.Errorf("%s is %s, expected DONE", taskID, task.Status)
		}
		if deps := dependentsNotResettable(t, taskID); len(deps) > 0 {
			return fmt.Errorf("%s: block, release or reopen dependents first: %s", taskID, strings.Join(deps, ", "))
		}
		resetTask(task, reason)
		if t.ExecutionPolicy.Gates[task.Milestone] == taskID {
			clearRetrospective(t, task.Milestone)
		}
		return nil
	})
}

func strPtr(s string) *string { return &s }
