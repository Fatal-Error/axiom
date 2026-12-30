package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"axiom/internal/project"
	"axiom/internal/skills"
)

func TestSkillsDrift(t *testing.T) {
	root := t.TempDir()
	put := func(rel, text string) {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	level := func() string {
		r := &Report{Counts: map[string]int{}}
		r.skills(root)
		worst := ""
		for _, c := range r.Checks {
			if worst == "" || worst == OK || c.Level == Fail {
				worst = c.Level
			}
		}
		return worst
	}
	source := skills.SourceDir + "/x/" + skills.SourceFile
	text := "---\n{\"id\":\"x\",\"version\":\"1.0.0\",\"description\":\"d\",\"role\":\"retrospective\",\"outputs\":[{\"contract\":\"ProcessImprovementPlan\",\"fields\":[\"milestone\",\"metrics\",\"bottlenecks\",\"changes\",\"acceptance\",\"rollback\"]}]}\n---\n## default: A {#a}\n"
	put(source, text+"one\n")
	if got := level(); got != "" {
		t.Fatalf("a project that never compiled skills must not be reported: %s", got)
	}
	c, err := skills.PlanCompile(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := project.ApplyInit(c.InitPlan); err != nil {
		t.Fatal(err)
	}
	if got := level(); got != OK {
		t.Fatal(got)
	}
	raw, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(skills.ManifestPath)))
	put(skills.ManifestPath, strings.Replace(string(raw), "1.0.0", "9.0.0", 1))
	if got := level(); got != Warn {
		t.Fatal("altered manifest not reported", got)
	}
	put(skills.ManifestPath, string(raw))
	put(source, text+"two\n")
	if got := level(); got != Warn {
		t.Fatal("outdated skill not reported", got)
	}
	put(source, "broken")
	if got := level(); got != Fail {
		t.Fatal("invalid source not reported", got)
	}
}
