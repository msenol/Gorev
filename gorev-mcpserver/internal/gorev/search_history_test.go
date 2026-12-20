package gorev

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSearchHistoryLimit pins the limit of the history: the default when the
// client names none or a number that is not positive, and a ceiling
func TestSearchHistoryLimit(t *testing.T) {
	assert.Equal(t, 20, SearchHistoryLimit(0))
	assert.Equal(t, 20, SearchHistoryLimit(-3))
	assert.Equal(t, 7, SearchHistoryLimit(7))
	assert.Equal(t, 100, SearchHistoryLimit(500))
}

// TestAramaGecmisiWorkspaceaGore pins that the history is the one of the
// workspace: recorded under the workspace of the manager, read per workspace,
// the most recent first, with the filters and the counts as they were given
func TestAramaGecmisiWorkspaceaGore(t *testing.T) {
	setupTestI18n()
	vy := openFileVeriYonetici(t)
	ctx := context.Background()

	one := YeniIsYoneticiWithWorkspaceID(vy, "ws-1")
	two := YeniIsYoneticiWithWorkspaceID(vy, "ws-2")

	record := func(iy *IsYonetici, query string, filters map[string]interface{}, count int, ms int) {
		require.NoError(t, iy.AramaGecmisiKaydet(ctx, query, filters, count, time.Duration(ms)*time.Millisecond))
	}
	record(one, "login", map[string]interface{}{"durum": "beklemede"}, 3, 12)
	record(one, "release notes", nil, 1, 5)
	record(two, "deploy", nil, 2, 30)
	record(one, "tags", map[string]interface{}{"etiket": "acil", "son_tarih": "overdue"}, 7, 40)

	history, err := one.AramaGecmisiGetir(ctx, 20)
	require.NoError(t, err)
	require.Len(t, history, 3)
	assert.Equal(t, "tags", history[0].Query, "the most recent first")
	assert.Equal(t, 7, history[0].ResultCount)
	assert.Equal(t, 40, history[0].ExecutionTimeMs)
	assert.Equal(t, map[string]interface{}{"etiket": "acil", "son_tarih": "overdue"}, history[0].Filters)
	assert.Equal(t, "release notes", history[1].Query)
	assert.Nil(t, history[1].Filters, "a search without filters has none on record")
	assert.Equal(t, "login", history[2].Query)
	assert.Equal(t, map[string]interface{}{"durum": "beklemede"}, history[2].Filters)

	limited, err := one.AramaGecmisiGetir(ctx, 2)
	require.NoError(t, err)
	require.Len(t, limited, 2)
	assert.Equal(t, "tags", limited[0].Query)
	assert.Equal(t, "release notes", limited[1].Query)

	other, err := two.AramaGecmisiGetir(ctx, 20)
	require.NoError(t, err)
	require.Len(t, other, 1, "the history of a workspace holds its own searches only")
	assert.Equal(t, "deploy", other[0].Query)

	// Outside centralized mode the searches go under the default workspace
	local := YeniIsYonetici(vy)
	record(local, "yerel", nil, 0, 1)
	var workspace string
	require.NoError(t, vy.db.QueryRow("SELECT workspace_id FROM search_history WHERE query = 'yerel'").Scan(&workspace))
	assert.Equal(t, "default", workspace)
	localHistory, err := local.AramaGecmisiGetir(ctx, 20)
	require.NoError(t, err)
	require.Len(t, localHistory, 1)
	assert.Equal(t, "yerel", localHistory[0].Query)
}
