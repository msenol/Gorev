package api

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTaskIDServer creates a server on a workspace database on disk that holds the
// three tasks of the short ID fixtures
func setupTaskIDServer(t *testing.T) (*APIServer, *gorev.VeriYonetici) {
	t.Helper()

	// The message of a mistake is read from the bundles, in English
	_ = i18n.Initialize()
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	vy, cleanup := testinghelpers.SetupTestDatabase(t, &testinghelpers.TestDatabaseConfig{
		UseTempFile:    true,
		MigrationsPath: constants.TestMigrationsPath,
	})
	t.Cleanup(cleanup)
	testinghelpers.SeedShortIDTasks(t, vy)

	return NewAPIServer("8080", gorev.YeniIsYonetici(vy)), vy
}

// TestTheRoutesNameATaskByAShortID checks that every route which addresses a task by
// its ID takes the first characters of the ID in its URL and in the body of a request,
// and stores full IDs from there on: the subtask goes under the full ID of its parent
// and the link is made between full IDs
func TestTheRoutesNameATaskByAShortID(t *testing.T) {
	server, vy := setupTaskIDServer(t)
	ctx := context.Background()
	tek := "/api/v1/tasks/" + testinghelpers.TekBas

	status, envelope := callAPI(t, server, http.MethodGet, tek, nil)
	require.Equal(t, http.StatusOK, status, envelope.Message)
	var task gorev.Gorev
	require.NoError(t, json.Unmarshal(envelope.Data, &task), "data: %s", envelope.Data)
	assert.Equal(t, testinghelpers.TekID, task.ID)

	status, envelope = callAPI(t, server, http.MethodPut, tek, map[string]interface{}{"title": "Başlığı değişti"})
	require.Equal(t, http.StatusOK, status, envelope.Message)

	// A subtask under the parent: the route answers with the task it created
	status, envelope = callAPI(t, server, http.MethodPost, tek+"/subtasks", map[string]interface{}{"title": "Alt görev"})
	require.Equal(t, http.StatusCreated, status, envelope.Message)
	var alt gorev.Gorev
	require.NoError(t, json.Unmarshal(envelope.Data, &alt), "data: %s", envelope.Data)
	assert.Equal(t, testinghelpers.TekID, alt.ParentID, "the subtask goes under the full ID of its parent")
	altYolu := "/api/v1/tasks/" + alt.ID[:constants.ShortIDLength]

	// Its subtasks and its hierarchy, read by the start of the ID of the parent
	status, tasks, _ := callTasks(t, server, http.MethodGet, tek+"/subtasks", nil)
	require.Equal(t, http.StatusOK, status)
	require.Len(t, tasks, 1)
	assert.Equal(t, alt.ID, tasks[0].ID)

	status, envelope = callAPI(t, server, http.MethodGet, altYolu+"/hierarchy", nil)
	require.Equal(t, http.StatusOK, status, envelope.Message)
	assert.Contains(t, string(envelope.Data), alt.ID, "the hierarchy names the task by its full ID")

	// The subtask moves under the second of the two tasks that share their start, which
	// more of its ID tells apart
	status, envelope = callAPI(t, server, http.MethodPut, altYolu+"/parent", map[string]interface{}{
		"new_parent_id": testinghelpers.Ortak2Bas,
	})
	require.Equal(t, http.StatusOK, status, envelope.Message)
	tasinan, err := vy.GorevGetir(ctx, alt.ID)
	require.NoError(t, err)
	assert.Equal(t, testinghelpers.OrtakID2, tasinan.ParentID)

	// The first task waits for the first of the two: the link is made between full IDs
	status, envelope = callAPI(t, server, http.MethodPost, tek+"/dependencies", map[string]interface{}{
		"kaynak_id": testinghelpers.Ortak1Bas,
	})
	require.Equal(t, http.StatusCreated, status, envelope.Message)
	baglantilar, err := vy.BaglantilariGetir(ctx, testinghelpers.TekID)
	require.NoError(t, err)
	require.Len(t, baglantilar, 1)
	assert.Equal(t, testinghelpers.OrtakID1, baglantilar[0].SourceID)
	assert.Equal(t, testinghelpers.TekID, baglantilar[0].TargetID)

	status, envelope = callAPI(t, server, http.MethodDelete, tek+"/dependencies/"+testinghelpers.Ortak1Bas, nil)
	require.Equal(t, http.StatusOK, status, envelope.Message)
	baglantilar, err = vy.BaglantilariGetir(ctx, testinghelpers.TekID)
	require.NoError(t, err)
	assert.Empty(t, baglantilar)

	// The subtask goes first, then the task
	status, envelope = callAPI(t, server, http.MethodDelete, altYolu, nil)
	require.Equal(t, http.StatusOK, status, envelope.Message)
	_, err = vy.GorevGetir(ctx, alt.ID)
	require.Error(t, err)

	status, envelope = callAPI(t, server, http.MethodDelete, tek, nil)
	require.Equal(t, http.StatusOK, status, envelope.Message)
	_, err = vy.GorevGetir(ctx, testinghelpers.TekID)
	require.Error(t, err)
}

