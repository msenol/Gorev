package websocket

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newClient(id, workspace string, buffer int) *Client {
	client := NewClient(id, workspace, nil)
	client.Send = make(chan *ChangeEvent, buffer)
	return client
}

// runningHub starts a hub with its event loop running
func runningHub() *Hub {
	hub := NewHub()
	go hub.Run()
	return hub
}

// waitForClients waits until the hub counts n registered clients
func waitForClients(t *testing.T, hub *Hub, n int) {
	t.Helper()
	require.Eventually(t, func() bool { return hub.GetClientCount() == n }, 2*time.Second, 5*time.Millisecond)
}

func TestHubRegisterUnregisterAndCounts(t *testing.T) {
	hub := runningHub()

	c1 := newClient("1", "ws1", 16)
	hub.register <- c1
	waitForClients(t, hub, 1)
	assert.Equal(t, 1, hub.GetWorkspaceClientCount("ws1"))
	assert.Equal(t, 0, hub.GetWorkspaceClientCount("other"))

	c2 := newClient("2", "ws2", 16)
	hub.register <- c2
	waitForClients(t, hub, 2)

	hub.unregister <- c1
	waitForClients(t, hub, 1)
	_, ok := <-c1.Send
	assert.False(t, ok, "unregister closes the client's send channel")

	// Unregistering a client that was never registered is a no-op.
	hub.unregister <- newClient("ghost", "ws1", 1)
	assert.Equal(t, 1, hub.GetClientCount())
}

func TestHubBroadcastOnlyToWorkspace(t *testing.T) {
	hub := runningHub()

	c1 := newClient("1", "ws1", 16)
	c2 := newClient("2", "ws2", 16)
	hub.register <- c1
	hub.register <- c2
	waitForClients(t, hub, 2)

	hub.BroadcastEvent(&ChangeEvent{Type: EventTaskCreated, WorkspaceID: "ws1", EntityID: "t1"})

	select {
	case ev := <-c1.Send:
		assert.Equal(t, EventTaskCreated, ev.Type)
		assert.Equal(t, "t1", ev.EntityID)
	case <-time.After(2 * time.Second):
		t.Fatal("the workspace client did not receive the broadcast")
	}
	assert.Len(t, c2.Send, 0, "the other workspace receives nothing")
}

func TestHubBroadcastDisconnectsFullBuffer(t *testing.T) {
	hub := runningHub()

	full := newClient("full", "ws1", 1)
	full.Send <- &ChangeEvent{Type: EventTaskCreated, WorkspaceID: "ws1"} // occupy the buffer
	hub.register <- full
	waitForClients(t, hub, 1)

	hub.BroadcastEvent(&ChangeEvent{Type: EventTaskUpdated, WorkspaceID: "ws1", EntityID: "t1"})

	waitForClients(t, hub, 0)
	<-full.Send // the occupying event
	_, ok := <-full.Send
	assert.False(t, ok, "the full client's channel is closed")
}

// TestHubConcurrentUse stresses the hub with register/unregister cycles,
// broadcasts to full buffers and concurrent counters. It is the regression
// test for the broadcast path, which deletes from the client map: that
// mutation must not run under the read lock the counters hold.
func TestHubConcurrentUse(t *testing.T) {
	hub := runningHub()

	var wg sync.WaitGroup
	stop := make(chan struct{})

	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					_ = hub.GetClientCount()
					_ = hub.GetWorkspaceClientCount("ws1")
					runtime.Gosched()
				}
			}
		}()
	}

	for cycle := 0; cycle < 25; cycle++ {
		full := newClient(fmt.Sprintf("full-%d", cycle), "ws1", 1)
		full.Send <- &ChangeEvent{Type: EventTaskCreated, WorkspaceID: "ws1"}
		hub.register <- full
		hub.BroadcastEvent(&ChangeEvent{Type: EventTaskUpdated, WorkspaceID: "ws1", EntityID: "t1"})
		waitForClients(t, hub, 0)
		hub.unregister <- full // already disconnected by the broadcast: a no-op
	}

	close(stop)
	wg.Wait()
}

func TestHubEventEmitter(t *testing.T) {
	hub := NewHub()
	emitter := NewHubEventEmitter(hub)
	data := map[string]interface{}{"title": "x"}

	cases := []struct {
		name   string
		emit   func()
		typ    EventType
		entity string
		action string
	}{
		{"task created", func() { emitter.EmitTaskCreated("ws", "e1", data) }, EventTaskCreated, "e1", "created"},
		{"task updated", func() { emitter.EmitTaskUpdated("ws", "e1", data) }, EventTaskUpdated, "e1", "updated"},
		{"task deleted", func() { emitter.EmitTaskDeleted("ws", "e1") }, EventTaskDeleted, "e1", "deleted"},
		{"project created", func() { emitter.EmitProjectCreated("ws", "e1", data) }, EventProjectCreated, "e1", "created"},
		{"project updated", func() { emitter.EmitProjectUpdated("ws", "e1", data) }, EventProjectUpdated, "e1", "updated"},
		{"project deleted", func() { emitter.EmitProjectDeleted("ws", "e1") }, EventProjectDeleted, "e1", "deleted"},
		{"template changed", func() { emitter.EmitTemplateChanged("ws") }, EventTemplateChanged, "", "changed"},
		{"workspace sync", func() { emitter.EmitWorkspaceSync("ws") }, EventWorkspaceSync, "", "sync"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.emit()
			select {
			case ev := <-hub.broadcast:
				assert.Equal(t, tc.typ, ev.Type)
				assert.Equal(t, "ws", ev.WorkspaceID)
				assert.Equal(t, tc.entity, ev.EntityID)
				assert.Equal(t, tc.action, ev.Action)
				assert.Positive(t, ev.Timestamp)
			case <-time.After(2 * time.Second):
				t.Fatal("the emitter broadcast nothing")
			}
		})
	}
}
