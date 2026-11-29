package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"axiom/internal/domain"
)

// Exit codes from docs/CLI-CONTRACTS.md (stable, machine-readable).
const (
	exitOK       = 0
	exitError    = 1
	exitBadInput = 2
)

type envelope struct {
	SchemaVersion int         `json:"schema_version"`
	Command       string      `json:"command"`
	Revision      int         `json:"revision"`
	Data          interface{} `json:"data"`
}

func printJSON(v interface{}) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(argv []string) int {
	if len(argv) == 0 {
		fmt.Fprintln(os.Stderr, "usage: axiom <command> [flags]")
		fmt.Fprintln(os.Stderr, "commands: validate status ready brief")
		return exitBadInput
	}
	cmd, rest := argv[0], argv[1:]

	switch cmd {
	case "validate":
		return cmdValidate(rest)
	case "status":
		return cmdStatus(rest)
	case "ready":
		return cmdReady(rest)
	case "brief":
		return cmdBrief(rest)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		return exitBadInput
	}
}

func cmdValidate(argv []string) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	if err := fs.Parse(argv); err != nil {
		return exitBadInput
	}
	rootAbs, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitError
	}
	t, err := domain.Load(filepath.Join(rootAbs, "tasks.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitError
	}
	errs := domain.Validate(t, rootAbs)
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "ERROR [%s] %s\n", e.Code, e.Message)
		}
		return exitError
	}
	printJSON(envelope{SchemaVersion: 1, Command: "validate", Revision: t.Revision, Data: map[string]interface{}{"valid": true, "errors": []domain.Error{}}})
	return exitOK
}

func loadRoot(fs *flag.FlagSet, argv []string) (*domain.Tracker, string, int) {
	root := fs.String("root", ".", "repository root containing tasks.json")
	if err := fs.Parse(argv); err != nil {
		return nil, "", exitBadInput
	}
	rootAbs, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return nil, "", exitError
	}
	t, err := domain.Load(filepath.Join(rootAbs, "tasks.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return nil, "", exitError
	}
	return t, rootAbs, 0
}

func cmdStatus(argv []string) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	t, _, code := loadRoot(fs, argv)
	if code != 0 {
		return code
	}
	printJSON(envelope{SchemaVersion: 1, Command: "status", Revision: t.Revision, Data: domain.Status(t)})
	return exitOK
}

func cmdReady(argv []string) int {
	fs := flag.NewFlagSet("ready", flag.ContinueOnError)
	t, _, code := loadRoot(fs, argv)
	if code != 0 {
		return code
	}
	printJSON(envelope{SchemaVersion: 1, Command: "ready", Revision: t.Revision, Data: map[string]interface{}{"items": domain.Ready(t)}})
	return exitOK
}

func cmdBrief(argv []string) int {
	fs := flag.NewFlagSet("brief", flag.ContinueOnError)
	t, rootAbs, code := loadRoot(fs, argv)
	if code != 0 {
		return code
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: axiom brief [--root DIR] <task-id|review-block>")
		return exitBadInput
	}
	data, err := domain.Brief(t, rootAbs, fs.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		if errors.Is(err, domain.ErrUnknownKey) {
			return exitBadInput
		}
		return exitError
	}
	printJSON(envelope{SchemaVersion: 1, Command: "brief", Revision: t.Revision, Data: data})
	return exitOK
}