// teklikCagrisi is a request to a route which takes the ID of a task
type teklikCagrisi struct {
	name   string
	method string
	path   string
	body   interface{}
}

// teklikCagrileri lists every route which takes the ID of a task, each with a request in
// which bas, the start of an ID, names the task. tek is the path of the first task of
// the fixtures
func teklikCagrileri(bas, tek string) []teklikCagrisi {
	yol := "/api/v1/tasks/" + bas
	return []teklikCagrisi{
		{"the detail", http.MethodGet, yol, nil},
		{"an update", http.MethodPut, yol, map[string]interface{}{"title": "Değişmez"}},
		{"the subtasks", http.MethodGet, yol + "/subtasks", nil},
		{"a subtask under it", http.MethodPost, yol + "/subtasks", map[string]interface{}{"title": "Alt"}},
		{"a move under it", http.MethodPut, tek + "/parent", map[string]interface{}{"new_parent_id": bas}},
		{"the hierarchy", http.MethodGet, yol + "/hierarchy", nil},
		{"the dependencies", http.MethodGet, yol + "/dependencies", nil},
		{"a link to it", http.MethodPost, yol + "/dependencies", map[string]interface{}{"kaynak_id": testinghelpers.TekID}},
		{"a link from it", http.MethodPost, tek + "/dependencies", map[string]interface{}{"kaynak_id": bas}},
		{"the removal of its link", http.MethodDelete, tek + "/dependencies/" + bas, nil},
		{"the deletion", http.MethodDelete, yol, nil},
	}
}

// teklikYanitlari sends every request of the list and checks that each is answered with
// the status and a message that holds every text of beklenen
func teklikYanitlari(t *testing.T, server *APIServer, calls []teklikCagrisi, status int, beklenen ...string) {
	t.Helper()

	for _, call := range calls {
		t.Run(call.name, func(t *testing.T) {
			got, envelope := callAPI(t, server, call.method, call.path, call.body)
			require.Equal(t, status, got, envelope.Message)
			for _, metin := range beklenen {
				assert.Contains(t, envelope.Message, metin)
			}
			assert.NotContains(t, envelope.Message, "sql:", "an answer does not carry the text of the database")
		})
	}
}

// degismedi checks that the three tasks of the fixtures are as they were seeded: no
// status, priority, parent or link was changed
func degismedi(t *testing.T, vy *gorev.VeriYonetici, ctx context.Context) {
	t.Helper()

	for _, id := range []string{testinghelpers.TekID, testinghelpers.OrtakID1, testinghelpers.OrtakID2} {
		task, err := vy.GorevGetir(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, constants.TaskStatusPending, task.Status)
		assert.Equal(t, constants.PriorityMedium, task.Priority)
		assert.Empty(t, task.ParentID)
		baglantilar, err := vy.BaglantilariGetir(ctx, id)
		require.NoError(t, err)
		assert.Empty(t, baglantilar)
	}
}

// TestARouteRefusesAStartTwoTasksShare checks that a start which more than one task ID has is the mistake of
// the caller for every route that takes the ID of a task: the route answers 400 with a
// message that names the start and both tasks, and nothing is changed
func TestARouteRefusesAStartTwoTasksShare(t *testing.T) {
	server, vy := setupTaskIDServer(t)

	teklikYanitlari(t, server, teklikCagrileri(testinghelpers.OrtakBas, "/api/v1/tasks/"+testinghelpers.TekBas),
		http.StatusBadRequest,
		testinghelpers.OrtakBas+" is the start of more than one task ID", testinghelpers.OrtakID1, testinghelpers.OrtakID2)
	degismedi(t, vy, context.Background())
}

// TestAStartThatNamesNoTaskIsNotFoundForEveryRoute checks that a start which no task ID
// has is answered as a task that is not there by every route that takes the ID of a
// task: 404 with a message that names the start, and nothing is changed
func TestAStartThatNamesNoTaskIsNotFoundForEveryRoute(t *testing.T) {
	server, vy := setupTaskIDServer(t)
	const yok = "ffffffff"

	teklikYanitlari(t, server, teklikCagrileri(yok, "/api/v1/tasks/"+testinghelpers.TekBas),
		http.StatusNotFound, "task with ID "+yok+" not found")
	degismedi(t, vy, context.Background())
}

// TestALookupThatFailsIsNotATaskThatIsNotThere checks that a route does not answer as if
// the task were missing when its lookup fails for another reason: the answer is 500 with
// the cause
func TestALookupThatFailsIsNotATaskThatIsNotThere(t *testing.T) {
	_ = i18n.Initialize()
	vy, err := gorev.YeniVeriYonetici(filepath.Join(t.TempDir(), "kapali.db"), constants.TestMigrationsPath)
	require.NoError(t, err)
	require.NoError(t, vy.Kapat())
	server := NewAPIServer("8080", gorev.YeniIsYonetici(vy))

	status, envelope := callAPI(t, server, http.MethodGet, "/api/v1/tasks/"+testinghelpers.TekBas, nil)
	require.Equal(t, http.StatusInternalServerError, status)
	assert.Contains(t, envelope.Message, "sql: database is closed")
}
