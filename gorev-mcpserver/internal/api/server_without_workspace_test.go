package api

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// routesOfTheServer are the routes under /api/v1 which answer for the server
// itself: they need no workspace
var routesOfTheServer = []string{"/health", "/language", "/workspaces", "/ws/stats", "/daemon/"}

// routesWhichNeedAWorkspace gives the method and the path of every route under
// /api/v1 which answers for a workspace, as the server registers them
func routesWhichNeedAWorkspace(server *APIServer) [][2]string {
	var routes [][2]string
	for _, stack := range server.app.Stack() {
		for _, route := range stack {
			path := strings.TrimPrefix(route.Path, "/api/v1")
			ofTheServer := slices.ContainsFunc(routesOfTheServer, func(own string) bool { return strings.HasPrefix(path, own) })
			if route.Method != "HEAD" && strings.HasPrefix(route.Path, "/api/v1/") && !ofTheServer {
				routes = append(routes, [2]string{route.Method, route.Path})
			}
		}
	}
	return routes
}

// ask sends a request without a body to the server, naming workspace or none, and
// gives the status and the text of the answer: its message, or the error the
// bridge answers with
func ask(t *testing.T, server *APIServer, method, path, workspace string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if workspace != "" {
		req.Header.Set("X-Workspace-Id", workspace)
	}
	resp, err := server.app.Test(req)
	require.NoError(t, err)
	// The handlers answer a message, the bridge an error
	var answer struct {
		Message string `json:"message"`
		Error   any    `json:"error"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&answer))
	require.NoError(t, resp.Body.Close())
	if answer.Message != "" {
		return resp.StatusCode, answer.Message
	}
	text, _ := answer.Error.(string)
	return resp.StatusCode, text
}

// askRaw sends a request with an optional body to the server, naming workspace or
// none, and gives the status and the raw text of the answer
func askRaw(t *testing.T, server *APIServer, method, path, workspace, body string) (int, string) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if workspace != "" {
		req.Header.Set("X-Workspace-Id", workspace)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := server.app.Test(req, -1)
	require.NoError(t, err)
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	return resp.StatusCode, string(data)
}

// TestADaemonAnswersARequestWhichNamesNoWorkspaceWithTheMistakeOfTheRequest pins
// that a server without a workspace of a directory of its own, which is what the
// daemon is, answers a request which names no workspace, or one which is not
// registered, with the mistake of the request, in the language of the request. Every
// handler took the manager of the workspace without asking whether there is one, and
// the request ended in a 500
func TestADaemonAnswersARequestWhichNamesNoWorkspaceWithTheMistakeOfTheRequest(t *testing.T) {
	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		server := NewAPIServer("8080", nil)
		routes := routesWhichNeedAWorkspace(server)
		require.NotEmpty(t, routes)

		for _, route := range routes {
			path := strings.ReplaceAll(route[1], "*", "tools/list")
			t.Run(route[0]+" "+path, func(t *testing.T) {
				// A handler which reads the body first answers the mistake of the body, and
				// one of a route which is gone answers that; none fails the server
				for _, workspace := range []string{"", "no-such-workspace"} {
					status, _ := ask(t, server, route[0], path, workspace)
					assert.NotEqual(t, fiber.StatusInternalServerError, status, "workspace %q", workspace)
				}
			})
		}

		t.Run("the list of tasks", func(t *testing.T) {
			status, message := ask(t, server, fiber.MethodGet, "/api/v1/tasks", "")
			assert.Equal(t, fiber.StatusBadRequest, status)
			assert.Equal(t, i18n.T("error.workspaceRequired"), message)

			status, message = ask(t, server, fiber.MethodGet, "/api/v1/tasks", "no-such-workspace")
			assert.Equal(t, fiber.StatusNotFound, status)
			assert.Equal(t, i18n.T("error.workspaceNotFound", map[string]interface{}{"ID": "no-such-workspace"}), message)
		})

		t.Run("the bridge", func(t *testing.T) {
			status, _ := ask(t, server, fiber.MethodPost, "/api/v1/mcp/tools/list", "")
			assert.Equal(t, fiber.StatusBadRequest, status)

			status, message := ask(t, server, fiber.MethodPost, "/api/v1/mcp/tools/list", "no-such-workspace")
			assert.Equal(t, fiber.StatusNotFound, status)
			assert.Equal(t, i18n.T("error.workspaceNotFound", map[string]interface{}{"ID": "no-such-workspace"}), message)
		})
	})
}

// TestAServerOfOneWorkspaceAnswersForIt pins the rule of the REST reference for a
// server started in the directory of a workspace: a request which names no
// workspace, or one which is not registered, is answered for that workspace
func TestAServerOfOneWorkspaceAnswersForIt(t *testing.T) {
	server, _ := newInMemoryTestServer(t)

	for _, workspace := range []string{"", "no-such-workspace"} {
		status, _ := ask(t, server, fiber.MethodGet, "/api/v1/tasks", workspace)
		assert.Equal(t, fiber.StatusOK, status)
	}
}
