package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"axiom/internal/domain"
	"axiom/internal/process"
	"axiom/internal/store"
)

// cmdMeasure logs the start or the end of a phase in the journal. It changes no
// task and no revision.
func cmdMeasure(argv []string) int {
	fs := flag.NewFlagSet("measure", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	phase := fs.String("phase", "", strings.Join(process.Phases, ", ")+" (required)")
	tokens := fs.Int("tokens", -1, "tokens spent, declared by the agent (end only)")
	args, err := parsePositional(fs, argv)
	if err != nil {
		return exitBadInput
	}
	valid := false
	for _, p := range process.Phases {
		valid = valid || p == *phase
	}
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == "tokens" })
	if len(args) < 2 || args[0] != "start" && args[0] != "end" || !valid || given && (args[0] == "start" || *tokens < 0) {
		fmt.Fprintln(os.Stderr, "usage: axiom measure start|end [--root DIR] <task-id>... --phase implementation|verification|review [--tokens N (end only)]")
		return exitBadInput
	}
	ids := args[1:]
	sort.Strings(ids)
	ev := store.Event{Mark: args[0], Tasks: ids, Phase: *phase}
	if given {
		ev.Tokens = tokens
	}
	errNoStart := errors.New("no open start for these tasks and this phase")
	ev, err = store.Measure(*root, ev, func(t *domain.Tracker, journal []byte) error {
		byID := t.TaskByID()
		for i, id := range ids {
			if byID[id] == nil || i > 0 && ids[i-1] == id {
				return fmt.Errorf("unknown task %s, or listed twice", id)
			}
		}
		if ev.Mark == "end" {
			events, _ := process.ParseJournal(journal)
			_, open := process.Pair(events)
			for _, o := range open {
				if o.Mark == "start" && o.Phase == ev.Phase && strings.Join(o.Tasks, " ") == strings.Join(ids, " ") {
					return nil
				}
			}
			return errNoStart
		}
		return nil
	})
	if errors.Is(err, errNoStart) {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitState
	}
	if err != nil {
		return mapTransitionError(err)
	}
	printJSON(envelope{SchemaVersion: 1, Command: "measure", Revision: ev.Revision, Data: ev})
	return exitOK
}
