package mcp

import (
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// callSearch calls gorev_search and returns the text of its answer
func callSearch(t *testing.T, h *Handlers, params map[string]interface{}) string {
	t.Helper()

	result, err := h.GorevSearch(params)
	require.NoError(t, err)
	return getResultText(result)
}

// searchHistoryRows counts the rows of the history the table holds for a workspace
func searchHistoryRows(t *testing.T, env *TestEnvironment, workspace string) (count int, lastQuery string) {
	t.Helper()

	db, err := env.DataManager.GetDB()
	require.NoError(t, err)
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM search_history WHERE workspace_id = ?", workspace).Scan(&count))
	if count > 0 {
		require.NoError(t, db.QueryRow("SELECT query FROM search_history WHERE workspace_id = ? ORDER BY id DESC LIMIT 1", workspace).Scan(&lastQuery))
	}
	return count, lastQuery
}

// TestSearchHistoryToolAnswersTheSearchesMade pins that the history mode answers
// with the searches that were made, most recent first, from the table
func TestSearchHistoryToolAnswersTheSearchesMade(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	h := env.Handlers

	assert.Equal(t, "Henüz arama yapılmamış.", callSearch(t, h, map[string]interface{}{"mode": "history"}))

	callSearch(t, h, map[string]interface{}{"mode": "advanced", "query": "login", "filters": map[string]interface{}{"durum": "beklemede"}})
	callSearch(t, h, map[string]interface{}{"mode": "nlp", "query": "release notes"})

	count, lastQuery := searchHistoryRows(t, env, "default")
	assert.Equal(t, 2, count, "every mode of the tool records its search")
	assert.Equal(t, "release notes", lastQuery)

	history := callSearch(t, h, map[string]interface{}{"mode": "history"})
	assert.True(t, strings.HasPrefix(history, "## 🕘 Arama Geçmişi (2)\n\n"), history)
	assert.Regexp(t, `(?m)^1\. 'release notes' — \d+ sonuç, \d+ ms, \d{4}-\d{2}-\d{2} \d{2}:\d{2}$`, history)
	assert.Regexp(t, `(?m)^2\. 'login' — \d+ sonuç, \d+ ms, \d{4}-\d{2}-\d{2} \d{2}:\d{2}, filtreler: \{"durum":"beklemede"\}$`, history)

	limited := callSearch(t, h, map[string]interface{}{"mode": "history", "limit": 1})
	assert.True(t, strings.HasPrefix(limited, "## 🕘 Arama Geçmişi (1)\n\n1. 'release notes'"), limited)
	assert.NotContains(t, limited, "2.")
	assert.True(t, strings.HasPrefix(callSearch(t, h, map[string]interface{}{"mode": "history", "limit": -1}), "## 🕘 Arama Geçmişi (2)"), "a limit that is not positive is the default")
}

// TestSearchHistoryToolIsScopedToTheWorkspace pins that the history of the tool
// is the one of the workspace of its manager
func TestSearchHistoryToolIsScopedToTheWorkspace(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })

	one := YeniHandlers(gorev.YeniIsYoneticiWithWorkspaceID(env.DataManager, "ws-1"))
	two := YeniHandlers(gorev.YeniIsYoneticiWithWorkspaceID(env.DataManager, "ws-2"))
	t.Cleanup(func() { _ = one.Close(); _ = two.Close() })

	callSearch(t, one, map[string]interface{}{"mode": "nlp", "query": "bir"})
	callSearch(t, two, map[string]interface{}{"mode": "nlp", "query": "iki"})

	oneHistory := callSearch(t, one, map[string]interface{}{"mode": "history"})
	assert.True(t, strings.HasPrefix(oneHistory, "## 🕘 Arama Geçmişi (1)\n\n1. 'bir'"), oneHistory)
	twoHistory := callSearch(t, two, map[string]interface{}{"mode": "history"})
	assert.True(t, strings.HasPrefix(twoHistory, "## 🕘 Arama Geçmişi (1)\n\n1. 'iki'"), twoHistory)

	count, _ := searchHistoryRows(t, env, "ws-1")
	assert.Equal(t, 1, count)
	count, _ = searchHistoryRows(t, env, "default")
	assert.Zero(t, count, "nothing of a workspace went under default")
}

// TestSearchHistoryToolAnswersInTheProcessLanguage pins that the history answers
// in the language of the process, and the schema names the limit
func TestSearchHistoryToolAnswersInTheProcessLanguage(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	h := env.Handlers
	registry := NewToolRegistry(h)

	t.Setenv(i18n.LanguageEnv, "en")
	assert.Equal(t, "No searches have been made yet.", callSearch(t, h, map[string]interface{}{"mode": "history"}))
	callSearch(t, h, map[string]interface{}{"mode": "advanced", "query": "login", "filters": map[string]interface{}{"etiket": "acil"}})
	assert.Regexp(t, `(?m)^## 🕘 Search History \(1\)\n\n1\. 'login' — \d+ results, \d+ ms, .*, filters: \{"etiket":"acil"\}$`, callSearch(t, h, map[string]interface{}{"mode": "history"}))

	s := server.NewMCPServer("test", "1.0.0")
	registry.RegisterAllTools(s)
	tool := registeredTools(t, s)["gorev_search"]
	assert.Equal(t, "number of searches to show in history mode (default: 20, max: 100)", property(t, tool, "limit"))

	t.Setenv(i18n.LanguageEnv, "tr")
	s = server.NewMCPServer("test", "1.0.0")
	registry.RegisterAllTools(s)
	tool = registeredTools(t, s)["gorev_search"]
	assert.Equal(t, "history modunda gösterilecek arama sayısı (varsayılan: 20, maksimum: 100)", property(t, tool, "limit"))
}
