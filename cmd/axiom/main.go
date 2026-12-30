package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"axiom/internal/doctor"
	"axiom/internal/domain"
	"axiom/internal/importer"
	"axiom/internal/lifecycle"
	"axiom/internal/process"
	"axiom/internal/project"
	"axiom/internal/skills"
	"axiom/internal/store"
	"axiom/internal/verify"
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

// version is set at build time by scripts/dist.py (-ldflags -X main.version=...).
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

// microMode: --micro before the command acts on the single Micro work in
// .axiom/ instead of the Macro backlog (set per run).
var microMode bool

// microCommands accept --micro; new and approve require it.
var microCommands = map[string]bool{"validate": true, "status": true, "ready": true, "brief": true, "claim": true,
	"submit": true, "review": true, "done": true, "block": true, "unblock": true, "release": true, "reopen": true,
	"new": true, "approve": true, "skills": true}

// scope is the state a transition writes: Macro, or Micro with the command
// recorded in .axiom/events.jsonl.
func scope(cmd string, argv []string) store.Scope {
	return store.Scope{Micro: microMode, Command: cmd, Message: strings.Join(argv, " ")}
}

func run(argv []string) int {
	microMode = len(argv) > 0 && argv[0] == "--micro"
	if microMode {
		argv = argv[1:]
	}
	if len(argv) == 0 {
		fmt.Fprintln(os.Stderr, "usage: axiom [--micro] <command> [flags]")
		fmt.Fprintln(os.Stderr, "commands: version validate status ready brief detect init import verify doctor handoff skills measure retrospective run claim submit review done block unblock release reopen; with --micro also new approve")
		return exitBadInput
	}
	cmd, rest := argv[0], argv[1:]
	if microMode && !microCommands[cmd] {
		fmt.Fprintf(os.Stderr, "ERROR: %s does not take --micro\n", cmd)
		return exitBadInput
	}
	if !microMode && (cmd == "new" || cmd == "approve") {
		fmt.Fprintf(os.Stderr, "ERROR: %s requires --micro (axiom --micro %s)\n", cmd, cmd)
		return exitBadInput
	}

	switch cmd {
	case "validate":
		return cmdValidate(rest)
	case "status":
		return cmdStatus(rest)
	case "ready":
		return cmdReady(rest)
	case "brief":
		return cmdBrief(rest)
	case "detect":
		return cmdDetect(rest)
	case "init":
		return cmdInit(rest)
	case "import":
		return cmdImport(rest)
	case "verify":
		return cmdVerify(rest)
	case "skills":
		return cmdSkills(rest)
	case "measure":
		return cmdMeasure(rest)
	case "retrospective":
		return cmdRetrospective(rest)
	case "run":
		return cmdRun(rest)
	case "doctor":
		return cmdDoctor(rest)
	case "handoff":
		return cmdHandoff(rest)
	case "claim":
		return cmdClaim(rest)
	case "submit":
		return cmdSubmit(rest)
	case "review":
		return cmdReview(rest)
	case "done":
		return cmdDone(rest)
	case "block":
		return cmdBlock(rest)
	case "unblock":
		return cmdUnblock(rest)
	case "release":
		return cmdRelease(rest)
	case "reopen":
		return cmdReopen(rest)
	case "new":
		return cmdMicroNew(rest)
	case "approve":
		return cmdMicroApprove(rest)
	case "version":
		if len(rest) != 0 {
			fmt.Fprintln(os.Stderr, "usage: axiom version")
			return exitBadInput
		}
		printJSON(envelope{SchemaVersion: 1, Command: "version", Data: map[string]string{
			"version": version, "go": runtime.Version(), "os": runtime.GOOS, "arch": runtime.GOARCH}})
		return exitOK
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
	t, err := domain.LoadIn(rootAbs, microMode)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitError
	}
	errs := append(store.Validate(rootAbs, t, microMode), skills.CheckLock(rootAbs, t)...)
	for _, e := range errs {
		fmt.Fprintf(os.Stderr, "ERROR [%s] %s\n", e.Code, e.Message)
	}
	data := map[string]interface{}{"valid": len(errs) == 0, "errors": errs}
	if len(errs) == 0 {
		data["errors"] = []domain.Error{}
	}
	if microMode {
		fp, err := domain.Fingerprint(t, rootAbs)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			return exitError
		}
		// the fingerprint the user approves, shown even while a changed plan refuses every write:
		// show it with the plan, then `axiom --micro approve --fingerprint`
		data["micro"] = map[string]interface{}{"state": domain.MicroState(t), "fingerprint": fp, "approved": len(t.AuthorizedMilestones) > 0 && store.Unapproved(rootAbs, t) == nil}
	} else if len(errs) > 0 {
		return exitError
	}
	if len(errs) > 0 {
		printJSON(envelope{SchemaVersion: 1, Command: "validate", Revision: t.Revision, Data: data})
		return exitError
	}
	printJSON(envelope{SchemaVersion: 1, Command: "validate", Revision: t.Revision, Data: data})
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
	t, err := domain.LoadIn(rootAbs, microMode)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return nil, "", exitError
	}
	if microMode {
		draftIfUnapproved(rootAbs, t)
	}
	return t, rootAbs, 0
}

