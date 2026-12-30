// Package process reads how the Macro backlog evolved: the journal where there
// is one, otherwise the versions of tasks.json in Git. It only reads, and what
// neither source shows is reported as missing, never assumed.
package process

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"axiom/internal/domain"
	"axiom/internal/store"
)

// Phases that `axiom measure` accepts.
var Phases = []string{"implementation", "verification", "review"}

// Step is one observed change of one task.
type Step struct {
	Revision int             `json:"revision"`
	At       string          `json:"at"` // "" when unknown
	Source   string          `json:"source"`
	Command  string          `json:"command,omitempty"` // journal only
	Exact    bool            `json:"exact"`             // false: unobserved revisions may hide earlier steps of this task
	From     string          `json:"from"`              // "" for a new task
	State    store.TaskState `json:"state"`
}

// Span is a range of revisions, both ends included.
type Span struct {
	From int `json:"from"`
	To   int `json:"to"`
}

// Measure is a phase of one or more tasks with both ends.
type Measure struct {
	Tasks  []string `json:"tasks"`
	Phase  string   `json:"phase"`
	Start  string   `json:"start"`
	End    string   `json:"end"`
	Tokens *int     `json:"tokens"` // declared; null when not
}

// History is everything the two sources show.
type History struct {
	Revision   int           `json:"revision"`
	Steps      []Step        `json:"steps"`
	Observed   int           `json:"observed"`   // revisions seen from 1 to Revision
	Unobserved []Span        `json:"unobserved"` // revisions neither source shows
	Measures   []Measure     `json:"measures"`
	Unmatched  []store.Event `json:"unmatched"` // a start without end, or an end without start
	Malformed  []int         `json:"malformed"` // journal lines that cannot be read
	Notes      []string      `json:"notes"`

	now       *snapshot
	snaps     map[int]*snapshot
	uncertain map[string]bool // tasks that unobserved revisions may have changed after their last step
}

// Point is a moment of the history.
type Point struct {
	Revision int    `json:"revision"` // 0: the current one
	Lines    int    `json:"-"`        // of the journal that count, negative: all
	At       string `json:"at"`       // for the reader: clocks may go back
}

// Now is the point with everything known.
var Now = Point{Lines: -1}

// snapshot is one version of tasks.json, decoded leniently: old versions have
// other fields.
type snapshot struct {
	Revision int            `json:"revision"`
	Tasks    []*domain.Task `json:"tasks"`
	Policy   struct {
		ReviewPolicy  map[string]string `json:"review_policy"`
		MaxOpenBlocks int               `json:"max_open_blocks"`
		Gates         map[string]string `json:"gates"`
	} `json:"execution_policy"`
}

// Read builds the history of the backlog in root.
func Read(root string) (*History, error) { return ReadAt(root, Now) }

// ReadAt builds the history as it was at a point, so that what was computed then
// can be computed again.
func ReadAt(root string, at Point) (*History, error) {
	raw, err := os.ReadFile(filepath.Join(root, "tasks.json"))
	if err != nil {
		return nil, err
	}
	var now snapshot
	if err := json.Unmarshal(raw, &now); err != nil {
		return nil, fmt.Errorf("tasks.json: %w", err)
	}
	h := &History{Revision: now.Revision, Steps: []Step{}, Unobserved: []Span{}, Notes: []string{}, now: &now}
	if at.Revision > now.Revision {
		return nil, fmt.Errorf("revision %d is in the future: tasks.json is at %d", at.Revision, now.Revision)
	}
	if at.Revision > 0 || at.Lines >= 0 {
		h.Revision = at.Revision
	}
	snaps, unreadable, err := gitSnapshots(root, h)
	if unreadable > 0 && at.Lines < 0 && at.At == "" { // of now: a plan sees them as unobserved revisions
		h.Notes = append(h.Notes, fmt.Sprintf("%d committed versions of tasks.json cannot be read", unreadable))
	}
	if err != nil {
		h.Notes = append(h.Notes, "Git history of tasks.json not available: "+err.Error())
	}
	snaps[now.Revision] = &now // the file itself, committed or not
	if err := domain.CheckMicroDir(root); err != nil {
		return nil, err
	}
	journal, err := store.ReadMicroFile(root, store.JournalFile)
	if err != nil {
		return nil, err
	}
	h.snaps = snaps
	h.replay(snaps, h.journal(journal, at.Lines))
	return h, nil
}

