package project

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 0.2.2: a project adopted for Micro only has no integration branch and no
// Macro backlog; existing agent instructions are kept.
func TestInitMicroOnly(t *testing.T) {
	root := newRepo(t, "main")
	commit(t, root)
	git(t, root, "branch", "master") // ambiguous for Macro: irrelevant for Micro
	write(t, root, "AGENTS.md", "# team agents\n")
	write(t, root, "CLAUDE.md", "# team claude\n")
	opts := InitOptions{Micro: true, Adapters: []string{"claude"}, AdaptersSet: true}
	if _, err := PlanInit(root, InitOptions{Micro: true, IntegrationBranch: "main"}); !errors.Is(err, ErrInput) {
		t.Fatalf("--micro with --integration-branch must be refused: %v", err)
	}
	p, _ := apply(t, root, opts)
	for _, macro := range []string{"tasks.json", "docs/TASKS.md", "docs/HANDOFF.md", "docs/PROGRESS.md", "docs/DECISIONS.md", "docs/evidence/README.md"} {
		if actionOf(p, macro).Path != "" {
			t.Errorf("%s planned for a Micro-only project", macro)
		}
		if _, err := os.Stat(filepath.Join(root, macro)); !os.IsNotExist(err) {
			t.Errorf("%s written", macro)
		}
	}
	if readFile(t, root, "AGENTS.md") != "# team agents\n" || readFile(t, root, "CLAUDE.md") != "# team claude\n" {
		t.Fatal("existing agent instructions must be preserved")
	}
	if a := actionOf(p, "AGENTS.md"); a.Action != ActKeepForeign || !strings.Contains(readFile(t, root, a.Proposal), "Axiom Micro") {
		t.Fatalf("AGENTS.md: %+v", a)
	}
	for _, f := range []string{"docs/DEVELOPMENT-PROTOCOL.md", "docs/DEFINITION-OF-DONE.md"} {
		if actionOf(p, f).Action != ActCreate {
			t.Errorf("%s not generated", f)
		}
	}
	cfg := readFile(t, root, ConfigPath)
	if strings.Contains(cfg, "integration_branch =") {
		t.Fatalf("Micro-only config has an integration branch:\n%s", cfg)
	}
	if c, err := ParseConfigTOML(cfg); err != nil || len(c.Validate()) != 0 || c.IntegrationBranch != "" {
		t.Fatalf("config: %+v %v", c, err)
	}
	// rerun: the config is authoritative, nothing to write
	if again := plan(t, root, InitOptions{}); again.Writes() || again.Config.IntegrationBranch != "" {
		t.Fatalf("rerun must be idempotent: %+v", again.Config)
	}
	// later the project adds the Macro backlog (the branch is validated like a fresh init)
	if _, err := PlanInit(root, InitOptions{IntegrationBranch: "bad..branch"}); !errors.Is(err, ErrInput) {
		t.Fatalf("invalid branch on a Micro-only config must be refused: %v", err)
	}
	p2, _ := apply(t, root, InitOptions{IntegrationBranch: "main"})
	if p2.Config.IntegrationBranch != "main" || actionOf(p2, "tasks.json").Action != ActCreate {
		t.Fatalf("Macro adoption: %+v", p2.Config)
	}
	if _, err := PlanInit(root, InitOptions{Micro: true}); !errors.Is(err, ErrInput) {
		t.Fatalf("--micro on a Macro config must be refused: %v", err)
	}
}

func TestInitMicroOnlyFreshInstructions(t *testing.T) {
	root := newRepo(t, "develop")
	commit(t, root)
	apply(t, root, InitOptions{Micro: true})
	agents := readFile(t, root, "AGENTS.md")
	if !strings.Contains(agents, "Axiom Micro") || strings.Contains(agents, "sole live status source") {
		t.Fatalf("Micro-only AGENTS.md expected:\n%s", agents)
	}
	if strings.Contains(readFile(t, root, "docs/DEVELOPMENT-PROTOCOL.md"), "{{") {
		t.Fatal("unrendered placeholder")
	}
	// the generated, unmodified Micro AGENTS.md becomes the Macro one when the backlog is added
	p, _ := apply(t, root, InitOptions{IntegrationBranch: "develop"})
	if a := actionOf(p, "AGENTS.md"); a.Action != ActUpdate || !strings.Contains(readFile(t, root, "AGENTS.md"), "integration branch `develop`") {
		t.Fatalf("AGENTS.md on Macro adoption: %+v", a)
	}
}
