package verify

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"axiom/internal/project"
)

// TestHelperProcess is the program the profiles run (the test binary itself):
// argv after "--" selects the behaviour. It does nothing in a normal test run.
func TestHelperProcess(t *testing.T) {
	args := os.Args
	for len(args) > 0 && args[0] != "--" {
		args = args[1:]
	}
	if len(args) < 2 {
		return
	}
	switch args[1] {
	case "pass": // pass <marker>: proves it ran
		os.WriteFile(args[2], []byte("ran"), 0o644)
		for i := 0; i < 30; i++ {
			fmt.Printf("line %d\n", i)
		}
		os.Exit(0)
	case "fail":
		fmt.Fprintln(os.Stderr, "boom on stderr")
		os.Exit(3)
	case "env":
		fmt.Println(strings.Join(os.Environ(), "\n"))
		os.Exit(0)
	case "tree": // tree <pidfile>: a child that outlives us unless the tree is killed
		c := exec.Command(os.Args[0], "-test.run=TestHelperProcess", "--", "sleep", args[2])
		if err := c.Start(); err != nil {
			os.Exit(9)
		}
		time.Sleep(time.Minute)
		os.Exit(0)
	case "sleep":
		os.WriteFile(args[2], []byte(strconv.Itoa(os.Getpid())), 0o644)
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(2)
}

func helper(args ...string) []string {
	return append([]string{os.Args[0], "-test.run=TestHelperProcess", "--"}, args...)
}

// repo makes a Git repository with a config declaring a generic profile at the
// root with the given commands.
func repo(t *testing.T, verify ...project.ConfigVerify) string {
	t.Helper()
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	writeConfig(t, root, verify...)
	return root
}

func writeConfig(t *testing.T, root string, verify ...project.ConfigVerify) {
	t.Helper()
	c := &project.Config{SchemaVersion: 1, Project: "p", IntegrationBranch: "main", Tracker: "tasks.json", Adapters: []string{},
		Stacks: []project.ConfigStack{{Kind: "generic", Path: "."}, {Kind: "go", Path: "."}}, Verify: verify}
	if errs := c.Validate(); len(errs) > 0 {
		t.Fatal(errs)
	}
	full := filepath.Join(root, ".axiom", "config.toml")
	os.MkdirAll(filepath.Dir(full), 0o755)
	if err := os.WriteFile(full, []byte(c.RenderTOML()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func cmd(name string, timeout int, argv ...string) project.ConfigVerify {
	return project.ConfigVerify{Stack: "generic", Path: ".", Name: name, Argv: argv, TimeoutSeconds: timeout}
}

func generic(t *testing.T, root string) []Profile {
	t.Helper()
	ps, err := Load(root, []string{"generic@."})
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

func TestNothingRunsWithoutApprovalOfTheExactProfile(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	root := repo(t, cmd("ok", 0, helper("pass", marker)...), cmd("bad", 0, helper("fail")...))
	rep, err := Run(context.Background(), root, generic(t, root))
	if err != nil {
		t.Fatal(err)
	}
	if p := rep.Profiles[0]; p.Status != StatusNotRun || p.Approved || len(p.Results) != 0 || ExitCode(rep) != 3 {
		t.Fatalf("unapproved profile must be NOT_RUN (exit 3): %+v", p)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("an unapproved command ran")
	}

	if err := Approve(root, generic(t, root)); err != nil {
		t.Fatal(err)
	}
	rep, err = Run(context.Background(), root, generic(t, root))
	if err != nil {
		t.Fatal(err)
	}
	p := rep.Profiles[0]
	ok, bad := p.Results[0], p.Results[1]
	if p.Status != StatusFail || ok.Status != StatusPass || *ok.ExitCode != 0 || bad.Status != StatusFail || *bad.ExitCode != 3 || ExitCode(rep) != 1 {
		t.Fatalf("approved run: %+v", p)
	}
	if len(ok.Tail) != tailLines || ok.Tail[tailLines-1] != "line 29" || bad.Tail[len(bad.Tail)-1] != "boom on stderr" {
		t.Fatalf("tail: %q / %q", ok.Tail, bad.Tail)
	}
	if log, _ := os.ReadFile(ok.Log); !strings.Contains(string(log), "line 0\n") || !strings.Contains(string(log), "line 29\n") {
		t.Fatalf("log must hold the full output: %s", log)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("approved command did not run")
	}

	os.Remove(marker) // changing the definition voids the approval
	writeConfig(t, root, cmd("ok", 0, helper("pass", marker, "x")...), cmd("bad", 0, helper("fail")...))
	rep, _ = Run(context.Background(), root, generic(t, root))
	if rep.Profiles[0].Status != StatusNotRun || ExitCode(rep) != 3 {
		t.Fatalf("a changed profile must need a new approval: %+v", rep.Profiles[0])
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a changed, unapproved command ran")
	}
}

func TestOnlyPassIsPass(t *testing.T) {
	root := repo(t, cmd("ok", 0, helper("pass", filepath.Join(t.TempDir(), "m"))...))
	ps := generic(t, root)
	Approve(root, ps)
	rep, _ := Run(context.Background(), root, ps)
	if ExitCode(rep) != 0 || rep.Summary[StatusPass] != 1 {
		t.Fatalf("all PASS must exit 0: %+v", rep.Summary)
	}
	if ExitCode(&Report{Summary: map[string]int{}}) != 3 {
		t.Fatal("nothing selected must not be PASS")
	}
	all, _ := Load(root, nil) // the go profile is not approved
	rep, _ = Run(context.Background(), root, all)
	if ExitCode(rep) != 3 || rep.Summary["not_run_profiles"] != 1 {
		t.Fatalf("PASS plus NOT_RUN must not be PASS: %+v", rep.Summary)
	}
}

func TestTimeoutKillsTheProcessTree(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	root := repo(t, cmd("hang", 1, helper("tree", pidFile)...))
	ps := generic(t, root)
	Approve(root, ps)
	start := time.Now()
	rep, err := Run(context.Background(), root, ps)
	if err != nil {
		t.Fatal(err)
	}
	r := rep.Profiles[0].Results[0]
	if r.Status != StatusTimeout || r.ExitCode != nil || time.Since(start) > 20*time.Second || ExitCode(rep) != 1 {
		t.Fatalf("timeout: %+v after %v", r, time.Since(start))
	}
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal("grandchild never started")
	}
	pid, _ := strconv.Atoi(string(raw))
	for i := 0; alive(pid); i++ {
		if i > 50 {
			t.Fatalf("grandchild %d survived the timeout", pid)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestMinimalEnvironmentAndMissingProgram(t *testing.T) {
	t.Setenv("AXIOM_TEST_SECRET_TOKEN", "s3cret")
	root := repo(t, cmd("env", 0, helper("env")...), cmd("missing", 0, "axiom-no-such-program-xyz"))
	ps := generic(t, root)
	Approve(root, ps)
	rep, _ := Run(context.Background(), root, ps)
	env, missing := rep.Profiles[0].Results[0], rep.Profiles[0].Results[1]
	log, _ := os.ReadFile(env.Log)
	if env.Status != StatusPass || strings.Contains(string(log), "s3cret") || !strings.Contains(strings.ToUpper(string(log)), "PATH=") {
		t.Fatalf("environment must be minimal: %s", log)
	}
	if missing.Status != StatusError || missing.ExitCode != nil || missing.Reason == "" || ExitCode(rep) != 1 {
		t.Fatalf("missing program: %+v", missing)
	}
}

func TestProfilesResolution(t *testing.T) {
	root := repo(t)
	all, err := Load(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || all[0].ID != "generic@." || len(all[0].Commands) != 0 || !all[1].Builtin ||
		strings.Join(all[1].Commands[1].Argv, " ") != "go test ./..." || all[1].Commands[1].TimeoutSeconds != DefaultTimeout {
		t.Fatalf("profiles: %+v", all)
	}
	rep, _ := Run(context.Background(), root, all)
	if rep.Profiles[0].Status != StatusNotRun || !strings.Contains(rep.Profiles[0].Reason, "no commands") {
		t.Fatalf("generic without commands: %+v", rep.Profiles[0])
	}
	if _, err := Load(root, []string{"go@nope"}); !errors.Is(err, ErrInput) {
		t.Fatalf("unknown profile: %v", err)
	}
	os.WriteFile(filepath.Join(root, ".axiom", "config.toml"), []byte("schema_version = 1\nshell = \"sh\"\n"), 0o644)
	if _, err := Load(root, nil); !errors.Is(err, ErrInput) {
		t.Fatalf("invalid config: %v", err)
	}
	dir, _ := axiomDir(root)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "verify-approvals.json"), []byte(`{"schema_version":1,"profiles":{},"all":true}`), 0o644)
	if _, err := Run(context.Background(), root, all); !errors.Is(err, ErrInput) {
		t.Fatalf("unknown approvals field must be refused: %v", err)
	}
}

func TestProfileDirectoryMustStayInside(t *testing.T) {
	root := t.TempDir()
	exec.Command("git", "init", "-q", root).Run()
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "out")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	c := &project.Config{SchemaVersion: 1, Project: "p", IntegrationBranch: "main", Tracker: "tasks.json", Adapters: []string{},
		Stacks: []project.ConfigStack{{Kind: "generic", Path: "out"}},
		Verify: []project.ConfigVerify{{Stack: "generic", Path: "out", Name: "x", Argv: helper("env")}}}
	os.MkdirAll(filepath.Join(root, ".axiom"), 0o755)
	os.WriteFile(filepath.Join(root, ".axiom", "config.toml"), []byte(c.RenderTOML()), 0o644)
	ps, _ := Load(root, nil)
	Approve(root, ps)
	rep, _ := Run(context.Background(), root, ps)
	if r := rep.Profiles[0].Results[0]; r.Status != StatusError || !strings.Contains(r.Reason, "leaves the repository") {
		t.Fatalf("symlinked profile directory: %+v", r)
	}
}

// F1 (AXI-015 round 1): an interrupt kills the running tree and starts nothing more.
func TestInterruptKillsTheTreeAndStopsTheRun(t *testing.T) {
	pidFile, marker := filepath.Join(t.TempDir(), "pid"), filepath.Join(t.TempDir(), "marker")
	root := repo(t, cmd("hang", 60, helper("tree", pidFile)...), cmd("after", 0, helper("pass", marker)...))
	ps := generic(t, root)
	Approve(root, ps)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		for i := 0; i < 200; i++ {
			if _, err := os.Stat(pidFile); err == nil {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		cancel()
	}()
	start := time.Now()
	rep, err := Run(ctx, root, append(ps, ps...))
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 20*time.Second || ExitCode(rep) != 1 {
		t.Fatalf("interrupt: exit %d after %v", ExitCode(rep), time.Since(start))
	}
	p := rep.Profiles[0]
	if len(p.Results) != 1 || p.Results[0].Status != StatusError || !strings.Contains(p.Results[0].Reason, "interrupted") {
		t.Fatalf("interrupted command: %+v", p.Results)
	}
	if rep.Profiles[1].Status != StatusNotRun {
		t.Fatalf("a profile after the interrupt must not start: %+v", rep.Profiles[1])
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a command started after the interrupt")
	}
	raw, _ := os.ReadFile(pidFile)
	pid, _ := strconv.Atoi(string(raw))
	for i := 0; alive(pid); i++ {
		if i > 50 {
			t.Fatalf("grandchild %d survived the interrupt", pid)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// flipCtx reports Canceled from the at-th Err call on, without killing anything:
// it lands an interrupt deterministically between two checks of Run.
type flipCtx struct {
	context.Context
	calls, at int
}

func (f *flipCtx) Err() error {
	f.calls++
	if f.calls >= f.at {
		return context.Canceled
	}
	return nil
}

// N1 (AXI-015 round 2): an interrupt that lands between commands of a profile,
// or before its first command, never leaves the run PASS / exit 0.
func TestInterruptBetweenCommandsIsNeverPass(t *testing.T) {
	for _, at := range []int{2, 4} { // 2: before the first command; 4: between the first and the second
		marker := filepath.Join(t.TempDir(), "marker")
		root := repo(t, cmd("ok", 0, helper("pass", filepath.Join(t.TempDir(), "m"))...), cmd("after", 0, helper("pass", marker)...))
		ps := generic(t, root)
		Approve(root, ps)
		rep, err := Run(&flipCtx{Context: context.Background(), at: at}, root, ps)
		if err != nil {
			t.Fatal(err)
		}
		p := rep.Profiles[0]
		if p.Status == StatusPass || ExitCode(rep) != 1 || rep.Summary["not_started"] == 0 || !strings.Contains(p.Reason, "not started") {
			t.Fatalf("interrupt at check %d: status %s exit %d summary %v reason %q", at, p.Status, ExitCode(rep), rep.Summary, p.Reason)
		}
		if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("interrupt at check %d: a command started after it", at)
		}
	}
}
