package api

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRequestLanguageReachesTheDataLayer pins that the Accept-Language header of a
// request decides the language of the messages the data layer and the business
// layer build, and that a request without the header is answered in Turkish.
func TestRequestLanguageReachesTheDataLayer(t *testing.T) {
	server, vy := setupContractTestServer(t)
	projeID := kaydetProje(t, vy, "Proje A")
	parentID := kaydetGorev(t, vy, projeID, "parent", "", constants.TaskStatusPending, constants.PriorityMedium)
	child := &gorev.Gorev{
		ID:        "task-child",
		Title:     "child",
		Status:    constants.TaskStatusPending,
		Priority:  constants.PriorityMedium,
		ProjeID:   projeID,
		ParentID:  parentID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	require.NoError(t, vy.GorevKaydet(context.Background(), child))
	missingFile := filepath.Join(t.TempDir(), "yok.json")

	cases := []struct {
		name    string
		method  string
		path    string
		body    interface{}
		status  int
		turkish string
		english string
	}{
		{
			name:    "an export in a format that is not supported",
			method:  "POST",
			path:    "/api/v1/export",
			body:    map[string]interface{}{"output_path": filepath.Join(t.TempDir(), "out.xml"), "format": "xml"},
			status:  400,
			turkish: "Geçersiz format: xml",
			english: "Invalid format: xml",
		},
		{
			name:    "an import of a file that does not exist",
			method:  "POST",
			path:    "/api/v1/import",
			body:    map[string]interface{}{"file_path": missingFile},
			status:  400,
			turkish: "Dosya bulunamadı: " + missingFile,
			english: "File not found: " + missingFile,
		},
		{
			name:   "a parent moved under its own subtask",
			method: "PUT",
			path:   "/api/v1/tasks/" + parentID + "/parent",
			body:   map[string]interface{}{"new_parent_id": child.ID},
			// The move is refused as the mistake of the client, not as a failure of the server
			status:  400,
			turkish: "failed to change parent for task " + parentID + ": dairesel bağımlılık tespit edildi",
			english: "failed to change parent for task " + parentID + ": circular dependency detected",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, reply := callAPIInLanguage(t, server, "en", tc.method, tc.path, tc.body)
			assert.Equal(t, tc.status, status)
			assert.Equal(t, tc.english, reply.Message, "with Accept-Language: en")

			status, reply = callAPI(t, server, tc.method, tc.path, tc.body)
			assert.Equal(t, tc.status, status)
			assert.Equal(t, tc.turkish, reply.Message, "without Accept-Language")
		})
	}
}
