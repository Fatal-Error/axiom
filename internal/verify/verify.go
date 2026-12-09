// Package verify runs the verification profiles of a project: one per stack
// declared in .axiom/config.toml, with built-in or [[verify]] commands. Commands
// run as argv (no shell) with a timeout, a minimal environment and no stdin, and
// only after the exact profile definition was approved locally: a repository
// can declare commands but cannot approve them (approvals live in the Git
// directory, outside the tree, and are bound to the definition's fingerprint).
package verify

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"axiom/internal/project"
	"axiom/internal/store"
)

const (
	StatusPass    = "PASS"
	StatusFail    = "FAIL"
	StatusTimeout = "TIMEOUT"
	StatusError   = "ERROR"   // could not run or finish normally (program missing, unsafe directory, interrupted, killed by a signal, output left open)
	StatusNotRun  = "NOT_RUN" // never PASS: not approved or nothing to run

	DefaultTimeout = 600 // seconds
	tailLines      = 20
)

// ErrInput marks a missing or invalid configuration, approval file or selection.
var ErrInput = errors.New("invalid input")

type Command struct {
	Name           string   `json:"name"`
	Argv           []string `json:"argv"`
	TimeoutSeconds int      `json:"timeout_seconds"`
}

type Profile struct {
	ID          string    `json:"id"` // kind@path
	Kind        string    `json:"kind"`
	Path        string    `json:"path"`
	Builtin     bool      `json:"builtin"`
	Commands    []Command `json:"commands"`
	Fingerprint string    `json:"fingerprint"`
}

type Result struct {
	Command
	Status     string   `json:"status"`
	ExitCode   *int     `json:"exit_code"`
	DurationMS int64    `json:"duration_ms"`
	Log        string   `json:"log,omitempty"`
	Tail       []string `json:"tail,omitempty"`
	Reason     string   `json:"reason,omitempty"`
}

type ProfileReport struct {
	Profile
	Approved bool     `json:"approved"`
	Status   string   `json:"status"`
	Reason   string   `json:"reason,omitempty"`
	Results  []Result `json:"results"`
}

type Report struct {
	Profiles []ProfileReport `json:"profiles"`
	Summary  map[string]int  `json:"summary"` // commands per status; profiles NOT_RUN count as not_run_profiles; commands an interrupt kept from starting as not_started
	LogDir   string          `json:"log_dir,omitempty"`
}

// builtin returns the default commands of a stack kind (none for generic).
func builtin(kind string) [][]string {
	python := []string{"python3", "-m", "pytest"}
	if runtime.GOOS == "windows" {
		python = []string{"py", "-3", "-m", "pytest"}
	}
	return map[string][][]string{
		"go":      {{"go", "vet", "./..."}, {"go", "test", "./..."}},
		"rust":    {{"cargo", "test"}},
		"node":    {{"npm", "test"}},
		"php":     {{"composer", "validate", "--strict"}, {"vendor/bin/phpunit"}},
		"python":  {python},
		"compose": {{"docker", "compose", "config", "--quiet"}},
	}[kind]
}

var builtinNames = map[string][]string{"go": {"vet", "test"}, "rust": {"test"}, "node": {"test"},
	"php": {"validate", "phpunit"}, "python": {"pytest"}, "compose": {"config"}}

// Profiles resolves one profile per declared stack, in config order.
func Profiles(c *project.Config) []Profile {
	out := []Profile{}
	for _, s := range c.Stacks {
		p := Profile{ID: s.Kind + "@" + s.Path, Kind: s.Kind, Path: s.Path, Commands: []Command{}}
		for _, v := range c.Verify {
			if v.Stack == s.Kind && v.Path == s.Path {
				t := v.TimeoutSeconds
				if t == 0 {
					t = DefaultTimeout
				}
				p.Commands = append(p.Commands, Command{v.Name, append([]string{}, v.Argv...), t})
			}
		}
		if len(p.Commands) == 0 {
			for i, argv := range builtin(s.Kind) {
				p.Commands = append(p.Commands, Command{builtinNames[s.Kind][i], argv, DefaultTimeout})
				p.Builtin = true
			}
		}
		raw, _ := json.Marshal(struct {
			Kind, Path string
			Commands   []Command
		}{p.Kind, p.Path, p.Commands})
		sum := sha256.Sum256(raw)
		p.Fingerprint = hex.EncodeToString(sum[:])
		out = append(out, p)
	}
	return out
}

// Load reads and validates the project config and resolves the selected
// profiles (all when ids is empty).
func Load(root string, ids []string) ([]Profile, error) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(project.ConfigPath)))
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v (run `axiom init`)", ErrInput, project.ConfigPath, err)
	}
	c, err := project.ParseConfigTOML(string(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrInput, project.ConfigPath, err)
	}
	if errs := c.Validate(); len(errs) > 0 {
		return nil, fmt.Errorf("%w: %s: %s", ErrInput, project.ConfigPath, strings.Join(errs, "; "))
	}
	all := Profiles(c)
	if len(ids) == 0 {
		return all, nil
	}
	byID := map[string]Profile{}
	for _, p := range all {
		byID[p.ID] = p
	}
	out := []Profile{}
	picked := map[string]bool{}
	for _, id := range ids {
		if picked[id] {
			continue // a profile runs once however often it is named
		}
		picked[id] = true
		p, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("%w: unknown profile %q (declared: %s)", ErrInput, id, ids2(all))
		}
		out = append(out, p)
	}
	return out, nil
}

