package main

import (
	"os"
	"path/filepath"
	"testing"

	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTheVersionBannersNameTheNewestVersion: a page which states its version says
// that it agrees with the newest release. Pages still named the version of the day
// they were written, v0.16.3 among them, and nothing read them
func TestTheVersionBannersNameTheNewestVersion(t *testing.T) {
	newest := testinghelpers.NewestReleaseNumber(t, repositoryRoot)
	for _, page := range pages(t) {
		if filepath.Ext(page) != ".md" || isHistory(page) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(repositoryRoot, page))
		require.NoError(t, err)
		for _, banner := range testinghelpers.VersionBanners(string(raw)) {
			if banner == "" {
				assert.Fail(t, "a banner states no version", page)
				continue
			}
			assert.Equal(t, newest, banner, "%s names another version than the newest release; a page of history says so at its top", page)
		}
	}
}
