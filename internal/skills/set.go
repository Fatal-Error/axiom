package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"axiom/internal/domain"
)

const (
	SourceDir  = ".axiom/skills" // project skills: <id>/SKILL.src.md
	SourceFile = "SKILL.src.md"
)

// builtin holds the skills shipped in the binary, as <id>/SKILL.src.md.
var builtin fs.FS

// Set is every known skill, built-in and project.
type Set struct {
	byID  map[string]*Skill
	built map[string]*Resolved // results of build: a shared requirement is resolved once
}

// bases hold the mandatory rules of each role; every other skill descends from them.
var bases = map[string]string{"implement": "implement-task", "review": "review-task", "retrospective": "milestone-retrospective"}

// Resolved is a skill with its inheritance applied.
type Resolved struct {
	Meta
	Chain    []string  `json:"chain"` // base first
	Sections []Section `json:"sections"`
	Origin   string    `json:"origin"`
	SHA256   string    `json:"sha256"` // resolved content, required skills included
	unfilled []string
}

// Load reads built-in and project skills. Problems are collected: the set holds
// the valid sources only. Symlinks are refused, never followed.
func Load(root string) (*Set, domain.Errors, error) {
	set := &Set{byID: map[string]*Skill{}, built: map[string]*Resolved{}}
	var errs domain.Errors
	add := func(id string, raw []byte, origin string) {
		s, perr := Parse(raw, origin)
		if len(perr) > 0 {
			for _, x := range perr {
				errs = append(errs, e(x.Code, "%s skill %s: %s", origin, id, x.Message))
			}
			return
		}
		if s.ID != id {
			errs = append(errs, e("skill.id", "%s skill in directory %s declares id %q", origin, id, s.ID))
			return
		}
		if set.byID[id] != nil {
			errs = append(errs, e("skill.id_reserved", "%s is a built-in skill: extend it under another id", id))
			return
		}
		set.byID[id] = s
	}
	if builtin != nil {
		dirs, err := fs.ReadDir(builtin, ".")
		if err != nil {
			return nil, nil, err
		}
		for _, d := range dirs {
			raw, err := fs.ReadFile(builtin, path.Join(d.Name(), SourceFile))
			if err != nil {
				return nil, nil, err
			}
			add(d.Name(), raw, OriginBuiltin)
		}
	}
	dir := root
	for _, part := range strings.Split(SourceDir, "/") {
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if errors.Is(err, fs.ErrNotExist) {
			return set, errs, nil
		}
		if err != nil {
			return nil, nil, err
		}
		if !info.IsDir() { // a symlink is not a directory for Lstat
			return nil, nil, fmt.Errorf("%s is not a real directory", dir)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	for _, d := range entries {
		file := filepath.Join(dir, d.Name(), SourceFile)
		if strings.HasPrefix(d.Name(), ".") {
			continue // files of editors and desktops
		}
		if !d.IsDir() {
			errs = append(errs, e("skill.source", "%s/%s is not a skill directory", SourceDir, d.Name()))
			continue
		}
		if info, err := os.Lstat(file); err != nil || !info.Mode().IsRegular() {
			errs = append(errs, e("skill.source", "%s/%s has no regular %s", SourceDir, d.Name(), SourceFile))
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			return nil, nil, err
		}
		add(d.Name(), raw, OriginProject)
	}
	return set, errs, nil
}

// IDs lists the known skills in order.
func (s *Set) IDs() []string {
	out := []string{}
	for id := range s.byID {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// Get returns one parsed source, nil if unknown.
func (s *Set) Get(id string) *Skill { return s.byID[id] }

// Resolve applies inheritance and refuses a skill with unfilled abstract sections.
func (s *Set) Resolve(id string) (*Resolved, domain.Errors) {
	r, errs := s.flatten(id)
	if len(errs) == 0 && len(r.unfilled) > 0 {
		return nil, domain.Errors{e("section.abstract_unfilled", "%s: abstract sections not filled: %s", id, strings.Join(r.unfilled, ", "))}
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return r, nil
}

// Abstract reports whether the skill is a base: valid, but not usable by itself.
func (r *Resolved) Abstract() bool { return len(r.unfilled) > 0 }

// flatten applies inheritance; a base skill may still have abstract sections.
func (s *Set) flatten(id string) (*Resolved, domain.Errors) {
	if errs := s.checkGraph(id); len(errs) > 0 {
		return nil, errs
	}
	r, errs := s.build(id)
	if len(errs) > 0 {
		return nil, errs
	}
	if b := bases[r.Role]; s.byID[b] != nil && !strings.HasPrefix(r.Chain[0], b+"@") {
		return nil, domain.Errors{e("skill.base_required", "%s: a skill of role %s must descend from %s, which holds the mandatory rules", id, r.Role, b)}
	}
	return r, nil
}

// checkGraph walks extends and requires from id: unknown skills and cycles.
func (s *Set) checkGraph(id string) domain.Errors {
	var errs domain.Errors
	state := map[string]int{} // 1 on the current path, 2 finished
	var walk func(id, code string, trail []string)
	walk = func(id, code string, trail []string) {
		trail = append(trail[:len(trail):len(trail)], id)
		if state[id] == 1 {
			errs = append(errs, e(code, "cycle: %s", strings.Join(trail, " -> ")))
			return
		}
		if state[id] == 2 {
			return
		}
		x := s.byID[id]
		if x == nil {
			errs = append(errs, e("skill.unknown", "unknown or invalid skill: %s", strings.Join(trail, " -> ")))
			return
		}
		state[id] = 1
		if x.Extends != "" {
			walk(x.Extends, "extends.cycle", trail)
		}
		for _, r := range x.Requires {
			walk(r, "requires.cycle", trail)
		}
		state[id] = 2
	}
	walk(id, "extends.cycle", nil)
	return errs
}

func (s *Set) build(id string) (*Resolved, domain.Errors) {
	if r := s.built[id]; r != nil {
		return r, nil
	}
	x := s.byID[id]
	r := &Resolved{Meta: x.Meta, Chain: []string{id + "@" + x.Version}, Sections: append([]Section{}, x.Sections...), Origin: x.Origin}
	var errs domain.Errors
	if x.Extends != "" {
		parent, perr := s.build(x.Extends)
		if len(perr) > 0 {
			return nil, perr
		}
		if r, errs = inherit(parent, x); len(errs) > 0 {
			return nil, errs
		}
	}
	for _, sec := range r.Sections {
		if sec.Kind == Abstract {
			r.unfilled = append(r.unfilled, sec.ID)
		}
	}
	required := map[string]string{}
	for _, dep := range r.Requires {
		d, derr := s.build(dep)
		if len(derr) > 0 {
			return nil, derr
		}
		if d.Abstract() {
			return nil, domain.Errors{e("section.abstract_unfilled", "%s requires %s, which has abstract sections", id, dep)}
		}
		required[dep] = d.SHA256
	}
	r.SHA256 = ""
	raw, err := json.Marshal(struct {
		*Resolved
		Required map[string]string `json:"required"`
	}{r, required})
	if err != nil {
		panic(err) // plain strings only
	}
	sum := sha256.Sum256(raw)
	r.SHA256 = hex.EncodeToString(sum[:])
	s.built[id] = r
	return r, nil
}

// inherit merges child over parent. The child may add; it can never redefine a
// final section or drop something the parent declares.
func inherit(p *Resolved, c *Skill) (*Resolved, domain.Errors) {
	var errs domain.Errors
	r := &Resolved{Meta: c.Meta, Chain: append(append([]string{}, p.Chain...), c.ID+"@"+c.Version), Origin: c.Origin}
	if r.Role == "" {
		r.Role = p.Role
	} else if r.Role != p.Role {
		errs = append(errs, e("inherit.role", "%s: role %s differs from %s of %s", c.ID, c.Role, p.Role, p.ID))
	}
	if r.Stack == "" {
		r.Stack = p.Stack
	} else if p.Stack != "" && r.Stack != p.Stack {
		errs = append(errs, e("inherit.stack", "%s: stack %s differs from %s of %s", c.ID, c.Stack, p.Stack, p.ID))
	}
	if r.Purpose == "" {
		r.Purpose = p.Purpose
	}
	list := func(name string, child *[]string, parent []string) {
		if len(*child) == 0 {
			*child = parent
			return
		}
		for _, v := range parent {
			if !contains(*child, v) {
				errs = append(errs, e("inherit.dropped", "%s: %s drops %q required by %s", c.ID, name, v, p.ID))
			}
		}
	}
	list("requires", &r.Requires, p.Requires)
	list("prerequisites", &r.Prerequisites, p.Prerequisites)
	list("capabilities", &r.Capabilities, p.Capabilities)
	list("evidence", &r.Evidence, p.Evidence)
	list("review_levels", &r.ReviewLevels, p.ReviewLevels)
	refs := func(name string, child *[]ContractRef, parent []ContractRef) {
		if len(*child) == 0 {
			*child = parent
		} else if m := missing(parent, *child); len(m) > 0 {
			errs = append(errs, e("inherit.dropped", "%s: %s drops %s required by %s", c.ID, name, strings.Join(m, ", "), p.ID))
		}
	}
	refs("inputs", &r.Inputs, p.Inputs)
	refs("outputs", &r.Outputs, p.Outputs)

	r.Sections = append([]Section{}, p.Sections...)
	at, titles := map[string]int{}, map[string]string{}
	for i, x := range r.Sections {
		at[x.ID] = i
		titles[strings.ToLower(x.Title)] = x.ID
	}
	for _, x := range c.Sections {
		if other := titles[strings.ToLower(x.Title)]; other != "" && other != x.ID {
			errs = append(errs, e("section.title", "%s: section %s repeats the title of section %s", c.ID, x.ID, other))
		}
		i, known := at[x.ID]
		switch {
		case !known:
			r.Sections = append(r.Sections, x)
		case r.Sections[i].Kind == Final:
			errs = append(errs, e("section.final_override", "%s redefines final section %s of %s", c.ID, x.ID, r.Sections[i].From))
		case x.Kind == Abstract:
			errs = append(errs, e("section.abstract_again", "%s: section %s already exists in %s and cannot become abstract", c.ID, x.ID, p.ID))
		default:
			r.Sections[i] = x
		}
	}
	return r, errs
}

// Info is one line of the validation report.
type Info struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	Origin   string `json:"origin"`
	Role     string `json:"role"`
	Stack    string `json:"stack,omitempty"`
	Extends  string `json:"extends,omitempty"`
	Abstract bool   `json:"abstract"` // base skill: usable only through a child
	SHA256   string `json:"sha256"`
}

// Validate checks every skill and every implementation/review pair before
// anything runs.
func (s *Set) Validate() ([]Info, domain.Errors) {
	infos := []Info{}
	var errs domain.Errors
	seen := map[domain.Error]bool{}
	add := func(list domain.Errors) {
		for _, x := range list {
			if !seen[x] { // a broken parent is reported once, not once per child
				seen[x] = true
				errs = append(errs, x)
			}
		}
	}
	byRole := map[string][]*Resolved{}
	for _, id := range s.IDs() {
		r, rerr := s.flatten(id)
		add(rerr)
		if len(rerr) > 0 {
			continue
		}
		infos = append(infos, Info{r.ID, r.Version, r.Origin, r.Role, r.Stack, r.Extends, r.Abstract(), r.SHA256})
		if !r.Abstract() {
			byRole[r.Role] = append(byRole[r.Role], r)
		}
	}
	for _, r := range append(append([]*Resolved{}, byRole["implement"]...), byRole["retrospective"]...) {
		add(CheckStep(r))
	}
	for _, r := range byRole["review"] {
		if len(byRole["implement"]) == 0 {
			add(CheckStep(r))
		}
		for _, impl := range byRole["implement"] {
			add(CheckStep(r, impl))
		}
	}
	return infos, errs
}
