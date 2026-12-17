package gorev

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupSearchEngine creates a search engine on a workspace database on disk, so
// that every pooled connection sees the same tasks. It returns the engine, the
// data layer of that database and the IDs of the tasks it holds.
func setupSearchEngine(t *testing.T) (*SearchEngine, *VeriYonetici, map[string]string) {
	t.Helper()

	vy := openFileVeriYonetici(t)

	ctx := context.Background()
	proje, err := vy.ProjeOlustur(ctx, "Arama Projesi", "Full-text search tests")
	require.NoError(t, err)

	ids := map[string]string{}
	kaydet := func(key, title, description string, tags ...string) {
		task := &Gorev{
			ID:          uuid.New().String(),
			Title:       title,
			Description: description,
			Status:      constants.TaskStatusPending,
			Priority:    constants.PriorityMedium,
			ProjeID:     proje.ID,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		require.NoError(t, vy.GorevKaydet(ctx, task))
		if len(tags) > 0 {
			etiketler, err := vy.EtiketleriGetirVeyaOlustur(ctx, tags)
			require.NoError(t, err)
			require.NoError(t, vy.GorevEtiketleriniAyarla(ctx, task.ID, etiketler))
		}
		ids[key] = task.ID
	}

	kaydet("login", "Fix the login button", "Users cannot sign in with the right password", "acil", "frontend")
	kaydet("notes", "Write the release notes", "Summarize the sprint")
	kaydet("deploy", "Deploy the build", "Ship it to staging")

	db, err := vy.GetDB()
	require.NoError(t, err)
	return NewSearchEngine(vy, db), vy, ids
}

// searchTitles returns the titles of the results in the order they were returned
func searchTitles(results []SearchResult) []string {
	titles := make([]string, 0, len(results))
	for _, result := range results {
		titles = append(titles, result.Task.Title)
	}
	return titles
}

func TestPrepareFTSQuery(t *testing.T) {
	se := &SearchEngine{}

	tests := []struct {
		name  string
		query string
		want  string
	}{
		{name: "empty query", query: "", want: ""},
		{name: "a word", query: "login", want: "login*"},
		{name: "several words are OR-ed", query: "release notes", want: "release* OR notes*"},
		{name: "surrounding space", query: "  login  ", want: "login*"},
		{name: "letters outside ASCII are kept", query: "görev", want: "görev*"},
		{name: "a letter with a separate combining mark stays whole", query: "go\u0308rev", want: "go\u0308rev*"},
		{name: "digits", query: "2026", want: "2026*"},
		{name: "an apostrophe splits a word", query: "it's", want: "it* OR s*"},
		{name: "a hyphen splits a word", query: "don't-stop", want: "don* OR t* OR stop*"},
		{name: "quotes", query: `"quoted"`, want: "quoted*"},
		{name: "a wildcard of the user", query: "users*", want: "users*"},
		{name: "an operator of the query language", query: "a AND b", want: "a* OR b*"},
		{name: "only an operator", query: "NOT", want: ""},
		{name: "a NEAR expression", query: "NEAR(a b)", want: "NEAR* OR a* OR b*"},
		{name: "a column filter", query: "title:login", want: "title* OR login*"},
		{name: "only punctuation", query: "*** ()", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, se.prepareFTSQuery(tt.query))
		})
	}
}

