package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"axiom/internal/domain"
	"axiom/internal/skills"
)

func cmdSkills(argv []string) int {
	if len(argv) > 0 {
		switch argv[0] {
		case "validate":
			return cmdSkillsValidate(argv[1:])
		}
	}
	fmt.Fprintln(os.Stderr, "usage: axiom skills validate [--root DIR]")
	return exitBadInput
}

// loadSkills parses only --root (plus the caller's flags) and loads the skills.
func loadSkills(fs *flag.FlagSet, argv []string) (string, *skills.Set, domain.Errors, int) {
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
	set, errs, err := skills.Load(rootAbs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return "", nil, nil, exitError
	}
	return rootAbs, set, errs, exitOK
}

// cmdSkillsValidate prints the report even when it finds errors (exit 1).
func cmdSkillsValidate(argv []string) int {
	_, set, errs, code := loadSkills(flag.NewFlagSet("skills validate", flag.ContinueOnError), argv)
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
