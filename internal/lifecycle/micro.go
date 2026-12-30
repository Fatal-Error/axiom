package lifecycle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"axiom/internal/domain"
	"axiom/internal/skills"
	"axiom/internal/store"
)

// Micro mode (AXI-026): the single Micro work in .axiom/, driven by the same
// transitions as the Macro backlog (port of the Lite tracker, AXI-025).

func scopeOf(in []store.Scope) store.Scope {
	if len(in) > 0 {
		return in[0]
	}
	return store.Scope{}
}

// microClaimBranch: in Micro several agents work at once, each on its own
// branch, usually in its own worktree, while tracker writes go through the
// primary checkout. The recorded branch must be a local branch; a recorded
// worktree must be registered in this repository on that branch. The base is
// the tip of that branch.
func microClaimBranch(root, branch, worktree string) (string, string, error) {
	if worktree != "" {
		out, err := store.GitOut(root, "worktree", "list", "--porcelain")
		if err != nil {
			return "", "", failf(KindGit, "cannot list worktrees: %v", err)
		}
		want, err := realPath(worktree)
		if err != nil {
			return "", "", failf(KindInput, "worktree %s: %v", worktree, err)
		}
		found := ""
		for _, entry := range strings.Split(out, "\n\n") {
			var path, ref string
			for _, line := range strings.Split(entry, "\n") {
				if p, ok := strings.CutPrefix(line, "worktree "); ok {
					path = p
				}
				if r, ok := strings.CutPrefix(line, "branch "); ok {
					ref = r
				}
			}
			if rp, err := realPath(path); err == nil && rp == want {
				found = strings.TrimPrefix(ref, "refs/heads/")
				if found == "" {
					return "", "", failf(KindGit, "worktree %s has no branch checked out (detached HEAD)", worktree)
				}
			}
		}
		if found == "" {
			return "", "", failf(KindGit, "%s is not a worktree of this repository (`git worktree list`)", worktree)
		}
		if branch == "" {
			branch = found
		}
		if branch != found {
			return "", "", failf(KindGit, "branch %q does not match the branch %q of worktree %s", branch, found, worktree)
		}
	}
	head, err := store.GitOut(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch+"^{commit}")
	if err != nil || head == "" {
		return "", "", failf(KindGit, "branch %q is not a local branch of this repository", branch)
	}
	return branch, head, nil
}

// checkFromWorkBranch: a Micro claim's branch belongs to the work by name (the
// work's branch or micro/<work>/…: a commit shared with a foreign branch proves
// nothing) and starts from the work's branch, so its base contains its tip.
func checkFromWorkBranch(root string, t *domain.Tracker, branch, base string) error {
	work := t.ExecutionPolicy.IntegrationBranch
	if branch != work && !strings.HasPrefix(branch, "micro/"+work+"/") {
		return failf(KindGit, "branch %q does not belong to the Micro work: claim on %q or on a secondary branch micro/%s/<name> created from it", branch, work, work)
	}
	tip, err := store.GitOut(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+work+"^{commit}")
	if err != nil || tip == "" {
		return failf(KindGit, "the Micro work's branch %q is not a local branch of this repository", work)
	}
	if ok, err := isAncestor(root, tip, base); err != nil {
		return err
	} else if !ok {
		return failf(KindGit, "branch %q does not start from the Micro work's branch %q (tip %s): create it from %s or merge %s into it", branch, work, short(tip), work, work)
	}
	return nil
}

func realPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

// localEvidence: in Micro an evidence file lexically under .axiom/evidence/ may
// be uncommitted; it must then really be a regular file inside that folder
// (no symlink escapes). Any other artifact is not local (committed check).
func localEvidence(root, artifact string, micro bool) (string, bool, error) {
	if !micro || artifact == "" || filepath.IsAbs(artifact) {
		return "", false, nil
	}
	rootReal, err := realPath(root)
	if err != nil {
		return "", false, err
	}
	base := filepath.Join(rootReal, ".axiom", "evidence")
	rel, err := filepath.Rel(base, filepath.Join(rootReal, artifact))
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false, nil
	}
	bad := failf(KindInput, "evidence %s is missing or escapes .axiom/evidence/", artifact)
	if b, err := filepath.EvalSymlinks(base); err != nil || b != base {
		return "", false, bad
	}
	real, err := filepath.EvalSymlinks(filepath.Join(rootReal, artifact))
	if err != nil {
		return "", false, bad
	}
	if r, err := filepath.Rel(base, real); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", false, bad
	}
	if st, err := os.Stat(real); err != nil || !st.Mode().IsRegular() {
		return "", false, bad
	}
	return real, true, nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// checkLocalEvidence: uncommitted Micro evidence must be unchanged since submit.
