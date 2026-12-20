package main

import (
	"bufio"
	"bytes"
	"io"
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
				require.NoError(t, writeDetachedDaemon(&out, 4242, "http://localhost:5082", "local"))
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
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
				}))
				defer server.Close()
				port := strings.TrimPrefix(server.URL, "http://127.0.0.1:")
				require.NoError(t, daemon.CreateLockFile(os.Getpid(), port, "v0.18.0"))
				t.Cleanup(func() { _ = daemon.RemoveLockFile() })
				lock, err := daemon.ReadLockFile()
				require.NoError(t, err)

				var out bytes.Buffer
				require.NoError(t, writeDaemonStatus(&out))

				lines := strings.Split(out.String(), "\n")
				require.Len(t, lines, 9, out.String())
				assert.Equal(t, i18n.T("cli.daemonStatusRunning"), lines[0])
				assert.Equal(t, "   "+i18n.T("display.pid", map[string]interface{}{"PID": os.Getpid()}), lines[1])
				assert.Equal(t, "   "+i18n.T("display.url", map[string]interface{}{"URL": lock.DaemonURL}), lines[2])
				assert.Equal(t, "   "+i18n.T("display.port", map[string]interface{}{"Port": port}), lines[3])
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

			t.Run("stop a daemon that ends on its signal", func(t *testing.T) {
				child := startChild(t, false)
				lock := lockFileOf(t, child.Process.Pid)
				t.Cleanup(func() { _ = daemon.RemoveLockFile() })

				var out bytes.Buffer
				require.NoError(t, stopDaemon(&out, lock, 5*time.Second))
				assert.Equal(t,
					i18n.T("cli.daemonStopping", map[string]interface{}{"PID": child.Process.Pid})+"\n"+
						i18n.T("cli.daemonStopped")+"\n", out.String())
			})

			t.Run("stop a daemon that ignores its signal", func(t *testing.T) {
				child := startChild(t, true)
				lock := lockFileOf(t, child.Process.Pid)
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

// lockFileOf writes the lock file of a daemon whose process is pid
func lockFileOf(t *testing.T, pid int) *daemon.LockFile {
	t.Helper()
	require.NoError(t, daemon.CreateLockFile(pid, "5082", "v0.18.0"))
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
