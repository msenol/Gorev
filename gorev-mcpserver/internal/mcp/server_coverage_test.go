package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test for ServeSunucu
func TestServeSunucu(t *testing.T) {
	// Create a test server
	config := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: false,
		InitializeI18n:  true,
	}

	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()
	mcpServer, err := YeniMCPSunucu(isYonetici, "test")
	require.NoError(t, err)

	// We can't actually test stdio serving without a real stdio connection
	// But we can verify the function exists and accepts the correct type
	assert.NotNil(t, mcpServer)

	// The actual ServeSunucu function would block waiting for stdio input
	// So we'll just verify it exists and is not nil
	var serveFn = ServeSunucu
	assert.NotNil(t, serveFn)
}

// TestListTools pins that the list is the one the registry registers: what the
// server answers to tools/list, with every tool described and with its schema
func TestListTools(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	s := server.NewMCPServer("test", "1.0.0")
	NewToolRegistry(env.Handlers).RegisterAllTools(s)
	registered := registeredTools(t, s)

	tools := ListTools()
	require.Len(t, tools, len(registered))
	for _, tool := range tools {
		assert.Equal(t, registered[tool.Name], tool, "%s is registered as listed", tool.Name)
		assert.NotEmpty(t, tool.Description, "%s is described", tool.Name)
		assert.Equal(t, "object", tool.InputSchema.Type, "%s has a schema", tool.Name)
	}

	// The tools that replaced the ones of v0.16.0 are the ones listed
	for _, name := range []string{"gorev_altgorev_olustur", "gorev_batch_update", "gorev_set_active", "gorev_nlp_query", "gorev_search_history"} {
		assert.NotContains(t, registered, name)
	}
	for _, name := range []string{"gorev_hierarchy", "aktif_proje", "gorev_bulk", "gorev_context", "gorev_search", "gorev_filter_profile", "gorev_file_watch_add"} {
		assert.Contains(t, registered, name)
	}
}

// Test YeniMCPSunucu with various conditions
func TestYeniMCPSunucu_EdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		setupFunc   func() *gorev.IsYonetici
		expectError bool
	}{
		{
			name: "valid is yonetici",
			setupFunc: func() *gorev.IsYonetici {
				config := &testinghelpers.TestDatabaseConfig{
					UseMemoryDB:     true,
					MigrationsPath:  constants.TestMigrationsPath,
					CreateTemplates: false,
					InitializeI18n:  true,
				}
				t := &testing.T{}
				isYonetici, _ := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
				return isYonetici
			},
			expectError: false,
		},
		{
			name: "nil is yonetici",
			setupFunc: func() *gorev.IsYonetici {
				return nil
			},
			expectError: false, // Should handle nil gracefully
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isYonetici := tt.setupFunc()

			// Test should not panic
			defer func() {
				if r := recover(); r != nil && !tt.expectError {
					t.Errorf("YeniMCPSunucu panicked unexpectedly: %v", r)
				}
			}()

			mcpServer, err := YeniMCPSunucu(isYonetici, "test")

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, mcpServer)
			}
		})
	}
}

// Test server initialization and tool registration
func TestServerToolRegistration(t *testing.T) {
	// Create handlers
	config := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: false,
		InitializeI18n:  true,
	}

	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()
	handlers := YeniHandlers(isYonetici)

	// Create server
	mcpServer := server.NewMCPServer("test", "1.0.0")

	// Register tools
	handlers.RegisterTools(mcpServer)

	// Verify tools were registered
	// Note: The MCP server doesn't expose a way to list registered tools
	// but we can verify the server is properly initialized
	assert.NotNil(t, mcpServer)
}

// toolsOf asks the server for its tools, as a client does, and gives them
func toolsOf(t *testing.T, sunucu *server.MCPServer) []mcp.Tool {
	t.Helper()
	answer := sunucu.HandleMessage(context.Background(), json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	response, ok := answer.(mcp.JSONRPCResponse)
	require.True(t, ok, "%T", answer)
	result, ok := response.Result.(mcp.ListToolsResult)
	require.True(t, ok, "%T", response.Result)
	return result.Tools
}

// TestServersCreatedConcurrentlyHoldEveryTool pins that servers which are made at
// the same time, each with handlers of its own, each list every tool the registry
// registers
func TestServersCreatedConcurrentlyHoldEveryTool(t *testing.T) {
	config := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: false,
		InitializeI18n:  true,
	}
	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	count := constants.TestIterationSmall
	servers := make([]*server.MCPServer, count)
	errs := make(chan error, count)
	for i := range count {
		go func(idx int) {
			var err error
			servers[idx], err = YeniMCPSunucu(isYonetici, "test")
			errs <- err
		}(i)
	}
	for range count {
		require.NoError(t, <-errs)
	}

	for i, sunucu := range servers {
		assert.Len(t, toolsOf(t, sunucu), len(ListTools()), "server %d", i)
	}
}

// TestAServerListsEveryToolOverEitherKindOfDatabase pins that the server lists
// every tool the registry registers over an in-memory database and over a file
func TestAServerListsEveryToolOverEitherKindOfDatabase(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config *testinghelpers.TestDatabaseConfig
	}{
		{"an in-memory database", &testinghelpers.TestDatabaseConfig{
			UseMemoryDB: true, MigrationsPath: constants.TestMigrationsPath, InitializeI18n: true}},
		{"a file database", &testinghelpers.TestDatabaseConfig{
			UseTempFile: true, MigrationsPath: constants.TestMigrationsPath, InitializeI18n: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, tc.config)
			defer cleanup()

			sunucu, err := YeniMCPSunucu(isYonetici, "test")
			require.NoError(t, err)
			assert.Len(t, toolsOf(t, sunucu), len(ListTools()))
		})
	}
}