func checkLocalEvidence(root string, task *domain.Task, micro bool) error {
	if !micro {
		return nil
	}
	for _, e := range task.Evidence {
		if e.SHA256 == "" {
			continue
		}
		path, local, err := localEvidence(root, e.Artifact, true)
		sum := ""
		if err == nil && local {
			sum, err = fileSHA256(path)
		}
		if err != nil || !local || sum != e.SHA256 {
			return failf(KindGate, "%s: evidence %s changed since submit (sha256 mismatch)", task.ID, e.Artifact)
		}
	}
	return nil
}

// macroTracker is the Macro backlog as far as it concerns a Micro plan: what
// holds new plans and who decides. Micro needs no Macro backlog: a tasks.json
// that is absent or of something else says nothing. The one committed on the
// work's branch speaks for a file that is missing, damaged, without its list or
// of an older commit: the list of people does not depend on what is checked out.
func macroTracker(root, branch string) *domain.Tracker {
	read := func(raw []byte) *domain.Tracker {
		var t domain.Tracker
		if json.Unmarshal(raw, &t) != nil {
			return nil
		}
		return &t
	}
	raw, _ := os.ReadFile(filepath.Join(root, "tasks.json"))
	t := read(raw)
	if t != nil && t.AuthorizedPeople != nil {
		return t
	}
	committed, _ := store.GitOut(root, "show", "refs/heads/"+branch+":./tasks.json")
	c := read([]byte(committed))
	switch {
	case t == nil && c != nil:
		return c
	case t == nil:
		return &domain.Tracker{}
	case c != nil:
		t.AuthorizedPeople = c.AuthorizedPeople
	}
	return t
}

// running reports whether an approved work has started: until then, another plan
// approved in its place is a new one.
func running(t *domain.Tracker) bool {
	for _, task := range t.Tasks {
		if len(t.AuthorizedMilestones) > 0 && task.Started() {
			return true
		}
	}
	return false
}

// Approve records the user's approval of the current Micro plan: the plan must
// have microtasks and, per milestone, a DEEP gate depending (transitively) on
// every other microtask; the fingerprint the user saw (12+ characters) must
// match the plan on disk. It authorizes every microtask. Who may
// approve: see person.
func Approve(root, by, fingerprint string, expectRevision *int, in ...store.Scope) (*domain.Tracker, string, error) {
	root = filepath.Clean(root)
	sc := scopeOf(in)
	sc.Micro = true
	var fp string
	tolerate := func(e domain.Error) bool { return e.Code == "baseline.fingerprint_mismatch" } // re-approval of a changed plan
	tr, err := store.UpdateIn(root, sc, expectRevision, tolerate, func(t *domain.Tracker) error {
		macro := macroTracker(root, t.ExecutionPolicy.IntegrationBranch)
		if err := person(macro, by, "approves a plan", t); err != nil {
			return err
		}
		missingGate := len(t.Tasks) == 0
		for _, m := range t.Milestones {
			if _, ok := t.ExecutionPolicy.Gates[m.ID]; !ok {
				missingGate = true
			}
		}
		if missingGate {
			return failf(KindGate, "approve needs microtasks and, per milestone, a DEEP gate validating the result against the request")
		}
		if err := lockCurrent(root, t, true); err != nil {
			return err // approving a lock that no longer holds would authorize nothing
		}
		if added := skills.Unbound(t); len(added) > 0 {
			return failf(KindGate, "added after the skill lock: %s: run `axiom --micro skills lock --apply`, then show the user the new fingerprint", strings.Join(added, ", "))
		}
		byID := t.TaskByID()
		for _, m := range t.Milestones {
			gate := t.ExecutionPolicy.Gates[m.ID]
			if byID[gate] == nil {
				return failf(KindGate, "gate %s is not a microtask", gate)
			}
			before := ancestors(byID, gate)
			missing := []string{}
			for _, task := range t.Tasks {
				if task.Milestone == m.ID && task.ID != gate && !before[task.ID] {
					missing = append(missing, task.ID)
				}
			}
			if len(missing) > 0 {
				sort.Strings(missing)
				return failf(KindGate, "gate %s must depend (directly or transitively) on every other microtask: missing %s", gate, strings.Join(missing, ", "))
			}
		}
		var err error
		if fp, err = domain.Fingerprint(t, root); err != nil {
			return err
		}
		if why := domain.NewPlansHeld(macro); why != "" && !running(t) { // a running plan may be approved again
			return failf(KindGate, "no new plan starts now: %s", why)
		}
		if len(fingerprint) < 12 || !strings.HasPrefix(fp, fingerprint) {
			return failf(KindInput, "the plan on disk differs from the one the user approved (fingerprint mismatch; give at least the 12 characters printed by `axiom --micro validate`)")
		}
		t.AuthorizedMilestones = []string{}
		for _, m := range t.Milestones {
			t.AuthorizedMilestones = append(t.AuthorizedMilestones, m.ID)
		}
		t.RequirementsSHA256 = fp
		return nil
	})
	return tr, fp, err
}

