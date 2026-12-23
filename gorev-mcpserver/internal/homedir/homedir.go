// Package homedir names the directory of the daemon under the home directory of the
// user, where the server keeps what must be there again after a restart: the lock
// file of the daemon, and the key which seals the keys of the AI providers
package homedir

import (
	"os"
	"path/filepath"
)

// name is the directory, under the home directory
const name = ".gorev-daemon"

// DaemonDir is the directory of the daemon under the home directory of the user.
// When the home directory is not known it is under /tmp
func DaemonDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join("/tmp", name)
	}
	return filepath.Join(home, name)
}
