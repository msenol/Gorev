package mcp

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The tasks of the short ID fixtures of internal/testing, under shorter names
const (
	kimlikTek     = testinghelpers.TekID
	kimlikOrtak1  = testinghelpers.OrtakID1
	kimlikOrtak2  = testinghelpers.OrtakID2
	kimlikTekKisa = testinghelpers.TekBas
)

// setupTaskIDHandlers creates handlers on a workspace database on disk that holds the
// three tasks of the short ID fixtures
func setupTaskIDHandlers(t *testing.T) (*Handlers, *gorev.VeriYonetici) {
	t.Helper()

	require.NoError(t, i18n.Initialize())
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	vy, cleanup := testinghelpers.SetupTestDatabase(t, &testinghelpers.TestDatabaseConfig{
		UseTempFile:    true,
		MigrationsPath: constants.TestMigrationsPathMCP,
	})
	t.Cleanup(cleanup)

	testinghelpers.SeedShortIDTasks(t, vy)

	handlers := YeniHandlers(gorev.YeniIsYonetici(vy))
	t.Cleanup(func() { require.NoError(t, handlers.Close()) })
	return handlers, vy
}

// cagir performs a tool call and checks that it is an answer and not a mistake
func cagir(t *testing.T, handlers *Handlers, arac func(map[string]interface{}) (*mcp.CallToolResult, error), params map[string]interface{}) string {
	t.Helper()

	result, err := arac(params)
	require.NoError(t, err)
	require.False(t, result.IsError, "the tool answered with a mistake: %s", getResultText(result))
	return getResultText(result)
}

