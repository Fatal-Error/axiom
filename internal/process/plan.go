package process

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"

	"axiom/internal/domain"
	"axiom/internal/store"
)

// PlanVersion is the format of ProcessImprovementPlan.
const PlanVersion = 1

// ProcessImprovementPlan is the result of a retrospective. The first part is
// computed and must stay as it is; the agent that runs the skill writes the rest.
type ProcessImprovementPlan struct {
	Version int `json:"version"`
	Computed

	Summary     string       `json:"summary"`
	Bottlenecks []Bottleneck `json:"bottlenecks"`
	Changes     []Change     `json:"changes"`
	Acceptance  []Target     `json:"acceptance"`
	Rollback    string       `json:"rollback"`
}

// Computed is what the core derives from the history at AsOf.
type Computed struct {
	Milestone     string      `json:"milestone"`
	Interim       bool        `json:"interim"` // the gate was not DONE
	AsOf          Point       `json:"as_of"`
	Coverage      Coverage    `json:"coverage"`
	Configuration Config      `json:"configuration"`
	Metrics       []Metric    `json:"metrics"`
	Comparison    *Comparison `json:"comparison"`       // null: no milestone closed before
	Required      []Change    `json:"required_changes"` // proposed by the core
}

// Coverage says how much of the history could be read.
type Coverage struct {
	Revisions  int      `json:"revisions"`
	Observed   int      `json:"observed"`
	Unobserved []Span   `json:"unobserved"`
	Malformed  []int    `json:"malformed"`
	Unmatched  int      `json:"unmatched_measures"`
	Notes      []string `json:"notes"`
}

// Config is the process policy a milestone ran with.
type Config struct {
	Milestone     string            `json:"milestone"`
	ReviewPolicy  map[string]string `json:"review_policy"`   // null: no version of tasks.json observed up to then
	MaxOpenBlocks *int              `json:"max_open_blocks"` // null: same
	Levels        map[string]int    `json:"levels"`          // tasks per execution mode
}

// Comparison sets the metrics against the milestone closed before.
type Comparison struct {
	Baseline      string   `json:"baseline"`
	Faster        []Delta  `json:"faster"`
	Slower        []Delta  `json:"slower"`
	QualityWorse  []Delta  `json:"quality_worse"`
	NotComparable []string `json:"not_comparable"` // missing or partial data in one of the two
}

type Delta struct {
	Metric string  `json:"metric"`
	Before float64 `json:"before"`
	After  float64 `json:"after"`
}

type Bottleneck struct {
	ID       string   `json:"id"`
	Metrics  []string `json:"metrics"`
	Evidence string   `json:"evidence"`
	Cause    string   `json:"cause"`
}

// Change is a proposal: nothing here is applied by recording the plan.
type Change struct {
	ID            string          `json:"id"`
	Bottlenecks   []string        `json:"bottlenecks,omitempty"`
	Current       json.RawMessage `json:"current"`
	Proposed      json.RawMessage `json:"proposed"`
	Rationale     string          `json:"rationale"`
	Risks         []string        `json:"risks"`
	Benefit       string          `json:"benefit"`
	QualityImpact string          `json:"quality_impact"`

	Touches      *[]string       `json:"touches,omitempty"`      // of domain.Protected, for proposed
	Alternatives []domain.Option `json:"alternatives,omitempty"` // to proposed, besides keeping the current rules
}

// Target is an acceptance metric: the change is kept only if it holds.
type Target = domain.Criterion

// RestoreID is the change the core proposes when speed was paid with quality.
const RestoreID = "RESTORE-PREVIOUS-POLICY"

// ErrInput marks a request that cannot be satisfied as given.
var ErrInput = errors.New("invalid retrospective request")

var (
	unsafeName = regexp.MustCompile(`[^A-Za-z0-9_-]`)
	fieldName  = regexp.MustCompile(`^[a-z0-9_]+$`)
)

// PlanPath is where the plan of a milestone lives, relative to root. An id may
// be any text: the bytes that are not safe in a file name become %XX.
func PlanPath(milestone string, interim bool) string {
	milestone = unsafeName.ReplaceAllStringFunc(milestone, func(s string) string {
		out := ""
		for i := 0; i < len(s); i++ {
			out += fmt.Sprintf("%%%02X", s[i])
		}
		return out
	})
	if interim {
		milestone += ".interim"
	}
	return ".axiom/retrospectives/" + milestone + ".json"
}

