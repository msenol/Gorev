package api

import (
	"encoding/json"
	"io"
	"net/http/httptest"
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
