package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"axiom/internal/domain"
	"axiom/internal/lifecycle"
)

// Exit codes from docs/CLI-CONTRACTS.md (stable, machine-readable).
const (
	exitOK         = 0
	exitError      = 1
	exitBadInput   = 2
	exitState      = 3
	exitGit        = 4
	exitReviewGate = 5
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
		fmt.Fprintln(os.Stderr, "commands: validate status ready brief claim block unblock release reopen")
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
	case "claim":
		return cmdClaim(rest)
	case "block":
		return cmdBlock(rest)
	case "unblock":
		return cmdUnblock(rest)
	case "release":
		return cmdRelease(rest)
	case "reopen":
		return cmdReopen(rest)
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

// parsePositional extracts positional args from an argv that mixes flags and
// positionals (e.g. `claim AXI-007 --owner x`): Go's flag package stops at the
// first non-flag argument, so we loop to recover the rest.
func parsePositional(fs *flag.FlagSet, argv []string) ([]string, error) {
	var positional []string
	for len(argv) > 0 {
		if err := fs.Parse(argv); err != nil {
			return nil, err
		}
		args := fs.Args()
		if len(args) == 0 {
			break
		}
		positional = append(positional, args[0])
		argv = args[1:]
	}
	return positional, nil
}

// parseFlags parses intermixed flags and positionals, returning the positional
// args and the optional --expect-revision value (nil when absent).
func parseFlags(fs *flag.FlagSet, argv []string) ([]string, *int, error) {
	fs.String("expect-revision", "", "compare-and-set guard for writes")
	positional, err := parsePositional(fs, argv)
	if err != nil {
		return nil, nil, err
	}
	raw := fs.Lookup("expect-revision")
	if raw.Value.String() == "" {
		// every write is compare-and-set (D010): concurrent or resumed agents must not lose updates
		fmt.Fprintln(os.Stderr, "ERROR: writes require --expect-revision (current revision: `axiom status`)")
		return nil, nil, errors.New("missing --expect-revision")
	}
	n, err := strconv.Atoi(raw.Value.String())
	if err != nil {
		return nil, nil, fmt.Errorf("invalid --expect-revision %q", raw.Value.String())
	}
	return positional, &n, nil
}

// mapTransitionError maps lifecycle errors to stable exit codes:
// bad input → 2, state not allowed (illegal transition / not ready / CAS) → 3, git/repo → 4.
func mapTransitionError(err error) int {
	if err == nil {
		return exitOK
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "unknown task"):
		fmt.Fprintln(os.Stderr, "ERROR:", msg)
		return exitBadInput
	case strings.Contains(msg, "does not match current branch"),
		strings.Contains(msg, "cannot resolve HEAD"),
		strings.Contains(msg, "cannot resolve current branch"),
		strings.Contains(msg, "writers require the primary checkout"),
		strings.Contains(msg, "cannot resolve git directories"):
		fmt.Fprintln(os.Stderr, "ERROR:", msg)
		return exitGit
	case strings.Contains(msg, "revision is"), // CAS mismatch from store.Write
		strings.Contains(msg, "another writer holds the lock"),
		strings.Contains(msg, "claim does not match the live claim"),
		strings.Contains(msg, "expected TODO"),
		strings.Contains(msg, "expected IN_PROGRESS"),
		strings.Contains(msg, "expected BLOCKED"),
		strings.Contains(msg, "expected DONE"),
		strings.Contains(msg, "is not ready"),
		strings.Contains(msg, "only IN_PROGRESS or REVIEW can be blocked"),
		strings.Contains(msg, "block, release or reopen dependents first"):
		fmt.Fprintln(os.Stderr, "ERROR:", msg)
		return exitState
	default:
		fmt.Fprintln(os.Stderr, "ERROR:", msg)
		return exitError
	}
}

