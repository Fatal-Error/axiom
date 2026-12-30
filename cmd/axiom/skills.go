package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"axiom/internal/domain"
	"axiom/internal/project"
	"axiom/internal/skills"
	"axiom/internal/store"
)

func cmdSkills(argv []string) int {
	if microMode && (len(argv) == 0 || argv[0] != "resolve") {
		fmt.Fprintln(os.Stderr, "ERROR: only `skills resolve` takes --micro")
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
		}
	}
	fmt.Fprintln(os.Stderr, "usage: axiom skills validate|compile|resolve [--root DIR]")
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
	role := fs.String("role", "", "implement or review (required)")
	stack := fs.String("stack", "", "stack of the task (default: the project's only stack)")
	required := fs.Bool("require-specialization", false, "refuse the generic fallback")
	markdown := fs.Bool("markdown", false, "print the skill itself instead of JSON")
	var capabilities listFlag
	fs.Var(&capabilities, "capability", "capability the agent has, besides programs on PATH (repeatable)")
	root, set, errs, code := loadSkills(fs, argv, false)
	if code != exitOK {
		return code
	}
	if *taskID == "" || *role != "implement" && *role != "review" {
		fmt.Fprintln(os.Stderr, "ERROR: --task and --role implement|review are required")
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
	q := skills.Request{Role: *role, Stack: strings.ToLower(*stack), StackSource: "--stack", Required: *required, Capabilities: capabilities}
	if task.ExecutionMode != nil {
		q.Level = *task.ExecutionMode
	}
	if q.Stack == "" {
		if q.Stack, q.StackSource, err = skills.ProjectStack(root); err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			return exitError
		}
	}
	var sel *skills.Selection
	if len(errs) == 0 {
		sel, errs = set.Select(root, q)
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
