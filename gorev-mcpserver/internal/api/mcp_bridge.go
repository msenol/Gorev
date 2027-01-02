package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	mcpgo "github.com/mark3labs/mcp-go/mcp"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	ws "github.com/msenol/gorev/internal/websocket"
)

// handleMCPToolCall handles MCP tool calls forwarded from proxy
func (s *APIServer) handleMCPToolCall(c *fiber.Ctx) error {
	// Extract method from path (supports slash-separated methods like "tools/list")
	path := c.Path()
	prefix := "/api/v1/mcp/"
	if !strings.HasPrefix(path, prefix) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid MCP path",
		})
	}
	toolName := strings.TrimPrefix(path, prefix)

	// Get workspace context from middleware
	workspaceID := c.Locals("workspace_id")

	if workspaceID == nil || workspaceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing workspace context",
		})
	}

	// The context of the workspace the tool runs on
	ctx := s.getContextFromRequest(c)
	wsCtx, err := s.workspaceManager.GetWorkspaceContext(ctx, workspaceID.(string))
	if err != nil {
		if s.onADaemon() {
			// A daemon has no workspace of its own for the tool to run on
			answer := s.noWorkspace(c)
			return c.Status(answer.Code).JSON(fiber.Map{"error": answer.Message})
		}
		// The workspace is not registered: the tool runs on the workspace of the
		// server itself, as the REST handlers do. The context is there for the
		// events of the request, which name the workspace it asked for
		slog.Debug("Workspace not found, the tool runs on the global workspace",
			"workspace_id", workspaceID.(string), "tool", toolName)
		wsCtx = &WorkspaceContext{
			ID:           workspaceID.(string),
			IsYonetici:   s.isYonetici,
			Handlers:     s.globalMCPHandlers(),
			EventEmitter: ws.NewHubEventEmitter(s.wsHub),
		}
	} else {
		slog.Debug("MCP bridge tool call", "tool", toolName, "workspace_id", wsCtx.ID)
	}
	// One set of handlers for the workspace, from its registration to its end: they
	// hold its file watcher and its AI context
	handlers := wsCtx.Handlers

	// Parse request body as MCP tool parameters
	var params map[string]interface{}
	if err := c.BodyParser(&params); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fmt.Sprintf("Invalid request body: %v", err),
		})
	}

	// Call the appropriate MCP tool handler
	result, err := s.dispatchMCPTool(ctx, handlers, toolName, params, wsCtx)
	if err != nil {
		// The message of the bundles names the tool the bridge does not know
		var unknown *unknownToolError
		if errors.As(err, &unknown) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Tool execution failed: %v", err),
		})
	}

	return c.JSON(result)
}

// unknownToolError says that the bridge dispatches no tool of that name. Its message is
// the one of the bundles, in the language of the request
type unknownToolError struct {
	message string
}

func (e *unknownToolError) Error() string {
	return e.message
}

// dispatchMCPTool dispatches MCP tool call to appropriate handler
func (s *APIServer) dispatchMCPTool(ctx context.Context, handlers *mcp.Handlers, toolName string, params map[string]interface{}, wsCtx *WorkspaceContext) (interface{}, error) {
	// The protocol methods of the bridge itself; the tools go through
	// CallTool, the one switch the server of the binary dispatches by too,
	// and this bridge only adds the events a tool's success announces
	switch toolName {
	case "initialize":
		// What the server tells of itself: the protocol version of its library, and
		// the version of its build, as the health check names it
		return map[string]interface{}{
			"protocolVersion": mcpgo.LATEST_PROTOCOL_VERSION,
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    "gorev",
				"version": s.buildVersion(),
			},
		}, nil

	case "tools/list":
		// The tools the registry registers, as the MCP server lists them
		return map[string]interface{}{"tools": mcp.ListTools()}, nil

	case "notifications/initialized":
		// Client notification that initialization is complete
		return map[string]interface{}{}, nil

	case "resources/list":
		// Return empty resources list (we don't support resources yet)
		return map[string]interface{}{
			"resources": []interface{}{},
		}, nil

	case "resources/templates/list":
		// Return empty resource templates list
		return map[string]interface{}{
			"resourceTemplates": []interface{}{},
		}, nil

	case "tools/call":
		// Execute a tool call - body should have "name" and "arguments"
		toolCallName, ok := params["name"].(string)
		if !ok {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.toolsCallNameRequired"))
		}

		// Get arguments (optional)
		var toolArgs map[string]interface{}
		if args, ok := params["arguments"].(map[string]interface{}); ok {
			toolArgs = args
		} else {
			toolArgs = make(map[string]interface{})
		}

		// Recursively call dispatchMCPTool with the actual tool name
		slog.Debug("MCP bridge tool call", "tool", toolCallName, "workspace_id", wsCtx.ID)
		return s.dispatchMCPTool(ctx, handlers, toolCallName, toolArgs, wsCtx)
	}

	if !registeredToolNames()[toolName] {
		return nil, &unknownToolError{i18n.TWithLang(i18n.FromContext(ctx), "error.unknownTool", map[string]interface{}{"Tool": toolName})}
	}

	result, err := handlers.CallTool(toolName, params)
	if err == nil {
		emitForTool(toolName, result, params, wsCtx)
	}
	return result, err
}

