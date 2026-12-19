package gorev_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// kimlikAlani is a workspace with four tasks whose IDs are chosen: three of them share
// their first eight characters, two of those their first fourteen, and the fourth shares
// nothing with anyone
type kimlikAlani struct {
	iy                        *gorev.IsYonetici
	vy                        *gorev.VeriYonetici
	tek, ortak1, ortak2, tek2 *gorev.Gorev
}

// yeniKimlikAlani writes the workspace, with the texts of the bundles in English
func yeniKimlikAlani(t *testing.T) kimlikAlani {
	t.Helper()

	ctx := context.Background()
	alan := kimlikAlani{vy: newImportTestVeriYonetici(t)}
	alan.iy = gorev.YeniIsYonetici(alan.vy)

	simdi := time.Now()
	alan.tek = &gorev.Gorev{ID: "aaaabbbb-1111-2222-3333-444444444444", Title: "Tek başına"}
	alan.ortak1 = &gorev.Gorev{ID: "aaaabbbb-9999-8888-7777-666666666666", Title: "Ortaklardan biri"}
	alan.ortak2 = &gorev.Gorev{ID: "aaaabbbb-9999-8888-7777-000000000000", Title: "Ortaklardan öteki"}
	alan.tek2 = &gorev.Gorev{ID: "ccccdddd-1111-2222-3333-444444444444", Title: "Başka bir tek"}
	for _, task := range []*gorev.Gorev{alan.tek, alan.ortak1, alan.ortak2, alan.tek2} {
		task.Status = constants.TaskStatusPending
		task.Priority = constants.PriorityMedium
		task.CreatedAt = simdi
		task.UpdatedAt = simdi
		require.NoError(t, alan.vy.GorevKaydet(ctx, task))
	}

	return alan
}

// TestATaskIsNamedByItsIDOrByTheStartOfItsID checks the rule of
// VeriYonetici.GorevTamIDGetir: a task is named by its full ID, or by the first
// constants.ShortIDLength or more characters of its ID when exactly one task has them;
// a shorter text that is no ID names none; a start that more than one task has is the
// mistake of the caller, with the tasks it could be
func TestATaskIsNamedByItsIDOrByTheStartOfItsID(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	ctx := context.Background()
	alan := yeniKimlikAlani(t)

	tests := []struct {
		name string
		id   string
		want string
	}{
		{name: "the full ID", id: alan.tek.ID, want: alan.tek.ID},
		{name: "the first eight characters, as a listing shows them", id: "ccccdddd", want: alan.tek2.ID},
		{name: "more than eight characters", id: "aaaabbbb-1111", want: alan.tek.ID},
		{name: "an ID the workspace does not have", id: "zzzzzzzz-1111-2222-3333-444444444444"},
		{name: "a start of eight characters no task has", id: "zzzzzzzz"},
		{name: "a shorter text that is no ID", id: "ccccddd"},
		{name: "nothing", id: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tamID, err := alan.vy.GorevTamIDGetir(ctx, tt.id)
			if tt.want == "" {
				require.ErrorIs(t, err, sql.ErrNoRows)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, tamID)
		})
	}

	// A start that more than one task has is the mistake of the caller, and the message
	// names the tasks it could be: all three for their first eight characters, the two
	// that go on together for their first fourteen
	ucu := alan.tek.ID + ", " + alan.ortak2.ID + ", " + alan.ortak1.ID
	ikisi := alan.ortak2.ID + ", " + alan.ortak1.ID
	for _, tt := range []struct{ id, matches string }{
		{"aaaabbbb", ucu},
		{"aaaabbbb-9999-8888-7777", ikisi},
	} {
		_, err := alan.vy.GorevTamIDGetir(ctx, tt.id)
		var invalid *gorev.InvalidInputError
		require.ErrorAs(t, err, &invalid)
		assert.Equal(t, i18n.TWithLang("en", "error.ambiguousTaskId", map[string]interface{}{
			"Id":      tt.id,
			"Matches": tt.matches,
		}), invalid.Message)
	}

	// The message follows the language of the request
	require.NoError(t, i18n.SetLanguage("tr"))
	_, err := alan.vy.GorevTamIDGetir(ctx, "aaaabbbb")
	var invalid *gorev.InvalidInputError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, i18n.TWithLang("tr", "error.ambiguousTaskId", map[string]interface{}{
		"Id":      "aaaabbbb",
		"Matches": ucu,
	}), invalid.Message)
}

