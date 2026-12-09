package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// buildFixture writes a minimal valid tracker into dir and returns its root.
func buildFixture(t *testing.T, mutate func(*Tracker)) string {
	t.Helper()
	dir := t.TempDir()
	spec := "# fixture spec\n<a id=\"axi-001\"></a>\n### AXI-001 — task one\n<a id=\"axi-002\"></a>\n### AXI-002 — task two\n"
	specPath := filepath.Join(dir, "docs")
	if err := os.MkdirAll(specPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(specPath, "AXIOM-TASKS.md"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(spec))
	str := func(s string) *string { return &s }
	tracker := &Tracker{
		SchemaVersion:         2,
		Project:               "fixture",
		Revision:              1,
		RequirementsSource:    "docs/AXIOM-TASKS.md",
		RequirementsSHA256:    hex.EncodeToString(sum[:]),
		StateOwner:            "coordinator",
		AllowedStatuses:       []string{"TODO", "IN_PROGRESS", "REVIEW", "BLOCKED", "DONE"},
		AuthorizedMilestones:  []string{"M1"},
		PostReleaseMilestones: []string{},
		ExecutionPolicy: ExecutionPolicy{
			InitialTask:              strPtr("AXI-001"),
			PriorityOrder:            []string{"P0", "P1", "P2"},
			DependencyRequiredStatus: "DONE",
			ReviewPolicy:             map[string]string{"FAST": "self + gate", "STANDARD": "independent block", "DEEP": "independent deep"},
			ReleaseApprovalRequired:  true,
			ReleaseTask:              strPtr("AXI-023"),
			Protocol:                 "docs/DEVELOPMENT-PROTOCOL.md",
			ProtocolVersion:          2,
			DefaultAgentTopology:     "single coordinator; fresh reviewer when required",
			ProvisionalStart:         "same review block only",
			MaxOpenBlocks:            1,
			Gates:                    map[string]string{},
			IntegrationBranch:        "main",
		},
		Milestones: []Milestone{{ID: "M1", TaskCount: 2}},
		Tasks: []*Task{
			{
				ID: "AXI-001", Milestone: "M1", Title: "task one", Priority: "P0",
				Dependencies: []string{}, Specification: "docs/AXIOM-TASKS.md#axi-001", Deliverable: "d",
				AcceptanceCriteria: []AcceptanceCriterion{{ID: "AXI-001-AC01", Description: "c"}},
				ExecutionMode:      str("STANDARD"), ModeRationale: str("r"), ReviewBlock: str("M1-CORE"),
				Status: "TODO", Attempt: 0, Evidence: []Evidence{},
			},
			{
				ID: "AXI-002", Milestone: "M1", Title: "task two", Priority: "P0",
				Dependencies: []string{"AXI-001"}, Specification: "docs/AXIOM-TASKS.md#axi-002", Deliverable: "d",
				AcceptanceCriteria: []AcceptanceCriterion{{ID: "AXI-002-AC01", Description: "c"}},
				ExecutionMode:      str("STANDARD"), ModeRationale: str("r"), ReviewBlock: str("M1-CORE"),
				Status: "TODO", Attempt: 0, Evidence: []Evidence{},
			},
		},
	}
	if mutate != nil {
		mutate(tracker)
	}
	raw, err := json.MarshalIndent(tracker, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tasks.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func loadFixture(t *testing.T, dir string) *Tracker {
	t.Helper()
	tr, err := Load(filepath.Join(dir, "tasks.json"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return tr
}

func validateFixture(t *testing.T, dir string) Errors {
	t.Helper()
	return Validate(loadFixture(t, dir), dir)
}

func errorCodes(errs Errors) map[string]int {
	out := map[string]int{}
	for _, e := range errs {
		out[e.Code]++
	}
	return out
}

func TestValidFixturePasses(t *testing.T) {
	dir := buildFixture(t, nil)
	errs := validateFixture(t, dir)
	if len(errs) != 0 {
		t.Fatalf("expected valid fixture, got %v", errs)
	}
}

func TestRealRepoValidates(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	errs := Validate(tr, root)
	if len(errs) != 0 {
		t.Fatalf("real tasks.json must validate, got %v", errs)
	}
}

func TestCycleRejected(t *testing.T) {
	dir := buildFixture(t, func(tr *Tracker) {
		tr.Tasks[0].Dependencies = []string{"AXI-002"}
	})
	errs := validateFixture(t, dir)
	if errorCodes(errs)["dag.cycle"] == 0 {
		t.Fatalf("expected dag.cycle, got %v", errs)
	}
}

func TestDuplicateIDRejected(t *testing.T) {
	dir := buildFixture(t, func(tr *Tracker) {
		tr.Tasks[1].ID = "AXI-001"
	})
	errs := validateFixture(t, dir)
	if errorCodes(errs)["schema.duplicate_id"] == 0 {
		t.Fatalf("expected schema.duplicate_id, got %v", errs)
	}
}

func TestBaselineAlteredRejected(t *testing.T) {
	dir := buildFixture(t, func(tr *Tracker) {
		tr.RequirementsSHA256 = strings.Repeat("0", 64)
	})
	errs := validateFixture(t, dir)
	if errorCodes(errs)["baseline.sha256_mismatch"] == 0 {
		t.Fatalf("expected baseline.sha256_mismatch, got %v", errs)
	}
}

func TestUnknownFieldRejected(t *testing.T) {
	dir := buildFixture(t, nil)
	raw, _ := os.ReadFile(filepath.Join(dir, "tasks.json"))
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m["bogus_field"] = true
	raw, _ = json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "tasks.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(filepath.Join(dir, "tasks.json"))
	if err == nil || !strings.Contains(err.Error(), "bogus_field") {
		t.Fatalf("expected unknown field rejection, got %v", err)
	}
}

func TestLegacyDoneRejected(t *testing.T) {
	dir := buildFixture(t, func(tr *Tracker) {
		tr.Tasks[0].Status = "DONE"
		tr.Tasks[0].ExecutionMode = nil
		tr.Tasks[0].ModeRationale = nil
		tr.Tasks[0].ReviewBlock = nil
		tr.Tasks[0].Owner = strPtr("coordinator")
		tr.Tasks[0].ClaimID = strPtr("c1")
		tr.Tasks[0].BaseSHA = strPtr("abc")
		tr.Tasks[0].ClaimedAt = strPtr("2026-01-01T00:00:00Z")
		tr.Tasks[0].HeadSHA = strPtr("def")
		tr.Tasks[0].IntegratedSHA = strPtr("ghi")
	})
	errs := validateFixture(t, dir)
	if errorCodes(errs)["legacy.record_rejected"] == 0 {
		t.Fatalf("expected legacy.record_rejected, got %v", errs)
	}
}

func TestMilestoneCountMismatch(t *testing.T) {
	dir := buildFixture(t, func(tr *Tracker) {
		tr.Milestones[0].TaskCount = 5
	})
	errs := validateFixture(t, dir)
	if errorCodes(errs)["milestone.count_mismatch"] == 0 {
		t.Fatalf("expected milestone.count_mismatch, got %v", errs)
	}
}

func TestMissingAnchorRejected(t *testing.T) {
	dir := buildFixture(t, nil)
	// Remove the anchor for AXI-002 from the spec file.
	specPath := filepath.Join(dir, "docs", "AXIOM-TASKS.md")
	raw, _ := os.ReadFile(specPath)
	raw = []byte(strings.Replace(string(raw), `<a id="axi-002"></a>`, "", 1))
	// Recompute baseline so only the anchor check fires.
	sum := sha256.Sum256(raw)
	if err := os.WriteFile(specPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	raw2, _ := os.ReadFile(filepath.Join(dir, "tasks.json"))
	var m map[string]interface{}
	_ = json.Unmarshal(raw2, &m)
	m["requirements_sha256"] = hex.EncodeToString(sum[:])
	raw3, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "tasks.json"), raw3, 0o644); err != nil {
		t.Fatal(err)
	}
	errs := validateFixture(t, dir)
	if errorCodes(errs)["spec.anchor_missing"] == 0 {
		t.Fatalf("expected spec.anchor_missing, got %v", errs)
	}
}

func TestReadDoesNotModifyFile(t *testing.T) {
	dir := buildFixture(t, nil)
	path := filepath.Join(dir, "tasks.json")
	before, _ := os.ReadFile(path)
	_ = validateFixture(t, dir)
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("validate must not modify tasks.json")
	}
}

func TestStructuredErrorShape(t *testing.T) {
	dir := buildFixture(t, func(tr *Tracker) {
		tr.Tasks[0].Status = "BOGUS"
	})
	errs := validateFixture(t, dir)
	if len(errs) == 0 {
		t.Fatal("expected errors")
	}
	for _, e := range errs {
		if e.Code == "" || e.Message == "" {
			t.Fatalf("error must have code and message: %+v", e)
		}
	}
}

func strPtr(s string) *string { return &s }
