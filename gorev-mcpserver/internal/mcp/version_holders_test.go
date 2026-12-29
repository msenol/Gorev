package mcp

import (
	"encoding/json"
	"regexp"
	"testing"

	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/require"
)

// manifestVersion is what the files of a package say of the version: the package
// itself, and in a lock file the entry of the package at the root, under the empty
// key. validate-docs.sh --versions reads package.json of the npm package alone
type manifestVersion struct {
	Version  string `json:"version"`
	Packages map[string]struct {
		Version string `json:"version"`
	} `json:"packages"`
}

// jsonVersionHolders are the files of a package which hold the version of the release.
// A lock file holds it twice
var jsonVersionHolders = []string{
	"gorev-web/package.json",
	"gorev-vscode/package.json",
	"gorev-npm/package-lock.json",
	"gorev-vscode/package-lock.json",
}

// textVersionHolders are the files which hold the version in their text: the literal
// of the command line when it is built without the Makefile, the user agent of the AI
// providers, the release the install scripts name as an example, the badge of a page
// of the extension and the heading which opens the changelog of the extension. The
// pattern captures the version without its v, whether or not the file writes one
var textVersionHolders = []struct {
	file    string
	pattern string
	// newestAlone reads the first match alone: a changelog goes on through every
	// version below the newest
	newestAlone bool
}{
	{"gorev-mcpserver/cmd/gorev/main.go", `(?m)^\s*version\s*=\s*"v(\d+\.\d+\.\d+)"`, false},
	{"gorev-mcpserver/internal/ai/providers/http_client.go", `Gorev/(\d+\.\d+\.\d+)`, false},
	{"install.sh", `v(\d+\.\d+\.\d+)`, false},
	{"install.ps1", `v(\d+\.\d+\.\d+)`, false},
	{"gorev-vscode/README.md", `Version-(\d+\.\d+\.\d+)-`, false},
	{"gorev-vscode/README.tr.md", `Version-(\d+\.\d+\.\d+)-`, false},
	{"gorev-vscode/CHANGELOG.md", `(?m)^## \[(\d+\.\d+\.\d+)\]`, true},
}

// TestTheVersionHoldersNameTheNewestVersion reads the files which hold the version of
// the release and which no other check reads: the version check of the repository
// reads the Makefile, package.json of the npm package, server.json and the changelog,
// and the test of the homepages the readmes and the page of the npm package. The
// version of v0.18.1 was written in more than forty files, and one was missed
func TestTheVersionHoldersNameTheNewestVersion(t *testing.T) {
	newest := testinghelpers.NewestReleaseNumber(t, repositoryRoot)
	for _, file := range jsonVersionHolders {
		t.Run(file, func(t *testing.T) {
			var manifest manifestVersion
			require.NoError(t, json.Unmarshal(repositoryFile(t, file), &manifest))
			shown := []string{manifest.Version}
			if root, there := manifest.Packages[""]; there {
				shown = append(shown, root.Version)
			}
			requireNewestVersion(t, file, newest, shown)
		})
	}
	for _, holder := range textVersionHolders {
		t.Run(holder.file, func(t *testing.T) {
			shown := []string{}
			for _, match := range regexp.MustCompile(holder.pattern).FindAllStringSubmatch(string(repositoryFile(t, holder.file)), -1) {
				shown = append(shown, match[1])
				if holder.newestAlone {
					break
				}
			}
			requireNewestVersion(t, holder.file, newest, shown)
		})
	}
}

// requireNewestVersion fails when a file states no version where the test reads, or
// one other than the newest
func requireNewestVersion(t *testing.T, file, newest string, shown []string) {
	t.Helper()
	require.NotEmpty(t, shown, "%s states no version where the test reads", file)
	for _, version := range shown {
		require.Equal(t, newest, version, "%s holds another version than the newest one", file)
	}
}
