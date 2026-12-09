package domain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func jsonUnmarshal(raw []byte, v interface{}) error { return json.Unmarshal(raw, v) }

func jsonMarshal(v interface{}) ([]byte, error) { return json.Marshal(v) }

func TestSpecSectionEdgeCases(t *testing.T) {
	// Anchor is the last line without trailing newline (R16) — must not panic.
	text := "# spec\n<a id=\"axi-001\"></a>\n### AXI-001\nbody one\n<a id=\"axi-002\"></a>\n### AXI-002\nbody two"
	sec := SpecSection(text, "axi-002")
	if !strings.Contains(sec, "body two") {
		t.Fatalf("expected body two, got %q", sec)
	}
	// Anchor missing entirely.
	if sec := SpecSection(text, "axi-999"); sec != "" {
		t.Fatalf("expected empty section for missing anchor, got %q", sec)
	}
	// Anchor with newline at end of file.
	text2 := "# spec\n<a id=\"axi-001\"></a>\n### AXI-001\nbody one\n"
	if sec := SpecSection(text2, "axi-001"); !strings.Contains(sec, "body one") {
		t.Fatalf("expected body one, got %q", sec)
	}
}

func TestTaskRefsRobust(t *testing.T) {
	refs := TaskRefs("| AXI-001–003 | AXI-005/007 | see AXI-010 |")
	for _, n := range []int{1, 2, 3, 5, 7, 10} {
		if !refs[n] {
			t.Fatalf("expected AXI-%03d in refs, got %v", n, refs)
		}
	}
	if refs[4] || refs[6] || refs[9] {
		t.Fatalf("unexpected refs: %v", refs)
	}
}

func TestMentionsNonTableLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "DECISIONS.md")
	content := "# Decisions\n\nPlain prose mentioning AXI-004 here.\n| AXI-005 | table row |\nNothing about the other task here.\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	m4 := Mentions(path, "AXI-004")
	if len(m4) != 1 || !strings.Contains(m4[0], "Plain prose") {
		t.Fatalf("expected plain-prose mention for AXI-004, got %v", m4)
	}
	m5 := Mentions(path, "AXI-005")
	if len(m5) != 1 || !strings.Contains(m5[0], "table row") {
		t.Fatalf("expected table mention for AXI-005, got %v", m5)
	}
	m6 := Mentions(path, "AXI-006")
	if len(m6) != 0 {
		t.Fatalf("expected no mention for AXI-006, got %v", m6)
	}
}

func TestReadyRankingAndProvisional(t *testing.T) {
	dir := buildFixture(t, nil)
	tr := loadFixture(t, dir)
	// AXI-001 is TODO with no deps → ready; AXI-002 waits on AXI-001 (TODO) → not ready.
	items := Ready(tr)
	if len(items) != 1 || items[0].ID != "AXI-001" || items[0].Kind != "ready" {
		t.Fatalf("expected only AXI-001 ready, got %+v", items)
	}
	// Move AXI-001 to REVIEW (same block) → AXI-002 becomes provisional.
	tr.Tasks[0].Status = "REVIEW"
	tr.Tasks[0].Owner = strPtr("coordinator")
	tr.Tasks[0].ClaimID = strPtr("c1")
	tr.Tasks[0].BaseSHA = strPtr("abc")
	tr.Tasks[0].ClaimedAt = strPtr("2026-01-01T00:00:00Z")
	tr.Tasks[0].HeadSHA = strPtr("def")
	items = Ready(tr)
	if len(items) != 1 || items[0].ID != "AXI-002" || items[0].Kind != "provisional" {
		t.Fatalf("expected AXI-002 provisional, got %+v", items)
	}
}

