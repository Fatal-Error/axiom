package lifecycle

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"axiom/internal/domain"
	"axiom/internal/store"
)

// Kind classifies a transition failure for stable exit codes (docs/CLI-CONTRACTS.md).
type Kind int

const (
	KindInput Kind = iota // 2: bad argument or artifact
	KindState             // 3: illegal transition
	KindGit               // 4: branch, SHA or ancestry
	KindGate              // 5: evidence, review or gate not satisfied
)

// Failure is a classified transition error.
type Failure struct {
	Kind Kind
	Msg  string
}

func (f *Failure) Error() string { return f.Msg }

func failf(k Kind, format string, a ...interface{}) error {
	return &Failure{Kind: k, Msg: fmt.Sprintf(format, a...)}
}

// EvidenceInput is one submitted result for an acceptance criterion.
type EvidenceInput struct {
	AcceptanceID, Artifact, Result string
	Type                           string // optional unless the criterion names one
}

func resolveCommit(root, rev string) (string, error) {
	sha, err := store.GitOut(root, "rev-parse", "--verify", rev+"^{commit}")
	if err != nil {
		return "", failf(KindGit, "cannot resolve commit %q", rev)
	}
	return sha, nil
}

func isAncestor(root, older, newer string) (bool, error) {
	_, err := store.GitOut(root, "merge-base", "--is-ancestor", older, newer)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	if err != nil {
		return false, failf(KindGit, "ancestry %s..%s: %v", short(older), short(newer), err)
	}
	return true, nil
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// committedArtifact checks the artifact in the committed tree, never the work
// tree: a relative path that stays inside the repository and names a regular
// file blob at head (not a symlink, directory or submodule).
func committedArtifact(root, head, artifact string) error {
	clean := filepath.ToSlash(filepath.Clean(artifact))
	if artifact == "" || filepath.IsAbs(artifact) || strings.HasPrefix(artifact, "/") ||
		clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return failf(KindInput, "invalid evidence artifact %q (relative path inside the repository required)", artifact)
	}
	out, err := store.GitOut(root, "ls-tree", "-z", head, "--", clean)
	if err != nil {
		return failf(KindGit, "cannot read tree of %s: %v", short(head), err)
	}
	entry := strings.TrimRight(out, "\x00")
	if entry == "" {
		return failf(KindGate, "evidence artifact %q not committed at submitted head %s", artifact, short(head))
	}
	meta, path, _ := strings.Cut(entry, "\t")
	fields := strings.Fields(meta)
	if path != clean || len(fields) != 3 || fields[1] != "blob" || (fields[0] != "100644" && fields[0] != "100755") {
		return failf(KindInput, "evidence artifact %q is not a regular file at %s (symlink, directory or submodule)", artifact, short(head))
	}
	return nil
}

// invalidateDependents clears the reviews of same-block active dependents,
// transitively: they were built on a version now rejected or replaced.
func invalidateDependents(t *domain.Tracker, task *domain.Task) []string {
	hit := []string{}
	seen := map[string]bool{}
	frontier := []string{task.ID}
	for len(frontier) > 0 {
		current := frontier[len(frontier)-1]
		frontier = frontier[:len(frontier)-1]
		for _, o := range t.Tasks {
			if o == nil || seen[o.ID] || deref(o.ReviewBlock) != deref(task.ReviewBlock) ||
				(o.Status != "IN_PROGRESS" && o.Status != "REVIEW") || !containsDep(o, current) {
				continue
			}
			seen[o.ID] = true
			hit = append(hit, o.ID)
			frontier = append(frontier, o.ID)
			if o.Review != nil {
				o.Review = nil
				stamp := now()
				o.UpdatedAt = &stamp
			}
		}
	}
	return hit
}

