package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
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
	// Map tool name to handler method. Every tool the registry registers is
	// dispatched here; the protocol methods of the bridge have their cases
	// after the tools. TestTheThreeListsOfTheToolsAgree, reading this switch
	// against the registry, keeps the two in step.
	var result interface{}
	var err error

	switch toolName {
	// Task management tools (6)
	case "gorev_listele":
		result, err = handlers.GorevListele(params)
	case "gorev_detay":
		result, err = handlers.GorevDetay(params)
	case "gorev_guncelle":
		result, err = handlers.GorevGuncelle(params)
		if err == nil {
			// Emit task updated event
			if taskID, ok := params["id"].(string); ok {
				wsCtx.EventEmitter.EmitTaskUpdated(wsCtx.ID, taskID, params)
			}
		}
	case "gorev_duzenle":
		result, err = handlers.GorevDuzenle(params)
		if err == nil {
			// Emit task updated event
			if taskID, ok := params["id"].(string); ok {
				wsCtx.EventEmitter.EmitTaskUpdated(wsCtx.ID, taskID, params)
			}
		}
	case "gorev_sil":
		result, err = handlers.GorevSil(params)
		if err == nil {
			// Emit task deleted event
			if taskID, ok := params["id"].(string); ok {
				wsCtx.EventEmitter.EmitTaskDeleted(wsCtx.ID, taskID)
			}
		}

	// Unified hierarchy handler
	case "gorev_hierarchy":
		result, err = handlers.GorevHierarchy(params)
		if err == nil {
			action, _ := params["action"].(string)
			if action == "create_subtask" {
				// Extract subtask ID and emit task created event
				if taskID := extractTaskIDFromResult(result); taskID != "" {
					wsCtx.EventEmitter.EmitTaskCreated(wsCtx.ID, taskID, params)
				} else {
					wsCtx.EventEmitter.EmitWorkspaceSync(wsCtx.ID)
				}
			} else {
				wsCtx.EventEmitter.EmitWorkspaceSync(wsCtx.ID)
			}
		}

	// Dependency (kept separate - frequently used)
	case "gorev_bagimlilik_ekle":
		result, err = handlers.GorevBagimlilikEkle(params)
		if err == nil {
			wsCtx.EventEmitter.EmitWorkspaceSync(wsCtx.ID)
		}

	// Template tools (2)
	case "template_listele":
		result, err = handlers.TemplateListele(params)
	case "templateden_gorev_olustur":
		result, err = handlers.TemplatedenGorevOlustur(params)
		if err == nil {
			// Extract task ID from result and emit task created event
			if taskID := extractTaskIDFromResult(result); taskID != "" {
				wsCtx.EventEmitter.EmitTaskCreated(wsCtx.ID, taskID, params)
			} else {
				// Fallback to workspace sync if ID extraction fails
				wsCtx.EventEmitter.EmitWorkspaceSync(wsCtx.ID)
			}
		}

	// Project tools (6)
	case "proje_olustur":
		result, err = handlers.ProjeOlustur(params)
		if err == nil {
			// Extract project ID and emit project created event
			if projectID := extractTaskIDFromResult(result); projectID != "" {
				wsCtx.EventEmitter.EmitProjectCreated(wsCtx.ID, projectID, params)
			} else {
				wsCtx.EventEmitter.EmitWorkspaceSync(wsCtx.ID)
			}
		}
	case "proje_listele":
		result, err = handlers.ProjeListele(params)
	case "proje_gorevleri":
		result, err = handlers.ProjeGorevleri(params)

	// Unified active project handler
	case "aktif_proje":
		result, err = handlers.AktifProje(params)
		if err == nil {
			action, _ := params["action"].(string)
			if action == "set" || action == "clear" {
				wsCtx.EventEmitter.EmitWorkspaceSync(wsCtx.ID)
			}
		}

	// Summary tool (1)
	case "ozet_goster":
		result, err = handlers.OzetGoster(params)

	// Unified bulk operations handler
	case "gorev_bulk":
		result, err = handlers.GorevBulk(params)
		if err == nil {
			wsCtx.EventEmitter.EmitWorkspaceSync(wsCtx.ID)
		}

	// Unified filter profile handler
	case "gorev_filter_profile":
		result, err = handlers.GorevFilterProfile(params)

	// File watch tools
	case "gorev_file_watch_add":
		result, err = handlers.GorevFileWatchAdd(params)
	case "gorev_file_watch_remove":
		result, err = handlers.GorevFileWatchRemove(params)
	case "gorev_file_watch_list":
		result, err = handlers.GorevFileWatchList(params)
	case "gorev_file_watch_stats":
		result, err = handlers.GorevFileWatchStats(params)

	// Unified IDE management handler
	case "gorev_ide":
		result, err = handlers.IDEManage(params)

	// Unified AI context handler
	case "gorev_context":
		result, err = handlers.GorevContext(params)
		if err == nil {
			action, _ := params["action"].(string)
			if action == "set_active" {
				wsCtx.EventEmitter.EmitWorkspaceSync(wsCtx.ID)
			}
		}

	// Unified search handler
	case "gorev_search":
		result, err = handlers.GorevSearch(params)

	// Data export/import (kept separate - distinct operations)
	case "gorev_export":
		result, err = handlers.GorevExport(params)
	case "gorev_import":
		result, err = handlers.GorevImport(params)
		if err == nil {
			wsCtx.EventEmitter.EmitWorkspaceSync(wsCtx.ID)
		}

	// AI advanced (kept separate - complex operations)
	case "gorev_ai":
		result, err = handlers.GorevAI(params)
	case "gorev_suggestions":
		result, err = handlers.GorevSuggestions(params)

	// MCP Protocol methods
	case "initialize":
		// What the server tells of itself: the protocol version of its library, and
		// the version of its build, as the health check names it
		result = map[string]interface{}{
			"protocolVersion": mcpgo.LATEST_PROTOCOL_VERSION,
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    "gorev",
				"version": s.buildVersion(),
			},
		}
		err = nil

	case "tools/list":
		// The tools the registry registers, as the MCP server lists them
		result = map[string]interface{}{"tools": mcp.ListTools()}
		err = nil

	case "notifications/initialized":
		// Client notification that initialization is complete
		result = map[string]interface{}{}
		err = nil

	case "resources/list":
		// Return empty resources list (we don't support resources yet)
		result = map[string]interface{}{
			"resources": []interface{}{},
		}
		err = nil

	case "resources/templates/list":
		// Return empty resource templates list
		result = map[string]interface{}{
			"resourceTemplates": []interface{}{},
		}
		err = nil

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

	default:
		return nil, &unknownToolError{i18n.TWithLang(i18n.FromContext(ctx), "error.unknownTool", map[string]interface{}{"Tool": toolName})}
	}

	return result, err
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
