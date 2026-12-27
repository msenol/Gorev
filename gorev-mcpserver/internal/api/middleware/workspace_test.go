package middleware

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// workspaces is a getter which knows one workspace or none
type workspaces struct{ workspace any }

func (w workspaces) GetWorkspace(context.Context, string) (any, error) {
	if w.workspace == nil {
		return nil, errors.New("no such workspace")
	}
	return w.workspace, nil
}

// standingIn has what the middleware reads from a workspace
type standingIn struct{}

func (standingIn) GetIsYonetici() any { return nil }

// appWithTheMiddleware makes an application with the middleware of the workspace
// and one route, which answers with the identifier of the request's workspace
func appWithTheMiddleware(getter WorkspaceGetter) *fiber.App {
	app := fiber.New()
	app.Use(WorkspaceMiddleware(getter))
	app.Get("/tasks", func(c *fiber.Ctx) error {
		return c.SendString(GetWorkspaceID(c))
	})
	return app
}

// TestTheMiddlewareLogsNothingForARequest pins that the middleware writes no line
// to the log for a request. It wrote three for every request of the REST API: the
// request with its headers, the workspace which was found and the manager which was
// taken out of it
func TestTheMiddlewareLogsNothingForARequest(t *testing.T) {
	var lines bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&lines)
	t.Cleanup(func() { log.SetOutput(previous) })

	app := appWithTheMiddleware(workspaces{workspace: standingIn{}})
	for _, workspace := range []string{"one", ""} {
		req := httptest.NewRequest(fiber.MethodGet, "/tasks", nil)
		req.Header.Set("X-Workspace-Id", workspace)

		resp, err := app.Test(req)

		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	}

	assert.Empty(t, lines.String(), "the log of two requests")
}

// TestTheMiddlewareNamesAWorkspaceWhichIsNotRegistered pins that a request which
// names a workspace the getter does not know is told of it in the log: the request
// goes on, and nothing else says why it found no workspace
func TestTheMiddlewareNamesAWorkspaceWhichIsNotRegistered(t *testing.T) {
	var lines bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&lines)
	t.Cleanup(func() { log.SetOutput(previous) })

	app := appWithTheMiddleware(workspaces{})

	req := httptest.NewRequest(fiber.MethodGet, "/tasks", nil)
	req.Header.Set("X-Workspace-Id", "no-such-workspace")
	resp, err := app.Test(req)

	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	assert.Contains(t, lines.String(), "no-such-workspace")
}
