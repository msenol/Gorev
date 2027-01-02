package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/veri"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// apiResponse is the envelope that every REST endpoint uses
type apiResponse struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Total   int             `json:"total"`
	Message string          `json:"message"`
}

// callAPI performs a request against the test server and decodes the response
// envelope. A nil body is sent without one.
func callAPI(t *testing.T, server *APIServer, method, path string, body interface{}) (int, apiResponse) {
	t.Helper()

	return callAPIInLanguage(t, server, "", method, path, body)
}

// callAPIInLanguage performs a request with the given Accept-Language (none when
// empty) and decodes the response envelope. A nil body is sent without one.
func callAPIInLanguage(t *testing.T, server *APIServer, lang, method, path string, body interface{}) (int, apiResponse) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(encoded)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if lang != "" {
		req.Header.Set("Accept-Language", lang)
	}
	resp, err := server.app.Test(req)
	require.NoError(t, err)

	encoded, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	var envelope apiResponse
	require.NoError(t, json.Unmarshal(encoded, &envelope), "response: %s", encoded)
	return resp.StatusCode, envelope
}

// callTasks performs a request and returns the tasks that the response carries
func callTasks(t *testing.T, server *APIServer, method, path string, body interface{}) (int, []gorev.Gorev, int) {
	t.Helper()

	status, envelope := callAPI(t, server, method, path, body)
	var tasks []gorev.Gorev
	require.NoError(t, json.Unmarshal(envelope.Data, &tasks), "data: %s", envelope.Data)
	return status, tasks, envelope.Total
}

// setupContractTestServer creates a server on a workspace database on disk, so that
// every pooled connection works on the same database, with the default templates.
func setupContractTestServer(t *testing.T) (*APIServer, *gorev.VeriYonetici) {
	t.Helper()

	_ = i18n.Initialize()
	vy, err := gorev.YeniVeriYoneticiWithMigrationsFS(filepath.Join(t.TempDir(), "gorev.db"), veri.MigrationsFS())
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, vy.Kapat())
	})
	require.NoError(t, vy.VarsayilanTemplateleriOlustur(context.Background()))

	return NewAPIServer("8080", gorev.YeniIsYonetici(vy)), vy
}

// kaydetProje stores a project and returns its ID
func kaydetProje(t *testing.T, vy *gorev.VeriYonetici, name string) string {
	t.Helper()

	proje, err := vy.ProjeOlustur(context.Background(), name, "")
	require.NoError(t, err)
	return proje.ID
}

