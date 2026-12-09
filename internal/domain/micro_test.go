package domain

import (
	"os"
	"path/filepath"
	"testing"
)

// AXI-026 AC01 parity: a plan approved by the Lite tracker (fixture with
// non-ASCII, quotes, tabs and HTML characters) is valid in Go, which computes
// the same fingerprint; any change to the request or plan invalidates it.
func TestLiteApprovedMicroPlanIsValidInGo(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"request.md", "tasks.json"} {
		raw, err := os.ReadFile(filepath.Join("testdata", "lite-micro", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, ".axiom"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, ".axiom", name), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tr, err := LoadIn(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if errs := ValidateMicro(tr, root); len(errs) > 0 {
		t.Fatalf("Lite-approved plan rejected: %v", errs)
	}
	if fp, err := Fingerprint(tr, root); err != nil || fp != tr.RequirementsSHA256 {
		t.Fatalf("fingerprint %s, Lite approved %s (%v)", fp, tr.RequirementsSHA256, err)
	}
	if MicroState(tr) == "draft" || len(tr.AuthorizedMilestones) != 1 {
		t.Fatalf("approval lost: %s %v", MicroState(tr), tr.AuthorizedMilestones)
	}
	tr.Tasks[0].Title += "!"
	if errs := ValidateMicro(tr, root); len(errs) != 1 || errs[0].Code != "baseline.fingerprint_mismatch" {
		t.Fatalf("changed plan must need a new approval: %v", errs)
	}
}