func TestPerformFTSSearch(t *testing.T) {
	se, vy, ids := setupSearchEngine(t)

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{name: "a word of a title", query: "login", want: []string{"Fix the login button"}},
		{name: "a word of a description", query: "sprint", want: []string{"Write the release notes"}},
		{name: "part of a word", query: "dep", want: []string{"Deploy the build"}},
		{name: "case does not matter", query: "SHIP", want: []string{"Deploy the build"}},
		{name: "several words match any of them", query: "staging password", want: []string{"Fix the login button", "Deploy the build"}},
		{name: "a word no task has", query: "database", want: []string{}},
		{name: "a query that leaves no terms", query: "***", want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := se.performFTSSearch(context.Background(), SearchOptions{Query: tt.query, MaxResults: 50})
			require.NoError(t, err)

			got := searchTitles(results)
			assert.ElementsMatch(t, tt.want, got)

			for _, result := range results {
				assert.Equal(t, "fts", result.MatchType)
				assert.Greater(t, result.RelevanceScore, 0.0)
			}
		})
	}

	t.Run("finds a task through a tag attached after its creation", func(t *testing.T) {
		// The words of these tags appear in no title or description
		results, err := se.performFTSSearch(context.Background(), SearchOptions{Query: "frontend", MaxResults: 50})
		require.NoError(t, err)
		assert.Equal(t, []string{"Fix the login button"}, searchTitles(results))
	})

	t.Run("results carry the tags and the project of their task", func(t *testing.T) {
		results, err := se.performFTSSearch(context.Background(), SearchOptions{Query: "login", MaxResults: 50})
		require.NoError(t, err)
		require.Len(t, results, 1)

		assert.Equal(t, ids["login"], results[0].Task.ID)
		assert.NotEmpty(t, results[0].Task.Tags, "the tags of the task are loaded")
		assert.Equal(t, "Arama Projesi", results[0].Task.ProjeName)
	})

	t.Run("MaxResults limits the number of results", func(t *testing.T) {
		results, err := se.performFTSSearch(context.Background(), SearchOptions{Query: "the", MaxResults: 2})
		require.NoError(t, err)
		assert.Len(t, results, 2)
	})
	t.Run("follows the tags of a task when they change", func(t *testing.T) {
		require.NoError(t, vy.GorevEtiketleriniAyarla(context.Background(), ids["login"], nil))

		config, err := vy.EtiketleriGetirVeyaOlustur(context.Background(), []string{"gecici"})
		require.NoError(t, err)
		require.NoError(t, vy.GorevEtiketleriniAyarla(context.Background(), ids["notes"], config))

		// The old tag is gone from the index and the new one is in it
		results, err := se.performFTSSearch(context.Background(), SearchOptions{Query: "gecici", MaxResults: 50})
		require.NoError(t, err)
		assert.Equal(t, []string{"Write the release notes"}, searchTitles(results))

		results, err = se.performFTSSearch(context.Background(), SearchOptions{Query: "frontend", MaxResults: 50})
		require.NoError(t, err)
		assert.Empty(t, searchTitles(results))
	})

	t.Run("a deleted task leaves the index together with its tags", func(t *testing.T) {
		require.NoError(t, vy.GorevSil(context.Background(), ids["login"]))

		for _, query := range []string{"login", "frontend"} {
			results, err := se.performFTSSearch(context.Background(), SearchOptions{Query: query, MaxResults: 50})
			require.NoError(t, err)
			assert.Empty(t, searchTitles(results), "query %q", query)
		}
	})

}

func TestSearchUsesFullTextSearch(t *testing.T) {
	se, _, ids := setupSearchEngine(t)

	response, err := se.Search(context.Background(), SearchOptions{Query: "login", MaxResults: 50})
	require.NoError(t, err)

	// The words that no task has are searched for without error and give no results
	require.NotEmpty(t, response.Results, "a word of a task is found")
	found := false
	for _, result := range response.Results {
		if result.Task.ID == ids["login"] {
			found = true
			assert.Equal(t, "fts", result.MatchType)
		} else {
			t.Errorf("task %q does not match the query", result.Task.Title)
		}
	}
	assert.True(t, found, "the task whose title contains the word is among the results")
	assert.False(t, response.UsedFuzzy, "full-text search found enough, so no fallback was needed")

	_, err = se.Search(context.Background(), SearchOptions{Query: "it's NEAR(a): ***", MaxResults: 50})
	require.NoError(t, err, "punctuation and keywords of the query language are no error")
}
