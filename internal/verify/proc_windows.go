//go:build windows

package verify

import (
	"os/exec"
	"strconv"
)

// killTree, on timeout, kills the command and its descendants.
// shortcut: taskkill /T walks the live parent links (orphaned grandchildren
// escape); use a Job Object if that matters.
func killTree(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
		if err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
}