// ParseJournal returns the readable events and the numbers of the other lines.
func ParseJournal(raw []byte) (events []store.Event, malformed []int) {
	malformed = []int{}
	for i, line := range bytes.Split(raw, []byte("\n")) {
		if line = bytes.TrimSpace(line); len(line) == 0 {
			continue
		}
		var ev store.Event
		if json.Unmarshal(line, &ev) != nil || ev.Version != 1 || ev.Revision < 0 ||
			!(ev.Kind == store.EventMeasure || ev.Kind == store.EventWrite && ev.Revision > 0 || ev.Kind == store.EventDraft && ev.Milestone != "") {
			malformed = append(malformed, i+1)
			continue
		}
		events = append(events, ev)
	}
	return events, malformed
}

// journal returns the writes up to the revision of the history and pairs the
// measures, from the first lines of the journal (limit < 0: all). It only grows at
// the end, so the same lines give the same result later, whatever the clock does.
func (h *History) journal(raw []byte, limit int) map[int]store.Event {
	lines := bytes.Split(raw, []byte("\n"))
	if limit >= 0 && limit < len(lines) {
		lines = lines[:limit]
	}
	events, malformed := ParseJournal(bytes.Join(lines, []byte("\n")))
	h.Malformed = malformed
	writes := map[int]store.Event{}
	marks := []store.Event{}
	for _, ev := range events {
		if ev.Kind == store.EventMeasure {
			marks = append(marks, ev)
		} else if ev.Kind == store.EventWrite && ev.Revision <= h.Revision { // a later one was logged but never written
			writes[ev.Revision] = ev // the last wins
		}
	}
	h.Measures, h.Unmatched = Pair(marks)
	return writes
}

// lastDraft finds the record of the last draft of a plan and the number of lines
// before it. late: a write or a measure the draft should have seen comes after it.
func lastDraft(raw []byte, milestone string, interim bool) (draft *store.Event, before int, late bool) {
	for i, line := range bytes.Split(raw, []byte("\n")) {
		events, _ := ParseJournal(line)
		if len(events) == 0 {
			continue
		}
		switch ev := events[0]; {
		case ev.Kind == store.EventDraft && ev.Milestone == milestone && ev.Interim == interim:
			draft, before, late = &ev, i, false
		case draft != nil && (ev.Kind == store.EventWrite && ev.Revision <= draft.Revision || ev.Kind == store.EventMeasure && ev.Revision < draft.Revision):
			late = true
		}
	}
	return draft, before, late
}

// Pair matches each end with the open start of the same tasks and phase. A
// second start abandons the first.
func Pair(marks []store.Event) ([]Measure, []store.Event) {
	done, unmatched := []Measure{}, []store.Event{}
	open := map[string]store.Event{}
	for _, ev := range marks {
		if ev.Kind != store.EventMeasure {
			continue
		}
		k := key(ev)
		start, ok := open[k]
		switch {
		case ev.Mark == "start":
			if ok {
				unmatched = append(unmatched, start)
			}
			open[k] = ev
		case !ok || ev.Mark != "end" || !ordered(start.At, ev.At):
			unmatched = append(unmatched, ev)
		default:
			done = append(done, Measure{Tasks: start.Tasks, Phase: ev.Phase, Start: start.At, End: ev.At, Tokens: ev.Tokens})
			delete(open, k)
		}
	}
	for _, ev := range open {
		unmatched = append(unmatched, ev)
	}
	sort.SliceStable(unmatched, func(i, j int) bool {
		a, b := unmatched[i], unmatched[j]
		return a.At+key(a) < b.At+key(b)
	})
	return done, unmatched
}

func key(ev store.Event) string {
	ids := append([]string{}, ev.Tasks...)
	sort.Strings(ids)
	return ev.Phase + " " + strings.Join(ids, " ")
}

func ordered(start, end string) bool {
	a, errA := time.Parse(time.RFC3339, start)
	b, errB := time.Parse(time.RFC3339, end)
	return errA == nil && errB == nil && !b.Before(a)
}

