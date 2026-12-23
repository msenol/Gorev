package atomicfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// names lists the entries of a directory, sorted as ReadDir gives them
func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	var found []string
	for _, entry := range entries {
		found = append(found, entry.Name())
	}
	return found
}

// TestCreateExclusiveMakesTheFileWholeWithTheModeGiven pins that the file holds
// the data, has the mode given whatever the process allows for new files, and
// that the temporary file is gone
func TestCreateExclusiveMakesTheFileWholeWithTheModeGiven(t *testing.T) {
	for _, perm := range []os.FileMode{0600, 0644} {
		t.Run(perm.String(), func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "made")
			require.NoError(t, CreateExclusive(path, []byte("whole"), perm))

			stored, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, "whole", string(stored))
			info, err := os.Stat(path)
			require.NoError(t, err)
			if runtime.GOOS != "windows" {
				assert.Equal(t, perm, info.Mode().Perm())
			}
			assert.Equal(t, []string{"made"}, names(t, dir), "the temporary file is gone")
		})
	}
}

// TestCreateExclusiveLeavesAFileWhichIsThereAlready pins the claim: the file
// which is there keeps its content, the call answers os.ErrExist, and the
// temporary file is gone too
func TestCreateExclusiveLeavesAFileWhichIsThereAlready(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lock")
	require.NoError(t, os.WriteFile(path, []byte("the first"), 0600))

	err := CreateExclusive(path, []byte("the second"), 0644)
	require.ErrorIs(t, err, os.ErrExist)
	stored, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Equal(t, "the first", string(stored))
	assert.Equal(t, []string{"lock"}, names(t, dir))
}

// TestCreateExclusiveNamesTheDirectoryItCouldNotWriteIn pins that the call does
// not make the directory, and names it in its error
func TestCreateExclusiveNamesTheDirectoryItCouldNotWriteIn(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing")

	err := CreateExclusive(filepath.Join(missing, "made"), []byte("data"), 0600)
	require.Error(t, err)
	assert.Contains(t, err.Error(), missing)
	assert.NoDirExists(t, missing)
}

// TestCreateExclusiveLetsOneOfManyWritersWin pins the claim among processes, here
// goroutines: one writer makes the file, with its data whole, and each of the
// others answers os.ErrExist
func TestCreateExclusiveLetsOneOfManyWritersWin(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lock")
	const writers = 16

	data := func(writer int) []byte { return []byte(fmt.Sprintf("writer %d of %d", writer, writers)) }
	// outcome is what a writer answers
	type outcome struct {
		writer int
		err    error
	}

	start := make(chan struct{})
	results := make(chan outcome, writers)
	for writer := 0; writer < writers; writer++ {
		go func(writer int) {
			<-start
			results <- outcome{writer, CreateExclusive(path, data(writer), 0600)}
		}(writer)
	}
	close(start)

	var made []int
	for writer := 0; writer < writers; writer++ {
		result := <-results
		if result.err == nil {
			made = append(made, result.writer)
			continue
		}
		require.ErrorIs(t, result.err, os.ErrExist)
	}
	require.Len(t, made, 1, "the writers which made the file")

	stored, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, string(data(made[0])), string(stored))
	assert.Equal(t, []string{"lock"}, names(t, dir))
}

// TestTheFileAppearsWithAllOfItsData pins the property the lock file and the key
// of the AI providers need: the name of the file comes to exist only with all of
// its data in it. A file made first and written after is read, empty or half
// written, by a process which looks at it at that moment. The test looks at the
// instant before the file appears, when the link is made
func TestTheFileAppearsWithAllOfItsData(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lock")

	var links int
	original := link
	t.Cleanup(func() { link = original })
	link = func(old, new string) error {
		links++
		_, err := os.Stat(new)
		assert.ErrorIs(t, err, os.ErrNotExist, "the file is not there before its data is")
		stored, err := os.ReadFile(old)
		require.NoError(t, err)
		assert.Equal(t, "whole", string(stored), "the data is written before the file appears")
		return original(old, new)
	}

	require.NoError(t, CreateExclusive(path, []byte("whole"), 0600))

	assert.Equal(t, 1, links, "the file was made through the link")
	stored, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "whole", string(stored))
}

// TestCreateExclusiveWithoutHardLinks plays a file system without hard links:
// the file is made at its path and written there, whole, with the mode given; and
// a file which is there already is left as it is, an error the call never treats
// as a free path
func TestCreateExclusiveWithoutHardLinks(t *testing.T) {
	original := link
	t.Cleanup(func() { link = original })
	link = func(old, new string) error {
		return &os.LinkError{Op: "link", Old: old, New: new, Err: errors.New("operation not supported")}
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "lock")
	require.NoError(t, CreateExclusive(path, []byte("whole"), 0600))
	stored, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "whole", string(stored))
	assert.Equal(t, []string{"lock"}, names(t, dir))

	err = CreateExclusive(path, []byte("the second"), 0600)
	require.ErrorIs(t, err, os.ErrExist)
	assert.Contains(t, err.Error(), "operation not supported", "the error names why the link was not made")
	stored, err = os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "whole", string(stored))
}
