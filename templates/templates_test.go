package templates

import (
	"os"
	"strings"
	"testing"
)

func section(t *testing.T, text, heading string) string {
	t.Helper()
	start := strings.Index(text, heading+"\n")
	if start < 0 {
		t.Fatalf("missing %q", heading)
	}
	rest := text[start+len(heading)+1:]
	if end := strings.Index(rest, "\n## "); end >= 0 {
		rest = rest[:end]
	}
	return strings.TrimSpace(rest)
}

// TestAutonomySectionMatchesProtocol: the generated protocol carries the Autonomy
// section of the project's own protocol verbatim (D010), so the two cannot drift.
func TestAutonomySectionMatchesProtocol(t *testing.T) {
	own, err := os.ReadFile("../docs/DEVELOPMENT-PROTOCOL.md")
	if err != nil {
		t.Fatal(err)
	}
	gen, err := Render("DEVELOPMENT-PROTOCOL.md", map[string]string{"project": "p", "integration_branch": "main"})
	if err != nil {
		t.Fatal(err)
	}
	if section(t, string(own), "## Autonomy") != section(t, gen, "## Autonomy") {
		t.Fatal("templates/files/DEVELOPMENT-PROTOCOL.md Autonomy differs from docs/DEVELOPMENT-PROTOCOL.md")
	}
}

func TestRenderReplacesEveryPlaceholder(t *testing.T) {
	entries, err := files.ReadDir("files")
	if err != nil {
		t.Fatal(err)
	}
	vars := map[string]string{"project": "p", "project_json": `"p"`, "integration_branch": "main",
		"integration_branch_json": `"main"`, "requirements_sha256": strings.Repeat("0", 64)}
	for _, e := range entries {
		out, err := Render(e.Name(), vars)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out, "{{") {
			t.Errorf("%s keeps an unreplaced placeholder", e.Name())
		}
		if strings.Contains(out, "scripts/tasks.py") && e.Name() != "DEVELOPMENT-PROTOCOL.md" {
			t.Errorf("%s points to the bootstrap tracker instead of the axiom CLI", e.Name())
		}
	}
	if _, err := Render("missing.md", vars); err == nil {
		t.Fatal("unknown template must fail")
	}
}

// TestRenderIsDeterministic: values that look like placeholders are inserted
// literally, so the output does not depend on map iteration order.
func TestRenderIsDeterministic(t *testing.T) {
	vars := map[string]string{"project": "P{{integration_branch}}", "integration_branch": "{{project}}"}
	first, err := Render("AGENTS.md", vars)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(first, "# P{{integration_branch}} — Agent instructions") {
		t.Fatalf("placeholder-like value must be inserted literally:\n%s", first[:80])
	}
	for i := 0; i < 50; i++ {
		if again, _ := Render("AGENTS.md", vars); again != first {
			t.Fatal("rendering depends on map iteration order")
		}
	}
}

// AXI-026 AC02: installed instructions drive Micro mode with the axiom CLI only.
func TestInstalledInstructionsUseOnlyTheGoCLI(t *testing.T) {
	vars := map[string]string{"project": "p", "project_json": `"p"`, "integration_branch": "main",
		"integration_branch_json": `"main"`, "requirements_sha256": strings.Repeat("0", 64)}
	for _, name := range []string{"AGENTS.md", "CLAUDE.md", "DEVELOPMENT-PROTOCOL.md", "DEFINITION-OF-DONE.md"} {
		text, err := Render(name, vars)
		if err != nil {
			t.Fatal(err)
		}
		for _, stale := range []string{"tasks.py", "python", "Python", "not yet available"} {
			if strings.Contains(text, stale) {
				t.Errorf("%s mentions %q", name, stale)
			}
		}
	}
	protocol, _ := Render("DEVELOPMENT-PROTOCOL.md", vars)
	for _, want := range []string{"axiom --micro new", "axiom --micro approve", "--fingerprint", "--worktree"} {
		if !strings.Contains(protocol, want) {
			t.Errorf("protocol lacks %q", want)
		}
	}
}