// TestEveryMethodNamesATaskByAShortID checks that the methods of the business layer
// take the start of a task's ID where they take its ID, and hand the full ID on to
// what they write
func TestEveryMethodNamesATaskByAShortID(t *testing.T) {
	ctx := context.Background()
	alan := yeniKimlikAlani(t)

	gorevTest, err := alan.iy.GorevGetir(ctx, "ccccdddd")
	require.NoError(t, err)
	assert.Equal(t, alan.tek2.ID, gorevTest.ID)

	// Status, description and priority are written to the task
	require.NoError(t, alan.iy.GorevDurumGuncelle(ctx, "ccccdddd", constants.TaskStatusInProgress))
	_, err = alan.iy.GorevDuzenle(ctx, "ccccdddd-1111", "", "Yeni açıklama", "yuksek", "", "", false, true, true, false, false)
	require.NoError(t, err)
	kayitli, err := alan.vy.GorevGetir(ctx, alan.tek2.ID)
	require.NoError(t, err)
	assert.Equal(t, constants.TaskStatusInProgress, kayitli.Status)
	assert.Equal(t, "Yeni açıklama", kayitli.Description)
	assert.Equal(t, constants.PriorityHigh, kayitli.Priority)

	// A link, a subtask and a new parent are written with the full IDs
	baglanti, err := alan.iy.GorevBagimlilikEkle(ctx, "ccccdddd", alan.tek.ID, constants.DependencyTypeDependsOn)
	require.NoError(t, err)
	assert.Equal(t, alan.tek2.ID, baglanti.SourceID)

	alt, err := alan.iy.AltGorevOlustur(ctx, "ccccdddd", "Alt görev", "", constants.PriorityMedium, "", nil)
	require.NoError(t, err)
	assert.Equal(t, alan.tek2.ID, alt.ParentID)

	require.NoError(t, alan.iy.GorevUstDegistir(ctx, alan.ortak1.ID, "ccccdddd"))
	kayitli, err = alan.vy.GorevGetir(ctx, alan.ortak1.ID)
	require.NoError(t, err)
	assert.Equal(t, alan.tek2.ID, kayitli.ParentID)

	hiyerarsi, err := alan.iy.GorevHiyerarsiGetir(ctx, "ccccdddd-1111")
	require.NoError(t, err)
	assert.Equal(t, alan.tek2.ID, hiyerarsi.Gorev.ID)
	assert.Equal(t, 2, hiyerarsi.TotalSubtasks)

	// The context of the AI session and the records of its interactions hold the full ID
	acy := gorev.YeniAIContextYonetici(alan.vy)
	require.NoError(t, acy.SetActiveTask(ctx, "ccccdddd"))
	require.NoError(t, acy.RecordTaskView(ctx, "ccccdddd"))
	context, err := acy.GetContext(ctx)
	require.NoError(t, err)
	assert.Equal(t, alan.tek2.ID, context.ActiveTaskID)
	assert.Contains(t, context.RecentTasks, alan.tek2.ID)
	interactions, err := alan.vy.GorevAIInteraksiyonlariGetir(ctx, []string{alan.tek2.ID})
	require.NoError(t, err)
	require.NotEmpty(t, interactions)
	for _, interaction := range interactions {
		assert.Equal(t, alan.tek2.ID, interaction.GorevID)
	}

	// The bulk operations answer the full ID and write to the task
	batch, err := acy.BatchUpdate(ctx, []gorev.BatchUpdate{{ID: "ccccdddd-1111-2222", Updates: map[string]interface{}{"priority": "dusuk"}}})
	require.NoError(t, err)
	assert.Equal(t, []string{alan.tek2.ID}, batch.Successful)

	bp := gorev.NewBatchProcessor(alan.vy)
	batch, err = bp.BulkStatusTransition(ctx, gorev.BulkStatusTransitionRequest{TaskIDs: []string{"ccccdddd"}, NewStatus: constants.TaskStatusCompleted, Force: true})
	require.NoError(t, err)
	assert.Equal(t, []string{alan.tek2.ID}, batch.Successful)

	batch, err = bp.BulkTagOperation(ctx, gorev.BulkTagOperationRequest{TaskIDs: []string{"ccccdddd"}, Tags: []string{"etiket"}, Operation: "add"})
	require.NoError(t, err)
	assert.Equal(t, []string{alan.tek2.ID}, batch.Successful)

	kayitli, err = alan.vy.GorevGetir(ctx, alan.tek2.ID)
	require.NoError(t, err)
	assert.Equal(t, constants.PriorityLow, kayitli.Priority)
	assert.Equal(t, constants.TaskStatusCompleted, kayitli.Status)
	require.Len(t, kayitli.Tags, 1)
	assert.Equal(t, "etiket", kayitli.Tags[0].Name)

	// A task that is not there is a not-found error which names the ID as it was given
	err = alan.iy.GorevDurumGuncelle(ctx, "zzzzzzzz", constants.TaskStatusPending)
	require.ErrorIs(t, err, sql.ErrNoRows)
	assert.Equal(t, i18n.TEntityNotFoundByID(i18n.FromContext(ctx), "task", "zzzzzzzz"), err.Error())

	// Deleting by the start of an ID
	require.NoError(t, alan.iy.GorevSil(ctx, "aaaabbbb-1111"))
	_, err = alan.vy.GorevGetir(ctx, alan.tek.ID)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

// TestAStartTwoTasksShareIsTheCallersMistakeThroughEveryMethod checks that a start of
// an ID that two tasks have is answered as the mistake of the caller, with its message,
// and not as a task that is not there: through every method of the business layer
// that takes the ID of a task, and through the bulk operations, which name it among
// their failures. Nothing is written
func TestAStartTwoTasksShareIsTheCallersMistakeThroughEveryMethod(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	ctx := context.Background()
	alan := yeniKimlikAlani(t)
	ortak := "aaaabbbb-9999-8888-7777"
	acy := gorev.YeniAIContextYonetici(alan.vy)
	bp := gorev.NewBatchProcessor(alan.vy)

	tests := []struct {
		name string
		hata func() error
	}{
		{"read", func() error { _, err := alan.iy.GorevGetir(ctx, ortak); return err }},
		{"status", func() error { return alan.iy.GorevDurumGuncelle(ctx, ortak, constants.TaskStatusInProgress) }},
		{"edit", func() error {
			_, err := alan.iy.GorevDuzenle(ctx, ortak, "x", "", "", "", "", true, false, false, false, false)
			return err
		}},
		{"delete", func() error { return alan.iy.GorevSil(ctx, ortak) }},
		{"link, the task done first", func() error {
			_, err := alan.iy.GorevBagimlilikEkle(ctx, ortak, alan.tek2.ID, constants.DependencyTypeDependsOn)
			return err
		}},
		{"link, the task that waits", func() error {
			_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.tek2.ID, ortak, constants.DependencyTypeDependsOn)
			return err
		}},
		{"subtask under the task", func() error {
			_, err := alan.iy.AltGorevOlustur(ctx, ortak, "x", "", constants.PriorityMedium, "", nil)
			return err
		}},
		{"new parent of a task", func() error { return alan.iy.GorevUstDegistir(ctx, alan.tek2.ID, ortak) }},
		{"the task that moves", func() error { return alan.iy.GorevUstDegistir(ctx, ortak, alan.tek2.ID) }},
		{"hierarchy", func() error { _, err := alan.iy.GorevHiyerarsiGetir(ctx, ortak); return err }},
		{"active task", func() error { return acy.SetActiveTask(ctx, ortak) }},
		{"record of a view", func() error { return acy.RecordTaskView(ctx, ortak) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.hata()
			var invalid *gorev.InvalidInputError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, i18n.TWithLang("en", "error.ambiguousTaskId", map[string]interface{}{
				"Id":      ortak,
				"Matches": alan.ortak2.ID + ", " + alan.ortak1.ID,
			}), invalid.Message)
		})
	}

	// The bulk operations go on with the other tasks and name the mistake among their failures
	mesaj := i18n.TWithLang("en", "error.ambiguousTaskId", map[string]interface{}{"Id": ortak, "Matches": alan.ortak2.ID + ", " + alan.ortak1.ID})
	batch, err := acy.BatchUpdate(ctx, []gorev.BatchUpdate{{ID: ortak, Updates: map[string]interface{}{"priority": "yuksek"}}})
	require.NoError(t, err)
	require.Len(t, batch.Failed, 1)
	assert.Equal(t, mesaj, batch.Failed[0].Error)

	for _, bulk := range []struct {
		name  string
		cagir func() (*gorev.BatchUpdateResult, error)
	}{
		{"status transition", func() (*gorev.BatchUpdateResult, error) {
			return bp.BulkStatusTransition(ctx, gorev.BulkStatusTransitionRequest{TaskIDs: []string{ortak}, NewStatus: constants.TaskStatusCompleted, Force: true})
		}},
		{"tag operation", func() (*gorev.BatchUpdateResult, error) {
			return bp.BulkTagOperation(ctx, gorev.BulkTagOperationRequest{TaskIDs: []string{ortak}, Tags: []string{"etiket"}, Operation: "add"})
		}},
		{"delete", func() (*gorev.BatchUpdateResult, error) {
			return bp.BulkDelete(ctx, gorev.BulkDeleteRequest{TaskIDs: []string{ortak}, Force: true})
		}},
	} {
		t.Run(bulk.name, func(t *testing.T) {
			batch, err := bulk.cagir()
			require.NoError(t, err)
			assert.Empty(t, batch.Successful)
			require.Len(t, batch.Failed, 1)
			assert.Equal(t, mesaj, batch.Failed[0].Error)
		})
	}

	// Nothing was written to the two tasks
	for _, task := range []*gorev.Gorev{alan.ortak1, alan.ortak2} {
		kayitli, err := alan.vy.GorevGetir(ctx, task.ID)
		require.NoError(t, err)
		assert.Equal(t, constants.TaskStatusPending, kayitli.Status)
		assert.Equal(t, constants.PriorityMedium, kayitli.Priority)
		assert.Empty(t, kayitli.Tags)
		baglantilar, err := alan.vy.BaglantilariGetir(ctx, task.ID)
		require.NoError(t, err)
		assert.Empty(t, baglantilar)
		altGorevler, err := alan.vy.AltGorevleriGetir(ctx, task.ID)
		require.NoError(t, err)
		assert.Empty(t, altGorevler)
	}
	context, err := acy.GetContext(ctx)
	require.NoError(t, err)
	assert.Empty(t, context.ActiveTaskID)
	assert.Empty(t, context.RecentTasks)
	interactions, err := alan.vy.GorevAIInteraksiyonlariGetir(ctx, []string{alan.ortak1.ID, alan.ortak2.ID})
	require.NoError(t, err)
	assert.Empty(t, interactions)
}

