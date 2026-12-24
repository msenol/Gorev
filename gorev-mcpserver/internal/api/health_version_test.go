package api

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestHealthNamesTheVersionOfTheBuild pins that the health check names the version
// of the build the server was told of, and "dev" when it was told none. It answered
// v0.16.1 whatever the build was
func TestHealthNamesTheVersionOfTheBuild(t *testing.T) {
	server := setupBasicTestServer(t)

	health := func() map[string]interface{} {
		response, err := server.app.Test(httptest.NewRequest("GET", "/api/health", nil))
		require.NoError(t, err)
		require.Equal(t, 200, response.StatusCode)
		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		var result map[string]interface{}
		require.NoError(t, json.Unmarshal(body, &result))
		return result
	}

	assert.Equal(t, "dev", health()["version"], "a server that was told no version")
	server.SetVersion("v0.18.0")
	assert.Equal(t, "v0.18.0", health()["version"])
}

// TestHealthNamesTheProcessOfTheServer pins that both health checks name the process
// of the server, which is how a client makes sure that the daemon it reached is the
// one its lock file names, before it signals it
func TestHealthNamesTheProcessOfTheServer(t *testing.T) {
	server := setupBasicTestServer(t)

	for _, path := range []string{"/api/health", "/api/v1/health"} {
		response, err := server.app.Test(httptest.NewRequest("GET", path, nil))
		require.NoError(t, err)
		require.Equal(t, 200, response.StatusCode)

		var health struct {
			PID int `json:"pid"`
		}
		require.NoError(t, json.NewDecoder(response.Body).Decode(&health))
		assert.Equal(t, os.Getpid(), health.PID, path)
	}
}
