package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTheGuidesNameEveryPackageOfTheServer reads the packages of the server and the
// two guides which list them: a package which neither names is one a reader of the
// guides does not find
func TestTheGuidesNameEveryPackageOfTheServer(t *testing.T) {
	documents := pagesOfToday(t)
	// The developer guide names a package by its directory, the contributor guide by
	// its path
	guides := map[string]string{
		"CONTRIBUTING.md":                "`internal/%s`",
		"docs/development/gelistirme.md": "`%s/`",
	}
	entries, err := os.ReadDir(filepath.Join(repositoryRoot, "gorev-mcpserver", "internal"))
	require.NoError(t, err)
	for _, entry := range entries {
		if !entry.IsDir() || !holdsGoFile(t, filepath.Join(repositoryRoot, "gorev-mcpserver", "internal", entry.Name())) {
			continue
		}
		for page, mention := range guides {
			assert.Contains(t, documents[page], fmt.Sprintf(mention, entry.Name()),
				"%s does not name the package %s", page, entry.Name())
		}
	}
}

// holdsGoFile tells whether a directory holds a Go file, which makes it a package
func holdsGoFile(t *testing.T, directory string) bool {
	t.Helper()
	entries, err := os.ReadDir(directory)
	require.NoError(t, err)
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			return true
		}
	}
	return false
}
