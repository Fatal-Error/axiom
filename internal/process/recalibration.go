package process

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"axiom/internal/domain"
)

// RecalibrationKind is the only change Axiom carries out itself.
const RecalibrationKind = "review_recalibration"

// Recalibration moves named tasks of one class between DEEP and STANDARD.
type Recalibration struct {
	Kind     string   `json:"kind"`
	Category string   `json:"category"`
	Risk     string   `json:"risk"`
	From     string   `json:"from"`
	To       string   `json:"to"`
	Tasks    []string `json:"tasks"`
}

// Recalibration reads the proposal; nil when it is of another kind, which only a
// person can carry out.
func (c Change) Recalibration() (*Recalibration, error) {
	var free map[string]interface{}
	if json.Unmarshal(c.Proposed, &free) != nil || free["kind"] != RecalibrationKind {
		return nil, nil
	}
	if err := exactKeys(json.NewDecoder(bytes.NewReader(c.Proposed)), true); err != nil {
		return nil, err
	}
	var r Recalibration
	dec := json.NewDecoder(bytes.NewReader(c.Proposed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing data")
	}
	if !(r.From == "DEEP" && r.To == "STANDARD" || r.From == "STANDARD" && r.To == "DEEP") {
		return nil, fmt.Errorf("only DEEP to STANDARD or back, not %q to %q", r.From, r.To)
	}
	if r.Category == "" || r.Risk == "" || len(r.Tasks) == 0 {
		return nil, fmt.Errorf("category, risk and tasks are required")
	}
	return &r, nil
}

// Proposals are the changes of the agent and those required by the core.
func (p *ProcessImprovementPlan) Proposals() []Change {
	return append(append([]Change{}, p.Changes...), p.Required...)
}

// Values returns what the plan measured for some metrics.
func (p *ProcessImprovementPlan) Values(criteria []domain.Criterion) []domain.MetricValue {
	metrics, out := byID(p.Metrics), []domain.MetricValue{}
	for _, c := range criteria {
		out = append(out, domain.MetricValue{ID: c.Metric, Value: metrics[c.Metric].Value})
	}
	return out
}

// Unmet says why the plan does not show that a criterion holds, "" when all do.
func (p *ProcessImprovementPlan) Unmet(criteria []domain.Criterion) string {
	metrics := byID(p.Metrics)
	for _, c := range criteria {
		m := metrics[c.Metric]
		switch {
		case c.Value == nil || !m.complete():
			return fmt.Sprintf("%s was not measured completely in %s", c.Metric, p.Milestone)
		case c.Op == "<=" && *m.Value <= *c.Value, c.Op == ">=" && *m.Value >= *c.Value:
		default:
			return fmt.Sprintf("%s is %v in %s, not %s %v", c.Metric, *m.Value, p.Milestone, c.Op, *c.Value)
		}
	}
	return ""
}