func ancestors(byID map[string]*domain.Task, id string) map[string]bool {
	seen := map[string]bool{}
	stack := append([]string{}, byID[id].Dependencies...)
	for len(stack) > 0 {
		dep := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if task := byID[dep]; task != nil && !seen[dep] {
			seen[dep] = true
			stack = append(stack, task.Dependencies...)
		}
	}
	return seen
}

const microGitignore = `# Axiom Micro: current work is local operational data, not history (D009).
# This file ignores itself too; ` + "`git add -f .axiom/.gitignore`" + ` to version it.
.gitignore
request.md
tasks.json
events.jsonl
evidence/
.tasks.*.tmp
`

const microRequestMD = `# Micro request

Paste the original request verbatim (issue key, link, text). Then add one section per microtask,
each starting with its HTML anchor and its acceptance criteria. See docs/DEVELOPMENT-PROTOCOL.md (Micro mode).
`

// NewMicro starts the next Micro work (a draft), replacing the previous one.
// Refused while the current work is active (unless cancel is given) or holds
// claims, and on state it cannot read. Revisions never repeat across works.
// tasks.json is replaced last, so an interrupted run is finished by rerunning it.
func NewMicro(root, cancel string, expectRevision *int) (int, string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return 0, "", err
	}
	if err := domain.CheckMicroDir(root); err != nil {
		return 0, "", failf(KindInput, "%v", err)
	}
	folder := filepath.Join(root, ".axiom")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return 0, "", err
	}
	lock, err := store.AcquireLock(root)
	if err != nil {
		return 0, "", err
	}
	defer lock.Release()

	raw, err := store.ReadMicroFile(root, "tasks.json")
	if err != nil {
		return 0, "", failf(KindState, "%v; `new` never resets what it cannot read", err)
	}
	events, err := store.ReadMicroFile(root, "events.jsonl")
	if err != nil {
		return 0, "", failf(KindState, "%v; `new` never resets what it cannot read", err)
	}
	previous := "none"
	if raw != nil {
		old, decErr := domain.Decode(raw)
		if decErr == nil && old.RequirementsSource != domain.MicroRequest {
			decErr = fmt.Errorf("requirements_source is not %s", domain.MicroRequest)
		}
		if decErr == nil && (old.Tasks == nil || old.Milestones == nil) {
			decErr = fmt.Errorf("tasks or milestones missing")
		}
		if decErr != nil {
			if cancel == "" {
				return 0, "", failf(KindState, "unreadable .axiom/tasks.json (%v): fix it or use `axiom --micro new --cancel REASON`", decErr)
			}
			previous = "cancelled"
		} else {
			state := domain.MicroState(old)
			if expectRevision == nil {
				return 0, "", failf(KindInput, "--expect-revision is required (current revision %d)", old.Revision)
			}
			if *expectRevision != old.Revision {
				return 0, "", fmt.Errorf("revision is %d, expected %d", old.Revision, *expectRevision)
			}
			if state != "completed" && cancel == "" {
				return 0, "", failf(KindState, "Micro work still active (%s): complete it or use `axiom --micro new --cancel REASON`", state)
			}
			live := []string{}
			for _, t := range old.Tasks {
				if t.Status == "IN_PROGRESS" || t.Status == "REVIEW" || t.Status == "BLOCKED" {
					live = append(live, t.ID)
				}
			}
			if len(live) > 0 {
				return 0, "", failf(KindState, "live claims on %s: release IN_PROGRESS, block then unblock REVIEW, unblock BLOCKED first", strings.Join(live, ", "))
			}
			previous = "cancelled"
			if state == "completed" {
				previous = "completed"
			}
		}
	}
	floor, err := previousRevision(raw, events)
	if err != nil {
		return 0, "", err
	}
	// the work runs on the branch checked out now, whatever the Macro integration branch is
	branch, err := store.GitOut(root, "branch", "--show-current")
	if err != nil {
		return 0, "", failf(KindGit, "cannot resolve the current branch: %v", err)
	}
	if branch == "" {
		return 0, "", failf(KindGit, "detached HEAD: check out the branch the Micro work runs on, then rerun `new`")
	}
	evidence := filepath.Join(folder, "evidence")
	if st, err := os.Lstat(evidence); err == nil {
		if st.IsDir() {
			err = os.RemoveAll(evidence)
		} else {
			err = os.Remove(evidence) // symlink or file: never followed
		}
		if err != nil {
			return 0, "", err
		}
	}
	if err := os.Mkdir(evidence, 0o755); err != nil {
		return 0, "", err
	}
	if err := writeFresh(filepath.Join(folder, "request.md"), microRequestMD, true); err != nil {
		return 0, "", err
	}
	if err := writeFresh(filepath.Join(folder, ".gitignore"), microGitignore, false); err != nil {
		return 0, "", err
	}
	revision := max(floor+1, int(time.Now().Unix()))
	message := "new Micro work (previous: " + previous
	if previous == "cancelled" && cancel != "" {
		message += ": " + cancel
	}
	message += ")"
	// replaced, never deleted: at every interruption point events.jsonl keeps the floor or a higher revision
	if err := store.WriteMicroFile(root, "events.jsonl", store.EventLine(revision, "new", message)); err != nil {
		return 0, "", err
	}
	skeleton, err := json.MarshalIndent(microSkeleton(root, branch, revision), "", "  ")
	if err != nil {
		return 0, "", err
	}
	if err := store.WriteMicroFile(root, "tasks.json", append(skeleton, '\n')); err != nil {
		return 0, "", err
	}
	return revision, message, nil
}

