package process

import (
	"fmt"
	"math"
	"sort"
	"time"

	"axiom/internal/domain"
	"axiom/internal/store"
)

// Metric is one measured quantity. Value is null when it was not observed, with
// the reason; a value from part of the tasks says so in Reason. A zero is always
// an observed zero.
type Metric struct {
	ID       string             `json:"id"`
	Unit     string             `json:"unit"`
	Value    *float64           `json:"value"`
	By       map[string]float64 `json:"by,omitempty"`
	Sample   int                `json:"sample"`   // observed
	Expected int                `json:"expected"` // that should have been observed
	Source   string             `json:"source"`
	Reason   string             `json:"reason,omitempty"`
}

func (m Metric) complete() bool { return m.Value != nil && m.Sample == m.Expected }

const (
	fromHistory  = "journal and Git history of tasks.json"
	fromTracker  = "tasks.json"
	fromMeasures = "axiom measure"
	fromReviews  = "axiom review --findings"
)

// timeMetrics and qualityMetrics are compared with the previous milestone; for
// all of them lower is better.
var (
	timeMetrics    = []string{"time.implementation", "time.verification", "time.review", "time.in_progress", "time.in_review", "time.start_delay", "time.blocked", "time.integration"}
	qualityMetrics = []string{"tasks.reopened", "checks.missing", "findings.gate_only"}
)

// track is what the history shows of one task of the milestone.
type track struct {
	last     store.TaskState
	spec     *domain.Task // criteria and dependencies
	hidden   bool         // some of its changes were not observed
	spent    map[string]float64
	claimed  string // first claim seen
	first    bool   // it is the first there was
	reviews  []review
	blocked  bool
	reopened int
}

type review struct {
	key string // one round may cover several tasks
	*domain.Review
}

// phase of a task: REVIEW is split at the verdict.
func phase(s store.TaskState) string {
	switch {
	case s.Status == "IN_PROGRESS":
		return "in_progress"
	case s.Status == "REVIEW" && s.Review != nil:
		return "integration"
	case s.Status == "REVIEW":
		return "in_review"
	case s.Status == "BLOCKED":
		return "blocked"
	}
	return ""
}

// tracks follows every task known at the point of the history.
func (h *History) tracks() map[string]*track {
	spec := map[string]*domain.Task{}
	for _, t := range h.now.Tasks {
		if t != nil {
			spec[t.ID] = t
		}
	}
	out, since := map[string]*track{}, map[string]string{}
	for _, s := range h.Steps {
		id := s.State.ID
		t, isNew := out[id], false
		if t == nil {
			t, isNew = &track{spent: map[string]float64{}, spec: spec[id]}, true
			out[id] = t
		}
		switch x := s.State; {
		case isNew && x.Attempt == 0 && x.Status == "TODO": // no past
		case !isNew && (s.Exact || x.UpdatedAt == t.last.UpdatedAt): // every write stamps the task
		case x.Status == "IN_PROGRESS" && x.Attempt == 1 && x.ClaimedAt == x.UpdatedAt && t.last.Status != "DONE": // nothing to hide before a first claim
		default:
			t.hidden = true
		}
		if before, after := phase(t.last), phase(s.State); before != after {
			if d, ok := seconds(since[id], s.At); ok {
				t.spent[before] += d
			} else if before != "" {
				t.hidden = true
			}
			since[id] = s.At
		}
		if t.claimed == "" {
			t.claimed, t.first = s.State.ClaimedAt, s.State.ClaimedAt != "" && s.State.Attempt == 1
		}
		if r := s.State.Review; r != nil && r.Result != "SELF_VERIFIED" {
			scope := s.State.Block
			if scope == "" {
				scope = id
			}
			key := scope + " " + r.Reviewer + " " + r.ReviewedAt + " " + r.Result
			if n := len(t.reviews); n == 0 || t.reviews[n-1].key != key {
				t.reviews = append(t.reviews, review{key, r})
			} else {
				t.reviews[n-1].Review = r
			}
		}
		t.blocked = t.blocked || s.State.Status == "BLOCKED"
		if s.From == "DONE" && s.State.Status != "DONE" {
			t.reopened++
		}
		t.last = s.State
	}
	for id := range h.uncertain {
		out[id].hidden = true
	}
	return out
}

func seconds(from, to string) (float64, bool) {
	a, errA := time.Parse(time.RFC3339, from)
	b, errB := time.Parse(time.RFC3339, to)
	if errA != nil || errB != nil || b.Before(a) {
		return 0, false
	}
	return b.Sub(a).Seconds(), true
}

func round(v float64) float64 { return math.Round(v*10) / 10 }

