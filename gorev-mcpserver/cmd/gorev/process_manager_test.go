package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/msenol/gorev/internal/daemon"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeCommand writes a script that prints how it was called, writes its arguments
// down next to itself in a file of its name and ".args", and exits with the code given
func fakeCommand(t testing.TB, path string, exitCode int) {
	t.Helper()
	script := "#!/bin/sh\nprintf '%s\\n' \"$0 $*\"\nprintf '%s\\n' \"$*\" > \"$0.args\"\nexit " + strconv.Itoa(exitCode) + "\n"
	require.NoError(t, os.WriteFile(path, []byte(script), 0755))
}

// calledWith returns the arguments the script of fakeCommand was called with last
func calledWith(t testing.TB, path string) string {
	t.Helper()
	args, err := os.ReadFile(path + ".args")
	require.NoError(t, err)
	return strings.TrimSpace(string(args))
}

// TestDockerModeNamesAFailingCompose pins that the docker mode runs the compose
// file of the environment as "docker compose", the subcommand current Docker
// ships, and names a compose that fails with its output, in both languages. A
// script stands in for docker, so nothing is started; the separate
// docker-compose binary current Docker no longer installs was what ran here
func TestDockerModeNamesAFailingCompose(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	compose := fakeCommandPath(t, "docker")
	fakeCommand(t, compose, 3)
	t.Setenv("GOREV_DOCKER_COMPOSE_FILE", "/nowhere/docker-compose.yml")

	for _, lang := range []string{"en", "tr"} {
		require.NoError(t, i18n.SetLanguage(lang))
		_, err := handleDockerMode()
		assert.EqualError(t, err, i18n.T("error.dockerComposeFailed")+": exit status 3\n"+
			i18n.T("messages.commandOutput", map[string]interface{}{"Output": compose + " compose -f /nowhere/docker-compose.yml up -d\n"}), lang)
	}
	assert.Equal(t, "compose -f /nowhere/docker-compose.yml up -d", calledWith(t, compose))
}

// TestLocalModeNamesADaemonWhichRefusedToStart pins that the local mode runs the
// binary of the environment as a detached daemon on the port of the REST API, and
// names a binary which fails with what it printed, as the docker mode does: what
// the daemon said was thrown away, and the hint to install gorev took its place.
// That hint is for a binary which is not there. A script stands in for the binary,
// so no daemon is started
func TestLocalModeNamesADaemonWhichRefusedToStart(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	server := fakeCommandPath(t, "gorev")
	fakeCommand(t, server, 1)
	t.Setenv("GOREV_SERVER_PATH", server)

	for _, lang := range []string{"en", "tr"} {
		require.NoError(t, i18n.SetLanguage(lang))
		_, err := handleLocalMode()
		assert.EqualError(t, err, i18n.T("error.localDaemonStartFailed")+": exit status 1\n"+
			i18n.T("messages.commandOutput", map[string]interface{}{"Output": server + " daemon --detach --port 5082\n"}), lang)
	}
	assert.Equal(t, "daemon --detach --port 5082", calledWith(t, server))

	t.Run("a binary which is not there", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "gorev")
		t.Setenv("GOREV_SERVER_PATH", missing)

		for _, lang := range []string{"en", "tr"} {
			require.NoError(t, i18n.SetLanguage(lang))
			_, err := handleLocalMode()
			assert.EqualError(t, err, i18n.T("error.localDaemonStartFailed")+": fork/exec "+missing+
				": no such file or directory. "+i18n.T("messages.installGorevHint"), lang)
		}
	})

	t.Run("a binary of no path, which PATH does not hold", func(t *testing.T) {
		t.Setenv("GOREV_SERVER_PATH", "gorev-no-such-binary")

		for _, lang := range []string{"en", "tr"} {
			require.NoError(t, i18n.SetLanguage(lang))
			_, err := handleLocalMode()
			assert.EqualError(t, err, i18n.T("error.localDaemonStartFailed")+
				`: exec: "gorev-no-such-binary": executable file not found in $PATH. `+i18n.T("messages.installGorevHint"), lang)
		}
	})
}

