package daemon

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// noPID is the PID of a process that does not exist: a lock file that names it
// is stale
const noPID = math.MaxInt32

// writeLockFile writes the lock file of a daemon whose process is pid and
// answers on port
func writeLockFile(t *testing.T, pid int, port string) *LockFile {
	t.Helper()
	require.NoError(t, CreateLockFile(pid, port, "v0.18.0"))
	lock, err := ReadLockFile()
	require.NoError(t, err)
	return lock
}

// ageLockFile puts the start time of the lock file back a while: the daemon it
// names has had the time to answer
func ageLockFile(t *testing.T) {
	t.Helper()
	lock, err := ReadLockFile()
	require.NoError(t, err)
	lock.StartTime = time.Now().Add(-2 * DaemonStartWait)
	data, err := json.MarshalIndent(lock, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(GetLockFilePath(), data, 0644))
}

// agedLockFile writes the lock file of a daemon whose process is pid, answers on
// port, and started a while ago: its process has had the time to answer, so the
// lock alone no longer vouches for it
func agedLockFile(t *testing.T, pid int, port string) *LockFile {
	t.Helper()
	writeLockFile(t, pid, port)
	ageLockFile(t)
	lock, err := ReadLockFile()
	require.NoError(t, err)
	return lock
}

// refuseLockDirectory makes the directory of the lock file refuse writes and
// removals, and puts its mode back when the test ends, so that the temporary
// directory can go
func refuseLockDirectory(t *testing.T) {
	t.Helper()
	dir := filepath.Dir(GetLockFilePath())
	require.NoError(t, os.Chmod(dir, 0555))
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })
}

// asOwner runs a check that needs the owner of a file to be refused a write or
// a removal: root is refused nothing, so the check is skipped where the test
// runs as root
func asOwner(check func(t *testing.T)) func(t *testing.T) {
	return func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root writes and removes whatever the mode of a file says")
		}
		check(t)
	}
}

// TestLockFileRoundTrip pins the lock file written, read back and removed
func TestLockFileRoundTrip(t *testing.T) {
	home := testinghelpers.UseTempHome(t)

	// The lock file lives under the home directory
	lockPath := filepath.Join(home, ".gorev-daemon", ".lock")
	assert.Equal(t, lockPath, GetLockFilePath())

	before := time.Now()
	require.NoError(t, CreateLockFile(4242, "5082", "v0.18.0"))

	lock, err := ReadLockFile()
	require.NoError(t, err)
	assert.Equal(t, 4242, lock.PID)
	assert.Equal(t, "5082", lock.Port)
	assert.Equal(t, "v0.18.0", lock.Version)
	assert.Equal(t, "http://localhost:5082", lock.DaemonURL)
	assert.False(t, lock.StartTime.Before(before))
	assert.False(t, lock.StartTime.After(time.Now()))

	// The file holds what was read back
	data, err := os.ReadFile(lockPath)
	require.NoError(t, err)
	var onDisk LockFile
	require.NoError(t, json.Unmarshal(data, &onDisk))
	assert.Equal(t, *lock, onDisk)

	// Removed, and removing again is no error
	require.NoError(t, RemoveLockFile())
	_, err = os.Stat(lockPath)
	assert.True(t, errors.Is(err, os.ErrNotExist), "%v", err)
	require.NoError(t, RemoveLockFile())
}

// TestTheLockFileNamesTheAddressOfTheServer pins the URL in the lock file: the
// one through which a client on the machine of the daemon reaches it. The address
// GOREV_API_HOST names it, unless it names every interface: a daemon which
// listens on all of them is reached through localhost. The URL was always the
// one of localhost, also for a daemon which was told to listen on one address
func TestTheLockFileNamesTheAddressOfTheServer(t *testing.T) {
	tests := []struct {
		name string
		host string // GOREV_API_HOST
		url  string
	}{
		{"nothing names an address", "", "http://localhost:5082"},
		{"every interface", "0.0.0.0", "http://localhost:5082"},
		{"every interface, IPv6", "::", "http://localhost:5082"},
		{"the loopback interface, named", "127.0.0.1", "http://127.0.0.1:5082"},
		{"the IPv6 loopback interface", "::1", "http://[::1]:5082"},
		{"one address of the machine", "192.168.10.5", "http://192.168.10.5:5082"},
		{"a name", "gorev.local", "http://gorev.local:5082"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			t.Setenv(EnvAPIHost, test.host)

			require.NoError(t, CreateLockFile(4242, "5082", "v0.18.0"))
			lock, err := ReadLockFile()
			require.NoError(t, err)
			assert.Equal(t, test.url, lock.DaemonURL)
			require.NoError(t, RemoveLockFile())
		})
	}
}