func TestReadyFastNeverProvisional(t *testing.T) {
	dir := buildFixture(t, nil)
	tr := loadFixture(t, dir)
	// Make AXI-001 a FAST task with no review block and no deps; make AXI-002 depend on it.
	fast := tr.Tasks[0]
	fast.ExecutionMode = strPtr("FAST")
	fast.ReviewBlock = nil
	fast.Status = "REVIEW"
	fast.Owner = strPtr("coordinator")
	fast.ClaimID = strPtr("c1")
	fast.BaseSHA = strPtr("abc")
	fast.ClaimedAt = strPtr("2026-01-01T00:00:00Z")
	fast.HeadSHA = strPtr("def")
	// AXI-002 stays STANDARD with block M1-CORE; its dep is FAST (not same block) → not provisional.
	items := Ready(tr)
	for _, it := range items {
		if it.ID == "AXI-002" && it.Kind == "provisional" {
			t.Fatalf("FAST dependency must not enable provisional start for dependents: %+v", it)
		}
	}
}

func TestBriefTaskAndBlock(t *testing.T) {
	dir := buildFixture(t, nil)
	tr := loadFixture(t, dir)
	data, err := Brief(tr, dir, "AXI-001")
	if err != nil {
		t.Fatal(err)
	}
	if data.Kind != "task" || data.ID != "AXI-001" {
		t.Fatalf("unexpected task brief: %+v", data)
	}
	if !strings.Contains(data.Spec, "task one") {
		t.Fatalf("expected spec section, got %q", data.Spec)
	}
	blockData, err := Brief(tr, dir, "M1-CORE")
	if err != nil {
		t.Fatal(err)
	}
	if blockData.Kind != "block" || len(blockData.Members) != 2 {
		t.Fatalf("unexpected block brief: %+v", blockData)
	}
	if _, err := Brief(tr, dir, "AXI-999"); err == nil {
		t.Fatal("unknown key must error")
	}
}

func TestReadySkipsUnknownDependency(t *testing.T) {
	dir := buildFixture(t, nil)
	tr := loadFixture(t, dir)
	// AXI-002 depends on a nonexistent task → must not be reported ready.
	tr.Tasks[1].Dependencies = []string{"AXI-999"}
	items := Ready(tr)
	for _, it := range items {
		if it.ID == "AXI-002" {
			t.Fatalf("task with unknown dependency must not be ready: %+v", it)
		}
	}
}

func TestReadyFastWithBlockNeverProvisional(t *testing.T) {
	dir := buildFixture(t, nil)
	tr := loadFixture(t, dir)
	// The FAST task itself: block set (schema-invalid but Ready does not validate)
	// and a same-block REVIEW dependency → must NOT be provisional (R9 guard).
	fast := tr.Tasks[0]
	fast.ExecutionMode = strPtr("FAST")
	fast.ReviewBlock = strPtr("M1-CORE") // invalid per schema, but Ready must still guard
	fast.Dependencies = []string{"AXI-002"}
	dep := tr.Tasks[1]
	dep.Status = "REVIEW"
	dep.Owner = strPtr("coordinator")
	dep.ClaimID = strPtr("c2")
	dep.BaseSHA = strPtr("abc")
	dep.ClaimedAt = strPtr("2026-01-01T00:00:00Z")
	dep.HeadSHA = strPtr("def")
	items := Ready(tr)
	for _, it := range items {
		if it.ID == "AXI-001" && it.Kind == "provisional" {
			t.Fatalf("FAST task must never start provisionally: %+v", it)
		}
	}
}

