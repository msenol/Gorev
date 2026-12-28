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
// to the log for a request, whichever workspace it names. It wrote three for every
// request of the REST API: the request with its headers, the workspace which was found
// and the manager taken out of it, and one more for a workspace which is not registered
func TestTheMiddlewareLogsNothingForARequest(t *testing.T) {
	var lines bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&lines)
	t.Cleanup(func() { log.SetOutput(previous) })

	app := appWithTheMiddleware(workspaces{workspace: standingIn{}})
	for _, workspace := range []string{"one", "no-such-workspace", ""} {
		req := httptest.NewRequest(fiber.MethodGet, "/tasks", nil)
		req.Header.Set("X-Workspace-Id", workspace)

		resp, err := app.Test(req)

		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		assert.Equal(t, fiber.StatusOK, resp.StatusCode, "the request which names %q goes on", workspace)
	}

	assert.Empty(t, lines.String(), "the log of three requests")
}
