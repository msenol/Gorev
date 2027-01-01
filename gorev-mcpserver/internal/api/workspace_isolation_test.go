package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRESTRoutesAnswerOnlyForTheirOwnWorkspace pins that the REST routes answer for
// the workspace the request names: in the centralized mode a request of one
// workspace does not read, activate or count the projects, templates and tasks of
// another workspace, and clearing the active project takes only the one of the
// workspace that asks.
func TestRESTRoutesAnswerOnlyForTheirOwnWorkspace(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	inCentralizedMode(t)

	server := NewAPIServer("8080", nil)
	t.Cleanup(func() { _ = server.workspaceManager.CloseAll() })
	ctx := context.Background()
	for _, id := range []string{"alpha", "beta"} {
		_, err := server.workspaceManager.RegisterWorkspaceByID(ctx, id, id)
		require.NoError(t, err)
	}
	workspaceOf := func(id string) *gorev.IsYonetici {
		ws, err := server.workspaceManager.GetWorkspaceContext(ctx, id)
		require.NoError(t, err)
		return ws.IsYonetici
	}
	alpha := workspaceOf("alpha")
	beta := workspaceOf("beta")

	alphaProject, err := alpha.ProjeOlustur(ctx, "project of alpha", "")
	require.NoError(t, err)
	betaProject, err := beta.ProjeOlustur(ctx, "project of beta", "")
	require.NoError(t, err)
	_, err = testinghelpers.StoreTask(ctx, alpha, "task of alpha", "", "orta", alphaProject.ID, "", nil)
	require.NoError(t, err)
	_, err = testinghelpers.StoreTask(ctx, beta, "task of beta", "", "orta", betaProject.ID, "", nil)
	require.NoError(t, err)
	require.NoError(t, beta.VeriYonetici().TemplateOlustur(ctx, &gorev.GorevTemplate{
		Name: "template of beta", Alias: "templatebeta", Category: "Technical", Active: true,
		LanguageCode: "tr", WorkspaceID: "beta",
	}))
	alphaTemplate := &gorev.GorevTemplate{
		Name: "template of alpha", Alias: "templatealpha", DefaultTitle: "{{title}}", Category: "Technical", Active: true,
		LanguageCode: "tr", WorkspaceID: "alpha",
	}
	require.NoError(t, alpha.VeriYonetici().TemplateOlustur(ctx, alphaTemplate))

	status, _ := askRaw(t, server, http.MethodGet, "/api/v1/projects/"+betaProject.ID, "alpha", "")
	assert.Equal(t, http.StatusNotFound, status, "alpha does not read the project of beta over REST")
	status, body := askRaw(t, server, http.MethodGet, "/api/v1/projects/"+alphaProject.ID, "alpha", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "project of alpha")

	status, _ = askRaw(t, server, http.MethodPut, "/api/v1/projects/"+betaProject.ID+"/activate", "alpha", "")
	assert.Equal(t, http.StatusNotFound, status, "alpha does not activate the project of beta over REST")

	status, _ = askRaw(t, server, http.MethodPost, "/api/v1/tasks/from-template", "alpha",
		fmt.Sprintf(`{"template_id":%q,"project_id":%q,"values":{"title":"a task in the project of beta"}}`, alphaTemplate.ID, betaProject.ID))
	assert.Equal(t, http.StatusBadRequest, status, "alpha makes no task in the project of beta over REST")

	status, body = askRaw(t, server, http.MethodGet, "/api/v1/templates", "alpha", "")
	assert.Equal(t, http.StatusOK, status)
	assert.NotContains(t, body, "template of beta", "alpha lists no template of beta over REST")

	status, body = askRaw(t, server, http.MethodGet, "/api/v1/summary", "alpha", "")
	assert.Equal(t, http.StatusOK, status)
	var summary struct {
		Data struct {
			TotalTasks    int `json:"total_tasks"`
			TotalProjects int `json:"total_projects"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &summary))
	assert.Equal(t, 1, summary.Data.TotalTasks, "the summary over REST counts the tasks of alpha only")
	assert.Equal(t, 1, summary.Data.TotalProjects, "the summary over REST counts the projects of alpha only")

	status, _ = askRaw(t, server, http.MethodPut, "/api/v1/projects/"+alphaProject.ID+"/activate", "alpha", "")
	assert.Equal(t, http.StatusOK, status)
	status, body = askRaw(t, server, http.MethodGet, "/api/v1/active-project", "beta", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"data":null`, "beta has no active project: the one set is the project of alpha")

	status, _ = askRaw(t, server, http.MethodDelete, "/api/v1/active-project", "beta", "")
	assert.Equal(t, http.StatusOK, status)
	status, body = askRaw(t, server, http.MethodGet, "/api/v1/active-project", "alpha", "")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, "project of alpha",
		"clearing the active project of beta leaves the one of alpha standing")
}