// kaydetGorev stores a task with the given title and description in the project
// and returns its ID
func kaydetGorev(t *testing.T, vy *gorev.VeriYonetici, projeID, title, description, status, priority string, tags ...string) string {
	t.Helper()

	ctx := context.Background()
	task := &gorev.Gorev{
		ID:          "task-" + title,
		Title:       title,
		Description: description,
		Status:      status,
		Priority:    priority,
		ProjeID:     projeID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	require.NoError(t, vy.GorevKaydet(ctx, task))
	if len(tags) > 0 {
		etiketler, err := vy.EtiketleriGetirVeyaOlustur(ctx, tags)
		require.NoError(t, err)
		require.NoError(t, vy.GorevEtiketleriniAyarla(ctx, task.ID, etiketler))
	}
	return task.ID
}

// titlesOf returns the sorted titles of the tasks, so that the order in which the
// query returns them does not matter
func titlesOf(tasks []gorev.Gorev) []string {
	titles := make([]string, 0, len(tasks))
	for _, task := range tasks {
		titles = append(titles, task.Title)
	}
	sort.Strings(titles)
	return titles
}

func TestGetTasksFiltersAndPaging(t *testing.T) {
	server, vy := setupContractTestServer(t)
	projeA := kaydetProje(t, vy, "Proje A")
	projeB := kaydetProje(t, vy, "Proje B")

	kaydetGorev(t, vy, projeA, "a1", "Fix the login button", constants.TaskStatusPending, constants.PriorityHigh, "acil")
	kaydetGorev(t, vy, projeA, "a2", "Write the release notes", constants.TaskStatusCompleted, constants.PriorityMedium)
	kaydetGorev(t, vy, projeB, "b1", "Review the pull request", constants.TaskStatusPending, constants.PriorityMedium, "acil")
	kaydetGorev(t, vy, projeB, "b2", "Deploy the build", constants.TaskStatusInProgress, constants.PriorityLow)

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{name: "no filter", query: "", want: []string{"a1", "a2", "b1", "b2"}},
		{name: "status", query: "?status=beklemede", want: []string{"a1", "b1"}},
		{name: "status under its Turkish name", query: "?durum=beklemede", want: []string{"a1", "b1"}},
		{name: "priority", query: "?priority=yuksek", want: []string{"a1"}},
		{name: "priority under its Turkish name", query: "?oncelik=dusuk", want: []string{"b2"}},
		{name: "project", query: "?proje_id=" + projeB, want: []string{"b1", "b2"}},
		{name: "project under its English column name", query: "?project_id=" + projeA, want: []string{"a1", "a2"}},
		{name: "tag", query: "?tag=acil", want: []string{"a1", "b1"}},
		{name: "tag under its Turkish name", query: "?etiket=acil", want: []string{"a1", "b1"}},
		{name: "status and project combined", query: "?status=beklemede&proje_id=" + projeA, want: []string{"a1"}},
		{name: "search in a title", query: "?search=BUILD", want: []string{"b2"}},
		{name: "search in a description", query: "?search=login", want: []string{"a1"}},
		{name: "search combined with a filter", query: "?search=the&proje_id=" + projeA, want: []string{"a1", "a2"}},
		{name: "nothing matches", query: "?status=tamamlandi&proje_id=" + projeB, want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, tasks, total := callTasks(t, server, "GET", "/api/v1/tasks"+tt.query, nil)
			assert.Equal(t, http.StatusOK, status)
			assert.Equal(t, tt.want, titlesOf(tasks))
			assert.Equal(t, len(tt.want), total, "total counts the tasks the filters match")
		})
	}

	t.Run("paging only applies when asked for", func(t *testing.T) {
		_, tasks, total := callTasks(t, server, "GET", "/api/v1/tasks?limit=2", nil)
		assert.Len(t, tasks, 2)
		assert.Equal(t, 4, total, "total counts the tasks before paging")

		_, tasks, total = callTasks(t, server, "GET", "/api/v1/tasks?limit=2&offset=3", nil)
		assert.Len(t, tasks, 1, "offset skips the first tasks")
		assert.Equal(t, 4, total)

		_, tasks, _ = callTasks(t, server, "GET", "/api/v1/tasks?offset=99", nil)
		assert.Empty(t, tasks)

		_, tasks, _ = callTasks(t, server, "GET", "/api/v1/tasks", nil)
		assert.Len(t, tasks, 4, "a request without paging receives the whole list")
	})
}

func TestListEndpointsEncodeEmptyListsAsArrays(t *testing.T) {
	server, vy := setupContractTestServer(t)

	// A case stores what it needs when it runs, so that the cases of an empty
	// workspace come first
	tests := []struct {
		name string
		path func(t *testing.T) string
	}{
		{name: "tasks", path: func(*testing.T) string { return "/api/v1/tasks" }},
		{name: "projects", path: func(*testing.T) string { return "/api/v1/projects" }},
		{name: "tasks of a project", path: func(*testing.T) string { return "/api/v1/projects/some-project/tasks" }},
		// A task that is not there is 404: a task of the workspace without a subtask
		{name: "subtasks of a task", path: func(t *testing.T) string {
			gorevID := kaydetGorev(t, vy, "", "Subtasksiz", "", constants.TaskStatusPending, constants.PriorityMedium)
			// The workspace is without tasks again once the case has run
			t.Cleanup(func() { require.NoError(t, vy.GorevSil(context.Background(), gorevID)) })
			return "/api/v1/tasks/" + gorevID + "/subtasks"
		}},
		{name: "templates of a category that has none", path: func(*testing.T) string { return "/api/v1/templates?kategori=none" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, "GET", tt.path(t), nil)
			assert.Equal(t, http.StatusOK, status)
			assert.True(t, envelope.Success)
			assert.JSONEq(t, "[]", string(envelope.Data), "an empty list is [] rather than null")
		})
	}

	tasks, err := vy.GorevListele(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, tasks, "the workspace has no tasks, so the lists above were really empty")
}

