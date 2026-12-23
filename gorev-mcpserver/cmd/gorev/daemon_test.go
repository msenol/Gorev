package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/daemon"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDetachedDaemonArgsPassesTheLanguage pins that the daemon this process forks
// inherits the language the process resolved, as a --lang flag of its own
func TestDetachedDaemonArgsPassesTheLanguage(t *testing.T) {
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	assert.Equal(t, []string{"daemon", "--port", "5082", "--lang", "en"}, detachedDaemonArgs("5082", "", ""))
	assert.Equal(t,
		[]string{"daemon", "--port", "5090", "--mode", "centralized", "--db-path", "/tmp/gorev.db", "--lang", "en"},
		detachedDaemonArgs("5090", "centralized", "/tmp/gorev.db"))
}

// TestDaemonCommandsAnswerInTheLanguage pins the reports of the daemon commands in
// both languages: the daemon a process forked, one that runs, one that does not,
// and one that is stopped, by its signal or by a kill
func TestDaemonCommandsAnswerInTheLanguage(t *testing.T) {
	// The lock file of the daemon lives under the home directory: not under the real one
	testinghelpers.UseTempHome(t)
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(lang))

			t.Run("daemon started in background", func(t *testing.T) {
				var out bytes.Buffer
				require.NoError(t, writeDetachedDaemon(&out,
					&daemon.LockFile{PID: 4242, DaemonURL: "http://localhost:5082"}, "local"))
				assert.Equal(t, strings.Join([]string{
					i18n.T("cli.daemonStartedInBackground"),
					"📋 " + i18n.T("display.pid", map[string]interface{}{"PID": 4242}),
					"🔗 " + i18n.T("display.url", map[string]interface{}{"URL": "http://localhost:5082"}),
					"📦 " + i18n.T("display.mode", map[string]interface{}{"Mode": "local"}),
					"💾 " + i18n.T("display.lockFile", map[string]interface{}{"Path": daemon.GetLockFilePath()}),
					i18n.T("cli.daemonHealthCheck", map[string]interface{}{"URL": "http://localhost:5082"}),
				}, "\n")+"\n", out.String())
			})

			t.Run("status without a daemon", func(t *testing.T) {
				var out bytes.Buffer
				require.NoError(t, writeDaemonStatus(&out))

				// The reason is the one the lock file gave; it is written after its label
				status, reason, _ := strings.Cut(out.String(), "\n")
				assert.Equal(t, i18n.T("cli.daemonStatusNotRunning"), status)
				assert.True(t, strings.HasPrefix(reason, "   "+i18n.T("display.reason", map[string]interface{}{"Reason": ""})), reason)
			})

			t.Run("status of a running daemon", func(t *testing.T) {
				// A server of the test stands in for the daemon, the test process for its process
				lock := lockFileOf(t, os.Getpid(), healthyDaemonStandIn(t))
				t.Cleanup(func() { _ = daemon.RemoveLockFile() })

				var out bytes.Buffer
				require.NoError(t, writeDaemonStatus(&out))

				lines := strings.Split(out.String(), "\n")
				require.Len(t, lines, 9, out.String())
				assert.Equal(t, i18n.T("cli.daemonStatusRunning"), lines[0])
				assert.Equal(t, "   "+i18n.T("display.pid", map[string]interface{}{"PID": os.Getpid()}), lines[1])
				assert.Equal(t, "   "+i18n.T("display.url", map[string]interface{}{"URL": lock.DaemonURL}), lines[2])
				assert.Equal(t, "   "+i18n.T("display.port", map[string]interface{}{"Port": lock.Port}), lines[3])
				assert.Equal(t, "   "+i18n.T("display.version", map[string]interface{}{"Version": "v0.18.0"}), lines[4])
				assert.Equal(t, "   "+i18n.T("display.started", map[string]interface{}{"Time": lock.StartTime.Format(time.RFC3339)}), lines[5])
				// How long the daemon has run is read from the clock: the label is what is checked
				assert.True(t, strings.HasPrefix(lines[6], "   "+i18n.T("display.uptime", map[string]interface{}{"Duration": ""})), lines[6])
				assert.Equal(t, "   "+i18n.T("display.lockFile", map[string]interface{}{"Path": daemon.GetLockFilePath()}), lines[7])
			})

			t.Run("stop without a daemon", func(t *testing.T) {
				cmd := createDaemonStopCommand()
				cmd.SetOut(io.Discard)
				cmd.SetErr(io.Discard)
				err := cmd.Execute()
				require.Error(t, err)
				assert.True(t, strings.HasPrefix(err.Error(), i18n.T("error.daemonNotRunning")+":"), err.Error())
			})

			if runtime.GOOS == "windows" {
				t.Skip("the daemon is stopped with a signal, which Windows does not give")
			}

			// The lock was written a moment ago, and nothing answers at the port it
			// names: the process is known to be the daemon by the lock alone
			t.Run("stop a daemon that ends on its signal", func(t *testing.T) {
				child := startChild(t, false)
				lock := lockFileOf(t, child.Process.Pid, testinghelpers.FreePort(t))
				t.Cleanup(func() { _ = daemon.RemoveLockFile() })

				var out bytes.Buffer
				require.NoError(t, stopDaemon(&out, lock, 5*time.Second))
				assert.Equal(t,
					i18n.T("cli.daemonStopping", map[string]interface{}{"PID": child.Process.Pid})+"\n"+
						i18n.T("cli.daemonStopped")+"\n", out.String())
			})

			t.Run("stop a daemon that ignores its signal", func(t *testing.T) {
				child := startChild(t, true)
				lock := lockFileOf(t, child.Process.Pid, testinghelpers.FreePort(t))
				t.Cleanup(func() { _ = daemon.RemoveLockFile() })

				var out bytes.Buffer
				require.NoError(t, stopDaemon(&out, lock, time.Second))
				assert.Equal(t,
					i18n.T("cli.daemonStopping", map[string]interface{}{"PID": child.Process.Pid})+"\n"+
						i18n.T("cli.daemonForceKill")+"\n"+
						i18n.T("cli.daemonForceStopped")+"\n", out.String())
			})
		})
	}
}