// TestLocalModeStartsTheDaemonOnThePortOfTheEnvironment pins that the local mode
// starts the daemon on GOREV_API_PORT. It started it on the default port whatever
// the variable said, although the remote mode already looked for it on the other one
func TestLocalModeStartsTheDaemonOnThePortOfTheEnvironment(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	server := fakeCommandPath(t, "gorev")
	fakeCommand(t, server, 1)
	t.Setenv("GOREV_SERVER_PATH", server)
	t.Setenv("GOREV_API_PORT", "8099")

	_, err := handleLocalMode()
	require.Error(t, err)
	assert.Equal(t, "daemon --detach --port 8099", calledWith(t, server))
}

// TestAutoModeFallsBackToTheLocalBinary pins the order of the automatic mode: a
// compose file in the directory is tried first, and when the compose fails the
// local binary follows. Its failure is the one reported. Scripts stand in for both
// commands, so nothing is started
func TestAutoModeFallsBackToTheLocalBinary(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	t.Setenv(daemon.EnvAPIHost, "localhost")
	t.Setenv("GOREV_DOCKER_COMPOSE_FILE", "")

	compose := fakeCommandPath(t, "docker")
	fakeCommand(t, compose, 1)
	server := fakeCommandPath(t, "gorev")
	fakeCommand(t, server, 1)
	t.Setenv("GOREV_SERVER_PATH", server)

	// Without a compose file in the directory the local binary is run at once
	testinghelpers.Chdir(t, t.TempDir())
	_, err := handleAutoMode(handleLocalMode)
	assert.Error(t, err)
	assert.NoFileExists(t, compose+".args", "docker compose was not run")

	// With one, the compose runs first
	testinghelpers.Chdir(t, t.TempDir())
	require.NoError(t, os.WriteFile("docker-compose.yml", []byte("services: {}\n"), 0644))
	for _, lang := range []string{"en", "tr"} {
		require.NoError(t, i18n.SetLanguage(lang))
		_, err := handleAutoMode(handleLocalMode)
		assert.EqualError(t, err, i18n.T("error.localDaemonStartFailed")+": exit status 1\n"+
			i18n.T("messages.commandOutput", map[string]interface{}{"Output": server + " daemon --detach --port 5082\n"}), lang)
	}
	assert.Equal(t, "compose -f ./docker-compose.yml up -d", calledWith(t, compose), "the compose file of the directory")
}

// TestAutoModeLooksForAnotherMachineOnlyWhenToldSo pins that the automatic mode
// starts a daemon on this machine for every value of GOREV_API_HOST which names
// one: nothing, localhost, the loopback interface and every interface. Only an
// address which names another machine goes to the remote mode. 127.0.0.1 and
// 0.0.0.0 went there: the daemon which runs on this machine was not looked for.
// A script stands in for the binary, and a server for the daemon it is told to start
func TestAutoModeLooksForAnotherMachineOnlyWhenToldSo(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	testinghelpers.Chdir(t, t.TempDir())
	t.Setenv("GOREV_DOCKER_COMPOSE_FILE", "")

	// A daemon which answers the health check on the port of the environment
	standingIn := testinghelpers.DaemonStandingIn(t, http.StatusOK)
	port := testinghelpers.PortOfDaemonStandingIn(t, standingIn)
	t.Setenv("GOREV_API_PORT", port)

	server := fakeCommandPath(t, "gorev")
	fakeCommand(t, server, 0)
	t.Setenv("GOREV_SERVER_PATH", server)

	tests := []struct {
		name string
		host string // GOREV_API_HOST
		url  string // the daemon the automatic mode ends with
	}{
		{"nothing names an address", "", "http://localhost:" + port},
		{"localhost", "localhost", "http://localhost:" + port},
		{"every interface", "0.0.0.0", "http://localhost:" + port},
		{"the loopback interface, named", "127.0.0.1", "http://127.0.0.1:" + port},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(daemon.EnvAPIHost, test.host)

			daemonURL, err := handleAutoMode(handleLocalMode)
			require.NoError(t, err, "the daemon of this machine is used")
			assert.Equal(t, test.url, daemonURL)
			assert.Equal(t, "daemon --detach --port "+port, calledWith(t, server), "the binary was run as a daemon")
		})
	}
}