func TestTemplatesWithoutFieldsAnswerAnEmptyListAndMap(t *testing.T) {
	server, vy := setupContractTestServer(t)

	// A template with neither fields nor sample values; a request without a language is
	// Turkish, and so is a template without one
	template := &gorev.GorevTemplate{ID: "plain", Name: "Plain", Alias: "plain", Active: true}
	require.NoError(t, vy.TemplateOlustur(context.Background(), template))

	status, envelope := callAPI(t, server, "GET", "/api/v1/templates", nil)
	require.Equal(t, http.StatusOK, status)

	var templates []map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(envelope.Data, &templates))
	var listed map[string]json.RawMessage
	for _, candidate := range templates {
		if string(candidate["id"]) == `"plain"` {
			listed = candidate
		}
	}
	require.NotNil(t, listed, "the template is listed: %s", envelope.Data)
	assert.JSONEq(t, "[]", string(listed["fields"]), "the fields are [] rather than null")
	assert.JSONEq(t, "{}", string(listed["sample_values"]), "the sample values are {} rather than null")
}

func TestGetProjectTasksScopesToTheProject(t *testing.T) {
	server, vy := setupContractTestServer(t)
	projeA := kaydetProje(t, vy, "Proje A")
	projeB := kaydetProje(t, vy, "Proje B")
	kaydetGorev(t, vy, projeA, "a1", "", constants.TaskStatusPending, constants.PriorityMedium)
	kaydetGorev(t, vy, projeA, "a2", "", constants.TaskStatusPending, constants.PriorityMedium)
	kaydetGorev(t, vy, projeB, "b1", "", constants.TaskStatusPending, constants.PriorityMedium)

	status, tasks, total := callTasks(t, server, "GET", "/api/v1/projects/"+projeA+"/tasks", nil)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, []string{"a1", "a2"}, titlesOf(tasks))
	assert.Equal(t, 2, total)

	_, tasks, _ = callTasks(t, server, "GET", "/api/v1/projects/"+projeB+"/tasks?limit=1", nil)
	assert.Len(t, tasks, 1, "an explicit limit pages the tasks of a project too")
}

func TestCreateProjectAcceptsBothFieldNames(t *testing.T) {
	server, _ := setupContractTestServer(t)

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{name: "English names", body: map[string]interface{}{"name": "API", "definition": "Rest layer"}, wantStatus: http.StatusCreated},
		{name: "Turkish names", body: map[string]interface{}{"isim": "API", "tanim": "Rest layer"}, wantStatus: http.StatusCreated},
		{name: "missing name", body: map[string]interface{}{"definition": "Rest layer"}, wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, "POST", "/api/v1/projects", tt.body)
			assert.Equal(t, tt.wantStatus, status)

			if tt.wantStatus != http.StatusCreated {
				return
			}
			var created gorev.Proje
			require.NoError(t, json.Unmarshal(envelope.Data, &created))
			assert.Equal(t, "API", created.Name)
			assert.Equal(t, "Rest layer", created.Definition)

			// What was created is what is read back
			_, envelope = callAPI(t, server, "GET", "/api/v1/projects/"+created.ID, nil)
			var read gorev.Proje
			require.NoError(t, json.Unmarshal(envelope.Data, &read))
			assert.Equal(t, created.Name, read.Name)
			assert.Equal(t, created.Definition, read.Definition)
		})
	}
}

