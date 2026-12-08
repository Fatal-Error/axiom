// Package project discovers a repository (root, branches, stacks, documents,
// agent adapters) and defines the versioned Axiom config and manifest.
//
// Detection never opens project files and never runs project code: it only
// lists directory entries (names and types, symlinks not followed) and reads
// Git metadata through read-only plumbing commands.
package project

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"axiom/internal/store"
)

// Stack kinds and the marker file names that reveal them (names only, never contents).
var stackMarkers = map[string][]string{
	"go":      {"go.mod"},
	"rust":    {"Cargo.toml"},
	"node":    {"package.json"},
	"php":     {"composer.json"},
	"python":  {"pyproject.toml", "setup.py", "setup.cfg", "requirements.txt", "Pipfile"},
	"compose": {"compose.yaml", "compose.yml", "docker-compose.yaml", "docker-compose.yml"},
}

// Directories never descended into (besides hidden ones): dependencies and build output.
var skipDirs = map[string]bool{
	"node_modules": true, "vendor": true, "target": true, "dist": true, "build": true,
	"venv": true, "__pycache__": true,
}

// MaxDepth bounds the walk below the root (the root itself is depth 0).
const MaxDepth = 4

// Known documents, as slash-separated paths relative to the root.
var knownDocuments = []string{
	"AGENTS.md", "CLAUDE.md", "GEMINI.md", ".github/copilot-instructions.md", "README.md",
	"tasks.json", "docs/DEVELOPMENT-PROTOCOL.md", "docs/DEFINITION-OF-DONE.md",
	"docs/DECISIONS.md", "docs/PROGRESS.md", "docs/HANDOFF.md", ".axiom/config.toml", ".axiom/manifest.json",
}

// Agent adapters and the file that reveals each one.
var adapterFiles = map[string]string{
	"claude":  "CLAUDE.md",
	"gemini":  "GEMINI.md",
	"copilot": ".github/copilot-instructions.md",
}

var integrationNames = []string{"main", "master", "trunk"}

type Stack struct {
	Kind    string   `json:"kind"`
	Path    string   `json:"path"` // slash-separated, relative to the root ("." for the root)
	Markers []string `json:"markers"`
}

type Discovery struct {
	Root                  string   `json:"root"`
	CurrentBranch         string   `json:"current_branch"` // "" when HEAD is detached
	IntegrationBranch     string   `json:"integration_branch"`
	IntegrationCandidates []string `json:"integration_candidates"`
	Stacks                []Stack  `json:"stacks"`
	Monorepo              bool     `json:"monorepo"`
	Documents             []string `json:"documents"`
	Adapters              []string `json:"adapters"`
	Initialized           bool     `json:"initialized"`
	Ambiguities           []string `json:"ambiguities"`
}

// Detect inspects the Git repository containing dir.
func Detect(dir string) (*Discovery, error) {
	top, err := store.GitOut(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("not a git repository: %w", err)
	}
	d := &Discovery{Root: filepath.Clean(top), IntegrationCandidates: []string{}, Stacks: []Stack{},
		Documents: []string{}, Adapters: []string{}, Ambiguities: []string{}}
	if err := d.detectGit(); err != nil {
		return nil, err
	}
	if err := d.detectStacks(); err != nil {
		return nil, err
	}
	for _, rel := range knownDocuments {
		if isFile(d.Root, rel) {
			d.Documents = append(d.Documents, rel)
		}
	}
	for _, name := range sortedKeys(adapterFiles) {
		if isFile(d.Root, adapterFiles[name]) {
			d.Adapters = append(d.Adapters, name)
		}
	}
	d.Initialized = isFile(d.Root, ".axiom/config.toml")
	return d, nil
}

func (d *Discovery) detectGit() error {
	branch, err := store.GitOut(d.Root, "branch", "--show-current")
	if err != nil {
		return fmt.Errorf("cannot read current branch: %w", err)
	}
	d.CurrentBranch = branch
	if branch == "" {
		d.Ambiguities = append(d.Ambiguities, "HEAD is detached: no current branch")
	}
	refs, err := store.GitOut(d.Root, "for-each-ref", "--format=%(refname:short)", "refs/heads")
	if err != nil {
		return fmt.Errorf("cannot list branches: %w", err)
	}
	local := map[string]bool{}
	for _, r := range strings.Split(refs, "\n") {
		if r != "" {
			local[r] = true
		}
	}
	for _, name := range integrationNames {
		if local[name] {
			d.IntegrationCandidates = append(d.IntegrationCandidates, name)
		}
	}
	switch {
	case len(d.IntegrationCandidates) == 1:
		d.IntegrationBranch = d.IntegrationCandidates[0]
	case len(d.IntegrationCandidates) > 1:
		d.Ambiguities = append(d.Ambiguities, "several integration branch candidates: "+strings.Join(d.IntegrationCandidates, ", "))
	case len(local) == 0 && branch != "":
		// unborn repository: the current branch is the only one that will exist
		d.IntegrationCandidates = append(d.IntegrationCandidates, branch)
		d.IntegrationBranch = branch
	default:
		d.Ambiguities = append(d.Ambiguities, "no integration branch among "+strings.Join(integrationNames, ", "))
	}
	return nil
}

func (d *Discovery) detectStacks() error {
	byDir := map[string]map[string][]string{} // dir -> kind -> markers
	err := filepath.WalkDir(d.Root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if path == d.Root {
				return err
			}
			rel, _ := filepath.Rel(d.Root, path)
			d.Ambiguities = append(d.Ambiguities, fmt.Sprintf("unreadable directory %s: skipped", filepath.ToSlash(rel)))
			return fs.SkipDir
		}
		if path == d.Root {
			return nil
		}
		rel, _ := filepath.Rel(d.Root, path)
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			name := entry.Name()
			if strings.HasPrefix(name, ".") || skipDirs[name] || strings.Count(rel, "/")+1 > MaxDepth {
				return fs.SkipDir
			}
			if exists(filepath.Join(path, ".git")) {
				d.Ambiguities = append(d.Ambiguities, fmt.Sprintf("nested repository or submodule at %s: not inspected", rel))
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil // symlinks and special files are never followed
		}
		for kind, markers := range stackMarkers {
			for _, m := range markers {
				if entry.Name() == m {
					dir := filepath.ToSlash(filepath.Dir(rel))
					if byDir[dir] == nil {
						byDir[dir] = map[string][]string{}
					}
					byDir[dir][kind] = append(byDir[dir][kind], m)
				}
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("cannot list %s: %w", d.Root, err)
	}
	for _, dir := range sortedKeys(byDir) {
		kinds := sortedKeys(byDir[dir])
		languages := []string{}
		for _, kind := range kinds {
			markers := byDir[dir][kind]
			sort.Strings(markers)
			d.Stacks = append(d.Stacks, Stack{Kind: kind, Path: dir, Markers: markers})
			if kind != "compose" { // compose describes services, not a language stack
				languages = append(languages, kind)
			}
		}
		if len(languages) > 1 {
			d.Ambiguities = append(d.Ambiguities, fmt.Sprintf("several stacks in %s: %s; choose the verification profiles explicitly",
				dir, strings.Join(languages, ", ")))
		}
	}
	d.Monorepo = len(byDir) > 1
	if len(d.Stacks) == 0 {
		d.Ambiguities = append(d.Ambiguities, "no known stack marker: generic profile only")
	}
	return nil
}

func isFile(root, rel string) bool {
	info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil && info.Mode().IsRegular()
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
