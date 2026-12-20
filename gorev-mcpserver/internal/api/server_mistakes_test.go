package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTheMistakesOfAClientAreAnsweredWith400 pins that what the client of the REST API
// gets wrong is answered with 400 and the message of the server, in place of a failure
// of the server, and that nothing is written. The route that edits a task writes what
// its client sends, so a priority or a status a task cannot have is refused there, as
// a tool of the MCP server refuses it before it calls
func TestTheMistakesOfAClientAreAnsweredWith400(t *testing.T) {
	server, vy := setupTaskIDServer(t)
	ctx := context.Background()
	tek := "/api/v1/tasks/" + testinghelpers.TekBas
	before, err := vy.GorevGetir(ctx, testinghelpers.TekID)
	require.NoError(t, err)

	oncelik := i18n.TWithLang("en", "error.invalidPriority", map[string]interface{}{"Priority": "urgent", "ValidPriorities": "dusuk, orta, yuksek"})
	durum := i18n.TWithLang("en", "error.invalidStatus", map[string]interface{}{"Status": "archived", "ValidStatuses": "beklemede, devam_ediyor, tamamlandi, iptal"})
	tests := []struct {
		name   string
		method string
		path   string
		body   interface{}
		want   string
	}{
		{
			name:   "a priority a task cannot have",
			method: http.MethodPut,
			path:   tek,
			body:   map[string]interface{}{"priority": "urgent"},
			want:   "failed to update task " + testinghelpers.TekBas + ": " + oncelik,
		},
		{
			name:   "a status a task cannot have",
			method: http.MethodPut,
			path:   tek,
			body:   map[string]interface{}{"status": "archived"},
			want:   "failed to update task " + testinghelpers.TekBas + ": " + durum,
		},
		{
			name:   "a subtask with a priority a task cannot have",
			method: http.MethodPost,
			path:   tek + "/subtasks",
			body:   map[string]interface{}{"title": "Alt görev", "priority": "urgent"},
			want:   "failed to create subtask under parent " + testinghelpers.TekBas + ": " + oncelik,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, tt.method, tt.path, tt.body)
			assert.Equal(t, http.StatusBadRequest, status, envelope.Message)
			assert.Equal(t, tt.want, envelope.Message)
		})
	}

	// Nothing was written
	after, err := vy.GorevGetir(ctx, testinghelpers.TekID)
	require.NoError(t, err)
	assert.Equal(t, before.Priority, after.Priority)
	assert.Equal(t, before.Status, after.Status)
	altlar, err := vy.AltGorevleriGetir(ctx, testinghelpers.TekID)
	require.NoError(t, err)
	assert.Empty(t, altlar)
}
