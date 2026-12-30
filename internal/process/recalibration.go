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

// ParseRecalibration reads what an option proposes; nil when it is of another
// kind, which Axiom cannot carry out.
func ParseRecalibration(proposed json.RawMessage) (*Recalibration, error) {
	var free map[string]interface{}
	if json.Unmarshal(proposed, &free) != nil || free["kind"] != RecalibrationKind {
		return nil, nil
	}
	if err := exactKeys(json.NewDecoder(bytes.NewReader(proposed)), true); err != nil {
		return nil, err
	}
	var r Recalibration
	dec := json.NewDecoder(bytes.NewReader(proposed))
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

// Proposal is the change as a choice between options.
func (c Change) Proposal() domain.Proposal {
	return domain.Proposal{ID: c.ID, Current: c.Current,
		Options: append([]domain.Option{{ID: domain.OptionProposed, Proposed: c.Proposed, Touches: c.Touches}}, c.Alternatives...)}
}

// Proposals are the changes of the agent and those required by the core.
func (p *ProcessImprovementPlan) Proposals() []domain.Proposal {
	out := []domain.Proposal{}
	for _, c := range append(append([]Change{}, p.Changes...), p.Required...) {
		out = append(out, c.Proposal())
	}
	return out
}

// Measured are the metrics of the plan; null when not measured completely.
func (p *ProcessImprovementPlan) Measured() []domain.MetricValue {
	out := []domain.MetricValue{}
	for _, m := range p.Metrics {
		v := domain.MetricValue{ID: m.ID}
		if m.complete() {
			v.Value = m.Value
		}
		out = append(out, v)
	}
	return out
}
