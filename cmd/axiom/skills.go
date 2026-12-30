package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"axiom/internal/domain"
	"axiom/internal/lifecycle"
	"axiom/internal/project"
	"axiom/internal/skills"
	"axiom/internal/store"
)

func cmdSkills(argv []string) int {
	if microMode && (len(argv) == 0 || argv[0] != "resolve" && argv[0] != "lock") {
		fmt.Fprintln(os.Stderr, "ERROR: only `skills resolve` and `skills lock` take --micro")
		return exitBadInput
	}
	if len(argv) > 0 {
		switch argv[0] {
		case "validate":
			return cmdSkillsValidate(argv[1:])
		case "compile":
			return cmdSkillsCompile(argv[1:])
		case "resolve":
			return cmdSkillsResolve(argv[1:])
		case "lock":
			return cmdSkillsLock(argv[1:])
		}
	}
	fmt.Fprintln(os.Stderr, "usage: axiom skills validate|compile|resolve|lock [--root DIR]")
	return exitBadInput
}

// loadSkills parses only --root (plus the caller's flags) and loads the skills.
// top: without --root use the repository root, also from a subdirectory; commands
// that read a tracker take the directory as given, like every tracker command.
func loadSkills(fs *flag.FlagSet, argv []string, top bool) (string, *skills.Set, domain.Errors, int) {
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(argv); err != nil {
		return "", nil, nil, exitBadInput
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "ERROR: unexpected argument %q\n", fs.Arg(0))
		return "", nil, nil, exitBadInput
	}
	rootAbs, err := filepath.Abs(*root)
	if err == nil {
		var info os.FileInfo
		if info, err = os.Stat(rootAbs); err == nil && !info.IsDir() {
			err = fmt.Errorf("%s is not a directory", rootAbs)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return "", nil, nil, exitBadInput
	}
	fs.Visit(func(f *flag.Flag) { top = top && f.Name != "root" })
	if top {
		if dir, err := store.GitOut(rootAbs, "rev-parse", "--show-toplevel"); err == nil && dir != "" {
			rootAbs = filepath.FromSlash(dir)
		}
	}
	set, errs, err := skills.Load(rootAbs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return "", nil, nil, exitError
	}
	return rootAbs, set, errs, exitOK
}

// cmdSkillsValidate prints the report even when it finds errors (exit 1).
func cmdSkillsValidate(argv []string) int {
	_, set, errs, code := loadSkills(flag.NewFlagSet("skills validate", flag.ContinueOnError), argv, true)
	if code != exitOK {
		return code
	}
	infos, verrs := set.Validate()
	errs = append(append(domain.Errors{}, errs...), verrs...)
	for _, x := range errs {
		fmt.Fprintf(os.Stderr, "ERROR [%s] %s\n", x.Code, x.Message)
	}
	printJSON(envelope{SchemaVersion: 1, Command: "skills validate", Data: map[string]interface{}{"valid": len(errs) == 0, "skills": infos, "errors": errs}})
	if len(errs) > 0 {
		return exitError
	}
	return exitOK
}

// cmdSkillsCompile plans by default; --apply writes.
func cmdSkillsCompile(argv []string) int {
	fs := flag.NewFlagSet("skills compile", flag.ContinueOnError)
	apply := fs.Bool("apply", false, "write the compiled skills (default: plan only)")
	adapters := fs.String("adapters", "", "comma-separated adapters that need their own copy (claude), or none")
	root, _, _, code := loadSkills(fs, argv, true)
	if code != exitOK {
		return code
	}
	var selected []string
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "adapters" {
			selected = []string{}
			for _, a := range strings.Split(*adapters, ",") {
				if a = strings.TrimSpace(a); a != "" && a != "none" {
					selected = append(selected, a)
				}
			}
		}
	})
	c, err := skills.PlanCompile(root, selected)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitBadInput
	}
	data := map[string]interface{}{"plan": c, "applied": false}
	for _, x := range c.Conflicts {
		fmt.Fprintln(os.Stderr, "ERROR: conflict:", x)
	}
	if len(c.Conflicts) > 0 {
		printJSON(envelope{SchemaVersion: 1, Command: "skills compile", Data: data})
		return exitState
	}
	if *apply {
		res, err := project.ApplyInit(c.InitPlan)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			return exitError
		}
		data["applied"], data["result"] = true, res
	}
	printJSON(envelope{SchemaVersion: 1, Command: "skills compile", Data: data})
	return exitOK
}