// Metrics computes every metric of a milestone.
func (h *History) Metrics(milestone string) []Metric {
	all := h.tracks()
	ids := []string{}
	for id, t := range all {
		if t.last.Milestone == milestone {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	started, done := []string{}, []string{}
	begin, beginKnown := "", true // the first claim; not known: an earlier one was not observed
	for _, id := range ids {
		t := all[id]
		if t.claimed != "" || t.last.Attempt > 0 || t.last.Status == "DONE" {
			started = append(started, id)
		}
		if !t.first && len(started) > 0 && started[len(started)-1] == id {
			beginKnown = false
		}
		if t.last.Status == "DONE" {
			done = append(done, id)
		}
		if t.claimed != "" && (begin == "" || t.claimed < begin) {
			begin = t.claimed
		}
	}
	out := []Metric{}

	// mean seconds of the tasks for which get knows the time
	mean := func(id, source, why string, of []string, get func(id string) (float64, bool)) {
		m := Metric{ID: id, Unit: "seconds per task", Source: source, Expected: len(of)}
		sum, by, n := 0.0, map[string]float64{}, map[string]int{}
		for _, x := range of {
			if v, ok := get(x); ok {
				sum += v
				m.Sample++
				by[all[x].last.Mode] += v
				n[all[x].last.Mode]++
			}
		}
		switch {
		case len(of) == 0:
			m.Reason = "no DONE task of the milestone to measure"
		case m.Sample == 0:
			m.Reason = why
		default:
			v := round(sum / float64(m.Sample))
			m.Value, m.By = &v, map[string]float64{}
			for level := range by {
				m.By[level] = round(by[level] / float64(n[level]))
			}
			if m.Sample < m.Expected {
				m.Reason = fmt.Sprintf("only the %d of %d tasks observed: %s", m.Sample, m.Expected, why)
			}
		}
		out = append(out, m)
	}
	// a count: partial data give a lower bound, or nothing when they show none
	count := func(id, unit, source, why string, value int, by map[string]float64, sample, expected int) {
		m := Metric{ID: id, Unit: unit, Source: source, Sample: sample, Expected: expected}
		switch {
		case expected == 0:
			m.Reason = "nothing to observe in this milestone yet"
		case sample < expected && value == 0:
			m.Reason = why
		default:
			v := float64(value)
			m.Value, m.By = &v, by
			if sample < expected {
				m.Reason = fmt.Sprintf("lower bound, %d of %d observed: %s", sample, expected, why)
			}
		}
		out = append(out, m)
	}

	// declared phases
	spent, tokens := map[string]map[string]float64{}, map[string]float64{}
	for _, m := range h.Measures {
		d, _ := seconds(m.Start, m.End)
		if spent[m.Phase] == nil {
			spent[m.Phase] = map[string]float64{}
		}
		for _, id := range m.Tasks { // shared evenly: the phase was one for all
			spent[m.Phase][id] += d / float64(len(m.Tasks))
			if m.Tokens != nil {
				tokens[id] += float64(*m.Tokens) / float64(len(m.Tasks))
			}
		}
	}
	half := map[string]bool{} // a start without end, or the opposite: that phase lasted longer
	for _, ev := range h.Unmatched {
		for _, id := range ev.Tasks {
			half[id], half[id+" "+ev.Phase] = true, true
		}
	}
	for _, p := range Phases {
		mean("time."+p, fromMeasures, "no `axiom measure` for this phase, or a start or end without the other", done, func(id string) (float64, bool) {
			v, ok := spent[p][id]
			return v, ok && !half[id+" "+p]
		})
	}

	// elapsed times
	const gaps = "some revisions of these tasks were not observed"
	for _, p := range []string{"in_progress", "in_review", "blocked", "integration"} {
		mean("time."+p, fromHistory, gaps, done, func(id string) (float64, bool) {
			return all[id].spent[p], !all[id].hidden
		})
	}
	lastDep := func(id string) (string, bool) {
		at := ""
		if all[id].spec == nil || len(all[id].spec.Dependencies) == 0 {
			return "", false
		}
		for _, d := range all[id].spec.Dependencies {
			dep := all[d]
			if dep == nil || dep.last.Status != "DONE" || dep.last.UpdatedAt == "" {
				return "", false
			}
			if dep.last.UpdatedAt > at {
				at = dep.last.UpdatedAt
			}
		}
		return at, true
	}
	dependent := []string{}
	for _, id := range done {
		if s := all[id].spec; s != nil && len(s.Dependencies) > 0 {
			dependent = append(dependent, id)
		}
	}
	mean("time.start_delay", fromHistory, "the closure of the dependencies or the first claim was not observed", dependent, func(id string) (float64, bool) {
		at, ok := lastDep(id)
		if !ok || all[id].hidden || all[id].claimed == "" {
			return 0, false
		}
		if at < begin { // the wait before the milestone started is not its own
			if !beginKnown {
				return 0, false
			}
			at = begin
		}
		if all[id].claimed <= at { // provisional start
			return 0, true
		}
		return seconds(at, all[id].claimed)
	})
	elapsed := Metric{ID: "time.elapsed", Unit: "seconds", Source: fromHistory, Expected: 1}
	if gate := all[h.now.Policy.Gates[milestone]]; gate == nil || gate.last.Status != "DONE" {
		elapsed.Reason = "the gate of the milestone is not DONE"
	} else if d, ok := seconds(begin, gate.last.UpdatedAt); ok && beginKnown {
		elapsed.Value, elapsed.Sample = &d, 1
	} else {
		elapsed.Reason = "the first claim was not observed"
	}
	out = append(out, elapsed)

	// counts of tasks
	seen, delayed, known, blocked, reopened := 0, 0, 0, 0, 0
	for _, id := range started {
		t := all[id]
		if !t.hidden {
			seen++
		}
		if t.blocked {
			blocked++
		}
		reopened += t.reopened
		if t.spec == nil || len(t.spec.Dependencies) == 0 {
			known++
		} else if at, ok := lastDep(id); ok && (beginKnown || at > begin) {
			known++
			if at > begin {
				delayed++
			}
		}
	}
	count("tasks.delayed_by_dependencies", "tasks", fromHistory, "some dependencies are open, or their closure or the first claim was not observed", delayed, nil, known, len(started))
	count("tasks.blocked", "tasks", fromHistory, gaps, blocked, nil, seen, len(started))
	count("tasks.reopened", "reopenings of DONE tasks", fromHistory, gaps, reopened, nil, seen, len(started))

	// review rounds and findings
	open := map[string]bool{}
	type tally struct {
		n, known, total int
		by              map[string]float64
	}
	structured := map[string]bool{} // a joint review may put its findings on one task
	for _, id := range ids {
		for _, r := range all[id].reviews {
			structured[r.key] = structured[r.key] || len(r.Findings) > 0
		}
	}
	add := func(x *tally, r review) {
		x.total++
		if r.Result == "CHANGES_REQUESTED" && !structured[r.key] {
			return
		}
		x.known++ // an approval has no blocking findings by rule
		for _, f := range r.Findings {
			if f.Blocking {
				x.n++
				x.by["severity:"+f.Severity]++
				x.by["category:"+f.Category]++
				x.by["phase:"+f.Phase]++
			}
		}
	}
	every, atGate := tally{by: map[string]float64{}}, tally{by: map[string]float64{}}
	reviewed, reviewedSeen := 0, 0
	for _, id := range started {
		t := all[id]
		if len(t.reviews) > 0 || t.hidden || t.last.Status == "DONE" && t.last.Mode != "FAST" {
			reviewed++
			if !t.hidden {
				reviewedSeen++
			} else { // rounds may be missing
				every.total++
				if id == h.now.Policy.Gates[milestone] {
					atGate.total++
				}
			}
		}
		for _, r := range t.reviews {
			if r.Result == "CHANGES_REQUESTED" {
				open[r.key] = true
			}
			add(&every, r)
			if id == h.now.Policy.Gates[milestone] {
				add(&atGate, r)
			}
		}
	}
	count("rounds.correction", "reviews that requested changes", fromHistory, gaps, len(open), nil, reviewedSeen, reviewed)
	const noFindings = "some reviews requested changes without structured findings, or were not observed"
	count("findings.blocking", "findings", fromReviews, noFindings, every.n, every.by, every.known, every.total)
	count("findings.gate_only", "blocking findings of the gate review", fromReviews, noFindings, atGate.n, atGate.by, atGate.known, atGate.total)

	// mandatory checks of closed tasks: a PASS per criterion and the review of the mode
	missing, by, checks := 0, map[string]float64{}, 0
	for _, id := range done {
		t := all[id]
		passed := map[string]bool{}
		for _, e := range t.last.Evidence {
			passed[e.AcceptanceID] = passed[e.AcceptanceID] || e.Result == "PASS" && e.HeadSHA == t.last.HeadSHA
		}
		if t.spec != nil {
			for _, ac := range t.spec.AcceptanceCriteria {
				checks++
				if !passed[ac.ID] {
					missing++
					by["evidence"]++
				}
			}
		}
		checks++
		if r := t.last.Review; r == nil || r.HeadSHA != t.last.HeadSHA || r.Result != "APPROVED" && !(r.Result == "SELF_VERIFIED" && t.last.Mode == "FAST") {
			missing++
			by["review"]++
		}
	}
	count("checks.missing", "mandatory checks not executed on DONE tasks", fromTracker, "", missing, by, checks, checks)

	levels := map[string]float64{}
	for _, id := range ids {
		levels[all[id].last.Mode]++
	}
	count("levels.tasks", "tasks", fromTracker, "", len(ids), levels, len(ids), len(ids))

	total, with, byLevel := 0.0, 0, map[string]float64{}
	for _, id := range started {
		if v, ok := tokens[id]; ok {
			if !half[id] {
				with++
			}
			total += v
			byLevel[all[id].last.Mode] += v
		}
	}
	for k, v := range byLevel {
		byLevel[k] = round(v)
	}
	count("tokens.total", "tokens declared", fromMeasures, "no tokens declared with `axiom measure end --tokens`, or a measure without its end", int(math.Round(total)), byLevel, with, len(started))
	return out
}