// draftIfUnapproved: an approval that is worth nothing reads as a draft, so that
// no command offers its tasks.
func draftIfUnapproved(root string, t *domain.Tracker) {
	if e := store.Unapproved(root, t); e != nil {
		fmt.Fprintln(os.Stderr, "WARN: Micro:", e.Message)
		t.AuthorizedMilestones = []string{}
	}
}

func cmdStatus(argv []string) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	t, rootAbs, code := loadRoot(fs, argv)
	if code != 0 {
		return code
	}
	data := domain.Status(t)
	if microMode {
		data.Micro = &domain.MicroSummary{State: domain.MicroState(t), Revision: t.Revision}
	} else if _, err := os.Lstat(domain.TrackerPath(rootAbs, true)); err == nil {
		// recovery hint: a Micro work is in progress; a broken one never breaks Macro status
		data.Micro = &domain.MicroSummary{State: "unreadable .axiom/tasks.json (see `axiom --micro status`)"}
		if m, err := domain.LoadIn(rootAbs, true); err == nil {
			draftIfUnapproved(rootAbs, m)
			data.Micro = &domain.MicroSummary{State: domain.MicroState(m), Revision: m.Revision}
		}
	}
	printJSON(envelope{SchemaVersion: 1, Command: "status", Revision: t.Revision, Data: data})
	return exitOK
}