func TestLoadRejectsNullTask(t *testing.T) {
	dir := buildFixture(t, nil)
	raw, _ := os.ReadFile(filepath.Join(dir, "tasks.json"))
	var m map[string]interface{}
	if err := jsonUnmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m["tasks"] = []interface{}{nil}
	raw2, _ := jsonMarshal(m)
	if err := os.WriteFile(filepath.Join(dir, "tasks.json"), raw2, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(filepath.Join(dir, "tasks.json"))
	if err == nil || !strings.Contains(err.Error(), "null") {
		t.Fatalf("expected null-task rejection, got %v", err)
	}
}

func TestValidateRejectsPathTraversal(t *testing.T) {
	dir := buildFixture(t, nil)
	raw, _ := os.ReadFile(filepath.Join(dir, "tasks.json"))
	var m map[string]interface{}
	if err := jsonUnmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m["requirements_source"] = "../../etc/passwd"
	raw2, _ := jsonMarshal(m)
	if err := os.WriteFile(filepath.Join(dir, "tasks.json"), raw2, 0o644); err != nil {
		t.Fatal(err)
	}
	errs := validateFixture(t, dir)
	if errorCodes(errs)["baseline.path_escape"] == 0 {
		t.Fatalf("expected baseline.path_escape, got %v", errs)
	}
}

func TestValidateDeterministicOutput(t *testing.T) {
	dir := buildFixture(t, func(tr *Tracker) {
		// Force several milestone mismatches across multiple milestones.
		tr.Milestones = append(tr.Milestones, Milestone{ID: "M2", TaskCount: 99})
		tr.Milestones = append(tr.Milestones, Milestone{ID: "M3", TaskCount: 77})
	})
	first := validateFixture(t, dir)
	for i := 0; i < 10; i++ {
		again := validateFixture(t, dir)
		if len(again) != len(first) {
			t.Fatalf("non-deterministic error count: %d vs %d", len(first), len(again))
		}
		for j := range again {
			if again[j] != first[j] {
				t.Fatalf("non-deterministic error at %d: %+v vs %+v", j, first[j], again[j])
			}
		}
	}
}

func TestValidateRejectsSymlinkEscape(t *testing.T) {
	dir := buildFixture(t, nil)
	// Symlink inside the repo pointing at a file outside it.
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("# outside\n<a id=\"axi-001\"></a>\n### AXI-001\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "docs", "link.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "tasks.json"))
	var m map[string]interface{}
	if err := jsonUnmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m["requirements_source"] = "docs/link.md"
	raw2, _ := jsonMarshal(m)
	if err := os.WriteFile(filepath.Join(dir, "tasks.json"), raw2, 0o644); err != nil {
		t.Fatal(err)
	}
	errs := validateFixture(t, dir)
	if errorCodes(errs)["baseline.path_escape"] == 0 {
		t.Fatalf("expected baseline.path_escape for symlink escape, got %v", errs)
	}
}

func TestValidateRejectsMissingExecutionModeOnActiveTask(t *testing.T) {
	dir := buildFixture(t, func(tr *Tracker) {
		tr.Tasks[0].Status = "IN_PROGRESS"
		tr.Tasks[0].ExecutionMode = nil
		tr.Tasks[0].ModeRationale = nil
		tr.Tasks[0].Owner = strPtr("coordinator")
		tr.Tasks[0].ClaimID = strPtr("c1")
		tr.Tasks[0].BaseSHA = strPtr("abc")
		tr.Tasks[0].ClaimedAt = strPtr("2026-01-01T00:00:00Z")
	})
	errs := validateFixture(t, dir)
	if errorCodes(errs)["schema.mode_invalid"] == 0 {
		t.Fatalf("expected schema.mode_invalid for nil mode on active task, got %v", errs)
	}
}

func TestValidateRejectsInvalidPriority(t *testing.T) {
	dir := buildFixture(t, func(tr *Tracker) {
		tr.Tasks[0].Priority = "P9"
	})
	errs := validateFixture(t, dir)
	if errorCodes(errs)["schema.priority_invalid"] == 0 {
		t.Fatalf("expected schema.priority_invalid, got %v", errs)
	}
}

func TestIDPatternAnyPrefixAndNumber(t *testing.T) {
	for _, id := range []string{"AXI-001", "GAT-009W", "MEM-113", "MT-001", "A1-123"} {
		if !idPattern.MatchString(id) {
			t.Fatalf("%s rejected", id)
		}
	}
	for _, id := range []string{"gat-001", "GAT-01", "GAT001", "-001", "GAT-0001-x", ""} {
		if idPattern.MatchString(id) {
			t.Fatalf("%s accepted", id)
		}
	}
	if number("GAT-009W") != 9 || number("MEM-113") != 113 {
		t.Fatalf("number: %d %d", number("GAT-009W"), number("MEM-113"))
	}
}

func TestDecodeRejectsTrailingData(t *testing.T) {
	for _, tail := range []string{"}", "]", "{}", "x"} {
		if _, err := Decode([]byte(`{"schema_version": 2}` + tail)); err == nil {
			t.Fatalf("trailing %q accepted", tail)
		}
	}
}
