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
