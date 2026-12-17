package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// exportWorkspace writes the workspace of the server to a file and returns its path
func exportWorkspace(t *testing.T, server *APIServer) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "export.json")
	status, envelope := callAPI(t, server, "POST", "/api/v1/export", map[string]interface{}{"output_path": path})
	require.Equal(t, http.StatusOK, status, envelope.Message)
	return path
}

func TestExportWritesTheFileAndReportsWhatItWrote(t *testing.T) {
	server, vy := setupContractTestServer(t)
	first := kaydetProje(t, vy, "Proje A")
	second := kaydetProje(t, vy, "Proje B")
	kaydetGorev(t, vy, first, "Pending in A", "", constants.TaskStatusPending, constants.PriorityMedium, "one")
	kaydetGorev(t, vy, first, "Done in A", "", constants.TaskStatusCompleted, constants.PriorityHigh)
	kaydetGorev(t, vy, second, "Pending in B", "", constants.TaskStatusPending, constants.PriorityLow)

	tests := []struct {
		name     string
		body     map[string]interface{}
		tasks    int
		projects int
	}{
		{name: "the defaults include the completed tasks", tasks: 3, projects: 2},
		{name: "completed tasks left out", body: map[string]interface{}{"include_completed": false}, tasks: 2, projects: 2},
		{name: "one project only", body: map[string]interface{}{"project_filter": []string{first}}, tasks: 2, projects: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "export.json")
			body := tt.body
			if body == nil {
				body = map[string]interface{}{}
			}
			body["output_path"] = path

			status, envelope := callAPI(t, server, "POST", "/api/v1/export", body)
			require.Equal(t, http.StatusOK, status, envelope.Message)
			assert.Equal(t, "Export completed successfully", envelope.Message)

			var reported map[string]interface{}
			require.NoError(t, json.Unmarshal(envelope.Data, &reported))
			assert.Equal(t, float64(tt.tasks), reported["tasks"])
			assert.Equal(t, float64(tt.projects), reported["projects"])
			assert.Equal(t, "json", reported["format"])
			assert.Equal(t, path, reported["path"])

			// The file holds what the response announced
			content, err := os.ReadFile(path)
			require.NoError(t, err)
			var exported gorev.ExportFormat
			require.NoError(t, json.Unmarshal(content, &exported))
			assert.Len(t, exported.Tasks, tt.tasks)
			assert.Len(t, exported.Projects, tt.projects)
		})
	}
}

func TestExportAnswersBadRequestForWhatItCannotDo(t *testing.T) {
	server, _ := setupContractTestServer(t)

	tests := []struct {
		name string
		body map[string]interface{}
	}{
		{name: "without a path", body: map[string]interface{}{}},
		{name: "in an unknown format", body: map[string]interface{}{
			"output_path": filepath.Join(t.TempDir(), "export.xml"),
			"format":      "xml",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, "POST", "/api/v1/export", tt.body)

			assert.Equal(t, http.StatusBadRequest, status)
			assert.False(t, envelope.Success)
			assert.NotEmpty(t, envelope.Message)
		})
	}
}

