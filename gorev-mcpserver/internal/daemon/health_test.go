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

// TestAskHealth pins what the health check of a daemon answers: the process it
// names, none for a daemon of an older version which names none, and nothing where
// nothing answers or the check fails
func TestAskHealth(t *testing.T) {
	answered := askHealth(testinghelpers.DaemonStandingInAs(t, 4242).URL)
	assert.True(t, answered.Answered)
	assert.Equal(t, 4242, answered.PID)

	for name, standing := range map[string]*httptest.Server{
		"a daemon of an older version": testinghelpers.DaemonStandingInWith(t, `{"status":"healthy","version":"0.18.0","uptime":42}`),
		"no body in the answer":        testinghelpers.DaemonStandingIn(t, http.StatusOK),
		"an answer which is no JSON":   testinghelpers.DaemonStandingInWith(t, "not json"),
	} {
		t.Run(name, func(t *testing.T) {
			answered := askHealth(standing.URL)
			assert.True(t, answered.Answered, "a daemon answered")
			assert.Zero(t, answered.PID, "and names no process")
		})
	}

	closed := testinghelpers.DaemonStandingIn(t, http.StatusOK)
	closed.Close()
	sick := testinghelpers.DaemonStandingIn(t, http.StatusServiceUnavailable)
	hung := hungStandingIn(t)
	for name, standing := range map[string]*httptest.Server{
		"a failing status":  sick,
		"nothing answers":   closed,
		"no answer in time": hung,
	} {
		t.Run(name, func(t *testing.T) {
			answered := askHealth(standing.URL)
			assert.False(t, answered.Answered)
			assert.Zero(t, answered.PID)
		})
	}

	// Nothing listens at the address of the server which was closed: its connection
	// is refused. Where the check fails, or no answer comes in time, something takes
	// connections there
	assert.True(t, askHealth(closed.URL).Refused, "nothing listens at the address")
	assert.False(t, askHealth(sick.URL).Refused)
	assert.False(t, askHealth(hung.URL).Refused)
}

// hungStandingIn starts a server that stands in for a daemon which is hung: it
// takes connections and never answers. The health check gives up at once for the
// rest of the test, so that it does not wait for the two seconds of its client
func hungStandingIn(t *testing.T) *httptest.Server {
	t.Helper()
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })

	previous := healthClient
	healthClient = &http.Client{Timeout: 50 * time.Millisecond}
	t.Cleanup(func() { healthClient = previous })
	return server
}

