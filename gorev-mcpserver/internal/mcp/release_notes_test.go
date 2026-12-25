package mcp

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// installation is how the notes of v0.18.0 open
const installation = "## Installation\n\n" +
	"```bash\n" +
	"npx @mehmetsenol/gorev-mcp-server@0.18.0\n" +
	"```\n\n" +
	"The binaries of the version and `checksums.txt` are attached to this release.\n\n"

// eighteenth is the section of v0.18.0 in the notes
const eighteenth = "## v0.18.0\n\n### Added\n\n- The eighteenth version.\n"

// The release notes of a version are written by scripts/release-notes.sh from the
// sections of CHANGELOG.md. A version which was not published on its own is told with the
// version which ships it: with --since, the notes hold every version after the previous
// release. The script reads the changelog which the CHANGELOG variable names
func TestTheReleaseNotesHoldEveryVersionAfterThePreviousRelease(t *testing.T) {
	// The changelog of the repository ends its lines with a carriage return, and it has a
	// section for what is not released yet
	changelog := "# Changelog\r\n\r\n" +
		"## [Unreleased]\r\n\r\n### Added\r\n\r\n- Not released yet.\r\n\r\n" +
		"## [v0.18.0] - 2026-12-20\r\n\r\n### Added\r\n\r\n- The eighteenth version.\r\n\r\n\r\n" +
		"## [v0.17.0] - 2025-12-24\r\n\r\n### Added\r\n\r\n- The seventeenth version.\r\n\r\n" +
		"## [0.16.3] - 2025-10-07\r\n\r\n### Added\r\n\r\n- The sixteenth version.\r\n"
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	require.NoError(t, os.WriteFile(path, []byte(changelog), 0o600))

	tests := []struct {
		name      string
		arguments []string
		want      string // what the script writes; empty when it refuses
		refuses   string // the message of the refusal
	}{
		{
			name:      "the newest version",
			arguments: []string{"--latest-version"},
			want:      "v0.18.0\n",
		},
		{
			name:      "a version alone",
			arguments: []string{"v0.18.0"},
			want:      installation + eighteenth,
		},
		{
			name:      "every version after the previous release, in the order of the changelog",
			arguments: []string{"--since", "v0.16.3", "v0.18.0"},
			want: installation +
				"The notes tell every version after v0.16.3, the previous release, in the order of the changelog.\n\n" +
				eighteenth + "\n## v0.17.0\n\n### Added\n\n- The seventeenth version.\n",
		},
		{
			name:      "a previous release the changelog does not hold",
			arguments: []string{"--since", "v0.99.0", "v0.18.0"},
			refuses:   "has no section for 0.99.0, the previous release",
		},
		{
			name:      "a version the changelog does not hold",
			arguments: []string{"--since", "v0.16.3", "v0.99.0"},
			refuses:   "has no section for 0.99.0",
		},
		{
			name:      "a previous release without a version",
			arguments: []string{"--since", "v0.16.3"},
			refuses:   "usage:",
		},
		{
			name:    "no version",
			refuses: "usage:",
		},
		{
			name:      "an option the script does not know",
			arguments: []string{"--unknown", "v0.18.0"},
			refuses:   "usage:",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			output, err := releaseNotes(t, path, test.arguments...)

			if test.refuses != "" {
				var exitError *exec.ExitError
				require.ErrorAs(t, err, &exitError)
				require.Contains(t, string(exitError.Stderr), test.refuses)
				require.Empty(t, string(output))
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, string(output))
		})
	}
}

// releaseNotes runs scripts/release-notes.sh on a changelog and returns what it
// writes, with the error of a script which refuses. The script is written in bash:
// a test which needs it is skipped where there is none
func releaseNotes(t *testing.T, changelog string, arguments ...string) ([]byte, error) {
	t.Helper()

	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("scripts/release-notes.sh is written in bash")
	}
	script := filepath.Join(repositoryRoot, "scripts", "release-notes.sh")
	command := exec.Command("bash", append([]string{script}, arguments...)...)
	command.Env = append(os.Environ(), "CHANGELOG="+changelog)
	return command.Output()
}

// newestRelease is the newest version of the changelog of the repository, the way its
// heading writes it
func newestRelease(t *testing.T) string {
	t.Helper()
	output, err := releaseNotes(t, filepath.Join(repositoryRoot, "CHANGELOG.md"), "--latest-version")
	require.NoError(t, err)
	return strings.TrimSpace(string(output))
}
