package websocket

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gofiber/contrib/websocket"
)

// EventType represents different types of database change events
type EventType string

const (
	EventTaskCreated     EventType = "task_created"
	EventTaskUpdated     EventType = "task_updated"
	EventTaskDeleted     EventType = "task_deleted"
	EventProjectCreated  EventType = "project_created"
	EventProjectUpdated  EventType = "project_updated"
	EventProjectDeleted  EventType = "project_deleted"
	EventTemplateChanged EventType = "template_changed"
	EventWorkspaceSync   EventType = "workspace_sync"
)

// ChangeEvent represents a database change event
type ChangeEvent struct {
	Type        EventType              `json:"type"`
	WorkspaceID string                 `json:"workspace_id"`
	EntityID    string                 `json:"entity_id,omitempty"`
	EntityType  string                 `json:"entity_type,omitempty"`
	Action      string                 `json:"action,omitempty"`
	Data        map[string]interface{} `json:"data,omitempty"`
	Timestamp   int64                  `json:"timestamp"`
}

// Client represents a connected WebSocket client
type Client struct {
	ID          string
	WorkspaceID string
	Conn        *websocket.Conn
	Send        chan *ChangeEvent

	// writeMu serializes writes to Conn: the write pump sends broadcasts
	// while the read pump answers a ping, and the connection allows one
	// writer at a time
	writeMu sync.Mutex

	// done is closed when the write pump exits, so the handler can
	// return the connection to its pool only after the pump stopped
	// touching it
	done chan struct{}

	// closeOnce makes shutdown close the connection exactly once
	closeOnce sync.Once
}

// NewClient creates a client with its channels ready for the pumps
func NewClient(id, workspaceID string, conn *websocket.Conn) *Client {
	return &Client{
		ID:          id,
		WorkspaceID: workspaceID,
		Conn:        conn,
		Send:        make(chan *ChangeEvent, 256),
		done:        make(chan struct{}),
	}
}

// shutdown closes the connection exactly once. Closing it is the signal
// which unblocks the sibling pump, so whichever pump ends first calls it.
func (c *Client) shutdown() {
	c.closeOnce.Do(func() {
		_ = c.Conn.Close()
	})
}

// writeMessage sends one message under the write lock
func (c *Client) writeMessage(messageType int, data []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.Conn.WriteMessage(messageType, data)
}

// writeJSON sends one JSON message under the write lock
func (c *Client) writeJSON(v interface{}) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.Conn.WriteJSON(v)
}

// Hub manages WebSocket connections and broadcasting
type Hub struct {
	// Registered clients by workspace ID
	clients map[string]map[*Client]bool

	// Inbound events from database changes
	broadcast chan *ChangeEvent

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Mutex for thread-safe access
	mu sync.RWMutex
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]map[*Client]bool),
		broadcast:  make(chan *ChangeEvent, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the hub's event loop
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if _, ok := h.clients[client.WorkspaceID]; !ok {
				h.clients[client.WorkspaceID] = make(map[*Client]bool)
			}
			h.clients[client.WorkspaceID][client] = true
			h.mu.Unlock()
			log.Printf("[WebSocket Hub] ✓ Client registered: %s (workspace: %s)", client.ID, client.WorkspaceID)

		case client := <-h.unregister:
			h.mu.Lock()
			removed := h.removeLocked(client)
			h.mu.Unlock()
			if removed {
				log.Printf("[WebSocket Hub] ✗ Client unregistered: %s (workspace: %s)", client.ID, client.WorkspaceID)
			}

		case event := <-h.broadcast:
			// The write lock: a full buffer disconnects its client, which
			// deletes from the map the counters read.
			h.mu.Lock()
			var disconnected []*Client
			if clients, ok := h.clients[event.WorkspaceID]; ok {
				for client := range clients {
					select {
					case client.Send <- event:
						// Event sent successfully
					default:
						// Client's send buffer is full, disconnect it below
						h.removeLocked(client)
						disconnected = append(disconnected, client)
					}
				}
			}
			h.mu.Unlock()
			for _, client := range disconnected {
				log.Printf("[WebSocket Hub] ⚠ Client send buffer full, disconnecting: %s", client.ID)
			}
		}
	}
}

// removeLocked deletes the client from its workspace and closes its Send
// channel, ending its write pump. The hub lock must be held. It reports
// whether the client was registered.
func (h *Hub) removeLocked(client *Client) bool {
	clients, ok := h.clients[client.WorkspaceID]
	if !ok {
		return false
	}
	if _, exists := clients[client]; !exists {
		return false
	}
	delete(clients, client)
	close(client.Send)
	if len(clients) == 0 {
		delete(h.clients, client.WorkspaceID)
	}
	return true
}

// BroadcastEvent sends an event to all clients in a workspace
func (h *Hub) BroadcastEvent(event *ChangeEvent) {
	h.broadcast <- event
}

// GetClientCount returns the total number of connected clients
func (h *Hub) GetClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	count := 0
	for _, clients := range h.clients {
		count += len(clients)
	}
	return count
}

// GetWorkspaceClientCount returns the number of clients for a specific workspace
func (h *Hub) GetWorkspaceClientCount(workspaceID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if clients, ok := h.clients[workspaceID]; ok {
		return len(clients)
	}
	return 0
}

// ReadPump reads messages from the WebSocket connection
func (c *Client) ReadPump(hub *Hub) {
	// Closing the connection unblocks the write pump; unregistering
	// closes Send, which ends it for good. The handler waits for the
	// pump before returning the connection to its pool.
	defer func() {
		c.shutdown()
		hub.unregister <- c
	}()

	for {
		var msg map[string]interface{}
		err := c.Conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("[WebSocket Client] ⚠ Read error: %v", err)
			}
			break
		}

		// Handle ping/pong or other client messages
		if msgType, ok := msg["type"].(string); ok {
			if msgType == "ping" {
				// Send pong
				pong := map[string]interface{}{
					"type":      "pong",
					"timestamp": msg["timestamp"],
				}
				err := c.writeJSON(pong)
				if err != nil {
					log.Printf("[WebSocket Client] Failed to send pong: %v", err)
				}
			}
		}
	}
}

// WritePump writes messages to the WebSocket connection. A failed write
// shuts the connection down, which unblocks the read pump; either pump
// ending thus ends both, and done tells the handler the pump is over.
func (c *Client) WritePump() {
	defer func() {
		c.shutdown()
		close(c.done)
	}()

	for event := range c.Send {
		data, err := json.Marshal(event)
		if err != nil {
			log.Printf("[WebSocket Client] ⚠ Marshal error: %v", err)
			continue
		}

		err = c.writeMessage(websocket.TextMessage, data)
		if err != nil {
			log.Printf("[WebSocket Client] ⚠ Write error: %v", err)
			return
		}
	}
}
