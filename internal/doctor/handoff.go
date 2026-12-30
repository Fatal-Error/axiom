package doctor

import (
	"fmt"
	"path/filepath"
	"strings"

	"axiom/internal/domain"
	"axiom/internal/store"
)

// Handoff is the resume point computed from the tracker and Git on demand; it
// is never stored, so it cannot drift from the state it describes.
type Handoff struct {
	Project     string            `json:"project"`
	Revision    int               `json:"revision"`
	Branch      string            `json:"branch"` // "" when detached
	Head        string            `json:"head"`
	Integration string            `json:"integration_branch"`
	Dirty       []string          `json:"dirty"` // git status --porcelain, at most 20
	DirtyCount  int               `json:"dirty_count"`
	Unmerged    []string          `json:"unmerged_branches"`
	Status      domain.StatusData `json:"status"`
	Claims      []Claimed         `json:"claims"`
	Blocked     []Blocked         `json:"blocked"`
	Problems    []Check           `json:"problems"` // doctor warn and fail
}

type Claimed struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Owner   string `json:"owner"`
	Branch  string `json:"branch"`
	ClaimID string `json:"claim_id"`
}

type Blocked struct {
	ID           string `json:"id"`
	Reason       string `json:"reason"`
	Unblock      string `json:"unblock_condition"`
	ContinueWith string `json:"continue_with,omitempty"`
	Since        string `json:"since"`
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// BuildHandoff reads root (a repository top level with tasks.json). A tracker
// that loads but fails validation still yields a handoff: the errors are in
// Problems (doctor's tracker checks), so a broken state can be resumed from.
func BuildHandoff(root string) (*Handoff, error) {
	t, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		return nil, err
	}
	h := &Handoff{Project: t.Project, Revision: t.Revision, Integration: t.ExecutionPolicy.IntegrationBranch,
		Dirty: []string{}, Unmerged: []string{}, Status: domain.Status(t), Claims: []Claimed{}, Blocked: []Blocked{}, Problems: []Check{}}
	h.Branch, _ = store.GitOut(root, "branch", "--show-current")
	h.Head, _ = store.GitOut(root, "rev-parse", "--short=12", "HEAD")
	// raw output: GitOut trims, and porcelain lines may start with a space
	if out, err := store.GitCmd(root, "--no-optional-locks", "status", "--porcelain=v1").Output(); err == nil && len(out) > 0 {
		lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
		h.DirtyCount = len(lines)
		if len(lines) > 20 {
			lines = lines[:20]
		}
		h.Dirty = lines
	}
	if h.Integration != "" {
		// for-each-ref lists real branches only (git branch would add a detached HEAD entry)
		if out, err := store.GitOut(root, "for-each-ref", "--no-merged="+h.Integration, "--format=%(refname:short)", "refs/heads/"); err == nil && out != "" {
			h.Unmerged = strings.Split(out, "\n")
		}
	}
	for _, task := range t.Tasks {
		switch task.Status {
		case "IN_PROGRESS", "REVIEW":
			h.Claims = append(h.Claims, Claimed{task.ID, task.Status, str(task.Owner), str(task.Branch), str(task.ClaimID)})
		case "BLOCKED":
			b := Blocked{ID: task.ID}
			if task.Blocker != nil {
				b = Blocked{task.ID, task.Blocker.Reason, task.Blocker.UnblockCondition, task.Blocker.ContinueWith, task.Blocker.Since}
			}
			h.Blocked = append(h.Blocked, b)
		}
	}
	for _, c := range Run(root).Checks {
		if c.Level != OK {
			h.Problems = append(h.Problems, c)
		}
	}
	return h, nil
}

// Markdown renders the handoff briefly, for a human or an agent resuming.
func (h *Handoff) Markdown() string {
	var b strings.Builder
	branch := h.Branch
	if branch == "" {
		branch = "(detached)"
	}
	fmt.Fprintf(&b, "# Handoff — %s (rev %d)\n\n", h.Project, h.Revision)
	fmt.Fprintf(&b, "Branch %s @ %s · integration %s · uncommitted %d\n", branch, h.Head, h.Integration, h.DirtyCount)
	ms := []string{}
	for _, m := range h.Status.Milestones {
		ms = append(ms, fmt.Sprintf("%s %d/%d", m.ID, m.Done, m.Total))
	}
	fmt.Fprintf(&b, "Milestones: %s\n", strings.Join(ms, " · "))
	section := func(title string, items []string) {
		if len(items) > 0 {
			fmt.Fprintf(&b, "\n## %s\n\n- %s\n", title, strings.Join(items, "\n- "))
		}
	}
	items := []string{}
	for _, c := range h.Claims {
		items = append(items, fmt.Sprintf("%s %s owner=%s branch=%s claim=%s", c.ID, c.Status, c.Owner, c.Branch, c.ClaimID))
	}
	due := []string{}
	for _, m := range h.Status.RetroDue {
		due = append(due, m+": run the milestone-retrospective skill, then `axiom retrospective record` (no new plan starts before it)")
	}
	section("Retrospective due", due)
	due = []string{}
	for _, m := range h.Status.Reopened {
		due = append(due, m+": reopened before its retrospective was concluded, close it again (no new plan starts before it)")
	}
	section("Gates reopened", due)
	due = []string{}
	for _, u := range h.Status.Undecided {
		line := fmt.Sprintf("%s %s: %s (no new plan starts before it)", u.Milestone, u.Change, strings.Join(u.Options, " | "))
		if len(u.Waiting) > 0 {
			line += "; still to vote: " + strings.Join(u.Waiting, ", ")
		}
		due = append(due, line)
	}
	section("Proposals to decide", due)
	if r := h.Status.Run; r != nil {
		line := fmt.Sprintf("%s %s %s agent=%s milestones=%s (`axiom run status`)", r.ID, r.Mode, r.State, r.Agent, strings.Join(r.Milestones, ","))
		for _, p := range []string{r.Problem, r.Process} {
			if p != "" {
				line += " — " + p
			}
		}
		section("Run", []string{line})
	}
	section("In progress", items)
	items = []string{}
	for _, x := range h.Blocked {
		s := fmt.Sprintf("%s: %s — unblock: %s", x.ID, x.Reason, x.Unblock)
		if x.ContinueWith != "" {
			s += " (continue with " + x.ContinueWith + ")"
		}
		items = append(items, s)
	}
	section("Blocked", items)
	items = []string{}
	for _, r := range h.Status.Ready {
		items = append(items, fmt.Sprintf("%s %s %s %s", r.ID, r.Kind, r.ExecutionMode, r.Title))
	}
	section("Ready", items)
	section("Unmerged branches", h.Unmerged)
	items = []string{}
	for _, p := range h.Problems {
		items = append(items, fmt.Sprintf("[%s] %s: %s", p.Level, p.ID, p.Message))
	}
	section("Doctor", items)
	section("Uncommitted changes", h.Dirty)
	return b.String()
}