func TestUpdateTaskAcceptsBothFieldNames(t *testing.T) {
	server, vy := setupContractTestServer(t)
	taskID := kaydetGorev(t, vy, kaydetProje(t, vy, "Proje A"), "Original", "", constants.TaskStatusPending, constants.PriorityMedium)

	tests := []struct {
		name  string
		body  map[string]interface{}
		field string
		want  interface{}
	}{
		{name: "status", body: map[string]interface{}{"status": "devam_ediyor"}, field: "status", want: "devam_ediyor"},
		{name: "status under its Turkish name", body: map[string]interface{}{"durum": "tamamlandi"}, field: "status", want: "tamamlandi"},
		{name: "title", body: map[string]interface{}{"title": "Renamed"}, field: "title", want: "Renamed"},
		{name: "title under its Turkish name", body: map[string]interface{}{"baslik": "Yeni ad"}, field: "title", want: "Yeni ad"},
		{name: "priority", body: map[string]interface{}{"priority": "yuksek"}, field: "priority", want: "yuksek"},
		{name: "priority under its Turkish name", body: map[string]interface{}{"oncelik": "dusuk"}, field: "priority", want: "dusuk"},
		{name: "description", body: map[string]interface{}{"description": "Detailed"}, field: "description", want: "Detailed"},
		{name: "description under its Turkish name", body: map[string]interface{}{"aciklama": "Ayrıntılı"}, field: "description", want: "Ayrıntılı"},
		{name: "no known field leaves the task alone", body: map[string]interface{}{"unknown": "value"}, field: "title", want: "Yeni ad"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, "PUT", "/api/v1/tasks/"+taskID, tt.body)
			require.Equal(t, http.StatusOK, status, envelope.Message)
			assert.True(t, envelope.Success)

			var task map[string]interface{}
			require.NoError(t, json.Unmarshal(envelope.Data, &task))
			assert.Equal(t, tt.want, task[tt.field])

			// What was returned is what is read back
			_, envelope = callAPI(t, server, "GET", "/api/v1/tasks/"+taskID, nil)
			task = nil
			require.NoError(t, json.Unmarshal(envelope.Data, &task))
			assert.Equal(t, tt.want, task[tt.field])
		})
	}
}

// TestUpdateTaskMovesTheTasksBelowToTheNewProject checks that a task and the tasks
// below it stay in one project when the task is updated through the API, as they do
// when it is edited through MCP.
func TestUpdateTaskMovesTheTasksBelowToTheNewProject(t *testing.T) {
	server, vy := setupContractTestServer(t)
	ctx := context.Background()
	kaynak := kaydetProje(t, vy, "Proje A")
	hedef := kaydetProje(t, vy, "Proje B")

	tasks := []*gorev.Gorev{
		{ID: "move-root", Title: "Root"},
		{ID: "move-child", Title: "Child", ParentID: "move-root"},
		{ID: "move-grandchild", Title: "Grandchild", ParentID: "move-child"},
	}
	for _, task := range tasks {
		task.Status, task.Priority, task.ProjeID = constants.TaskStatusPending, constants.PriorityMedium, kaynak
		require.NoError(t, vy.GorevKaydet(ctx, task))
	}
	other := kaydetGorev(t, vy, kaynak, "Other", "", constants.TaskStatusPending, constants.PriorityMedium)

	moves := []struct {
		name    string
		field   string
		projeID string
	}{
		{name: "to the other project", field: "project_id", projeID: hedef},
		{name: "back, under its Turkish name", field: "proje_id", projeID: kaynak},
	}
	for _, move := range moves {
		status, envelope := callAPI(t, server, "PUT", "/api/v1/tasks/move-root", map[string]interface{}{move.field: move.projeID})
		require.Equal(t, http.StatusOK, status, envelope.Message)

		for _, task := range tasks {
			assert.Equal(t, move.projeID, readTask(t, server, task.ID).ProjeID, "%s: %s", move.name, task.Title)
		}
		assert.Equal(t, kaynak, readTask(t, server, other).ProjeID, "%s: a task outside the tree stays", move.name)
	}
}

// firstTemplate returns the first of the default templates
func firstTemplate(t *testing.T, vy *gorev.VeriYonetici) gorev.GorevTemplate {
	t.Helper()

	templates, err := vy.TemplateListele(context.Background(), "")
	require.NoError(t, err)
	require.NotEmpty(t, templates)
	require.NotEmpty(t, templates[0].Fields)
	return *templates[0]
}

// fieldValues returns a value for every required field of the template, one its type
// takes: the first option of a select field, a date for a date field
func fieldValues(template gorev.GorevTemplate) map[string]string {
	values := map[string]string{}
	for _, field := range template.Fields {
		if field.Required {
			values[field.Name] = "value " + field.Name
			if field.Type == "select" && len(field.Options) > 0 {
				values[field.Name] = field.Options[0]
			} else if field.Type == "date" {
				values[field.Name] = "2026-12-31"
			}
		}
	}
	return values
}

