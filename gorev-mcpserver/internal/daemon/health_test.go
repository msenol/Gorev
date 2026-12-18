package daemon

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// daemonStandingIn is a server that stands in for the daemon and answers its
// health check with status
func daemonStandingIn(t *testing.T, status int) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)
	return server
}

// portOf is the port a server of the test answers on
func portOf(t *testing.T, server *httptest.Server) string {
	t.Helper()
	_, port, found := strings.Cut(server.URL, "http://127.0.0.1:")
	require.True(t, found, server.URL)
	return port
}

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

	assert.False(t, IsDaemonHealthy(daemonStandingIn(t, http.StatusServiceUnavailable).URL))

	closed := daemonStandingIn(t, http.StatusOK)
	closed.Close()
	assert.False(t, IsDaemonHealthy(closed.URL))
}

// TestWaitForDaemon pins that the wait ends at a healthy daemon, and that it
// keeps asking one that is not ready yet
func TestWaitForDaemon(t *testing.T) {
	require.NoError(t, WaitForDaemon(daemonStandingIn(t, http.StatusOK).URL, time.Second))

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
		server := daemonStandingIn(t, http.StatusServiceUnavailable)

		err := WaitForDaemon(server.URL, 0)

		assert.EqualError(t, err, i18n.T("error.daemonReadyTimeout", map[string]interface{}{"Timeout": time.Duration(0)}))
	})
}

// TestGetDaemonInfo pins what GetDaemonInfo answers in the language of the
// process: the daemon that runs, and why none does. A lock file of a daemon
// that does not run is removed on the way, and a failure to do so is named too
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
			server := daemonStandingIn(t, http.StatusOK)
			written := writeLockFile(t, os.Getpid(), portOf(t, server))

			lock, err := GetDaemonInfo()

			require.NoError(t, err)
			assert.Equal(t, written, lock)
		})

		t.Run("unhealthy daemon", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			// The process runs, the daemon fails its health check
			server := daemonStandingIn(t, http.StatusServiceUnavailable)
			sick := writeLockFile(t, os.Getpid(), portOf(t, server))

			lock, err := GetDaemonInfo()

			assert.Nil(t, lock)
			assert.EqualError(t, err, i18n.T("error.daemonUnhealthy", map[string]interface{}{"URL": sick.DaemonURL}))
			// Its lock file is gone
			_, err = ReadLockFile()
			assert.EqualError(t, err, i18n.T("error.lockFileNotFound"))
		})

		t.Run("unhealthy daemon whose lock file cannot be removed", asOwner(func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			server := daemonStandingIn(t, http.StatusServiceUnavailable)
			sick := writeLockFile(t, os.Getpid(), portOf(t, server))
			refuseLockDirectory(t)

			lock, err := GetDaemonInfo()

			assert.Nil(t, lock)
			assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.unhealthyDaemonLockRemoveFailed", map[string]interface{}{"URL": sick.DaemonURL})),
				os.ErrPermission), "%v", err)
		}))
	})
}
