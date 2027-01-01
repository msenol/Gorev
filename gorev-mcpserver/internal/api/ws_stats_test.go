package api

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The timestamp of /ws/stats is the time the answer is given, not the time
// the process started: a monitor reading it takes it for the age of the data
func TestTheTimestampOfTheWebSocketStatsIsNow(t *testing.T) {
	once := serverStartTime
	serverStartTime = time.Now().Add(-time.Hour)
	t.Cleanup(func() { serverStartTime = once })

	server := NewAPIServer("8080", nil)
	req := httptest.NewRequest("GET", "/api/v1/ws/stats", nil)
	resp, err := server.app.Test(req, -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	var stats struct {
		TotalClients int   `json:"total_clients"`
		Timestamp    int64 `json:"timestamp"`
	}
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &stats))

	now := time.Now().Unix()
	assert.GreaterOrEqual(t, stats.Timestamp, now-5)
	assert.LessOrEqual(t, stats.Timestamp, now+5)
}
