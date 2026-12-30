package process

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"axiom/internal/domain"
	"axiom/internal/store"
)

// version is tasks.json at the current revision, less shift.
func (w *world) version(shift int) string {
	gates, list := map[string]string{"M1": "A-009", "M2": "B-009"}, []*domain.Task{}
	for _, id := range w.order {
		list = append(list, w.tasks[id])
	}
	raw, _ := json.Marshal(map[string]interface{}{"revision": w.rev - shift, "tasks": list, "execution_policy": map[string]interface{}{"gates": gates}})
	return string(raw)
}

// random makes one legal transition, if the task it picks has one.
func (w *world) random(r *rand.Rand, min int) {
	id := w.order[r.Intn(len(w.order))]
	reset := func(x *domain.Task) {
		x.Status, x.ClaimedAt, x.Review, x.HeadSHA, x.Evidence = "TODO", nil, nil, nil, nil
	}
	switch x := w.tasks[id]; {
	case x.Status == "TODO":
		w.claim(min, id)
	case x.Status == "BLOCKED", x.Status == "DONE" && r.Intn(4) == 0:
		w.step(min, id, reset)
	case x.Status == "DONE":
	case r.Intn(6) == 0:
		w.step(min, id, func(x *domain.Task) { x.Status = "BLOCKED" })
	case x.Status == "IN_PROGRESS":
		w.submit(min, id)
	case x.Review != nil:
		w.done(min, id)
	default:
		w.review(min, id, []string{"APPROVED", "CHANGES_REQUESTED"}[r.Intn(2)], blocker)
	}
}

// Random histories of which only a part is observed: with revisions lost, or
// imported when the work had already begun. A metric declared complete is the
// true one, a lower bound is never higher, and the measured part of a plan
// computed at some point is computed again identically at the end.
func TestRandomPartialHistories(t *testing.T) {
	for seed := int64(0); seed < 48; seed++ {
		t.Run(fmt.Sprint(seed), func(t *testing.T) { t.Parallel(); randomHistory(t, seed) })
	}
}

func randomHistory(t *testing.T, seed int64) {
	r := rand.New(rand.NewSource(seed))
	w := newWorld(t)
	w.add("A-001", "M1", "STANDARD")
	w.add("A-009", "M1", "DEEP", "A-001")
	w.add("B-001", "M2", "STANDARD", "A-009")
	w.add("B-009", "M2", "DEEP", "B-001")
	shift, imported := 0, seed%3 == 0
	commits, lines := r.Float64()*0.6, r.Float64()
	if imported {
		for i := 0; i < 5+r.Intn(20); i++ {
			w.random(r, i)
		}
		shift = w.rev - r.Intn(2) // becomes revision 0 or 1
		commits, lines = commits/2, 1
	}
	root, full, part := repo(t), "", ""
	for _, l := range w.lines {
		full += l + "\n"
	}
	first := newWorld(t) // before any write
	for _, id := range w.order {
		x := *w.tasks[id]
		first.add(id, x.Milestone, *x.ExecutionMode, x.Dependencies...)
	}
	truth := repo(t)
	put(t, truth, "tasks.json", first.version(0))
	git(t, truth, "add", "tasks.json")
	git(t, truth, "commit", "-qm", "x")
	commit := func() {
		put(t, root, "tasks.json", w.version(shift))
		git(t, root, "add", "tasks.json")
		git(t, root, "commit", "-q", "--allow-empty", "-m", "x")
	}
	commit()
	var drafted *ProcessImprovementPlan
	changed := false // M1, after the draft
	total := 20 + r.Intn(30)
	for i := 0; i < total; i++ {
		min, from := 30+i, len(w.lines)
		if r.Intn(4) == 0 {
			w.measure(Phases[r.Intn(3)], min, min+r.Intn(3), r.Intn(2)*100, w.order[r.Intn(4)])
		} else {
			w.random(r, min)
		}
		for _, l := range w.lines[from:] {
			full += l + "\n"
			var ev store.Event
			_ = json.Unmarshal([]byte(l), &ev)
			for _, s := range ev.Changed {
				changed = changed || drafted != nil && s.Milestone == "M1"
			}
			ev.Revision -= shift
			raw, _ := json.Marshal(ev)
			if ev.Kind == store.EventMeasure || ev.Revision > 0 && r.Float64() < lines { // a lost measure leaves no trace
				part += string(raw) + "\n"
			}
		}
		put(t, root, ".axiom/journal.jsonl", part)
		if i == total/2 && w.rev > shift {
			commit()
			p, _, err := Draft(root, "M1", false)
			if err != nil {
				t.Fatal(err)
			}
			drafted = p
			raw, _ := os.ReadFile(filepath.Join(root, ".axiom", "journal.jsonl"))
			part = string(raw)
		} else if r.Float64() < commits {
			commit()
		}
	}
	put(t, root, "tasks.json", w.version(shift))
	put(t, truth, "tasks.json", w.version(0))
	put(t, truth, ".axiom/journal.jsonl", full)
	if drafted != nil {
		_, _, errs, err := Check(root, "M1", drafted.Interim)
		if err != nil {
			t.Fatal(err)
		}
		outdated := false
		for _, e := range errs {
			if e.Code == "retrospective.outdated" {
				outdated = true
			} else if e.Code != "retrospective.incomplete" { // nobody wrote the causes
				t.Errorf("%v", e)
			}
		}
		if outdated != (changed && !drafted.Interim) {
			t.Errorf("outdated %v, changed %v, interim %v", outdated, changed, drafted.Interim)
		}
	}
	h, all := read(t, root), read(t, truth)
	for _, m := range []string{"M1", "M2"} {
		real := byID(all.Metrics(m))
		for _, x := range h.Metrics(m) {
			y := real[x.ID]
			switch {
			case x.Value == nil:
			case x.complete():
				if y.Value == nil || *x.Value != *y.Value {
					t.Errorf("%s %s: complete %s, really %s", m, x.ID, show(x), show(y))
				}
			case x.Unit != "seconds per task" && y.Value != nil && *x.Value > *y.Value:
				t.Errorf("%s %s: bound %s, really %s", m, x.ID, show(x), show(y))
			}
		}
	}
}