func TestCreateTaskFromTemplateContract(t *testing.T) {
	server, vy := setupContractTestServer(t)

	// A template creates its task in the active project
	aktifProjeID := kaydetProje(t, vy, "Proje A")
	digerProjeID := kaydetProje(t, vy, "Proje B")
	status, envelope := callAPI(t, server, "PUT", "/api/v1/projects/"+aktifProjeID+"/activate", nil)
	require.Equal(t, http.StatusOK, status, envelope.Message)

	template := firstTemplate(t, vy)
	values := fieldValues(template)

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
		wantProje  string
	}{
		{name: "values", body: map[string]interface{}{"template_id": template.ID, "values": values}, wantStatus: http.StatusCreated, wantProje: aktifProjeID},
		{name: "degerler", body: map[string]interface{}{"template_id": template.ID, "degerler": values}, wantStatus: http.StatusCreated, wantProje: aktifProjeID},
		{name: "a project named by the request takes precedence", body: map[string]interface{}{"template_id": template.ID, "values": values, "proje_id": digerProjeID}, wantStatus: http.StatusCreated, wantProje: digerProjeID},
		{name: "the project under its English column name", body: map[string]interface{}{"template_id": template.ID, "values": values, "project_id": digerProjeID}, wantStatus: http.StatusCreated, wantProje: digerProjeID},
		{name: "a project that does not exist", body: map[string]interface{}{"template_id": template.ID, "values": values, "proje_id": "no-such-project"}, wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, "POST", "/api/v1/tasks/from-template", tt.body)
			require.Equal(t, tt.wantStatus, status, envelope.Message)

			if tt.wantStatus != http.StatusCreated {
				return
			}
			var task gorev.Gorev
			require.NoError(t, json.Unmarshal(envelope.Data, &task))
			assert.NotEmpty(t, task.ID)
			assert.Equal(t, tt.wantProje, task.ProjeID)
			assert.Contains(t, task.Description, "value "+template.Fields[0].Name, "the template is filled with the sent values")

			// What was returned is what is read back
			_, envelope = callAPI(t, server, "GET", "/api/v1/tasks/"+task.ID, nil)
			task = gorev.Gorev{}
			require.NoError(t, json.Unmarshal(envelope.Data, &task))
			assert.Equal(t, tt.wantProje, task.ProjeID)
		})
	}
}

func TestCreateTaskFromTemplateNamesItsProject(t *testing.T) {
	server, vy := setupContractTestServer(t)
	projeID := kaydetProje(t, vy, "Proje A")
	template := firstTemplate(t, vy)

	// The task goes to the project the request names although none is active
	status, envelope := callAPI(t, server, "POST", "/api/v1/tasks/from-template", map[string]interface{}{
		"template_id": template.ID,
		"values":      fieldValues(template),
		"proje_id":    projeID,
	})
	require.Equal(t, http.StatusCreated, status, envelope.Message)

	var task gorev.Gorev
	require.NoError(t, json.Unmarshal(envelope.Data, &task))
	assert.Equal(t, projeID, task.ProjeID)

	// Without a project the template needs an active one
	status, _ = callAPI(t, server, "POST", "/api/v1/tasks/from-template", map[string]interface{}{
		"template_id": template.ID,
		"values":      fieldValues(template),
	})
	assert.Equal(t, http.StatusBadRequest, status)
}

func TestCreateTaskFromTemplateRejectsWhatItCannotWorkWith(t *testing.T) {
	server, vy := setupContractTestServer(t)
	projeID := kaydetProje(t, vy, "Proje A")
	template := firstTemplate(t, vy)
	values := fieldValues(template)
	// A value that leaves out the first required field
	incomplete := fieldValues(template)
	delete(incomplete, template.Fields[0].Name)
	// A required field which is given blank
	blank := fieldValues(template)
	blank[template.Fields[0].Name] = "  "
	// A select field with a value outside its options
	outside := fieldValues(template)
	var secenekli string
	for _, field := range template.Fields {
		if field.Type == "select" && len(field.Options) > 0 {
			secenekli = field.Name
			outside[field.Name] = "nope"
			break
		}
	}
	require.NotEmpty(t, secenekli, "the first template has a select field")

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{
			name:       "a template that does not exist",
			body:       map[string]interface{}{"template_id": "no-such-template", "values": values, "proje_id": projeID},
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "a required field without a value",
			body:       map[string]interface{}{"template_id": template.ID, "values": incomplete, "proje_id": projeID},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "values that are left out entirely",
			body:       map[string]interface{}{"template_id": template.ID, "proje_id": projeID},
			wantStatus: http.StatusBadRequest,
		},
		{
			// The rules of the fields hold in the data layer, as they hold for a tool of the MCP server
			name:       "a required field which is given blank",
			body:       map[string]interface{}{"template_id": template.ID, "values": blank, "proje_id": projeID},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "a select field with a value outside its options",
			body:       map[string]interface{}{"template_id": template.ID, "values": outside, "proje_id": projeID},
			wantStatus: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, "POST", "/api/v1/tasks/from-template", tt.body)
			assert.Equal(t, tt.wantStatus, status, envelope.Message)
		})
	}

	// None of the rejected requests left a task behind
	tasks, err := vy.GorevListele(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, tasks)
}

