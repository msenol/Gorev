package daemon

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIsProcessRunning pins the three answers on which a look at a lock file
// relies: the process which asks runs, a process which ended does not, and no
// process has a PID which was never given to one. Windows sends no signal to a
// process, so there a process is asked whether it has ended
func TestIsProcessRunning(t *testing.T) {
	assert.True(t, IsProcessRunning(os.Getpid()), "the process which asks runs")
	assert.False(t, IsProcessRunning(noPID), "no process has this PID")

	ended := aProcessWhichEnded(t)
	assert.False(t, IsProcessRunning(ended), "a process which ended does not run")
}

// aProcessWhichEnded starts the test binary with no test to run, so that it ends
// at once, waits for it to end and gives its PID
func aProcessWhichEnded(t *testing.T) int {
	t.Helper()
	ended := exec.Command(os.Args[0], "-test.run=^$")
	require.NoError(t, ended.Run())
	return ended.ProcessState.Pid()
}
