package mcp

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// versionCheck is the check of the versions of the repository. The documentation
// workflow and the npm workflow run it without a Go toolchain: before a tag publishes,
// it is the only one which reads the versions
const versionCheck = "scripts/validate-docs.sh"

// versionCheckScripts are the scripts which the version check runs: its own, and
// the one which reads the changelog
var versionCheckScripts = []string{"validate-docs.sh", "release-notes.sh"}

// versionCheckHolders are the files which the version check reads, with what they
// hold when every version agrees
var versionCheckHolders = map[string]string{
	"gorev-mcpserver/Makefile": "VERSION ?= 0.18.1\r\n",
	"CHANGELOG.md":             "# Changelog\r\n\r\n## [v0.18.1] - 2026-12-25\r\n\r\n### Fixed\r\n\r\n- A fix.\r\n",
	"gorev-npm/package.json":   "{\n  \"name\": \"@mehmetsenol/gorev-mcp-server\",\n  \"version\": \"0.18.1\"\n}\n",
	"server.json": "{\n  \"name\": \"io.github.msenol/gorev\",\n  \"version\": \"0.18.1\",\n  \"packages\": [{\n    \"version\": " +
		"\"0.18.1\"\n  }]\n}\n",
}

// scriptsOfTheVersionCheck are the scripts of the repository which the version
// check runs: its own, and the one which reads the changelog, by the path the
// check gives them
func scriptsOfTheVersionCheck(t *testing.T) map[string]string {
	t.Helper()

	scripts := map[string]string{}
	for _, script := range versionCheckScripts {
		scripts[filepath.Join("scripts", script)] = string(repositoryFile(t, "scripts/"+script))
	}
	return scripts
}

// versionsAgree copies the scripts of the version check and the files it reads
// into a tree of their own, changed as the test says, and tells whether the
// check passes there
func versionsAgree(t *testing.T, change func(holders map[string]string)) bool {
	t.Helper()

	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("scripts/validate-docs.sh is written in bash")
	}
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("scripts/validate-docs.sh reads server.json with jq")
	}
	holders := maps.Clone(versionCheckHolders)
	change(holders)
	root := t.TempDir()
	maps.Copy(holders, scriptsOfTheVersionCheck(t))
	for path, content := range holders {
		path = filepath.Join(root, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		// The scripts run from where they are: they keep their permission
		mode := os.FileMode(0o600)
		if filepath.Dir(path) == filepath.Join(root, "scripts") {
			mode = 0o700
		}
		require.NoError(t, os.WriteFile(path, []byte(content), mode))
	}

	command := exec.Command("bash", filepath.Join(root, versionCheck), "--versions", "--verbose")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Logf("the version check refused:\n%s", output)
	}
	return err == nil
}

// TestTheVersionCheckReadsEveryHolder: a file which is not there, or which states
// no version, used to pass the check. Nothing could then vouch for the release
// the workflows were about to publish
func TestTheVersionCheckReadsEveryHolder(t *testing.T) {
	tests := []struct {
		name   string
		change func(holders map[string]string)
		agree  bool // what the check should answer
	}{
		{"every holder names one version", func(map[string]string) {}, true},
		{
			"a holder names another version",
			func(holders map[string]string) {
				holders["server.json"] = strings.Replace(holders["server.json"], "0.18.1", "0.18.0", 1)
			},
			false,
		},
		{
			"a holder states no version",
			func(holders map[string]string) {
				holders["gorev-npm/package.json"] = "{\n  \"name\": \"@mehmetsenol/gorev-mcp-server\"\n}\n"
			},
			false,
		},
		{
			"a holder is not there",
			func(holders map[string]string) {
				delete(holders, "server.json")
			},
			false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.agree, versionsAgree(t, test.change))
		})
	}
}