// cmdSkillsResolve answers which skill a step of a task uses, or why none can.
func cmdSkillsResolve(argv []string) int {
	fs := flag.NewFlagSet("skills resolve", flag.ContinueOnError)
	taskID := fs.String("task", "", "task id (required)")
	role := fs.String("role", "", "implement, review or, with a milestone gate, retrospective (required)")
	stack := fs.String("stack", "", "stack of the task (default: the project's only stack)")
	required := fs.Bool("require-specialization", false, "refuse the generic fallback")
	markdown := fs.Bool("markdown", false, "print the skill itself instead of JSON")
	var capabilities listFlag
	fs.Var(&capabilities, "capability", "capability the agent has, besides programs on PATH (repeatable)")
	root, set, errs, code := loadSkills(fs, argv, false)
	if code != exitOK {
		return code
	}
	retro := *role == "retrospective" && !microMode
	if *taskID == "" || *role != "implement" && *role != "review" && !retro {
		fmt.Fprintln(os.Stderr, "ERROR: --task and --role implement|review|retrospective (Macro) are required")
		return exitBadInput
	}
	t, err := domain.LoadIn(root, microMode)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitError
	}
	task := t.TaskByID()[*taskID]
	if task == nil {
		fmt.Fprintf(os.Stderr, "ERROR: unknown task %s\n", *taskID)
		return exitBadInput
	}
	if retro && t.ExecutionPolicy.Gates[task.Milestone] != task.ID {
		fmt.Fprintf(os.Stderr, "ERROR: a retrospective belongs to a milestone: %s is not a gate\n", task.ID)
		return exitBadInput
	}
	q := skills.TaskRequest(t, task, *role)
	q.Required = q.Required && !retro // the plan demands it for the work, not for the retrospective
	lock := t.ExecutionPolicy.Skills
	if own := strings.ToLower(*stack); own != "" {
		if lock != nil && own != q.Stack {
			fmt.Fprintf(os.Stderr, "ERROR: --stack %s contradicts the skill lock (%q)\n", own, q.Stack)
			return exitBadInput
		}
		q.Stack, q.StackSource = own, "--stack"
	} else if lock == nil {
		if q.Stack, q.StackSource, err = skills.ProjectStack(root); err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			return exitError
		}
	}
	q.Required, q.Capabilities = q.Required || *required, capabilities
	var sel *skills.Selection
	if len(errs) == 0 {
		sel, errs = set.Select(root, q)
	}
	if len(errs) == 0 && lock != nil && task.Status != "DONE" {
		_, errs = skills.LockedSkills(root, t, task)
	}
	for _, x := range errs {
		fmt.Fprintf(os.Stderr, "ERROR [%s] %s\n", x.Code, x.Message)
	}
	if len(errs) > 0 {
		printJSON(envelope{SchemaVersion: 1, Command: "skills resolve", Revision: t.Revision, Data: map[string]interface{}{"task": *taskID, "role": *role, "resolved": false, "errors": errs}})
		return exitReviewGate
	}
	if *markdown {
		_, _ = os.Stdout.Write(skills.Render(sel.Resolved))
		return exitOK
	}
	printJSON(envelope{SchemaVersion: 1, Command: "skills resolve", Revision: t.Revision, Data: map[string]interface{}{"task": *taskID, "role": *role, "resolved": true, "skill": sel}})
	return exitOK
}

// cmdSkillsLock shows the lock for the current skills; --apply records it. In
// Macro the fingerprint printed here is what the owner approves.
func cmdSkillsLock(argv []string) int {
	fs := flag.NewFlagSet("skills lock", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	apply := fs.Bool("apply", false, "record the lock (default: show it)")
	stack := fs.String("stack", "", "stack of the plan (default: the locked one, else the project's only stack); none for no stack")
	by := fs.String("by", "", "Macro: who approved the lock")
	fingerprint := fs.String("fingerprint", "", "Macro: 12+ characters of the fingerprint the owner approved")
	var settings listFlag
	fs.Var(&settings, "task", "ID=[STACK][,required]: settings of one task; ID= removes them (repeatable)")
	expect := fs.String("expect-revision", "", "compare-and-set guard, required with --apply")
	if err := fs.Parse(argv); err != nil || fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: axiom [--micro] skills lock [--root DIR] [--stack S] [--task ID=[STACK][,required]]... [--apply --expect-revision N [--by OWNER --fingerprint PREFIX]]")
		return exitBadInput
	}
	q := lifecycle.LockRequest{By: *by, Fingerprint: *fingerprint, Tasks: map[string]*domain.SkillTask{}}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "stack" {
			own := strings.ToLower(*stack)
			if own == "none" {
				own = ""
			}
			q.Stack = &own
		}
	})
	for _, x := range settings {
		id, value, ok := strings.Cut(x, "=")
		name, flagText, more := strings.Cut(value, ",")
		if !ok || id == "" || more && flagText != "required" {
			fmt.Fprintf(os.Stderr, "ERROR: --task %q: use ID=[STACK][,required]\n", x)
			return exitBadInput
		}
		q.Tasks[id] = nil
		if value != "" {
			q.Tasks[id] = &domain.SkillTask{Stack: strings.ToLower(name), Required: more}
		}
	}
	rootAbs, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitError
	}
	t, err := domain.LoadIn(rootAbs, microMode)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitError
	}
	if *apply {
		n, err := strconv.Atoi(*expect)
		if err != nil || !microMode && (*by == "" || *fingerprint == "") || microMode && (*by != "" || *fingerprint != "") {
			fmt.Fprintln(os.Stderr, "ERROR: --apply needs --expect-revision and, in Macro only, --by and --fingerprint")
			return exitBadInput
		}
		if t, err = lifecycle.LockSkills(rootAbs, q, &n, scope("skills lock", argv)); err != nil {
			return mapTransitionError(err)
		}
		printJSON(envelope{SchemaVersion: 1, Command: "skills lock", Revision: t.Revision, Data: map[string]interface{}{"applied": true,
			"lock": t.ExecutionPolicy.Skills, "fingerprint": t.ExecutionPolicy.Skills.Fingerprint(), "needs_approval": microMode, "reclaim": skills.NeedsReclaim(rootAbs, t)}})
		return exitOK
	}
	next, errs := skills.PlanLock(rootAbs, t, q.Stack, q.Tasks)
	for _, x := range errs {
		fmt.Fprintf(os.Stderr, "ERROR [%s] %s\n", x.Code, x.Message)
	}
	if len(errs) > 0 {
		printJSON(envelope{SchemaVersion: 1, Command: "skills lock", Revision: t.Revision, Data: map[string]interface{}{"applied": false, "errors": errs}})
		return exitReviewGate
	}
	current := t.ExecutionPolicy.Skills
	printJSON(envelope{SchemaVersion: 1, Command: "skills lock", Revision: t.Revision, Data: map[string]interface{}{"applied": false,
		"lock": next, "fingerprint": next.Fingerprint(), "current": current != nil && current.Fingerprint() == next.Fingerprint()}})
	return exitOK
}