// TestADaemonDoesNotStartWhereOneRuns pins that a daemon is not started where one
// runs already: the command answers with the daemon that runs, in the language
// of the process, and its lock file stays as it was
func TestADaemonDoesNotStartWhereOneRuns(t *testing.T) {
	// The lock file of the daemon lives under the home directory: not under the real one
	testinghelpers.UseTempHome(t)
	child := startChild(t, false)
	written := lockFileOf(t, child.Process.Pid, "5082")
	before := lockFileBytes(t)

	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		err := runDaemon(testinghelpers.FreePort(t))

		assert.EqualError(t, err, i18n.T("error.daemonAlreadyRunning", map[string]interface{}{"URL": written.DaemonURL}))
	})
	lockFileUnchanged(t, before)
}

// TestDetachedDaemonNamesTheDaemonWhichRuns pins that nothing is forked where a
// daemon runs already: the command reports the daemon that runs by its lock
// file, in the language of the process, and its lock file stays as it was
func TestDetachedDaemonNamesTheDaemonWhichRuns(t *testing.T) {
	testinghelpers.UseTempHome(t)
	// A server of the test stands in for the daemon, the test process for its process
	port := healthyDaemonStandIn(t)
	lockFileOf(t, os.Getpid(), port)
	before := lockFileBytes(t)

	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		var out bytes.Buffer
		require.NoError(t, runDetachedDaemon(&out, testinghelpers.FreePort(t), "", ""))

		assertDaemonRunningReported(t, &out, "http://localhost:"+port)
	})
	lockFileUnchanged(t, before)
}

