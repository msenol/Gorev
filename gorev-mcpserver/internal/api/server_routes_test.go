package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestTheRouteOfTheBridgeCarriesOneHandler pins that the route of the MCP bridge
// is registered once. setupRoutes registered it and registerMCPBridgeRoutes did
// once more: the router made one route of the two, with the handler twice
func TestTheRouteOfTheBridgeCarriesOneHandler(t *testing.T) {
	server := setupBasicTestServer(t)

	for _, stack := range server.app.Stack() {
		for _, route := range stack {
			if route.Method == "POST" && route.Path == "/api/v1/mcp/*" {
				assert.Len(t, route.Handlers, 1, "the route of the MCP bridge carries its handler once")
				return
			}
		}
	}
	t.Fatal("the route of the MCP bridge is not registered")
}
