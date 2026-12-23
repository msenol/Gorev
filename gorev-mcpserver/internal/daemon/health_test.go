package daemon

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIsDaemonHealthy pins that a daemon is healthy when its health check
// answers 200, and not when it answers anything else or nothing
func TestIsDaemonHealthy(t *testing.T) {
	// The health check of the API is what is asked for
	var mu sync.Mutex
	var asked []string
	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(healthy.Close)

	assert.True(t, IsDaemonHealthy(healthy.URL))
	mu.Lock()
	assert.Equal(t, []string{"/api/health"}, asked)
	mu.Unlock()

	assert.False(t, IsDaemonHealthy(testinghelpers.DaemonStandingIn(t, http.StatusServiceUnavailable).URL))

	closed := testinghelpers.DaemonStandingIn(t, http.StatusOK)
	closed.Close()
	assert.False(t, IsDaemonHealthy(closed.URL))
}

// TestPIDOfDaemonAt pins that the process of the daemon is read from its health
// check, and that none is read where nothing answers, where what answers is no
// daemon of this server, or where the answer names no process
func TestPIDOfDaemonAt(t *testing.T) {
	pid, answering := PIDOfDaemonAt(testinghelpers.DaemonStandingInAs(t, 4242).URL)
	assert.True(t, answering)
	assert.Equal(t, 4242, pid)

	for name, standing := range map[string]*httptest.Server{
		"no body in the answer":      testinghelpers.DaemonStandingIn(t, http.StatusOK),
		"a failing status":           testinghelpers.DaemonStandingIn(t, http.StatusServiceUnavailable),
		"no process in the answer":   testinghelpers.DaemonStandingInAs(t, 0),
		"an answer which is no JSON": testinghelpers.DaemonStandingInWith(t, "not json"),
	} {
		t.Run(name, func(t *testing.T) {
			pid, answering := PIDOfDaemonAt(standing.URL)
			assert.False(t, answering)
			assert.Zero(t, pid)
		})
	}

	closed := testinghelpers.DaemonStandingInAs(t, 4242)
	closed.Close()
	pid, answering = PIDOfDaemonAt(closed.URL)
	assert.False(t, answering, "nothing answers")
	assert.Zero(t, pid)
}

// TestWaitForDaemon pins that the wait ends at a healthy daemon, and that it
// keeps asking one that is not ready yet
func TestWaitForDaemon(t *testing.T) {
	require.NoError(t, WaitForDaemon(testinghelpers.DaemonStandingIn(t, http.StatusOK).URL, time.Second))

	// Sick at the first check, healthy at the next one
	var mu sync.Mutex
	checks := 0
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		checks++
		status := http.StatusOK
		if checks == 1 {
			status = http.StatusServiceUnavailable
		}
		mu.Unlock()
		w.WriteHeader(status)
	}))
	t.Cleanup(slow.Close)

	require.NoError(t, WaitForDaemon(slow.URL, 5*time.Second))
	mu.Lock()
	assert.Equal(t, 2, checks, "asked again after the first check failed")
	mu.Unlock()
}

// TestWaitForDaemonTimesOut pins that the wait names how long it waited when
// the daemon is not ready in time, in the language of the process. No time at
// all is waited for: a timeout of zero ends the wait at once
func TestWaitForDaemonTimesOut(t *testing.T) {
	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		server := testinghelpers.DaemonStandingIn(t, http.StatusServiceUnavailable)

		err := WaitForDaemon(server.URL, 0)

		assert.EqualError(t, err, i18n.T("error.daemonReadyTimeout", map[string]interface{}{"Timeout": time.Duration(0)}))
	})
}

// TestGetDaemonInfo pins what GetDaemonInfo answers in the language of the
// process: the daemon that runs, and why none does. A lock file of a daemon
// that does not run is removed on the way, and a failure to do so is named too.
// A daemon which is still starting keeps its lock file
func TestGetDaemonInfo(t *testing.T) {
	require.False(t, IsProcessRunning(noPID), "the PID of a stale lock file is not running")

	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		t.Run("no lock file", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			lock, err := GetDaemonInfo()

			assert.Nil(t, lock)
			assert.EqualError(t, err,
				i18n.T("error.lockFileReadFailed")+": "+i18n.T("error.lockFileNotFound"))
		})

		t.Run("stale lock file", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			writeLockFile(t, noPID, "5082")

			lock, err := GetDaemonInfo()

			assert.Nil(t, lock)
			assert.EqualError(t, err, i18n.T("error.staleLockFileFound", map[string]interface{}{"PID": noPID}))
			// The stale file is gone
			_, err = ReadLockFile()
			assert.EqualError(t, err, i18n.T("error.lockFileNotFound"))
		})

		t.Run("stale lock file that cannot be removed", asOwner(func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			stale := writeLockFile(t, noPID, "5082")
			refuseLockDirectory(t)

			lock, err := GetDaemonInfo()

			assert.Nil(t, lock)
			assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.staleLockFileRemoveFailed", map[string]interface{}{"PID": noPID})),
				os.ErrPermission), "%v", err)
			// The stale file stays
			remaining, err := ReadLockFile()
			require.NoError(t, err)
			assert.Equal(t, stale, remaining)
		}))

		t.Run("healthy daemon", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			// The test process stands in for the process of the daemon
			server := testinghelpers.DaemonStandingIn(t, http.StatusOK)
			written := writeLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, server))

			lock, err := GetDaemonInfo()

			require.NoError(t, err)
			assert.Equal(t, written, lock)
		})

		t.Run("daemon still starting", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			// The process runs and the lock file was written a moment ago: nothing
			// answers yet, and the daemon is given the time to
			closed := testinghelpers.DaemonStandingIn(t, http.StatusOK)
			closed.Close()
			starting := writeLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, closed))

			lock, err := GetDaemonInfo()

			require.NoError(t, err)
			assert.Equal(t, starting, lock)
			// Its lock file stays
			remaining, err := ReadLockFile()
			require.NoError(t, err)
			assert.Equal(t, starting, remaining)
		})

		t.Run("unhealthy daemon", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			// The process runs, the daemon had the time to answer and fails its health check
			server := testinghelpers.DaemonStandingIn(t, http.StatusServiceUnavailable)
			sick := writeLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, server))
			ageLockFile(t)

			lock, err := GetDaemonInfo()

			assert.Nil(t, lock)
			assert.EqualError(t, err, i18n.T("error.daemonUnhealthy", map[string]interface{}{"URL": sick.DaemonURL}))
			// Its lock file is gone
			_, err = ReadLockFile()
			assert.EqualError(t, err, i18n.T("error.lockFileNotFound"))
		})

		t.Run("unhealthy daemon whose lock file cannot be removed", asOwner(func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			server := testinghelpers.DaemonStandingIn(t, http.StatusServiceUnavailable)
			sick := writeLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, server))
			ageLockFile(t)
			refuseLockDirectory(t)

			lock, err := GetDaemonInfo()

			assert.Nil(t, lock)
			assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.unhealthyDaemonLockRemoveFailed", map[string]interface{}{"URL": sick.DaemonURL})),
				os.ErrPermission), "%v", err)
		}))
	})
}
