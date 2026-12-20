package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/constants"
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
	assert.Equal(t, "task not found: olmayan-gorev", call())

	t.Setenv(i18n.LanguageEnv, "tr")
	assert.Equal(t, "görev bulunamadı: olmayan-gorev", call())
}

// TestGorevSuggestionsShowTheirTextsInTheProcessLanguage pins that the titles and
// the descriptions of the suggestions come from the bundles, in the language of the
// process. The engine built them as Turkish literals, so gorev_suggestions answered
// in Turkish inside an English process. A workspace gives one suggestion of every
// kind, and every text of it is checked in both languages
func TestGorevSuggestionsShowTheirTextsInTheProcessLanguage(t *testing.T) {
	// The title and the description of each of the six suggestions
	texts := map[string][]string{
		"tr": {
			"Yüksek öncelikli görevi başlat",
			"'✨ Login page' görevi yüksek öncelikli ve başlamaya hazır",
			"Devam eden görevi tamamla",
			"'✨ Login check' görevi devam ediyor, tamamlamayı düşünün",
			"Benzer tamamlanmış görev bulundu",
			"'✨ Login form' görevi mevcut görevinize benziyor ve tamamlanmış",
			"İlgili template önerisi",
			"'Özellik İsteği' template'i son görevlerinize uygun görünüyor",
			"Gecikmiş görev!",
			"'✨ Payment page' görevi 2 gün gecikmiş",
			"Yaklaşan son tarih",
			"'✨ Search page' görevi 2 gün içinde bitiyor",
		},
		"en": {
			"Start the task of high priority",
			"'✨ Login page' is a task of high priority, ready to start",
			"Complete the task in progress",
			"'✨ Login check' is in progress, consider completing it",
			"A similar completed task was found",
			"'✨ Login form' is similar to the current task and is completed",
			"A relevant template",
			"The template 'Feature Request' fits the recent tasks",
			"Overdue task!",
			"'✨ Payment page' is 2 days overdue",
			"Due date is approaching",
			"'✨ Search page' is due in 2 days",
		},
	}
	other := map[string]string{"tr": "en", "en": "tr"}

	for _, lang := range i18n.SupportedLanguages() {
		t.Run(lang, func(t *testing.T) {
			h := schemaEnvironmentInLanguage(t, lang).Handlers
			// A task of high priority that nothing blocks: a next action to start it
			featureTask(t, h, featureTaskSpec{title: "Login page", priority: constants.PriorityHigh})
			// A task in progress, made the active one: a next action to complete it,
			// and the task a similar one is compared with
			running := featureTask(t, h, featureTaskSpec{title: "Login check"})
			answersText(t, h.GorevGuncelle, map[string]interface{}{"id": running, "status": constants.TaskStatusInProgress})
			// A completed task with the words of the active one: a similar task
			done := featureTask(t, h, featureTaskSpec{title: "Login form"})
			answersText(t, h.GorevGuncelle, map[string]interface{}{"id": done, "status": constants.TaskStatusCompleted})
			answersText(t, h.GorevSetActive, map[string]interface{}{"task_id": running})
			// A task two days past its due date and one due in two days: deadline warnings
			featureTask(t, h, featureTaskSpec{title: "Payment page", dueDate: inDays(-2)})
			featureTask(t, h, featureTaskSpec{title: "Search page", dueDate: inDays(2)})
			// The tasks come from the feature template, whose words make the engine
			// suggest that template

			answer := answersText(t, h.GorevSuggestions, map[string]interface{}{})
			for _, text := range texts[lang] {
				assert.Contains(t, answer, text)
			}
			for _, text := range texts[other[lang]] {
				assert.NotContains(t, answer, text)
			}
		})
	}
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