// TestTheToolsNameATaskByAShortID checks that every tool which addresses a task by its
// ID takes the first characters of the ID, and goes by the full ID of the task from
// there on: what each tool writes names the full ID
func TestTheToolsNameATaskByAShortID(t *testing.T) {
	handlers, vy := setupTaskIDHandlers(t)
	ctx := context.Background()

	oku := func() *gorev.Gorev {
		task, err := vy.GorevGetir(ctx, kimlikTek)
		require.NoError(t, err)
		return task
	}

	t.Run("gorev_detay", func(t *testing.T) {
		metin := cagir(t, handlers, handlers.GorevDetay, map[string]interface{}{"id": kimlikTekKisa})
		assert.Contains(t, metin, "# Tek başına")
		assert.Contains(t, metin, kimlikTek, "the detail names the task by its full ID")
	})

	t.Run("gorev_guncelle with a status", func(t *testing.T) {
		metin := cagir(t, handlers, handlers.GorevGuncelle, map[string]interface{}{
			"id":     kimlikTekKisa,
			"status": constants.TaskStatusInProgress,
		})
		assert.Equal(t, constants.TaskStatusInProgress, oku().Status)
		assert.Contains(t, metin, kimlikTek, "the answer names the task by its full ID")
	})

	t.Run("gorev_guncelle with a priority only", func(t *testing.T) {
		cagir(t, handlers, handlers.GorevGuncelle, map[string]interface{}{
			"id":       kimlikTekKisa,
			"priority": constants.PriorityHigh,
		})
		assert.Equal(t, constants.PriorityHigh, oku().Priority)
	})

	t.Run("gorev_duzenle", func(t *testing.T) {
		cagir(t, handlers, handlers.GorevDuzenle, map[string]interface{}{
			"id":    kimlikTekKisa,
			"title": "Başlığı değişti",
		})
		assert.Equal(t, "Başlığı değişti", oku().Title)
	})

	var altID string
	t.Run("gorev_hierarchy creates a subtask under a short parent", func(t *testing.T) {
		metin := cagir(t, handlers, handlers.GorevHierarchy, map[string]interface{}{
			"action":    constants.ActionCreateSubtask,
			"parent_id": kimlikTekKisa,
			"title":     "Alt görev",
		})
		assert.Contains(t, metin, "Alt görev")
		alt, err := vy.AltGorevleriGetir(ctx, kimlikTek)
		require.NoError(t, err)
		require.Len(t, alt, 1)
		altID = alt[0].ID
	})

	t.Run("gorev_hierarchy moves a task to a short parent", func(t *testing.T) {
		// The second task with the shared start is told apart by more of its ID
		cagir(t, handlers, handlers.GorevHierarchy, map[string]interface{}{
			"action":    constants.ActionChangeParent,
			"task_id":   altID,
			"parent_id": testinghelpers.Ortak2Bas,
		})
		alt, err := vy.GorevGetir(ctx, altID)
		require.NoError(t, err)
		assert.Equal(t, kimlikOrtak2, alt.ParentID)
	})

	t.Run("gorev_hierarchy shows the hierarchy of a short ID", func(t *testing.T) {
		metin := cagir(t, handlers, handlers.GorevHierarchy, map[string]interface{}{
			"action":    constants.ActionShow,
			"parent_id": kimlikTekKisa,
		})
		// The title gorev_duzenle gave it
		assert.Contains(t, metin, "Başlığı değişti")
	})

	t.Run("gorev_context sets the active task", func(t *testing.T) {
		cagir(t, handlers, handlers.GorevContext, map[string]interface{}{
			"action":  constants.ActionSetActive,
			"task_id": kimlikTekKisa,
		})
		aktif, err := handlers.aiContextYonetici.GetActiveTask(ctx)
		require.NoError(t, err)
		require.NotNil(t, aktif)
		assert.Equal(t, kimlikTek, aktif.ID, "the context of the session holds the full ID")
	})

	t.Run("gorev_bulk changes the status", func(t *testing.T) {
		cagir(t, handlers, handlers.GorevBulk, map[string]interface{}{
			"operation": "transition",
			"ids":       []interface{}{kimlikTekKisa},
			"data":      map[string]interface{}{"status": constants.TaskStatusCompleted},
		})
		assert.Equal(t, constants.TaskStatusCompleted, oku().Status)
	})

	t.Run("gorev_bulk adds a tag", func(t *testing.T) {
		cagir(t, handlers, handlers.GorevBulk, map[string]interface{}{
			"operation": "tag",
			"ids":       []interface{}{kimlikTekKisa},
			"data":      map[string]interface{}{"tags": []interface{}{"onetag"}},
		})
		assert.Equal(t, []string{"onetag"}, testinghelpers.SortedTagNames(oku().Tags))
	})

	t.Run("gorev_bulk updates a field", func(t *testing.T) {
		cagir(t, handlers, handlers.GorevBulk, map[string]interface{}{
			"operation": "update",
			"ids":       []interface{}{kimlikTekKisa},
			"data":      map[string]interface{}{"priority": constants.PriorityLow},
		})
		assert.Equal(t, constants.PriorityLow, oku().Priority)
	})

	t.Run("gorev_bagimlilik_ekle links by short IDs", func(t *testing.T) {
		metin := cagir(t, handlers, handlers.GorevBagimlilikEkle, map[string]interface{}{
			"target_id": kimlikTekKisa,
			"source_id": testinghelpers.Ortak1Bas,
		})
		assert.Contains(t, metin, kimlikTek, "the answer names the tasks by their full IDs")
		baglantilar, err := vy.BaglantilariGetir(ctx, kimlikTek)
		require.NoError(t, err)
		require.Len(t, baglantilar, 1)
		assert.Equal(t, kimlikOrtak1, baglantilar[0].SourceID)
		assert.Equal(t, kimlikTek, baglantilar[0].TargetID)
	})

	t.Run("gorev_file_watch_add, list and remove", func(t *testing.T) {
		if handlers.fileWatcher == nil {
			t.Skip("the file watcher could not be started on this machine")
		}
		dosya := filepath.Join(t.TempDir(), "notlar.md")
		require.NoError(t, os.WriteFile(dosya, []byte("# notlar"), 0o600))

		cagir(t, handlers, handlers.GorevFileWatchAdd, map[string]interface{}{
			"task_id": kimlikTekKisa, "file_path": dosya,
		})
		assert.Contains(t, handlers.fileWatcher.GetTaskPaths(kimlikTek), dosya, "the path is watched for the full ID")

		metin := cagir(t, handlers, handlers.GorevFileWatchList, map[string]interface{}{"task_id": kimlikTekKisa})
		assert.Contains(t, metin, dosya)

		cagir(t, handlers, handlers.GorevFileWatchRemove, map[string]interface{}{
			"task_id": kimlikTekKisa, "file_path": dosya,
		})
		assert.Empty(t, handlers.fileWatcher.GetTaskPaths(kimlikTek))
	})

	t.Run("gorev_sil deletes the subtask, then the task", func(t *testing.T) {
		// A task with a subtask is not deleted: the subtask goes first
		cagir(t, handlers, handlers.GorevHierarchy, map[string]interface{}{
			"action": constants.ActionCreateSubtask, "parent_id": kimlikTekKisa, "title": "Silinecek alt görev",
		})
		alt, err := vy.AltGorevleriGetir(ctx, kimlikTek)
		require.NoError(t, err)
		require.Len(t, alt, 1)

		sil := func(params map[string]interface{}) (*mcp.CallToolResult, error) {
			params["confirm"] = true
			return handlers.GorevSil(params)
		}
		// A text in place of the confirmation is none: the message names the parameter
		// of the schema
		sonuc, err := handlers.GorevSil(map[string]interface{}{"id": kimlikTekKisa, "confirm": "evet"})
		require.NoError(t, err)
		assert.Equal(t, "'confirm' parameter must be true to delete task", getResultText(sonuc))

		sonuc, err = sil(map[string]interface{}{"id": kimlikTekKisa})
		require.NoError(t, err)
		assert.True(t, sonuc.IsError, "a task with a subtask stays: %s", getResultText(sonuc))

		metin := cagir(t, handlers, sil, map[string]interface{}{"id": alt[0].ID[:8]})
		assert.Contains(t, metin, "Silinecek alt görev")

		metin = cagir(t, handlers, sil, map[string]interface{}{"id": kimlikTekKisa})
		assert.Contains(t, metin, kimlikTek, "the answer names the task by its full ID")
		_, err = vy.GorevGetir(ctx, kimlikTek)
		require.Error(t, err)
	})
}

