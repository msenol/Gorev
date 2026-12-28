//go:build windows

package main

import (
	"fmt"
	"os"

	"github.com/msenol/gorev/internal/i18n"
)

// askToEnd ends the process of the daemon: Windows gives no signal to send it
// (os.Process.Signal answers EWINDOWS for every one of them but Kill), so the
// daemon is killed at once. It cannot release its lock file: the next start finds
// the lock of a process which is gone
func askToEnd(process *os.Process) error {
	if err := process.Kill(); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.daemonKillFailed"), err)
	}
	return nil
}