// TestProcessToSignalIsGivenOnlyForTheDaemonOfTheLock pins that the process of the
// lock is given for a signal only when it is known to be the daemon: the daemon
// answers at the address of the lock and names that process, or is of an older
// version which names none, or the lock was written a moment ago. Otherwise the
// error says why, in the language of the process. The command signalled whatever
// process the lock file named: the PID of a daemon which crashed, given since to
// another process. The test process stands in for the process of the lock
func TestProcessToSignalIsGivenOnlyForTheDaemonOfTheLock(t *testing.T) {
	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		given := func(t *testing.T, lock *LockFile) {
			t.Helper()
			process, err := lock.ProcessToSignal()
			require.NoError(t, err)
			assert.Equal(t, os.Getpid(), process.Pid)
		}
		refused := func(t *testing.T, lock *LockFile, message string, data map[string]interface{}) {
			t.Helper()
			process, err := lock.ProcessToSignal()
			assert.Nil(t, process, "no process is given")
			assert.EqualError(t, err, i18n.T(message, data))
		}
		portOf := func(t *testing.T, standing *httptest.Server) string {
			t.Helper()
			return testinghelpers.PortOfDaemonStandingIn(t, standing)
		}
		// A standing-in daemon which was closed: nothing answers at its address
		closedStandingIn := func(t *testing.T) *httptest.Server {
			t.Helper()
			closed := testinghelpers.DaemonStandingIn(t, http.StatusOK)
			closed.Close()
			return closed
		}

		t.Run("the daemon answers with the PID of the lock", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			given(t, agedLockFile(t, os.Getpid(), portOf(t, testinghelpers.DaemonStandingInAs(t, os.Getpid()))))
		})

		t.Run("a daemon of an older version answers, naming no process", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			standing := testinghelpers.DaemonStandingInWith(t, `{"status":"healthy","version":"0.18.0","uptime":42}`)
			given(t, agedLockFile(t, os.Getpid(), portOf(t, standing)))
		})

		t.Run("the lock was written a moment ago", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			given(t, writeLockFile(t, os.Getpid(), portOf(t, closedStandingIn(t))))
		})

		t.Run("a process which is not known to be the daemon", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			lock := agedLockFile(t, os.Getpid(), portOf(t, closedStandingIn(t)))

			refused(t, lock, "error.daemonNotKnown", map[string]interface{}{"PID": lock.PID, "URL": lock.DaemonURL})
		})

		t.Run("another daemon answers at the address of the lock", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			lock := agedLockFile(t, os.Getpid(), portOf(t, testinghelpers.DaemonStandingInAs(t, 4242)))

			refused(t, lock, "error.daemonIsAnotherProcess", map[string]interface{}{
				"URL": lock.DaemonURL, "PID": 4242, "Locked": os.Getpid(),
			})
		})

		t.Run("the process of the lock is gone", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			refused(t, writeLockFile(t, noPID, "5082"), "error.staleLockFileFound", map[string]interface{}{"PID": noPID})
		})

		t.Run("the lock names no process", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			// Written a moment ago, when a lock alone vouches for its process: no
			// process is given for all that, as no process 0 runs
			refused(t, writeLockFile(t, 0, "5082"), "error.staleLockFileFound", map[string]interface{}{"PID": 0})
		})
	})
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
// process: the daemon that runs, and why none does. A lock file which names no
// daemon which could answer there is removed on the way, and a failure to do so is
// named too. The lock file of a process which runs and answers nothing is kept,
// and where something may be taking connections at its address the error is a
// *HeldError, on which a start is refused. A daemon which is still starting keeps
// its lock file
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

		t.Run("another daemon answers at the address of the lock", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			// The lock of a daemon which crashed, whose PID another process has
			// since: the daemon at its address runs under another home directory
			server := testinghelpers.DaemonStandingInAs(t, 4242)
			stale := agedLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, server))

			lock, err := GetDaemonInfo()

			assert.Nil(t, lock)
			assert.EqualError(t, err, i18n.T("error.lockFileNamesAnotherProcess", map[string]interface{}{
				"URL": stale.DaemonURL, "PID": 4242, "Locked": os.Getpid(),
			}))
			// The file names no daemon which answers there: it is gone
			_, err = ReadLockFile()
			assert.EqualError(t, err, i18n.T("error.lockFileNotFound"))
		})

		t.Run("healthy daemon", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			// The test process stands in for the process of the daemon
			server := testinghelpers.DaemonStandingIn(t, http.StatusOK)
			written := writeLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, server))

			lock, err := GetDaemonInfo()

			require.NoError(t, err)
			assert.Equal(t, written, lock)
		})

		t.Run("a daemon of an older version, naming no process", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			// The health check of v0.18.0 named no process: its answer counts for the daemon
			server := testinghelpers.DaemonStandingInWith(t, `{"status":"healthy","version":"0.18.0","uptime":42}`)
			written := agedLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, server))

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

		// The process of the lock runs and nothing answers there: the lock file is
		// kept. The command removed it: a daemon which was hung, or busy for a
		// moment, lost its lock file, and with it the way to stop it. Where
		// something may be taking connections at the address, the error is a
		// *HeldError: a start is refused on that lock file
		kept := func(t *testing.T, standing *httptest.Server, message string) error {
			t.Helper()
			testinghelpers.UseTempHome(t)
			written := agedLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, standing))

			lock, err := GetDaemonInfo()

			assert.Nil(t, lock)
			assert.EqualError(t, err, i18n.T(message, map[string]interface{}{"URL": written.DaemonURL, "PID": os.Getpid()}))
			remaining, readErr := ReadLockFile()
			require.NoError(t, readErr, "its lock file is kept")
			assert.Equal(t, written, remaining)
			return err
		}
		held := func(t *testing.T, standing *httptest.Server) {
			t.Helper()
			var refused *HeldError
			require.ErrorAs(t, kept(t, standing, "error.daemonHeld"), &refused, "a start is refused on this lock file")
		}

		t.Run("something answers there without passing the health check", func(t *testing.T) {
			held(t, testinghelpers.DaemonStandingIn(t, http.StatusServiceUnavailable))
		})

		t.Run("something takes connections there without answering", func(t *testing.T) {
			held(t, hungStandingIn(t))
		})

		t.Run("nothing listens at its address", func(t *testing.T) {
			// A daemon which crashed, after an unclean shutdown for one, whose PID
			// was given since to another process: a start takes its lock file
			closed := testinghelpers.DaemonStandingIn(t, http.StatusOK)
			closed.Close()
			err := kept(t, closed, "error.daemonAbandoned")

			var refused *HeldError
			assert.False(t, errors.As(err, &refused), "a start is not refused on this lock file")
		})
	})
}
