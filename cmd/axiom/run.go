package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"axiom/internal/domain"
	"axiom/internal/lifecycle"
)

// cmdRun handles the delegations and the runs. Axiom starts no agent: a run
// only records who works, on what and within which authorization.
func cmdRun(argv []string) int {
	usage := func() int {
		fmt.Fprintln(os.Stderr, "usage: axiom run authorize --kind development --agent NAME --milestone M... --mode MODE... [--expires TIME] [--by NAME --fingerprint FP --expect-revision N]")
		fmt.Fprintln(os.Stderr, "       axiom run authorize --kind process --agent NAME --milestone M... --change review_recalibration --class CATEGORY/RISK... --criterion 'METRIC<=VALUE'... [--expires TIME] [--by NAME --fingerprint FP --expect-revision N]")
		fmt.Fprintln(os.Stderr, "       axiom run revoke ID --by NAME --reason R --expect-revision N")
		fmt.Fprintln(os.Stderr, "       axiom run start --agent NAME --mode MODE --authorization ID [--process-authorization ID] [--milestone M...] --expect-revision N")
		fmt.Fprintln(os.Stderr, "       axiom run stop --by NAME --reason R [--end] --expect-revision N")
		fmt.Fprintln(os.Stderr, "       axiom run resume --agent NAME --expect-revision N")
		fmt.Fprintln(os.Stderr, "       axiom run status")
		fmt.Fprintln(os.Stderr, "modes: SUPERVISED, AUTOPILOT, ADAPTIVE_AUTOPILOT")
		return exitBadInput
	}
	if len(argv) == 0 {
		return usage()
	}
	action, argv := argv[0], argv[1:]
	fs := flag.NewFlagSet("run "+action, flag.ContinueOnError)
	sc := scope("run "+action, argv)
	show := func(t *domain.Tracker) int {
		data := map[string]interface{}{"run": domain.SummarizeRun(t, time.Now()), "authorized_milestones": t.AuthorizedMilestones, "authorized_people": append([]string{}, t.AuthorizedPeople...), "process": t.Process}
		printJSON(envelope{SchemaVersion: 1, Command: "run", Revision: t.Revision, Data: data})
		return exitOK
	}
	if action == "status" {
		t, _, code := loadRoot(fs, argv)
		if code != 0 {
			return code
		}
		if fs.NArg() != 0 {
			return usage()
		}
		return show(t)
	}
	root := fs.String("root", ".", "repository root containing tasks.json")
	finish := func(t *domain.Tracker, err error) int {
		if err != nil {
			return mapTransitionError(err)
		}
		return show(t)
	}
	var milestones, modes, changes, classes, criteria listFlag
	switch action {
	case "authorize":
		kind := fs.String("kind", "", "development or process (required)")
		agent := fs.String("agent", "", "who receives the authorization (required)")
		expires := fs.String("expires", "", "RFC 3339 time")
		by := fs.String("by", "", "the person who approved the fingerprint")
		fingerprint := fs.String("fingerprint", "", "12+ characters of the fingerprint that was approved")
		fs.Var(&milestones, "milestone", "milestone (repeatable)")
		fs.Var(&modes, "mode", "allowed run mode (development, repeatable)")
		fs.Var(&changes, "change", "allowed process change (process, repeatable)")
		fs.Var(&classes, "class", "category/risk of the tasks that may change (process, repeatable)")
		fs.Var(&criteria, "criterion", "METRIC<=VALUE or METRIC>=VALUE that the retrospective must show (process, repeatable)")
		fs.String("expect-revision", "", "compare-and-set guard, to record")
		args, err := parsePositional(fs, argv)
		if err != nil {
			return exitBadInput
		}
		if len(args) != 0 {
			return usage()
		}
		a := domain.Authorization{Kind: *kind, Agent: *agent, Milestones: milestones, Modes: modes, Changes: changes, Classes: classes, ExpiresAt: *expires}
		for _, c := range criteria {
			x, err := criterion(c)
			if err != nil {
				fmt.Fprintln(os.Stderr, "ERROR:", err)
				return exitBadInput
			}
			a.Criteria = append(a.Criteria, x)
		}
		if *by == "" && *fingerprint == "" { // nothing recorded: what to show to the person who decides
			t, err := domain.LoadIn(*root, false)
			if err != nil {
				return mapTransitionError(err)
			}
			if a, err = lifecycle.ProposeAuthorization(t, a); err != nil {
				return mapTransitionError(err)
			}
			printJSON(envelope{SchemaVersion: 1, Command: "run", Revision: t.Revision, Data: map[string]interface{}{"proposal": a, "recorded": false}})
			return exitOK
		}
		rev, err := revisionFlag(fs)
		if err != nil {
			return exitBadInput
		}
		return finish(lifecycle.Authorize(*root, a, *by, *fingerprint, rev, sc))
	case "revoke", "stop":
		by := fs.String("by", "", "who decides (required)")
		reason := fs.String("reason", "", "why (required)")
		end := false
		if action == "stop" {
			fs.BoolVar(&end, "end", false, "end the run for good (not by its agent)")
		}
		args, rev, err := parseFlags(fs, argv)
		if err != nil {
			return exitBadInput
		}
		if action == "stop" && len(args) == 0 {
			return finish(lifecycle.StopRun(*root, *by, *reason, end, rev, sc))
		}
		if action == "revoke" && len(args) == 1 {
			return finish(lifecycle.Revoke(*root, args[0], *by, *reason, rev, sc))
		}
	case "start":
		agent := fs.String("agent", "", "who works (required)")
		mode := fs.String("mode", "", "run mode (required)")
		dev := fs.String("authorization", "", "development authorization (required)")
		proc := fs.String("process-authorization", "", "process authorization (ADAPTIVE_AUTOPILOT)")
		fs.Var(&milestones, "milestone", "narrow the scope (repeatable; default: all those authorized)")
		args, rev, err := parseFlags(fs, argv)
		if err != nil {
			return exitBadInput
		}
		if len(args) == 0 {
			return finish(lifecycle.StartRun(*root, domain.Run{Agent: *agent, Mode: *mode, Milestones: milestones, Development: *dev, Process: *proc}, rev, sc))
		}
	case "resume":
		agent := fs.String("agent", "", "the agent of the run (required)")
		args, rev, err := parseFlags(fs, argv)
		if err != nil {
			return exitBadInput
		}
		if len(args) == 0 {
			return finish(lifecycle.ResumeRun(*root, *agent, rev, sc))
		}
	}
	return usage()
}

func criterion(s string) (domain.Criterion, error) {
	for _, op := range []string{"<=", ">="} {
		if metric, value, ok := strings.Cut(s, op); ok && strings.TrimSpace(metric) != "" {
			if v, err := strconv.ParseFloat(strings.TrimSpace(value), 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
				return domain.Criterion{Metric: strings.TrimSpace(metric), Op: op, Value: &v}, nil
			}
		}
	}
	return domain.Criterion{}, fmt.Errorf("criterion %q must be METRIC<=VALUE or METRIC>=VALUE", s)
}