func cmdClaim(argv []string) int {
	fs := flag.NewFlagSet("claim", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	owner := fs.String("owner", "", "claim owner (required)")
	branch := fs.String("branch", "", "recorded branch (must match current branch)")
	worktree := fs.String("worktree", "", "separate worktree path (only when really used)")
	positional, expectRevision, err := parseFlags(fs, argv)
	if err != nil {
		return exitBadInput
	}
	if *owner == "" {
		fmt.Fprintln(os.Stderr, "ERROR: --owner is required")
		return exitBadInput
	}
	if len(positional) != 1 {
		fmt.Fprintln(os.Stderr, "usage: axiom claim [--root DIR] <task-id> --owner NAME [--branch BRANCH] [--worktree PATH] --expect-revision N")
		return exitBadInput
	}
	t, err := lifecycle.Claim(*root, positional[0], *owner, *branch, *worktree, expectRevision)
	if err != nil {
		return mapTransitionError(err)
	}
	printJSON(envelope{SchemaVersion: 1, Command: "claim", Revision: t.Revision, Data: map[string]interface{}{"id": positional[0], "status": t.TaskByID()[positional[0]].Status}})
	return exitOK
}

func cmdBlock(argv []string) int {
	fs := flag.NewFlagSet("block", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	reason := fs.String("reason", "", "blocker reason (required)")
	unblock := fs.String("unblock", "", "unblock condition (required)")
	owner := fs.String("owner", "", "blocker owner")
	continueWith := fs.String("continue-with", "", "independent work that can proceed")
	claim := fs.String("claim", "", "live claim_id of the task (required)")
	positional, expectRevision, err := parseFlags(fs, argv)
	if err != nil {
		return exitBadInput
	}
	if *reason == "" || *unblock == "" || *claim == "" {
		fmt.Fprintln(os.Stderr, "ERROR: --reason, --unblock and --claim are required")
		return exitBadInput
	}
	if len(positional) != 1 {
		fmt.Fprintln(os.Stderr, "usage: axiom block [--root DIR] <task-id> --claim ID --reason R --unblock U [--owner O] [--continue-with C] --expect-revision N")
		return exitBadInput
	}
	t, err := lifecycle.Block(*root, positional[0], *claim, *reason, *owner, *unblock, *continueWith, expectRevision)
	if err != nil {
		return mapTransitionError(err)
	}
	printJSON(envelope{SchemaVersion: 1, Command: "block", Revision: t.Revision, Data: map[string]interface{}{"id": positional[0], "status": t.TaskByID()[positional[0]].Status}})
	return exitOK
}

func cmdUnblock(argv []string) int {
	fs := flag.NewFlagSet("unblock", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	reason := fs.String("reason", "", "reason (required)")
	positional, expectRevision, err := parseFlags(fs, argv)
	if err != nil {
		return exitBadInput
	}
	if *reason == "" {
		fmt.Fprintln(os.Stderr, "ERROR: --reason is required")
		return exitBadInput
	}
	if len(positional) != 1 {
		fmt.Fprintln(os.Stderr, "usage: axiom unblock [--root DIR] <task-id> --reason R --expect-revision N")
		return exitBadInput
	}
	t, err := lifecycle.Unblock(*root, positional[0], *reason, expectRevision)
	if err != nil {
		return mapTransitionError(err)
	}
	printJSON(envelope{SchemaVersion: 1, Command: "unblock", Revision: t.Revision, Data: map[string]interface{}{"id": positional[0], "status": t.TaskByID()[positional[0]].Status}})
	return exitOK
}

func cmdRelease(argv []string) int {
	fs := flag.NewFlagSet("release", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	reason := fs.String("reason", "", "reason (required)")
	claim := fs.String("claim", "", "live claim_id of the task (required)")
	positional, expectRevision, err := parseFlags(fs, argv)
	if err != nil {
		return exitBadInput
	}
	if *reason == "" || *claim == "" {
		fmt.Fprintln(os.Stderr, "ERROR: --reason and --claim are required")
		return exitBadInput
	}
	if len(positional) != 1 {
		fmt.Fprintln(os.Stderr, "usage: axiom release [--root DIR] <task-id> --claim ID --reason R --expect-revision N")
		return exitBadInput
	}
	t, err := lifecycle.Release(*root, positional[0], *claim, *reason, expectRevision)
	if err != nil {
		return mapTransitionError(err)
	}
	printJSON(envelope{SchemaVersion: 1, Command: "release", Revision: t.Revision, Data: map[string]interface{}{"id": positional[0], "status": t.TaskByID()[positional[0]].Status}})
	return exitOK
}

func cmdReopen(argv []string) int {
	fs := flag.NewFlagSet("reopen", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	reason := fs.String("reason", "", "reason (required)")
	positional, expectRevision, err := parseFlags(fs, argv)
	if err != nil {
		return exitBadInput
	}
	if *reason == "" {
		fmt.Fprintln(os.Stderr, "ERROR: --reason is required")
		return exitBadInput
	}
	if len(positional) != 1 {
		fmt.Fprintln(os.Stderr, "usage: axiom reopen [--root DIR] <task-id> --reason R --expect-revision N")
		return exitBadInput
	}
	t, err := lifecycle.Reopen(*root, positional[0], *reason, expectRevision)
	if err != nil {
		return mapTransitionError(err)
	}
	printJSON(envelope{SchemaVersion: 1, Command: "reopen", Revision: t.Revision, Data: map[string]interface{}{"id": positional[0], "status": t.TaskByID()[positional[0]].Status}})
	return exitOK
}