func cmdReady(argv []string) int {
	fs := flag.NewFlagSet("ready", flag.ContinueOnError)
	t, _, code := loadRoot(fs, argv)
	if code != 0 {
		return code
	}
	data := map[string]interface{}{"items": domain.Ready(t)}
	if due := domain.RetrospectivesDue(t); len(due) > 0 {
		data["retrospectives_due"] = due // before anything else
	}
	if m := domain.GatesReopened(t); len(m) > 0 {
		data["gates_reopened"] = m
	}
	if due := domain.DecisionsDue(t); len(due) > 0 {
		data["decisions_due"] = due
	}
	if r := domain.SummarizeRun(t, time.Now()); r != nil {
		data["run"] = r
	}
	printJSON(envelope{SchemaVersion: 1, Command: "ready", Revision: t.Revision, Data: data})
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
	if task := t.TaskByID()[fs.Arg(0)]; task != nil && t.ExecutionPolicy.Skills != nil {
		if data.Skills = task.Skills; data.Skills == nil && task.Status != "DONE" {
			data.Skills, data.SkillErrors = skills.LockedSkills(rootAbs, t, task)
		}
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
	n, err := revisionFlag(fs)
	if err != nil {
		return nil, nil, err
	}
	return positional, n, nil
}

// revisionFlag reads the parsed --expect-revision.
func revisionFlag(fs *flag.FlagSet) (*int, error) {
	raw := fs.Lookup("expect-revision")
	if raw.Value.String() == "" {
		// every write is compare-and-set (D010): concurrent or resumed agents must not lose updates
		fmt.Fprintln(os.Stderr, "ERROR: writes require --expect-revision (current revision: `axiom status`)")
		return nil, errors.New("missing --expect-revision")
	}
	n, err := strconv.Atoi(raw.Value.String())
	if err != nil {
		return nil, fmt.Errorf("invalid --expect-revision %q", raw.Value.String())
	}
	return &n, nil
}

// mapTransitionError maps lifecycle errors to stable exit codes:
// bad input → 2, state not allowed (illegal transition / not ready / CAS) → 3, git/repo → 4.
func mapTransitionError(err error) int {
	if err == nil {
		return exitOK
	}
	msg := err.Error()
	var f *lifecycle.Failure
	if errors.As(err, &f) {
		fmt.Fprintln(os.Stderr, "ERROR:", msg)
		return map[lifecycle.Kind]int{lifecycle.KindInput: exitBadInput, lifecycle.KindState: exitState,
			lifecycle.KindGit: exitGit, lifecycle.KindGate: exitReviewGate}[f.Kind]
	}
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
		strings.Contains(msg, "expected REVIEW"),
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
	worktree := fs.String("worktree", "", "not supported: claims are recorded from the primary checkout")
	var capabilities listFlag
	fs.Var(&capabilities, "capability", "under a skill lock: capability the agent has, besides programs on PATH (repeatable)")
	positional, expectRevision, err := parseFlags(fs, argv)
	if err != nil {
		return exitBadInput
	}
	if *owner == "" {
		fmt.Fprintln(os.Stderr, "ERROR: --owner is required")
		return exitBadInput
	}
	if len(positional) != 1 {
		fmt.Fprintln(os.Stderr, "usage: axiom claim [--root DIR] <task-id> --owner NAME [--branch BRANCH] --expect-revision N")
		return exitBadInput
	}
	t, err := lifecycle.ClaimWith(*root, positional[0], *owner, *branch, *worktree, capabilities, expectRevision, scope("claim", argv))
	if err != nil {
		return mapTransitionError(err)
	}
	task := t.TaskByID()[positional[0]]
	// claim_id: the fence every later write of this claim must present (--claim)
	data := map[string]interface{}{"id": positional[0], "status": task.Status,
		"claim_id": task.ClaimID, "branch": task.Branch, "worktree": task.Worktree, "base_sha": task.BaseSHA}
	if task.Skills != nil {
		data["skills"] = task.Skills
	}
	printJSON(envelope{SchemaVersion: 1, Command: "claim", Revision: t.Revision, Data: data})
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
	t, err := lifecycle.Block(*root, positional[0], *claim, *reason, *owner, *unblock, *continueWith, expectRevision, scope("block", argv))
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
	t, err := lifecycle.Unblock(*root, positional[0], *reason, expectRevision, scope("unblock", argv))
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
	t, err := lifecycle.Release(*root, positional[0], *claim, *reason, expectRevision, scope("release", argv))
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
	t, err := lifecycle.Reopen(*root, positional[0], *reason, expectRevision, scope("reopen", argv))
	if err != nil {
		return mapTransitionError(err)
	}
	printJSON(envelope{SchemaVersion: 1, Command: "reopen", Revision: t.Revision, Data: map[string]interface{}{"id": positional[0], "status": t.TaskByID()[positional[0]].Status}})
	return exitOK
}

// evidenceFlag collects repeated --evidence AC_ID:ARTIFACT:RESULT[:TYPE] values;
// the artifact may itself contain ':' (split on the first and last one).
type evidenceFlag []lifecycle.EvidenceInput

func (e *evidenceFlag) String() string { return "" }

func (e *evidenceFlag) Set(v string) error {
	kind := "" // no result is also an evidence type, so the last field tells the two forms apart
	if k := strings.LastIndex(v, ":"); k > 0 && domain.ValidEvidenceType(v[k+1:]) {
		v, kind = v[:k], v[k+1:]
	}
	i, j := strings.Index(v, ":"), strings.LastIndex(v, ":")
	if i <= 0 || j <= i+1 || j == len(v)-1 {
		return fmt.Errorf("evidence must be AC_ID:ARTIFACT:PASS|FAIL|NOT_RUN[:TYPE], got %q", v)
	}
	*e = append(*e, lifecycle.EvidenceInput{AcceptanceID: v[:i], Artifact: v[i+1 : j], Result: v[j+1:], Type: kind})
	return nil
}

func printWrite(cmd string, t *domain.Tracker, ids []string, extra map[string]interface{}) {
	items := []map[string]string{}
	for _, id := range ids {
		items = append(items, map[string]string{"id": id, "status": t.TaskByID()[id].Status})
	}
	data := map[string]interface{}{"items": items}
	for k, v := range extra {
		data[k] = v
	}
	printJSON(envelope{SchemaVersion: 1, Command: cmd, Revision: t.Revision, Data: data})
}

func cmdSubmit(argv []string) int {
	fs := flag.NewFlagSet("submit", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	claim := fs.String("claim", "", "live claim_id of the task (required)")
	head := fs.String("head", "", "submitted commit (default HEAD; Micro: tip of the claimed branch)")
	var evidence evidenceFlag
	fs.Var(&evidence, "evidence", "AC_ID:ARTIFACT:PASS|FAIL|NOT_RUN[:TYPE], once per criterion")
	positional, expectRevision, err := parseFlags(fs, argv)
	if err != nil {
		return exitBadInput
	}
	if len(positional) != 1 || *claim == "" {
		fmt.Fprintln(os.Stderr, "usage: axiom submit [--root DIR] <task-id> --claim ID [--head SHA] --evidence AC:ARTIFACT:RESULT ... --expect-revision N")
		return exitBadInput
	}
	t, hit, err := lifecycle.Submit(*root, positional[0], *claim, *head, evidence, expectRevision, scope("submit", argv))
	if err != nil {
		return mapTransitionError(err)
	}
	printWrite("submit", t, positional, map[string]interface{}{"head_sha": *t.TaskByID()[positional[0]].HeadSHA, "reviews_cleared": hit})
	return exitOK
}

func cmdReview(argv []string) int {
	fs := flag.NewFlagSet("review", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	reviewer := fs.String("reviewer", "", "reviewer identity (required, not the owner)")
	result := fs.String("result", "", "APPROVED or CHANGES_REQUESTED (required)")
	summary := fs.String("summary", "", "review summary (required)")
	kind := fs.String("type", "", "block or deep (default from execution mode)")
	head := fs.String("head", "", "single-task reviews: reviewed commit, must equal the submitted head")
	file := fs.String("findings", "", "JSON file with the structured findings")
	positional, expectRevision, err := parseFlags(fs, argv)
	if err != nil {
		return exitBadInput
	}
	if len(positional) == 0 || *reviewer == "" || *result == "" || *summary == "" {
		fmt.Fprintln(os.Stderr, "usage: axiom review [--root DIR] <task-id>... --reviewer NAME --result APPROVED|CHANGES_REQUESTED --summary S [--type block|deep] [--head SHA] [--findings FILE] --expect-revision N")
		return exitBadInput
	}
	var findings []domain.Finding
	if *file != "" {
		raw, err := os.ReadFile(*file)
		if err == nil {
			err = process.ExactKeys(raw)
		}
		if err == nil {
			var list []struct {
				domain.Finding
				Blocking *bool `json:"blocking"` // must be stated, not assumed
			}
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			if err = dec.Decode(&list); err == nil {
				for _, f := range list {
					if f.Blocking == nil {
						err = fmt.Errorf("finding %s: blocking missing", f.ID)
						break
					}
					f.Finding.Blocking = *f.Blocking
					findings = append(findings, f.Finding)
				}
			}
			if err == nil {
				if _, end := dec.Token(); end != io.EOF {
					err = errors.New("trailing data after the list")
				}
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "ERROR: --findings:", err)
			return exitBadInput
		}
	}
	t, hit, err := lifecycle.ReviewFindings(*root, positional, *reviewer, *result, *summary, *kind, *head, findings, expectRevision, scope("review", argv))
	if err != nil {
		return mapTransitionError(err)
	}
	printWrite("review", t, positional, map[string]interface{}{"result": *result, "reviews_cleared": hit})
	return exitOK
}

func cmdDone(argv []string) int {
	fs := flag.NewFlagSet("done", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing tasks.json")
	integrated := fs.String("integrated", "HEAD", "integrated commit on the integration branch")
	summary := fs.String("summary", "", "FAST self-verification summary")
	positional, expectRevision, err := parseFlags(fs, argv)
	if err != nil {
		return exitBadInput
	}
	if len(positional) == 0 {
		fmt.Fprintln(os.Stderr, "usage: axiom done [--root DIR] <task-id>... [--integrated SHA] [--summary S] --expect-revision N")
		return exitBadInput
	}
	t, err := lifecycle.Done(*root, positional, *integrated, *summary, expectRevision, scope("done", argv))
	if err != nil {
		return mapTransitionError(err)
	}
	var extra map[string]interface{}
	if !microMode {
		if started := startRetrospectives(*root, t, positional); len(started) > 0 {
			extra = map[string]interface{}{"retrospectives": started}
		}
	}
	printWrite("done", t, positional, extra)
	return exitOK
}

// cmdDetect reports what init would find, read-only: no project file is opened
// and no project code runs. The proposed config leaves ambiguous fields empty.
func cmdDetect(argv []string) int {
	fs := flag.NewFlagSet("detect", flag.ContinueOnError)
	root := fs.String("root", ".", "directory inside the repository to inspect")
	name := fs.String("project", "", "project name for the proposed config (default: root directory name)")
	if err := fs.Parse(argv); err != nil || fs.NArg() != 0 {
		return exitBadInput
	}
	d, err := project.Detect(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitGit
	}
	if *name == "" {
		*name = filepath.Base(d.Root)
	}
	cfg, open := project.ProposeConfig(d, *name)
	printJSON(envelope{SchemaVersion: 1, Command: "detect", Data: map[string]interface{}{
		"discovery": d, "proposed_config": cfg, "open_fields": open}})
	return exitOK
}

type listFlag []string

func (l *listFlag) String() string { return strings.Join(*l, ",") }

func (l *listFlag) Set(v string) error { *l = append(*l, v); return nil }

// cmdVerify runs the approved verification profiles (--approve records the
// local consent to run the current definition of the selected profiles).
func cmdVerify(argv []string) int {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	root := fs.String("root", ".", "directory inside the repository")
	approve := fs.Bool("approve", false, "approve the current commands of the selected profiles; run nothing")
	var ids listFlag
	fs.Var(&ids, "profile", "profile id kind@path (repeatable; default: all)")
	if err := fs.Parse(argv); err != nil || fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: axiom verify [--root DIR] [--profile KIND@PATH]... [--approve]")
		return exitBadInput
	}
	top, err := store.GitOut(*root, "rev-parse", "--show-toplevel")
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitGit
	}
	profiles, err := verify.Load(top, ids)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitBadInput
	}
	if *approve {
		if err := verify.Approve(top, profiles); err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			if errors.Is(err, verify.ErrInput) {
				return exitBadInput
			}
			return exitError
		}
		approved := []verify.Profile{} // commandless profiles have nothing to approve
		for _, p := range profiles {
			if len(p.Commands) > 0 {
				approved = append(approved, p)
			}
		}
		printJSON(envelope{SchemaVersion: 1, Command: "verify", Data: map[string]interface{}{"approved": approved}})
		return exitOK
	}
	// Commands run in their own process group, out of reach of a terminal's
	// Ctrl-C: on SIGINT/SIGTERM the context kills their tree before we exit.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	rep, err := verify.Run(ctx, top, profiles)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		if errors.Is(err, verify.ErrInput) {
			return exitBadInput
		}
		return exitError
	}
	printJSON(envelope{SchemaVersion: 1, Command: "verify", Data: map[string]interface{}{"verify": rep}})
	for _, p := range rep.Profiles {
		fmt.Fprintf(os.Stderr, "%-8s %s %s\n", p.Status, p.ID, p.Reason)
		for _, r := range p.Results {
			fmt.Fprintf(os.Stderr, "  %-8s %s %s\n", r.Status, r.Name, r.Reason)
		}
	}
	return verify.ExitCode(rep)
}

