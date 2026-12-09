package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// cli runs the command in-process and returns exit code and stdout.
func cli(t *testing.T, args ...string) (int, []byte) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	code := run(args)
	os.Stdout = stdout
	w.Close()
	out, _ := io.ReadAll(r)
	return code, out
}

func mustWrite(t *testing.T, path string, raw []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

// N1 (AXI-014 round 2): --expect-revision is checked whenever given, dry-run
// included, and the envelope revision is the current one (the CAS base).
func TestImportExpectRevisionCheckedInDryRun(t *testing.T) {
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	testdata := filepath.Join("..", "..", "internal", "importer", "testdata")
	spec, err := os.ReadFile(filepath.Join(testdata, "SPEC.md"))
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(root, "docs", "SPEC.md"), spec)
	base := []string{"import", "--root", root}
	state := append(base, "--format", "memento-v2", "--from", filepath.Join(testdata, "memento-v2.json"), "--integration-branch", "main")
	if code, _ := cli(t, append(state, "--expect-revision", "42")...); code != exitBadInput {
		t.Fatalf("memento-v2 with --expect-revision: exit %d", code)
	}
	if code, _ := cli(t, append(state, "--apply")...); code != exitOK {
		t.Fatalf("migration: exit %d", code)
	}

	spec = append(spec, []byte("<a id=\"syn-005\"></a>\n### SYN-005\n")...)
	mustWrite(t, filepath.Join(root, "docs", "SPEC.md"), spec)
	sum := sha256.Sum256(spec)
	planJSON, _ := json.Marshal(map[string]interface{}{"format": "axiom-plan", "version": 1, "requirements_sha256": hex.EncodeToString(sum[:]),
		"milestones": []interface{}{}, "tasks": []map[string]interface{}{{"id": "SYN-005", "milestone": "M1", "title": "t", "priority": "P1",
			"dependencies": []string{"SYN-004"}, "specification": "docs/SPEC.md#syn-005", "deliverable": "d",
			"acceptance_criteria": []map[string]string{{"id": "SYN-005-AC01", "description": "c"}},
			"execution_mode":      "STANDARD", "mode_rationale": "r", "review_block": "B1"}}})
	planPath := filepath.Join(t.TempDir(), "plan.json")
	mustWrite(t, planPath, planJSON)
	plan := append(base, "--format", "plan", "--from", planPath)
	tracker := filepath.Join(root, "tasks.json")
	before, _ := os.ReadFile(tracker)

	for _, c := range []struct {
		args []string
		code int
	}{
		{[]string{"--expect-revision", "41"}, exitState},                // stale, dry-run
		{[]string{"--expect-revision", "abc"}, exitBadInput},            // not a number, dry-run
		{[]string{"--expect-revision", "41", "--apply"}, exitState},     // stale, apply
		{[]string{"--apply"}, exitBadInput},                             // apply without CAS
		{[]string{"--expect-revision", "abc", "--apply"}, exitBadInput}, // not a number, apply
	} {
		if code, _ := cli(t, append(plan, c.args...)...); code != c.code {
			t.Fatalf("%v: exit %d, want %d", c.args, code, c.code)
		}
		if after, _ := os.ReadFile(tracker); !bytes.Equal(before, after) {
			t.Fatalf("%v: tasks.json changed", c.args)
		}
	}

	var env struct {
		Revision int `json:"revision"`
		Data     struct {
			Import struct {
				Revision int  `json:"revision"`
				Current  int  `json:"current_revision"`
				Applied  bool `json:"applied"`
			} `json:"import"`
		} `json:"data"`
	}
	code, out := cli(t, append(plan, "--expect-revision", "42")...) // current: a clean dry-run
	if err := json.Unmarshal(out, &env); code != exitOK || err != nil {
		t.Fatalf("dry-run: exit %d, %v, %s", code, err, out)
	}
	if env.Revision != 42 || env.Data.Import.Current != 42 || env.Data.Import.Revision != 43 || env.Data.Import.Applied {
		t.Fatalf("dry-run envelope must carry the current revision: %s", out)
	}
	if after, _ := os.ReadFile(tracker); !bytes.Equal(before, after) {
		t.Fatal("dry-run wrote tasks.json")
	}
	code, out = cli(t, append(plan, "--expect-revision", "42", "--apply")...)
	if err := json.Unmarshal(out, &env); code != exitOK || err != nil || env.Revision != 43 || !env.Data.Import.Applied {
		t.Fatalf("apply: exit %d, %v, %s", code, err, out)
	}
}
