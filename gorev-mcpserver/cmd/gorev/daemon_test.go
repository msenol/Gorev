package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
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

			// The daemon is asked to end with a signal here; on Windows, which sends
			// none, it is killed at once (TestStopDaemonEndsTheProcessAtOnce)
			if runtime.GOOS == "windows" {
				t.Skip("a daemon which ends on its signal, or ignores it, needs a signal")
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
	binary := binaryToStart(t)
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
	assert.NoFileExists(t, binary+".args", "nothing was forked")
}

// TestDetachedDaemonNamesTheLockWhichIsHeld pins that nothing is forked where the
// lock file is held by a process which may be the daemon, hung: the command
// answers with the reason at once, in the language of the process, and the lock
// file stays as it was. It forked a daemon which could not claim the lock file,
// and reported a daemon which did not become ready
func TestDetachedDaemonNamesTheLockWhichIsHeld(t *testing.T) {
	binary := binaryToStart(t)
	testinghelpers.UseTempHome(t)
	held := heldLockFile(t, http.StatusServiceUnavailable)
	before := lockFileBytes(t)

	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		var out bytes.Buffer
		err := runDetachedDaemon(&out, held.Port, "", "")

		var refused *daemon.HeldError
		require.ErrorAs(t, err, &refused)
		assert.Equal(t, held, refused.Held)
		assert.EqualError(t, err, i18n.T("error.daemonHeld", map[string]interface{}{"URL": held.DaemonURL, "PID": held.PID}))
		assert.Empty(t, out.String(), "no daemon is reported")
	})
	lockFileUnchanged(t, before)
	assert.NoFileExists(t, binary+".args", "nothing was forked")
}

// TestADetachedStartNamesWhatTheChildSaid pins that what the forked daemon
// prints is kept, in a log file by the lock file, and named when it does not
// come up: a start which failed used to report only that it failed, its cause
// written where nobody could read it
func TestADetachedStartNamesWhatTheChildSaid(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	binary := fakeCommandPath(t, "gorev")
	script := "#!/bin/sh\necho 'the database is locked' >&2\nexit 1\n"
	require.NoError(t, os.WriteFile(binary, []byte(script), 0755))
	previous := executable
	executable = func() (string, error) { return binary, nil }
	t.Cleanup(func() { executable = previous })

	home := testinghelpers.UseTempHome(t)

	var out bytes.Buffer
	err := runDetachedDaemon(&out, testinghelpers.FreePort(t), "", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "the database is locked", "the start names what the child said")

	logFile := filepath.Join(home, ".gorev-daemon", "daemon.log")
	data, readErr := os.ReadFile(logFile)
	require.NoError(t, readErr, "what the child said is kept in the log file")
	assert.Contains(t, string(data), "the database is locked")
}

// TestADaemonDoesNotStartWhereTheLockIsHeld pins that a daemon does not claim a
// lock file which is held by a process which may be the daemon, hung: the start
// answers with the reason as it is, in the language of the process, and the lock
// file stays as it was. The claim gave way to it, as to the lock of a daemon which
// is gone. The reason came wrapped in two messages of steps which did not fail
func TestADaemonDoesNotStartWhereTheLockIsHeld(t *testing.T) {
	testinghelpers.UseTempHome(t)
	held := heldLockFile(t, http.StatusServiceUnavailable)
	before := lockFileBytes(t)

	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		// A daemon which starts keeps runDaemon from returning: it is given a
		// moment to answer
		done := make(chan error, 1)
		go func() { done <- runDaemon(held.Port) }()
		var err error
		select {
		case err = <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("a daemon was started where the lock file is held")
		}

		var refused *daemon.HeldError
		require.ErrorAs(t, err, &refused)
		assert.Equal(t, held, refused.Held)
		assert.EqualError(t, err, i18n.T("error.daemonHeld", map[string]interface{}{"URL": held.DaemonURL, "PID": held.PID}))
	})
	lockFileUnchanged(t, before)
}

// TestADaemonWhichEndsLeavesALockWhichIsNotItsOwn pins that a daemon which ends
// removes the lock file only while it is its own. The daemon removed whatever
// file it found there: when its lock file gave way while it ran to the lock of a
// daemon which started after it, that daemon lost its lock file with the end of
// the first. A daemon runs in the test process, on a port of its own, and is
// ended with the signal the daemon-stop command sends
func TestADaemonWhichEndsLeavesALockWhichIsNotItsOwn(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a daemon which ends on its signal needs a signal")
	}
	testinghelpers.UseTempHome(t)
	port := testinghelpers.FreePort(t)
	ended := make(chan error, 1)
	go func() { ended <- runDaemon(port) }()
	// The daemon answers, so it listens for the signal which ends it
	require.NoError(t, waitForStartedDaemon(port))

	// The lock of another daemon in its place
	other, err := json.MarshalIndent(daemon.LockFile{PID: 4242, Port: port, DaemonURL: daemon.APIURL(port)}, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(daemon.GetLockFilePath(), other, 0644))

	this, err := os.FindProcess(os.Getpid())
	require.NoError(t, err)
	require.NoError(t, askToEnd(this))
	require.NoError(t, <-ended)

	assert.Equal(t, other, lockFileBytes(t), "the lock file of another daemon is left as it is")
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
	t.Setenv(daemon.EnvAPIHost, "127.0.0.2")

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

