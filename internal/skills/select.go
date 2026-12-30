package skills

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"axiom/internal/domain"
	"axiom/internal/project"
)

// Request asks for the skill of one step of one task. Level comes from the plan.
type Request struct {
	Role         string
	Level        string
	Stack        string
	StackSource  string   // where Stack comes from, or why there is none
	Required     bool     // the plan demands the stack specialization: no fallback
	Evidence     []string // evidence types the task's criteria require
	Capabilities []string // declared by the agent, besides programs on PATH
	PlanOnly     bool     // what the plan fixes, not what this machine can run
}

// Selection is the resolver's answer, with the reason that can be checked.
type Selection struct {
	ID           string    `json:"id"`
	Version      string    `json:"version"`
	Origin       string    `json:"origin"`
	SHA256       string    `json:"sha256"`
	Role         string    `json:"role"`
	Stack        string    `json:"stack"` // requested stack
	StackSource  string    `json:"stack_source"`
	ReviewLevel  string    `json:"review_level"` // always the level of the plan
	Fallback     bool      `json:"fallback"`
	Reason       string    `json:"reason"`
	Capabilities []string  `json:"capabilities"`
	Evidence     []string  `json:"evidence"`
	Path         string    `json:"path"`     // compiled file
	Compiled     string    `json:"compiled"` // current | outdated | missing
	Resolved     *Resolved `json:"-"`
}

// lookPath finds a program that satisfies a capability of the same name.
var lookPath = exec.LookPath

// Select picks the specialization for the stack, or the generic skill with a
// stated reason. It refuses rather than weaken the task: a required
// specialization, a capability, an evidence type or the review level.
func (s *Set) Select(root string, q Request) (*Selection, domain.Errors) {
	if !roles[q.Role] {
		return nil, domain.Errors{e("resolve.role", "unknown role %q", q.Role)}
	}
	if !domain.ValidMode(q.Level) {
		return nil, domain.Errors{e("resolve.review_level", "the task has no valid review level (%q)", q.Level)}
	}
	var special, generic []*Resolved
	for _, id := range s.IDs() {
		r, errs := s.flatten(id)
		if len(errs) > 0 {
			return nil, errs // an invalid skill may be the one that should win
		}
		if r.Role != q.Role || r.Abstract() {
			continue
		}
		if r.Stack == "" {
			generic = append(generic, r)
		} else if r.Stack == q.Stack {
			special = append(special, r)
		}
	}
	fallback, reason := false, "specialization for stack "+q.Stack+" ("+q.StackSource+")"
	pool := special
	if len(special) == 0 {
		why := "no " + q.Role + " skill specializes in stack " + q.Stack
		if q.Stack == "" {
			why = "no single stack: " + q.StackSource
		}
		if q.Required {
			return nil, domain.Errors{e("resolve.specialization_missing", "the plan requires a stack specialization, but %s", why)}
		}
		fallback, reason, pool = true, why+"; generic skill used", generic
	}
	r, errs := pick(pool, q.Role)
	if len(errs) > 0 {
		return nil, errs
	}
	needed := []string{}
	for _, x := range s.withRequired(r) {
		if !contains(x.ReviewLevels, q.Level) {
			errs = append(errs, e("resolve.review_level", "%s does not support review level %s set by the plan (supports: %s)", x.ID, q.Level, strings.Join(x.ReviewLevels, ", ")))
		}
		for _, c := range x.Capabilities {
			if !contains(needed, c) {
				needed = append(needed, c)
			}
		}
	}
	if q.Role == "implement" && contains(q.Evidence, "browser") && !contains(needed, "browser") {
		needed = append(needed, "browser") // no browser, no browser evidence
	}
	for _, c := range needed {
		if q.PlanOnly || contains(q.Capabilities, c) {
			continue
		}
		if _, err := lookPath(c); err != nil {
			errs = append(errs, e("resolve.capability_missing", "%s needs capability %q: no such program on PATH and not declared with --capability", r.ID, c))
		}
	}
	if q.Role == "implement" {
		errs = append(errs, CheckEvidence(r, q.Evidence)...)
	}
	errs = append(errs, CheckStep(r, before(s, r)...)...)
	if len(errs) > 0 {
		return nil, errs
	}
	sel := &Selection{ID: r.ID, Version: r.Version, Origin: r.Origin, SHA256: r.SHA256, Role: r.Role, Stack: q.Stack, StackSource: q.StackSource,
		ReviewLevel: q.Level, Fallback: fallback, Reason: reason, Capabilities: needed, Evidence: append([]string{}, r.Evidence...),
		Path: path.Join(commonDir, r.ID, "SKILL.md"), Compiled: "missing", Resolved: r}
	if raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(sel.Path))); err == nil {
		sel.Compiled = "outdated"
		if strings.ReplaceAll(string(raw), "\r\n", "\n") == string(Render(r)) {
			sel.Compiled = "current"
		}
	}
	return sel, nil
}

