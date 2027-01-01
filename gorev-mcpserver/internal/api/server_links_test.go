package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupLinkTestServer creates a server on a workspace database on disk, behind a data
// manager that counts how often a task is read and how often the links of a task are
// read with their tasks
func setupLinkTestServer(t *testing.T) (*APIServer, *gorev.VeriYonetici, *gorev.IsYonetici, *testinghelpers.SayanVeriYonetici) {
	t.Helper()

	vy, cleanup := testinghelpers.SetupTestDatabase(t, &testinghelpers.TestDatabaseConfig{
		UseTempFile:    true,
		MigrationsPath: constants.TestMigrationsPath,
	})
	t.Cleanup(cleanup)

	sayan := &testinghelpers.SayanVeriYonetici{VeriYoneticiInterface: vy}
	return NewAPIServer("8080", gorev.YeniIsYonetici(sayan)), vy, gorev.YeniIsYonetici(sayan), sayan
}

// TestTheTaskDetailListsTheTasksWaitingForIt checks the links in the detail of a task:
// the tasks that wait for it, each with the title and the status of its target, and a
// target that is gone without them. The task is read once and its links once, with the
// tasks at their ends: no task is read per link
func TestTheTaskDetailListsTheTasksWaitingForIt(t *testing.T) {
	server, vy, iy, sayan := setupLinkTestServer(t)
	sekil := testinghelpers.SeedLinksOfATask(t, vy, iy)
	sayan.Sifirla()

	status, envelope := callAPI(t, server, http.MethodGet, "/api/v1/tasks/"+sekil.Orta.ID, nil)
	require.Equal(t, http.StatusOK, status, envelope.Message)

	var task gorev.Gorev
	require.NoError(t, json.Unmarshal(envelope.Data, &task), "data: %s", envelope.Data)
	assert.Equal(t, sekil.Orta.ID, task.ID)

	// The tasks that wait for it are the targets of the links that hold them back: the
	// last task and the one that is gone. The relation is not one of them
	require.Len(t, task.Bagimliliklar, 2)
	uzerinden := map[string]gorev.Bagimlilik{}
	for _, bagimlilik := range task.Bagimliliklar {
		uzerinden[bagimlilik.BaglantiTip] = bagimlilik
	}

	son := uzerinden[constants.DependencyTypeBlocker]
	assert.Equal(t, sekil.Orta.ID, son.KaynakID)
	assert.Equal(t, sekil.Son.ID, son.HedefID)
	assert.Equal(t, sekil.Son.Title, son.HedefBaslik)
	assert.Equal(t, sekil.Son.Status, son.HedefDurum)

	// A target that is gone is listed with its ID and without title and status
	giden := uzerinden["onceki"]
	assert.Equal(t, sekil.Giden.ID, giden.HedefID)
	assert.Empty(t, giden.HedefBaslik)
	assert.Empty(t, giden.HedefDurum)

	// The task itself is read once, and once more to check that its subtasks are the
	// ones of its workspace, and its links once with the tasks at their ends: no task
	// is read per link
	assert.Equal(t, 2, sayan.TaskReads, "no task is read per link")
	assert.Equal(t, 1, sayan.LinksWithTasksReads)
}

// TestTheDependenciesOfATaskNameBothEnds checks that every link of a task is answered
// with the title and the status of both of its tasks, whichever end the task is, with a
// relation among them, and with a task that is gone without them. The links are read
// once with their tasks: no task is read per link
func TestTheDependenciesOfATaskNameBothEnds(t *testing.T) {
	server, vy, iy, sayan := setupLinkTestServer(t)
	sekil := testinghelpers.SeedLinksOfATask(t, vy, iy)

	// The status of an end is the one its task has at the time of the read
	require.NoError(t, iy.GorevDurumGuncelle(context.Background(), sekil.Son.ID, constants.TaskStatusCompleted))
	sayan.Sifirla()

	status, envelope := callAPI(t, server, http.MethodGet, "/api/v1/tasks/"+sekil.Orta.ID+"/dependencies", nil)
	require.Equal(t, http.StatusOK, status, envelope.Message)

	type DependencyInfo struct {
		SourceID       string `json:"source_id"`
		TargetID       string `json:"target_id"`
		ConnectionType string `json:"connection_type"`
		SourceTitle    string `json:"source_title"`
		SourceStatus   string `json:"source_status"`
		TargetTitle    string `json:"target_title"`
		TargetStatus   string `json:"target_status"`
	}
	var dependencies []DependencyInfo
	require.NoError(t, json.Unmarshal(envelope.Data, &dependencies), "data: %s", envelope.Data)
	require.Len(t, dependencies, 4)

	uzerinden := map[string]DependencyInfo{}
	for _, dependency := range dependencies {
		uzerinden[dependency.SourceID+">"+dependency.TargetID+":"+dependency.ConnectionType] = dependency
	}

	// The task waits for the first one, which is pending
	beklenen := uzerinden[sekil.Onceki.ID+">"+sekil.Orta.ID+":"+constants.DependencyTypeDependsOn]
	assert.Equal(t, sekil.Onceki.Title, beklenen.SourceTitle)
	assert.Equal(t, sekil.Onceki.Status, beklenen.SourceStatus)
	assert.Equal(t, sekil.Orta.Title, beklenen.TargetTitle)
	assert.Equal(t, sekil.Orta.Status, beklenen.TargetStatus)

	// The last task waits for it, and is completed by now
	bekleyen := uzerinden[sekil.Orta.ID+">"+sekil.Son.ID+":"+constants.DependencyTypeBlocker]
	assert.Equal(t, sekil.Orta.Title, bekleyen.SourceTitle)
	assert.Equal(t, sekil.Son.Title, bekleyen.TargetTitle)
	assert.Equal(t, constants.TaskStatusCompleted, bekleyen.TargetStatus)

	// A relation is a link too, with both tasks
	iliski := uzerinden[sekil.Onceki.ID+">"+sekil.Orta.ID+":"+constants.DependencyTypeRelated]
	assert.Equal(t, sekil.Onceki.Title, iliski.SourceTitle)
	assert.Equal(t, sekil.Orta.Title, iliski.TargetTitle)

	// The link to the task that is gone is answered, without the title and the status of
	// that end
	giden := uzerinden[sekil.Orta.ID+">"+sekil.Giden.ID+":onceki"]
	assert.Equal(t, sekil.Orta.Title, giden.SourceTitle)
	assert.Empty(t, giden.TargetTitle)
	assert.Empty(t, giden.TargetStatus)

	// The links are read once with the tasks at their ends: the only task read on its
	// own is the task of the route, however many links it has
	assert.Equal(t, 1, sayan.TaskReads, "no task is read per link")
	assert.Equal(t, 1, sayan.LinksWithTasksReads)
}
