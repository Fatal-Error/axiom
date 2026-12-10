package doctor

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/domain"
	"axiom/internal/importer"
	"axiom/internal/project"
	"axiom/internal/verify"
)

func git(t *testing.T, root string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(root, "notes.txt"), []byte("n\n"), 0o644)
	git(t, root, "add", "notes.txt")
	git(t, root, "commit", "-qm", "base")
	return root
}

func gitPath(t *testing.T) string {
	p, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(p)
	return abs
}

func find(r *Report, id string) []Check {
	out := []Check{}
	for _, c := range r.Checks {
		if c.ID == id {
			out = append(out, c)
		}
	}
	return out
}

// tree hashes every file outside .git, plus the Git index: doctor and handoff must change neither.
func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	m := map[string]string{}
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			if rel == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		raw, _ := os.ReadFile(p)
		sum := sha256.Sum256(raw)
		m[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if st, err := os.Stat(filepath.Join(root, ".git", "index")); err == nil {
		m[".git/index"] = st.ModTime().String()
	}
	return m
}

func TestDoctorReportsDriftAndPrerequisites(t *testing.T) {
	root := repo(t)
	p, err := project.PlanInit(root, project.InitOptions{IntegrationBranch: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := project.ApplyInit(p); err != nil {
		t.Fatal(err)
	}
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "init")
	clean := Run(root)
	if clean.Failed() || clean.Counts[Warn] != 0 {
		t.Fatalf("fresh init must be clean: %+v", clean.Checks)
	}

	os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("mine\n"), 0o644)
	os.Remove(filepath.Join(root, "docs", "DEFINITION-OF-DONE.md"))
	tr, _ := domain.Load(filepath.Join(root, "tasks.json"))
	os.WriteFile(filepath.Join(root, filepath.FromSlash(tr.RequirementsSource)), []byte("changed requirements\n"), 0o644)
	c := &project.Config{SchemaVersion: 1, Project: "p", IntegrationBranch: "main", Tracker: "tasks.json", Adapters: []string{},
		Stacks: []project.ConfigStack{{Kind: "generic", Path: "."}},
		Verify: []project.ConfigVerify{{Stack: "generic", Path: ".", Name: "x", Argv: []string{"axiom-no-such-program-xyz"}},
			{Stack: "generic", Path: ".", Name: "abs", Argv: []string{gitPath(t)}}}}
	os.WriteFile(filepath.Join(root, ".axiom", "config.toml"), []byte(c.RenderTOML()), 0o644)

	r := Run(root)
	all := map[string]string{}
	for _, c := range r.Checks {
		all[c.ID] += c.Level + " " + c.Message + "\n"
	}
	for id, want := range map[string]string{
		"manifest.file":    "AGENTS.md: customized",
		"tracker.baseline": "fail requirements drift",
		"verify.profile":   "warn generic@.: not approved",
		"env.program":      `"axiom-no-such-program-xyz" not found`,
	} {
		if !strings.Contains(all[id], want) {
			t.Errorf("%s: want %q in %q", id, want, all[id])
		}
	}
	if strings.Contains(all["env.program"], "abs") {
		t.Errorf("an absolute program that exists is not missing: %s", all["env.program"])
	}
	if !strings.Contains(all["manifest.file"], "docs/DEFINITION-OF-DONE.md: generated file missing") || !r.Failed() {
		t.Errorf("missing generated file / failure not reported: %v", all)
	}
	ps, _ := verify.Load(root, nil)
	verify.Approve(root, ps)
	if got := find(Run(root), "verify.profile"); len(got) != 1 || got[0].Level != OK {
		t.Errorf("approved profile: %+v", got)
	}

	head := git(t, root, "rev-parse", "HEAD")
	r = &Report{Checks: []Check{}, Counts: map[string]int{}}
	r.evidence(root, &domain.Tracker{Tasks: []*domain.Task{{ID: "X-001", Evidence: []domain.Evidence{
		{Artifact: "notes.txt", HeadSHA: head}, {Artifact: "nope.md", HeadSHA: head}, {Artifact: "notes.txt", HeadSHA: strings.Repeat("0", 40)},
		{Artifact: "a\nnotes.txt", HeadSHA: head}}}}})
	if got := find(r, "evidence.artifact"); len(got) != 3 || !strings.Contains(got[0].Message, "line break") ||
		!strings.Contains(got[1].Message, "nope.md") || !strings.Contains(got[2].Message, "0000") {
		t.Errorf("evidence: %+v", r.Checks)
	}
}

