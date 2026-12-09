// Package importer brings backlogs into an Axiom tracker (AXI-014). Two separate
// operations that never mix:
//   - plan: a versioned JSON plan of NEW tasks (definitions only, no state) added
//     to an existing tracker; any ID already present is a collision.
//   - memento-v2: the full state of a schema_version 2 tracker (Memento, Axiom
//     Lite) migrated as is into a project without tasks.json; every field is
//     preserved or the import fails explicitly.
//
// Both are dry-run unless apply is set; nothing is ever overwritten.
package importer

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"

	"axiom/internal/domain"
	"axiom/internal/store"
)

const (
	FormatPlan      = "plan"
	FormatMementoV2 = "memento-v2"
	planFormat      = "axiom-plan"
	planVersion     = 1
)

var (
	ErrInput    = errors.New("import input")    // invalid or unpreservable source: exit 2
	ErrConflict = errors.New("import conflict") // would overwrite something: exit 3
)

// Report is the JSON payload of `axiom import` (dry-run and apply alike).
type Report struct {
	Format       string         `json:"format"`
	Operation    string         `json:"operation"` // add-tasks | migrate-state
	Source       string         `json:"source"`
	SourceSHA256 string         `json:"source_sha256"`
	Tasks        []string       `json:"tasks"`
	Milestones   []string       `json:"milestones"`
	Preserved    map[string]int `json:"preserved,omitempty"`
	Collisions   []string       `json:"collisions"`
	Errors       domain.Errors  `json:"errors"`
	Revision     int            `json:"revision"` // revision after the import (or that it would have)
	Applied      bool           `json:"applied"`
}

type Plan struct {
	Format             string          `json:"format"`
	Version            int             `json:"version"`
	RequirementsSHA256 string          `json:"requirements_sha256"`
	Milestones         []PlanMilestone `json:"milestones"`
	Tasks              []PlanTask      `json:"tasks"`
}

type PlanMilestone struct {
	ID   string `json:"id"`
	Gate string `json:"gate,omitempty"`
}

// PlanTask holds a task definition; state fields are unknown here on purpose.
type PlanTask struct {
	ID                 string                       `json:"id"`
	Milestone          string                       `json:"milestone"`
	Title              string                       `json:"title"`
	Priority           string                       `json:"priority"`
	Dependencies       []string                     `json:"dependencies"`
	Specification      string                       `json:"specification"`
	Deliverable        string                       `json:"deliverable"`
	AcceptanceCriteria []domain.AcceptanceCriterion `json:"acceptance_criteria"`
	ExecutionMode      string                       `json:"execution_mode"`
	ModeRationale      string                       `json:"mode_rationale"`
	ReviewBlock        string                       `json:"review_block,omitempty"`
}

func newReport(format, op, source string, raw []byte) *Report {
	sum := sha256.Sum256(raw)
	return &Report{Format: format, Operation: op, Source: source, SourceSHA256: hex.EncodeToString(sum[:]),
		Tasks: []string{}, Milestones: []string{}, Collisions: []string{}, Errors: domain.Errors{}}
}

func strictDecode(raw []byte, v interface{}) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("trailing data after top-level object")
	}
	return nil
}

// ImportPlan adds the plan's tasks, as TODO, to root/tasks.json.
func ImportPlan(root, source string, apply bool, expectRevision *int) (*Report, error) {
	raw, err := os.ReadFile(source)
	if err != nil {
		return nil, fmt.Errorf("%w: read plan: %v", ErrInput, err)
	}
	rep := newReport(FormatPlan, "add-tasks", source, raw)
	var p Plan
	if err := strictDecode(raw, &p); err != nil {
		return nil, fmt.Errorf("%w: plan: %v (a plan holds task definitions only; migrate state with --format %s)", ErrInput, err, FormatMementoV2)
	}
	if p.Format != planFormat || p.Version != planVersion {
		return nil, fmt.Errorf("%w: plan format %q version %d: expected %q version %d", ErrInput, p.Format, p.Version, planFormat, planVersion)
	}
	if len(p.Tasks) == 0 {
		return nil, fmt.Errorf("%w: plan has no tasks", ErrInput)
	}
	seen := map[string]bool{}
	for _, pt := range p.Tasks {
		if seen[pt.ID] {
			return nil, fmt.Errorf("%w: plan lists %s twice", ErrInput, pt.ID)
		}
		seen[pt.ID] = true
		rep.Tasks = append(rep.Tasks, pt.ID)
	}
	for _, m := range p.Milestones {
		if seen["milestone:"+m.ID] {
			return nil, fmt.Errorf("%w: plan lists milestone %s twice", ErrInput, m.ID)
		}
		seen["milestone:"+m.ID] = true
		rep.Milestones = append(rep.Milestones, m.ID)
	}

	t, err := domain.Load(filepath.Join(root, "tasks.json"))
	if err != nil {
		return nil, fmt.Errorf("%w: %v (a plan is added to an existing tracker: run `axiom init` first)", ErrInput, err)
	}
	if rep.Collisions = planCollisions(t, &p); len(rep.Collisions) > 0 {
		rep.Revision = t.Revision
		return rep, fmt.Errorf("%w: already in tasks.json, nothing imported: %v", ErrConflict, rep.Collisions)
	}
	// Dry run on a copy: the result must be fully valid, baseline included.
	trial, err := domain.Decode(mustJSON(t))
	if err != nil {
		return nil, err
	}
	addPlan(trial, &p)
	trial.Revision++
	rep.Revision = trial.Revision
	if errs := domain.Validate(trial, root); len(errs) > 0 {
		rep.Errors = errs
		return rep, fmt.Errorf("%w: the tracker would be invalid after the import (%d errors)", ErrInput, len(errs))
	}
	if !apply {
		return rep, nil
	}
	// The plan vouches for the requirements file it was written against: only a
	// baseline mismatch of the current state is tolerated, and only because the
	// written state must match the file again (full validation after the action).
	tolerate := func(e domain.Error) bool { return e.Code == "baseline.sha256_mismatch" }
	written, err := store.Update(root, expectRevision, tolerate, func(cur *domain.Tracker) error {
		if c := planCollisions(cur, &p); len(c) > 0 {
			return fmt.Errorf("%w: already in tasks.json: %v", ErrConflict, c)
		}
		addPlan(cur, &p)
		return nil
	})
	if err != nil {
		return rep, err
	}
	rep.Revision, rep.Applied = written.Revision, true
	return rep, nil
}

