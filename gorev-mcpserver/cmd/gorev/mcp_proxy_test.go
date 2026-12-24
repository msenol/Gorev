package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/msenol/gorev/internal/daemon"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFindWorkspaceRoot pins where the proxy takes the workspace from: the nearest
// directory with a .gorev folder, else the home directory
func TestFindWorkspaceRoot(t *testing.T) {
	home := testinghelpers.UseTempHome(t)
	assert.Equal(t, home, findWorkspaceRoot(t.TempDir()), "nothing holds a workspace: the home directory")

	workspace := filepath.Join(t.TempDir(), "workspace")
	require.NoError(t, os.MkdirAll(filepath.Join(workspace, ".gorev"), 0755))
	assert.Equal(t, workspace, findWorkspaceRoot(filepath.Join(workspace, "a", "b")), "the nearest one above")
}

// TestRegisterWorkspaceWithDaemon pins what the proxy asks of the daemon and takes
// from its answer, and how it names each failure, in both languages
func TestRegisterWorkspaceWithDaemon(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	var status int
	var body string
	var request map[string]string
	var requestPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&request)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	workspace := filepath.Join(t.TempDir(), "project")

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(lang))

			t.Run("registered", func(t *testing.T) {
				status, body = http.StatusOK, `{"workspace_id":"ws-1","workspace":{"name":"project","path":"/elsewhere/project"}}`
				workspaceCtx, err := registerWorkspaceWithDaemon(server.URL, workspace, false)
				require.NoError(t, err)

				assert.Equal(t, "/api/v1/workspaces/register", requestPath)
				assert.Equal(t, map[string]string{"path": workspace, "name": "project"}, request)
				assert.Equal(t, &mcp.WorkspaceContext{ID: "ws-1", Name: "project", Path: "/elsewhere/project"}, workspaceCtx)
			})

			t.Run("refused with a status", func(t *testing.T) {
				status, body = http.StatusConflict, `{"error":"exists"}`
				_, err := registerWorkspaceWithDaemon(server.URL, workspace, false)
				assert.EqualError(t, err, i18n.T("error.workspaceRegisterStatus", map[string]interface{}{"Status": http.StatusConflict}))
			})

			t.Run("answer that is no JSON", func(t *testing.T) {
				status, body = http.StatusOK, "not json"
				_, err := registerWorkspaceWithDaemon(server.URL, workspace, false)
				require.Error(t, err)
				assert.True(t, strings.HasPrefix(err.Error(), i18n.T("error.responseParseFailed")+":"), err.Error())
				var syntax *json.SyntaxError
				assert.True(t, errors.As(err, &syntax), "the cause stays reachable: %v", err)
			})
		})
	}

	t.Run("daemon that does not answer", func(t *testing.T) {
		closed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		closed.Close()

		_, err := registerWorkspaceWithDaemon(closed.URL, workspace, false)
		require.Error(t, err)
		assert.True(t, strings.HasPrefix(err.Error(), i18n.T("error.workspaceRegisterFailed")+":"), err.Error())
		assert.True(t, errors.Is(err, syscall.ECONNREFUSED), "the cause stays reachable: %v", err)
	})
}

// TestGetOrStartDaemonUsesTheRunningOne pins that the proxy takes the daemon that
// runs and answers, instead of starting one
func TestGetOrStartDaemonUsesTheRunningOne(t *testing.T) {
	// The lock file of the daemon lives under the home directory: not under the real one
	testinghelpers.UseTempHome(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	port := strings.TrimPrefix(server.URL, "http://127.0.0.1:")
	// The test process stands in for the process of the daemon
	require.NoError(t, daemon.CreateLockFile(os.Getpid(), port, "v0.18.0"))
	t.Cleanup(func() { _ = daemon.RemoveLockFile() })

	daemonURL, err := getOrStartDaemon()
	require.NoError(t, err)
	assert.Equal(t, "http://localhost:"+port, daemonURL)
}

// TestRemoteMode pins how the proxy names the daemon it is told of by the
// environment, and how it says that the daemon does not answer, in both languages
func TestRemoteMode(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	t.Setenv("GOREV_MCP_CONNECTION_MODE", "")

	assert.Equal(t, "auto", getConnectionMode(), "nothing names the mode")
	t.Setenv("GOREV_MCP_CONNECTION_MODE", "remote")
	assert.Equal(t, "remote", getConnectionMode())

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	host := strings.TrimPrefix(server.URL, "http://")
	host, port, found := strings.Cut(host, ":")
	require.True(t, found)
	t.Setenv("GOREV_API_HOST", host)
	t.Setenv("GOREV_API_PORT", port)

	daemonURL, err := handleRemoteMode()
	require.NoError(t, err)
	assert.Equal(t, server.URL, daemonURL)

	// A port nothing listens on
	t.Setenv("GOREV_API_PORT", testinghelpers.FreePort(t))
	inaccessible := "http://" + host + ":" + os.Getenv("GOREV_API_PORT")
	for _, lang := range []string{"en", "tr"} {
		require.NoError(t, i18n.SetLanguage(lang))
		_, err := handleRemoteMode()
		assert.EqualError(t, err, i18n.T("error.remoteDaemonInaccessible", map[string]interface{}{"URL": inaccessible}))
	}
}