// TestGetLockFilePathWithoutHome pins where the lock file goes when the home
// directory is not known: under /tmp
func TestGetLockFilePathWithoutHome(t *testing.T) {
	// Every reader of the home directory treats an empty value as not set
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")

	assert.Equal(t, filepath.Join("/tmp", ".gorev-daemon", ".lock"), GetLockFilePath())
}

// TestCreateLockFileFailures pins how a lock file that cannot be made is named:
// the step that failed, in the language of the process, then its cause
func TestCreateLockFileFailures(t *testing.T) {
	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		t.Run("lock directory is a file", func(t *testing.T) {
			home := testinghelpers.UseTempHome(t)
			require.NoError(t, os.WriteFile(filepath.Join(home, ".gorev-daemon"), []byte("not a directory"), 0644))

			err := CreateLockFile(4242, "5082", "v0.18.0")

			assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.lockDirCreateFailed")), syscall.ENOTDIR), "%v", err)
		})

		t.Run("lock file is a directory", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			require.NoError(t, os.MkdirAll(GetLockFilePath(), 0755))

			err := CreateLockFile(4242, "5082", "v0.18.0")

			assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.lockFileWriteFailed")), syscall.EISDIR), "%v", err)
		})
	})
}

// TestReadLockFileFailures pins how a lock file that cannot be read is named,
// in the language of the process: one that is not there, one that cannot be
// read and one that is not JSON, the latter two with their cause
func TestReadLockFileFailures(t *testing.T) {
	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		t.Run("not there", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			lock, err := ReadLockFile()

			assert.Nil(t, lock)
			assert.EqualError(t, err, i18n.T("error.lockFileNotFound"))
			assert.ErrorIs(t, err, os.ErrNotExist, "the error says in any language what the look found")
			_, statErr := os.Stat(GetLockFilePath())
			assert.True(t, errors.Is(statErr, os.ErrNotExist), "nothing is written where nothing was read: %v", statErr)
		})

		t.Run("a directory", func(t *testing.T) {
			testinghelpers.UseTempHome(t)
			require.NoError(t, os.MkdirAll(GetLockFilePath(), 0755))

			_, err := ReadLockFile()

			assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.lockFileReadFailed")), syscall.EISDIR), "%v", err)
		})

		t.Run("not JSON", func(t *testing.T) {
			// A lock file written by hand: the directory of the lock file is made first
			testinghelpers.UseTempHome(t)
			require.NoError(t, os.MkdirAll(filepath.Dir(GetLockFilePath()), 0755))
			require.NoError(t, os.WriteFile(GetLockFilePath(), []byte("not a lock file"), 0644))

			_, err := ReadLockFile()

			var syntax *json.SyntaxError
			assert.True(t, errors.As(testinghelpers.CauseOf(t, err, i18n.T("error.lockFileParseFailed")), &syntax), "%v", err)
		})
	})
}

// TestRemoveLockFileFails pins that a lock file that cannot be removed is named
// in the language of the process, with its cause
func TestRemoveLockFileFails(t *testing.T) {
	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		testinghelpers.UseTempHome(t)

		// A directory that is not empty cannot be removed
		require.NoError(t, os.MkdirAll(filepath.Join(GetLockFilePath(), "held"), 0755))

		err := RemoveLockFile()

		assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.lockFileRemoveFailed")), syscall.ENOTEMPTY), "%v", err)
	})
}

