package project

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/domain"
)

// snapshot maps every path under root (except .git and, optionally, Axiom
// backups) to its type and content hash or link target.
func snapshot(t *testing.T, root string, withBackups bool) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if rel == ".git" || (!withBackups && rel == ".axiom/backup") {
			return fs.SkipDir
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			target, _ := os.Readlink(p)
			out[rel] = "link:" + target
		case info.IsDir():
			out[rel] = "dir"
		default:
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			h := sha256.Sum256(b)
			out[rel] = info.Mode().Perm().String() + ":" + hex.EncodeToString(h[:])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func diff(a, b map[string]string) []string {
	out := []string{}
	for k, v := range a {
		if b[k] != v {
			out = append(out, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			out = append(out, k)
		}
	}
	return out
}

func plan(t *testing.T, root string, opts InitOptions) *InitPlan {
	t.Helper()
	p, err := PlanInit(root, opts)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	return p
}

func apply(t *testing.T, root string, opts InitOptions) (*InitPlan, *ApplyResult) {
	t.Helper()
	p := plan(t, root, opts)
	res, err := ApplyInit(p)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	return p, res
}

func actionOf(p *InitPlan, rel string) FileAction {
	for _, a := range p.Actions {
		if a.Path == rel {
			return a
		}
	}
	return FileAction{}
}

func backups(t *testing.T, root string) []string {
	t.Helper()
	entries, _ := os.ReadDir(filepath.Join(root, ".axiom", "backup"))
	out := []string{}
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out
}

var claude = InitOptions{Adapters: []string{"claude", "gemini"}, AdaptersSet: true}

func TestInitIdempotentAndPreservesCustomizations(t *testing.T) {
	root := newRepo(t, "main")
	before := snapshot(t, root, true)
	if p := plan(t, root, claude); !p.Writes() || len(diff(before, snapshot(t, root, true))) != 0 {
		t.Fatal("--plan must write nothing")
	}
	_, res := apply(t, root, claude)
	if len(res.Written) == 0 || res.BackupDir == "" {
		t.Fatalf("first apply wrote nothing: %+v", res)
	}
	tr, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if errs := domain.Validate(tr, root); len(errs) != 0 {
		t.Fatalf("generated tracker invalid: %v", errs)
	}

	// Second run: nothing written, no backup, identical tree.
	first := snapshot(t, root, true)
	p, res := apply(t, root, InitOptions{})
	if len(res.Written) != 0 || res.BackupDir != "" || p.Writes() {
		t.Fatalf("second apply must be a no-op: %+v", res)
	}
	if d := diff(first, snapshot(t, root, true)); len(d) != 0 {
		t.Fatalf("second apply changed %v", d)
	}

	// The project customizes a managed file and fills its own files.
	write(t, root, "AGENTS.md", "# our own rules\n")
	write(t, root, "tasks.json", strings.Replace(readFile(t, root, "tasks.json"), `"authorized_milestones": []`, `"authorized_milestones": ["M1"]`, 1))
	write(t, root, "docs/PROGRESS.md", "# progress\nreal work\n")
	edited := snapshot(t, root, false)
	p, _ = apply(t, root, InitOptions{})
	if a := actionOf(p, "AGENTS.md"); a.Action != ActKeepCustomized || a.Proposal != ".axiom/proposals/AGENTS.md" {
		t.Fatalf("customized AGENTS.md: %+v", a)
	}
	for _, rel := range []string{"tasks.json", "docs/PROGRESS.md"} {
		if a := actionOf(p, rel); a.Action != ActKeepProject {
			t.Fatalf("%s must stay project-owned: %+v", rel, a)
		}
	}
	after := snapshot(t, root, false)
	for _, rel := range []string{"AGENTS.md", "tasks.json", "docs/PROGRESS.md"} {
		if after[rel] != edited[rel] {
			t.Fatalf("%s was modified", rel)
		}
	}
	if !strings.Contains(readFile(t, root, ".axiom/proposals/AGENTS.md"), "Agent instructions") {
		t.Fatal("proposal for the customized file missing")
	}
	// And the run after that is a no-op again.
	stable := snapshot(t, root, true)
	if _, res := apply(t, root, InitOptions{}); len(res.Written) != 0 {
		t.Fatalf("idempotency lost after customization: %v", res.Written)
	}
	if d := diff(stable, snapshot(t, root, true)); len(d) != 0 {
		t.Fatalf("no-op run changed %v", d)
	}
}

func readFile(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// outdate rewrites a managed file as an older template would have, recording it
// in the manifest as unmodified, so the next apply has to update it.
func outdate(t *testing.T, root, rel string) {
	t.Helper()
	old := "# older template\n"
	write(t, root, rel, old)
	raw := readFile(t, root, ManifestPath)
	m, err := ParseManifest([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	for i := range m.Files {
		if m.Files[i].Path == rel {
			m.Files[i].SHA256 = sum([]byte(old))
		}
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	write(t, root, ManifestPath, string(b)+"\n")
}

func TestInitUpdatesUnmodifiedManagedFilesWithBackup(t *testing.T) {
	root := newRepo(t, "main")
	apply(t, root, claude)
	outdate(t, root, "docs/DEVELOPMENT-PROTOCOL.md")
	p, res := apply(t, root, InitOptions{})
	if a := actionOf(p, "docs/DEVELOPMENT-PROTOCOL.md"); a.Action != ActUpdate {
		t.Fatalf("outdated managed file: %+v", a)
	}
	saved := readFile(t, root, res.BackupDir+"/files/docs/DEVELOPMENT-PROTOCOL.md")
	if saved != "# older template\n" {
		t.Fatalf("backup must hold the replaced content, got %q", saved)
	}
	var j Journal
	if err := json.Unmarshal([]byte(readFile(t, root, res.BackupDir+"/journal.json")), &j); err != nil || j.Status != "complete" {
		t.Fatalf("journal: %+v %v", j, err)
	}
	if readFile(t, root, ".axiom/backup/.gitignore") == "" {
		t.Fatal("backups must be ignored by Git")
	}
}

func TestInitCollisionsAndForeignFiles(t *testing.T) {
	root := newRepo(t, "main")
	write(t, root, "CLAUDE.md", "# team rules\n")
	p := plan(t, root, claude)
	ref, _ := PlanInit(newRepo(t, "main"), claude)
	write(t, root, "GEMINI.md", string(actionOf(ref, "GEMINI.md").content)) // identical to the template
	p = plan(t, root, claude)
	if a := actionOf(p, "CLAUDE.md"); a.Action != ActKeepForeign || !a.proposal {
		t.Fatalf("foreign CLAUDE.md: %+v", a)
	}
	if a := actionOf(p, "GEMINI.md"); a.Action != ActAdopt || a.write {
		t.Fatalf("identical GEMINI.md: %+v", a)
	}
	before := readFile(t, root, "CLAUDE.md")
	if _, err := ApplyInit(p); err != nil {
		t.Fatal(err)
	}
	if readFile(t, root, "CLAUDE.md") != before {
		t.Fatal("a foreign file was overwritten")
	}
	m, err := ParseManifest([]byte(readFile(t, root, ManifestPath)))
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, f := range m.Files {
		listed[f.Path] = true
	}
	if listed["CLAUDE.md"] || !listed["GEMINI.md"] || listed["tasks.json"] || !listed["AGENTS.md"] {
		t.Fatalf("manifest: %+v", m.Files)
	}
}

func TestInitRefusesSymlinksAndUnsafePaths(t *testing.T) {
	outside := t.TempDir()
	write(t, outside, "victim.md", "outside\n")
	cases := map[string]func(root string){
		"file symlink": func(root string) {
			symlinkOrSkip(t, filepath.Join(outside, "victim.md"), filepath.Join(root, "AGENTS.md"))
		},
		"parent symlink": func(root string) {
			symlinkOrSkip(t, outside, filepath.Join(root, "docs"))
		},
		"axiom dir symlink": func(root string) {
			symlinkOrSkip(t, outside, filepath.Join(root, ".axiom"))
		},
		"proposal dir symlink": func(root string) {
			write(t, root, "AGENTS.md", "# ours\n")
			if err := os.MkdirAll(filepath.Join(root, ".axiom"), 0o755); err != nil {
				t.Fatal(err)
			}
			symlinkOrSkip(t, outside, filepath.Join(root, ".axiom", "proposals"))
		},
		"directory in place of a file": func(root string) {
			if err := os.MkdirAll(filepath.Join(root, "docs", "TASKS.md"), 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"file in place of a directory": func(root string) {
			write(t, root, "docs", "not a dir\n")
		},
	}
	for name, setup := range cases {
		root := newRepo(t, "main")
		setup(root)
		before, outBefore := snapshot(t, root, true), snapshot(t, outside, true)
		p := plan(t, root, claude)
		if len(p.Conflicts) == 0 {
			t.Fatalf("%s: conflict expected", name)
		}
		if _, err := ApplyInit(p); err == nil {
			t.Fatalf("%s: apply must refuse", name)
		}
		if d := diff(before, snapshot(t, root, true)); len(d) != 0 {
			t.Fatalf("%s: repository changed: %v", name, d)
		}
		if d := diff(outBefore, snapshot(t, outside, true)); len(d) != 0 {
			t.Fatalf("%s: wrote outside the repository: %v", name, d)
		}
	}

	// Traversal through Axiom's own inputs is refused as input errors.
	root := newRepo(t, "main")
	sha := strings.Repeat("0", 64)
	write(t, root, ManifestPath, `{"schema_version":1,"template_version":"0.1.0","files":[{"path":"../victim.md","sha256":"`+sha+`"}]}`)
	if _, err := PlanInit(root, claude); !errors.Is(err, ErrInput) {
		t.Fatalf("traversal in manifest: %v", err)
	}
	root = newRepo(t, "main")
	write(t, root, ConfigPath, "schema_version = 1\nproject = \"p\"\nintegration_branch = \"main\"\ntracker = \"../tasks.json\"\nadapters = []\n")
	if _, err := PlanInit(root, InitOptions{}); !errors.Is(err, ErrInput) {
		t.Fatalf("traversal in config: %v", err)
	}
	for _, rel := range []string{"../x", "/etc/passwd", "a/../../x", `a\b`, ""} {
		if unsafePath(root, rel) == "" {
			t.Fatalf("%q must be unsafe", rel)
		}
	}
}

// TestInitPartialFailureRollsBack fails the apply before each of its writes in
// turn and checks that the project is left exactly as it was.
func TestInitPartialFailureRollsBack(t *testing.T) {
	defer func() { failBeforeWrite = -1 }()
	setup := func() string {
		root := newRepo(t, "main")
		apply(t, root, InitOptions{Adapters: []string{"claude"}, AdaptersSet: true})
		outdate(t, root, "AGENTS.md")                                                // update with backup
		write(t, root, "docs/DEFINITION-OF-DONE.md", "# ours\n")                     // customized: proposal
		if err := os.Remove(filepath.Join(root, "docs", "HANDOFF.md")); err != nil { // re-created
			t.Fatal(err)
		}
		return root
	}
	probe := plan(t, setup(), InitOptions{})
	steps := 0
	for _, a := range probe.Actions {
		if a.write {
			steps++
		}
		if a.proposal {
			steps++
		}
	}
	if probe.ManifestChanged {
		steps++
	}
	if steps < 3 {
		t.Fatalf("scenario too small: %d steps", steps)
	}
	for k := 0; k < steps; k++ {
		root := setup()
		before := snapshot(t, root, false)
		failBeforeWrite = k
		p := plan(t, root, InitOptions{})
		_, err := ApplyInit(p)
		failBeforeWrite = -1
		if err == nil || !strings.Contains(err.Error(), "rolled back") {
			t.Fatalf("step %d: want rolled-back failure, got %v", k, err)
		}
		if d := diff(before, snapshot(t, root, false)); len(d) != 0 {
			t.Fatalf("step %d: rollback left changes: %v", k, d)
		}
		dirs := backups(t, root)
		var j Journal
		if err := json.Unmarshal([]byte(readFile(t, root, ".axiom/backup/"+dirs[len(dirs)-1]+"/journal.json")), &j); err != nil || j.Status != "rolled-back" {
			t.Fatalf("step %d: journal %+v %v", k, j, err)
		}
		// After a failure the next apply completes normally.
		if _, err := ApplyInit(plan(t, root, InitOptions{})); err != nil {
			t.Fatalf("step %d: recovery apply: %v", k, err)
		}
	}
}

func TestInitNeedsExplicitInputForAmbiguities(t *testing.T) {
	root := newRepo(t, "main")
	commit(t, root)
	git(t, root, "branch", "master")
	if _, err := PlanInit(root, InitOptions{}); !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "--integration-branch") {
		t.Fatalf("ambiguous integration branch must be refused: %v", err)
	}
	if _, err := PlanInit(root, InitOptions{IntegrationBranch: "bad..name"}); !errors.Is(err, ErrInput) {
		t.Fatalf("invalid branch must be refused: %v", err)
	}
	if _, err := PlanInit(root, InitOptions{Adapters: []string{"cursor"}, AdaptersSet: true, IntegrationBranch: "main"}); !errors.Is(err, ErrInput) {
		t.Fatalf("unknown adapter must be refused: %v", err)
	}
	apply(t, root, InitOptions{IntegrationBranch: "master", Project: "demo"})
	// The written config is now authoritative: no flags needed, contradicting flags refused.
	if p := plan(t, root, InitOptions{}); p.Config.IntegrationBranch != "master" || p.Writes() {
		t.Fatalf("config not reused: %+v", p.Config)
	}
	if _, err := PlanInit(root, InitOptions{IntegrationBranch: "main"}); !errors.Is(err, ErrInput) {
		t.Fatalf("flag contradicting the config must be refused: %v", err)
	}
	if !strings.Contains(readFile(t, root, "AGENTS.md"), "integration branch `master`") {
		t.Fatal("templates must carry the configured integration branch")
	}
}

// TestInitIdempotentWithPlaceholderLikeValues: a project name containing a
// template placeholder renders the same on every run (review M2-INIT P2-1).
func TestInitIdempotentWithPlaceholderLikeValues(t *testing.T) {
	root := newRepo(t, "main")
	apply(t, root, InitOptions{Project: "P{{integration_branch}}{{project}}"})
	stable := snapshot(t, root, true)
	for i := 0; i < 10; i++ {
		if _, res := apply(t, root, InitOptions{}); len(res.Written) != 0 {
			t.Fatalf("run %d rewrote %v", i+2, res.Written)
		}
	}
	if d := diff(stable, snapshot(t, root, true)); len(d) != 0 {
		t.Fatalf("repeated runs changed %v", d)
	}
}

// TestInitPlanReportsDiscoveryAmbiguities: ambiguities the config settles
// (several stacks in one directory, nested repositories) are shown in the plan.
func TestInitPlanReportsDiscoveryAmbiguities(t *testing.T) {
	root := newRepo(t, "main")
	write(t, root, "go.mod", "x")
	write(t, root, "package.json", "x")
	p := plan(t, root, InitOptions{})
	if !contains(p.Ambiguities, "several stacks in .: go, node") {
		t.Fatalf("plan ambiguities: %v", p.Ambiguities)
	}
}

// symlinkOrSkip creates a symlink or skips the test where symlinks need a
// privilege the user lacks (Windows without Developer Mode).
func symlinkOrSkip(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}
