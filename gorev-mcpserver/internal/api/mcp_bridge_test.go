package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	mcpgo "github.com/mark3labs/mcp-go/mcp"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	testinghelpers "github.com/msenol/gorev/internal/testing"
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

// TestTheBridgeNamesTheVersionOfTheBuildInInitialize pins that the answer of the
// bridge to initialize names the version of the build the server was told of, and
// "dev" when it was told none, as the health check does. It answered v0.16.1 whatever
// the build was, and named a protocol version of its own
func TestTheBridgeNamesTheVersionOfTheBuildInInitialize(t *testing.T) {
	server, _ := newInMemoryTestServer(t)
	initialize := func() map[string]interface{} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/initialize", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Workspace-Id", "ws-1")
		resp, err := server.app.Test(req, -1)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var result map[string]interface{}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
		return result
	}
	serverInfo := func() map[string]interface{} {
		info, _ := initialize()["serverInfo"].(map[string]interface{})
		return info
	}

	assert.Equal(t, "gorev", serverInfo()["name"])
	assert.Equal(t, "dev", serverInfo()["version"], "a server that was told no version")
	assert.Equal(t, mcpgo.LATEST_PROTOCOL_VERSION, initialize()["protocolVersion"], "the protocol version of the library of the server")

	server.SetVersion("v0.18.1")
	assert.Equal(t, "v0.18.1", serverInfo()["version"])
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

// pendingTask stores a task which waits, in a project of its own
func pendingTask(t *testing.T, isYonetici *gorev.IsYonetici) *gorev.Gorev {
	t.Helper()
	ctx := context.Background()
	project, err := isYonetici.ProjeOlustur(ctx, "Watches", "The tasks of the tests of the watches")
	require.NoError(t, err)
	task, err := testinghelpers.StoreTask(ctx, isYonetici, "A task whose path is watched",
		"Its path is added to the watches and removed from them", constants.PriorityMedium, project.ID, "", nil)
	require.NoError(t, err)
	return task
}

// TestAWatchRemovedThroughTheBridgeStopsWatching pins that a path removed from
// the watches of a task is watched no more, when both requests go through the
// bridge. The bridge built new handlers, with a file watcher, for every request,
// and closed none: the watcher of the request which added the path went on
// watching after the request which removed it, and a change of the file started
// the task
func TestAWatchRemovedThroughTheBridgeStopsWatching(t *testing.T) {
	tests := []struct {
		name string
		// prepare gives the ID a request names and the manager of the workspace it names
		prepare func(t *testing.T, server *APIServer) (string, *gorev.IsYonetici)
	}{
		{"the workspace of the server itself", func(_ *testing.T, server *APIServer) (string, *gorev.IsYonetici) {
			return "ws-1", server.isYonetici
		}},
		{"a registered workspace", func(t *testing.T, server *APIServer) (string, *gorev.IsYonetici) {
			workspace, err := server.workspaceManager.RegisterWorkspace(context.Background(), t.TempDir(), "project")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, server.workspaceManager.CloseAll()) })
			return workspace.ID, workspace.IsYonetici
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server, _ := newInMemoryTestServer(t)
			workspaceID, isYonetici := test.prepare(t, server)
			task := pendingTask(t, isYonetici)
			file := filepath.Join(t.TempDir(), "notes.md")
			require.NoError(t, os.WriteFile(file, []byte("one\n"), 0644))

			call := func(tool string) {
				body := fmt.Sprintf(`{"task_id":%q,"file_path":%q}`, task.ID, file)
				req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/"+tool, strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-Workspace-Id", workspaceID)
				resp, err := server.app.Test(req, -1)
				require.NoError(t, err)
				answer, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, resp.StatusCode, "%s: %s", tool, answer)
				assert.Contains(t, string(answer), file, "%s names the path it dealt with", tool)
			}
			call("gorev_file_watch_add")
			call("gorev_file_watch_remove")

			// A change of the file is acted on half a second after the last one: a
			// watcher which is still there has acted by now
			require.NoError(t, os.WriteFile(file, []byte("one\ntwo\n"), 0644))
			time.Sleep(1500 * time.Millisecond)

			after, err := isYonetici.GorevGetir(context.Background(), task.ID)
			require.NoError(t, err)
			assert.Equal(t, constants.TaskStatusPending, after.Status, "a path which is not watched any more started the task")
		})
	}
}

// watchersRunning gives how many file watchers of the process run their loop
func watchersRunning() int {
	stacks := make([]byte, 1<<20)
	for {
		size := runtime.Stack(stacks, true)
		if size < len(stacks) {
			return strings.Count(string(stacks[:size]), "gorev.(*FileWatcher).processEvents")
		}
		stacks = make([]byte, 2*len(stacks))
	}
}

// waitForWatchers waits until n file watchers of the process run their loop, and
// fails the test when another number does by then
func waitForWatchers(t *testing.T, n int) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		if watchersRunning() == n {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	require.Equal(t, n, watchersRunning(), "file watchers running")
}

