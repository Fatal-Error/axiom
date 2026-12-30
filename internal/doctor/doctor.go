// Package doctor diagnoses a project (config, manifest drift, tracker and
// requirements baseline, claims, evidence artifacts, verification
// prerequisites) and builds the handoff from the real state. Both only read:
// nothing is written, no human decision is touched.
package doctor

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"axiom/internal/domain"
	"axiom/internal/project"
	"axiom/internal/skills"
	"axiom/internal/store"
	"axiom/internal/verify"
)

const (
	OK   = "ok"
	Warn = "warn" // drift or missing prerequisite: work can go on, look at it
	Fail = "fail" // the state is invalid or unusable
)

type Check struct {
	ID      string `json:"id"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

type Report struct {
	Root   string         `json:"root"`
	Checks []Check        `json:"checks"`
	Counts map[string]int `json:"counts"`
}

func (r *Report) add(id, level, format string, args ...interface{}) {
	r.Checks = append(r.Checks, Check{id, level, fmt.Sprintf(format, args...)})
	r.Counts[level]++
}

// Failed reports whether any check failed.
func (r *Report) Failed() bool { return r.Counts[Fail] > 0 }

// Run diagnoses the repository whose top level is root.
func Run(root string) *Report {
	r := &Report{Root: root, Checks: []Check{}, Counts: map[string]int{OK: 0, Warn: 0, Fail: 0}}
	if v, err := store.GitOut(root, "version"); err == nil {
		r.add("env.git", OK, "%s", v)
	}
	branch, _ := store.GitOut(root, "branch", "--show-current")
	if branch == "" {
		r.add("git.head", Warn, "HEAD is detached: writers need a branch")
	} else {
		r.add("git.head", OK, "on branch %s", branch)
	}
	cfg := r.config(root)
	r.manifest(root)
	r.skills(root)
	var t *domain.Tracker
	if _, err := os.Lstat(filepath.Join(root, "tasks.json")); cfg != nil && cfg.IntegrationBranch == "" && errors.Is(err, fs.ErrNotExist) {
		r.add("tracker", OK, "Micro only (no integration_branch, no Macro backlog): see `axiom --micro status`")
	} else {
		t = r.tracker(root)
	}
	integration := ""
	if t != nil {
		integration = t.ExecutionPolicy.IntegrationBranch
	}
	if integration == "" && cfg != nil {
		integration = cfg.IntegrationBranch
	}
	if cfg != nil && t != nil && t.ExecutionPolicy.IntegrationBranch != "" && cfg.IntegrationBranch != t.ExecutionPolicy.IntegrationBranch {
		r.add("config.integration_branch", Fail, "config says %q, tasks.json says %q", cfg.IntegrationBranch, t.ExecutionPolicy.IntegrationBranch)
	}
	if integration != "" {
		if _, err := store.GitOut(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+integration); err != nil {
			r.add("git.integration_branch", Fail, "integration branch %q does not exist", integration)
		} else {
			r.add("git.integration_branch", OK, "integration branch %s exists", integration)
		}
	}
	if t != nil {
		r.claims(root, t)
		r.evidence(root, t)
	}
	if cfg != nil {
		r.profiles(root)
	}
	return r
}

func (r *Report) config(root string) *project.Config {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(project.ConfigPath)))
	if errors.Is(err, fs.ErrNotExist) {
		r.add("config", Warn, "%s missing: run `axiom init` (verification profiles unavailable)", project.ConfigPath)
		return nil
	} else if err != nil {
		r.add("config", Fail, "%s: %v", project.ConfigPath, err)
		return nil
	}
	c, err := project.ParseConfigTOML(string(raw))
	if err != nil {
		r.add("config", Fail, "%s: %v", project.ConfigPath, err)
		return nil
	}
	if errs := c.Validate(); len(errs) > 0 {
		r.add("config", Fail, "%s: %s", project.ConfigPath, strings.Join(errs, "; "))
		return nil
	}
	r.add("config", OK, "%s valid", project.ConfigPath)
	return c
}

// manifest reports generated files that were removed (drift) or customized.
func (r *Report) manifest(root string) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(project.ManifestPath)))
	if errors.Is(err, fs.ErrNotExist) {
		return // not initialized: reported by config
	} else if err != nil {
		r.add("manifest", Fail, "%s: %v", project.ManifestPath, err)
		return
	}
	m, err := project.ParseManifest(raw)
	if err != nil {
		r.add("manifest", Fail, "%s: %v", project.ManifestPath, err)
		return
	}
	drift := 0
	for _, f := range m.Files {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f.Path)))
		if err != nil {
			r.add("manifest.file", Warn, "%s: generated file missing or unreadable (%v): `axiom init --plan` shows the repair", f.Path, err)
			drift++
			continue
		}
		if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != f.SHA256 {
			r.add("manifest.file", Warn, "%s: customized since generation (kept by init)", f.Path)
			drift++
		}
	}
	if drift == 0 {
		r.add("manifest", OK, "%d generated files unchanged (template %s)", len(m.Files), m.TemplateVersion)
	}
}

// skills reports compiled skills that differ from their sources; silent when the
// project never compiled any.
func (r *Report) skills(root string) {
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(skills.ManifestPath))); errors.Is(err, fs.ErrNotExist) {
		return
	}
	c, err := skills.PlanCompile(root, nil)
	if err != nil {
		r.add("skills", Fail, "%v", err)
		return
	}
	for _, x := range c.Conflicts {
		r.add("skills", Fail, "%s", x)
	}
	drift := len(c.Conflicts)
	for _, a := range c.Actions {
		switch a.Action {
		case project.ActCreate, project.ActUpdate:
			r.add("skills.file", Warn, "%s: missing or older than its source: `axiom skills compile --apply`", a.Path)
			drift++
		case project.ActKeepCustomized, project.ActKeepForeign:
			r.add("skills.file", Warn, "%s: %s (kept; proposal in %s)", a.Path, a.Reason, a.Proposal)
			drift++
		}
	}
	for _, x := range c.Stale {
		r.add("skills.file", Warn, "%s: its skill or adapter is no longer selected: delete it if unused", x)
		drift++
	}
	if drift == 0 && c.ManifestChanged {
		r.add("skills", Warn, "%s does not match the sources: `axiom skills compile --apply`", skills.ManifestPath)
	} else if drift == 0 {
		r.add("skills", OK, "%d compiled skills match their sources", len(c.Skills))
	}
}

func (r *Report) tracker(root string) *domain.Tracker {
	path := filepath.Join(root, "tasks.json")
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		r.add("tracker", Warn, "tasks.json missing: `axiom init` or `axiom import`")
		return nil
	}
	t, err := domain.Load(path)
	if err != nil {
		r.add("tracker", Fail, "tasks.json: %v", err)
		return nil
	}
	errs := append(domain.Validate(t, root), skills.CheckLock(root, t)...)
	for _, e := range errs {
		if e.Code == "baseline.sha256_mismatch" {
			r.add("tracker.baseline", Fail, "requirements drift: %s", e.Message)
		} else {
			r.add("tracker", Fail, "%s", e.Error())
		}
	}
	if len(errs) == 0 {
		r.add("tracker", OK, "tasks.json valid at revision %d, requirements baseline matches", t.Revision)
	}
	return t
}

// claims: active tasks whose recorded branch is gone cannot be resumed as is.
func (r *Report) claims(root string, t *domain.Tracker) {
	for _, task := range t.Tasks {
		if (task.Status != "IN_PROGRESS" && task.Status != "REVIEW") || task.Branch == nil || *task.Branch == "" {
			continue
		}
		if _, err := store.GitOut(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+*task.Branch); err != nil {
			r.add("claim.branch", Warn, "%s is %s on branch %s, which does not exist locally", task.ID, task.Status, *task.Branch)
		}
	}
}

// evidence: every recorded artifact must exist in the commit it was recorded at.
func (r *Report) evidence(root string, t *domain.Tracker) {
	type ref struct{ task, spec string }
	refs := []ref{}
	for _, task := range t.Tasks {
		for _, e := range task.Evidence {
			if e.HeadSHA == "" || e.Artifact == "" {
				continue
			}
			if strings.ContainsAny(e.Artifact, "\n\r") { // would break the one-line-per-object protocol
				r.add("evidence.artifact", Fail, "%s: artifact path %q contains a line break", task.ID, e.Artifact)
				continue
			}
			refs = append(refs, ref{task.ID, e.HeadSHA + ":" + e.Artifact})
		}
	}
	if len(refs) == 0 {
		return
	}
	in := strings.Builder{}
	for _, x := range refs {
		in.WriteString(x.spec + "\n")
	}
	cmd := store.GitCmd(root, "cat-file", "--batch-check=%(objecttype)")
	cmd.Stdin = strings.NewReader(in.String())
	out, err := cmd.Output()
	if err != nil {
		r.add("evidence", Fail, "git cat-file: %v", err)
		return
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) != len(refs) {
		r.add("evidence", Fail, "git cat-file answered %d lines for %d artifacts", len(lines), len(refs))
		return
	}
	missing := 0
	for i, line := range lines {
		if line != "blob" {
			r.add("evidence.artifact", Fail, "%s: %s is not a file in that commit (%s)", refs[i].task, refs[i].spec, line)
			missing++
		}
	}
	if missing == 0 {
		r.add("evidence", OK, "%d evidence artifacts present at their recorded commits", len(refs))
	}
}

// profiles: approval state and programs of each verification profile.
func (r *Report) profiles(root string) {
	ps, err := verify.Load(root, nil)
	if err != nil {
		r.add("verify", Fail, "%v", err)
		return
	}
	states, err := verify.Approvals(root, ps)
	if err != nil {
		r.add("verify", Fail, "%v", err)
		return
	}
	for _, p := range ps {
		switch {
		case len(p.Commands) == 0:
			r.add("verify.profile", Warn, "%s: no commands (declare [[verify]] entries)", p.ID)
		case states[p.ID] == "stale":
			r.add("verify.profile", Warn, "%s: definition changed since approval: NOT_RUN until approved again", p.ID)
		case states[p.ID] == "none":
			r.add("verify.profile", Warn, "%s: not approved: NOT_RUN until `axiom verify --approve --profile %s`", p.ID, p.ID)
		default:
			r.add("verify.profile", OK, "%s approved", p.ID)
		}
		for _, c := range p.Commands {
			prog := c.Argv[0]
			var err error
			if filepath.IsAbs(prog) {
				_, err = os.Stat(prog)
			} else if strings.ContainsAny(prog, `/\`) {
				_, err = os.Stat(filepath.Join(root, filepath.FromSlash(p.Path), filepath.FromSlash(prog)))
			} else {
				_, err = exec.LookPath(prog)
			}
			if err != nil {
				r.add("env.program", Warn, "%s %s: program %q not found", p.ID, c.Name, prog)
			}
		}
	}
}
