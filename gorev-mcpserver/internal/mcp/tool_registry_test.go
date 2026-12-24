package mcp

import (
	"regexp"
	"slices"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/constants"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestToolSchemasDeclareWhatTheHandlersRead pins the schema of the tools whose
// schema and handler did not agree: the parameters they declare, the values of their
// enums, and which of them they require
func TestToolSchemasDeclareWhatTheHandlersRead(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })

	s := server.NewMCPServer("test", "1.0.0")
	NewToolRegistry(env.Handlers).RegisterAllTools(s)
	tools := registeredTools(t, s)

	t.Run("gorev_listele offers the four statuses and its own sort orders and quick filters", func(t *testing.T) {
		tool := tools["gorev_listele"]
		assert.Equal(t, constants.GetValidTaskStatuses(), enumOfProperty(t, tool, "status"))
		assert.Equal(t, constants.TaskListSortOrders(), enumOfProperty(t, tool, "sort"))
		assert.Equal(t, constants.TaskListFilters(), enumOfProperty(t, tool, "filter"))
	})

	t.Run("gorev_hierarchy declares the fields of the subtask", func(t *testing.T) {
		tool := tools["gorev_hierarchy"]
		assert.Equal(t, "string", propertySchema(t, tool, "priority")["type"])
		assert.Equal(t, constants.GetValidPriorities(), enumOfProperty(t, tool, "priority"))
		assert.Equal(t, "string", propertySchema(t, tool, "due_date")["type"])
		assert.Equal(t, "string", propertySchema(t, tool, "tags")["type"])
		assert.Equal(t, []string{"action"}, tool.InputSchema.Required)
	})

	t.Run("gorev_search declares the options of the advanced mode", func(t *testing.T) {
		tool := tools["gorev_search"]
		assert.Equal(t, "number", propertySchema(t, tool, "max_results")["type"])
		assert.Equal(t, constants.ValidSearchSortBy, enumOfProperty(t, tool, "sort_by"))
		assert.Equal(t, constants.ValidSearchSortDirections, enumOfProperty(t, tool, "sort_direction"))
		assert.Equal(t, "boolean", propertySchema(t, tool, "use_fuzzy_search")["type"])
		assert.Equal(t, "number", propertySchema(t, tool, "fuzzy_threshold")["type"])
		assert.Equal(t, []string{"mode"}, tool.InputSchema.Required)
	})

	t.Run("gorev_duzenle declares the project", func(t *testing.T) {
		assert.Equal(t, "string", propertySchema(t, tools["gorev_duzenle"], "project_id")["type"])
	})

	t.Run("gorev_suggestions declares the limit and the types", func(t *testing.T) {
		tool := tools["gorev_suggestions"]
		assert.Equal(t, "number", propertySchema(t, tool, "limit")["type"])
		types := propertySchema(t, tool, "types")
		assert.Equal(t, "array", types["type"])
		items, ok := types["items"].(map[string]interface{})
		require.True(t, ok, "%v", types["items"])
		assert.Equal(t, constants.ValidSuggestionTypes, items["enum"])
		assert.Empty(t, tool.InputSchema.Required)
	})

	t.Run("gorev_bulk needs data for every operation", func(t *testing.T) {
		assert.Equal(t, []string{"operation", "ids", "data"}, tools["gorev_bulk"].InputSchema.Required)
	})

	t.Run("gorev_file_watch_list takes its task optionally", func(t *testing.T) {
		assert.Empty(t, tools["gorev_file_watch_list"].InputSchema.Required)
	})

	t.Run("gorev_ide declares the extension to remove", func(t *testing.T) {
		assert.Equal(t, "string", propertySchema(t, tools["gorev_ide"], "extension_id")["type"])
	})
}

// TestADescriptionWhichNamesAValueNamesTheWholeEnum pins that the description of a
// tool which names a value of an enumerated parameter names every one of them: the
// description of gorev_guncelle offered three of the four statuses, so a client
// which read it did not know that a task can be cancelled
func TestADescriptionWhichNamesAValueNamesTheWholeEnum(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })

	// The descriptions follow the language of the process: each bundle is read
	testinghelpers.InTheLanguages(t, checkTheDescriptions(env.Handlers))
}

// checkTheDescriptions reads the description of every tool of the registry against the
// enums of its schema: a description which names one value of an enum names every one
func checkTheDescriptions(handlers *Handlers) func(t *testing.T) {
	return func(t *testing.T) {
		s := server.NewMCPServer("test", "1.0.0")
		NewToolRegistry(handlers).RegisterAllTools(s)

		tools := registeredTools(t, s)
		names := make([]string, 0, len(tools))
		for name := range tools {
			names = append(names, name)
		}
		slices.Sort(names)

		for _, name := range names {
			tool := tools[name]
			properties := make([]string, 0, len(tool.InputSchema.Properties))
			for property, schema := range tool.InputSchema.Properties {
				if _, ok := schema.(map[string]interface{})["enum"]; ok {
					properties = append(properties, property)
				}
			}
			slices.Sort(properties)

			for _, property := range properties {
				var named, leftOut []string
				for _, value := range enumOfProperty(t, tool, property) {
					word := regexp.MustCompile(`\b` + regexp.QuoteMeta(value) + `\b`)
					if word.MatchString(tool.Description) {
						named = append(named, value)
					} else {
						leftOut = append(leftOut, value)
					}
				}
				if len(named) > 0 && len(leftOut) > 0 {
					t.Errorf("%s names %v of the values of %s in its description and leaves out %v: %q",
						name, named, property, leftOut, tool.Description)
				}
			}
		}
	}
}

// propertySchema returns the schema of an input property of the tool
func propertySchema(t *testing.T, tool mcp.Tool, name string) map[string]interface{} {
	t.Helper()

	schema, ok := tool.InputSchema.Properties[name].(map[string]interface{})
	require.True(t, ok, "%s has no property %s", tool.Name, name)
	return schema
}

// enumOfProperty returns the values the schema of a property enumerates, else nil
func enumOfProperty(t *testing.T, tool mcp.Tool, name string) []string {
	t.Helper()

	raw, ok := propertySchema(t, tool, name)["enum"]
	if !ok {
		return nil
	}
	enum, ok := raw.([]string)
	require.True(t, ok, "%s: the enum of %s is a %T, not a list of texts", tool.Name, name, raw)
	return enum
}