// TestTheLockFileIsSeenWholeOrNotAtAll pins that a process which looks at the lock
// file while a daemon claims it finds all of it or none of it. The file was made
// first and written after it, and a process looking in between, a daemon which
// starts at the same moment or a daemon-status, found a file which was no lock
// file. The version of the lock is made large here, to give the looking process
// the time to catch a part of the file
func TestTheLockFileIsSeenWholeOrNotAtAll(t *testing.T) {
	testinghelpers.UseTempHome(t)
	lockPath := GetLockFilePath()
	require.NoError(t, os.MkdirAll(filepath.Dir(lockPath), 0755))
	// The file system of the test can make a file appear whole: it has hard links
	require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(lockPath), "one"), nil, 0644))
	require.NoError(t, os.Link(filepath.Join(filepath.Dir(lockPath), "one"), filepath.Join(filepath.Dir(lockPath), "two")))

	whole := LockFile{PID: os.Getpid(), Port: "5082", StartTime: time.Now(), DaemonURL: APIURL("5082"), Version: strings.Repeat("v", 32<<10<<10)}
	data, err := json.MarshalIndent(whole, "", "  ")
	require.NoError(t, err)

	// Another process, looking at the file until the claim is over
	var parts atomic.Int64
	stop := make(chan struct{})
	looked := make(chan struct{})
	go func() {
		defer close(looked)
		for {
			select {
			case <-stop:
				return
			default:
			}
			info, err := os.Stat(lockPath)
			if err == nil && info.Size() < int64(len(data)) {
				parts.Add(1)
			}
			// The claim writes on the disk: the look leaves it the processor
			time.Sleep(50 * time.Microsecond)
		}
	}()
	err = CreateLockFile(os.Getpid(), "5082", whole.Version)
	close(stop)
	<-looked

	require.NoError(t, err)
	assert.Zero(t, parts.Load(), "the looks which found a part of the lock file")

	stored, err := os.ReadFile(lockPath)
	require.NoError(t, err)
	var read LockFile
	require.NoError(t, json.Unmarshal(stored, &read))
	assert.Equal(t, whole.Version, read.Version)
	assert.Equal(t, whole.PID, read.PID)

	// No temporary file is left next to the lock
	entries, err := os.ReadDir(filepath.Dir(lockPath))
	require.NoError(t, err)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	assert.ElementsMatch(t, []string{"one", "two", ".lock"}, names)
}

// TestCreateLockFileLeavesTheLockOfADaemonWhichRuns pins that one daemon runs
// under a home directory: a second claim fails with a *RunningError which names
// the daemon, and its lock file stays as it was
func TestCreateLockFileLeavesTheLockOfADaemonWhichRuns(t *testing.T) {
	testinghelpers.UseTempHome(t)
	running := writeLockFile(t, os.Getpid(), "5082")
	before, err := os.ReadFile(GetLockFilePath())
	require.NoError(t, err)

	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		err := CreateLockFile(4242, "5083", "v0.18.0")

		var refused *RunningError
		require.ErrorAs(t, err, &refused)
		assert.Equal(t, running, refused.Running)
		// The refusal is the answer as it is: no step failed
		assert.EqualError(t, err, i18n.T("error.daemonAlreadyRunning", map[string]interface{}{"URL": running.DaemonURL}))
	})
	after, err := os.ReadFile(GetLockFilePath())
	require.NoError(t, err)
	assert.Equal(t, before, after, "the lock file of the daemon which runs is left as it was")
}

// TestCreateLockFileLeavesTheLockWhichIsHeld pins that the claim leaves the lock
// file of a process which may be the daemon, hung: its process runs, and
// something takes connections at the address of the lock without answering. The
// claim fails with a *HeldError which names the process. The claim gave way to
// it as to the lock of a daemon which is gone: the daemon which was started
// failed on the port the hung one keeps, and the hung daemon was left with no
// lock file
func TestCreateLockFileLeavesTheLockWhichIsHeld(t *testing.T) {
	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		for name, standing := range map[string]*httptest.Server{
			"something answers there without passing the health check": testinghelpers.DaemonStandingIn(t, http.StatusServiceUnavailable),
			"something takes connections there without answering":      silentStandingIn(t),
		} {
			t.Run(name, func(t *testing.T) {
				testinghelpers.UseTempHome(t)
				held := agedLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, standing))
				before, err := os.ReadFile(GetLockFilePath())
				require.NoError(t, err)

				err = CreateLockFile(4242, "5083", "v0.18.0")

				var refused *HeldError
				require.ErrorAs(t, err, &refused)
				assert.Equal(t, held, refused.Held)
				// The refusal is the answer as it is: no step failed
				assert.EqualError(t, err, i18n.T("error.daemonHeld", map[string]interface{}{"URL": held.DaemonURL, "PID": os.Getpid()}))
				after, err := os.ReadFile(GetLockFilePath())
				require.NoError(t, err)
				assert.Equal(t, before, after, "the lock file which is held is left as it was")
			})
		}
	})
}

