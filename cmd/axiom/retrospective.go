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
// completed plan, record binds it to the tracker. Then each change is a choice:
// of a person (choose), or of the team of an autopilot run (convene, vote).
func cmdRetrospective(argv []string) int {
	usage := func() int {
		fmt.Fprintln(os.Stderr, "usage: axiom retrospective plan --milestone M [--replace] [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective check --milestone M [--interim] [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective record --milestone M --by NAME [--person] --expect-revision N [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective choose --milestone M --change ID (--option O | --new TEXT | --postpone) --by NAME --reason R --expect-revision N [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective convene --milestone M --agent NAME --expect-revision N [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective vote --milestone M --change ID --agent ID --option O --reason R --expect-revision N [--root DIR]")
		fmt.Fprintln(os.Stderr, "       axiom retrospective config [--max-agents X] [--rule plurality|majority|unanimity] --by NAME --expect-revision N [--root DIR]")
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
		person := fs.Bool("person", false, "it was a person, who may also choose")
		args, expectRevision, err := parseFlags(fs, argv)
		if err != nil {
			return exitBadInput
		}
		if len(args) != 0 || *milestone == "" || *by == "" {
			return usage()
		}
		t, err := lifecycle.RecordRetrospective(*root, *milestone, *by, *person, expectRevision, scope("retrospective record", argv))
		if err != nil {
			return mapTransitionError(err)
		}
		recorded := t.ExecutionPolicy.Retrospective.Recorded
		printJSON(envelope{SchemaVersion: 1, Command: "retrospective", Revision: t.Revision, Data: map[string]interface{}{
			"recorded": recorded[len(recorded)-1], "retrospectives_due": append([]string{}, domain.RetrospectivesDue(t)...), "decisions_due": append([]domain.Undecided{}, domain.DecisionsDue(t)...)}})
		return exitOK
	case "choose", "convene", "vote", "config", "rollback":
		var change, by, reason, rule string
		var c lifecycle.Choice
		var agents int
		if action == "convene" || action == "vote" {
			fs.StringVar(&by, "agent", "", "the agent of the run, or for vote the id given by convene (required)")
		} else {
			fs.StringVar(&by, "by", "", "who decides (required)")
		}
		if action == "choose" || action == "vote" {
			fs.StringVar(&change, "change", "", "change of the recorded plan (required)")
			fs.StringVar(&c.Option, "option", "", "keep, proposed or the id of an alternative")
		}
		if action == "choose" {
			fs.StringVar(&c.New, "new", "", "another option: a text, or a review_recalibration as JSON")
			fs.BoolVar(&c.Postpone, "postpone", false, "choose later; the current rules stay")
		}
		if action == "config" {
			fs.IntVar(&agents, "max-agents", 0, "agents of a team")
			fs.StringVar(&rule, "rule", "", "plurality, majority or unanimity")
		} else if action != "convene" {
			fs.StringVar(&reason, "reason", "", "why (required)")
		}
		args, rev, err := parseFlags(fs, argv)
		if err != nil {
			return exitBadInput
		}
		needsMilestone, needsChange := action != "rollback" && action != "config", action == "choose" || action == "vote"
		if (action == "rollback") != (len(args) == 1) || len(args) > 1 || needsMilestone && *milestone == "" || needsChange && change == "" {
			return usage()
		}
		sc := scope("retrospective "+action, argv)
		var t *domain.Tracker
		switch action {
		case "choose":
			t, err = lifecycle.Choose(*root, *milestone, change, c, by, reason, rev, sc)
		case "convene":
			t, err = lifecycle.ConveneTeam(*root, *milestone, by, rev, sc)
		case "vote":
			t, err = lifecycle.CastVote(*root, *milestone, change, by, c.Option, reason, rev, sc)
		case "config":
			t, err = lifecycle.Configure(*root, agents, rule, by, rev, sc)
		case "rollback":
			t, err = lifecycle.RollbackChange(*root, args[0], by, reason, rev, sc)
		}
		if err != nil {
			return mapTransitionError(err)
		}
		r := t.ExecutionPolicy.Retrospective
		data := map[string]interface{}{"decisions_due": append([]domain.Undecided{}, domain.DecisionsDue(t)...)}
		if action == "config" {
			data["max_agents"], data["rule"] = r.TeamSettings()
		}
		if r != nil {
			for _, rec := range r.Recorded {
				if rec.Milestone != *milestone {
					continue
				}
				if action == "convene" {
					data["team"] = rec.Team
				}
				if d := t.DecisionOn(rec, change); needsChange && d != nil {
					data["decision"] = d
				}
			}
		}
		if action == "rollback" {
			for _, d := range t.Process.Decisions {
				if d.ID == args[0] {
					data["decision"] = d
				}
			}
		}
		printJSON(envelope{SchemaVersion: 1, Command: "retrospective", Revision: t.Revision, Data: data})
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