// topLevel resolves --root to the repository top level (exit 4 outside Git).
func topLevel(root string) (string, int) {
	top, err := store.GitOut(root, "rev-parse", "--show-toplevel")
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return "", exitGit
	}
	return top, 0
}

// cmdDoctor diagnoses the project; it only reads. Exit 1 when a check fails.
func cmdDoctor(argv []string) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	root := fs.String("root", ".", "directory inside the repository")
	if err := fs.Parse(argv); err != nil || fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: axiom doctor [--root DIR]")
		return exitBadInput
	}
	top, code := topLevel(*root)
	if code != 0 {
		return code
	}
	rep := doctor.Run(top)
	printJSON(envelope{SchemaVersion: 1, Command: "doctor", Data: map[string]interface{}{"doctor": rep}})
	for _, c := range rep.Checks {
		if c.Level != doctor.OK {
			fmt.Fprintf(os.Stderr, "%s %s: %s\n", strings.ToUpper(c.Level), c.ID, c.Message)
		}
	}
	if rep.Failed() {
		return exitError
	}
	return exitOK
}

// cmdHandoff prints the resume point computed from the tracker and Git; it
// writes nothing (HANDOFF.md and the decisions stay human-owned).
func cmdHandoff(argv []string) int {
	fs := flag.NewFlagSet("handoff", flag.ContinueOnError)
	root := fs.String("root", ".", "directory inside the repository")
	markdown := fs.Bool("markdown", false, "print Markdown instead of the JSON envelope")
	if err := fs.Parse(argv); err != nil || fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: axiom handoff [--root DIR] [--markdown]")
		return exitBadInput
	}
	top, code := topLevel(*root)
	if code != 0 {
		return code
	}
	h, err := doctor.BuildHandoff(top)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitError
	}
	if *markdown {
		fmt.Print(h.Markdown())
		return exitOK
	}
	printJSON(envelope{SchemaVersion: 1, Command: "handoff", Revision: h.Revision, Data: map[string]interface{}{"handoff": h}})
	return exitOK
}

