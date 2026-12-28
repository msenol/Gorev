//go:build windows

package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/daemon"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestStopDaemonEndsTheProcessAtOnce pins how daemon-stop ends a daemon on
// Windows, which sends no signal to a process: the daemon of the lock is killed
// at once, and a process which is not known to be the daemon is left as it was.
// It stands next to the tests of the stop by a signal, which this system cannot run
func TestStopDaemonEndsTheProcessAtOnce(t *testing.T) {
	// The lock file of the daemon lives under the home directory: not under the real one
	testinghelpers.UseTempHome(t)
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() {
		_ = i18n.SetLanguage("")
		_ = daemon.RemoveLockFile()
	})

	t.Run("the daemon of the lock", func(t *testing.T) {
		// A child which runs until it is ended, as a daemon does
		child := startChild(t, true)
		// The lock was written a moment ago, and nothing answers at the port it
		// names: the process is known to be the daemon by the lock alone
		lock := lockFileOf(t, child.Process.Pid, testinghelpers.FreePort(t))

		var out bytes.Buffer
		require.NoError(t, stopDaemon(&out, lock, 5*time.Second))
		assert.Equal(t,
			i18n.T("cli.daemonStopping", map[string]interface{}{"PID": child.Process.Pid})+"\n"+
				i18n.T("cli.daemonStopped")+"\n", out.String())
	})

	t.Run("a process which is not known to be the daemon", func(t *testing.T) {
		child := startChild(t, true)
		// The lock was written a while ago, and nothing answers at the port it names
		lock := agedLockFileOf(t, child.Process.Pid, testinghelpers.FreePort(t))

		var out bytes.Buffer
		assert.EqualError(t, stopDaemon(&out, lock, 5*time.Second),
			i18n.T("error.daemonNotKnown", map[string]interface{}{"PID": lock.PID, "URL": lock.DaemonURL}))
		assert.Empty(t, out.String(), "nothing was written about a stop")
		assert.True(t, daemon.IsProcessRunning(child.Process.Pid), "the process was left as it was")
	})
}