// Compute derives the measured part of the plan of a milestone at a point.
func Compute(root, milestone string, at Point) (*Computed, error) {
	h, err := ReadAt(root, at)
	if err != nil {
		return nil, err
	}
	all := h.tracks()
	closed := func(m string) string {
		if gate := all[h.now.Policy.Gates[m]]; gate != nil && gate.last.Status == "DONE" {
			return gate.last.UpdatedAt
		}
		return ""
	}
	known := false
	for _, t := range all {
		known = known || t.last.Milestone == milestone
	}
	if !known {
		return nil, fmt.Errorf("%w: milestone %q has no tasks", ErrInput, milestone)
	}
	c := &Computed{Milestone: milestone, Interim: closed(milestone) == "", AsOf: Point{h.Revision, at.Lines, at.At},
		Coverage:      Coverage{h.Revision, h.Observed, h.Unobserved, h.Malformed, len(h.Unmatched), h.Notes},
		Configuration: h.config(milestone, h.Revision, all), Metrics: h.Metrics(milestone), Required: []Change{}}
	limit, base := closed(milestone), ""
	for m := range h.now.Policy.Gates {
		if x := closed(m); m != milestone && x != "" && (limit == "" || x < limit) && (base == "" || x > closed(base) || x == closed(base) && m > base) {
			base = m
		}
	}
	if base == "" {
		return c, nil
	}
	c.Comparison = compare(base, h.Metrics(base), c.Metrics)
	if len(c.Comparison.Faster) > 0 && len(c.Comparison.QualityWorse) > 0 {
		names := func(list []Delta) string {
			out := []string{}
			for _, d := range list {
				out = append(out, fmt.Sprintf("%s %v to %v", d.Metric, d.Before, d.After))
			}
			return strings.Join(out, ", ")
		}
		closing := 0
		for _, s := range h.Steps {
			if s.State.ID == h.now.Policy.Gates[base] && s.State.Status == "DONE" && s.From != "DONE" {
				closing = s.Revision
			}
		}
		c.Required = append(c.Required, Change{ID: RestoreID, Current: raw(c.Configuration), Proposed: raw(h.config(base, closing, all)),
			Rationale:     "Times improved (" + names(c.Comparison.Faster) + ") while quality got worse (" + names(c.Comparison.QualityWorse) + ").",
			Risks:         []string{"The times may go back to those of " + base + "."},
			Benefit:       "Back to the quality measured in " + base + " while the causes are studied.",
			QualityImpact: "Restores the review levels in force when quality was better.", Touches: &[]string{}})
	}
	return c, nil
}

func raw(v interface{}) json.RawMessage {
	out, _ := json.Marshal(v) // maps, strings and finite numbers always encode
	return out
}

// config is the policy in the last version of tasks.json seen up to a revision.
func (h *History) config(milestone string, revision int, all map[string]*track) Config {
	c := Config{Milestone: milestone, Levels: map[string]int{}}
	best := -1
	for rev, s := range h.snaps {
		if rev <= revision && rev > best {
			best, c.ReviewPolicy, c.MaxOpenBlocks = rev, s.Policy.ReviewPolicy, &s.Policy.MaxOpenBlocks
		}
	}
	for _, t := range all {
		if t.last.Milestone == milestone {
			c.Levels[t.last.Mode]++
		}
	}
	return c
}

func compare(baseline string, before, after []Metric) *Comparison {
	c := &Comparison{Baseline: baseline, Faster: []Delta{}, Slower: []Delta{}, QualityWorse: []Delta{}, NotComparable: []string{}}
	old, now := byID(before), byID(after)
	for _, id := range timeMetrics {
		a, b := old[id], now[id]
		switch {
		case !a.complete() || !b.complete():
			c.NotComparable = append(c.NotComparable, id)
		case *b.Value < *a.Value:
			c.Faster = append(c.Faster, Delta{id, *a.Value, *b.Value})
		case *b.Value > *a.Value:
			c.Slower = append(c.Slower, Delta{id, *a.Value, *b.Value})
		}
	}
	for _, id := range qualityMetrics {
		a, b := old[id], now[id]
		switch {
		case a.complete() && b.Value != nil && *b.Value > *a.Value: // a lower bound is enough here
			c.QualityWorse = append(c.QualityWorse, Delta{id, *a.Value, *b.Value})
		case !a.complete() || !b.complete():
			c.NotComparable = append(c.NotComparable, id)
		}
	}
	return c
}

func byID(list []Metric) map[string]Metric {
	out := map[string]Metric{}
	for _, m := range list {
		out[m.ID] = m
	}
	return out
}

