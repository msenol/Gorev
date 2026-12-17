package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMCPBridgeListsTheRegisteredTools pins that tools/list through the bridge
// answers the tools the registry registers, with their descriptions and schemas
func TestMCPBridgeListsTheRegisteredTools(t *testing.T) {
	server, _ := newInMemoryTestServer(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/tools/list", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Workspace-Id", "ws-1")
	resp, err := server.app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Tools json.RawMessage `json:"tools"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

	listed, err := json.Marshal(mcp.ListTools())
	require.NoError(t, err)
	require.NotEmpty(t, listed)
	assert.JSONEq(t, string(listed), string(body.Tools))
}