// TestCreateLockFileTakesTheLockOfADaemonWhichIsGone pins that a lock file
// which names no daemon which could answer there gives way: one whose process is
// gone, one at whose address another daemon answers, one at whose address nothing
// listens, and one which is not a lock file
func TestCreateLockFileTakesTheLockOfADaemonWhichIsGone(t *testing.T) {
	t.Run("the process is gone", func(t *testing.T) {
		testinghelpers.UseTempHome(t)
		writeLockFile(t, noPID, "5082")

		require.NoError(t, CreateLockFile(os.Getpid(), "5083", "v0.18.0"))

		lock, err := ReadLockFile()
		require.NoError(t, err)
		assert.Equal(t, os.Getpid(), lock.PID)
		assert.Equal(t, "5083", lock.Port)
	})

	t.Run("another daemon answers at its address", func(t *testing.T) {
		testinghelpers.UseTempHome(t)
		// The lock of a daemon which crashed, whose PID another process has since
		server := testinghelpers.DaemonStandingInAs(t, 4242)
		agedLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, server))

		require.NoError(t, CreateLockFile(4243, "5083", "v0.18.0"))

		lock, err := ReadLockFile()
		require.NoError(t, err)
		assert.Equal(t, 4243, lock.PID)
	})

	t.Run("nothing listens at its address", func(t *testing.T) {
		testinghelpers.UseTempHome(t)
		// The lock of a daemon which crashed, after an unclean shutdown for one,
		// whose PID another process has since
		closed := testinghelpers.DaemonStandingIn(t, http.StatusOK)
		closed.Close()
		agedLockFile(t, os.Getpid(), testinghelpers.PortOfDaemonStandingIn(t, closed))

		require.NoError(t, CreateLockFile(4243, "5083", "v0.18.0"))

		lock, err := ReadLockFile()
		require.NoError(t, err)
		assert.Equal(t, 4243, lock.PID)
	})

	t.Run("the file is not a lock file", func(t *testing.T) {
		testinghelpers.UseTempHome(t)
		old := time.Now().Add(-time.Hour)
		require.NoError(t, os.MkdirAll(filepath.Dir(GetLockFilePath()), 0755))
		require.NoError(t, os.WriteFile(GetLockFilePath(), []byte("not a lock file"), 0644))
		require.NoError(t, os.Chtimes(GetLockFilePath(), old, old))

		require.NoError(t, CreateLockFile(os.Getpid(), "5083", "v0.18.0"))

		lock, err := ReadLockFile()
		require.NoError(t, err)
		assert.Equal(t, os.Getpid(), lock.PID)
	})
}

// TestCreateLockFileWaitsForALockFileBeingWritten pins that a lock file which
// was written a moment ago and is not whole yet is given the time to become
// one: it turns out to be the lock of a daemon which runs, and the claim fails
func TestCreateLockFileWaitsForALockFileBeingWritten(t *testing.T) {
	testinghelpers.UseTempHome(t)
	lockPath := GetLockFilePath()
	require.NoError(t, os.MkdirAll(filepath.Dir(lockPath), 0755))
	require.NoError(t, os.WriteFile(lockPath, nil, 0644))
	go func() {
		time.Sleep(lockWriteWait / 4)
		data, err := json.Marshal(LockFile{PID: os.Getpid(), Port: "5082", StartTime: time.Now(), DaemonURL: "http://localhost:5082"})
		assert.NoError(t, err)
		assert.NoError(t, os.WriteFile(lockPath, data, 0644))
	}()

	err := CreateLockFile(4242, "5083", "v0.18.0")

	var refused *RunningError
	require.ErrorAs(t, err, &refused)
	assert.Equal(t, os.Getpid(), refused.Running.PID)
}