// TestARecordOfAViewNamesTheTaskByItsFullID checks that a view of a task named by a
// short ID is recorded under the full ID, and that a task that is not there leaves no
// record behind
func TestARecordOfAViewNamesTheTaskByItsFullID(t *testing.T) {
	ctx := context.Background()
	alan := yeniKimlikAlani(t)
	acy := gorev.YeniAIContextYonetici(alan.vy)

	require.ErrorIs(t, acy.RecordTaskView(ctx, "zzzzzzzz"), sql.ErrNoRows)
	interactions, err := alan.vy.GorevAIInteraksiyonlariGetir(ctx, []string{"zzzzzzzz"})
	require.NoError(t, err)
	assert.Empty(t, interactions)
}

// TestGorevGetirNamesATaskByTheStartOfItsID checks that the read of a task follows the
// rule of GorevTamIDGetir and types what went wrong, as the tools and the routes tell
// the two apart: a task that is not there is a NotFoundError, which is sql.ErrNoRows
// too, and a start that more than one task has is an InvalidInputError
func TestGorevGetirNamesATaskByTheStartOfItsID(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	ctx := context.Background()
	alan := yeniKimlikAlani(t)

	found, err := alan.vy.GorevGetir(ctx, "ccccdddd")
	require.NoError(t, err)
	assert.Equal(t, alan.tek2.ID, found.ID)

	_, err = alan.vy.GorevGetir(ctx, "zzzzzzzz")
	require.ErrorIs(t, err, sql.ErrNoRows)
	var yok *gorev.NotFoundError
	require.ErrorAs(t, err, &yok)
	assert.Equal(t, i18n.TEntityNotFoundByID("en", "task", "zzzzzzzz"), yok.Message)

	_, err = alan.vy.GorevGetir(ctx, "aaaabbbb")
	var belirsiz *gorev.InvalidInputError
	require.ErrorAs(t, err, &belirsiz)
	assert.Equal(t, i18n.TWithLang("en", "error.ambiguousTaskId", map[string]interface{}{
		"Id":      "aaaabbbb",
		"Matches": alan.tek.ID + ", " + alan.ortak2.ID + ", " + alan.ortak1.ID,
	}), belirsiz.Message)

	// A shorter text that is no ID names no task
	_, err = alan.vy.GorevGetir(ctx, "ccccddd")
	require.ErrorIs(t, err, sql.ErrNoRows)
}
