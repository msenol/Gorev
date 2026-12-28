package gorev

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNormalizePathTakesTheHomeDirectoryOfTheProcess pins that `~` in the path of
// an export or of an import is the home directory of the process, the one the rest
// of the server reads: the directory of the daemon and the default database. It
// was read from the entry of the user, which names another directory than HOME
// does, and none at all where the user has no entry
func TestNormalizePathTakesTheHomeDirectoryOfTheProcess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the home directory of the process is read from HOME, which Windows does not have")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)

	path, err := NormalizePath(filepath.Join("~", "backup.json"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(home, "backup.json"), path)

	_, err = NormalizePath("")
	assert.EqualError(t, err, "path cannot be empty")

	// A path which is relative is taken from the directory of the process
	previous, err := os.Getwd()
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(previous) })
	path, err = NormalizePath("backup.json")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "backup.json"), path)
}
