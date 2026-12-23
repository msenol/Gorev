package daemon

import (
	"encoding/json"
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

// PIDOfDaemonAt asks the daemon at daemonURL for the process it runs in. The second
// answer is false when nothing answers there, or when what answers is not a daemon
// of this server: another process may listen where a daemon did. The answer is what
// tells a daemon which answers from a process which only carries the PID of one
func PIDOfDaemonAt(daemonURL string) (int, bool) {
	client := &http.Client{
		Timeout: 2 * time.Second,
	}

	resp, err := client.Get(daemonURL + "/api/health")
	if err != nil {
		return 0, false
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	var health struct {
		PID int `json:"pid"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&health) != nil || health.PID <= 0 {
		return 0, false
	}
	return health.PID, true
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
