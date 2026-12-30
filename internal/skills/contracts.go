package skills

import (
	"sort"
	"strings"

	"axiom/internal/domain"
)

// Contracts is the catalogue of data passed between steps, field to type. They
// are views of what the tracker, Git and the journal hold, not new stores.
var Contracts = map[string]map[string]string{
	"TaskBrief": {"task_id": "string", "spec": "markdown", "acceptance_criteria": "criterion[]", "execution_mode": "mode",
		"review_block": "string", "branch": "string", "required_evidence": "evidence-type[]"},
	"ChangeSet":              {"task_id": "string", "branch": "string", "base_sha": "commit", "head_sha": "commit", "files": "path[]"},
	"EvidenceBundle":         {"task_id": "string", "head_sha": "commit", "entries": "evidence[]"},
	"ReviewVerdict":          {"task_id": "string", "head_sha": "commit", "reviewer": "string", "result": "verdict", "summary": "string", "findings": "finding[]"},
	"ProcessData":            {"milestone": "string", "metrics": "metric[]", "coverage": "coverage"},
	"ProcessImprovementPlan": {"milestone": "string", "metrics": "metric[]", "bottlenecks": "bottleneck[]", "changes": "change[]", "acceptance": "criterion[]", "rollback": "string"},
}

// WorkflowVersion identifies the step sequence checked below.
const WorkflowVersion = "1"

// steps: what the core supplies to a role and what it needs back to authorize
// the next transition. Reviewers also receive the implementation's outputs.
var steps = map[string]struct{ supplied, needed []ContractRef }{
	"implement": {[]ContractRef{all("TaskBrief")}, []ContractRef{
		{"ChangeSet", []string{"task_id", "branch", "base_sha", "head_sha"}}, {"EvidenceBundle", []string{"task_id", "head_sha", "entries"}}}},
	"review":        {[]ContractRef{all("TaskBrief")}, []ContractRef{{"ReviewVerdict", []string{"task_id", "head_sha", "reviewer", "result", "summary"}}}},
	"retrospective": {[]ContractRef{all("ProcessData")}, []ContractRef{all("ProcessImprovementPlan")}},
}

func all(contract string) ContractRef {
	r := ContractRef{Contract: contract}
	for f := range Contracts[contract] {
		r.Fields = append(r.Fields, f)
	}
	sort.Strings(r.Fields)
	return r
}

// missing lists the contract fields wanted but not offered, as Contract.field.
func missing(wanted []ContractRef, offered ...[]ContractRef) []string {
	have := map[string]bool{}
	for _, refs := range offered {
		for _, r := range refs {
			for _, f := range r.Fields {
				have[r.Contract+"."+f] = true
			}
		}
	}
	out := []string{}
	for _, r := range wanted {
		for _, f := range r.Fields {
			if !have[r.Contract+"."+f] {
				out = append(out, r.Contract+"."+f)
			}
		}
	}
	sort.Strings(out)
	return out
}

// CheckStep verifies one resolved skill against what the core supplies and
// needs. before: skills of the preceding steps, whose outputs are available.
func CheckStep(r *Resolved, before ...*Resolved) domain.Errors {
	var errs domain.Errors
	st := steps[r.Role]
	offered := [][]ContractRef{st.supplied}
	names := []string{"the core"}
	for _, b := range before {
		offered = append(offered, b.Outputs)
		names = append(names, b.ID)
	}
	if m := missing(r.Inputs, offered...); len(m) > 0 {
		errs = append(errs, e("contract.input_unavailable", "%s needs %s, not produced by %s", r.ID, strings.Join(m, ", "), strings.Join(names, " or ")))
	}
	if m := missing(st.needed, r.Outputs); len(m) > 0 {
		errs = append(errs, e("contract.output_missing", "%s does not produce %s, needed to authorize the next step", r.ID, strings.Join(m, ", ")))
	}
	return errs
}

// CheckEvidence verifies that a skill can produce every evidence type required.
func CheckEvidence(r *Resolved, required []string) domain.Errors {
	var errs domain.Errors
	for _, t := range required {
		if t != "" && !contains(r.Evidence, t) {
			errs = append(errs, e("contract.evidence_type", "%s cannot produce %s evidence (declares: %s)", r.ID, t, strings.Join(r.Evidence, ", ")))
		}
	}
	return errs
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func sortErrors(errs domain.Errors) {
	sort.SliceStable(errs, func(i, j int) bool {
		if errs[i].Code != errs[j].Code {
			return errs[i].Code < errs[j].Code
		}
		return errs[i].Message < errs[j].Message
	})
}
