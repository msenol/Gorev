package homedir

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestDaemonDir pins the directory of the daemon: under the home directory of the
// user, or under /tmp when the home directory is not known
func TestDaemonDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	assert.Equal(t, filepath.Join(home, name), DaemonDir())

	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	assert.Equal(t, filepath.Join("/tmp", name), DaemonDir())
}