// cmdInit plans (--plan, writes nothing) or applies (--apply) the Axiom scaffold.
// Headless only: no prompts; ambiguities need explicit flags.
func cmdInit(argv []string) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	root := fs.String("root", ".", "directory inside the repository to initialize")
	plan := fs.Bool("plan", false, "show what would be written; write nothing")
	apply := fs.Bool("apply", false, "write the scaffold")
	name := fs.String("project", "", "project name (default: existing config, else root directory name)")
	branch := fs.String("integration-branch", "", "integration branch (required when ambiguous)")
	micro := fs.Bool("micro", false, "adopt for Micro mode only: no integration branch, no Macro backlog")
	adapters := fs.String("adapters", "", "comma-separated agent adapters to generate: claude, copilot, gemini (empty: none)")
	if err := fs.Parse(argv); err != nil || fs.NArg() != 0 || *plan == *apply {
		fmt.Fprintln(os.Stderr, "usage: axiom init [--root DIR] (--plan | --apply) [--project N] [--integration-branch B | --micro] [--adapters a,b]")
		return exitBadInput
	}
	opts := project.InitOptions{Project: *name, IntegrationBranch: *branch, Micro: *micro}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "adapters" {
			opts.AdaptersSet = true
		}
	})
	if *adapters != "" {
		opts.Adapters = strings.Split(*adapters, ",")
	}
	p, err := project.PlanInit(*root, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		if errors.Is(err, project.ErrInput) {
			return exitBadInput
		}
		if strings.Contains(err.Error(), "not a git repository") {
			return exitGit
		}
		return exitError
	}
	data := map[string]interface{}{"plan": p}
	if len(p.Conflicts) > 0 {
		printJSON(envelope{SchemaVersion: 1, Command: "init", Data: data})
		fmt.Fprintln(os.Stderr, "ERROR: conflicts, nothing written:", strings.Join(p.Conflicts, "; "))
		return exitState
	}
	if *apply {
		res, err := project.ApplyInit(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			return exitError
		}
		data["result"] = res
	}
	printJSON(envelope{SchemaVersion: 1, Command: "init", Data: data})
	return exitOK
}