// TestImportDryRunReportsTheFileAndChangesNothing checks a dry run on the workspace
// the file was exported from: it names what the file holds, and under the IDs of the
// file what exists already. Nothing is written.
func TestImportDryRunReportsTheFileAndChangesNothing(t *testing.T) {
	server, vy := setupContractTestServer(t)
	proje := kaydetProje(t, vy, "Proje A")
	kaydetGorev(t, vy, proje, "First", "", constants.TaskStatusPending, constants.PriorityMedium)
	kaydetGorev(t, vy, proje, "Second", "", constants.TaskStatusPending, constants.PriorityMedium)
	file := exportWorkspace(t, server)

	// The default options give the records of the file new IDs: nothing is run into
	status, envelope := callAPI(t, server, "POST", "/api/v1/import", map[string]interface{}{"file_path": file, "dry_run": true})
	require.Equal(t, http.StatusOK, status, envelope.Message)
	assert.Equal(t, "Dry run completed: nothing was imported", envelope.Message)

	var copied gorev.ImportResult
	require.NoError(t, json.Unmarshal(envelope.Data, &copied))
	assert.Empty(t, copied.Conflicts)

	// Under the IDs of the file the project and both tasks exist already
	status, envelope = callAPI(t, server, "POST", "/api/v1/import", map[string]interface{}{"file_path": file, "dry_run": true, "preserve_ids": true})
	require.Equal(t, http.StatusOK, status, envelope.Message)
	assert.Equal(t, "Dry run completed: nothing was imported", envelope.Message)

	var result gorev.ImportResult
	require.NoError(t, json.Unmarshal(envelope.Data, &result))
	assert.True(t, result.Success)
	assert.Equal(t, 2, result.TotalTasks)
	assert.Equal(t, 1, result.TotalProjects)
	assert.Equal(t, 0, result.ImportedTasks)

	require.Len(t, result.Conflicts, 3)
	for _, conflict := range result.Conflicts {
		assert.Equal(t, "skip", conflict.Resolution)
	}

	_, tasks, total := callTasks(t, server, "GET", "/api/v1/tasks", nil)
	assert.Len(t, tasks, 2)
	assert.Equal(t, 2, total)
}

func TestImportReadsTheFileIntoAnEmptyWorkspace(t *testing.T) {
	source, vy := setupContractTestServer(t)
	proje := kaydetProje(t, vy, "Proje A")
	kaydetGorev(t, vy, proje, "First", "", constants.TaskStatusPending, constants.PriorityMedium, "acil")
	kaydetGorev(t, vy, proje, "Second", "", constants.TaskStatusPending, constants.PriorityMedium)
	file := exportWorkspace(t, source)

	target, _ := setupContractTestServer(t)
	status, envelope := callAPI(t, target, "POST", "/api/v1/import", map[string]interface{}{"file_path": file})
	require.Equal(t, http.StatusOK, status, envelope.Message)
	assert.Equal(t, "Import completed successfully", envelope.Message)

	var result gorev.ImportResult
	require.NoError(t, json.Unmarshal(envelope.Data, &result))
	assert.Equal(t, 2, result.TotalTasks)
	assert.Equal(t, 1, result.TotalProjects)
	assert.Equal(t, 2, result.ImportedTasks)
	assert.Equal(t, 1, result.ImportedProjects)
	assert.Equal(t, 1, result.ImportedTags)
	assert.Empty(t, result.Errors)

	_, tasks, _ := callTasks(t, target, "GET", "/api/v1/tasks", nil)
	assert.ElementsMatch(t, []string{"First", "Second"}, titlesOf(tasks))

	// The project the import created holds both tasks, and the tag of the file is on its task
	_, envelope = callAPI(t, target, "GET", "/api/v1/projects", nil)
	var projeler []gorev.Proje
	require.NoError(t, json.Unmarshal(envelope.Data, &projeler))
	require.Len(t, projeler, 1)
	assert.Equal(t, "Proje A", projeler[0].Name)
	for _, task := range tasks {
		assert.Equal(t, projeler[0].ID, task.ProjeID)
		assert.Equal(t, "Proje A", task.ProjeName)
	}
	for _, task := range tasks {
		if task.Title == "First" {
			assert.Equal(t, []string{"acil"}, tagNamesOf(task))
		} else {
			assert.Empty(t, task.Tags)
		}
	}

	// The default options give every record a new ID: none of the file is used again
	content, err := os.ReadFile(file)
	require.NoError(t, err)
	var exported gorev.ExportFormat
	require.NoError(t, json.Unmarshal(content, &exported))
	idsInFile := []string{exported.Projects[0].ID}
	for _, task := range exported.Tasks {
		idsInFile = append(idsInFile, task.ID)
	}
	idsInWorkspace := []string{projeler[0].ID}
	for _, task := range tasks {
		idsInWorkspace = append(idsInWorkspace, task.ID)
		for _, tag := range task.Tags {
			idsInWorkspace = append(idsInWorkspace, tag.ID)
		}
	}
	for _, id := range idsInWorkspace {
		assert.NotContains(t, idsInFile, id)
	}
}

