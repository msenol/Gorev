package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTheRoutesKeepTheRulesOfTheBusinessLayer checks that a task is edited and deleted
// through the business layer, as a tool of the MCP server edits and deletes it: a task
// which waits for a task that is not completed is not started, a task with a subtask which
// is not completed does not complete, and a task is not deleted under its subtasks. Each
// is answered with 400 and nothing is written
func TestTheRoutesKeepTheRulesOfTheBusinessLayer(t *testing.T) {
	server, vy := setupTaskIDServer(t)
	ctx := context.Background()
	iy := gorev.YeniIsYonetici(vy)

	onceki, err := testinghelpers.StoreTask(ctx, iy, "Önceki görev", "", constants.PriorityMedium, "", "", nil)
	require.NoError(t, err)
	bekleyen, err := testinghelpers.StoreTask(ctx, iy, "Bekleyen görev", "", constants.PriorityMedium, "", "", nil)
	require.NoError(t, err)
	ust, err := testinghelpers.StoreTask(ctx, iy, "Üst görev", "", constants.PriorityMedium, "", "", nil)
	require.NoError(t, err)
	alt, err := testinghelpers.StoreTask(ctx, iy, "Alt görev", "", constants.PriorityMedium, "", "", nil)
	require.NoError(t, err)

	// Bekleyen waits for Onceki, and Alt is a subtask of Üst
	require.NoError(t, vy.BaglantiEkle(ctx, &gorev.Baglanti{
		SourceID:       onceki.ID,
		TargetID:       bekleyen.ID,
		ConnectionType: constants.DependencyTypeDependsOn,
	}))
	require.NoError(t, vy.GorevGuncelle(ctx, alt.ID, map[string]interface{}{"parent_id": ust.ID}))

	yol := "/api/v1/tasks/"
	tests := []struct {
		name   string
		method string
		path   string
		body   interface{}
		want   string
	}{
		{
			name:   "a start over a task that is not completed",
			method: http.MethodPut,
			path:   yol + bekleyen.ID,
			body:   map[string]interface{}{"status": constants.TaskStatusInProgress},
			want: "failed to update task " + bekleyen.ID + ": " + i18n.TWithLang("en", "error.taskCannotStartDependencies", map[string]interface{}{
				"Dependencies": []string{"Önceki görev"},
			}),
		},
		{
			name:   "a completion over a subtask that is not completed",
			method: http.MethodPut,
			path:   yol + ust.ID,
			body:   map[string]interface{}{"status": constants.TaskStatusCompleted},
			want:   "failed to update task " + ust.ID + ": " + i18n.TWithLang("en", "error.taskCannotCompleteSubtasks", nil),
		},
		{
			name:   "a deletion under a subtask",
			method: http.MethodDelete,
			path:   yol + ust.ID,
			want:   "failed to delete task with ID " + ust.ID + ": " + i18n.TWithLang("en", "error.taskHasSubtasksCannotDelete", map[string]interface{}{"Count": 1}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, tt.method, tt.path, tt.body)
			assert.Equal(t, http.StatusBadRequest, status)
			assert.Equal(t, tt.want, envelope.Message)
		})
	}

	// Nothing was written: the tasks are pending as they were, and all four are there
	for _, id := range []string{bekleyen.ID, ust.ID} {
		task, err := vy.GorevGetir(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, constants.TaskStatusPending, task.Status)
	}
	for _, id := range []string{onceki.ID, bekleyen.ID, ust.ID, alt.ID} {
		_, err := vy.GorevGetir(ctx, id)
		require.NoError(t, err)
	}

	// The task Bekleyen waits for completed: one request changes its status, its priority
	// and its title
	require.NoError(t, iy.GorevDurumGuncelle(ctx, onceki.ID, constants.TaskStatusCompleted))
	status, envelope := callAPI(t, server, http.MethodPut, yol+bekleyen.ID, map[string]interface{}{
		"status":   constants.TaskStatusInProgress,
		"priority": constants.PriorityHigh,
		"title":    "Yeni başlık",
	})
	require.Equal(t, http.StatusOK, status, envelope.Message)

	var task gorev.Gorev
	require.NoError(t, json.Unmarshal(envelope.Data, &task))
	assert.Equal(t, constants.TaskStatusInProgress, task.Status)
	assert.Equal(t, constants.PriorityHigh, task.Priority)
	assert.Equal(t, "Yeni başlık", task.Title)

	// The subtask deleted first, its parent goes after it
	status, envelope = callAPI(t, server, http.MethodDelete, yol+alt.ID, nil)
	require.Equal(t, http.StatusOK, status, envelope.Message)
	status, envelope = callAPI(t, server, http.MethodDelete, yol+ust.ID, nil)
	require.Equal(t, http.StatusOK, status, envelope.Message)
	_, err = vy.GorevGetir(ctx, ust.ID)
	assert.ErrorIs(t, err, sql.ErrNoRows)
}