// TestMissingResourcesAnswerNotFound goes after every endpoint that addresses a
// task, a project or a workspace by its ID: a resource that does not exist is
// answered with 404, not with an error of the server.
func TestMissingResourcesAnswerNotFound(t *testing.T) {
	server, vy := setupContractTestServer(t)
	projeID := kaydetProje(t, vy, "Proje A")
	taskID := kaydetGorev(t, vy, projeID, "Existing", "", constants.TaskStatusPending, constants.PriorityMedium)
	otherID := kaydetGorev(t, vy, projeID, "Unrelated", "", constants.TaskStatusPending, constants.PriorityMedium)

	tests := []struct {
		name   string
		method string
		path   string
		body   map[string]interface{}
	}{
		{name: "read a task", method: "GET", path: "/api/v1/tasks/no-such-task"},
		{name: "update a task", method: "PUT", path: "/api/v1/tasks/no-such-task", body: map[string]interface{}{"status": "devam_ediyor"}},
		{name: "delete a task", method: "DELETE", path: "/api/v1/tasks/no-such-task"},
		{name: "create a subtask under a task", method: "POST", path: "/api/v1/tasks/no-such-task/subtasks", body: map[string]interface{}{"title": "Child"}},
		{name: "change the parent of a task", method: "PUT", path: "/api/v1/tasks/no-such-task/parent", body: map[string]interface{}{"new_parent_id": ""}},
		{name: "read the hierarchy of a task", method: "GET", path: "/api/v1/tasks/no-such-task/hierarchy"},
		{name: "add a dependency to a task", method: "POST", path: "/api/v1/tasks/no-such-task/dependencies", body: map[string]interface{}{"kaynak_id": otherID, "baglanti_tipi": "onceki"}},
		{name: "add a dependency on a task", method: "POST", path: "/api/v1/tasks/" + taskID + "/dependencies", body: map[string]interface{}{"kaynak_id": "no-such-task", "baglanti_tipi": "onceki"}},
		{name: "remove a dependency of a task", method: "DELETE", path: "/api/v1/tasks/no-such-task/dependencies/" + otherID},
		{name: "remove a dependency between unrelated tasks", method: "DELETE", path: "/api/v1/tasks/" + taskID + "/dependencies/" + otherID},
		{name: "activate a project", method: "PUT", path: "/api/v1/projects/no-such-project/activate"},
		{name: "remove a workspace", method: "DELETE", path: "/api/v1/workspaces/no-such-workspace"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, tt.method, tt.path, tt.body)
			assert.Equal(t, http.StatusNotFound, status, envelope.Message)
		})
	}

	// The bridge names its workspace in a header, which the test calls leave out
	t.Run("calling a tool that the bridge does not know", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/api/v1/mcp/no-such-tool", bytes.NewReader([]byte("{}")))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Workspace-Id", "test-workspace")
		resp, err := server.app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("registering a path that is no directory is a bad request", func(t *testing.T) {
		status, envelope := callAPI(t, server, "POST", "/api/v1/workspaces/register", map[string]interface{}{
			"path": filepath.Join(t.TempDir(), "no-such-directory"),
		})
		assert.Equal(t, http.StatusBadRequest, status, envelope.Message)
	})

	// The existing task was left alone by all of it
	task := readTask(t, server, taskID)
	assert.Equal(t, "Existing", task.Title)
	assert.Equal(t, constants.TaskStatusPending, task.Status)
}

