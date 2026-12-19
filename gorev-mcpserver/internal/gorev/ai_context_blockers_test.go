package gorev_test

import (
	"context"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTheSummaryAndTheBlockedQueryListTheTasksThatWait checks that the summary of the
// AI context and its query for blocked tasks name a task that waits for another one:
// the count of the links that hold a task back is read before it is
func TestTheSummaryAndTheBlockedQueryListTheTasksThatWait(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	ctx := context.Background()
	alan := yeniKimlikAlani(t)
	acy := gorev.YeniAIContextYonetici(alan.vy)

	summary, err := acy.GetContextSummary(ctx)
	require.NoError(t, err)
	assert.Empty(t, summary.Blockers, "no task waits for another one yet")
	blocked, err := acy.NLPQuery(ctx, "blokaj")
	require.NoError(t, err)
	assert.Empty(t, blocked, "no task waits for another one yet")

	// The first of the two tasks that share the start of their ID waits for the
	// single task; the other one waits for nothing
	_, err = alan.iy.GorevBagimlilikEkle(ctx, alan.tek.ID, alan.ortak1.ID, constants.DependencyTypeDependsOn)
	require.NoError(t, err)

	summary, err = acy.GetContextSummary(ctx)
	require.NoError(t, err)
	require.Len(t, summary.Blockers, 1, "the summary lists the task that waits")
	assert.Equal(t, alan.ortak1.ID, summary.Blockers[0].ID)
	assert.Equal(t, 1, summary.Blockers[0].UncompletedDependencyCount)

	blocked, err = acy.NLPQuery(ctx, "blokaj")
	require.NoError(t, err)
	require.Len(t, blocked, 1, "the query lists the task that waits")
	assert.Equal(t, alan.ortak1.ID, blocked[0].ID)
	assert.Equal(t, 1, blocked[0].UncompletedDependencyCount)
}
