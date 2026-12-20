package gorev

import (
	"context"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTheActionsOfAQueryTakeTheRulesOfAChangeOfStatus checks that a query which asks to
// update or to complete tasks writes nothing while the rule of a change of status holds
// one of them back: a task which waits for a task that is not completed is not started,
// and a task with a subtask that is not completed does not complete. The other tasks of
// the query are left as they are too
func TestTheActionsOfAQueryTakeTheRulesOfAChangeOfStatus(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)
	t.Cleanup(asm.Cleanup)

	first := &Gorev{ID: "first", Title: "First", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium}
	blocked := &Gorev{ID: "blocked", Title: "Waits for the first", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium}
	free := &Gorev{ID: "free", Title: "Waits for nothing", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium}
	parent := &Gorev{ID: "parent", Title: "Parent", Status: constants.TaskStatusInProgress, Priority: constants.PriorityMedium}
	child := &Gorev{ID: "child", Title: "Child", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium, ParentID: parent.ID}
	for _, task := range []*Gorev{first, blocked, free, parent, child} {
		vy.gorevler[task.ID] = task
	}
	vy.baglantilar = append(vy.baglantilar, &Baglanti{
		ID: "link", SourceID: first.ID, TargetID: blocked.ID, ConnectionType: constants.DependencyTypeDependsOn,
	})

	intent := func(action string, refs ...string) *QueryIntent {
		return &QueryIntent{Action: action, Parameters: map[string]interface{}{"task_references": refs}}
	}
	tests := []struct {
		name   string
		intent *QueryIntent
	}{
		{
			name: "a task which waits for a task that is not completed is not started",
			intent: func() *QueryIntent {
				sorgu := intent("update", free.ID, blocked.ID)
				sorgu.Filters = map[string]interface{}{"durum": constants.TaskStatusInProgress}
				return sorgu
			}(),
		},
		{
			name:   "a task with a subtask that is not completed does not complete",
			intent: intent("complete", free.ID, parent.ID),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			once := map[string]string{}
			for id, task := range vy.gorevler {
				once[id] = task.Status
			}

			_, err := asm.executeAction(context.Background(), tt.intent)

			require.Error(t, err)
			assert.True(t, IsInvalidInput(err), err.Error())
			for id, task := range vy.gorevler {
				assert.Equal(t, once[id], task.Status, "the task %s", id)
			}
		})
	}

	// A query which nothing holds back moves every task it names
	_, err := asm.executeAction(context.Background(), intent("complete", first.ID, free.ID))
	require.NoError(t, err)
	assert.Equal(t, constants.TaskStatusCompleted, vy.gorevler[first.ID].Status)
	assert.Equal(t, constants.TaskStatusCompleted, vy.gorevler[free.ID].Status)

	_, err = asm.executeAction(context.Background(), intent("update", blocked.ID))
	require.NoError(t, err)
}
