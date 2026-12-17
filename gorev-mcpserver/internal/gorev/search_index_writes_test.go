package gorev

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGorevEtiketleriniAyarla_WritesOnlyChangedLinks checks that setting the tags of a
// task writes only the links that changed. Migration 000015 refreshes the row of the
// task in the full-text search index once per link written, and that refresh scans the
// whole index, so a link that stays must not be deleted and inserted again.
func TestGorevEtiketleriniAyarla_WritesOnlyChangedLinks(t *testing.T) {
	vy := openFileVeriYonetici(t)
	ctx := context.Background()
	db, err := vy.GetDB()
	require.NoError(t, err)

	task := &Gorev{ID: uuid.New().String(), Title: "Tag links"}
	require.NoError(t, vy.GorevKaydet(ctx, task))

	etiketler, err := vy.EtiketleriGetirVeyaOlustur(ctx, []string{"a", "b", "c"})
	require.NoError(t, err)
	require.Len(t, etiketler, 3)
	a, b, c := etiketler[0], etiketler[1], etiketler[2]

	// Counters for the links written: they stand for the refreshes of the index row.
	for _, statement := range []string{
		"CREATE TABLE link_yazimlari (islem TEXT)",
		`CREATE TRIGGER link_ekleme_sayaci AFTER INSERT ON gorev_etiketleri
		 BEGIN INSERT INTO link_yazimlari VALUES ('ekle'); END`,
		`CREATE TRIGGER link_silme_sayaci AFTER DELETE ON gorev_etiketleri
		 BEGIN INSERT INTO link_yazimlari VALUES ('sil'); END`,
	} {
		_, err := db.Exec(statement)
		require.NoError(t, err)
	}

	yazimlar := func() (eklenen, silinen int) {
		require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM link_yazimlari WHERE islem = 'ekle'").Scan(&eklenen))
		require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM link_yazimlari WHERE islem = 'sil'").Scan(&silinen))
		return eklenen, silinen
	}
	indekstekiEtiketler := func() []string {
		var tags sql.NullString
		require.NoError(t, db.QueryRow("SELECT tags FROM gorevler_fts WHERE task_id = ?", task.ID).Scan(&tags))
		return strings.Fields(tags.String)
	}

	steps := []struct {
		name    string
		istenen []*Etiket
		eklenen int // links this call writes
		silinen int // links this call removes
		indeks  []string
	}{
		{name: "the first links are written", istenen: []*Etiket{a, b}, eklenen: 2, indeks: []string{"a", "b"}},
		{name: "the same tags in another order write nothing", istenen: []*Etiket{b, a}, indeks: []string{"a", "b"}},
		{name: "a swapped tag writes that link only", istenen: []*Etiket{b, c}, eklenen: 1, silinen: 1, indeks: []string{"b", "c"}},
		{name: "the same tag twice is one link", istenen: []*Etiket{b, b}, silinen: 1, indeks: []string{"b"}},
		{name: "no tag removes the last link", silinen: 1, indeks: []string{}},
		{name: "a tag comes back", istenen: []*Etiket{a}, eklenen: 1, indeks: []string{"a"}},
	}
	for _, step := range steps {
		onceEkle, onceSil := yazimlar()
		require.NoError(t, vy.GorevEtiketleriniAyarla(ctx, task.ID, step.istenen), step.name)
		sonraEkle, sonraSil := yazimlar()

		assert.Equal(t, step.eklenen, sonraEkle-onceEkle, "%s: links written", step.name)
		assert.Equal(t, step.silinen, sonraSil-onceSil, "%s: links removed", step.name)
		assert.ElementsMatch(t, step.indeks, indekstekiEtiketler(), "%s: tags in the search index", step.name)
	}
}

// TestGorevGuncelle_RefreshesTheSearchIndexForTextOnly checks that an update of a task
// refreshes its row in the full-text search index only when the title or the
// description changes (migration 000016): the row is found by a scan of the index, so
// an update of the status must not pay for a refresh.
func TestGorevGuncelle_RefreshesTheSearchIndexForTextOnly(t *testing.T) {
	vy := openFileVeriYonetici(t)
	ctx := context.Background()
	db, err := vy.GetDB()
	require.NoError(t, err)

	task := &Gorev{ID: uuid.New().String(), Title: "Original title"}
	require.NoError(t, vy.GorevKaydet(ctx, task))

	// A mark in the index row that only a refresh of the row overwrites
	isaretle := func() {
		_, err := db.Exec("UPDATE gorevler_fts SET title = 'mark' WHERE task_id = ?", task.ID)
		require.NoError(t, err)
	}
	indekstekiBaslik := func() string {
		var title string
		require.NoError(t, db.QueryRow("SELECT title FROM gorevler_fts WHERE task_id = ?", task.ID).Scan(&title))
		return title
	}

	// An update that changes neither the title nor the description leaves the row alone
	isaretle()
	require.NoError(t, vy.GorevGuncelle(ctx, task.ID, map[string]interface{}{
		"status":     constants.TaskStatusInProgress,
		"updated_at": time.Now(),
	}))
	assert.Equal(t, "mark", indekstekiBaslik(), "a status update refreshed the index row")

	// A new description refreshes the row
	require.NoError(t, vy.GorevGuncelle(ctx, task.ID, map[string]interface{}{
		"description": "Changed",
		"updated_at":  time.Now(),
	}))
	assert.Equal(t, "Original title", indekstekiBaslik())

	// A new title refreshes the row
	isaretle()
	require.NoError(t, vy.GorevGuncelle(ctx, task.ID, map[string]interface{}{
		"title":      "New title",
		"updated_at": time.Now(),
	}))
	assert.Equal(t, "New title", indekstekiBaslik())
}
