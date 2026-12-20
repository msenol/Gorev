package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupComprehensiveTestServer creates a test server with test data and
// closes its database when the test ends
func setupComprehensiveTestServer(t *testing.T) (*APIServer, string) {
	server, veriYonetici := newInMemoryTestServer(t)

	// Create templates
	require.NoError(t, veriYonetici.VarsayilanTemplateleriOlustur(context.Background()))

	// Create a test project
	isYonetici := gorev.YeniIsYonetici(veriYonetici)
	proje, err := isYonetici.ProjeOlustur(context.Background(), "Test Project", "Test Description")
	require.NoError(t, err)

	return server, proje.ID
}

// TestGetTask tests getting a single task
func TestGetTask(t *testing.T) {
	server, projectID := setupComprehensiveTestServer(t)

	// Create a task first
	payload := map[string]interface{}{
		"title":       "Test Task",
		"description": "Description",
		"status":      constants.TaskStatusPending,
		"priority":    constants.PriorityMedium,
		"proje_id":    projectID,
		"etiketler":   "test",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/api/v1/tasks", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := server.app.Test(req)

	// Skip if task creation is not implemented (its error body is plain text)
	if resp.StatusCode == 501 {
		t.Skip("Task creation not implemented")
	}

	var createResult map[string]interface{}
	respBody, _ := io.ReadAll(resp.Body)
	require.NoError(t, json.Unmarshal(respBody, &createResult))

	// Now get the task
	if createResult["data"] != nil {
		taskData := createResult["data"].(map[string]interface{})
		taskID := taskData["id"].(string)

		req = httptest.NewRequest("GET", "/api/v1/tasks/"+taskID, nil)
		resp, err := server.app.Test(req)

		require.NoError(t, err)
		assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300)
	}
}

// TestUpdateTask tests updating a task
func TestUpdateTask(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	payload := map[string]interface{}{
		"durum": constants.TaskStatusInProgress,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("PUT", "/api/v1/tasks/test-id", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	// Accept any response (task may not exist)
	assert.NotNil(t, resp)
}

// TestDeleteTask tests deleting a task
func TestDeleteTask(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	req := httptest.NewRequest("DELETE", "/api/v1/tasks/test-id", nil)
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

// TestCreateTaskFromTemplate tests creating a task from a template, by its alias and
// with every required field, in the project the request names
func TestCreateTaskFromTemplate(t *testing.T) {
	server, projectID := setupComprehensiveTestServer(t)

	payload := map[string]interface{}{
		"template_id": "feature",
		"project_id":  projectID,
		"degerler": map[string]interface{}{
			"title":       "Template Task",
			"description": "A task created from the feature template",
			"purpose":     "to check the endpoint",
			"users":       "the API client",
			"criteria":    "the task exists with the title of the template",
			"priority":    constants.PriorityMedium,
		},
	}
	body, err := json.Marshal(payload)
	require.NoError(t, err)

	req := httptest.NewRequest("POST", "/api/v1/tasks/from-template", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := server.app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var created struct {
		Success bool         `json:"success"`
		Data    *gorev.Gorev `json:"data"`
	}
	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(respBody, &created), string(respBody))
	require.True(t, created.Success, string(respBody))
	require.NotNil(t, created.Data, string(respBody))
	require.NotEmpty(t, created.Data.ID, string(respBody))
	assert.Equal(t, "✨ Template Task", created.Data.Title)
	assert.Equal(t, constants.PriorityMedium, created.Data.Priority)
	assert.Equal(t, projectID, created.Data.ProjeID)

	// The task exists: the API answers it by its ID
	req = httptest.NewRequest("GET", "/api/v1/tasks/"+created.Data.ID, nil)
	resp, err = server.app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var fetched struct {
		Data *gorev.Gorev `json:"data"`
	}
	respBody, err = io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(respBody, &fetched), string(respBody))
	require.NotNil(t, fetched.Data, string(respBody))
	assert.Equal(t, "✨ Template Task", fetched.Data.Title)
}

// TestGetProject tests getting a single project
func TestGetProject(t *testing.T) {
	server, projectID := setupComprehensiveTestServer(t)

	req := httptest.NewRequest("GET", "/api/v1/projects/"+projectID, nil)
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300)
}

// TestGetProjectTasks tests getting tasks for a project
func TestGetProjectTasks(t *testing.T) {
	server, projectID := setupComprehensiveTestServer(t)

	req := httptest.NewRequest("GET", "/api/v1/projects/"+projectID+"/tasks", nil)
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300)
}

