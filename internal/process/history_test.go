package process

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"axiom/internal/store"
)

func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init", "-q", "-b", "main")
	return root
}

func git(t *testing.T, root string, args ...string) {
	t.Helper()
	full := append([]string{"-C", root, "-c", "user.name=T", "-c", "user.email=t@example.com"}, args...)
	if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

func put(t *testing.T, root, rel, text string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// when is a fixed time for each status: a task nobody touches keeps its time.
func when(status string) string {
	return fmt.Sprintf("2026-01-01T00:00:%02dZ", len(status))
}

// tracker writes a tasks.json with "ID:STATUS:ATTEMPT" tasks, committing it on request.
func tracker(t *testing.T, root string, rev int, commit bool, tasks ...string) {
	t.Helper()
	list := []map[string]interface{}{}
	for _, x := range tasks {
		f := strings.Split(x, ":")
		list = append(list, map[string]interface{}{"id": f[0], "status": f[1], "attempt": len(f[2]), "milestone": "M1", "updated_at": when(f[1]), "old_field": 1})
	}
	raw, _ := json.Marshal(map[string]interface{}{"revision": rev, "tasks": list})
	put(t, root, "tasks.json", string(raw))
	if commit {
		git(t, root, "add", "tasks.json")
		git(t, root, "commit", "-q", "-m", fmt.Sprint(rev))
	}
}

func brief(h *History) []string {
	out := []string{}
	for _, s := range h.Steps {
		mark := ""
		if !s.Exact {
			mark = "?"
		}
		out = append(out, fmt.Sprintf("%d%s %s %s %s>%s", s.Revision, mark, s.Source, s.State.ID, s.From, s.State.Status))
	}
	return out
}

func read(t *testing.T, root string) *History {
	t.Helper()
	h, err := Read(root)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func want(t *testing.T, got, exp interface{}) {
	t.Helper()
	if !reflect.DeepEqual(got, exp) {
		t.Fatalf("got  %v\nwant %v", got, exp)
	}
}

// AXI-033-AC02: without a journal the committed versions are enough, and what
// was never committed is missing, not guessed.
func TestHistoryFromGitOnly(t *testing.T) {
	root := repo(t)
	tracker(t, root, 0, true, "A-001:TODO:")
	tracker(t, root, 2, true, "A-001:TODO:", "A-002:TODO:")
	tracker(t, root, 3, true, "A-001:IN_PROGRESS:x", "A-002:TODO:")
	put(t, root, "tasks.json", "{broken")
	git(t, root, "commit", "-qam", "unreadable")
	tracker(t, root, 6, true, "A-001:DONE:x", "A-002:TODO:")
	tracker(t, root, 7, false, "A-001:DONE:x", "A-002:IN_PROGRESS:x")
	h := read(t, root)
	want(t, brief(h), []string{"0 git A-001 >TODO", "2? git A-002 >TODO", "3 git A-001 TODO>IN_PROGRESS",
		"6? git A-001 IN_PROGRESS>DONE", "7 git A-002 TODO>IN_PROGRESS"})
	want(t, h.Unobserved, []Span{{1, 1}, {4, 5}})
	want(t, []int{h.Observed, h.Revision}, []int{4, 7})
	want(t, len(h.Notes), 1)
	want(t, h.Steps[3].At, when("DONE"))
}

func event(rev int, cmd string, tasks ...string) string {
	ev := store.Event{Version: 1, Kind: store.EventWrite, At: fmt.Sprintf("2026-01-01T00:00:%02dZ", rev), Revision: rev, Command: cmd}
	for _, x := range tasks {
		f := strings.Split(x, ":")
		ev.Changed = append(ev.Changed, store.TaskState{ID: f[0], Status: f[1], Attempt: len(f[2]), Milestone: "M1", UpdatedAt: when(f[1])})
	}
	raw, _ := json.Marshal(ev)
	return string(raw) + "\n"
}

// The journal fills what Git misses; a repeated revision (interrupted write),
// one never written and a malformed line do not distort the result.
func TestHistoryMergesJournal(t *testing.T) {
	root := repo(t)
	tracker(t, root, 1, true, "A-001:TODO:")
	tracker(t, root, 5, true, "A-001:TODO:x")
	put(t, root, ".axiom/journal.jsonl",
		event(2, "claim", "A-001:IN_PROGRESS:x")+
			event(3, "block", "A-001:BLOCKED:x")+ // interrupted before tasks.json
			event(3, "submit", "A-001:REVIEW:x")+
			"{\"v\":1,\"kind\":\"wri\n"+
			event(5, "unblock", "A-001:TODO:x")+
			event(6, "claim", "A-001:IN_PROGRESS:xx")) // logged, never written
	h := read(t, root)
	want(t, brief(h), []string{"1 git A-001 >TODO", "2 journal A-001 TODO>IN_PROGRESS", "3 journal A-001 IN_PROGRESS>REVIEW",
		"5? journal A-001 REVIEW>TODO"})
	want(t, h.Malformed, []int{4})
	want(t, h.Unobserved, []Span{{4, 4}})
	// the same revision later written by a tool without a journal: the file wins
	tracker(t, root, 6, true, "A-001:BLOCKED:x")
	h = read(t, root)
	want(t, brief(h)[4:], []string{"6 git A-001 TODO>BLOCKED"})
	want(t, len(h.Notes), 1)
}

// A version of tasks.json closes a gap: a task added later is not uncertain.
func TestSnapshotClosesAGap(t *testing.T) {
	root := repo(t)
	tracker(t, root, 1, true, "A-001:TODO:")
	tracker(t, root, 5, true, "A-001:TODO:")
	tracker(t, root, 6, false, "A-001:TODO:", "B-001:TODO:")
	put(t, root, ".axiom/journal.jsonl", event(6, "import", "B-001:TODO:"))
	want(t, brief(read(t, root)), []string{"1 git A-001 >TODO", "6 journal B-001 >TODO"})
}

func TestPairMeasures(t *testing.T) {
	ev := func(mark, phase, at string, tasks ...string) store.Event {
		return store.Event{Kind: store.EventMeasure, Mark: mark, Phase: phase, At: "2026-01-01T00:" + at + "Z", Tasks: tasks}
	}
	end := ev("end", "review", "03:00", "A", "B")
	n := 42
	end.Tokens = &n
	done, open := Pair([]store.Event{
		ev("end", "review", "00:00", "A"), // no start
		ev("start", "review", "01:00", "A", "B"),
		ev("start", "review", "02:00", "A", "B"), // abandons the one before
		end,
		ev("start", "verification", "04:00", "A"), // still open
		ev("start", "implementation", "06:00", "A"),
		ev("end", "implementation", "05:00", "A"), // the clock went back
	})
	want(t, len(done), 1)
	want(t, []string{done[0].Start, done[0].End, fmt.Sprint(*done[0].Tokens)}, []string{"2026-01-01T00:02:00Z", "2026-01-01T00:03:00Z", "42"})
	got := []string{}
	for _, x := range open {
		got = append(got, x.Mark+" "+x.Phase)
	}
	want(t, got, []string{"end review", "start review", "start verification", "end implementation", "start implementation"})
}

// AXI-033-AC02 on real data: this repository until M7 was planned (revision
// 168) was governed without a journal.
func TestHistoryOfThisRepository(t *testing.T) {
	root := filepath.Join("..", "..")
	h, err := Read(root)
	if err != nil || h.Revision < 168 || h.Observed < 97 {
		t.Skipf("no full Git history here: %v", err)
	}
	rounds := map[string]int{}
	total := 0
	for _, s := range h.Steps {
		if s.Revision <= 168 && s.State.Review != nil && s.State.Review.Result == "CHANGES_REQUESTED" {
			rounds[s.State.ID+s.State.Review.ReviewedAt] = 1
		}
	}
	for range rounds {
		total++
	}
	missing := 0
	for _, x := range h.Unobserved {
		for r := x.From; r <= x.To && r <= 168; r++ {
			missing++
		}
	}
	want(t, []int{total, missing}, []int{9, 71}) // 97 of 168 were committed, besides revision 0
	want(t, h.Malformed, []int{})
}

// Each milestone, interim or final, has its own last draft.
func TestLastDraft(t *testing.T) {
	draft := func(m string, interim bool, rev int) string {
		raw, _ := json.Marshal(store.Event{Version: 1, Kind: store.EventDraft, Revision: rev, Milestone: m, Interim: interim})
		return string(raw) + "\n"
	}
	raw := []byte(event(1, "x") + draft("M1", true, 1) + event(2, "x") + draft("M1", false, 2) + draft("M2", true, 2) + event(3, "x"))
	for _, x := range []struct {
		m           string
		interim     bool
		rev, before int
	}{{"M1", true, 1, 1}, {"M1", false, 2, 3}, {"M2", true, 2, 4}} {
		if ev, before, late := lastDraft(raw, x.m, x.interim); ev == nil || ev.Revision != x.rev || before != x.before || late {
			t.Errorf("%+v: %+v %d %v", x, ev, before, late)
		}
	}
	if ev, _, _ := lastDraft(raw, "M2", false); ev != nil {
		t.Error(ev)
	}
	if _, _, late := lastDraft(append(raw, event(2, "x")...), "M2", true); !late {
		t.Error("a write that belongs before the draft was not noticed")
	}
	mark := func(rev int) string {
		raw, _ := json.Marshal(store.Event{Version: 1, Kind: store.EventMeasure, Revision: rev, Tasks: []string{"x"}, Phase: "review", Mark: "start"})
		return string(raw) + "\n"
	}
	if _, _, late := lastDraft(append(raw, mark(2)...), "M2", true); late {
		t.Error("a measure taken at the revision of the draft may come after it")
	}
	if _, _, late := lastDraft(append(raw, mark(1)...), "M2", true); !late {
		t.Error("a measure that belongs before the draft was not noticed (I2)")
	}
	if _, _, late := lastDraft(append(raw, mark(1)+event(2, "x")+draft("M2", true, 3)...), "M2", true); late {
		t.Error("a new draft saw what was late for the one before (I4)")
	}
}
