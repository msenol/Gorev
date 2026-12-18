package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestToolAnswersInTheProcessLanguage pins that a tool answers in the language of
// the process, which GOREV_LANG sets, through the data layer. MCP handlers carry
// no request context, so the process is where their language comes from.
func TestToolAnswersInTheProcessLanguage(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })

	call := func() string {
		result, err := env.Handlers.GorevAltGorevOlustur(map[string]interface{}{
			"parent_id": "olmayan-gorev",
			"title":     "Alt görev",
		})
		require.NoError(t, err)
		return getResultText(result)
	}

	t.Setenv(i18n.LanguageEnv, "en")
	assert.Equal(t, "failed to create subtask: parent task not found", call())

	t.Setenv(i18n.LanguageEnv, "tr")
	assert.Equal(t, "alt görev oluşturulamadı: üst görev bulunamadı", call())
}

// TestRegistryDescribesTheToolsInTheProcessLanguage pins that the registry builds
// the descriptions of the tools, of their parameters and of the pagination from
// the language of the process.
func TestRegistryDescribesTheToolsInTheProcessLanguage(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	registry := NewToolRegistry(env.Handlers)

	described := func(lang string) map[string]mcp.Tool {
		t.Setenv(i18n.LanguageEnv, lang)
		s := server.NewMCPServer("test", "1.0.0")
		registry.RegisterAllTools(s)
		return registeredTools(t, s)
	}

	turkish, english := described("tr"), described("en")
	require.Contains(t, english, "gorev_listele")
	require.Contains(t, english, "gorev_bulk")
	require.Contains(t, english, "proje_gorevleri")

	assert.Equal(t, "Görevleri durum, proje, son teslim tarihi gibi kriterlere göre filtreleyerek ve sıralayarak listeler.", turkish["gorev_listele"].Description)
	assert.Equal(t, "Lists tasks by filtering and sorting according to criteria such as status, project, due date.", english["gorev_listele"].Description)
	assert.Equal(t, "Filtrelenecek görev durumu (beklemede, devam_ediyor, tamamlandi, iptal)", property(t, turkish["gorev_listele"], "status"))
	assert.Equal(t, "Task status to filter (beklemede, devam_ediyor, tamamlandi, iptal)", property(t, english["gorev_listele"], "status"))
	// A unified tool: its description was a raw key until the bundles were complete
	assert.Equal(t, "Birden fazla görevde toplu işlem. İşlemler: transition (durum değiştir), tag (etiket ekle, kaldır veya değiştir), update (alanları güncelle).", turkish["gorev_bulk"].Description)
	assert.Equal(t, "Bulk operations on multiple tasks. Operations: transition (change status), tag (add, remove or replace tags), update (update fields).", english["gorev_bulk"].Description)
	// The pagination of proje_gorevleri: TTaskCount lacked its language argument
	assert.Equal(t, "Döndürülecek maksimum görev sayısı (varsayılan: 50)", property(t, turkish["proje_gorevleri"], "limit"))
	assert.Equal(t, "Maximum number of tasks to return (default: 50)", property(t, english["proje_gorevleri"], "limit"))
}

// registeredTools asks the server for its tools, by name
func registeredTools(t *testing.T, s *server.MCPServer) map[string]mcp.Tool {
	t.Helper()

	reply := s.HandleMessage(context.Background(), json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	response, ok := reply.(mcp.JSONRPCResponse)
	require.True(t, ok, "%T", reply)
	result, ok := response.Result.(mcp.ListToolsResult)
	require.True(t, ok, "%T", response.Result)
	tools := make(map[string]mcp.Tool, len(result.Tools))
	for _, tool := range result.Tools {
		tools[tool.Name] = tool
	}
	return tools
}

// property returns the description of an input property of the tool
func property(t *testing.T, tool mcp.Tool, name string) string {
	t.Helper()

	schema, ok := tool.InputSchema.Properties[name].(map[string]interface{})
	require.True(t, ok, "%s has no property %s", tool.Name, name)
	description, _ := schema["description"].(string)
	return description
}