func containsDep(task *domain.Task, id string) bool { return contains(task.Dependencies, id) }

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Submit transitions IN_PROGRESS→REVIEW at an exact head descending from the
// claim base, with one committed artifact per evidence entry; claimID must be
// the live claim. Same-block dependents lose their reviews.
func Submit(root, taskID, claimID, head string, evidence []EvidenceInput, expectRevision *int, in ...store.Scope) (*domain.Tracker, []string, error) {
	root = filepath.Clean(root)
	var hit []string
	tr, err := write(root, in, expectRevision, func(t *domain.Tracker) error {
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
		if head == "" {
			head = "HEAD"
			if scopeOf(in).Micro && task.Branch != nil {
				// the claim's branch, not the primary checkout's HEAD: agents submit from their worktree with --root
				head = "refs/heads/" + *task.Branch
			}
		}
		sha, err := resolveCommit(root, head)
		if err != nil {
			return err
		}
		if ok, err := isAncestor(root, deref(task.BaseSHA), sha); err != nil {
			return err
		} else if !ok {
			return failf(KindGit, "head %s does not descend from base %s", short(sha), short(deref(task.BaseSHA)))
		}
		if err := checkTaskSkills(root, t, task); err != nil {
			return err
		}
		acs, need := map[string]bool{}, map[string]string{}
		for _, ac := range task.AcceptanceCriteria {
			acs[ac.ID], need[ac.ID] = true, ac.EvidenceType
		}
		recorded := []domain.Evidence{}
		seen := map[string]bool{}
		for _, e := range evidence {
			if seen[e.AcceptanceID] {
				// one result per criterion: a FAIL must not be outvoted by a PASS on the same criterion
				return failf(KindInput, "duplicate evidence for %s", e.AcceptanceID)
			}
			seen[e.AcceptanceID] = true
			if !acs[e.AcceptanceID] || (e.Result != "PASS" && e.Result != "FAIL" && e.Result != "NOT_RUN") {
				return failf(KindInput, "bad evidence %s %s", e.AcceptanceID, e.Result)
			}
			if e.Type != "" && !domain.ValidEvidenceType(e.Type) {
				return failf(KindInput, "%s: unknown evidence type %q (%s)", e.AcceptanceID, e.Type, strings.Join(domain.EvidenceTypes, ", "))
			}
			if want := need[e.AcceptanceID]; want != "" && e.Result == "PASS" && e.Type != want {
				got := e.Type
				if got == "" {
					got = "untyped"
				}
				return failf(KindGate, "%s requires %s evidence: a PASS with %s evidence does not prove it", e.AcceptanceID, want, got)
			}
			entry := domain.Evidence{AcceptanceID: e.AcceptanceID, Artifact: e.Artifact, Result: e.Result, HeadSHA: sha, Type: e.Type}
			if path, local, err := localEvidence(root, e.Artifact, scopeOf(in).Micro); err != nil {
				return err
			} else if local { // uncommitted Micro evidence: integrity rests on this hash, checked at review and done
				if entry.SHA256, err = fileSHA256(path); err != nil {
					return err
				}
			} else if err := committedArtifact(root, sha, e.Artifact); err != nil {
				return err
			}
			recorded = append(recorded, entry)
		}
		task.Evidence = recorded
		task.HeadSHA = &sha // coverage is checked at this head; an error discards the whole action
		if missing := domain.Uncovered(task, "PASS", "FAIL", "NOT_RUN"); len(missing) > 0 {
			return failf(KindGate, "%s: no evidence for %s (FAIL and NOT_RUN count, PASS is not implied)", taskID, strings.Join(missing, ", "))
		}
		stamp := now()
		task.Status = "REVIEW"
		task.Review = nil
		task.UpdatedAt = &stamp
		hit = invalidateDependents(t, task)
		return nil
	})
	return tr, hit, err
}

// Review records an independent verdict for tasks in REVIEW. The owner cannot
// review; head, when given, must equal the submitted head. CHANGES_REQUESTED
// returns the tasks to IN_PROGRESS and clears dependent reviews.
func Review(root string, ids []string, reviewer, result, summary, kind, head string, expectRevision *int, in ...store.Scope) (*domain.Tracker, []string, error) {
	return ReviewFindings(root, ids, reviewer, result, summary, kind, head, nil, expectRevision, in...)
}

