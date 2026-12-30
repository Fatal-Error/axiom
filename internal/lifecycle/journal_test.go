package lifecycle

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"axiom/internal/process"
	"axiom/internal/store"
)

func events(t *testing.T, root string) []store.Event {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, ".axiom", store.JournalFile))
	if err != nil {
		t.Fatal(err)
	}
	list, bad := process.ParseJournal(raw)
	if len(bad) > 0 {
		t.Fatal("malformed", bad)
	}
	return list
}

// AXI-033-AC01: one event per revision for every transition, refused ones none.
func TestEveryTransitionIsJournaled(t *testing.T) {
	root := chainRepo(t)
	in := func(cmd string) store.Scope { return store.Scope{Command: cmd} }
	must := func(_ interface{}, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	claim := func() string {
		must(Claim(root, "AXI-001", "c", "", "", rev(t, root), in("claim")))
		return liveClaim(t, root, "AXI-001")
	}
	must(Release(root, "AXI-001", claim(), "r", rev(t, root), in("release")))
	must(Block(root, "AXI-001", claim(), "r", "", "u", "", rev(t, root), in("block")))
	must(Unblock(root, "AXI-001", "r", rev(t, root), in("unblock")))
	id := claim()
	_, _, err := Submit(root, "AXI-001", id, work(t, root, "AXI-001", "x"), pass("AXI-001"), rev(t, root), in("submit"))
	must(nil, err)
	if _, err := Done(root, []string{"AXI-001"}, "", "", rev(t, root), in("done")); err == nil { // not reviewed
		t.Fatal("done without review")
	}
	_, _, err = Review(root, []string{"AXI-001"}, "rev", "APPROVED", "s", "", "", rev(t, root), in("review"))
	must(nil, err)
	must(Done(root, []string{"AXI-001"}, "", "", rev(t, root), in("done")))
	must(Reopen(root, "AXI-001", "r", rev(t, root), in("reopen")))
	got := []string{}
	for i, ev := range events(t, root) {
		if ev.Revision != i+2 || len(ev.Changed) != 1 {
			t.Fatalf("%d: %+v", i, ev)
		}
		got = append(got, ev.Command+">"+ev.Changed[0].Status)
	}
	if s := strings.Join(got, " "); s != "claim>IN_PROGRESS release>TODO claim>IN_PROGRESS block>BLOCKED unblock>TODO claim>IN_PROGRESS submit>REVIEW review>REVIEW done>DONE reopen>TODO" {
		t.Fatal(s)
	}
	h, err := process.Read(root)
	if err != nil || h.Observed != h.Revision || len(h.Unobserved) != 0 || len(h.Notes) != 0 {
		t.Fatalf("%v %+v", err, h)
	}
}

// Interrupted between the journal and tasks.json: the state is the old one, the
// write is repeated and the history shows it once.
func TestInterruptedWriteLeavesOneStep(t *testing.T) {
	if os.Getenv("AXIOM_TEST_CRASH_ROOT") != "" {
		store.TestCrashAfterTempWrite = true
		_, _ = Claim(os.Getenv("AXIOM_TEST_CRASH_ROOT"), "AXI-001", "crashed", "", "", nil)
		return
	}
	root := chainRepo(t)
	cmd := exec.Command(os.Args[0], "-test.run", "^TestInterruptedWriteLeavesOneStep$")
	cmd.Env = append(os.Environ(), "AXIOM_TEST_CRASH_ROOT="+root)
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "simulated crash") {
		t.Fatalf("%v %s", err, out)
	}
	if ev := events(t, root); len(ev) != 1 || loadTask(t, root, "AXI-001").Status != "TODO" {
		t.Fatalf("%+v", ev)
	}
	h, _ := process.Read(root)
	for _, s := range h.Steps {
		if s.State.Status != "TODO" {
			t.Fatalf("a write that never happened is in the history: %+v", s)
		}
	}
	claimNext(t, root, "AXI-001")
	h, _ = process.Read(root)
	if last := h.Steps[len(h.Steps)-1]; len(events(t, root)) != 2 || last.Revision != 2 || last.State.Status != "IN_PROGRESS" || len(h.Steps) != 5 {
		t.Fatalf("%+v", h.Steps)
	}
}

// Concurrent writers: whoever loses the lock or the revision logs nothing.
func TestConcurrentWritersJournalOnce(t *testing.T) {
	root := chainRepo(t)
	start := rev(t, root)
	var wg sync.WaitGroup
	won := make([]bool, 12)
	for i := range won {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := Claim(root, "AXI-001", "c", "", "", start)
			won[i] = err == nil
		}()
	}
	wg.Wait()
	n := 0
	for _, ok := range won {
		if ok {
			n++
		}
	}
	if n != 1 || len(events(t, root)) != 1 {
		t.Fatalf("%d winners, %d events", n, len(events(t, root)))
	}
}

// A journal that cannot be written stops the write; a symlink is never followed.
func TestJournalFailureStopsTheWrite(t *testing.T) {
	root := chainRepo(t)
	outside := filepath.Join(t.TempDir(), "x")
	writeFile(t, root, ".axiom/keep", "")
	symlinkOrSkip(t, outside, filepath.Join(root, ".axiom", store.JournalFile))
	before, _ := os.ReadFile(filepath.Join(root, "tasks.json"))
	if _, err := Claim(root, "AXI-001", "c", "", "", rev(t, root)); err == nil {
		t.Fatal("written without a journal")
	}
	after, _ := os.ReadFile(filepath.Join(root, "tasks.json"))
	if _, err := os.Stat(outside); err == nil || string(before) != string(after) {
		t.Fatal("something was written")
	}
}
