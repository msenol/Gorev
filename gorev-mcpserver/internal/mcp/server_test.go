package mcp

import (
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestYeniMCPSunucu(t *testing.T) {
	// Create test environment using standardized helpers with MCP path
	config := &testinghelpers.TestDatabaseConfig{
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPathMCP, // MCP package path
		CreateTemplates: true,
		InitializeI18n:  true,
	}
	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	// Create MCP server
	server, err := YeniMCPSunucu(isYonetici, "test")
	require.NoError(t, err)
	assert.NotNil(t, server)

	// Verify server has tools registered
	// Note: We can't easily test the tools registration without accessing private fields
	// But we can verify the server was created successfully
	assert.NotNil(t, server)
}

func TestMCPServerIntegration(t *testing.T) {
	// Create test environment using standardized helpers with MCP path
	config := &testinghelpers.TestDatabaseConfig{
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPathMCP, // MCP package path
		CreateTemplates: true,
		InitializeI18n:  true,
	}
	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	// Create and test MCP server
	server, err := YeniMCPSunucu(isYonetici, "test")
	require.NoError(t, err)

	// Test that handlers are properly initialized
	handlers := YeniHandlers(isYonetici)
	assert.NotNil(t, handlers)
	assert.NotNil(t, handlers.isYonetici)

	// Test tool registration (we can't test all tools individually here,
	// but we can ensure the registration process works)
	handlers.RegisterTools(server)

	// If no panic occurred, registration was successful
	assert.True(t, true, "Tool registration completed without panic")
}

// Test MCP server configuration and metadata
func TestMCPServerMetadata(t *testing.T) {
	// Create test environment using standardized helpers with MCP path
	config := &testinghelpers.TestDatabaseConfig{
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPathMCP, // MCP package path
		CreateTemplates: true,
		InitializeI18n:  true,
	}
	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()
	server, err := YeniMCPSunucu(isYonetici, "test")
	require.NoError(t, err)

	// Test server was created with correct metadata
	// Note: The actual server fields are private, so we test indirectly
	assert.NotNil(t, server)
}

// Test handler creation and initialization
func TestHandlerCreation(t *testing.T) {
	// Create test environment using standardized helpers with MCP path
	config := &testinghelpers.TestDatabaseConfig{
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPathMCP, // MCP package path
		CreateTemplates: true,
		InitializeI18n:  true,
	}
	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	// Test handler creation
	handlers := YeniHandlers(isYonetici)
	assert.NotNil(t, handlers)
	assert.Equal(t, isYonetici, handlers.isYonetici)
}

// Test edge cases and error conditions
func TestMCPServerErrorConditions(t *testing.T) {
	t.Run("Nil IsYonetici", func(t *testing.T) {
		// This should not panic but should create handlers with nil isYonetici
		handlers := YeniHandlers(nil)
		assert.NotNil(t, handlers)
		assert.Nil(t, handlers.isYonetici)
	})

	t.Run("Invalid Database Path", func(t *testing.T) {
		// Test with invalid database path
		_, err := gorev.YeniVeriYonetici("/invalid/path/db.sqlite", "file://../../internal/veri/migrations")
		assert.Error(t, err)

		// Ensure this doesn't cause issues in server creation
		// (though in practice this would fail earlier)
	})
}
