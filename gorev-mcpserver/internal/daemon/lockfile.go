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

// lockState is what a look at a lock file found about the daemon it names, see
// LockFile.look
type lockState int

const (
	// The process of the lock is gone
	lockGone lockState = iota
	// The lock was written a moment ago: too recently to tell
	lockStarting
	// The daemon answers at the address of the lock and names the process of the
	// lock, or no process, as a daemon of an older version does
	lockRunning
	// Another daemon answers at the address of the lock
	lockReplaced
	// The process is there and nothing answers, while something may be taking
	// connections at the address: the daemon may be hung
	lockHeld
	// The process is there and nothing answers, and nothing listens at the
	// address: no daemon serves there
	lockAbandoned
)

// running says whether a look found a daemon which runs
func (s lockState) running() bool {
	return s == lockStarting || s == lockRunning
}

// lockLook is what a look at a lock file found
type lockLook struct {
	state lockState

	// answering is the process which answers at the address of the lock, when
	// another daemon does
	answering int
}

// look says what became of the daemon a lock file names, from its process and
// from what answers at its address. Every reader of a lock file goes by it. A
// lock file can name the PID of a daemon which crashed, given since to another
// process: what answers names the process of the lock, or no process as a
// daemon of an older version does
func (l *LockFile) look() lockLook {
	if !IsProcessRunning(l.PID) {
		return lockLook{state: lockGone}
	}
	// Written a moment ago: too recently for another process to have taken the PID
	// of a daemon which is gone
	if l.starting() {
		return lockLook{state: lockStarting}
	}

	answered := askHealth(lockClient, l.DaemonURL)
	switch {
	case !answered.Answered && answered.Refused:
		return lockLook{state: lockAbandoned}
	case !answered.Answered:
		return lockLook{state: lockHeld}
	case answered.PID != 0 && answered.PID != l.PID:
		return lockLook{state: lockReplaced, answering: answered.PID}
	}
	return lockLook{state: lockRunning}
}

// starting says whether the lock file was written too recently for the daemon it
// names to have had to answer
func (l *LockFile) starting() bool {
	return time.Since(l.StartTime) < DaemonStartWait
}

// ProcessToSignal gives the process of the lock file when it is known to be the
// daemon the lock tells of, which is what a signal needs: the daemon answers at the
// address of the lock and names that process, or is of an older version which names
// none, or the lock was written a moment ago, too recently for another process to
// have taken the PID of a daemon which is gone. Otherwise nothing is given, and the
// error says why, in the language of the process: the process of the lock is gone,
// another daemon answers at the address of the lock, or nothing does
func (l *LockFile) ProcessToSignal() (*os.Process, error) {
	looked := l.look()
	if !looked.state.running() {
		switch looked.state {
		case lockGone:
			return nil, errors.New(i18n.T("error.staleLockFileFound", map[string]interface{}{"PID": l.PID}))
		case lockReplaced:
			return nil, errors.New(i18n.T("error.daemonIsAnotherProcess", map[string]interface{}{
				"URL": l.DaemonURL, "PID": looked.answering, "Locked": l.PID,
			}))
		default:
			// lockHeld, lockAbandoned
			return nil, errors.New(i18n.T("error.daemonNotKnown", map[string]interface{}{"PID": l.PID, "URL": l.DaemonURL}))
		}
	}
	process, err := os.FindProcess(l.PID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.daemonProcessNotFound"), err)
	}
	return process, nil
}

// lockRefusal is a refusal to claim the lock file, because a daemon may be running
// under the home directory. The message of a refusal is the answer to give as it is
type lockRefusal interface {
	refusedLock()
}

// RunningError says that a daemon runs under the home directory already, at the
// address its lock file names. Running is that lock file
type RunningError struct {
	Running *LockFile
}

func (e *RunningError) Error() string {
	return i18n.T("error.daemonAlreadyRunning", map[string]interface{}{"URL": e.Running.DaemonURL})
}