// replay walks the revisions in order. The journal says exactly what changed; a
// version of tasks.json adds only what differs from the state known so far.
func (h *History) replay(snaps map[int]*snapshot, writes map[int]store.Event) {
	state := map[string]store.TaskState{}
	last := 0
	h.uncertain = map[string]bool{}
	gap := false // since the last version of tasks.json: tasks never seen are uncertain too
	seen := map[int]bool{}
	for rev := range snaps {
		seen[rev] = rev <= h.Revision
	}
	for rev := range writes {
		seen[rev] = true
	}
	revs := []int{}
	for rev, ok := range seen {
		if ok {
			revs = append(revs, rev)
		}
	}
	sort.Ints(revs)
	for _, rev := range revs {
		ev, snap := writes[rev], snaps[rev]
		if snap != nil && !confirms(snap, ev) {
			// logged, interrupted, then the revision was written by a tool without a journal
			h.Notes = append(h.Notes, fmt.Sprintf("journal event of revision %d ignored: tasks.json at that revision differs", rev))
			ev = store.Event{}
		}
		if rev > 0 { // revision 0 is the state before the first write
			h.Observed++
		}
		if rev > last+1 {
			h.Unobserved = append(h.Unobserved, Span{last + 1, rev - 1})
			gap = true
			for id := range state {
				h.uncertain[id] = true
			}
		}
		last = rev
		add := func(source, command, at string, s store.TaskState) {
			old, known := state[s.ID]
			exact := !h.uncertain[s.ID] && (known || !gap)
			delete(h.uncertain, s.ID) // this step tells its state again
			if known && same(old, s) {
				return
			}
			state[s.ID] = s
			if at == "" {
				at = s.UpdatedAt
			}
			h.Steps = append(h.Steps, Step{Revision: rev, At: at, Source: source, Command: command, Exact: exact, From: old.Status, State: s})
		}
		for _, s := range ev.Changed {
			add("journal", ev.Command, ev.At, s)
		}
		if snap != nil {
			for _, task := range snap.Tasks {
				if task != nil && task.ID != "" {
					add("git", "", "", store.StateOf(task))
				}
			}
			gap = false
		}
	}
}

// confirms reports whether tasks.json holds what the event says it wrote.
func confirms(snap *snapshot, ev store.Event) bool {
	byID := map[string]store.TaskState{}
	for _, task := range snap.Tasks {
		if task != nil {
			byID[task.ID] = store.StateOf(task)
		}
	}
	for _, s := range ev.Changed {
		if !same(byID[s.ID], s) {
			return false
		}
	}
	return true
}

// same: a JSON round trip turns an empty list into none.
func same(a, b store.TaskState) bool {
	if len(a.Evidence) == 0 && len(b.Evidence) == 0 {
		a.Evidence, b.Evidence = nil, nil
	}
	return reflect.DeepEqual(a, b)
}

// gitSnapshots reads every version of tasks.json reachable from HEAD; of two
// with the same revision the later commit wins.
func gitSnapshots(root string, h *History) (out map[int]*snapshot, unreadable int, err error) {
	out = map[int]*snapshot{}
	list, err := store.GitOut(root, "log", "--reverse", "--topo-order", "--format=%H", "--", "tasks.json")
	if err != nil {
		return out, 0, err
	}
	if shallow, _ := store.GitOut(root, "rev-parse", "--is-shallow-repository"); shallow == "true" {
		h.Notes = append(h.Notes, "shallow clone: older versions of tasks.json are not here")
	}
	commits := strings.Fields(list)
	if len(commits) == 0 {
		return out, 0, nil
	}
	cmd := store.GitCmd(root, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(strings.Join(commits, ":./tasks.json\n") + ":./tasks.json\n")
	raw, err := cmd.Output()
	if err != nil {
		return out, 0, err
	}
	r := bufio.NewReader(bytes.NewReader(raw))
	for range commits {
		head, err := r.ReadString('\n')
		if err != nil {
			return out, 0, fmt.Errorf("git cat-file: %w", err)
		}
		if strings.HasSuffix(head, " missing\n") {
			continue // removed in that commit
		}
		var sha, kind string
		var size int
		if _, err := fmt.Sscanf(head, "%s %s %d", &sha, &kind, &size); err != nil {
			return out, 0, errors.New("git cat-file: unexpected output")
		}
		body := make([]byte, size+1)
		if _, err := io.ReadFull(r, body); err != nil {
			return out, 0, fmt.Errorf("git cat-file: %w", err)
		}
		var s snapshot
		if json.Unmarshal(body[:size], &s) != nil || s.Tasks == nil || s.Revision < 0 {
			unreadable++
			continue
		}
		out[s.Revision] = &s
	}
	return out, unreadable, nil
}