// registeredToolNames are the names of the tools the registry registers,
// read once: the registry defines them at start-up and they do not change
var registeredToolNames = sync.OnceValue(func() map[string]bool {
	names := map[string]bool{}
	for _, tool := range mcp.ListTools() {
		names[tool.Name] = true
	}
	return names
})

// emitForTool announces the success of a tool the bridge dispatched to the
// clients of the workspace: most tools announce nothing; the ones which
// change a task, a project or the workspace ask for the event of the change
// or, where the event has no subject of its own, for a sync of the workspace
func emitForTool(toolName string, result interface{}, params map[string]interface{}, wsCtx *WorkspaceContext) {
	emitter := wsCtx.EventEmitter
	switch toolName {
	case "gorev_guncelle", "gorev_duzenle":
		// Emit task updated event
		if taskID, ok := params["id"].(string); ok {
			emitter.EmitTaskUpdated(wsCtx.ID, taskID, params)
		}
	case "gorev_sil":
		// Emit task deleted event
		if taskID, ok := params["id"].(string); ok {
			emitter.EmitTaskDeleted(wsCtx.ID, taskID)
		}
	case "gorev_hierarchy":
		action, _ := params["action"].(string)
		if action == "create_subtask" {
			// Extract subtask ID and emit task created event
			if taskID := extractTaskIDFromResult(result); taskID != "" {
				emitter.EmitTaskCreated(wsCtx.ID, taskID, params)
				return
			}
		}
		emitter.EmitWorkspaceSync(wsCtx.ID)
	case "gorev_bagimlilik_ekle", "gorev_bulk", "gorev_import":
		emitter.EmitWorkspaceSync(wsCtx.ID)
	case "templateden_gorev_olustur":
		// Extract task ID from result and emit task created event
		if taskID := extractTaskIDFromResult(result); taskID != "" {
			emitter.EmitTaskCreated(wsCtx.ID, taskID, params)
		} else {
			// Fallback to workspace sync if ID extraction fails
			emitter.EmitWorkspaceSync(wsCtx.ID)
		}
	case "proje_olustur":
		// Extract project ID and emit project created event
		if projectID := extractTaskIDFromResult(result); projectID != "" {
			emitter.EmitProjectCreated(wsCtx.ID, projectID, params)
		} else {
			emitter.EmitWorkspaceSync(wsCtx.ID)
		}
	case "aktif_proje":
		action, _ := params["action"].(string)
		if action == "set" || action == "clear" {
			emitter.EmitWorkspaceSync(wsCtx.ID)
		}
	case "gorev_context":
		action, _ := params["action"].(string)
		if action == "set_active" {
			emitter.EmitWorkspaceSync(wsCtx.ID)
		}
	}
}

// extractTaskIDFromResult extracts task ID from MCP tool result
// Returns empty string if ID cannot be extracted
func extractTaskIDFromResult(result interface{}) string {
	// MCP result is *mcpgo.CallToolResult with Content slice
	if toolResult, ok := result.(*mcpgo.CallToolResult); ok {
		for _, content := range toolResult.Content {
			// Type assert to TextContent
			if textContent, ok := content.(mcpgo.TextContent); ok {
				// Extract ID using regex pattern "ID: <uuid>"
				// Pattern matches: ID: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
				re := regexp.MustCompile(`ID:\s*([a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12})`)
				if matches := re.FindStringSubmatch(textContent.Text); len(matches) > 1 {
					return matches[1]
				}
			}
		}
	}
	return ""
}

// registerWebSocketRoutes registers WebSocket endpoints for real-time updates
func (s *APIServer) registerWebSocketRoutes() {
	// WebSocket endpoint - handles real-time updates
	// Example: ws://localhost:5082/ws?workspace_id=abc123
	s.app.Get("/ws", ws.WebSocketUpgradeMiddleware(), ws.HandleWebSocket(s.wsHub))

	// WebSocket stats endpoint (for monitoring)
	s.app.Get("/api/v1/ws/stats", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"total_clients": s.wsHub.GetClientCount(),
			"timestamp":     time.Now().Unix(),
		})
	})
}
