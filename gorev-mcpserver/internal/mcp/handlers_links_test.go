package mcp

import (
	"context"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bolumOf returns the part of a text that follows a header, up to the next header of
// the same level, or "" when the text has no such header
func bolumOf(metin, baslik string) string {
	_, kalan, found := strings.Cut(metin, baslik)
	if !found {
		return ""
	}
	if son := strings.Index(kalan, "\n### "); son >= 0 {
		return kalan[:son]
	}
	return kalan
}

// setupLinksHandlers creates handlers over a workspace database on disk which holds the
// links of a task (see SeedLinksOfATask), read through sayan so that a test can count
// what a call reads. It answers the counter, the business layer, the tasks of the links
// and the handlers
func setupLinksHandlers(t *testing.T) (*testinghelpers.SayanVeriYonetici, *gorev.IsYonetici, testinghelpers.LinksOfATask, *Handlers) {
	t.Helper()

	require.NoError(t, i18n.Initialize())
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	vy, cleanup := testinghelpers.SetupTestDatabase(t, &testinghelpers.TestDatabaseConfig{
		UseTempFile:    true,
		MigrationsPath: constants.TestMigrationsPathMCP,
	})
	t.Cleanup(cleanup)

	sayan := &testinghelpers.SayanVeriYonetici{VeriYoneticiInterface: vy}
	iy := gorev.YeniIsYonetici(sayan)
	sekil := testinghelpers.SeedLinksOfATask(t, vy, iy)

	handlers := YeniHandlers(iy)
	t.Cleanup(func() { require.NoError(t, handlers.Close()) })
	return sayan, iy, sekil, handlers
}

// gorevDurumu reads the status a task has in the workspace
func gorevDurumu(t *testing.T, vy gorev.VeriYoneticiInterface, ctx context.Context, id string) string {
	t.Helper()
	task, err := vy.GorevGetir(ctx, id)
	require.NoError(t, err)
	return task.Status
}

// TestGorevDetayListsTheLinksOfATaskWithTheirTasks checks the listing under the
// dependencies header of gorev_detay: the tasks this one waits for, the tasks waiting
// for it and the related tasks, and a task that is gone not listed. The links are read
// once with the tasks at their ends: no task is read per link
func TestGorevDetayListsTheLinksOfATaskWithTheirTasks(t *testing.T) {
	sayan, iy, sekil, handlers := setupLinksHandlers(t)

	// The status of an end is the one its task has at the time of the read
	require.NoError(t, iy.GorevDurumGuncelle(context.Background(), sekil.Son.ID, constants.TaskStatusCompleted))

	sayan.Sifirla()
	result, err := handlers.GorevDetay(map[string]interface{}{"id": sekil.Orta.ID})
	require.NoError(t, err)
	assert.False(t, result.IsError)
	metin := getResultText(result)

	// The task waits for the first one, which is not completed
	bekleyenler := bolumOf(metin, i18n.TWithLang("en", "headers.waitingTasks", nil))
	require.NotEmpty(t, bekleyenler)
	// The mark of the completed state stands in place of the bullet: one bullet a line
	assert.Contains(t, bekleyenler, constants.EmojiStatusPending+" "+sekil.Onceki.Title+" (`"+sekil.Onceki.Status+"`)")
	assert.NotContains(t, bekleyenler, "- "+sekil.Onceki.Title)
	assert.NotContains(t, bekleyenler, sekil.Son.Title)

	// The completed last task is among the tasks waiting for it
	bagimlilar := bolumOf(metin, i18n.TWithLang("en", "headers.dependentTasks", nil))
	require.NotEmpty(t, bagimlilar)
	assert.Contains(t, bagimlilar, "- "+sekil.Son.Title+" (`"+constants.TaskStatusCompleted+"`)")
	assert.NotContains(t, bagimlilar, sekil.Onceki.Title)

	// The relation names the first task a second time, under its own header
	iliskililer := bolumOf(metin, i18n.TWithLang("en", "headers.relatedTasks", nil))
	require.NotEmpty(t, iliskililer)
	assert.Contains(t, iliskililer, "- "+sekil.Onceki.Title+" (`"+sekil.Onceki.Status+"`)")

	// The general information counts what the links say: one task is waited for and it
	// is not completed; two tasks wait for this one, the one that is gone with them,
	// and the relation with neither
	assert.Contains(t, metin, i18n.TWithLang("en", "messages.dependentTaskCount", map[string]interface{}{"Count": 1}))
	assert.Contains(t, metin, i18n.TWithLang("en", "messages.incompleteDependencyCount", map[string]interface{}{"Count": 1}))
	assert.Contains(t, metin, i18n.TWithLang("en", "messages.dependentOnThisCount", map[string]interface{}{"Count": 2}))

	// The pending task is warned about the one it still waits for, by its title
	assert.Contains(t, metin, i18n.TWithLang("en", "messages.dependencyWarning", map[string]interface{}{
		"Dependencies": []string{sekil.Onceki.Title},
	}))

	// The task that is gone is not listed
	assert.NotContains(t, metin, sekil.Giden.Title)

	// The task is read once for its details and once more for the record of the view,
	// and its links once with the tasks at their ends: the counts of the general
	// information and the warning come from that read
	assert.Equal(t, 2, sayan.TaskReads, "no task is read per link")
	assert.Equal(t, 1, sayan.LinksWithTasksReads)
}

// TestGorevDetayStartsAPendingTaskOnlyWhenNothingHoldsItBack checks that a view moves a
// pending task to in progress, and leaves it pending while it waits for a task that is
// not completed: the rule of a change of status holds for a view
func TestGorevDetayStartsAPendingTaskOnlyWhenNothingHoldsItBack(t *testing.T) {
	sayan, iy, sekil, handlers := setupLinksHandlers(t)

	ctx := context.Background()
	durumu := func(id string) string { return gorevDurumu(t, sayan, ctx, id) }
	goruntule := func(id string) {
		result, err := handlers.GorevDetay(map[string]interface{}{"id": id})
		require.NoError(t, err)
		require.False(t, result.IsError)
	}

	// Orta waits for Onceki, which is pending: the view leaves it pending
	goruntule(sekil.Orta.ID)
	assert.Equal(t, constants.TaskStatusPending, durumu(sekil.Orta.ID))

	// Nothing holds Onceki back: the view starts it
	goruntule(sekil.Onceki.ID)
	assert.Equal(t, constants.TaskStatusInProgress, durumu(sekil.Onceki.ID))

	// Onceki completed, the next view starts Orta
	require.NoError(t, iy.GorevDurumGuncelle(ctx, sekil.Onceki.ID, constants.TaskStatusCompleted))
	goruntule(sekil.Orta.ID)
	assert.Equal(t, constants.TaskStatusInProgress, durumu(sekil.Orta.ID))
}

// TestGorevBulkUpdateTakesTheRulesOfAChangeOfStatus checks the update operation of
// gorev_bulk over a workspace database: a task with nothing holding it back starts and
// completes, and a task which waits for a task that is not completed, or which has a
// subtask that is not completed, stays as it was and is among the failed updates with the
// reason of the rule, by its full ID
func TestGorevBulkUpdateTakesTheRulesOfAChangeOfStatus(t *testing.T) {
	sayan, iy, sekil, handlers := setupLinksHandlers(t)

	ctx := context.Background()
	// Son has a subtask which is not completed
	_, err := iy.AltGorevOlustur(ctx, sekil.Son.ID, "Subtask", "", "", "", nil)
	require.NoError(t, err)

	guncelle := func(durum string, ids ...string) string {
		liste := make([]interface{}, 0, len(ids))
		for _, id := range ids {
			liste = append(liste, id)
		}
		result, err := handlers.GorevBulk(map[string]interface{}{
			"operation": "update",
			"ids":       liste,
			"data":      map[string]interface{}{"status": durum},
		})
		require.NoError(t, err)
		require.False(t, result.IsError)
		return getResultText(result)
	}
	durumu := func(id string) string { return gorevDurumu(t, sayan, ctx, id) }

	// Onceki has no subtask and completes; Son has one and stays pending
	metin := guncelle(constants.TaskStatusCompleted, sekil.Onceki.ID, sekil.Son.ID)
	basarisizlar := bolumOf(metin, "### "+constants.EmojiStatusCompleted+" "+i18n.TWithLang("en", "messages.successfulUpdates", nil))
	require.NotEmpty(t, basarisizlar)
	assert.Contains(t, basarisizlar, "- "+sekil.Onceki.ID)
	assert.NotContains(t, basarisizlar, sekil.Son.ID)
	basarisizlar = bolumOf(metin, "### ❌ "+i18n.TWithLang("en", "messages.failedUpdates", nil))
	require.NotEmpty(t, basarisizlar)
	assert.Contains(t, basarisizlar, "- "+sekil.Son.ID+": "+i18n.TWithLang("en", "error.taskCannotCompleteSubtasks", nil))
	assert.Equal(t, constants.TaskStatusCompleted, durumu(sekil.Onceki.ID))
	assert.Equal(t, constants.TaskStatusPending, durumu(sekil.Son.ID))

	// A start meets the other rule: Orta waits for Onceki, which is completed now, and
	// starts; the next task waits for Orta and stays pending
	metin = guncelle(constants.TaskStatusInProgress, sekil.Orta.ID, sekil.Son.ID)
	basarisizlar = bolumOf(metin, "### ❌ "+i18n.TWithLang("en", "messages.failedUpdates", nil))
	require.NotEmpty(t, basarisizlar)
	assert.Contains(t, basarisizlar, "- "+sekil.Son.ID+": "+i18n.TWithLang("en", "error.taskCannotStartDependencies", map[string]interface{}{
		"Dependencies": []string{sekil.Orta.Title},
	}))
	assert.Equal(t, constants.TaskStatusInProgress, durumu(sekil.Orta.ID))
	assert.Equal(t, constants.TaskStatusPending, durumu(sekil.Son.ID))
}