// sum identifies a measured part.
func (c *Computed) sum() string {
	s := sha256.Sum256(raw(c))
	return hex.EncodeToString(s[:])
}

// Draft computes the plan of a milestone now and writes it for the agent to
// complete. A plan somebody worked on is replaced only on request. The journal
// records what was drafted and when, out of reach of whoever edits the plan.
func Draft(root, milestone string, replace bool) (p *ProcessImprovementPlan, path string, err error) {
	root = filepath.Clean(root)
	var text []byte
	_, err = store.Log(root, func([]byte) (store.Event, error) {
		if p, path, text, err = draft(root, milestone, replace); err != nil {
			return store.Event{}, err
		}
		return store.Event{Kind: store.EventDraft, At: p.AsOf.At, Revision: p.AsOf.Revision, Milestone: milestone, Interim: p.Interim, SHA256: p.sum()}, nil
	})
	if err != nil {
		return nil, path, err
	}
	return p, path, store.WriteMicroFile(root, strings.TrimPrefix(path, ".axiom/"), text)
}

func draft(root, milestone string, replace bool) (*ProcessImprovementPlan, string, []byte, error) {
	c, err := Compute(root, milestone, Point{Lines: -1, At: time.Now().UTC().Format("2006-01-02T15:04:05Z")})
	if err != nil {
		return nil, "", nil, err
	}
	p := &ProcessImprovementPlan{Version: PlanVersion, Computed: *c, Bottlenecks: candidates(c.Metrics), Changes: []Change{}, Acceptance: []Target{}}
	path := PlanPath(milestone, c.Interim)
	dir := filepath.Join(root, ".axiom", "retrospectives")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, path, nil, err
	}
	if err := realDir(dir); err != nil {
		return nil, path, nil, err
	}
	old, err := store.ReadMicroFile(root, strings.TrimPrefix(path, ".axiom/"))
	if err != nil {
		return nil, path, nil, err
	}
	if old != nil && !replace && !untouched(old) {
		return nil, path, nil, fmt.Errorf("%w: %s was already worked on: use --replace to start again", ErrInput, path)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(p); err != nil {
		return nil, path, nil, err
	}
	return p, path, buf.Bytes(), nil
}

func realDir(dir string) error {
	if st, err := os.Lstat(dir); err == nil && !st.IsDir() {
		return errors.New(".axiom/retrospectives must be a real directory")
	}
	return nil // absent: there is no plan
}

func untouched(old []byte) bool {
	p, err := decode(old)
	if err != nil || p.Summary != "" || p.Rollback != "" || len(p.Changes)+len(p.Acceptance) > 0 {
		return false
	}
	return reflect.DeepEqual(p.Bottlenecks, candidates(p.Metrics))
}

// candidates are where to look first: the longest elapsed time and every count
// that should be zero. Causes are for the agent to find.
func candidates(metrics []Metric) []Bottleneck {
	m := byID(metrics)
	picked, longest := []Metric{}, Metric{}
	for _, id := range []string{"time.in_progress", "time.in_review", "time.start_delay", "time.blocked", "time.integration"} {
		if x := m[id]; x.Value != nil && *x.Value > 0 && (longest.Value == nil || *x.Value > *longest.Value) {
			longest = x
		}
	}
	if longest.Value != nil {
		picked = append(picked, longest)
	}
	for _, id := range []string{"rounds.correction", "findings.gate_only", "tasks.blocked", "tasks.reopened", "checks.missing"} {
		if x := m[id]; x.Value != nil && *x.Value > 0 {
			picked = append(picked, x)
		}
	}
	out := []Bottleneck{}
	for i, x := range picked {
		out = append(out, Bottleneck{ID: fmt.Sprintf("B%d", i+1), Metrics: []string{x.ID},
			Evidence: fmt.Sprintf("%s = %v %s (%d of %d observed)", x.ID, *x.Value, x.Unit, x.Sample, x.Expected)})
	}
	return out
}

func decode(raw []byte) (*ProcessImprovementPlan, error) {
	if err := ExactKeys(raw); err != nil {
		return nil, err
	}
	var p ProcessImprovementPlan
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("trailing data after the plan")
	}
	if p.Version != PlanVersion {
		return nil, fmt.Errorf("version %d is not supported", p.Version)
	}
	return &p, nil
}

// ExactKeys refuses JSON whose keys are repeated or not spelled as the fields.
func ExactKeys(raw []byte) error {
	return exactKeys(json.NewDecoder(bytes.NewReader(raw)), true)
}

