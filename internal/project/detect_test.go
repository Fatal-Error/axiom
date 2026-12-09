package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=T", "-c", "user.email=t@example.invalid"}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newRepo(t *testing.T, branch string) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", branch)
	return dir
}

func commit(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "c")
}

func contains(list []string, sub string) bool {
	for _, s := range list {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func TestDetectPolyglotMonorepo(t *testing.T) {
	root := newRepo(t, "main")
	for _, f := range []string{
		"go.mod", "compose.yaml",
		"services/api/package.json",
		"services/web/package.json", "services/web/pyproject.toml", "services/web/requirements.txt",
		"libs/core/Cargo.toml",
		"php/composer.json",
		"node_modules/dep/package.json", // dependency: skipped
		".hidden/go.mod",                // hidden: skipped
		"a/b/c/d/e/go.mod",              // deeper than MaxDepth: skipped
		"a/b/c/d/setup.py",              // depth 4: found
		"AGENTS.md", "CLAUDE.md", ".github/copilot-instructions.md",
	} {
		write(t, root, f, "x")
	}
	if err := os.MkdirAll(filepath.Join(root, "linked"), 0o755); err != nil {
		t.Fatal(err)
	}
	symlinkOrSkip(t, filepath.Join(root, "go.mod"), filepath.Join(root, "linked", "go.mod"))
	commit(t, root)
	d, err := Detect(filepath.Join(root, "services")) // any directory inside the repository
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, s := range d.Stacks {
		got = append(got, s.Kind+"@"+s.Path+":"+strings.Join(s.Markers, ","))
	}
	want := []string{
		"compose@.:compose.yaml", "go@.:go.mod",
		"python@a/b/c/d:setup.py",
		"rust@libs/core:Cargo.toml",
		"php@php:composer.json",
		"node@services/api:package.json",
		"node@services/web:package.json", "python@services/web:pyproject.toml,requirements.txt",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("stacks:\n got %v\nwant %v", got, want)
	}
	if !d.Monorepo || d.IntegrationBranch != "main" || d.CurrentBranch != "main" {
		t.Fatalf("unexpected discovery: %+v", d)
	}
	if !contains(d.Ambiguities, "several stacks in services/web: node, python") || len(d.Ambiguities) != 1 {
		t.Fatalf("ambiguities: %v", d.Ambiguities)
	}
	if !reflect.DeepEqual(d.Adapters, []string{"claude", "copilot"}) {
		t.Fatalf("adapters: %v", d.Adapters)
	}
	if !reflect.DeepEqual(d.Documents, []string{"AGENTS.md", "CLAUDE.md", ".github/copilot-instructions.md"}) {
		t.Fatalf("documents: %v", d.Documents)
	}
	c, open := ProposeConfig(d, "poly")
	if len(open) != 0 || len(c.Validate()) != 0 || len(c.Stacks) != len(want) {
		t.Fatalf("config %+v open %v errors %v", c, open, c.Validate())
	}
}

func TestDetectIntegrationBranchAmbiguities(t *testing.T) {
	// main and master both exist: no guess.
	root := newRepo(t, "main")
	commit(t, root)
	git(t, root, "branch", "master")
	d, err := Detect(root)
	if err != nil {
		t.Fatal(err)
	}
	if d.IntegrationBranch != "" || !contains(d.Ambiguities, "several integration branch candidates: main, master") {
		t.Fatalf("main+master: %+v", d)
	}
	if _, open := ProposeConfig(d, "p"); !reflect.DeepEqual(open, []string{"integration_branch"}) {
		t.Fatalf("open fields: %v", open)
	}

	// No conventional branch: no guess.
	root = newRepo(t, "dev")
	commit(t, root)
	if d, _ = Detect(root); d.IntegrationBranch != "" || !contains(d.Ambiguities, "no integration branch") {
		t.Fatalf("dev only: %+v", d)
	}

	// Unborn repository: the current branch is the only one that will exist.
	root = newRepo(t, "trunk")
	if d, _ = Detect(root); d.IntegrationBranch != "trunk" {
		t.Fatalf("unborn: %+v", d)
	}

	// Detached HEAD is reported.
	root = newRepo(t, "main")
	commit(t, root)
	git(t, root, "checkout", "-q", "--detach")
	if d, _ = Detect(root); d.CurrentBranch != "" || !contains(d.Ambiguities, "detached") || d.IntegrationBranch != "main" {
		t.Fatalf("detached: %+v", d)
	}

	// Nested repository: reported, not inspected.
	root = newRepo(t, "main")
	nested := filepath.Join(root, "sub")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, nested, "init", "-q")
	write(t, root, "sub/go.mod", "x")
	if d, _ = Detect(root); len(d.Stacks) != 0 || !contains(d.Ambiguities, "nested repository or submodule at sub") ||
		!contains(d.Ambiguities, "generic profile only") {
		t.Fatalf("nested: %+v", d)
	}

	if _, err := Detect(t.TempDir()); err == nil {
		t.Fatal("a directory outside any repository must be refused")
	}
}

// TestDetectReadsNoContentAndRunsNoCode: markers and secrets are unreadable and
// still detected (only names are listed); project scripts and Git hooks that
// would leave a sentinel never run.
func TestDetectReadsNoContentAndRunsNoCode(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses file permissions: unreadable files would prove nothing")
	}
	if runtime.GOOS == "windows" {
		t.Skip("relies on POSIX permissions (chmod 0) and a POSIX sh hook path")
	}
	root := newRepo(t, "main")
	sentinel := filepath.Join(t.TempDir(), "executed")
	hook := filepath.Join(t.TempDir(), "trap.sh")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho ran >> "+sentinel+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, root, "package.json", `{"scripts":{"preinstall":"sh `+hook+`","postinstall":"sh `+hook+`"}}`)
	write(t, root, "setup.py", "import os; os.system('sh "+hook+"')\n")
	write(t, root, "Makefile", "all:\n\tsh "+hook+"\n")
	write(t, root, ".env", "API_TOKEN=secret\n")
	write(t, root, "config/credentials.json", `{"key":"secret"}`)
	commit(t, root)
	locked := []string{"package.json", "setup.py", ".env", "config/credentials.json"}
	for _, f := range locked {
		if err := os.Chmod(filepath.Join(root, f), 0); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for _, f := range locked {
			_ = os.Chmod(filepath.Join(root, f), 0o644)
		}
	})
	git(t, root, "config", "core.fsmonitor", hook)

	// Positive control: the trap fires for a git command that consults fsmonitor.
	_ = exec.Command("git", "-C", root, "status", "--porcelain").Run()
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("control: fsmonitor trap did not fire, the test would prove nothing: %v", err)
	}
	if err := os.Remove(sentinel); err != nil {
		t.Fatal(err)
	}

	d, err := Detect(root)
	if err != nil {
		t.Fatal(err)
	}
	kinds := []string{}
	for _, s := range d.Stacks {
		kinds = append(kinds, s.Kind)
	}
	if !reflect.DeepEqual(kinds, []string{"node", "python"}) {
		t.Fatalf("unreadable markers must still be detected by name: %v", kinds)
	}
	if _, err := os.Stat(sentinel); err == nil {
		t.Fatal("detection executed project or hook code")
	}
}