func ids2(ps []Profile) string {
	s := []string{}
	for _, p := range ps {
		s = append(s, p.ID)
	}
	if len(s) == 0 {
		return "none"
	}
	return strings.Join(s, ", ")
}

// approvals is <git-common-dir>/axiom/verify-approvals.json: profile id → fingerprint.
type approvals struct {
	SchemaVersion int               `json:"schema_version"`
	Profiles      map[string]string `json:"profiles"`
}

func axiomDir(root string) (string, error) {
	common, err := store.GitOut(root, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(common) {
		common = filepath.Join(root, common)
	}
	return filepath.Join(common, "axiom"), nil
}

func readApprovals(dir string) (*approvals, error) {
	a := &approvals{SchemaVersion: 1, Profiles: map[string]string{}}
	raw, err := os.ReadFile(filepath.Join(dir, "verify-approvals.json"))
	if errors.Is(err, os.ErrNotExist) {
		return a, nil
	} else if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(a); err != nil || a.SchemaVersion != 1 || a.Profiles == nil {
		return nil, fmt.Errorf("%w: %s is not a valid approvals file (schema_version 1): %v", ErrInput, filepath.Join(dir, "verify-approvals.json"), err)
	}
	return a, nil
}

// Approvals reports per profile id "approved", "stale" (approved for another
// definition: it would not run) or "none".
func Approvals(root string, profiles []Profile) (map[string]string, error) {
	dir, err := axiomDir(root)
	if err != nil {
		return nil, err
	}
	a, err := readApprovals(dir)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, p := range profiles {
		switch fp, ok := a.Profiles[p.ID]; {
		case ok && fp == p.Fingerprint:
			out[p.ID] = "approved"
		case ok:
			out[p.ID] = "stale"
		default:
			out[p.ID] = "none"
		}
	}
	return out, nil
}

// Approve records the current fingerprint of each profile with commands. It is
// the explicit, local consent to run exactly those commands.
func Approve(root string, profiles []Profile) error {
	dir, err := axiomDir(root)
	if err != nil {
		return err
	}
	a, err := readApprovals(dir)
	if err != nil {
		return err
	}
	for _, p := range profiles {
		if len(p.Commands) > 0 {
			a.Profiles[p.ID] = p.Fingerprint
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, _ := json.MarshalIndent(a, "", "  ")
	tmp, err := os.CreateTemp(dir, ".verify-approvals-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return store.Replace(tmp.Name(), filepath.Join(dir, "verify-approvals.json"))
}

// Run executes every approved profile; unapproved or empty ones are NOT_RUN
// and none of their commands is started. Cancelling ctx (an interrupt) kills
// the running command's process tree and starts nothing more.
func Run(ctx context.Context, root string, profiles []Profile) (*Report, error) {
	dir, err := axiomDir(root)
	if err != nil {
		return nil, err
	}
	a, err := readApprovals(dir)
	if err != nil {
		return nil, err
	}
	rep := &Report{Profiles: []ProfileReport{}, Summary: map[string]int{StatusPass: 0, StatusFail: 0, StatusTimeout: 0, StatusError: 0, "not_run_profiles": 0, "not_started": 0}}
	logDir := filepath.Join(dir, "verify", time.Now().UTC().Format("20060102T150405.000000000Z"))
	n := 0
	for _, p := range profiles {
		pr := ProfileReport{Profile: p, Approved: a.Profiles[p.ID] == p.Fingerprint, Results: []Result{}}
		switch {
		case ctx.Err() != nil:
			pr.Status, pr.Reason = StatusNotRun, "interrupted before start"
		case len(p.Commands) == 0:
			pr.Status, pr.Reason = StatusNotRun, "no commands: declare [[verify]] entries for this profile"
		case !pr.Approved:
			pr.Status, pr.Reason = StatusNotRun, "not approved: review the commands, then `axiom verify --approve --profile "+p.ID+"`"
		}
		if pr.Status == StatusNotRun {
			rep.Summary["not_run_profiles"]++
			rep.Profiles = append(rep.Profiles, pr)
			continue
		}
		if err := os.MkdirAll(logDir, 0o755); err != nil {
			return nil, err
		}
		rep.LogDir = logDir
		pr.Status = StatusPass
		wd, reason := workDir(root, p.Path)
		for _, c := range p.Commands {
			if ctx.Err() != nil {
				break // interrupted: the remaining commands never start
			}
			n++
			var r Result
			if reason != "" {
				r = Result{Command: c, Status: StatusError, Reason: reason}
			} else {
				r = execute(ctx, wd, c, filepath.Join(logDir, fmt.Sprintf("%02d-%s-%s.log", n, safe(p.ID), c.Name)))
			}
			rep.Summary[r.Status]++
			if r.Status != StatusPass {
				pr.Status = StatusFail
			}
			pr.Results = append(pr.Results, r)
		}
		if skipped := len(p.Commands) - len(pr.Results); skipped > 0 { // interrupted before these started
			pr.Status, pr.Reason = StatusFail, fmt.Sprintf("interrupted: %d of %d commands not started", skipped, len(p.Commands))
			rep.Summary["not_started"] += skipped
		}
		rep.Profiles = append(rep.Profiles, pr)
	}
	return rep, nil
}

// ExitCode: 0 all PASS; 1 something failed, timed out, could not run or was
// cut off by an interrupt; 3 nothing failed but something was NOT_RUN (or
// nothing was selected).
func ExitCode(r *Report) int {
	if r.Summary[StatusFail]+r.Summary[StatusTimeout]+r.Summary[StatusError]+r.Summary["not_started"] > 0 {
		return 1
	}
	if r.Summary["not_run_profiles"] > 0 || r.Summary[StatusPass] == 0 {
		return 3
	}
	return 0
}

var unsafeChars = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

func safe(s string) string { return unsafeChars.ReplaceAllString(s, "_") }

// workDir resolves the profile directory and refuses one that is missing or
// leaves the repository through a symlink.
func workDir(root, rel string) (string, string) {
	r, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err.Error()
	}
	d, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return "", "profile directory: " + err.Error()
	}
	if back, err := filepath.Rel(r, d); err != nil || back == ".." || strings.HasPrefix(back, ".."+string(filepath.Separator)) {
		return "", "profile directory leaves the repository"
	}
	if st, err := os.Stat(d); err != nil || !st.IsDir() {
		return "", "profile directory is not a directory"
	}
	return d, ""
}

// envAllow are the only variables a command inherits: enough to find tools and
// a home or temp directory, nothing else (tokens and secrets stay out).
var envAllow = []string{"PATH", "HOME", "USERPROFILE", "TMPDIR", "TMP", "TEMP", "LANG", "LC_ALL",
	"SYSTEMROOT", "SYSTEMDRIVE", "WINDIR", "COMSPEC", "PATHEXT", "APPDATA", "LOCALAPPDATA", "PROGRAMDATA", "PROGRAMFILES"}

func minimalEnv() []string {
	env := []string{}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		for _, a := range envAllow {
			if strings.EqualFold(k, a) { // Windows names are case-insensitive
				env = append(env, kv)
			}
		}
	}
	sort.Strings(env)
	return env
}

// tail keeps the last bytes written.
type tail struct{ b []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > 64<<10 {
		t.b = t.b[len(t.b)-64<<10:]
	}
	return len(p), nil
}

func (t *tail) lines() []string {
	s := strings.ToValidUTF8(strings.ReplaceAll(string(t.b), "\r\n", "\n"), "�")
	ls := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(ls) > tailLines {
		ls = ls[len(ls)-tailLines:]
	}
	for i, l := range ls {
		if len(l) > 400 {
			ls[i] = strings.ToValidUTF8(l[:400], "") + "…"
		}
	}
	if len(ls) == 1 && ls[0] == "" {
		return nil
	}
	return ls
}

func execute(parent context.Context, dir string, c Command, logPath string) Result {
	r := Result{Command: c, Log: logPath}
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		r.Status, r.Reason = StatusError, "log: "+err.Error()
		return r
	}
	defer f.Close()
	ctx, cancel := context.WithTimeout(parent, time.Duration(c.TimeoutSeconds)*time.Second)
	defer cancel()
	t := &tail{}
	cmd := exec.CommandContext(ctx, c.Argv[0], c.Argv[1:]...)
	cmd.Dir, cmd.Env, cmd.Stdin = dir, minimalEnv(), nil
	out := io.MultiWriter(f, t)
	cmd.Stdout, cmd.Stderr = out, out
	cmd.WaitDelay = 5 * time.Second // pipes kept open by leftover children
	killTree(cmd)
	start := time.Now()
	err = cmd.Run()
	r.DurationMS = time.Since(start).Milliseconds()
	r.Tail = t.lines()
	var exitErr *exec.ExitError
	switch {
	case parent.Err() != nil:
		r.Status, r.Reason = StatusError, "interrupted: process tree killed"
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		r.Status, r.Reason = StatusTimeout, fmt.Sprintf("killed (process tree) after %ds", c.TimeoutSeconds)
	case err == nil:
		r.Status, r.ExitCode = StatusPass, new(int)
	case errors.As(err, &exitErr) && exitErr.ExitCode() >= 0:
		code := exitErr.ExitCode()
		r.Status, r.ExitCode = StatusFail, &code
	default:
		r.Status, r.Reason = StatusError, err.Error()
	}
	return r
}
