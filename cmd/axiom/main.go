package main

import (
	"encoding/json"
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
	exitState    = 3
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
		fmt.Fprintln(os.Stderr, "commands: validate")
		return exitBadInput
	}
	cmd, rest := argv[0], argv[1:]

	switch cmd {
	case "validate":
		return cmdValidate(rest)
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
	errList := []domain.Error{}
	for _, e := range errs {
		errList = append(errList, e)
	}
	data := map[string]interface{}{
		"valid":  len(errs) == 0,
		"errors": errList,
	}
	printJSON(envelope{SchemaVersion: 1, Command: "validate", Revision: t.Revision, Data: data})
	if len(errs) > 0 {
		return exitError
	}
	return exitOK
}