// readTask returns the task with the ID as the REST API reports it
func readTask(t *testing.T, server *APIServer, taskID string) gorev.Gorev {
	t.Helper()

	_, envelope := callAPI(t, server, "GET", "/api/v1/tasks/"+taskID, nil)
	var task gorev.Gorev
	require.NoError(t, json.Unmarshal(envelope.Data, &task), "data: %s", envelope.Data)
	return task
}

// tagNamesOf returns the sorted names of the tags of a task
func tagNamesOf(task gorev.Gorev) []string {
	names := make([]string, 0, len(task.Tags))
	for _, tag := range task.Tags {
		names = append(names, tag.Name)
	}
	sort.Strings(names)
	return names
}

func TestUpdateTaskSetsDueDate(t *testing.T) {
	server, vy := setupContractTestServer(t)
	taskID := kaydetGorev(t, vy, kaydetProje(t, vy, "Proje A"), "Original", "", constants.TaskStatusPending, constants.PriorityMedium)

	// updateDueDate sends the request and returns the status and the message of the response
	updateDueDate := func(t *testing.T, body map[string]interface{}) (int, string) {
		t.Helper()
		status, envelope := callAPI(t, server, "PUT", "/api/v1/tasks/"+taskID, body)
		return status, envelope.Message
	}

	tests := []struct {
		name     string
		body     map[string]interface{}
		want     time.Time
		wantNone bool
	}{
		{name: "a date in the ISO form", body: map[string]interface{}{"due_date": "2026-12-31"}, want: time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)},
		{name: "a timestamp keeps its day", body: map[string]interface{}{"due_date": "2027-01-15T10:30:00+03:00"}, want: time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)},
		{name: "under its Turkish name", body: map[string]interface{}{"son_tarih": "2027-03-05"}, want: time.Date(2027, time.March, 5, 0, 0, 0, 0, time.UTC)},
		{name: "an empty date clears it", body: map[string]interface{}{"due_date": ""}, wantNone: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, message := updateDueDate(t, tt.body)
			require.Equal(t, http.StatusOK, status, message)

			task := readTask(t, server, taskID)
			if tt.wantNone {
				assert.Nil(t, task.DueDate)
				return
			}
			require.NotNil(t, task.DueDate)
			assert.True(t, task.DueDate.Equal(tt.want), "due date is %v, want %v", task.DueDate, tt.want)
		})
	}

	t.Run("a date in another form is rejected and leaves the task alone", func(t *testing.T) {
		status, message := updateDueDate(t, map[string]interface{}{"due_date": "2026-06-01"})
		require.Equal(t, http.StatusOK, status, message)

		status, message = updateDueDate(t, map[string]interface{}{"due_date": "31.12.2026"})
		assert.Equal(t, http.StatusBadRequest, status, message)
		assert.True(t, readTask(t, server, taskID).DueDate.Equal(time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)))
	})
}

func TestUpdateTaskSetsTags(t *testing.T) {
	server, vy := setupContractTestServer(t)
	taskID := kaydetGorev(t, vy, kaydetProje(t, vy, "Proje A"), "Original", "", constants.TaskStatusPending, constants.PriorityMedium)

	tests := []struct {
		name string
		body map[string]interface{}
		want []string
	}{
		{name: "a list of names", body: map[string]interface{}{"tags": []string{"frontend", "acil"}}, want: []string{"acil", "frontend"}},
		{name: "a comma separated string under the Turkish name", body: map[string]interface{}{"etiketler": "backend,  acil "}, want: []string{"acil", "backend"}},
		{name: "objects with an isim or a name", body: map[string]interface{}{
			"tags": []map[string]interface{}{{"id": "1", "isim": "tasarim"}, {"id": "2", "name": "review"}},
		}, want: []string{"review", "tasarim"}},
		{name: "an empty list removes the tags", body: map[string]interface{}{"tags": []string{}}, want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, envelope := callAPI(t, server, "PUT", "/api/v1/tasks/"+taskID, tt.body)
			require.Equal(t, http.StatusOK, status, envelope.Message)

			assert.Equal(t, tt.want, tagNamesOf(readTask(t, server, taskID)))
		})
	}

	t.Run("the other fields stay as they were", func(t *testing.T) {
		task := readTask(t, server, taskID)
		assert.Equal(t, "Original", task.Title)
		assert.Equal(t, constants.TaskStatusPending, task.Status)
	})
}
