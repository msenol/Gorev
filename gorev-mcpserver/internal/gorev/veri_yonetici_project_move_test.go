package gorev

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// guncellemeKaydedici records the tasks an update event was emitted for
type guncellemeKaydedici struct {
	EventEmitter
	guncellenen []string
}

func (k *guncellemeKaydedici) EmitTaskUpdated(_, taskID string, _ map[string]interface{}) {
	k.guncellenen = append(k.guncellenen, taskID)
}

// TestGorevGuncelle_ProjectChangeMovesTheTasksBelow checks that a task and the tasks
// below it stay in one project: an update that names a project moves all of them, and
// the clients hear of every task that moved.
func TestGorevGuncelle_ProjectChangeMovesTheTasksBelow(t *testing.T) {
	vy := openFileVeriYonetici(t)
	// The recorder hears the updates only: the tasks below are stored without it
	kaydedici := &guncellemeKaydedici{}

	ctx := context.Background()
	kaynak, err := vy.ProjeOlustur(ctx, "Source", "")
	require.NoError(t, err)
	hedef, err := vy.ProjeOlustur(ctx, "Target", "")
	require.NoError(t, err)

	kaydet := func(title, parentID string) *Gorev {
		task := &Gorev{
			ID:       uuid.New().String(),
			Title:    title,
			Status:   constants.TaskStatusPending,
			Priority: constants.PriorityMedium,
			ProjeID:  kaynak.ID,
			ParentID: parentID,
		}
		require.NoError(t, vy.GorevKaydet(ctx, task))
		return task
	}
	kok := kaydet("Root", "")
	cocuk := kaydet("Child", kok.ID)
	torun := kaydet("Grandchild", cocuk.ID)
	baska := kaydet("Unrelated", "")
	vy.eventEmitter = kaydedici

	projesi := func(task *Gorev) string {
		okunan, err := vy.GorevGetir(ctx, task.ID)
		require.NoError(t, err)
		return okunan.ProjeID
	}
	guncelle := func(task *Gorev, params map[string]interface{}) []string {
		kaydedici.guncellenen = nil
		require.NoError(t, vy.GorevGuncelle(ctx, task.ID, params))
		return append([]string(nil), kaydedici.guncellenen...)
	}

	// The whole tree moves, and nothing else
	olaylar := guncelle(kok, map[string]interface{}{"project_id": hedef.ID, "updated_at": time.Now()})
	for _, task := range []*Gorev{kok, cocuk, torun} {
		assert.Equal(t, hedef.ID, projesi(task), "%s moved", task.Title)
	}
	assert.Equal(t, kaynak.ID, projesi(baska), "a task outside the tree stays")
	assert.ElementsMatch(t, []string{kok.ID, cocuk.ID, torun.ID}, olaylar, "one event per task that moved")

	// The project it is already in: nothing below moves, only the task itself is announced
	olaylar = guncelle(kok, map[string]interface{}{"project_id": hedef.ID})
	assert.ElementsMatch(t, []string{kok.ID}, olaylar)
	assert.Equal(t, hedef.ID, projesi(torun))

	// An update that names no project leaves the tasks below alone
	olaylar = guncelle(kok, map[string]interface{}{"priority": "yuksek"})
	assert.ElementsMatch(t, []string{kok.ID}, olaylar)
	assert.Equal(t, hedef.ID, projesi(cocuk))
}
