package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"axiom/internal/domain"
	"axiom/internal/lifecycle"
	"axiom/internal/process"
)

// cmdRetrospective: plan computes and writes the draft, check verifies the
// completed plan, record binds it to the tracker. Then a person decides on each
// proposal (approve, refuse, postpone), or an adaptive run applies it.
func cmdRetrospective(argv []string) int {
	usage := func() int {
		fmt.Fprintln(os.Stderr, "usage: axiom retrospective plan --milestone M [--replace] [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective check --milestone M [--interim] [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective record --milestone M --by NAME --expect-revision N [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective approve|refuse|postpone --milestone M --change ID --by NAME --reason R --expect-revision N [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective apply --milestone M --change ID --agent NAME --reason R --expect-revision N [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective rollback DECISION --by NAME --reason R --expect-revision N [--root DIR]")
		return exitBadInput
	}
	if len(argv) == 0 {
		return usage()
	}
	action, argv := argv[0], argv[1:]
	fs := flag.NewFlagSet("retrospective "+action, flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	milestone := fs.String("milestone", "", "milestone (required)")
	fail := func(err error) int {
		if errors.Is(err, process.ErrInput) {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			return exitBadInput
		}
		return mapTransitionError(err)
	}
	switch action {
	case "plan":
		replace := fs.Bool("replace", false, "discard a plan already worked on")
		if fs.Parse(argv) != nil || fs.NArg() != 0 || *milestone == "" {
			return usage()
		}
		p, path, err := process.Draft(*root, *milestone, *replace)
		if err != nil {
			return fail(err)
		}
		printJSON(envelope{SchemaVersion: 1, Command: "retrospective", Revision: p.AsOf.Revision, Data: map[string]interface{}{"path": path, "plan": p}})
		return exitOK
	case "check":
		interim := fs.Bool("interim", false, "the plan made before the gate closed")
		if fs.Parse(argv) != nil || fs.NArg() != 0 || *milestone == "" {
			return usage()
		}
		p, _, errs, err := process.Check(*root, *milestone, *interim)
		if err != nil {
			return fail(err)
		}
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "ERROR [%s] %s\n", e.Code, e.Message)
		}
		if errs == nil {
			errs = domain.Errors{}
		}
		printJSON(envelope{SchemaVersion: 1, Command: "retrospective", Revision: p.AsOf.Revision, Data: map[string]interface{}{
			"path": process.PlanPath(*milestone, *interim), "valid": len(errs) == 0, "errors": errs}})
		if len(errs) > 0 {
			return exitReviewGate
		}
		return exitOK
	case "record":
		by := fs.String("by", "", "who ran the retrospective (required)")
		args, expectRevision, err := parseFlags(fs, argv)
		if err != nil {
			return exitBadInput
		}
		if len(args) != 0 || *milestone == "" || *by == "" {
			return usage()
		}
		t, err := lifecycle.RecordRetrospective(*root, *milestone, *by, expectRevision, scope("retrospective record", argv))
		if err != nil {
			return mapTransitionError(err)
		}
		recorded := t.ExecutionPolicy.Retrospective.Recorded
		printJSON(envelope{SchemaVersion: 1, Command: "retrospective", Revision: t.Revision, Data: map[string]interface{}{
			"recorded": recorded[len(recorded)-1], "retrospectives_due": append([]string{}, domain.RetrospectivesDue(t)...), "decisions_due": append([]domain.Undecided{}, domain.DecisionsDue(t)...)}})
		return exitOK
	case "approve", "refuse", "postpone", "apply", "rollback":
		change, by := new(string), new(string)
		if action != "rollback" {
			change = fs.String("change", "", "change of the recorded plan (required)")
		}
		if action == "apply" {
			by = fs.String("agent", "", "the agent of the adaptive run (required)")
		} else {
			by = fs.String("by", "", "who decides (required)")
		}
		reason := fs.String("reason", "", "why (required)")
		args, rev, err := parseFlags(fs, argv)
		if err != nil {
			return exitBadInput
		}
		if action == "rollback" && len(args) != 1 || action != "rollback" && (len(args) != 0 || *milestone == "" || *change == "") {
			return usage()
		}
		sc := scope("retrospective "+action, argv)
		var t *domain.Tracker
		switch action {
		case "rollback":
			t, err = lifecycle.RollbackChange(*root, args[0], *by, *reason, rev, sc)
		case "apply":
			t, err = lifecycle.ApplyChange(*root, *milestone, *change, *by, *reason, rev, sc)
		default:
			outcome := map[string]string{"approve": domain.OutcomeApplied, "refuse": domain.OutcomeRefused, "postpone": domain.OutcomePostponed}[action]
			t, err = lifecycle.Decide(*root, *milestone, *change, outcome, *by, *reason, rev, sc)
		}
		if err != nil {
			return mapTransitionError(err)
		}
		d := t.Process.Decisions[len(t.Process.Decisions)-1]
		for _, x := range t.Process.Decisions {
			if action == "rollback" && x.ID == args[0] {
				d = x
			}
		}
		printJSON(envelope{SchemaVersion: 1, Command: "retrospective", Revision: t.Revision, Data: map[string]interface{}{
			"decision": d, "decisions_due": append([]domain.Undecided{}, domain.DecisionsDue(t)...)}})
		return exitOK
	}
	return usage()
}

// startRetrospectives writes the draft of each milestone just closed. The
// closure is already saved: a failure is reported and the retrospective stays due.
func startRetrospectives(root string, t *domain.Tracker, ids []string) []map[string]string {
	out := []map[string]string{}
	for _, m := range domain.RetrospectivesDue(t) {
		for _, id := range ids {
			if t.ExecutionPolicy.Gates[m] != id {
				continue
			}
			item := map[string]string{"milestone": m, "next": "run the milestone-retrospective skill now, then `axiom retrospective record`"}
			_, path, err := process.Draft(root, m, false)
			item["plan"] = path
			if err != nil {
				item["error"] = err.Error()
				fmt.Fprintf(os.Stderr, "WARNING: %s is closed, but the draft of its retrospective failed: %v\n", m, err)
			}
			out = append(out, item)
		}
	}
	return out
}
