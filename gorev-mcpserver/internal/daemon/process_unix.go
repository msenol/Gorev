//go:build !windows

package daemon

import (
	"os"
	"syscall"
)

// IsProcessRunning checks if a process with given PID is running. The process is
// asked for with a signal which is not sent, which fails where no process has the
// PID or where the process is not ours to signal
func IsProcessRunning(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	return process.Signal(syscall.Signal(0)) == nil
}
