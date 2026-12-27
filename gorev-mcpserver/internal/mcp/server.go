package mcp

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/gorev"
)

// YeniMCPSunucu yeni bir MCP sunucusu oluşturur. Sunucu, `initialize` yanıtında
// `version` ile adlandırılan derlemenin sürümünü söyler
func YeniMCPSunucu(isYonetici *gorev.IsYonetici, version string) (*server.MCPServer, error) {
	return YeniMCPSunucuWithDebug(isYonetici, false, version)
}

// YeniMCPSunucuWithDebug yeni bir MCP sunucusu oluşturur (debug desteği ile).
// Sunucu, `initialize` yanıtında `version` ile adlandırılan derlemenin sürümünü söyler
func YeniMCPSunucuWithDebug(isYonetici *gorev.IsYonetici, debug bool, version string) (*server.MCPServer, error) {
	// MCP sunucusunu oluştur
	s := server.NewMCPServer("gorev", version)

	// Handler'ları oluştur ve kaydet (debug flag ile)
	handlers := YeniHandlersWithDebug(isYonetici, debug)
	handlers.RegisterTools(s)

	return s, nil
}

// ServeSunucu MCP sunucusunu stdio üzerinden çalıştırır
func ServeSunucu(s *server.MCPServer) error {
	return server.ServeStdio(s)
}

// NewServer creates a new MCP server with the given handlers
func NewServer(handlers *Handlers) *server.MCPServer {
	s := server.NewMCPServer("gorev", "1.0.0")
	handlers.RegisterTools(s)
	return s
}

// ListTools returns the tools the registry defines, with their descriptions and
// their schemas in the language of the process: what the server answers to a
// tools/list request
func ListTools() []mcp.Tool {
	registry := NewToolRegistry(YeniHandlers(nil))
	registry.defineTools()
	return registry.tools
}