// TestTheStartedDaemonIsLookedForWhereItListens pins that a detached start waits
// for the daemon at the address GOREV_API_HOST names. It waited on localhost, and
// reported as failed a start whose daemon listened on one address of its machine
func TestTheStartedDaemonIsLookedForWhereItListens(t *testing.T) {
	// A daemon which listens on 127.0.0.2, a second address of the loopback
	// interface. Linux has it and Windows does not
	listener, err := net.Listen("tcp4", "127.0.0.2:0")
	if err != nil {
		t.Skip("this system has no second loopback address")
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	require.NoError(t, server.Listener.Close())
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	_, port, found := strings.Cut(listener.Addr().String(), "127.0.0.2:")
	require.True(t, found)
	t.Setenv("GOREV_API_HOST", "127.0.0.2")

	require.NoError(t, waitForStartedDaemon(port))
}

// TestDetachedDaemonIsReportedByItsLockFile pins that the daemon a detached
// start reports is the one the lock file names: the process the command forked,
// another daemon which claimed the lock file first, or none. The last is a start
// which failed, in place of the process of a daemon which ended
func TestDetachedDaemonIsReportedByItsLockFile(t *testing.T) {
	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		t.Run("the daemon the command forked", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			// The child stands in for the daemon the command forked
			child := startChild(t, false)
			written := lockFileOf(t, child.Process.Pid, "5082")

			var out bytes.Buffer
			require.NoError(t, reportDetachedDaemon(&out, child.Process.Pid, ""))

			lines := strings.Split(out.String(), "\n")
			assert.Equal(t, i18n.T("cli.daemonStartedInBackground"), lines[0])
			assert.Equal(t, "📋 "+i18n.T("display.pid", map[string]interface{}{"PID": child.Process.Pid}), lines[1])
			assert.Equal(t, "🔗 "+i18n.T("display.url", map[string]interface{}{"URL": written.DaemonURL}), lines[2])
		})

		t.Run("a daemon which claimed the lock file first", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			// The test process stands in for that daemon
			written := lockFileOf(t, os.Getpid(), "5082")

			var out bytes.Buffer
			require.NoError(t, reportDetachedDaemon(&out, 4242, ""))

			assertDaemonRunningReported(t, &out, written.DaemonURL)
		})

		t.Run("no daemon left a lock file", func(t *testing.T) {
			testinghelpers.UseTempHome(t)

			var out bytes.Buffer
			err := reportDetachedDaemon(&out, 4242, "")

			assert.EqualError(t, err, i18n.T("error.daemonStartFailed")+": "+
				i18n.T("error.lockFileReadFailed")+": "+i18n.T("error.lockFileNotFound"))
			assert.Empty(t, out.String(), "no daemon is reported as started")
		})
	})
}

// healthyDaemonStandIn starts a server that stands in for a healthy daemon and
// gives the port it answers on
func healthyDaemonStandIn(t *testing.T) string {
	t.Helper()
	return testinghelpers.PortOfDaemonStandingIn(t, testinghelpers.DaemonStandingIn(t, http.StatusOK))
}

// assertDaemonRunningReported pins that out is the report of a daemon which runs
// already: the test process stands in for its process, and it answers at url
func assertDaemonRunningReported(t *testing.T, out *bytes.Buffer, url string) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	require.Len(t, lines, 9, out.String())
	assert.Equal(t, i18n.T("cli.daemonAlreadyRunning"), lines[0])
	assert.Equal(t, "   "+i18n.T("display.pid", map[string]interface{}{"PID": os.Getpid()}), lines[1])
	assert.Equal(t, "   "+i18n.T("display.url", map[string]interface{}{"URL": url}), lines[2])
	assert.Equal(t, "   "+i18n.T("display.lockFile", map[string]interface{}{"Path": daemon.GetLockFilePath()}), lines[7])
	assert.Equal(t, i18n.T("cli.daemonHealthCheck", map[string]interface{}{"URL": url}), lines[8])
}

// lockFileBytes gives the lock file as it is
func lockFileBytes(t *testing.T) []byte {
	t.Helper()
	content, err := os.ReadFile(daemon.GetLockFilePath())
	require.NoError(t, err)
	return content
}

// lockFileUnchanged pins that the lock file is as it was in before
func lockFileUnchanged(t *testing.T, before []byte) {
	t.Helper()
	assert.Equal(t, before, lockFileBytes(t), "the lock file of the daemon which runs is left as it was")
}

// lockFileOf writes the lock file of a daemon whose process is pid and answers
// on port
func lockFileOf(t *testing.T, pid int, port string) *daemon.LockFile {
	t.Helper()
	require.NoError(t, daemon.CreateLockFile(pid, port, "v0.18.0"))
	lock, err := daemon.ReadLockFile()
	require.NoError(t, err)
	return lock
}

