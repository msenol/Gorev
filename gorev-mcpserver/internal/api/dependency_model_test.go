package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAddDependencyFollowsTheModel checks the links of the REST API against the model:
// the task of the path waits for the task of kaynak_id, which is done first, whatever
// the type of the link, unless the type says that the two only have to do with each other
func TestAddDependencyFollowsTheModel(t *testing.T) {
	server, _, _ := setupMissingCoverageTestServer(t)
	ctx := context.Background()

	var ids []string
	for _, title := range []string{"Önce yapılacak", "Bekleyen", "Son"} {
		created, err := testinghelpers.StoreTask(ctx, server.isYonetici, title, "", "orta", "", "", nil)
		require.NoError(t, err)
		ids = append(ids, created.ID)
	}
	doneFirst, waiting, last := ids[0], ids[1], ids[2]

	// The type is depends_on when it is left out
	status, _ := callAPI(t, server, http.MethodPost, "/api/v1/tasks/"+waiting+"/dependencies", map[string]string{"kaynak_id": doneFirst})
	require.Equal(t, http.StatusCreated, status)
	assert.Equal(t, []string{fmt.Sprintf("%s>%s:depends_on", doneFirst, waiting)}, linksOf(t, server, waiting))

	// The same link again changes nothing
	status, _ = callAPI(t, server, http.MethodPost, "/api/v1/tasks/"+waiting+"/dependencies", map[string]string{"kaynak_id": doneFirst})
	require.Equal(t, http.StatusCreated, status)
	assert.Len(t, linksOf(t, server, waiting), 1)

	// A type that only relates two tasks is kept as it is given
	status, _ = callAPI(t, server, http.MethodPost, "/api/v1/tasks/"+last+"/dependencies", map[string]string{"kaynak_id": doneFirst, "baglanti_tipi": constants.DependencyTypeRelated})
	require.Equal(t, http.StatusCreated, status)
	assert.Equal(t, []string{fmt.Sprintf("%s>%s:related", doneFirst, last)}, linksOf(t, server, last))

	// A task cannot wait for itself
	status, _ = callAPI(t, server, http.MethodPost, "/api/v1/tasks/"+waiting+"/dependencies", map[string]string{"kaynak_id": waiting})
	assert.Equal(t, http.StatusBadRequest, status)

	// The last task waits for the waiting one: a link that made the first task wait for
	// the last one would close a circle
	status, _ = callAPI(t, server, http.MethodPost, "/api/v1/tasks/"+last+"/dependencies", map[string]string{"kaynak_id": waiting})
	require.Equal(t, http.StatusCreated, status)
	status, _ = callAPI(t, server, http.MethodPost, "/api/v1/tasks/"+doneFirst+"/dependencies", map[string]string{"kaynak_id": last})
	assert.Equal(t, http.StatusBadRequest, status)
	assert.ElementsMatch(t, []string{
		fmt.Sprintf("%s>%s:depends_on", doneFirst, waiting),
		fmt.Sprintf("%s>%s:related", doneFirst, last),
	}, linksOf(t, server, doneFirst), "the refused link is not stored")

	// What the detail of a task says about the tasks waiting for it follows the same rule
	assert.Equal(t, []string{waiting}, tasksWaitingFor(t, server, doneFirst), "the related task does not wait")
	assert.Equal(t, []string{last}, tasksWaitingFor(t, server, waiting))
}

// TestAddDependencyRefusesATypeTheServerDoesNotKnow checks that the route answers a
// link of a type the server does not know with 400 and the message of the server, and
// that nothing is stored. A type written before the model is stored as it is given
func TestAddDependencyRefusesATypeTheServerDoesNotKnow(t *testing.T) {
	server, _, _ := setupMissingCoverageTestServer(t)
	ctx := context.Background()

	doneFirst, err := testinghelpers.StoreTask(ctx, server.isYonetici, "Önce yapılacak", "", "orta", "", "", nil)
	require.NoError(t, err)
	waiting, err := testinghelpers.StoreTask(ctx, server.isYonetici, "Bekleyen", "", "orta", "", "", nil)
	require.NoError(t, err)

	status, reply := callAPIInLanguage(t, server, "en", http.MethodPost, "/api/v1/tasks/"+waiting.ID+"/dependencies",
		map[string]string{"kaynak_id": doneFirst.ID, "baglanti_tipi": "relted"})
	assert.Equal(t, http.StatusBadRequest, status)
	assert.False(t, reply.Success)
	assert.Equal(t, "invalid dependency type: relted. Valid types: "+strings.Join(constants.KnownDependencyTypes(), ", "), reply.Message)
	assert.Empty(t, linksOf(t, server, waiting.ID), "nothing is stored")

	status, _ = callAPI(t, server, http.MethodPost, "/api/v1/tasks/"+waiting.ID+"/dependencies",
		map[string]string{"kaynak_id": doneFirst.ID, "baglanti_tipi": constants.DependencyTypeBagimli})
	assert.Equal(t, http.StatusCreated, status)
	assert.Equal(t, []string{fmt.Sprintf("%s>%s:%s", doneFirst.ID, waiting.ID, constants.DependencyTypeBagimli)}, linksOf(t, server, waiting.ID))
}

// linksOf names the links of a task as the REST API answers them: source, target, type
func linksOf(t *testing.T, server *APIServer, taskID string) []string {
	t.Helper()

	status, envelope := callAPI(t, server, http.MethodGet, "/api/v1/tasks/"+taskID+"/dependencies", nil)
	require.Equal(t, http.StatusOK, status)

	var links []struct {
		SourceID       string `json:"source_id"`
		TargetID       string `json:"target_id"`
		ConnectionType string `json:"connection_type"`
	}
	require.NoError(t, json.Unmarshal(envelope.Data, &links), "data: %s", envelope.Data)

	names := make([]string, len(links))
	for i, link := range links {
		names[i] = fmt.Sprintf("%s>%s:%s", link.SourceID, link.TargetID, link.ConnectionType)
	}
	return names
}

// tasksWaitingFor names the tasks that the detail of a task says wait for it
func tasksWaitingFor(t *testing.T, server *APIServer, taskID string) []string {
	t.Helper()

	var waiting []string
	for _, dependency := range readTask(t, server, taskID).Bagimliliklar {
		waiting = append(waiting, dependency.HedefID)
	}
	return waiting
}
