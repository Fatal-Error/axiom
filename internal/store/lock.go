package store

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// GitCmd prepares git -C root args with the GIT_* environment removed (see GitOut).
func GitCmd(root string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	cmd.Env = sanitizedEnv()
	return cmd
}

// GitOut runs git -C root and returns trimmed stdout. Git override variables
// (GIT_DIR, GIT_WORK_TREE, ...) are stripped from the child environment so a
// leaked override cannot re-point git at another checkout and bypass the
// primary-checkout check. Read-only: never pass mutation arguments.
func GitOut(root string, args ...string) (string, error) {
	cmd := GitCmd(root, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

// gitDir resolves the primary checkout's git-dir and common-dir. Writers are
// only allowed in the primary checkout: a worktree has its own git-dir but
// shares the common dir, so the lock file lives in the common dir while the
// state file is per-checkout — that would unify locks without unifying state.
func gitDir(root string) (gitDirPath, commonDirPath string, err error) {
	gitDirRaw, err := GitOut(root, "rev-parse", "--git-dir")
	if err != nil {
		return "", "", err
	}
	commonRaw, err := GitOut(root, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", "", err
	}
	gitDirPath = abs(root, gitDirRaw)
	commonDirPath = abs(root, commonRaw)
	return gitDirPath, commonDirPath, nil
}

// abs: Git prints the git-dir of a subdirectory as a real absolute path and the
// common dir relative to it, so both are compared as real absolute paths.
func abs(root, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	if a, err := filepath.Abs(root); err == nil {
		root = a
	}
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	return filepath.Join(root, p)
}

// Lock is an exclusive interprocess lock on the authoritative state file.
type Lock struct {
	path   string
	handle *os.File
}

// AcquireLock takes the exclusive non-blocking lock for root's tasks.json.
// It refuses worktrees and any checkout that is not the primary one.
func AcquireLock(root string) (*Lock, error) {
	root = filepath.Clean(root)
	gitDirPath, commonDirPath, err := gitDir(root)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve git directories: %w", err)
	}
	if gitDirPath != commonDirPath {
		return nil, fmt.Errorf("writers require the primary checkout (git-dir %s != common-dir %s; worktrees are not writers)", gitDirPath, commonDirPath)
	}
	lockPath := filepath.Join(commonDirPath, "axiom-tasks.lock")
	handle, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open lock file: %w", err)
	}
	if err := lockFile(handle); err != nil {
		handle.Close()
		return nil, err
	}
	return &Lock{path: lockPath, handle: handle}, nil
}

// Release drops the lock.
func (l *Lock) Release() error {
	if l == nil || l.handle == nil {
		return nil
	}
	err := unlockFile(l.handle)
	cerr := l.handle.Close()
	l.handle = nil
	if err != nil {
		return err
	}
	return cerr
}

// sanitizedEnv returns the process environment with git override variables
// removed (GIT_DIR, GIT_WORK_TREE, GIT_INDEX_FILE, ...) so repo discovery is
// always derived from the explicit -C root.
func sanitizedEnv() []string {
	env := []string{}
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GIT_") {
			continue
		}
		env = append(env, kv)
	}
	return env
}