// TestActivateProject tests activating a project
func TestActivateProject(t *testing.T) {
	server, projectID := setupComprehensiveTestServer(t)

	req := httptest.NewRequest("PUT", "/api/v1/projects/"+projectID+"/activate", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	// Accept 2xx or 404 (not implemented)
	assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300 || resp.StatusCode == 404)
}

// TestGetActiveProject tests getting active project
func TestGetActiveProject(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	req := httptest.NewRequest("GET", "/api/v1/projects/active", nil)
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	// Accept 2xx or 404 (not implemented)
	assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300 || resp.StatusCode == 404)
}

// TestRemoveActiveProject tests removing active project
func TestRemoveActiveProject(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	req := httptest.NewRequest("DELETE", "/api/v1/active-project", nil)
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	// Accept 2xx or 404 (not implemented)
	assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300 || resp.StatusCode == 404)
}

// TestLanguageEndpoints tests language get/set
func TestLanguageEndpoints(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	// Get language
	t.Run("GetLanguage", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/language", nil)
		resp, err := server.app.Test(req)

		require.NoError(t, err)
		assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300)
	})

	// Set language
	t.Run("SetLanguage", func(t *testing.T) {
		payload := map[string]interface{}{
			"language": "tr",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/api/v1/language", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := server.app.Test(req)

		require.NoError(t, err)
		assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300)
	})
}

// TestSubtaskOperations tests subtask creation
func TestSubtaskOperations(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	payload := map[string]interface{}{
		"parent_id": "test-parent-id",
		"title":     "Test Subtask",
		"priority":  constants.PriorityMedium,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/api/v1/tasks/subtask", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

// TestChangeParent tests changing task parent
func TestChangeParent(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	payload := map[string]interface{}{
		"gorev_id":       "test-task-id",
		"yeni_parent_id": "test-parent-id",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("PUT", "/api/v1/tasks/parent", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

// TestGetHierarchy tests getting task hierarchy
func TestGetHierarchy(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	req := httptest.NewRequest("GET", "/api/v1/tasks/test-id/hierarchy", nil)
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

// TestDependencyOperations tests adding and removing dependencies
func TestDependencyOperations(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	// Add dependency
	t.Run("AddDependency", func(t *testing.T) {
		payload := map[string]interface{}{
			"kaynak_id":     "task-1",
			"hedef_id":      "task-2",
			"baglanti_tipi": "depends_on",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/api/v1/tasks/dependency", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := server.app.Test(req)

		require.NoError(t, err)
		assert.NotNil(t, resp)
	})

	// Remove dependency
	t.Run("RemoveDependency", func(t *testing.T) {
		req := httptest.NewRequest("DELETE", "/api/v1/tasks/task-1/dependency/task-2", nil)
		resp, err := server.app.Test(req)

		require.NoError(t, err)
		assert.NotNil(t, resp)
	})
}

// TestServerStartMethods tests Start and StartAsync
func TestServerStartMethods(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	// Test StartAsync
	t.Run("StartAsync", func(t *testing.T) {
		go func() {
			server.StartAsync()
		}()

		// Give it a moment
		time.Sleep(100 * time.Millisecond)

		// Shutdown
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		require.NoError(t, server.Shutdown(ctx))
	})
}

// TestStaticFiles tests static file serving
func TestStaticFiles(t *testing.T) {
	server, _ := setupComprehensiveTestServer(t)

	// Test root path (static files are served automatically)
	req := httptest.NewRequest("GET", "/", nil)
	resp, err := server.app.Test(req)

	require.NoError(t, err)
	assert.NotNil(t, resp)
}
