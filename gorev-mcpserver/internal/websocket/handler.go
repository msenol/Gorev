package websocket

import (
	"log"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// HandleWebSocket handles WebSocket connection requests
func HandleWebSocket(hub *Hub) fiber.Handler {
	return websocket.New(func(c *websocket.Conn) {
		// Extract workspace ID from query params or headers
		workspaceID := c.Query("workspace_id")
		if workspaceID == "" {
			workspaceID = c.Headers("X-Workspace-Id")
		}

		if workspaceID == "" {
			log.Printf("[WebSocket Handler] ❌ Missing workspace_id, closing connection")
			if err := c.Close(); err != nil {
				log.Printf("[WebSocket Handler] Failed to close connection without workspace_id: %v", err)
			}
			return
		}

		// Create new client
		client := &Client{
			ID:          uuid.New().String(),
			WorkspaceID: workspaceID,
			Conn:        c,
			Send:        make(chan *ChangeEvent, 256),
			done:        make(chan struct{}),
		}

		// Register client
		hub.register <- client

		// Send welcome message
		welcomeEvent := &ChangeEvent{
			Type:        EventWorkspaceSync,
			WorkspaceID: workspaceID,
			Action:      "connected",
			Data: map[string]interface{}{
				"client_id": client.ID,
				"message":   "WebSocket connection established",
			},
		}
		client.Send <- welcomeEvent

		// Start read and write pumps. The read pump unregisters the
		// client on exit, which closes Send and ends the write pump;
		// only then is the connection closed and this handler free to
		// return it to the pool.
		go client.WritePump()
		client.ReadPump(hub)
		<-client.done
		if err := c.Close(); err != nil {
			log.Printf("[WebSocket Handler] Failed to close connection: %v", err)
		}
	})
}

// WebSocketUpgradeMiddleware checks if the request can be upgraded to WebSocket
func WebSocketUpgradeMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	}
}