// cmdImport: dry-run by default; --apply writes (plan: under CAS; memento-v2: only
// when tasks.json is absent). The report is printed even when the import is refused.
func cmdImport(argv []string) int {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root containing (plan) or receiving (memento-v2) tasks.json")
	format := fs.String("format", "", "plan | memento-v2")
	from := fs.String("from", "", "source file")
	apply := fs.Bool("apply", false, "write; without it nothing is written (dry-run)")
	branch := fs.String("integration-branch", "", "memento-v2: integration branch when the source has none")
	expect := fs.String("expect-revision", "", "plan --apply: compare-and-set guard")
	usage := "usage: axiom import [--root DIR] --format plan|memento-v2 --from FILE [--apply] [--expect-revision N] [--integration-branch B]"
	if err := fs.Parse(argv); err != nil || fs.NArg() != 0 || *from == "" {
		fmt.Fprintln(os.Stderr, usage)
		return exitBadInput
	}
	rootAbs, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitError
	}
	var rep *importer.Report
	var rev *int // checked whenever given, dry-run included (contract)
	if *expect != "" {
		n, convErr := strconv.Atoi(*expect)
		if convErr != nil {
			fmt.Fprintf(os.Stderr, "ERROR: invalid --expect-revision %q\n", *expect)
			return exitBadInput
		}
		rev = &n
	}
	switch *format {
	case importer.FormatPlan:
		if *branch != "" {
			fmt.Fprintln(os.Stderr, "ERROR: --integration-branch applies to --format memento-v2 only")
			return exitBadInput
		}
		if *apply && rev == nil {
			fmt.Fprintln(os.Stderr, "ERROR: plan --apply requires --expect-revision (current revision: `axiom status`)")
			return exitBadInput
		}
		rep, err = importer.ImportPlan(rootAbs, *from, *apply, rev)
	case importer.FormatMementoV2:
		if rev != nil {
			fmt.Fprintln(os.Stderr, "ERROR: --expect-revision does not apply: a migration only creates a missing tasks.json")
			return exitBadInput
		}
		rep, err = importer.ImportState(rootAbs, *from, *branch, *apply)
	default:
		fmt.Fprintln(os.Stderr, usage)
		return exitBadInput
	}
	if rep != nil {
		printJSON(envelope{SchemaVersion: 1, Command: "import", Revision: rep.Current, Data: map[string]interface{}{"import": rep}})
		for _, e := range rep.Errors {
			fmt.Fprintf(os.Stderr, "ERROR [%s] %s\n", e.Code, e.Message)
		}
	}
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, importer.ErrInput):
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitBadInput
	case errors.Is(err, importer.ErrConflict):
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return exitState
	}
	return mapTransitionError(err)
}

