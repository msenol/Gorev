package daemon

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/msenol/gorev/internal/i18n"
)

// IsDaemonHealthy checks if daemon at given URL is responding to health checks
func IsDaemonHealthy(daemonURL string) bool {
	client := &http.Client{
		Timeout: 2 * time.Second,
	}

	resp, err := client.Get(daemonURL + "/api/health")
	if err != nil {
		return false
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	return resp.StatusCode == http.StatusOK
}

// WaitForDaemon waits for daemon to be ready at given URL with timeout. The
// error says how long it waited, in the language of the process
func WaitForDaemon(daemonURL string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		if IsDaemonHealthy(daemonURL) {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	return errors.New(i18n.T("error.daemonReadyTimeout", map[string]interface{}{"Timeout": timeout}))
}

// GetDaemonInfo returns daemon information if running, or an error that says
// why none does, in the language of the process: no lock file could be read,
// the lock file is stale (its process is gone) or the daemon fails its health
// check. A stale lock file and the lock file of an unhealthy daemon are removed
// on the way. A daemon which was started a moment ago counts as running before
// it answers (see LockFile.IsRunning)
func GetDaemonInfo() (*LockFile, error) {
	lock, err := ReadLockFile()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.lockFileReadFailed"), err)
	}

	// Verify process is running
	if !IsProcessRunning(lock.PID) {
		// Stale lock file
		if err := RemoveLockFile(); err != nil {
			return nil, fmt.Errorf("%s: %w", i18n.T("error.staleLockFileRemoveFailed", map[string]interface{}{"PID": lock.PID}), err)
		}
		return nil, errors.New(i18n.T("error.staleLockFileFound", map[string]interface{}{"PID": lock.PID}))
	}

	// Verify daemon is healthy, or was started a moment ago: its process was
	// found above
	if !lock.answeringOrStarting() {
		// Process running but daemon unhealthy
		if err := RemoveLockFile(); err != nil {
			return nil, fmt.Errorf("%s: %w", i18n.T("error.unhealthyDaemonLockRemoveFailed", map[string]interface{}{"URL": lock.DaemonURL}), err)
		}
		return nil, errors.New(i18n.T("error.daemonUnhealthy", map[string]interface{}{"URL": lock.DaemonURL}))
	}

	return lock, nil
}