// writeFresh creates path with text; a symlink at path is removed, never
// followed. replace: an existing regular file is rewritten too.
func writeFresh(path, text string, replace bool) error {
	if st, err := os.Lstat(path); err == nil {
		if st.Mode()&os.ModeSymlink == 0 && !replace {
			return nil
		}
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// previousRevision is the highest revision the previous work recorded, so
// revisions never repeat across works. tasks.json bounds every event; without
// its revision an unparseable event leaves no safe bound.
func previousRevision(raw, events []byte) (int, error) {
	known, haveKnown := revisionOf(raw)
	top := known
	for i, line := range strings.Split(string(events), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		rev, ok := revisionOf([]byte(line))
		if !ok && !haveKnown {
			return 0, failf(KindState, "cannot establish the previous revision: .axiom/tasks.json has none and .axiom/events.jsonl line %d is malformed; fix or remove that line and retry", i+1)
		}
		top = max(top, rev)
	}
	return top, nil
}

func revisionOf(doc []byte) (int, bool) {
	if doc == nil {
		return 0, false
	}
	var v struct {
		Revision *json.Number `json:"revision"`
	}
	if err := json.Unmarshal(doc, &v); err != nil || v.Revision == nil {
		return 0, false
	}
	n, err := v.Revision.Int64()
	if err != nil {
		return 0, false
	}
	return int(n), true
}

// microSkeleton: in Micro, execution_policy.integration_branch is the work's own
// branch, recorded at `new` and covered by the approval fingerprint; it is not
// the Macro integration branch.
func microSkeleton(root, branch string, revision int) *domain.Tracker {
	return &domain.Tracker{
		SchemaVersion: domain.SchemaVersion, Project: filepath.Base(root) + " (micro)", Revision: revision,
		RequirementsSource: domain.MicroRequest, StateOwner: "coordinator",
		AllowedStatuses:      []string{"TODO", "IN_PROGRESS", "REVIEW", "BLOCKED", "DONE"},
		AuthorizedMilestones: []string{}, PostReleaseMilestones: []string{},
		ExecutionPolicy: domain.ExecutionPolicy{
			PriorityOrder: []string{"P0", "P1", "P2"}, DependencyRequiredStatus: "DONE",
			ReviewPolicy:            map[string]string{"DEEP": "independent deep", "FAST": "self + gate", "STANDARD": "independent block"},
			ReleaseApprovalRequired: true, Protocol: "docs/DEVELOPMENT-PROTOCOL.md", ProtocolVersion: 2,
			DefaultAgentTopology: "single coordinator; fresh reviewer when required",
			ProvisionalStart:     "same review block only", MaxOpenBlocks: 1, Gates: map[string]string{},
			IntegrationBranch: branch,
		},
		Milestones: []domain.Milestone{{ID: "MICRO", TaskCount: 0}},
		Tasks:      []*domain.Task{},
	}
}
