//go:build !windows

package main

import (
	"fmt"
	"os"
	"syscall"

	"github.com/msenol/gorev/internal/i18n"
)

// askToEnd asks the process of the daemon to end: SIGTERM, which the daemon
// answers by shutting its server down and by releasing its lock file. Where the
// signal cannot be sent, the error names that
func askToEnd(process *os.Process) error {
	if err := process.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.daemonStopSignalFailed"), err)
	}
	return nil
}
