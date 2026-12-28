package middleware

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

// WorkspaceGetter is a minimal interface for getting workspaces
// This is satisfied by *api.WorkspaceManager
type WorkspaceGetter interface {
	GetWorkspace(ctx context.Context, workspaceID string) (any, error)
}

// WorkspaceMiddleware creates a middleware that extracts workspace context from request headers
// and attaches it to the Fiber context for downstream handlers to use
func WorkspaceMiddleware(getter WorkspaceGetter) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Extract workspace identifiers from headers
		workspaceID := c.Get("X-Workspace-Id")
		workspacePath := c.Get("X-Workspace-Path")
		workspaceName := c.Get("X-Workspace-Name")

		// Store workspace identifiers in context
		c.Locals("workspace_id", workspaceID)
		c.Locals("workspace_path", workspacePath)
		c.Locals("workspace_name", workspaceName)

		// A workspace which is named and registered gives its manager to the handlers.
		// One which is not registered is left out: the handler answers the request with
		// it, as it answers a request which names no workspace
		if workspaceID != "" {
			if workspace, err := getter.GetWorkspace(c.UserContext(), workspaceID); err == nil {
				// Store workspace context in Fiber locals for handlers to access
				c.Locals("workspace", workspace)

				// Extract IsYonetici using interface with 'any' return type
				// This matches WorkspaceContext.GetIsYonetici() any method
				type isYoneticiGetter interface {
					GetIsYonetici() any
				}

				if wg, ok := workspace.(isYoneticiGetter); ok {
					c.Locals("is_yonetici", wg.GetIsYonetici())
				}
			}
		}

		return c.Next()
	}
}

// GetWorkspaceID extracts the workspace ID from Fiber context
func GetWorkspaceID(c *fiber.Ctx) string {
	if id, ok := c.Locals("workspace_id").(string); ok {
		return id
	}
	return ""
}

// GetWorkspacePath extracts the workspace path from Fiber context
func GetWorkspacePath(c *fiber.Ctx) string {
	if path, ok := c.Locals("workspace_path").(string); ok {
		return path
	}
	return ""
}

// GetWorkspaceName extracts the workspace name from Fiber context
func GetWorkspaceName(c *fiber.Ctx) string {
	if name, ok := c.Locals("workspace_name").(string); ok {
		return name
	}
	return ""
}

// GetIsYonetici extracts the IsYonetici from Fiber context
// Returns nil if workspace context is not available
func GetIsYonetici(c *fiber.Ctx) any {
	return c.Locals("is_yonetici")
}
