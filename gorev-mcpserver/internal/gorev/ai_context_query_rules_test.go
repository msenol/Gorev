package gorev

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/require"
)

// TestAPhraseOfAQueryIsAnsweredAsItAsks pins what the query in natural language
// answers for its phrases. "yüksek öncelik" gives the tasks of high priority,
// whatever their status: it gave the pending ones. "tamamlanmamış" gives the
// tasks which are not completed, pending or in progress: it gave the pending
// ones. Where a query holds two of its phrases, the one the query names first
// answers, at every run: the phrases were tried in the order of a map, which
// changes at every run. And "blokaj" gives the error of the data layer, as the
// other phrases do: it gave no task and no error
func TestAPhraseOfAQueryIsAnsweredAsItAsks(t *testing.T) {
	vy := NewMockVeriYonetici()
	acy := YeniAIContextYonetici(vy)
	now := time.Now()
	high := &Gorev{ID: "high", Title: "Write the release notes", Status: constants.TaskStatusPending, Priority: constants.PriorityHigh, CreatedAt: now}
	low := &Gorev{ID: "low", Title: "Login form", Status: constants.TaskStatusPending, Priority: constants.PriorityLow, CreatedAt: now}
	running := &Gorev{ID: "running", Title: "Draw the diagram", Status: constants.TaskStatusInProgress, Priority: constants.PriorityLow, CreatedAt: now}
	done := &Gorev{ID: "done", Title: "Read the report", Status: constants.TaskStatusCompleted, Priority: constants.PriorityLow, CreatedAt: now}
	for _, task := range []*Gorev{high, low, running, done} {
		vy.gorevler[task.ID] = task
	}

	for _, tt := range []struct {
		name, query string
		answered    []string
	}{
		{"yüksek öncelik gives the tasks of high priority", "yüksek öncelik", []string{high.ID}},
		{"tamamlanmamış gives the tasks which are not completed", "tamamlanmamış", []string{high.ID, low.ID, running.ID}},
		{"of two phrases, the one named first answers", "yüksek öncelik tamamlanan görevler", []string{high.ID}},
		{"the other order names the other one first", "tamamlanan görevler, yüksek öncelik olanlar", []string{done.ID}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for run := 0; run < 200; run++ {
				tasks, err := acy.NLPQuery(context.Background(), tt.query)
				require.NoError(t, err)
				answered := make([]string, 0, len(tasks))
				for _, task := range tasks {
					answered = append(answered, task.ID)
				}
				require.ElementsMatch(t, tt.answered, answered, "at every run")
			}
		})
	}

	t.Run("blokaj gives the error of the data layer", func(t *testing.T) {
		vy.shouldReturnError = true
		vy.errorToReturn = errors.New("the database is closed")
		t.Cleanup(func() { vy.shouldReturnError = false })

		_, err := acy.NLPQuery(context.Background(), "blokaj")
		require.ErrorIs(t, err, vy.errorToReturn)
	})
}
