package testing

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// ReleaseNotes runs scripts/release-notes.sh of the repository on a changelog and
// returns what it writes, with the error of a script which refuses. The script is
// written in bash: a test which needs it is skipped where there is none
func ReleaseNotes(t testing.TB, repositoryRoot, changelog string, arguments ...string) ([]byte, error) {
	t.Helper()

	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("scripts/release-notes.sh is written in bash")
	}
	script := filepath.Join(repositoryRoot, "scripts", "release-notes.sh")
	command := exec.Command("bash", append([]string{script}, arguments...)...)
	command.Env = append(os.Environ(), "CHANGELOG="+changelog)
	return command.Output()
}

// NewestReleaseNumber is the newest version of the changelog of a repository,
// without the v its heading writes before it: the form in which the manifests of
// the packages and the banners of the pages state a version. It is read as
// scripts/release-notes.sh reads it
func NewestReleaseNumber(t testing.TB, repositoryRoot string) string {
	t.Helper()

	changelog := filepath.Join(repositoryRoot, "CHANGELOG.md")
	output, err := ReleaseNotes(t, repositoryRoot, changelog, "--latest-version")
	require.NoError(t, err)
	return strings.TrimPrefix(strings.TrimSpace(string(output)), "v")
}
