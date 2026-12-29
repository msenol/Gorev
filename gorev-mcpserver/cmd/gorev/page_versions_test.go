package main

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
)

// TestThePagesOfTodayNameTheNewestVersion: a page which states its version says
// that it agrees with the newest release, in a banner and in its first heading.
// Pages still named the version of the day they were written, v0.16.3 among
// them, and nothing read them
func TestThePagesOfTodayNameTheNewestVersion(t *testing.T) {
	newest := testinghelpers.NewestReleaseNumber(t, repositoryRoot)
	documents := pagesOfToday(t)
	for _, page := range slices.Sorted(maps.Keys(documents)) {
		if filepath.Ext(page) != ".md" {
			continue
		}
		document := documents[page]
		for _, banner := range testinghelpers.VersionBanners(document) {
			if banner == "" {
				assert.Fail(t, "a banner states no version", page)
				continue
			}
			assert.Equal(t, newest, banner,
				"%s names another version than the newest release; a page of history says so at its top", page)
		}
		if versions := testinghelpers.TitleVersions(document); len(versions) > 0 && !slices.Contains(versions, newest) {
			assert.Equal(t, newest, versions[0],
				"%s names another version than the newest release in its title; a page of history says so at its top", page)
		}
	}
}
