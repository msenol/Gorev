package daemon

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"syscall"
	"time"

	"github.com/msenol/gorev/internal/i18n"
)

// healthClient asks a daemon for its health check. It gives up after two seconds
var healthClient = &http.Client{Timeout: 2 * time.Second}

// lockClient asks the daemon which a lock file names for its health check, and
// gives up after two seconds too. It reaches that daemon itself: through no proxy
// of the environment and behind no redirect. What answers at the address of a lock
// file says which daemon it is, and a connection refused there says that nothing
// listens: a proxy in between would answer for another
var lockClient = &http.Client{
	Timeout:       2 * time.Second,
	Transport:     &http.Transport{},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// health is what answered the health check of a daemon
type health struct {
	// Answered says whether the check succeeded: a daemon answered there
	Answered bool
	// PID is the process the daemon runs in. It is zero when the answer names
	// none: a daemon of an older version does not
	PID int `json:"pid"`
	// Refused says of a request which failed that its connection was refused:
	// nothing listens at the address. Where the check fails otherwise, something
	// may take connections there without answering
	Refused bool
}

// askHealth makes one request, through client, to the health check of the daemon
// at daemonURL and gives what answered. Where nothing answers, or what answers
// fails the check, the health is not Answered
func askHealth(client *http.Client, daemonURL string) health {
	response, err := client.Get(daemonURL + "/api/health")
	if err != nil {
		return health{Refused: errors.Is(err, syscall.ECONNREFUSED)}
	}
	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode != http.StatusOK {
		return health{}
	}
	var answered health
	// An answer which names no process, or is no JSON, leaves the process at zero
	_ = json.NewDecoder(response.Body).Decode(&answered)
	answered.Answered = true
	return answered
}

// IsDaemonHealthy checks if daemon at given URL is responding to health checks
func IsDaemonHealthy(daemonURL string) bool {
	return askHealth(healthClient, daemonURL).Answered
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
// the lock file is stale (its process is gone), another daemon answers at its
// address, or the daemon does not answer. A stale lock file and one at whose
// address another daemon answers are removed on the way. The lock file of a
// process which runs and answers nothing is kept, since nothing proves that the
// process is not the daemon; a start decides about that file itself (see
// LockFile.look). A daemon which was started a moment ago counts as running
// before it answers
func GetDaemonInfo() (*LockFile, error) {
	lock, err := ReadLockFile()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.lockFileReadFailed"), err)
	}

	looked := lock.look()
	// The daemon is healthy, or was started a moment ago: its process was found
	// by the look
	if looked.state.running() {
		return lock, nil
	}

	// The process of the lock runs and nothing answers there. Nothing proves
	// that it is not the daemon: its lock file is kept
	switch looked.state {
	case lockHeld:
		return nil, &HeldError{Held: lock}
	case lockAbandoned:
		return nil, errors.New(i18n.T("error.daemonAbandoned", map[string]interface{}{"URL": lock.DaemonURL, "PID": lock.PID}))
	}

	// The lock file names no daemon which could answer there: it gives way
	if err := RemoveLockFile(); err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.staleLockFileRemoveFailed", map[string]interface{}{"PID": lock.PID}), err)
	}
	if looked.state == lockReplaced {
		return nil, errors.New(i18n.T("error.lockFileNamesAnotherProcess", map[string]interface{}{
			"URL": lock.DaemonURL, "PID": looked.answering, "Locked": lock.PID,
		}))
	}
	return nil, errors.New(i18n.T("error.staleLockFileFound", map[string]interface{}{"PID": lock.PID}))
}
