package testing

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
)

// StoreTask stores a pending task through the data manager of iy with the title, the
// description, the priority, the project, the due date (YYYY-MM-DD, empty for none)
// and the tags given, and answers it. It is for a test which needs a task and does not
// test how one is made from a template
func StoreTask(ctx context.Context, iy *gorev.IsYonetici, baslik, aciklama, oncelik, projeID, sonTarihStr string, etiketIsimleri []string) (*gorev.Gorev, error) {
	var sonTarih *time.Time
	if sonTarihStr != "" {
		tarih, err := time.Parse(constants.DateFormatISO, sonTarihStr)
		if err != nil {
			return nil, fmt.Errorf("the due date %s: %w", sonTarihStr, err)
		}
		sonTarih = &tarih
	}

	task := &gorev.Gorev{
		ID:          uuid.New().String(),
		Title:       baslik,
		Description: aciklama,
		Priority:    oncelik,
		Status:      constants.TaskStatusPending,
		ProjeID:     projeID,
		WorkspaceID: iy.GetWorkspaceID(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		DueDate:     sonTarih,
	}
	vy := iy.VeriYonetici()
	if err := vy.GorevKaydet(ctx, task); err != nil {
		return nil, fmt.Errorf("store the task %s: %w", baslik, err)
	}
	if len(etiketIsimleri) > 0 {
		etiketler, err := vy.EtiketleriGetirVeyaOlustur(ctx, etiketIsimleri)
		if err != nil {
			return nil, fmt.Errorf("the tags of the task %s: %w", baslik, err)
		}
		if err := vy.GorevEtiketleriniAyarla(ctx, task.ID, etiketler); err != nil {
			return nil, fmt.Errorf("set the tags of the task %s: %w", baslik, err)
		}
		task.Tags = etiketler
	}
	return task, nil
}