// exactKeys reads one value and refuses repeated keys and, where the keys are the
// fields of the plan, other spellings of them: the decoder takes both, so a reader
// could see other values than the ones checked.
func exactKeys(dec *json.Decoder, fields bool) error {
	t, err := dec.Token()
	if err != nil {
		return err
	}
	switch t {
	case json.Delim('['):
		for dec.More() {
			if err := exactKeys(dec, fields); err != nil {
				return err
			}
		}
	case json.Delim('{'):
		seen := map[string]bool{}
		for dec.More() {
			k, err := dec.Token()
			if err != nil {
				return err
			}
			key, _ := k.(string)
			if seen[key] || fields && !fieldName.MatchString(key) {
				return fmt.Errorf("repeated or misspelled key %q", key)
			}
			seen[key] = true
			free := false // keys that are data
			switch key {
			case "by", "levels", "review_policy", "current", "proposed":
				free = true
			}
			if err := exactKeys(dec, fields && !free); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = dec.Token() // the closing bracket
	return err
}

// ReadPlan reads the plan of a milestone and returns its bytes, not checked.
func ReadPlan(root, milestone string, interim bool) (*ProcessImprovementPlan, []byte, error) {
	path := PlanPath(milestone, interim)
	if err := domain.CheckMicroDir(root); err != nil {
		return nil, nil, err
	}
	if err := realDir(filepath.Join(root, ".axiom", "retrospectives")); err != nil {
		return nil, nil, err
	}
	data, err := store.ReadMicroFile(root, strings.TrimPrefix(path, ".axiom/"))
	if err != nil {
		return nil, nil, err
	}
	if data == nil {
		return nil, nil, fmt.Errorf("%w: no %s: run `axiom retrospective plan --milestone %s`", ErrInput, path, milestone)
	}
	p, err := decode(data)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", ErrInput, path, err)
	}
	if p.Milestone != milestone || p.Interim != interim {
		return nil, nil, fmt.Errorf("%w: %s holds another retrospective (milestone %s, interim %v)", ErrInput, path, p.Milestone, p.Interim)
	}
	return p, data, nil
}

// Check reads the plan of a milestone, computes its measured part again and
// verifies what the agent wrote. It returns the bytes it checked.
func Check(root, milestone string, interim bool) (*ProcessImprovementPlan, []byte, domain.Errors, error) {
	root = filepath.Clean(root)
	p, data, err := ReadPlan(root, milestone, interim)
	if err != nil {
		return nil, nil, nil, err
	}
	journal, err := store.ReadMicroFile(root, store.JournalFile)
	if err != nil {
		return nil, nil, nil, err
	}
	rec, before, late := lastDraft(journal, milestone, interim)
	if rec == nil {
		return p, data, append(domain.Errors{{Code: "retrospective.unrecorded", Message: "the journal has no record of this draft: run `axiom retrospective plan` again"}}, written(p)...), nil
	}
	c, err := Compute(root, milestone, Point{Revision: rec.Revision, Lines: before, At: rec.At})
	if err != nil {
		return nil, nil, nil, err
	}
	errs := altered(&p.Computed, c)
	if late || c.sum() != rec.SHA256 {
		errs = append(errs, domain.Error{Code: "retrospective.history_changed", Message: "the history up to the draft is not the one the draft was computed from"})
	}
	if !interim {
		now, err := Read(root)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, s := range now.Steps {
			if s.State.Milestone == milestone && s.Revision > rec.Revision {
				errs = append(errs, domain.Error{Code: "retrospective.outdated", Message: fmt.Sprintf(
					"%s changed at revision %d, after the draft: run `axiom retrospective plan --milestone %s --replace` and complete it again", s.State.ID, s.Revision, milestone)})
				break
			}
		}
	}
	return p, data, append(errs, written(p)...), nil
}

// altered compares the measured part with the one computed again, by field.
func altered(have, want *Computed) domain.Errors {
	var a, b map[string]interface{}
	_ = json.Unmarshal(raw(have), &a)
	_ = json.Unmarshal(raw(want), &b)
	var errs domain.Errors
	keys := []string{}
	for k := range b {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !reflect.DeepEqual(a[k], b[k]) {
			detail := ""
			if k == "metrics" {
				detail = ": " + strings.Join(changedMetrics(have.Metrics, want.Metrics), ", ")
			}
			errs = append(errs, domain.Error{Code: "retrospective.altered", Message: k + " differs from what the history shows" + detail})
		}
	}
	return errs
}

func changedMetrics(have, want []Metric) []string {
	a, b, out := byID(have), byID(want), []string{}
	for _, m := range want {
		if x, ok := a[m.ID]; !ok || string(raw(x)) != string(raw(m)) {
			out = append(out, m.ID)
		}
	}
	for _, m := range have {
		if _, ok := b[m.ID]; !ok {
			out = append(out, m.ID+" (unknown)")
		}
	}
	if len(out) == 0 {
		out = append(out, "order or repetition")
	}
	return out
}

// written verifies the part of the agent.
func written(p *ProcessImprovementPlan) domain.Errors {
	var errs domain.Errors
	bad := func(code, format string, a ...interface{}) {
		errs = append(errs, domain.Error{Code: "retrospective." + code, Message: fmt.Sprintf(format, a...)})
	}
	blank := func(s string) bool { return strings.TrimSpace(s) == "" }
	metrics := byID(p.Metrics)
	if blank(p.Summary) {
		bad("incomplete", "summary is empty")
	}
	found := map[string]bool{}
	for _, b := range p.Bottlenecks {
		if blank(b.ID) || found[b.ID] {
			bad("incomplete", "bottleneck %q: id empty or repeated", b.ID)
		}
		found[b.ID] = true
		if blank(b.Cause) || blank(b.Evidence) || len(b.Metrics) == 0 {
			bad("incomplete", "bottleneck %s needs metrics, evidence and a cause (remove it if it is not one)", b.ID)
		}
		for _, id := range b.Metrics {
			if m, ok := metrics[id]; !ok {
				bad("unknown_metric", "bottleneck %s cites unknown metric %s", b.ID, id)
			} else if m.Value == nil {
				bad("missing_data", "bottleneck %s relies on %s, which is missing (%s)", b.ID, id, m.Reason)
			}
		}
	}
	changes := map[string]bool{RestoreID: true} // reserved to the core
	for _, c := range p.Changes {
		if blank(c.ID) || changes[c.ID] {
			bad("incomplete", "change %q: id empty, reserved or repeated", c.ID)
		}
		changes[c.ID] = true
		if len(c.Bottlenecks) == 0 {
			bad("incomplete", "change %s names no bottleneck", c.ID)
		}
		for _, b := range c.Bottlenecks {
			if !found[b] {
				bad("incomplete", "change %s refers to unknown bottleneck %s", c.ID, b)
			}
		}
		risks := len(c.Risks) > 0
		for _, r := range c.Risks {
			risks = risks && !blank(r)
		}
		empty := func(v json.RawMessage) bool {
			s := string(bytes.TrimSpace(v))
			return s == "" || s == "null" || s == `""` || s == "{}" || s == "[]"
		}
		ids := map[string]bool{domain.OptionKeep: true, domain.OptionNew: true}
		for _, o := range c.Proposal().Options {
			if blank(o.ID) || ids[o.ID] || empty(o.Proposed) || o.ID != domain.OptionProposed && blank(o.Description) {
				bad("incomplete", "change %s: option %q needs an id of its own, a description and proposed", c.ID, o.ID)
			}
			ids[o.ID] = true
			if _, err := ParseRecalibration(o.Proposed); err != nil {
				bad("incomplete", "change %s, option %s: %s: %v", c.ID, o.ID, RecalibrationKind, err)
			}
			if o.Touches != nil {
				if x, ok := domain.Within(*o.Touches, domain.Protected); !ok {
					bad("incomplete", "change %s, option %s touches %q, which is none of %s", c.ID, o.ID, x, strings.Join(domain.Protected, ", "))
				}
			}
		}
		if empty(c.Current) || empty(c.Proposed) || blank(c.Rationale) || !risks || blank(c.Benefit) || blank(c.QualityImpact) {
			bad("incomplete", "change %s needs current, proposed, rationale, risks, benefit and quality_impact", c.ID)
		}
	}
	for _, t := range p.Acceptance {
		if _, ok := metrics[t.Metric]; !ok {
			bad("unknown_metric", "acceptance cites unknown metric %q", t.Metric)
		}
		if t.Op != "<=" && t.Op != ">=" || t.Value == nil {
			bad("incomplete", "acceptance of %s needs op (<= or >=) and value", t.Metric)
		}
	}
	if len(p.Changes)+len(p.Required) > 0 && (len(p.Acceptance) == 0 || blank(p.Rollback)) {
		bad("incomplete", "a plan with changes needs acceptance metrics and a rollback")
	}
	return errs
}
