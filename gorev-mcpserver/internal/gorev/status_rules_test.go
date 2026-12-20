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

// TestABulkUpdateTakesTheRulesOfAChangeOfStatus checks the update of many tasks over a
// workspace database: a task which waits for a task that is not completed is not started,
// and a task with a subtask that is not completed does not complete. Such a task is among
// the failed ones, by its full ID with the reason of the rule, and it stays as it was;
// the other tasks of the operation are changed. Once nothing holds a task back, it moves
func TestABulkUpdateTakesTheRulesOfAChangeOfStatus(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	ctx := context.Background()
	alan := yeniKimlikAlani(t)
	acy := gorev.YeniAIContextYonetici(alan.vy)

	// ortak1 waits for tek, which is not completed; tek2 has a subtask which is not completed
	_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.tek.ID, alan.ortak1.ID, constants.DependencyTypeDependsOn)
	require.NoError(t, err)
	_, err = alan.iy.AltGorevOlustur(ctx, alan.tek2.ID, "Subtask", "", "", "", nil)
	require.NoError(t, err)

	durumu := func(id string) string {
		task, err := alan.vy.GorevGetir(ctx, id)
		require.NoError(t, err)
		return task.Status
	}
	toplu := func(durum string, ids ...string) *gorev.BatchUpdateResult {
		updates := make([]gorev.BatchUpdate, 0, len(ids))
		for _, id := range ids {
			updates = append(updates, gorev.BatchUpdate{ID: id, Updates: map[string]interface{}{"status": durum}})
		}
		sonuc, err := acy.BatchUpdate(ctx, updates)
		require.NoError(t, err)
		return sonuc
	}
	bekleyenMesaji := i18n.TWithLang("en", "error.taskCannotStartDependencies", map[string]interface{}{
		"Dependencies": []string{alan.tek.Title},
	})

	// tek starts; ortak1 waits for it and stays pending, among the failed ones
	sonuc := toplu(constants.TaskStatusInProgress, alan.tek.ID, alan.ortak1.ID)
	assert.Equal(t, []string{alan.tek.ID}, sonuc.Successful)
	require.Len(t, sonuc.Failed, 1)
	assert.Equal(t, alan.ortak1.ID, sonuc.Failed[0].TaskID)
	assert.Equal(t, bekleyenMesaji, sonuc.Failed[0].Error)
	assert.Equal(t, constants.TaskStatusInProgress, durumu(alan.tek.ID))
	assert.Equal(t, constants.TaskStatusPending, durumu(alan.ortak1.ID))

	// tek has no subtask and completes; tek2 has one which is not completed and stays pending
	sonuc = toplu(constants.TaskStatusCompleted, alan.tek.ID, alan.tek2.ID)
	assert.Equal(t, []string{alan.tek.ID}, sonuc.Successful)
	require.Len(t, sonuc.Failed, 1)
	assert.Equal(t, alan.tek2.ID, sonuc.Failed[0].TaskID)
	assert.Equal(t, i18n.TWithLang("en", "error.taskCannotCompleteSubtasks", nil), sonuc.Failed[0].Error)
	assert.Equal(t, constants.TaskStatusCompleted, durumu(alan.tek.ID))
	assert.Equal(t, constants.TaskStatusPending, durumu(alan.tek2.ID))

	// Nothing holds ortak1 back any more: it starts, with the start of a task by a view
	sonuc = toplu(constants.TaskStatusInProgress, alan.ortak1.ID)
	assert.Equal(t, []string{alan.ortak1.ID}, sonuc.Successful)
	assert.Empty(t, sonuc.Failed)
	assert.Equal(t, constants.TaskStatusInProgress, durumu(alan.ortak1.ID))
}
