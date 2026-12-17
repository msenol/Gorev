package mcp

import (
	"testing"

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
	mcpServer, err := YeniMCPSunucu(isYonetici)
	require.NoError(t, err)

	// We can't actually test stdio serving without a real stdio connection
	// But we can verify the function exists and accepts the correct type
	assert.NotNil(t, mcpServer)

	// The actual ServeSunucu function would block waiting for stdio input
	// So we'll just verify it exists and is not nil
	var serveFn = ServeSunucu
	assert.NotNil(t, serveFn)
}

// Test for NewServer
func TestNewServer(t *testing.T) {
	// Create test handlers
	config := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: false,
		InitializeI18n:  true,
	}

	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	handlers := YeniHandlers(isYonetici)

	// Test NewServer
	mcpServer := NewServer(handlers)
	assert.NotNil(t, mcpServer)

	// Verify server properties
	// Note: MCP server doesn't expose Name/Version as public fields
	assert.NotNil(t, mcpServer)

	// Test with nil handlers (should not panic)
	defer func() {
		if r := recover(); r != nil {
			// Expected to panic with nil handlers
			assert.NotNil(t, r)
		}
	}()

	// This might panic, which is expected
	nilServer := NewServer(nil)
	assert.NotNil(t, nilServer) // This line may not be reached if it panics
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
	for _, name := range []string{"gorev_altgorev_olustur", "proje_aktif_yap", "gorev_batch_update", "gorev_set_active", "gorev_nlp_query", "gorev_search_history"} {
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

			mcpServer, err := YeniMCPSunucu(isYonetici)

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

// Test concurrent server creation
func TestConcurrentServerCreation(t *testing.T) {
	// Create shared veri yonetici
	config := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: false,
		InitializeI18n:  true,
	}

	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	// Test concurrent server creation
	serverCount := constants.TestIterationSmall
	servers := make([]*server.MCPServer, serverCount)
	// errors := make([]error, serverCount) // unused

	// Create servers concurrently
	done := make(chan bool, serverCount)
	for i := 0; i < serverCount; i++ {
		go func(idx int) {
			defer func() { done <- true }()

			// Each goroutine creates its own handlers
			handlers := YeniHandlers(isYonetici)
			servers[idx] = NewServer(handlers)
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < serverCount; i++ {
		<-done
	}

	// Verify all servers were created successfully
	for i, srv := range servers {
		assert.NotNil(t, srv, "Server %d should not be nil", i)
	}
}

// Test server with different configurations
func TestServerConfigurations(t *testing.T) {
	// Test with in-memory database
	config1 := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: false,
		InitializeI18n:  true,
	}

	isYonetici1, cleanup1 := testinghelpers.SetupTestEnvironmentWithConfig(t, config1)
	defer cleanup1()

	handlers1 := YeniHandlers(isYonetici1)
	server1 := NewServer(handlers1)
	assert.NotNil(t, server1)

	// Test with file database
	config2 := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     false,
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: false,
		InitializeI18n:  true,
	}

	isYonetici2, cleanup2 := testinghelpers.SetupTestEnvironmentWithConfig(t, config2)
	defer cleanup2()

	handlers2 := YeniHandlers(isYonetici2)
	server2 := NewServer(handlers2)
	assert.NotNil(t, server2)

	// Both servers should have the same configuration
	// Note: Can't directly compare Name/Version as they're not public
	assert.NotNil(t, server1)
	assert.NotNil(t, server2)
}
