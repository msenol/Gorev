package gorev

import (
	"database/sql"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOnekAraligi pins the range that holds the IDs that start with a text: from the
// text up to the first text after the IDs that begin with it
func TestOnekAraligi(t *testing.T) {
	kosul, args := onekAraligi("550e8400")
	assert.Equal(t, "id >= ? AND id < ?", kosul)
	assert.Equal(t, []interface{}{"550e8400", "550e8401"}, args)

	// The last byte carries: an ID that goes on after the text still comes before
	// the upper end
	_, args = onekAraligi("task-abz")
	assert.Equal(t, []interface{}{"task-abz", "task-ab{"}, args)

	// A last byte that is the last one a text can hold gives way at the byte before
	_, args = onekAraligi("a\xff")
	assert.Equal(t, []interface{}{"a\xff", "b"}, args)

	// A text of such bytes alone has no text after it
	kosul, args = onekAraligi("\xff")
	assert.Equal(t, "id >= ?", kosul)
	assert.Equal(t, []interface{}{"\xff"}, args)
}

// TestTheStartOfAnIDIsLookedForInTheIndexOfTheIDs checks that the tasks whose ID starts
// with a text are found through the index of the IDs: the plan of the query searches
// that index and goes through no table row by row, as a comparison on a part of every
// ID would, for each call of a tool with a short ID
func TestTheStartOfAnIDIsLookedForInTheIndexOfTheIDs(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec(`CREATE TABLE gorevler (id TEXT PRIMARY KEY)`)
	require.NoError(t, err)

	kosul, args := onekAraligi("aaaabbbb")
	rows, err := db.Query(`EXPLAIN QUERY PLAN SELECT id FROM gorevler WHERE `+kosul+` ORDER BY id`, args...)
	require.NoError(t, err)

	var plan []string
	for rows.Next() {
		var selected, order, from int
		var detail string
		require.NoError(t, rows.Scan(&selected, &order, &from, &detail))
		plan = append(plan, detail)
	}
	require.NoError(t, rows.Err())
	require.NoError(t, rows.Close())
	if assert.Len(t, plan, 1) {
		assert.Regexp(t, `SEARCH gorevler USING (COVERING )?INDEX`, plan[0])
		assert.Contains(t, plan[0], "(id>? AND id<?)")
	}

	// The read answers the IDs in the order of the IDs, and none when no ID starts
	// with the text
	vy := &VeriYonetici{db: db, keysInClear: &sync.Map{}}
	for _, id := range []string{"aaaabbbb-2", "aaaabbbb-1", "ccccdddd"} {
		_, err := db.Exec(`INSERT INTO gorevler (id) VALUES (?)`, id)
		require.NoError(t, err)
	}
	eslesenler, err := vy.onekEslesenleri("aaaabbbb", "")
	require.NoError(t, err)
	assert.Equal(t, []string{"aaaabbbb-1", "aaaabbbb-2"}, eslesenler)

	eslesenler, err = vy.onekEslesenleri("zzzzzzzz", "")
	require.NoError(t, err)
	assert.Empty(t, eslesenler)
}