// withRequired is r followed by every skill it requires, directly or not: their
// limits apply to the task as much as its own.
func (s *Set) withRequired(r *Resolved) []*Resolved {
	out := []*Resolved{r}
	seen := map[string]bool{r.ID: true}
	for i := 0; i < len(out); i++ {
		for _, id := range out[i].Requires {
			if x, errs := s.build(id); !seen[id] && len(errs) == 0 {
				seen[id] = true
				out = append(out, x)
			}
		}
	}
	return out
}

// before returns the implementation skills a review step may follow: the
// contract must hold with each, since the reviewer does not choose.
func before(s *Set, r *Resolved) []*Resolved {
	out := []*Resolved{}
	if r.Role == "review" {
		for _, id := range s.IDs() {
			if x, errs := s.Resolve(id); len(errs) == 0 && x.Role == "implement" {
				out = append(out, x)
			}
		}
	}
	return out
}

// pick prefers a project skill over the built-in one it specializes; two
// project candidates are ambiguous and never guessed.
func pick(pool []*Resolved, role string) (*Resolved, domain.Errors) {
	own := []*Resolved{}
	for _, r := range pool {
		if r.Origin == OriginProject {
			own = append(own, r)
		}
	}
	if len(own) > 0 {
		pool = own
	}
	if len(pool) == 0 {
		return nil, domain.Errors{e("resolve.none", "no usable %s skill", role)}
	}
	if len(pool) > 1 {
		ids := []string{}
		for _, r := range pool {
			ids = append(ids, r.ID)
		}
		return nil, domain.Errors{e("resolve.ambiguous", "several %s skills apply: %s", role, strings.Join(ids, ", "))}
	}
	return pool[0], nil
}

// ProjectStack is the only code stack of the project, from the config or from
// detection, with its source; "" when there is none or more than one.
func ProjectStack(root string) (stack, source string, err error) {
	kinds := []string{}
	add := func(kind string) {
		if kind != "compose" && kind != "generic" && !contains(kinds, kind) { // infrastructure is not a language
			kinds = append(kinds, kind)
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(project.ConfigPath)))
	switch {
	case err == nil:
		c, err := project.ParseConfigTOML(string(raw))
		if err != nil {
			return "", "", err
		}
		source = project.ConfigPath
		for _, x := range c.Stacks {
			add(x.Kind)
		}
	case errors.Is(err, fs.ErrNotExist):
		d, err := project.Detect(root)
		if err != nil {
			return "", "", err
		}
		source = "detected"
		for _, x := range d.Stacks {
			add(x.Kind)
		}
	default:
		return "", "", err
	}
	switch len(kinds) {
	case 0:
		return "", source + ", no known stack", nil
	case 1:
		return kinds[0], source, nil
	}
	return "", source + ", several stacks (" + strings.Join(kinds, ", ") + "): choose one with --stack", nil
}
