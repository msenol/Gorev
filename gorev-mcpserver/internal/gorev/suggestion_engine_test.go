package gorev

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/veri"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDaysUntilDue pins that the days until a due date are whole calendar days, in
// UTC, whatever the hour and the zone of the clock
func TestDaysUntilDue(t *testing.T) {
	// Half an hour before midnight in UTC, already the next day in Istanbul
	now := time.Date(2026, 12, 18, 23, 30, 0, 0, time.UTC)
	inIstanbul := now.In(time.FixedZone("Istanbul", 3*60*60))
	due := func(day int) time.Time { return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC) }

	assert.Equal(t, 0, daysUntilDue(now, due(18)), "due today, late in the day")
	assert.Equal(t, 1, daysUntilDue(now, due(19)))
	assert.Equal(t, 3, daysUntilDue(now, due(21)))
	assert.Equal(t, -1, daysUntilDue(now, due(17)))
	assert.Equal(t, 3, daysUntilDue(inIstanbul, due(21)), "the zone of the clock does not move the day")
}

// TestDeadlineSuggestionsCountCalendarDays pins that a task due today is a deadline
// risk and not overdue. The engine counted fractions of 24 hours from the due date,
// so a task due in three days stopped being a risk in the first hours of the day east
// of UTC, and one due today was "0 days overdue" from midnight on
func TestDeadlineSuggestionsCountCalendarDays(t *testing.T) {
	vy, err := YeniVeriYoneticiWithMigrationsFS(":memory:", veri.MigrationsFS())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, vy.Kapat()) })

	// Half an hour before midnight in UTC
	now := time.Date(2026, 12, 18, 23, 30, 0, 0, time.UTC)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	task := func(title string, dueInDays int, status string) string {
		due := today.AddDate(0, 0, dueInDays)
		id := uuid.New().String()
		require.NoError(t, vy.GorevKaydet(context.Background(), &Gorev{
			ID:        id,
			Title:     title,
			Status:    status,
			Priority:  constants.PriorityMedium,
			DueDate:   &due,
			CreatedAt: now,
			UpdatedAt: now,
		}))
		return id
	}
	dueToday := task("Due today", 0, constants.TaskStatusPending)
	dueSoon := task("Due in three days", 3, constants.TaskStatusPending)
	late := task("Three days late", -3, constants.TaskStatusPending)
	task("Done yesterday", -1, constants.TaskStatusCompleted)

	suggestions, err := NewSuggestionEngine(vy).generateDeadlineRiskSuggestions(context.Background(), now, SuggestionRequest{})
	require.NoError(t, err)

	byTask := map[string]Suggestion{}
	for _, suggestion := range suggestions {
		assert.Equal(t, "deadline_risk", suggestion.Type)
		byTask[suggestion.TaskID] = suggestion
	}
	require.Len(t, byTask, 3, "a completed task is not looked at, whatever its due date")
	assert.Equal(t, 0, byTask[dueToday].Context["days_until"])
	assert.Equal(t, 3, byTask[dueSoon].Context["days_until"])
	assert.Equal(t, 3, byTask[late].Context["days_overdue"])
}
