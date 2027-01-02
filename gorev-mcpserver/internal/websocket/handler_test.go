package websocket

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	wsclient "github.com/fasthttp/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebSocketUpgradeMiddlewareRejectsPlainHTTP(t *testing.T) {
	app := fiber.New()
	app.Get("/ws", WebSocketUpgradeMiddleware(), func(c *fiber.Ctx) error {
		return c.SendString("upgraded")
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/ws", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusUpgradeRequired, resp.StatusCode)
}

// TestHandleWebSocketLive speaks the protocol over a real socket on the
// loopback: the registration, the welcome event, ping/pong, a broadcast and
// the unregistration when the client goes away.
func TestHandleWebSocketLive(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	app := fiber.New()
	app.Get("/ws", WebSocketUpgradeMiddleware(), HandleWebSocket(hub))

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go func() { _ = app.Listener(listener) }()
	t.Cleanup(func() { _ = app.Shutdown() })

	addr := listener.Addr().String()

	// Without a workspace the handler closes the connection at once.
	conn, _, err := wsclient.DefaultDialer.Dial("ws://"+addr+"/ws", nil)
	require.NoError(t, err)
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(2*time.Second)))
	var refused map[string]interface{}
	assert.Error(t, conn.ReadJSON(&refused))
	_ = conn.Close()

	// With one, the client is welcomed and registered.
	conn, _, err = wsclient.DefaultDialer.Dial("ws://"+addr+"/ws?workspace_id=ws42", nil)
	require.NoError(t, err)
	defer func() { _ = conn.Close() }()
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))

	var welcome map[string]interface{}
	require.NoError(t, conn.ReadJSON(&welcome))
	assert.Equal(t, string(EventWorkspaceSync), welcome["type"])
	assert.Equal(t, "connected", welcome["action"])
	data, ok := welcome["data"].(map[string]interface{})
	require.True(t, ok)
	assert.NotEmpty(t, data["client_id"])

	require.Eventually(t, func() bool { return hub.GetClientCount() == 1 }, 2*time.Second, 5*time.Millisecond)
	assert.Equal(t, 1, hub.GetWorkspaceClientCount("ws42"))

	// Ping is answered with pong, echoing the timestamp.
	require.NoError(t, conn.WriteJSON(map[string]interface{}{"type": "ping", "timestamp": 42}))
	var pong map[string]interface{}
	require.NoError(t, conn.ReadJSON(&pong))
	assert.Equal(t, "pong", pong["type"])
	assert.Equal(t, float64(42), pong["timestamp"])

	// A broadcast for the workspace reaches the socket.
	hub.BroadcastEvent(&ChangeEvent{Type: EventTaskCreated, WorkspaceID: "ws42", EntityID: "t1"})
	var pushed map[string]interface{}
	require.NoError(t, conn.ReadJSON(&pushed))
	assert.Equal(t, "task_created", pushed["type"])
	assert.Equal(t, "t1", pushed["entity_id"])

	// When the client goes away the hub unregisters it.
	_ = conn.Close()
	require.Eventually(t, func() bool { return hub.GetClientCount() == 0 }, 2*time.Second, 5*time.Millisecond)
}