func TestHandoffFromRealStateWritesNothing(t *testing.T) {
	root := repo(t)
	spec, _ := os.ReadFile(filepath.Join("..", "importer", "testdata", "SPEC.md"))
	os.MkdirAll(filepath.Join(root, "docs"), 0o755)
	os.WriteFile(filepath.Join(root, "docs", "SPEC.md"), spec, 0o644)
	if _, err := importer.ImportState(root, filepath.Join("..", "importer", "testdata", "memento-v2.json"), "main", true); err != nil {
		t.Fatal(err)
	}
	git(t, root, "add", "-A")
	git(t, root, "commit", "-qm", "migrated")
	git(t, root, "checkout", "-qb", "feature")
	git(t, root, "commit", "-q", "--allow-empty", "-m", "wip")
	os.WriteFile(filepath.Join(root, "notes.txt"), []byte("edited\n"), 0o644)
	os.WriteFile(filepath.Join(root, "new.txt"), []byte("x\n"), 0o644)

	before := tree(t, root)
	h, err := BuildHandoff(root)
	if err != nil {
		t.Fatal(err)
	}
	md := h.Markdown()
	if after := tree(t, root); len(after) != len(before) {
		t.Fatal("handoff changed the tree")
	} else {
		for k, v := range before {
			if after[k] != v {
				t.Fatalf("handoff changed %s", k)
			}
		}
	}
	if h.Revision != 42 || h.Branch != "feature" || len(h.Unmerged) != 1 || h.Unmerged[0] != "feature" {
		t.Fatalf("git state: %+v", h)
	}
	if h.DirtyCount != 2 || h.Dirty[0] != "?? new.txt" && h.Dirty[1] != "?? new.txt" || !strings.Contains(strings.Join(h.Dirty, "\n"), " M notes.txt") {
		t.Fatalf("dirty: %q", h.Dirty)
	}
	if len(h.Claims) != 1 || h.Claims[0].ID != "SYN-003" || h.Claims[0].Branch != "mem/b3" {
		t.Fatalf("claims: %+v", h.Claims)
	}
	if len(h.Blocked) != 1 || h.Blocked[0].Unblock != "owner runs it" || h.Blocked[0].ContinueWith != "SYN-003" {
		t.Fatalf("blocked: %+v", h.Blocked)
	}
	problems := ""
	for _, p := range h.Problems {
		problems += p.Level + " " + p.ID + " " + p.Message + "\n"
	}
	for _, want := range []string{"warn claim.branch SYN-003 is IN_PROGRESS on branch mem/b3", "fail evidence.artifact SYN-001"} {
		if !strings.Contains(problems, want) {
			t.Errorf("problems: want %q in\n%s", want, problems)
		}
	}
	git(t, root, "checkout", "-q", "--detach") // resume point after an interrupted rebase or bisect
	if d, _ := BuildHandoff(root); d.Branch != "" || len(d.Unmerged) != 1 || d.Unmerged[0] != "feature" {
		t.Fatalf("detached HEAD: branch %q unmerged %q", d.Branch, d.Unmerged)
	}
	for _, want := range []string{"# Handoff — ", "(rev 42)", "SYN-002: needs hardware — unblock: owner runs it (continue with SYN-003)",
		"SYN-003 IN_PROGRESS", "## Unmerged branches\n\n- feature", " M notes.txt"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown: want %q in\n%s", want, md)
		}
	}
}

// 0.2.2: a Micro-only project (no integration branch, no tasks.json) is healthy.
func TestDoctorMicroOnlyProject(t *testing.T) {
	root := repo(t)
	p, err := project.PlanInit(root, project.InitOptions{Micro: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := project.ApplyInit(p); err != nil {
		t.Fatal(err)
	}
	r := Run(root)
	if r.Failed() || len(find(r, "git.integration_branch")) != 0 {
		t.Fatalf("Micro-only project: %+v", r.Checks)
	}
	if c := find(r, "tracker"); len(c) != 1 || c[0].Level != OK || !strings.Contains(c[0].Message, "Micro only") {
		t.Fatalf("tracker check: %+v", c)
	}
}