// TestADaemonWhichIsStillStartingIsUsed pins that the daemon a client looks for
// is used when it was started a moment ago and does not answer yet: it is given
// the time to answer, and no second one is started. A script stands in for the
// binary, so no daemon is started
func TestADaemonWhichIsStillStartingIsUsed(t *testing.T) {
	// The lock file of the daemon lives under the home directory: not under the real one
	testinghelpers.UseTempHome(t)
	// The directory of the test holds no compose file: the automatic mode would go to the binary
	testinghelpers.Chdir(t, t.TempDir())
	server := fakeCommandPath(t, "gorev")
	fakeCommand(t, server, 0)
	t.Setenv("GOREV_SERVER_PATH", server)
	t.Setenv(daemon.EnvAPIHost, "localhost")

	// Sick at the first check, healthy at the next one
	var mu sync.Mutex
	checks := 0
	standing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		checks++
		status := http.StatusOK
		if checks == 1 {
			status = http.StatusServiceUnavailable
		}
		mu.Unlock()
		w.WriteHeader(status)
	}))
	defer standing.Close()
	port := strings.TrimPrefix(standing.URL, "http://127.0.0.1:")
	// The port a daemon would be waited for is the one of the daemon which stands here, never the default one
	t.Setenv("GOREV_API_PORT", port)
	// The test process stands in for the process of the daemon
	require.NoError(t, daemon.CreateLockFile(os.Getpid(), port, "v0.18.0"))

	daemonURL, err := getOrStartDaemon()

	require.NoError(t, err)
	assert.Equal(t, "http://localhost:"+port, daemonURL)
	assert.NoFileExists(t, server+".args", "no second daemon is started")
}

// TestTheProxyClientNamesTheLockWhichIsHeld pins that the client of the proxy
// does not start a daemon where the lock file is held by a process which may be
// the daemon, hung: it answers with the reason of the one look it takes at the
// lock file, in the language of the process. It went on to start one, which could
// not claim the lock file, and reported the failure of the binary and a hint to
// install. A script stands in for the binary, so nothing is started
func TestTheProxyClientNamesTheLockWhichIsHeld(t *testing.T) {
	// The lock file of the daemon lives under the home directory: not under the real one
	testinghelpers.UseTempHome(t)
	// The local mode: no docker is tried
	t.Setenv("GOREV_MCP_CONNECTION_MODE", "local")
	server := fakeCommandPath(t, "gorev")
	fakeCommand(t, server, 1)
	t.Setenv("GOREV_SERVER_PATH", server)

	// The daemon at the address of the lock fails its health check: every look at
	// the lock file asks it
	var asks atomic.Int32
	standing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asks.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(standing.Close)
	held := agedLockFileOf(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, standing))

	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		_, err := getOrStartDaemon()

		var refused *daemon.HeldError
		require.ErrorAs(t, err, &refused)
		assert.EqualError(t, err, i18n.T("error.daemonHeld", map[string]interface{}{"URL": held.DaemonURL, "PID": held.PID}))
		assert.Equal(t, int32(1), asks.Swap(0), "the lock file is looked at once")
		assert.NoFileExists(t, server+".args", "the binary was not run")
	})
}

// fakeCommandPath returns the path of a script of the name in a directory of its
// own, which the test puts first on the PATH: exec finds a command by its name
// there, while the path is also given to the handlers that take one
func fakeCommandPath(t testing.TB, name string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return filepath.Join(dir, name)
}
