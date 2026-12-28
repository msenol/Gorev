package gorev

import (
	"context"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestASearchInNaturalLanguageChangesNoTask pins that a query in natural language
// only reads: whatever words it holds, no task is made, changed or removed by it.
// The query was read as an action once, by a path which could end or remove the
// tasks it named through the search; that path is gone
func TestASearchInNaturalLanguageChangesNoTask(t *testing.T) {
	vy := NewMockVeriYonetici()
	acy := YeniAIContextYonetici(vy)

	now := time.Now()
	newest := &Gorev{ID: "newest", Title: "Write the release notes", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium, CreatedAt: now}
	older := &Gorev{ID: "older", Title: "Login form", Status: constants.TaskStatusInProgress, Priority: constants.PriorityHigh, CreatedAt: now.Add(-time.Hour)}
	vy.gorevler[newest.ID] = newest
	vy.gorevler[older.ID] = older
	before := howTheTasksStand(vy)

	for _, query := range []string{
		"show the last task I closed",
		"remove the last task",
		"complete task #1",
		"create task: review the pull request",
		"tasks done last week",
		"görev #2 tamamla",
	} {
		t.Run(query, func(t *testing.T) {
			tasks, err := acy.NLPQuery(context.Background(), query)
			require.NoError(t, err)

			for _, task := range tasks {
				assert.Contains(t, before, task.ID, "the answer names a task which was there")
			}
			assert.Equal(t, before, howTheTasksStand(vy), "no task was made, changed or removed")
		})
	}
}

// howTheTasksStand gives the status and the title of every task the data holds
func howTheTasksStand(vy *MockVeriYonetici) map[string]string {
	standing := make(map[string]string, len(vy.gorevler))
	for id, task := range vy.gorevler {
		standing[id] = task.Status + " " + task.Title
	}
	return standing
}
