package main

import (
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	mcpgo "github.com/mark3labs/mcp-go/mcp"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tryCommand runs the command with the arguments and gives what it printed and its
// error, where runCommand wants a command which succeeds
func tryCommand(t *testing.T, cmd *cobra.Command, args ...string) (string, error) {
	t.Helper()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)
	var err error
	printed := captureStdout(t, func() { err = cmd.Execute() })
	return printed, err
}

// toolOf gives the tool the registry registers under the name
func toolOf(t *testing.T, name string) *mcpgo.Tool {
	t.Helper()
	tool, err := toolNamed(name)
	require.NoError(t, err)
	return tool
}

// TestACallNamesTheArgumentWhichIsNotANameAndAValue pins that an argument of
// `gorev mcp call` which is not of the form name=value is refused by name, before
// anything is opened. It was ignored in silence, and the tool ran without it
func TestACallNamesTheArgumentWhichIsNotANameAndAValue(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(lang))

			printed, err := tryCommand(t, createMCPCallCommand(), "ozet_goster", "status")
			assert.Empty(t, printed)
			assert.EqualError(t, err, i18n.T("error.argumentNotNameValue", map[string]interface{}{"Argument": "status"}))
		})
	}
}

// TestACallNamesAToolTheServerDoesNotRegister pins that a tool which is not
// registered is refused before anything is opened. The command opened, and so
// created, the database first, and answered the unknown tool after that
func TestACallNamesAToolTheServerDoesNotRegister(t *testing.T) {
	englishProcess(t)
	dbPath := filepath.Join(t.TempDir(), "gorev.db")
	t.Setenv("GOREV_DB_PATH", dbPath)

	printed, err := tryCommand(t, createMCPCallCommand(), "gorev_olustur")
	assert.EqualError(t, err, i18n.T("error.unknownTool", map[string]interface{}{"Tool": "gorev_olustur"}))
	assert.Empty(t, printed)
	assert.NoFileExists(t, dbPath, "nothing is opened for a tool which is not there")
}

// TestACallTakesTheTypeOfAValueFromTheSchemaOfTheTool pins that a value given as
// name=value takes the type which the schema of the tool declares for its name.
// Every value was guessed: a text which looks like a number, as a query for `404`,
// reached the tool as a number, and a parameter which is a number, a boolean or an
// array took any text
func TestACallTakesTheTypeOfAValueFromTheSchemaOfTheTool(t *testing.T) {
	englishProcess(t)
	workspaceWithTemplates(t)

	t.Run("a query which looks like a number is a text", func(t *testing.T) {
		printed, err := tryCommand(t, createMCPCallCommand(), "gorev_search", "mode=nlp", "query=404")
		require.NoError(t, err)
		assert.Contains(t, printed, "404", "the answer names the query")
	})

	for _, test := range []struct{ name, tool, argument, message string }{
		{"a number which is not one", "gorev_search", "limit=abc",
			i18n.T("error.valueNotNumber", map[string]interface{}{"Name": "limit", "Value": "abc"})},
		{"a boolean which is not one", "gorev_search", "use_fuzzy_search=surely",
			i18n.T("error.valueNotBoolean", map[string]interface{}{"Name": "use_fuzzy_search", "Value": "surely"})},
		{"an array which is not JSON", "gorev_bulk", "ids=nothing",
			i18n.T("error.valueNotArray", map[string]interface{}{"Name": "ids"})},
	} {
		t.Run(test.name, func(t *testing.T) {
			printed, err := tryCommand(t, createMCPCallCommand(), test.tool, test.argument)
			assert.Empty(t, printed)
			require.Error(t, err)
			assert.True(t, strings.HasPrefix(err.Error(), test.message), "%q does not start with %q", err.Error(), test.message)
		})
	}

	t.Run("a number and a boolean which are ones", func(t *testing.T) {
		_, err := tryCommand(t, createMCPCallCommand(), "gorev_search", "mode=history", "limit=5", "use_fuzzy_search=true")
		require.NoError(t, err)
	})
}

