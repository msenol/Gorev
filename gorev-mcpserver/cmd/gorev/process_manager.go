package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/daemon"
	"github.com/msenol/gorev/internal/i18n"
)

// getOrStartDaemon detects existing daemon or starts a new one based on connection mode
// Connection mode can be: auto (default), local, docker, remote
// This is used by MCP proxy and other clients to ensure daemon is running
func getOrStartDaemon() (string, error) {
	// Check for existing daemon first (fast path). One which is still starting is
	// given the time to answer: it is the daemon to use, in place of a second one
	lock, err := daemon.GetDaemonInfo()
	if err == nil {
		if daemon.WaitForDaemon(lock.DaemonURL, daemon.DaemonStartWait) == nil {
			log.Printf("✅ Using existing daemon: %s (PID: %d)", lock.DaemonURL, lock.PID)
			return lock.DaemonURL, nil
		}
		log.Printf("The daemon at %s does not answer: starting one", lock.DaemonURL)
	}

	startLocal := handleLocalMode
	var held *daemon.HeldError
	if errors.As(err, &held) {
		// A daemon started on this machine now could not claim the lock file: the
		// reason of the one look at it is the answer. The remote and docker modes
		// start a daemon elsewhere, which still can
		startLocal = func() (string, error) { return "", held }
	}

	// Get connection mode from environment
	mode := getConnectionMode()

	switch mode {
	case "remote":
		return handleRemoteMode()
	case "docker":
		return handleDockerMode()
	case "local":
		return startLocal()
	case "auto":
		fallthrough
	default:
		return handleAutoMode(handleLocalMode)
	}
}

// getConnectionMode returns the connection mode from environment variable
func getConnectionMode() string {
	// Check GOREV_MCP_CONNECTION_MODE env var first
	if mode := getEnvDefault("GOREV_MCP_CONNECTION_MODE", ""); mode != "" {
		return mode
	}
	// Default to auto
	return "auto"
}

// handleRemoteMode tries to connect to a remote daemon
func handleRemoteMode() (string, error) {
	daemonURL := daemon.APIURL(apiPort())

	log.Printf("🔍 Trying remote daemon: %s", daemonURL)

	if daemon.IsDaemonHealthy(daemonURL) {
		log.Printf("✅ Remote daemon is healthy: %s", daemonURL)
		return daemonURL, nil
	}

	return "", errors.New(i18n.T("error.remoteDaemonInaccessible", map[string]interface{}{"URL": daemonURL}))
}

// handleDockerMode starts docker container
func handleDockerMode() (string, error) {
	composeFile := getEnvDefault("GOREV_DOCKER_COMPOSE_FILE", "./docker-compose.yml")

	log.Printf("🐳 Starting Gorev with Docker (compose: %s)...", composeFile)

	cmd := exec.Command("docker-compose", "-f", composeFile, "up", "-d")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %w\n%s", i18n.T("error.dockerComposeFailed"), err,
			i18n.T("messages.commandOutput", map[string]interface{}{"Output": string(output)}))
	}

	daemonURL := localDaemonURL()
	if err := daemon.WaitForDaemon(daemonURL, 30*time.Second); err != nil {
		return "", fmt.Errorf("%s: %w", i18n.T("error.dockerDaemonStartFailed"), err)
	}

	log.Printf("✅ Docker daemon started: %s", daemonURL)
	return daemonURL, nil
}

// handleLocalMode starts local gorev binary
func handleLocalMode() (string, error) {
	serverPath := getEnvDefault("GOREV_SERVER_PATH", "")
	if serverPath == "" {
		// Try to find in PATH
		serverPath = "gorev"
	}

	log.Printf("📦 Starting local daemon from: %s", serverPath)

	// A daemon which refuses to start says why in what it prints
	output, err := exec.Command(serverPath, "daemon", "--detach", "--port", apiPort()).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %w%s", i18n.T("error.localDaemonStartFailed"), err, whyALocalStartFailed(err, output))
	}

	daemonURL := localDaemonURL()
	if err := daemon.WaitForDaemon(daemonURL, 15*time.Second); err != nil {
		return "", fmt.Errorf("%s: %w", i18n.T("error.localDaemonStartFailed"), err)
	}

	log.Printf("✅ Local daemon started: %s", daemonURL)
	return daemonURL, nil
}

// whyALocalStartFailed completes the failure of a local start with what says why:
// the hint to install gorev when the binary is not there, else what the daemon
// printed, when it printed something
func whyALocalStartFailed(err error, output []byte) string {
	switch {
	case binaryNotFound(err):
		return ". " + i18n.T("messages.installGorevHint")
	case len(output) > 0:
		return "\n" + i18n.T("messages.commandOutput", map[string]interface{}{"Output": string(output)})
	}
	return ""
}

// binaryNotFound says whether a command which could not start did so because its
// binary is not there: neither at the path given nor on PATH
func binaryNotFound(err error) bool {
	return errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist)
}

// handleAutoMode tries auto-detection and best effort. A daemon on this machine is
// the last resort: startLocal starts it
func handleAutoMode(startLocal func() (string, error)) (string, error) {
	// 1. The remote mode, when GOREV_API_HOST names a daemon on another machine
	if daemon.IsAnotherMachine(daemon.APIHost()) {
		return handleRemoteMode()
	}

	// 2. Try docker if docker-compose.yml exists
	if _, err := exec.LookPath("docker-compose"); err == nil {
		if _, err := os.Stat("./docker-compose.yml"); err == nil {
			log.Printf("📄 Found docker-compose.yml, trying Docker mode...")
			if daemonURL, err := handleDockerMode(); err == nil {
				return daemonURL, nil
			}
		}
	}

	// 3. Try local binary
	log.Printf("🔍 Trying local mode...")
	return startLocal()
}

// getEnvDefault returns environment variable or default value
func getEnvDefault(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}

// apiPort gives the port of the daemon: GOREV_API_PORT, else the default of the
// server. The commands that start the server take it as the default of their port
// flag
func apiPort() string {
	return getEnvDefault("GOREV_API_PORT", constants.DefaultAPIPort)
}

// localDaemonURL gives the URL of a daemon that runs on this machine: the
// address GOREV_API_HOST names, unless it names every interface
func localDaemonURL() string {
	return daemon.APIURL(apiPort())
}
