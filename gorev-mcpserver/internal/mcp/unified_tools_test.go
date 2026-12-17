package mcp

import (
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUnifiedToolsNameTheirActionsInTheProcessLanguage pins that every unified tool
// names its parameter and its valid values when the parameter is missing or names
// none of them, in the language of the process
func TestUnifiedToolsNameTheirActionsInTheProcessLanguage(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	h := env.Handlers

	call := func(tool func(map[string]interface{}) (*mcp.CallToolResult, error), params map[string]interface{}) string {
		result, err := tool(params)
		require.NoError(t, err)
		require.True(t, result.IsError, "the answer is an error")
		return getResultText(result)
	}

	tools := map[string]struct {
		tool   func(map[string]interface{}) (*mcp.CallToolResult, error)
		param  string
		values []string
	}{
		"aktif_proje":          {h.AktifProje, "action", constants.ValidActiveProjectActions},
		"gorev_bulk":           {h.GorevBulk, "operation", constants.ValidBulkOperationActions},
		"gorev_hierarchy":      {h.GorevHierarchy, "action", constants.ValidHierarchyActions},
		"gorev_filter_profile": {h.GorevFilterProfile, "action", constants.ValidFilterProfileActions},
		"gorev_file_watch":     {h.GorevFileWatch, "action", constants.ValidFileWatchActions},
		"gorev_ide":            {h.IDEManage, "action", constants.ValidIDEActions},
		"gorev_context":        {h.GorevContext, "action", constants.ValidContextActions},
		"gorev_search":         {h.GorevSearch, "mode", constants.ValidSearchModes},
		"gorev_ai":             {h.GorevAI, "action", constants.ValidAIActions},
	}

	for name, tool := range tools {
		t.Run(name, func(t *testing.T) {
			values := strings.Join(tool.values, ", ")
			unknown := map[string]interface{}{tool.param: "nope"}

			require.NoError(t, i18n.SetLanguage("tr"))
			assert.Equal(t, tool.param+" parametresi gerekli. Geçerli değerler: "+values, call(tool.tool, map[string]interface{}{}))
			assert.Equal(t, tool.param+" için geçersiz değer: 'nope'. Geçerli değerler: "+values, call(tool.tool, unknown))

			require.NoError(t, i18n.SetLanguage("en"))
			assert.Equal(t, tool.param+" parameter is required. Valid values: "+values, call(tool.tool, map[string]interface{}{}))
			assert.Equal(t, "invalid value for field '"+tool.param+"': 'nope'. Valid values: "+values, call(tool.tool, unknown))
		})
	}
}

// TestRegistryDescribesEveryParameterThroughTheTranslation pins that no parameter of
// any tool carries a literal description: every one is described, in the language of
// the process, and the two languages describe them differently
func TestRegistryDescribesEveryParameterThroughTheTranslation(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	registry := NewToolRegistry(env.Handlers)

	described := func(lang string) map[string]mcp.Tool {
		require.NoError(t, i18n.SetLanguage(lang))
		s := server.NewMCPServer("test", "1.0.0")
		registry.RegisterAllTools(s)
		return registeredTools(t, s)
	}

	turkish, english := described("tr"), described("en")
	require.Len(t, turkish, 27)
	same := 0
	for name, tool := range turkish {
		for param, raw := range tool.InputSchema.Properties {
			schema, ok := raw.(map[string]interface{})
			require.True(t, ok, "%s.%s", name, param)
			inTurkish, _ := schema["description"].(string)
			englishSchema := english[name].InputSchema.Properties[param].(map[string]interface{})
			inEnglish, _ := englishSchema["description"].(string)
			assert.NotEmpty(t, inTurkish, "%s.%s is described in Turkish", name, param)
			assert.NotEmpty(t, inEnglish, "%s.%s is described in English", name, param)
			if inTurkish == inEnglish {
				same++
			}
		}
	}
	// The descriptions that read the same in both languages are the ones of a
	// name that is the same in both; everything else is translated
	assert.Less(t, same, 10, "descriptions that are not translated: %d", same)
}