// TestArgumentsOfTakeTheTypeOfEachValueFromTheSchema pins what a call hands its
// tool for each argument, with the schemas the registry declares. The tests which
// stood here ran a copy of the parsing, or json.Unmarshal of the standard library,
// and never the command
func TestArgumentsOfTakeTheTypeOfEachValueFromTheSchema(t *testing.T) {
	englishProcess(t)

	const search, bulk, create = "gorev_search", "gorev_bulk", "templateden_gorev_olustur"
	object := map[string]interface{}{"title": "Test", "description": "a = b"}

	for _, test := range []struct {
		name     string
		tool     string
		args     []string
		expected map[string]interface{}
		refused  string // the start of the message, when the arguments are refused
	}{
		{"a text keeps its signs", search, []string{"query=a=b", "mode=nlp"},
			map[string]interface{}{"query": "a=b", "mode": "nlp"}, ""},
		{"an empty text", search, []string{"query="},
			map[string]interface{}{"query": ""}, ""},
		{"a text which looks like a number, a boolean or null", search, []string{"query=404", "mode=true", "sort_by=null"},
			map[string]interface{}{"query": "404", "mode": "true", "sort_by": "null"}, ""},
		{"a number", search, []string{"limit=5", "fuzzy_threshold=0.5"},
			map[string]interface{}{"limit": float64(5), "fuzzy_threshold": 0.5}, ""},
		{"a boolean", search, []string{"use_fuzzy_search=false"},
			map[string]interface{}{"use_fuzzy_search": false}, ""},
		{"an object", search, []string{`filters={"durum":"beklemede"}`},
			map[string]interface{}{"filters": map[string]interface{}{"durum": "beklemede"}}, ""},
		{"an array", bulk, []string{`ids=["a", "b"]`},
			map[string]interface{}{"ids": []interface{}{"a", "b"}}, ""},
		{"the values of a template", create, []string{`values={"title":"Test","description":"a = b"}`},
			map[string]interface{}{"values": object}, ""},
		{"one JSON object holds every parameter", search, []string{`{"query":"404","limit":20}`},
			map[string]interface{}{"query": "404", "limit": float64(20)}, ""},
		{"an alias takes a text, a boolean or JSON", "proje_olustur", []string{"isim=404", "tanim=true", `extra={"a":1}`},
			map[string]interface{}{"isim": "404", "tanim": true, "extra": map[string]interface{}{"a": float64(1)}}, ""},
		{"degerler, the alias of values", create, []string{`degerler={"title":"Test","description":"a = b"}`},
			map[string]interface{}{"degerler": object}, ""},

		{"an object which is not JSON", create, []string{`values={baslik:"Test"}`}, nil,
			i18n.T("error.valueNotObject", map[string]interface{}{"Name": "values"})},
		{"null is not an object", create, []string{"values=null"}, nil,
			i18n.T("error.valueNotObject", map[string]interface{}{"Name": "values"})},
		{"an array which is not JSON", bulk, []string{"ids=nothing"}, nil,
			i18n.T("error.valueNotArray", map[string]interface{}{"Name": "ids"})},
		{"JSON of another kind", bulk, []string{`ids={"a":1}`}, nil,
			i18n.T("error.valueNotArray", map[string]interface{}{"Name": "ids"})},
		{"a number which is not one", search, []string{"limit=abc"}, nil,
			i18n.T("error.valueNotNumber", map[string]interface{}{"Name": "limit", "Value": "abc"})},
		{"a number JSON does not write", search, []string{"limit=null"}, nil,
			i18n.T("error.valueNotNumber", map[string]interface{}{"Name": "limit", "Value": "null"})},
		{"a boolean in another case", search, []string{"use_fuzzy_search=True"}, nil,
			i18n.T("error.valueNotBoolean", map[string]interface{}{"Name": "use_fuzzy_search", "Value": "True"})},
		{"an argument without a name and a value", search, []string{"status"}, nil,
			i18n.T("error.argumentNotNameValue", map[string]interface{}{"Argument": "status"})},
		{"an argument with an empty name", search, []string{"=value"}, nil,
			i18n.T("error.argumentNotNameValue", map[string]interface{}{"Argument": "=value"})},
	} {
		t.Run(test.name, func(t *testing.T) {
			params, err := argumentsOf(toolOf(t, test.tool), test.args)
			if test.refused == "" {
				require.NoError(t, err)
				assert.Equal(t, test.expected, params)
				return
			}
			assert.Nil(t, params)
			require.Error(t, err)
			assert.True(t, strings.HasPrefix(err.Error(), test.refused), "%q does not start with %q", err.Error(), test.refused)
		})
	}

	t.Run("a text which is not JSON names where it breaks", func(t *testing.T) {
		_, err := argumentsOf(toolOf(t, bulk), []string{`ids=["a", ]`})
		require.Error(t, err)
		var syntax *json.SyntaxError
		assert.True(t, errors.As(err, &syntax), "the cause stays reachable: %v", err)
	})
}