// templatesInWorkspace returns how many templates the workspace of the server has
func templatesInWorkspace(t *testing.T, vy *gorev.VeriYonetici) int {
	t.Helper()

	db, err := vy.GetDB()
	require.NoError(t, err)
	var count int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM gorev_templateleri").Scan(&count))
	return count
}

// TestImportKnowsTheTemplatesOfTheFileByTheirAlias exports a workspace with its
// templates and imports the file into a workspace that has the same templates,
// as two workspaces with the default templates do. Every template of the file is
// one the workspace has already, so none is added.
func TestImportKnowsTheTemplatesOfTheFileByTheirAlias(t *testing.T) {
	ctx := context.Background()
	source, vy := setupContractTestServer(t)
	require.NoError(t, vy.VarsayilanTemplateleriOlustur(ctx))
	proje := kaydetProje(t, vy, "Proje A")
	kaydetGorev(t, vy, proje, "First", "", constants.TaskStatusPending, constants.PriorityMedium)

	path := filepath.Join(t.TempDir(), "export.json")
	status, envelope := callAPI(t, source, "POST", "/api/v1/export", map[string]interface{}{"output_path": path, "include_templates": true})
	require.Equal(t, http.StatusOK, status, envelope.Message)
	var reported map[string]interface{}
	require.NoError(t, json.Unmarshal(envelope.Data, &reported))
	require.Greater(t, reported["templates"], float64(0))

	target, targetVy := setupContractTestServer(t)
	require.NoError(t, targetVy.VarsayilanTemplateleriOlustur(ctx))
	before := templatesInWorkspace(t, targetVy)

	status, envelope = callAPI(t, target, "POST", "/api/v1/import", map[string]interface{}{"file_path": path})
	require.Equal(t, http.StatusOK, status, envelope.Message)
	assert.Equal(t, "Import completed successfully", envelope.Message)

	var result gorev.ImportResult
	require.NoError(t, json.Unmarshal(envelope.Data, &result))
	assert.Empty(t, result.Errors)
	assert.Equal(t, 1, result.ImportedTasks)
	assert.Equal(t, 0, result.ImportedTemplates)
	assert.Equal(t, before, templatesInWorkspace(t, targetVy))
}

func TestImportAnswersBadRequestForWhatItCannotDo(t *testing.T) {
	server, _ := setupContractTestServer(t)

	file := filepath.Join(t.TempDir(), "empty.json")
	require.NoError(t, os.WriteFile(file, []byte("{}"), 0o600))
	notJSON := filepath.Join(t.TempDir(), "notes.json")
	require.NoError(t, os.WriteFile(notJSON, []byte("not json"), 0o600))

	tests := []struct {
		name string
		body map[string]interface{}
	}{
		{name: "without a path", body: map[string]interface{}{}},
		{name: "for a file that does not exist", body: map[string]interface{}{"file_path": filepath.Join(t.TempDir(), "missing.json")}},
		{name: "for a file that is not JSON", body: map[string]interface{}{"file_path": notJSON}},
		{name: "in a mode an import does not have", body: map[string]interface{}{"file_path": file, "import_mode": "replace"}},
		{name: "with an unknown conflict resolution", body: map[string]interface{}{"file_path": file, "conflict_resolution": "rename"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, "POST", "/api/v1/import", tt.body)

			assert.Equal(t, http.StatusBadRequest, status)
			assert.False(t, envelope.Success)
			assert.NotEmpty(t, envelope.Message)
		})
	}
}
