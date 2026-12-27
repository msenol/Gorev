package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestInitializeNamesTheVersionOfTheBuild pins that the server names the version of
// its build in its answer to initialize. It answered 1.0.0 whatever the build was
func TestInitializeNamesTheVersionOfTheBuild(t *testing.T) {
	sunucu, err := YeniMCPSunucu(nil, "v0.18.1")
	require.NoError(t, err)

	const request = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`
	answer := sunucu.HandleMessage(context.Background(), json.RawMessage(request))

	response, ok := answer.(mcp.JSONRPCResponse)
	require.True(t, ok, "%T", answer)
	result, ok := response.Result.(mcp.InitializeResult)
	require.True(t, ok, "%T", response.Result)
	assert.Equal(t, "gorev", result.ServerInfo.Name)
	assert.Equal(t, "v0.18.1", result.ServerInfo.Version)
	assert.Equal(t, mcp.LATEST_PROTOCOL_VERSION, result.ProtocolVersion)
}