// ReviewFindings is Review with structured findings. When several tasks are
// reviewed together each finding names its task.
func ReviewFindings(root string, ids []string, reviewer, result, summary, kind, head string, findings []domain.Finding, expectRevision *int, in ...store.Scope) (*domain.Tracker, []string, error) {
	root, reviewer = filepath.Clean(root), strings.TrimSpace(reviewer)
	if reviewer == "" || summary == "" || len(ids) == 0 {
		return nil, nil, failf(KindInput, "review needs task ids, reviewer and summary")
	}
	if result != "APPROVED" && result != "CHANGES_REQUESTED" {
		return nil, nil, failf(KindInput, "result must be APPROVED or CHANGES_REQUESTED")
	}
	if head != "" && len(ids) > 1 {
		return nil, nil, failf(KindInput, "--head applies to single-task reviews")
	}
	byTask := map[string][]domain.Finding{}
	for _, f := range findings {
		id := f.Task
		if id == "" && len(ids) == 1 {
			id = ids[0]
		}
		if !contains(ids, id) {
			return nil, nil, failf(KindInput, "finding %s: task %q is not under review", f.ID, f.Task)
		}
		f.Task = "" // recorded on the task itself
		byTask[id] = append(byTask[id], f)
	}
	for _, id := range ids {
		if err := domain.CheckFindings(byTask[id], result); err != nil {
			return nil, nil, failf(KindInput, "%s: %v", id, err)
		}
	}
	var hit []string
	tr, err := write(root, in, expectRevision, func(t *domain.Tracker) error {
		var reviewedHead string
		if head != "" {
			sha, err := resolveCommit(root, head)
			if err != nil {
				return err
			}
			reviewedHead = sha
		}
		reviewed := map[string]bool{}
		for _, id := range ids {
			task := findTask(t, id)
			if task == nil {
				return fmt.Errorf("unknown task %s", id)
			}
			if task.Status != "REVIEW" {
				return fmt.Errorf("%s is %s, expected REVIEW", id, task.Status)
			}
			if task.Owner != nil && domain.SamePerson(reviewer, *task.Owner) {
				return failf(KindGate, "%s: the owner cannot review their own task", id)
			}
			if err := checkTaskSkills(root, t, task); err != nil {
				return err
			}
			mode := deref(task.ExecutionMode)
			k := kind
			if k == "" {
				k = "block"
				if mode == "DEEP" {
					k = "deep"
				}
			}
			if !domain.ReviewTypeAllowed(mode, k) {
				return failf(KindGate, "%s: review type %s not allowed for %s", id, k, mode)
			}
			if reviewedHead != "" && reviewedHead != deref(task.HeadSHA) {
				return failf(KindGate, "%s: reviewed head differs from submitted head %s; resubmit first", id, short(deref(task.HeadSHA)))
			}
			if result == "APPROVED" {
				if err := checkLocalEvidence(root, task, scopeOf(in).Micro); err != nil {
					return err
				}
			}
			stamp := now()
			task.Review = &domain.Review{Type: k, Block: deref(task.ReviewBlock), Reviewer: reviewer, Result: result,
				HeadSHA: deref(task.HeadSHA), Summary: summary, ReviewedAt: stamp, Findings: byTask[id]}
			task.UpdatedAt = &stamp
			reviewed[id] = true
		}
		if result == "CHANGES_REQUESTED" {
			for _, id := range ids {
				task := findTask(t, id)
				task.Status = "IN_PROGRESS"
				for _, h := range invalidateDependents(t, task) {
					if !reviewed[h] {
						hit = append(hit, h)
					}
				}
			}
		}
		return nil
	})
	return tr, hit, err
}