// teklikAraci is a tool which takes the ID of a task, and a call in which a given ID is
// the task the call is about
type teklikAraci struct {
	arac   func(map[string]interface{}) (*mcp.CallToolResult, error)
	params map[string]interface{}
}

// teklikAraclari lists every tool which takes the ID of a task, each with a call in which
// id is the task the call is about. dosya is the path the file watching tools work on.
// The file watching tools are left out when the file watcher could not be started
func teklikAraclari(handlers *Handlers, id, dosya string) map[string]teklikAraci {
	araclar := map[string]teklikAraci{
		"gorev_detay":                   {handlers.GorevDetay, map[string]interface{}{"id": id}},
		"gorev_guncelle":                {handlers.GorevGuncelle, map[string]interface{}{"id": id, "status": constants.TaskStatusInProgress}},
		"gorev_duzenle":                 {handlers.GorevDuzenle, map[string]interface{}{"id": id, "title": "Değişmez"}},
		"gorev_sil":                     {handlers.GorevSil, map[string]interface{}{"id": id, "confirm": true}},
		"gorev_bagimlilik_ekle":         {handlers.GorevBagimlilikEkle, map[string]interface{}{"target_id": kimlikTek, "source_id": id}},
		"gorev_hierarchy show":          {handlers.GorevHierarchy, map[string]interface{}{"action": constants.ActionShow, "parent_id": id}},
		"gorev_hierarchy parent":        {handlers.GorevHierarchy, map[string]interface{}{"action": constants.ActionCreateSubtask, "parent_id": id, "title": "Alt"}},
		"gorev_context set_active":      {handlers.GorevContext, map[string]interface{}{"action": constants.ActionSetActive, "task_id": id}},
		"gorev_bulk transition":         {handlers.GorevBulk, map[string]interface{}{"operation": "transition", "ids": []interface{}{id}, "data": map[string]interface{}{"status": constants.TaskStatusInProgress}}},
		"gorev_bulk tag":                {handlers.GorevBulk, map[string]interface{}{"operation": "tag", "ids": []interface{}{id}, "data": map[string]interface{}{"tags": []interface{}{"x"}}}},
		"gorev_bulk update":             {handlers.GorevBulk, map[string]interface{}{"operation": "update", "ids": []interface{}{id}, "data": map[string]interface{}{"priority": constants.PriorityHigh}}},
		"gorev_file_watch_remove":       {handlers.GorevFileWatchRemove, map[string]interface{}{"task_id": id, "file_path": dosya}},
		"gorev_file_watch_list":         {handlers.GorevFileWatchList, map[string]interface{}{"task_id": id}},
		"gorev_ai decompose":            {handlers.GorevAI, map[string]interface{}{"action": constants.ActionDecompose, "project_id": "p", "task_id": id}},
		"gorev_hierarchy change_parent": {handlers.GorevHierarchy, map[string]interface{}{"action": constants.ActionChangeParent, "task_id": id, "parent_id": kimlikTek}},
		"gorev_file_watch_add":          {handlers.GorevFileWatchAdd, map[string]interface{}{"task_id": id, "file_path": dosya}},
	}
	if handlers.fileWatcher == nil {
		delete(araclar, "gorev_file_watch_add")
		delete(araclar, "gorev_file_watch_remove")
		delete(araclar, "gorev_file_watch_list")
	}
	return araclar
}