// agedLockFileOf writes the lock file of a daemon whose process is pid, answers
// on port, and started a while ago: its process has had the time to answer, so
// the lock alone no longer vouches for it
func agedLockFileOf(t *testing.T, pid int, port string) *daemon.LockFile {
	t.Helper()
	lock := lockFileOf(t, pid, port)
	lock.StartTime = time.Now().Add(-2 * daemon.DaemonStartWait)
	data, err := json.MarshalIndent(lock, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(daemon.GetLockFilePath(), data, 0644))
	// As a reader sees it
	lock, err = daemon.ReadLockFile()
	require.NoError(t, err)
	return lock
}

// heldLockFile writes the lock file of a daemon which is held: the test process
// stands in for its process, a server of the test answers its health check with
// status, and the daemon started a while ago. A process which may be the daemon,
// hung
func heldLockFile(t *testing.T, status int) *daemon.LockFile {
	t.Helper()
	return agedLockFileOf(t, os.Getpid(),
		testinghelpers.PortOfDaemonStandingIn(t, testinghelpers.DaemonStandingIn(t, status)))
}

// binaryToStart makes a detached start find a script of the test in place of the
// binary it would fork, and gives the script. The script leaves its arguments next
// to itself when it runs: a start which was to fork nothing must leave none there.
// The binary a detached start really forks is the one the process runs: the test
// binary in a test, which would run its tests again as the daemon
func binaryToStart(t *testing.T) string {
	t.Helper()
	binary := fakeCommandPath(t, "gorev")
	fakeCommand(t, binary, 1)

	previous := executable
	executable = func() (string, error) { return binary, nil }
	t.Cleanup(func() { executable = previous })
	return binary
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

// TestStopDaemonSignalsOnlyTheDaemonOfTheLock pins, end to end, that daemon-stop
// signals the process of the lock only when it is known to be the daemon (the rule
// is that of daemon.LockFile.ProcessToSignal): the daemon answers at the address of
// the lock and names that process, or is of an older version which names none, and a
// process which is not known to be the daemon is left as it was. The command
// signalled whatever process the lock file named, and killed it after the wait: the
// PID of a daemon which crashed, given since to another process
func TestStopDaemonSignalsOnlyTheDaemonOfTheLock(t *testing.T) {
	// The daemon which ends here is `sleep`, sent a signal: Windows has neither,
	// and TestStopDaemonEndsTheProcessAtOnce keeps the rule there
	if runtime.GOOS == "windows" {
		t.Skip("a daemon which ends on its signal needs a signal")
	}
	// The lock file of the daemon lives under the home directory: not under the real one
	testinghelpers.UseTempHome(t)
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = daemon.RemoveLockFile() })

	// stopped stops the child through the lock of a daemon which answers as standing
	// does, and fails unless the child ended
	stopped := func(t *testing.T, child *exec.Cmd, standing *httptest.Server) {
		t.Helper()
		lock := agedLockFileOf(t, child.Process.Pid, testinghelpers.PortOfDaemonStandingIn(t, standing))

		var out bytes.Buffer
		require.NoError(t, stopDaemon(&out, lock, 5*time.Second))
		assert.Contains(t, out.String(), i18n.T("cli.daemonStopped"))
	}

	t.Run("the daemon answers with the PID of the lock", func(t *testing.T) {
		child := startChild(t, false)
		stopped(t, child, testinghelpers.DaemonStandingInAs(t, child.Process.Pid))
	})

	t.Run("a daemon of an older version answers, naming no process", func(t *testing.T) {
		child := startChild(t, false)
		// The health check of v0.18.0 named no process. A client of a newer version
		// meets such a daemon between its upgrade and the restart of the daemon
		stopped(t, child, testinghelpers.DaemonStandingInWith(t, `{"status":"healthy","version":"0.18.0","uptime":42}`))
	})

	t.Run("a process which is not known to be the daemon", func(t *testing.T) {
		child := startChild(t, false)
		lock := agedLockFileOf(t, child.Process.Pid, testinghelpers.FreePort(t))

		testinghelpers.InTheLanguages(t, func(t *testing.T) {
			var out bytes.Buffer
			err := stopDaemon(&out, lock, 5*time.Second)

			assert.EqualError(t, err, i18n.T("error.daemonNotKnown", map[string]interface{}{"PID": lock.PID, "URL": lock.DaemonURL}))
			assert.Empty(t, out.String(), "nothing was written about a stop")
		})
		assert.NoError(t, child.Process.Signal(syscall.Signal(0)), "the process was left as it was")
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