// Done closes reviewed tasks at an integrated SHA on the integration branch
// (Micro: the work's branch recorded at `new`): current branch is that branch, the integrated SHA is on it and
// contains each submitted head, dependencies are DONE, every criterion has PASS
// evidence at the head, the review is APPROVED for that head (FAST: scripted
// self-verification) and a gate closes only when its milestone is finished.
func Done(root string, ids []string, integrated, summary string, expectRevision *int, in ...store.Scope) (*domain.Tracker, error) {
	root = filepath.Clean(root)
	if len(ids) == 0 {
		return nil, failf(KindInput, "done needs task ids")
	}
	if integrated == "" {
		integrated = "HEAD"
	}
	order := append([]string{}, ids...)
	sort.SliceStable(order, func(i, j int) bool { return domain.Number(order[i]) < domain.Number(order[j]) })
	return write(root, in, expectRevision, func(t *domain.Tracker) error {
		branch, err := store.GitOut(root, "branch", "--show-current")
		if err != nil {
			return failf(KindGit, "cannot resolve current branch: %v", err)
		}
		if branch != t.ExecutionPolicy.IntegrationBranch {
			what := "the integration branch"
			if scopeOf(in).Micro {
				what = "the Micro work's branch"
			}
			return failf(KindGit, "done requires %s %q (current %q)", what, t.ExecutionPolicy.IntegrationBranch, branch)
		}
		sha, err := resolveCommit(root, integrated)
		if err != nil {
			return err
		}
		if ok, err := isAncestor(root, sha, "HEAD"); err != nil {
			return err
		} else if !ok {
			return failf(KindGit, "integrated %s is not on the current branch", short(sha))
		}
		byID := t.TaskByID()
		for _, id := range order {
			task := byID[id]
			if task == nil {
				return fmt.Errorf("unknown task %s", id)
			}
			if task.Status != "REVIEW" {
				return fmt.Errorf("%s is %s, expected REVIEW", id, task.Status)
			}
			if err := checkTaskSkills(root, t, task); err != nil {
				return err
			}
			if ok, err := isAncestor(root, deref(task.HeadSHA), sha); err != nil {
				return err
			} else if !ok {
				return failf(KindGit, "%s: head %s is not integrated in %s", id, short(deref(task.HeadSHA)), short(sha))
			}
			open := []string{}
			for _, d := range task.Dependencies {
				if dep := byID[d]; dep == nil || dep.Status != "DONE" {
					open = append(open, d)
				}
			}
			if len(open) > 0 {
				return failf(KindGate, "%s: dependencies not DONE: %s", id, strings.Join(open, ", "))
			}
			if missing := domain.Uncovered(task, "PASS"); len(missing) > 0 {
				return failf(KindGate, "%s: no PASS evidence for %s", id, strings.Join(missing, ", "))
			}
			micro := scopeOf(in).Micro
			for _, e := range task.Evidence {
				if e.Result == "PASS" && e.HeadSHA == deref(task.HeadSHA) && !(micro && e.SHA256 != "") {
					if err := committedArtifact(root, e.HeadSHA, e.Artifact); err != nil {
						return err
					}
				}
			}
			if err := checkLocalEvidence(root, task, micro); err != nil {
				return err
			}
			if micro && t.ExecutionPolicy.Gates[task.Milestone] == id {
				// the final validation must have reviewed a head containing every integrated microtask
				stale := []string{}
				for _, o := range t.Tasks {
					if o.Milestone != task.Milestone || o.ID == id || o.IntegratedSHA == nil {
						continue
					}
					if ok, err := isAncestor(root, *o.IntegratedSHA, deref(task.HeadSHA)); err != nil {
						return err
					} else if !ok {
						stale = append(stale, o.ID)
					}
				}
				if len(stale) > 0 {
					return failf(KindGate, "%s: validated head %s does not contain %s; resubmit the gate", id, short(deref(task.HeadSHA)), strings.Join(stale, ", "))
				}
			}
			if t.ExecutionPolicy.Gates[task.Milestone] == id {
				busy := []string{}
				for _, o := range t.Tasks {
					if o != nil && o.Milestone == task.Milestone && o.ID != id && o.Status != "DONE" {
						busy = append(busy, o.ID)
					}
				}
				if len(busy) > 0 {
					return failf(KindGate, "%s: gate cannot close while %s are unfinished", id, strings.Join(busy, ", "))
				}
			}
			stamp := now()
			switch r := task.Review; {
			case r == nil && deref(task.ExecutionMode) == "FAST":
				s := summary
				if s == "" {
					s = "scripted checks passed"
				}
				task.Review = &domain.Review{Type: "self", Reviewer: deref(task.Owner), Result: "SELF_VERIFIED",
					HeadSHA: deref(task.HeadSHA), Summary: s, ReviewedAt: stamp}
			case r == nil || r.Result != "APPROVED" || r.HeadSHA != deref(task.HeadSHA):
				return failf(KindGate, "%s: mandatory review pending or not approved for head %s", id, short(deref(task.HeadSHA)))
			}
			task.Status = "DONE"
			task.IntegratedSHA = &sha
			task.UpdatedAt = &stamp
			if r := t.ExecutionPolicy.Retrospective; r != nil && !micro && t.ExecutionPolicy.Gates[task.Milestone] == id {
				clearRetrospective(t, task.Milestone)
				r.Due = append(r.Due, task.Milestone)
			}
		}
		return nil
	})
}