// watchAFile makes the task watch a file through the bridge, for the workspace a
// request names. The file watcher of a workspace is made for the first path it
// watches: one which watches no file runs none
func watchAFile(t *testing.T, server *APIServer, workspaceID string, task *gorev.Gorev, file string) {
	t.Helper()
	body := fmt.Sprintf(`{"task_id":%q,"file_path":%q}`, task.ID, file)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/gorev_file_watch_add", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Workspace-Id", workspaceID)
	resp, err := server.app.Test(req, -1)
	require.NoError(t, err)
	answer, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, "gorev_file_watch_add: %s", answer)
}

// TestAWorkspaceClosesItsHandlersWithIt pins the life of the handlers of a
// workspace: each workspace has its own, with its file watcher, which runs from the
// first path it watches and stops when it is unregistered and when the manager
// closes every workspace
func TestAWorkspaceClosesItsHandlersWithIt(t *testing.T) {
	server, _ := newInMemoryTestServer(t)
	manager := server.workspaceManager
	t.Cleanup(func() { require.NoError(t, manager.CloseAll()) })
	before := watchersRunning()

	first, err := manager.RegisterWorkspace(context.Background(), t.TempDir(), "first")
	require.NoError(t, err)
	second, err := manager.RegisterWorkspace(context.Background(), t.TempDir(), "second")
	require.NoError(t, err)
	require.NotSame(t, first.Handlers, second.Handlers, "a workspace has handlers of its own")
	require.Equal(t, before, watchersRunning(), "a workspace which watches no file runs no file watcher")

	for _, workspace := range []*WorkspaceContext{first, second} {
		watchAFile(t, server, workspace.ID, pendingTask(t, workspace.IsYonetici), filepath.Join(t.TempDir(), "notes.md"))
	}
	waitForWatchers(t, before+2)

	require.NoError(t, manager.UnregisterWorkspace(context.Background(), first.ID))
	waitForWatchers(t, before+1)

	require.NoError(t, manager.CloseAll())
	waitForWatchers(t, before)
}

// TestTheServerClosesItsOwnHandlersWithIt pins that the server makes one set of
// handlers for the requests of its bridge which name no registered workspace, and
// closes it with the server. Shutting down twice is no error
func TestTheServerClosesItsOwnHandlersWithIt(t *testing.T) {
	server, _ := newInMemoryTestServer(t)
	before := watchersRunning()

	require.Same(t, server.globalMCPHandlers(), server.globalMCPHandlers())
	watchAFile(t, server, "ws-1", pendingTask(t, server.isYonetici), filepath.Join(t.TempDir(), "notes.md"))
	waitForWatchers(t, before+1)

	require.NoError(t, server.Shutdown(context.Background()))
	waitForWatchers(t, before)
	require.NoError(t, server.Shutdown(context.Background()))
}

// TestTheServerClosesTheWorkspacesWithIt pins that the server closes every workspace
// it holds with it: the handlers of their tools and their databases. A server which
// was shut down left the file watchers of its registered workspaces running
func TestTheServerClosesTheWorkspacesWithIt(t *testing.T) {
	server, _ := newInMemoryTestServer(t)
	before := watchersRunning()

	workspace, err := server.workspaceManager.RegisterWorkspace(context.Background(), t.TempDir(), "project")
	require.NoError(t, err)
	watchAFile(t, server, workspace.ID, pendingTask(t, workspace.IsYonetici), filepath.Join(t.TempDir(), "notes.md"))
	waitForWatchers(t, before+1)

	require.NoError(t, server.Shutdown(context.Background()))
	waitForWatchers(t, before)
	assert.Empty(t, server.workspaceManager.ListWorkspaces(), "every workspace was closed")
}

// TestTheBridgeServesConcurrentRequestsForAWorkspace pins that the handlers of a
// workspace, which every request for it shares, serve requests which come at the
// same time. Under the race detector, it says whether they are safe to share
func TestTheBridgeServesConcurrentRequestsForAWorkspace(t *testing.T) {
	server, _ := newInMemoryTestServer(t)
	workspace, err := server.workspaceManager.RegisterWorkspace(context.Background(), t.TempDir(), "project")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, server.workspaceManager.CloseAll()) })
	task := pendingTask(t, workspace.IsYonetici)

	tools := []struct{ name, body string }{
		{"gorev_listele", `{}`},
		{"ozet_goster", `{}`},
		{"gorev_file_watch_list", fmt.Sprintf(`{"task_id":%q}`, task.ID)},
		{"gorev_context", `{"action":"recent"}`},
		{"template_listele", `{}`},
	}
	const callers, rounds = 8, 5
	var done sync.WaitGroup
	for i := 0; i < callers; i++ {
		done.Add(1)
		go func() {
			defer done.Done()
			for round := 0; round < rounds; round++ {
				for _, tool := range tools {
					req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp/"+tool.name, strings.NewReader(tool.body))
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set("X-Workspace-Id", workspace.ID)
					resp, err := server.app.Test(req, -1)
					if !assert.NoError(t, err) || !assert.Equal(t, http.StatusOK, resp.StatusCode, tool.name) {
						return
					}
					_, _ = io.Copy(io.Discard, resp.Body)
					_ = resp.Body.Close()
				}
			}
		}()
	}
	done.Wait()
}
