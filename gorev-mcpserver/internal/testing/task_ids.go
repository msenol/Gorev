package testing

import (
	"context"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
)

// The tasks of the short ID fixtures: one whose ID nothing else starts with, and two
// that share their first characters
const (
	TekID    = "ccccdddd-1111-2222-3333-444444444444"
	OrtakID1 = "aaaabbbb-9999-8888-7777-666666666666"
	OrtakID2 = "aaaabbbb-9999-8888-7777-000000000000"

	// TekBas is the start of TekID, which names it alone
	TekBas = "ccccdddd"
	// OrtakBas is the start that OrtakID1 and OrtakID2 share: it names neither alone
	OrtakBas = "aaaabbbb"
	// Ortak1Bas and Ortak2Bas are longer starts, which name one of the two each
	Ortak1Bas = "aaaabbbb-9999-8888-7777-6666"
	Ortak2Bas = "aaaabbbb-9999-8888-7777-0000"
)

// SeedShortIDTasks writes the three tasks into the data manager: pending, of medium
// priority, without a project, tags or due date
func SeedShortIDTasks(t testing.TB, vy gorev.VeriYoneticiInterface) {
	t.Helper()

	simdi := time.Now()
	for _, task := range []*gorev.Gorev{
		{ID: TekID, Title: "Tek başına"},
		{ID: OrtakID1, Title: "Ortaklardan biri"},
		{ID: OrtakID2, Title: "Ortaklardan öteki"},
	} {
		task.Status = constants.TaskStatusPending
		task.Priority = constants.PriorityMedium
		task.CreatedAt = simdi
		task.UpdatedAt = simdi
		if err := vy.GorevKaydet(context.Background(), task); err != nil {
			t.Fatalf("the task %s could not be written: %v", task.ID, err)
		}
	}
}