func (e *RunningError) refusedLock() {}

// HeldError says that the lock file is held by a process which may be the daemon,
// hung: it runs and answers nothing at the address of the lock, where something
// takes connections. A start could not claim the file. Held is that lock file
type HeldError struct {
	Held *LockFile
}

func (e *HeldError) Error() string {
	return i18n.T("error.daemonHeld", map[string]interface{}{"URL": e.Held.DaemonURL, "PID": e.Held.PID})
}

func (e *HeldError) refusedLock() {}

// GetLockFilePath returns the absolute path to the daemon lock file
func GetLockFilePath() string {
	return filepath.Join(homedir.DaemonDir(), ".lock")
}

// lockWriteWait is how long a claim waits for a lock file which was written a
// moment ago and is not whole yet
const lockWriteWait = 2 * time.Second

// CreateLockFile claims the lock file for the daemon process. One daemon runs
// under a home directory: a lock file which names a daemon which runs is left
// as it is, and the claim fails with a *RunningError. So is one held by a
// process which may be the daemon, hung, and the claim fails with a *HeldError.
// One which names no daemon which could answer at its address gives way: its
// process is gone, another daemon answers there, or nothing listens there. The
// claim is exclusive, so that of two daemons which start at once only one
// succeeds. The other errors name the step that failed in the language of the
// process and keep the cause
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
		// A daemon runs under the home directory, or a process which may be the
		// daemon holds the lock file: the refusal is the answer as it is
		var refusal lockRefusal
		if errors.As(err, &refusal) {
			return err
		}
		return fmt.Errorf("%s: %w", i18n.T("error.lockFileWriteFailed"), err)
	}

	return nil
}

// claimLockFile puts data in the lock file unless the file there names a daemon
// which runs, or is held by a process which may be the daemon. The file appears
// whole or not at all, so that no process reads a part of it. A file which is no
// lock file was written a moment ago by a server of an older version, which is
// still writing it, or names nothing: the first is given time to be whole, the
// second gives way like the lock of a daemon which is gone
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
		if readErr != nil && time.Since(info.ModTime()) < lockWriteWait && time.Now().Before(deadline) {
			// Written a moment ago and not whole yet
			time.Sleep(lockWriteWait / 40)
			continue
		}
		if readErr == nil {
			looked := running.look()
			switch {
			case looked.state.running():
				return &RunningError{Running: running}
			case looked.state == lockHeld:
				return &HeldError{Held: running}
			}
			// Gone, replaced or abandoned: the lock file gives way
		}
		if gaveWay++; gaveWay > 2 {
			return err
		}
		if err := os.Remove(lockPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
}

// lockFileNotFound is the error of a read of a lock file which is not there. It
// says so in the language of the process, and is an os.ErrNotExist all the same:
// which tells it from a lock file which is there and cannot be read
type lockFileNotFound struct{}

func (lockFileNotFound) Error() string { return i18n.T("error.lockFileNotFound") }

func (lockFileNotFound) Unwrap() error { return os.ErrNotExist }

// ReadLockFile reads and parses the daemon lock file. A lock file that is not
// there, one that cannot be read and one that cannot be parsed are told apart
// by the message, in the language of the process; the two latter keep the cause
func ReadLockFile() (*LockFile, error) {
	lockPath := GetLockFilePath()

	data, err := os.ReadFile(lockPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, lockFileNotFound{}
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

// ReleaseLockFile removes the daemon lock file when it names the process which
// ends: a daemon releases its own lock, and leaves the lock of a daemon which took
// over while it ran. A lock file that is not there is no error. One which is there
// and cannot be read, or is no lock file, names no process: it may be the lock of
// another daemon, so it is left as it is and the error of the read is given
func ReleaseLockFile(pid int) error {
	lock, err := ReadLockFile()
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if lock.PID != pid {
		return nil
	}
	return RemoveLockFile()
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
