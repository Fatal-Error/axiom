//go:build !windows

package verify

import (
	"os/exec"
	"syscall"
)

// killTree runs the command in its own process group and, on timeout, kills the
// whole group (children included), not only the direct child.
func killTree(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