func cmdMicroNew(argv []string) int {
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	cancel := fs.String("cancel", "", "explicitly cancel the active Micro work (reason)")
	expect := fs.String("expect-revision", "", "compare-and-set guard (required once a Micro work exists)")
	if err := fs.Parse(argv); err != nil || fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: axiom --micro new [--root DIR] [--cancel REASON] [--expect-revision N]")
		return exitBadInput
	}
	var expectRevision *int
	if *expect != "" {
		n, err := strconv.Atoi(*expect)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: invalid --expect-revision %q\n", *expect)
			return exitBadInput
		}
		expectRevision = &n
	}
	rev, message, err := lifecycle.NewMicro(*root, *cancel, expectRevision)
	if err != nil {
		return mapTransitionError(err)
	}
	printJSON(envelope{SchemaVersion: 1, Command: "new", Revision: rev, Data: map[string]interface{}{"message": message}})
	return exitOK
}

func cmdMicroApprove(argv []string) int {
	fs := flag.NewFlagSet("approve", flag.ContinueOnError)
	root := fs.String("root", ".", "repository root")
	by := fs.String("by", "", "who approved the plan (required)")
	summary := fs.String("summary", "", "what was approved (required)")
	fingerprint := fs.String("fingerprint", "", "12+ characters of the fingerprint shown to the user by `axiom --micro validate` (required)")
	positional, expectRevision, err := parseFlags(fs, argv)
	if err != nil || len(positional) != 0 || *by == "" || *summary == "" || *fingerprint == "" {
		fmt.Fprintln(os.Stderr, "usage: axiom --micro approve [--root DIR] --by USER --summary TEXT --fingerprint PREFIX --expect-revision N")
		return exitBadInput
	}
	sc := scope("approve", argv)
	sc.Message = fmt.Sprintf("plan approved by %s: %s", *by, *summary)
	t, fp, err := lifecycle.Approve(*root, *by, *fingerprint, expectRevision, sc)
	if err != nil {
		return mapTransitionError(err)
	}
	printJSON(envelope{SchemaVersion: 1, Command: "approve", Revision: t.Revision, Data: map[string]interface{}{
		"approved_by": *by, "identity": domain.IdentityDeclared, "fingerprint": fp, "authorized_milestones": t.AuthorizedMilestones}})
	return exitOK
}