// startChild starts a process of the test that ends on SIGTERM, or one that
// ignores the signal until it is killed; it is reaped as soon as it ends, so that
// it is not seen running after its death, and it is killed when the test ends
func startChild(t *testing.T, ignoresTerm bool) *exec.Cmd {
	t.Helper()

	var cmd *exec.Cmd
	if ignoresTerm {
		// The test binary itself, in the role of the child: it says when it ignores the signal
		ready, writes, err := os.Pipe()
		require.NoError(t, err)
		cmd = exec.Command(os.Args[0], "-test.run=^TestChildIgnoringSIGTERM$")
		cmd.Env = append(os.Environ(), "GOREV_TEST_CHILD=1")
		cmd.Stdout = writes
		require.NoError(t, cmd.Start())
		_ = writes.Close()
		t.Cleanup(func() { _ = ready.Close() })
		line, err := bufio.NewReader(ready).ReadString('\n')
		require.NoError(t, err)
		require.Equal(t, "ready\n", line)
	} else {
		cmd = exec.Command("sleep", "60")
		require.NoError(t, cmd.Start())
	}

	go func() { _ = cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	return cmd
}

// TestStopDaemonSignalsOnlyTheDaemonOfTheLock pins that daemon-stop signals the
// process of the lock only when it is known to be the daemon: the daemon answers at
// the address of the lock with that PID, or the lock was written a moment ago. The
// command signalled whatever process the lock file named, and killed it after the
// wait: the PID of a daemon which crashed, given since to another process
func TestStopDaemonSignalsOnlyTheDaemonOfTheLock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the daemon is stopped with a signal, which Windows does not give")
	}
	// The lock file of the daemon lives under the home directory: not under the real one
	testinghelpers.UseTempHome(t)
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = daemon.RemoveLockFile() })

	// agedLock writes the lock of a daemon which started a while ago: its process
	// has had the time to answer, so the lock alone no longer vouches for it
	agedLock := func(t *testing.T, pid int, port string) *daemon.LockFile {
		t.Helper()
		lock := lockFileOf(t, pid, port)
		lock.StartTime = time.Now().Add(-2 * daemon.DaemonStartWait)
		data, err := json.MarshalIndent(lock, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(daemon.GetLockFilePath(), data, 0644))
		return lock
	}
	refused := func(t *testing.T, lock *daemon.LockFile, message string, data map[string]interface{}) {
		t.Helper()
		testinghelpers.InTheLanguages(t, func(t *testing.T) {
			var out bytes.Buffer
			err := stopDaemon(&out, lock, 5*time.Second)
			assert.EqualError(t, err, i18n.T(message, data))
			assert.Empty(t, out.String(), "nothing was written about a stop")
		})
	}

	t.Run("a process which is not known to be the daemon", func(t *testing.T) {
		child := startChild(t, false)
		lock := agedLock(t, child.Process.Pid, testinghelpers.FreePort(t))

		refused(t, lock, "error.daemonNotKnown", map[string]interface{}{"PID": lock.PID, "URL": lock.DaemonURL})

		assert.NoError(t, child.Process.Signal(syscall.Signal(0)), "the process was left as it was")
	})

	t.Run("another daemon answers at the address of the lock", func(t *testing.T) {
		child := startChild(t, false)
		standing := testinghelpers.DaemonStandingInAs(t, 4242)
		lock := agedLock(t, child.Process.Pid, testinghelpers.PortOfDaemonStandingIn(t, standing))

		refused(t, lock, "error.daemonIsAnotherProcess", map[string]interface{}{
			"URL": lock.DaemonURL, "PID": 4242, "Locked": lock.PID,
		})

		assert.NoError(t, child.Process.Signal(syscall.Signal(0)), "the process was left as it was")
	})

	t.Run("the process of the lock is gone", func(t *testing.T) {
		lock := agedLock(t, math.MaxInt32, testinghelpers.FreePort(t))

		refused(t, lock, "error.staleLockFileFound", map[string]interface{}{"PID": lock.PID})
	})

	t.Run("the daemon answers with the PID of the lock", func(t *testing.T) {
		child := startChild(t, false)
		standing := testinghelpers.DaemonStandingInAs(t, child.Process.Pid)
		lock := agedLock(t, child.Process.Pid, testinghelpers.PortOfDaemonStandingIn(t, standing))

		var out bytes.Buffer
		require.NoError(t, stopDaemon(&out, lock, 5*time.Second))
		assert.Contains(t, out.String(), i18n.T("cli.daemonStopped"))
	})
}

// TestChildIgnoringSIGTERM is the child of startChild that ignores SIGTERM: it runs
// only when the parent starts it with GOREV_TEST_CHILD, says that it is ready and
// waits to be killed
func TestChildIgnoringSIGTERM(t *testing.T) {
	if os.Getenv("GOREV_TEST_CHILD") != "1" {
		return
	}
	signal.Ignore(syscall.SIGTERM)
	_, _ = os.Stdout.WriteString("ready\n")
	time.Sleep(time.Minute)
}