// teklikYaniti runs every tool of the table and checks that the tool refuses the call
// with an error, or with a report when it is a bulk operation, and that the answer
// holds every text of beklenen
func teklikYaniti(t *testing.T, araclar map[string]teklikAraci, beklenen ...string) {
	t.Helper()

	// A bulk operation answers with a report whatever happened to a task: the task is
	// among the failed ones, with the reason
	rapor := map[string]bool{"gorev_bulk transition": true, "gorev_bulk tag": true, "gorev_bulk update": true}

	isimler := []string{}
	for isim := range araclar {
		isimler = append(isimler, isim)
	}
	sort.Strings(isimler)
	for _, isim := range isimler {
		t.Run(isim, func(t *testing.T) {
			a := araclar[isim]
			result, err := a.arac(a.params)
			require.NoError(t, err)
			if !rapor[isim] {
				require.True(t, result.IsError, "the tool answered as if one task were named: %s", getResultText(result))
			}
			metin := getResultText(result)
			for _, metinBeklenen := range beklenen {
				assert.Contains(t, metin, metinBeklenen)
			}
			assert.NotContains(t, metin, "sql:", "an answer does not carry the text of the database")
		})
	}
}

// degismedi checks that the three tasks of the fixtures are as they were seeded: no
// status, priority, tag, parent or link was changed
func degismedi(t *testing.T, vy *gorev.VeriYonetici, ctx context.Context) {
	t.Helper()

	for _, id := range []string{kimlikTek, kimlikOrtak1, kimlikOrtak2} {
		task, err := vy.GorevGetir(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, constants.TaskStatusPending, task.Status)
		assert.Equal(t, constants.PriorityMedium, task.Priority)
		assert.Empty(t, task.Tags)
		assert.Empty(t, task.ParentID)
		baglantilar, err := vy.BaglantilariGetir(ctx, id)
		require.NoError(t, err)
		assert.Empty(t, baglantilar)
	}
}

// izlemeDosyasi is a file the file watching tools can work on
func izlemeDosyasi(t *testing.T) string {
	t.Helper()

	dosya := filepath.Join(t.TempDir(), "notlar.md")
	require.NoError(t, os.WriteFile(dosya, []byte("# notlar"), 0o600))
	return dosya
}

// TestAShortIDTwoTasksShareIsTheMistakeOfTheCaller checks that a start which more than one task ID has is refused by
// every tool that takes the ID of a task, with a result that names the start and both
// tasks: nothing is changed
func TestAShortIDTwoTasksShareIsTheMistakeOfTheCaller(t *testing.T) {
	handlers, vy := setupTaskIDHandlers(t)

	teklikYaniti(t, teklikAraclari(handlers, testinghelpers.OrtakBas, izlemeDosyasi(t)),
		testinghelpers.OrtakBas+" is the start of more than one task ID", kimlikOrtak1, kimlikOrtak2)
	degismedi(t, vy, context.Background())
}

// TestAStartThatNamesNoTaskIsNotFound checks that a start which no task ID has is
// answered as a task that is not there, by every tool which takes the ID of a task:
// the answer names the start the caller gave, and nothing is changed
func TestAStartThatNamesNoTaskIsNotFound(t *testing.T) {
	handlers, vy := setupTaskIDHandlers(t)
	const yok = "ffffffff"

	teklikYaniti(t, teklikAraclari(handlers, yok, izlemeDosyasi(t)), "task not found: "+yok)
	degismedi(t, vy, context.Background())
}
