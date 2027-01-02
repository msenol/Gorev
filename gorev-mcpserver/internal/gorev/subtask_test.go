package gorev

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/veri"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAltGorevOperations(t *testing.T) {
	vy, err := YeniVeriYoneticiWithMigrationsFS(":memory:", veri.MigrationsFS())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, vy.Kapat()) })

	// Proje oluştur
	proje := &Proje{
		ID:         uuid.New().String(),
		Name:       "Test Projesi",
		Definition: "Test açıklaması",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	err = vy.ProjeKaydet(context.Background(), proje)
	require.NoError(t, err)

	// Ana görev oluştur
	anaGorev := &Gorev{
		ID:          uuid.New().String(),
		Title:       "Ana Görev",
		Description: "Ana görev açıklaması",
		Status:      "beklemede",
		Priority:    "yuksek",
		ProjeID:     proje.ID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err = vy.GorevKaydet(context.Background(), anaGorev)
	require.NoError(t, err)

	t.Run("Create Subtask", func(t *testing.T) {
		altGorev := &Gorev{
			ID:          uuid.New().String(),
			Title:       "Alt Görev 1",
			Description: "Alt görev açıklaması",
			Status:      "beklemede",
			Priority:    "orta",
			ProjeID:     proje.ID,
			ParentID:    anaGorev.ID,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		err = vy.GorevKaydet(context.Background(), altGorev)
		assert.NoError(t, err)

		// Alt görevi getir ve kontrol et
		gorev, err := vy.GorevGetir(context.Background(), altGorev.ID)
		assert.NoError(t, err)
		assert.Equal(t, anaGorev.ID, gorev.ParentID)
	})

	t.Run("Get Direct Subtasks", func(t *testing.T) {
		// İkinci alt görev oluştur
		altGorev2 := &Gorev{
			ID:          uuid.New().String(),
			Title:       "Alt Görev 2",
			Description: "İkinci alt görev",
			Status:      "beklemede",
			Priority:    "dusuk",
			ProjeID:     proje.ID,
			ParentID:    anaGorev.ID,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		err = vy.GorevKaydet(context.Background(), altGorev2)
		require.NoError(t, err)

		// Alt görevleri getir
		altGorevler, err := vy.AltGorevleriGetir(context.Background(), anaGorev.ID)
		assert.NoError(t, err)
		assert.Len(t, altGorevler, 2)
	})

	t.Run("Get Parent Tasks", func(t *testing.T) {
		// Alt görevin alt görevi oluştur (3. seviye)
		altGorevler, _ := vy.AltGorevleriGetir(context.Background(), anaGorev.ID)
		altAltGorev := &Gorev{
			ID:          uuid.New().String(),
			Title:       "Alt Alt Görev",
			Description: "3. seviye görev",
			Status:      "beklemede",
			Priority:    "orta",
			ProjeID:     proje.ID,
			ParentID:    altGorevler[0].ID,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		err = vy.GorevKaydet(context.Background(), altAltGorev)
		require.NoError(t, err)

		// Üst görevleri getir
		ustGorevler, err := vy.UstGorevleriGetir(context.Background(), altAltGorev.ID)
		assert.NoError(t, err)
		assert.GreaterOrEqual(t, len(ustGorevler), 1)
	})

	t.Run("Update Parent ID", func(t *testing.T) {
		// Yeni ana görev oluştur
		yeniAnaGorev := &Gorev{
			ID:          uuid.New().String(),
			Title:       "Yeni Ana Görev",
			Description: "Taşıma için yeni ana görev",
			Status:      "beklemede",
			Priority:    "orta",
			ProjeID:     proje.ID,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		err = vy.GorevKaydet(context.Background(), yeniAnaGorev)
		require.NoError(t, err)

		// Alt görevi taşı
		altGorevler, _ := vy.AltGorevleriGetir(context.Background(), anaGorev.ID)
		err = vy.ParentIDGuncelle(context.Background(), altGorevler[0].ID, yeniAnaGorev.ID)
		assert.NoError(t, err)

		// Kontrol et
		tasinanGorev, err := vy.GorevGetir(context.Background(), altGorevler[0].ID)
		assert.NoError(t, err)
		assert.Equal(t, yeniAnaGorev.ID, tasinanGorev.ParentID)
	})

	t.Run("Circular Dependency Check", func(t *testing.T) {
		// Kendisine parent olamaz
		daireVar, err := vy.DaireBagimliligiKontrolEt(context.Background(), anaGorev.ID, anaGorev.ID)
		assert.NoError(t, err)
		assert.True(t, daireVar)

		// Alt görev ana göreve parent olamaz
		altGorevler, _ := vy.AltGorevleriGetir(context.Background(), anaGorev.ID)
		if len(altGorevler) > 0 {
			daireVar, err = vy.DaireBagimliligiKontrolEt(context.Background(), anaGorev.ID, altGorevler[0].ID)
			assert.NoError(t, err)
			assert.True(t, daireVar)
		}
	})

	t.Run("Task Hierarchy Info", func(t *testing.T) {
		hiyerarsi, err := vy.GorevHiyerarsiGetir(context.Background(), anaGorev.ID)
		assert.NoError(t, err)
		assert.NotNil(t, hiyerarsi)
		assert.Equal(t, anaGorev.ID, hiyerarsi.Gorev.ID)
		assert.GreaterOrEqual(t, hiyerarsi.TotalSubtasks, 1)
	})
}

func TestIsYonetici_AltGorevOperations(t *testing.T) {
	// The messages of the manager need the bundles, whatever ran before this test
	_ = i18n.Initialize()
	mockVY := NewMockVeriYonetici()
	iy := YeniIsYonetici(mockVY)

	// Test projesi ekle
	proje := &Proje{
		ID:        "proje-1",
		Name:      "Test Projesi",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	mockVY.projeler[proje.ID] = proje

	// Ana görev ekle
	anaGorev := &Gorev{
		ID:        "gorev-1",
		Title:     "Ana Görev",
		Status:    "beklemede",
		Priority:  "yuksek",
		ProjeID:   proje.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	mockVY.gorevler[anaGorev.ID] = anaGorev

	t.Run("Create Subtask", func(t *testing.T) {
		altGorev, err := iy.AltGorevOlustur(context.Background(),
			anaGorev.ID,
			"Alt Görev",
			"Alt görev açıklaması",
			"orta",
			"",
			[]string{"test", "altgorev"},
		)

		assert.NoError(t, err)
		assert.NotNil(t, altGorev)
		assert.Equal(t, anaGorev.ID, altGorev.ParentID)
		assert.Equal(t, proje.ID, altGorev.ProjeID)
		assert.Equal(t, "Alt Görev", altGorev.Title)
	})

	t.Run("Create Subtask - Parent Not Found", func(t *testing.T) {
		altGorev, err := iy.AltGorevOlustur(context.Background(),
			"olmayan-gorev",
			"Alt Görev",
			"Açıklama",
			"orta",
			"",
			nil,
		)

		assert.Error(t, err)
		assert.Nil(t, altGorev)
		assert.Contains(t, err.Error(), "görev bulunamadı: olmayan-gorev")
	})

	t.Run("Change Parent Task", func(t *testing.T) {
		// Yeni ana görev ekle
		yeniAnaGorev := &Gorev{
			ID:        "gorev-2",
			Title:     "Yeni Ana Görev",
			Status:    "beklemede",
			Priority:  "orta",
			ProjeID:   proje.ID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		mockVY.gorevler[yeniAnaGorev.ID] = yeniAnaGorev

		// Alt görev ekle
		altGorev := &Gorev{
			ID:        "altgorev-1",
			Title:     "Alt Görev",
			Status:    "beklemede",
			Priority:  "orta",
			ProjeID:   proje.ID,
			ParentID:  anaGorev.ID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		mockVY.gorevler[altGorev.ID] = altGorev

		err := iy.GorevUstDegistir(context.Background(), altGorev.ID, yeniAnaGorev.ID)
		assert.NoError(t, err)
		assert.Equal(t, yeniAnaGorev.ID, mockVY.gorevler[altGorev.ID].ParentID)
	})

	t.Run("Delete Task with Subtasks Should Fail", func(t *testing.T) {
		// Alt görev ekle
		altGorev := &Gorev{
			ID:        "altgorev-2",
			Title:     "Silinmeyi engelleyen alt görev",
			Status:    "beklemede",
			Priority:  "orta",
			ProjeID:   proje.ID,
			ParentID:  anaGorev.ID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		mockVY.gorevler[altGorev.ID] = altGorev

		err := iy.GorevSil(context.Background(), anaGorev.ID)
		assert.Error(t, err)
		// Check for i18n key or translated text
		errMsg := err.Error()
		if !strings.Contains(errMsg, "taskHasSubtasksCannotDelete") && !strings.Contains(errMsg, "bu görev silinemez") {
			t.Errorf("Expected subtask deletion error, got: %s", errMsg)
		}
	})

	t.Run("Complete Task with Incomplete Subtasks Should Fail", func(t *testing.T) {
		// Alt görevi beklemede durumunda ekle
		altGorev := &Gorev{
			ID:        "altgorev-3",
			Title:     "Tamamlanmamış alt görev",
			Status:    "beklemede",
			Priority:  "orta",
			ProjeID:   proje.ID,
			ParentID:  anaGorev.ID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		mockVY.gorevler[altGorev.ID] = altGorev

		err := iy.GorevDurumGuncelle(context.Background(), anaGorev.ID, "tamamlandi")
		assert.Error(t, err)
		// Check for i18n key or translated text
		errMsg := err.Error()
		if !strings.Contains(errMsg, "taskCannotCompleteSubtasks") && !strings.Contains(errMsg, "bu görev tamamlanamaz") {
			t.Errorf("Expected subtask completion error, got: %s", errMsg)
		}
	})
}

// TestHierarchyQueriesEndOnACircleInTheTable pins that the recursive queries of the
// hierarchy end when the table holds a circle, which a file imported with its IDs
// kept can write: with UNION ALL they never returned
func TestHierarchyQueriesEndOnACircleInTheTable(t *testing.T) {
	vy, err := YeniVeriYoneticiWithMigrationsFS(":memory:", veri.MigrationsFS())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, vy.Kapat()) })

	task := func(title string) string {
		id := uuid.New().String()
		require.NoError(t, vy.GorevKaydet(context.Background(), &Gorev{
			ID:        id,
			Title:     title,
			Status:    constants.TaskStatusPending,
			Priority:  constants.PriorityMedium,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}))
		return id
	}
	// Two tasks, each the parent of the other. The handlers refuse to write such a
	// circle, so it is written the way a file with its IDs kept would
	first := task("First")
	second := task("Second")
	_, err = vy.db.Exec(`UPDATE gorevler SET parent_id = ? WHERE id = ?`, second, first)
	require.NoError(t, err)
	_, err = vy.db.Exec(`UPDATE gorevler SET parent_id = ? WHERE id = ?`, first, second)
	require.NoError(t, err)

	// returns runs a query and fails the test when it has not returned in a while
	returns := func(name string, query func() error) {
		t.Helper()
		done := make(chan error, 1)
		go func() { done <- query() }()
		select {
		case err := <-done:
			assert.NoError(t, err)
		case <-time.After(30 * time.Second):
			t.Fatalf("%s did not return on a circle in the table", name)
		}
	}

	returns("the tasks above a task", func() error {
		above, err := vy.UstGorevleriGetir(context.Background(), first)
		if err != nil {
			return err
		}
		assert.Len(t, above, 2)
		return nil
	})
	returns("the tasks below a task", func() error {
		rows, err := vy.db.Query(altGorevlerSorgusu+` SELECT id FROM alt_gorevler`, first)
		if err != nil {
			return err
		}
		defer releaseCursor(rows)
		var below []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			below = append(below, id)
		}
		assert.Len(t, below, 2)
		return rows.Err()
	})
	returns("the counts of the hierarchy", func() error {
		hierarchy, err := vy.GorevHiyerarsiGetir(context.Background(), first)
		if err != nil {
			return err
		}
		assert.Equal(t, 2, hierarchy.TotalSubtasks)
		assert.Len(t, hierarchy.ParentTasks, 2)
		return nil
	})
	returns("the check of a circle", func() error {
		circular, err := vy.DaireBagimliligiKontrolEt(context.Background(), first, second)
		if err != nil {
			return err
		}
		assert.True(t, circular)
		return nil
	})
}
