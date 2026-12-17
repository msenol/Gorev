package mcp

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/gorev"
)

// YeniMCPSunucu yeni bir MCP sunucusu oluşturur
func YeniMCPSunucu(isYonetici *gorev.IsYonetici) (*server.MCPServer, error) {
	// MCP sunucusunu oluştur
	s := server.NewMCPServer("gorev", "1.0.0")

	// Handler'ları oluştur ve kaydet
	handlers := YeniHandlers(isYonetici)
	handlers.RegisterTools(s)

	return s, nil
}

// YeniMCPSunucuWithDebug yeni bir MCP sunucusu oluşturur (debug desteği ile)
func YeniMCPSunucuWithDebug(isYonetici *gorev.IsYonetici, debug bool) (*server.MCPServer, error) {
	// MCP sunucusunu oluştur
	s := server.NewMCPServer("gorev", "1.0.0")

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
