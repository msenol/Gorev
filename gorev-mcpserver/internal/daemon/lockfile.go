package daemon

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/msenol/gorev/internal/atomicfile"
	"github.com/msenol/gorev/internal/homedir"
	"github.com/msenol/gorev/internal/i18n"
)

// LockFile represents the daemon process lock file structure
type LockFile struct {
	PID       int       `json:"pid"`
	Port      string    `json:"port"`
	StartTime time.Time `json:"start_time"`
	DaemonURL string    `json:"daemon_url"`
	Version   string    `json:"version"`
}

// DaemonStartWait is how long a daemon is given to answer after its lock file
// is written: one which was written less than this ago counts as running
const DaemonStartWait = 10 * time.Second

// IsRunning says whether the lock file names a daemon which runs: its process
// is there, and it answers or was written too recently to have to
func (l *LockFile) IsRunning() bool {
	return IsProcessRunning(l.PID) && l.answeringOrStarting()
}

// answeringOrStarting says whether the daemon of the lock file answers, or was
// started too recently to have to
func (l *LockFile) answeringOrStarting() bool {
	return time.Since(l.StartTime) < DaemonStartWait || IsDaemonHealthy(l.DaemonURL)
}

// RunningError says that a daemon runs under the home directory already, at the
// address its lock file names. Running is that lock file
type RunningError struct {
	Running *LockFile
}

func (e *RunningError) Error() string {
	return i18n.T("error.daemonAlreadyRunning", map[string]interface{}{"URL": e.Running.DaemonURL})
}

// GetLockFilePath returns the absolute path to the daemon lock file
func GetLockFilePath() string {
	return filepath.Join(homedir.DaemonDir(), ".lock")
}

// lockWriteWait is how long a claim waits for a lock file which was written a
// moment ago and is not whole yet
const lockWriteWait = 2 * time.Second

// CreateLockFile claims the lock file for the daemon process. One daemon runs
// under a home directory: a lock file which names a daemon which runs is left
// as it is, and the claim fails with a *RunningError. One which names no daemon
// gives way. The claim is exclusive, so that of two daemons which start at once
// only one succeeds. The other errors name the step that failed in the language
// of the process and keep the cause
func CreateLockFile(pid int, port, version string) error {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(GetLockFilePath()), 0755); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.lockDirCreateFailed"), err)
	}

	lock := LockFile{
		PID:       pid,
		Port:      port,
		StartTime: time.Now(),
		DaemonURL: APIURL(port),
		Version:   version,
	}

	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.lockFileMarshalFailed"), err)
	}

	if err := claimLockFile(data); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.lockFileWriteFailed"), err)
	}

	return nil
}

// claimLockFile puts data in the lock file unless the file there names a daemon
// which runs. The file appears whole or not at all, so that no process reads a
// part of it. A file which is no lock file was written a moment ago by a server
// of an older version, which is still writing it, or names nothing: the first is
// given time to be whole, the second gives way like the lock of a daemon which
// is gone
func claimLockFile(data []byte) error {
	lockPath := GetLockFilePath()
	deadline := time.Now().Add(lockWriteWait)
	for gaveWay := 0; ; {
		err := atomicfile.CreateExclusive(lockPath, data, 0644)
		if err == nil {
			return nil
		}
		if !errors.Is(err, os.ErrExist) {
			return err
		}

		info, statErr := os.Stat(lockPath)
		if statErr != nil {
			// Gone already: the claim starts again, and stays exclusive. It gives
			// up when the file has had the time to be written
			if time.Now().After(deadline) {
				return err
			}
			continue
		}
		if !info.Mode().IsRegular() {
			// No file to give way: the write says what is there
			return os.WriteFile(lockPath, data, 0644)
		}

		running, readErr := ReadLockFile()
		switch {
		case readErr != nil && time.Since(info.ModTime()) < lockWriteWait && time.Now().Before(deadline):
			// Written a moment ago and not whole yet
			time.Sleep(lockWriteWait / 40)
			continue
		case readErr == nil && running.IsRunning():
			return &RunningError{Running: running}
		}
		if gaveWay++; gaveWay > 2 {
			return err
		}
		if err := os.Remove(lockPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
}

// ReadLockFile reads and parses the daemon lock file. A lock file that is not
// there, one that cannot be read and one that cannot be parsed are told apart
// by the message, in the language of the process; the two latter keep the cause
func ReadLockFile() (*LockFile, error) {
	lockPath := GetLockFilePath()

	data, err := os.ReadFile(lockPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.New(i18n.T("error.lockFileNotFound"))
		}
		return nil, fmt.Errorf("%s: %w", i18n.T("error.lockFileReadFailed"), err)
	}

	var lock LockFile
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.lockFileParseFailed"), err)
	}

	return &lock, nil
}

// IsProcessRunning checks if a process with given PID is running
func IsProcessRunning(pid int) bool {
	// Try to send signal 0 (no-op signal) to check if process exists
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// On Unix systems, FindProcess always succeeds, so we need to send a signal
	err = process.Signal(syscall.Signal(0))
	if err == nil {
		return true
	}

	// Process doesn't exist or we don't have permission
	return false
}

// RemoveLockFile removes the daemon lock file; one that is not there is no error
func RemoveLockFile() error {
	lockPath := GetLockFilePath()
	if err := os.Remove(lockPath); err != nil {
		if os.IsNotExist(err) {
			return nil // Already removed
		}
		return fmt.Errorf("%s: %w", i18n.T("error.lockFileRemoveFailed"), err)
	}
	return nil
}

// UpdateLastAccess updates the lock file's start time (can be used for heartbeat)
func UpdateLastAccess() error {
	lock, err := ReadLockFile()
	if err != nil {
		return err
	}

	// Update start time to current time (acts as "last seen" timestamp)
	lock.StartTime = time.Now()

	lockPath := GetLockFilePath()
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.lockFileMarshalFailed"), err)
	}

	if err := os.WriteFile(lockPath, data, 0644); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.lockFileUpdateFailed"), err)
	}

	return nil
}
