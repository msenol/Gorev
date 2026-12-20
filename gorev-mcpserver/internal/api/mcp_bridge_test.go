package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMCPBridgeListsTheRegisteredTools pins that tools/list through the bridge
// answers the tools the registry registers, with their descriptions and schemas
func TestMCPBridgeListsTheRegisteredTools(t *testing.T) {
	server, _ := newInMemoryTestServer(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/tools/list", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Workspace-Id", "ws-1")
	resp, err := server.app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Tools json.RawMessage `json:"tools"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

	listed, err := json.Marshal(mcp.ListTools())
	require.NoError(t, err)
	require.NotEmpty(t, listed)
	assert.JSONEq(t, string(listed), string(body.Tools))
}

// TestLanguageEndpointChangesTheLanguageOfTheServer pins that POST /api/v1/language
// does what its name says: the language of the process changes, GET answers it, and
// a message of the data layer follows it
func TestLanguageEndpointChangesTheLanguageOfTheServer(t *testing.T) {
	server, _ := newInMemoryTestServer(t)
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	_ = i18n.SetLanguage("tr")

	post := func(language string) *http.Response {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/language", strings.NewReader(`{"language":"`+language+`"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := server.app.Test(req, -1)
		require.NoError(t, err)
		return resp
	}
	get := func() string {
		resp, err := server.app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/language", nil), -1)
		require.NoError(t, err)
		var body struct {
			Language string `json:"language"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		return body.Language
	}

	require.Equal(t, http.StatusOK, post("en").StatusCode)
	assert.Equal(t, "en", get())
	assert.Equal(t, "en", i18n.GetCurrentLanguage())
	// A message of the data layer follows: a lookup that fails says so in English
	resp, err := server.app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/tasks/olmayan-gorev", nil), -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	resp = post("fr")
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, "a language the bundles lack is refused")
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Contains(t, string(body), "Language must be one of 'tr', 'en'")
	assert.Equal(t, "en", get(), "and changes nothing")
	require.Equal(t, http.StatusOK, post("tr").StatusCode)
	assert.Equal(t, "tr", get())
}

// TestMCPBridgeDispatchesTheRegisteredTools pins that the bridge dispatches every
// tool the registry registers, and answers 404 for a tool the registry does not
// register, such as the names it dropped for the unified tools
func TestMCPBridgeDispatchesTheRegisteredTools(t *testing.T) {
	server, _ := newInMemoryTestServer(t)
	call := func(name string) (int, string) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/"+name, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Workspace-Id", "ws-1")
		resp, err := server.app.Test(req, -1)
		require.NoError(t, err)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		return resp.StatusCode, string(body)
	}

	tools := mcp.ListTools()
	require.NotEmpty(t, tools)
	for _, tool := range tools {
		status, body := call(tool.Name)
		assert.NotEqual(t, http.StatusNotFound, status, "%s: %s", tool.Name, body)
	}

	for _, name := range []string{"gorev_file_watch", "gorev_intelligent_create", "proje_aktif_yap"} {
		status, body := call(name)
		require.Equal(t, http.StatusNotFound, status, "%s: %s", name, body)

		// The tool is named once, in the language of the process
		var answer struct {
			Error string `json:"error"`
		}
		require.NoError(t, json.Unmarshal([]byte(body), &answer))
		assert.Equal(t, i18n.T("error.unknownTool", map[string]interface{}{"Tool": name}), answer.Error)
	}
}