func planCollisions(t *domain.Tracker, p *Plan) []string {
	out := []string{}
	byID := t.TaskByID()
	for _, pt := range p.Tasks {
		if byID[pt.ID] != nil {
			out = append(out, pt.ID)
		}
	}
	for _, m := range p.Milestones {
		for _, have := range t.Milestones {
			if have.ID == m.ID {
				out = append(out, "milestone "+m.ID)
			}
		}
		if _, ok := t.ExecutionPolicy.Gates[m.ID]; ok {
			out = append(out, "gate "+m.ID)
		}
	}
	return out
}

func addPlan(t *domain.Tracker, p *Plan) {
	for _, m := range p.Milestones {
		t.Milestones = append(t.Milestones, domain.Milestone{ID: m.ID})
		if m.Gate != "" {
			if t.ExecutionPolicy.Gates == nil {
				t.ExecutionPolicy.Gates = map[string]string{}
			}
			t.ExecutionPolicy.Gates[m.ID] = m.Gate
		}
	}
	for _, pt := range p.Tasks {
		task := &domain.Task{ID: pt.ID, Milestone: pt.Milestone, Title: pt.Title, Priority: pt.Priority,
			Dependencies: append([]string{}, pt.Dependencies...), Specification: pt.Specification,
			Deliverable: pt.Deliverable, AcceptanceCriteria: append([]domain.AcceptanceCriterion{}, pt.AcceptanceCriteria...),
			ExecutionMode: optional(pt.ExecutionMode), ModeRationale: optional(pt.ModeRationale), ReviewBlock: optional(pt.ReviewBlock),
			Status: "TODO", Evidence: []domain.Evidence{}, PreviousAttempts: []domain.PreviousAttempt{}}
		t.Tasks = append(t.Tasks, task)
		for i := range t.Milestones {
			if t.Milestones[i].ID == pt.Milestone {
				t.Milestones[i].TaskCount++
			}
		}
	}
	t.RequirementsSHA256 = p.RequirementsSHA256
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ImportState migrates a schema_version 2 tracker into root, which must have
// no tasks.json. integrationBranch fills execution_policy.integration_branch
// when the source has none (Memento predates it); it never overrides one.
func ImportState(root, source, integrationBranch string, apply bool) (*Report, error) {
	raw, err := os.ReadFile(source)
	if err != nil {
		return nil, fmt.Errorf("%w: read source: %v", ErrInput, err)
	}
	rep := newReport(FormatMementoV2, "migrate-state", source, raw)
	var src map[string]interface{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&src); err != nil {
		return nil, fmt.Errorf("%w: source: %v", ErrInput, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%w: source: trailing data after top-level object", ErrInput)
	}
	if v, _ := src["schema_version"].(json.Number); v.String() != "2" {
		return nil, fmt.Errorf("%w: source schema_version %v: only 2 is supported", ErrInput, src["schema_version"])
	}
	policy, ok := src["execution_policy"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("%w: source has no execution_policy object", ErrInput)
	}
	switch have, present := policy["integration_branch"]; {
	case present && integrationBranch != "" && have != integrationBranch:
		return nil, fmt.Errorf("%w: --integration-branch %s contradicts the source (%v)", ErrInput, integrationBranch, have)
	case !present && integrationBranch == "":
		return nil, fmt.Errorf("%w: source has no execution_policy.integration_branch: pass --integration-branch", ErrInput)
	case !present:
		policy["integration_branch"] = integrationBranch
	}
	t, err := domain.Decode(mustJSON(src))
	if err != nil {
		// name every value the Axiom schema would drop, not just the first unknown field
		var lenient domain.Tracker
		if json.Unmarshal(mustJSON(src), &lenient) == nil {
			if diff := notPreserved(src, &lenient); len(diff) > 0 {
				return nil, fmt.Errorf("%w: source and Axiom schema differ at %d paths (a source value would be lost, or a schema field is absent in source), nothing written: %s", ErrInput, len(diff), sample(diff))
			}
		}
		return nil, fmt.Errorf("%w: source does not fit the Axiom schema, it would be lost: %v", ErrInput, err)
	}
	if diff := notPreserved(src, t); len(diff) > 0 {
		return nil, fmt.Errorf("%w: %d source values would not be preserved, nothing written: %s", ErrInput, len(diff), sample(diff))
	}
	rep.Revision = t.Revision
	for _, task := range t.Tasks {
		rep.Tasks = append(rep.Tasks, task.ID)
	}
	for _, m := range t.Milestones {
		rep.Milestones = append(rep.Milestones, m.ID)
	}
	rep.Preserved = preserved(t)
	if errs := domain.Validate(t, root); len(errs) > 0 {
		rep.Errors = errs
		return rep, fmt.Errorf("%w: the migrated state would be invalid (%d errors), nothing written", ErrInput, len(errs))
	}
	if _, err := os.Lstat(filepath.Join(root, "tasks.json")); err == nil {
		rep.Collisions = append(rep.Collisions, "tasks.json")
		return rep, fmt.Errorf("%w: %v", ErrConflict, store.ErrExists)
	}
	if !apply {
		return rep, nil
	}
	if err := store.Create(root, t); err != nil {
		if errors.Is(err, store.ErrExists) {
			rep.Collisions = append(rep.Collisions, "tasks.json")
			return rep, fmt.Errorf("%w: %v", ErrConflict, err)
		}
		return rep, err
	}
	rep.Applied = true
	return rep, nil
}

func preserved(t *domain.Tracker) map[string]int {
	out := map[string]int{"evidence": 0, "reviews": 0, "previous_attempts": 0, "blockers": 0, "claims": 0, "done": 0}
	for _, task := range t.Tasks {
		out["evidence"] += len(task.Evidence)
		out["previous_attempts"] += len(task.PreviousAttempts)
		if task.Review != nil {
			out["reviews"]++
		}
		if task.Blocker != nil {
			out["blockers"]++
		}
		if task.ClaimID != nil {
			out["claims"]++
		}
		if task.Status == "DONE" {
			out["done"]++
		}
	}
	return out
}

// notPreserved compares the source with what Axiom would write, ignoring only
// absent vs null vs empty list or object (same meaning in both schemas).
func notPreserved(src map[string]interface{}, t *domain.Tracker) []string {
	var back map[string]interface{}
	dec := json.NewDecoder(bytes.NewReader(mustJSON(t)))
	dec.UseNumber()
	if err := dec.Decode(&back); err != nil {
		return []string{err.Error()}
	}
	diffs := []string{}
	compare("", canon(src), canon(back), &diffs)
	sort.Strings(diffs)
	return diffs
}

func canon(v interface{}) interface{} {
	switch x := v.(type) {
	case map[string]interface{}:
		out := map[string]interface{}{}
		for k, val := range x {
			if val == nil {
				continue
			}
			if l, ok := val.([]interface{}); ok && len(l) == 0 {
				continue
			}
			if m, ok := val.(map[string]interface{}); ok && len(m) == 0 {
				continue
			}
			out[k] = canon(val)
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(x))
		for i := range x {
			out[i] = canon(x[i])
		}
		return out
	}
	return v
}

func compare(path string, a, b interface{}, diffs *[]string) {
	am, aok := a.(map[string]interface{})
	bm, bok := b.(map[string]interface{})
	if aok && bok {
		for k := range am {
			compare(path+"/"+k, am[k], bm[k], diffs)
		}
		for k := range bm {
			if _, ok := am[k]; !ok {
				*diffs = append(*diffs, path+"/"+k+" (absent in source)")
			}
		}
		return
	}
	al, aok := a.([]interface{})
	bl, bok := b.([]interface{})
	if aok && bok && len(al) == len(bl) {
		for i := range al {
			compare(fmt.Sprintf("%s/%d", path, i), al[i], bl[i], diffs)
		}
		return
	}
	if !reflect.DeepEqual(a, b) {
		*diffs = append(*diffs, path)
	}
}

func sample(paths []string) string {
	if len(paths) > 10 {
		return fmt.Sprintf("%v ... (%d more)", paths[:10], len(paths)-10)
	}
	return fmt.Sprint(paths)
}

func mustJSON(v interface{}) []byte {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err) // only in-memory values of known types are encoded here
	}
	return raw
}