// TestReleaseLockFile pins that a daemon which ends releases the lock file only
// while it is known to be its own: one which names another process is left as it
// was, and one that is not there is no error. One which cannot be read names no
// process: the release removed it, as it removed every file it could not read
func TestReleaseLockFile(t *testing.T) {
	t.Run("its own", func(t *testing.T) {
		testinghelpers.UseTempHome(t)
		writeLockFile(t, 4242, "5082")

		require.NoError(t, ReleaseLockFile(4242))

		_, err := os.Stat(GetLockFilePath())
		assert.True(t, errors.Is(err, os.ErrNotExist), "%v", err)
	})

	t.Run("the lock of another process", func(t *testing.T) {
		testinghelpers.UseTempHome(t)
		writeLockFile(t, 4242, "5082")
		before, err := os.ReadFile(GetLockFilePath())
		require.NoError(t, err)

		require.NoError(t, ReleaseLockFile(4243))

		after, err := os.ReadFile(GetLockFilePath())
		require.NoError(t, err)
		assert.Equal(t, before, after, "the lock file of another process is left as it was")
	})

	t.Run("not there", func(t *testing.T) {
		testinghelpers.UseTempHome(t)

		assert.NoError(t, ReleaseLockFile(4242))
	})

	// Whose lock a file is cannot be told from a file which cannot be read: it may
	// be the lock of another daemon, and is left as it is, with the error of the read
	t.Run("not a lock file", func(t *testing.T) {
		// A lock file written by hand: the directory of the lock file is made first
		testinghelpers.UseTempHome(t)
		require.NoError(t, os.MkdirAll(filepath.Dir(GetLockFilePath()), 0755))
		require.NoError(t, os.WriteFile(GetLockFilePath(), []byte("not a lock file"), 0644))

		err := ReleaseLockFile(4242)

		var syntax *json.SyntaxError
		assert.True(t, errors.As(testinghelpers.CauseOf(t, err, i18n.T("error.lockFileParseFailed")), &syntax), "%v", err)
		left, readErr := os.ReadFile(GetLockFilePath())
		require.NoError(t, readErr, "the file is left")
		assert.Equal(t, "not a lock file", string(left))
	})

	t.Run("one it cannot read", asOwner(func(t *testing.T) {
		testinghelpers.UseTempHome(t)
		writeLockFile(t, 4242, "5082")
		require.NoError(t, os.Chmod(GetLockFilePath(), 0000))

		err := ReleaseLockFile(4242)

		assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.lockFileReadFailed")), os.ErrPermission), "%v", err)
		_, statErr := os.Stat(GetLockFilePath())
		require.NoError(t, statErr, "the file is left")
	}))
}

// TestLockFileLook pins the look which every reader of a lock file goes by: what
// became of the daemon a lock file names, from its process and from what answers
// at its address. What answers names the process of the lock, or no process as a
// daemon of an older version does. The look trusted whatever answered there: after
// a daemon crashed and its PID was given to another process, a daemon started
// under another home directory passed for the daemon of the lock
func TestLockFileLook(t *testing.T) {
	healthy := testinghelpers.DaemonStandingIn(t, http.StatusOK)
	older := testinghelpers.DaemonStandingInWith(t, `{"status":"healthy","version":"0.18.0","uptime":42}`)
	another := testinghelpers.DaemonStandingInAs(t, 4242)
	sick := testinghelpers.DaemonStandingIn(t, http.StatusServiceUnavailable)
	hung := silentStandingIn(t)
	silent := testinghelpers.DaemonStandingIn(t, http.StatusOK)
	silentURL := silent.URL
	silent.Close()
	now := time.Now()
	aWhileAgo := now.Add(-2 * DaemonStartWait)

	tests := []struct {
		name  string
		lock  LockFile
		state lockState
	}{
		{"the process is gone", LockFile{PID: noPID, DaemonURL: healthy.URL, StartTime: now}, lockGone},
		{"written a moment ago, nothing answers yet", LockFile{PID: os.Getpid(), DaemonURL: silentURL, StartTime: now}, lockStarting},
		{"written a while ago, it answers naming the process of the lock", LockFile{PID: os.Getpid(), DaemonURL: healthy.URL, StartTime: aWhileAgo}, lockRunning},
		{"written a while ago, a daemon of an older version answers, naming no process", LockFile{PID: os.Getpid(), DaemonURL: older.URL, StartTime: aWhileAgo}, lockRunning},
		{"written a while ago, another process answers", LockFile{PID: os.Getpid(), DaemonURL: another.URL, StartTime: aWhileAgo}, lockReplaced},
		{"written a while ago, the health check fails", LockFile{PID: os.Getpid(), DaemonURL: sick.URL, StartTime: aWhileAgo}, lockHeld},
		{"written a while ago, nothing answers in time", LockFile{PID: os.Getpid(), DaemonURL: hung.URL, StartTime: aWhileAgo}, lockHeld},
		{"written a while ago, nothing listens at its address", LockFile{PID: os.Getpid(), DaemonURL: silentURL, StartTime: aWhileAgo}, lockAbandoned},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			looked := tt.lock.look()

			assert.Equal(t, tt.state, looked.state)
			// The process which another daemon names is told with it
			if tt.state == lockReplaced {
				assert.Equal(t, 4242, looked.answering)
			}
		})
	}
}
