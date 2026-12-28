package mcp

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test utility functions

// setupTestEnvironment creates a test MCP server with standardized database
func setupTestEnvironment(t *testing.T) (*server.MCPServer, *Handlers, func()) {
	// Create test environment using standardized helpers with temp file database
	config := &testinghelpers.TestDatabaseConfig{
		UseTempFile:     true,                            // Use temp file for handlers_test.go compatibility
		MigrationsPath:  constants.TestMigrationsPathMCP, // Correct path for MCP tests
		CreateTemplates: true,
		InitializeI18n:  true,
	}
	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)

	mcpServer, err := YeniMCPSunucu(isYonetici, "test")
	require.NoError(t, err)

	handlers := YeniHandlers(isYonetici)

	return mcpServer, handlers, cleanup
}

// getResultText extracts text from MCP result content
func getResultText(result *mcp.CallToolResult) string {
	if len(result.Content) == 0 {
		return ""
	}

	// The content is []interface{}, need to access the Text field
	// Based on the MCP SDK, result.Content[0] should be mcp.TextContent with .Text field
	switch content := result.Content[0].(type) {
	case mcp.TextContent:
		return content.Text
	default:
		// Try to extract text from interface
		if textMap, ok := result.Content[0].(map[string]interface{}); ok {
			if text, exists := textMap["text"]; exists {
				return fmt.Sprintf("%v", text)
			}
		}
	}

	// Fallback: convert to string directly
	return fmt.Sprintf("%v", result.Content[0])
}

// extractIDFromText extracts IDs from result text using regex
func extractTaskIDFromText(text string) string {
	// Pattern 1: "✓ Görev oluşturuldu: Title (ID: task-id)" (old format)
	re1 := regexp.MustCompile(`\(ID: ([^)]+)\)`)
	matches := re1.FindStringSubmatch(text)
	if len(matches) > 1 {
		return matches[1]
	}

	// Pattern 2: "ID: task-id" (template format)
	re2 := regexp.MustCompile(`(?m)^ID: ([^\s]+)`)
	matches = re2.FindStringSubmatch(text)
	if len(matches) > 1 {
		return matches[1]
	}

	// Pattern 3: "**ID:** task-id" (markdown bold format)
	re3 := regexp.MustCompile(`\*\*ID:\*\*\s+([a-f0-9\-]+)`)
	matches = re3.FindStringSubmatch(text)
	if len(matches) > 1 {
		return matches[1]
	}

	// Pattern 4: "id='task-id'" (command format)
	re4 := regexp.MustCompile(`id='([a-f0-9\-]+)'`)
	matches = re4.FindStringSubmatch(text)
	if len(matches) > 1 {
		return matches[1]
	}

	return ""
}

func extractProjectIDFromText(text string) string {
	// Same pattern as task ID
	return extractTaskIDFromText(text)
}

// callTool helper to simulate MCP tool calls
func callTool(t *testing.T, handlers *Handlers, toolName string, params map[string]interface{}) *mcp.CallToolResult {
	// Get the tool handler function
	var result *mcp.CallToolResult
	var err error

	switch toolName {
	case "gorev_olustur":
		// gorev_olustur was removed in v0.11.1, return error response
		result, err = mcp.NewToolResultError("❌ gorev_olustur removed - use templateden_gorev_olustur"), nil
	case "gorev_listele":
		result, err = handlers.GorevListele(params)
	case "gorev_detay":
		result, err = handlers.GorevDetay(params)
	case "gorev_guncelle":
		result, err = handlers.GorevGuncelle(params)
	case "gorev_duzenle":
		result, err = handlers.GorevDuzenle(params)
	case "gorev_sil":
		result, err = handlers.GorevSil(params)
	case "gorev_bagimlilik_ekle":
		result, err = handlers.GorevBagimlilikEkle(params)
	case "proje_olustur":
		result, err = handlers.ProjeOlustur(params)
	case "proje_listele":
		result, err = handlers.ProjeListele(params)
	case "proje_gorevleri":
		result, err = handlers.ProjeGorevleri(params)
	case "aktif_proje":
		result, err = handlers.AktifProje(params)
	case "aktif_proje_ayarla":
		result, err = handlers.AktifProjeAyarla(params)
	case "aktif_proje_goster":
		result, err = handlers.AktifProjeGoster(params)
	case "aktif_proje_kaldir":
		result, err = handlers.AktifProjeKaldir(params)
	case "template_listele":
		result, err = handlers.TemplateListele(params)
	case "templateden_gorev_olustur":
		result, err = handlers.TemplatedenGorevOlustur(params)
	case "ozet_goster":
		result, err = handlers.OzetGoster(params)
	default:
		t.Fatalf("Unknown tool: %s", toolName)
	}

	require.NoError(t, err)
	require.NotNil(t, result)
	return result
}

// Test cases for all 16 MCP tools

func TestMCPHandlers_Integration(t *testing.T) {
	// Create test environment using standardized helpers with temp file
	config := &testinghelpers.TestDatabaseConfig{
		UseTempFile:     true, // Use temp file for this specific test
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: true,
		InitializeI18n:  true,
	}
	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	handlers := YeniHandlers(isYonetici)

	// Get the first available template
	templates, err := isYonetici.VeriYonetici().TemplateListele(context.Background(), "")
	require.NoError(t, err)
	require.NotEmpty(t, templates)
	templateID := templates[0].ID

	t.Run("Complete Task Lifecycle", func(t *testing.T) {
		// 1. Create a project first
		result := callTool(t, handlers, "proje_olustur", map[string]interface{}{
			"name":       "Test Projesi",
			"definition": "Integration test projesi",
		})
		assert.False(t, result.IsError)

		// Parse result content
		contentText := getResultText(result)
		t.Logf("Project creation result: %s", contentText)
		// Extract project ID from text content (since it's text, not JSON)
		// Format: "✓ Proje oluşturuldu: Test Projesi (ID: project-id)"
		projectID := extractProjectIDFromText(contentText)
		t.Logf("Extracted project ID: %s", projectID)
		require.NotEmpty(t, projectID, "Project ID should be extracted from result")

		// 2. Set active project
		result = callTool(t, handlers, "aktif_proje", map[string]interface{}{
			"action":     "set",
			"project_id": projectID,
		})
		assert.False(t, result.IsError)

		// 3. Show active project
		result = callTool(t, handlers, "aktif_proje_goster", map[string]interface{}{})
		assert.False(t, result.IsError)
		assert.Contains(t, getResultText(result), "Test Projesi")

		// 4. Create tasks with various parameters (using templates)
		taskParams := []map[string]interface{}{
			{
				"title":     "İlk Görev",
				"topic":     "Integration Testing",
				"purpose":   "Test the integration workflow",
				"questions": "Does the integration work correctly?",
				"criteria":  "All tests must pass",
				"priority":  constants.PriorityHigh,
				"due_date":  "2025-12-31",
				"tags":      "test,integration",
			},
			{
				"title":     "İkinci Görev",
				"topic":     "Secondary Testing",
				"purpose":   "Test secondary functionality",
				"questions": "Does secondary functionality work?",
				"criteria":  "Secondary tests must pass",
				"priority":  constants.PriorityLow,
				"tags":      "test,secondary",
			},
		}

		var taskIDs []string
		for i, params := range taskParams {
			result = callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
				constants.ParamTemplateID: templateID,
				constants.ParamValues:     params,
			})
			if result.IsError {
				t.Logf("Task %d creation failed: %v", i+1, getResultText(result))
			}
			assert.False(t, result.IsError, "Task %d creation failed", i+1)

			// Extract task ID from text content
			contentText := getResultText(result)
			taskID := extractTaskIDFromText(contentText)
			require.NotEmpty(t, taskID, "Task ID should be extracted from result")
			taskIDs = append(taskIDs, taskID)
		}

		// 5. List all tasks
		result = callTool(t, handlers, "gorev_listele", map[string]interface{}{})
		assert.False(t, result.IsError)
		listContentText := getResultText(result)
		assert.Contains(t, listContentText, "Integration Testing")
		assert.Contains(t, listContentText, "Secondary Testing")

		// 6. List tasks by status
		result = callTool(t, handlers, "gorev_listele", map[string]interface{}{
			"status": constants.TaskStatusPending,
		})
		assert.False(t, result.IsError)

		// 7. List tasks with filters
		result = callTool(t, handlers, "gorev_listele", map[string]interface{}{
			"filter": "urgent",
		})
		assert.False(t, result.IsError)

		// 8. Get task details
		result = callTool(t, handlers, "gorev_detay", map[string]interface{}{
			"id": taskIDs[0],
		})
		assert.False(t, result.IsError)
		assert.Contains(t, getResultText(result), "Integration Testing")

		// 9. Update task status
		result = callTool(t, handlers, "gorev_guncelle", map[string]interface{}{
			"id":     taskIDs[0],
			"status": constants.TaskStatusInProgress,
		})
		assert.False(t, result.IsError)

		// 10. Edit task properties
		result = callTool(t, handlers, "gorev_duzenle", map[string]interface{}{
			"id":       taskIDs[1],
			"title":    "Secondary Testing (Updated)",
			"priority": constants.PriorityHigh,
		})
		assert.False(t, result.IsError)

		// 11. Add task dependency
		result = callTool(t, handlers, "gorev_bagimlilik_ekle", map[string]interface{}{
			"source_id":       taskIDs[1],
			"target_id":       taskIDs[0],
			"connection_type": constants.DependencyTypeDependsOn,
		})
		if result.IsError {
			t.Logf("Dependency creation failed: %v", getResultText(result))
		}
		assert.False(t, result.IsError)

		// 12. List project tasks
		result = callTool(t, handlers, "proje_gorevleri", map[string]interface{}{
			"project_id": projectID,
		})
		assert.False(t, result.IsError)
		assert.Contains(t, getResultText(result), "Integration Testing")

		// 13. List all projects
		result = callTool(t, handlers, "proje_listele", map[string]interface{}{})
		assert.False(t, result.IsError)
		assert.Contains(t, getResultText(result), "Test Projesi")

		// 14. Show summary
		result = callTool(t, handlers, "ozet_goster", map[string]interface{}{})
		assert.False(t, result.IsError)
		assert.Contains(t, getResultText(result), "Toplam")

		// 15. List templates
		result = callTool(t, handlers, "template_listele", map[string]interface{}{})
		assert.False(t, result.IsError)

		// 16. Create task from template (if templates exist)
		// Note: This might not work if default templates aren't created

		// 17. Remove active project
		result = callTool(t, handlers, "aktif_proje_kaldir", map[string]interface{}{})
		assert.False(t, result.IsError)

		// 18. Delete tasks (clean up)
		for i, taskID := range taskIDs {
			result = callTool(t, handlers, "gorev_sil", map[string]interface{}{
				"id":      taskID,
				"confirm": true,
			})
			assert.False(t, result.IsError, "Failed to delete task %d: %s", i+1, getResultText(result))
		}
	})
}

func TestMCPHandlers_ErrorHandling(t *testing.T) {
	_, handlers, cleanup := setupTestEnvironment(t)
	defer cleanup()

	t.Run("Invalid Parameters", func(t *testing.T) {
		testCases := []struct {
			name    string
			tool    string
			params  map[string]interface{}
			wantErr bool
		}{
			{
				name:    "gorev_olustur - missing baslik",
				tool:    "gorev_olustur",
				params:  map[string]interface{}{},
				wantErr: true,
			},
			{
				name:    "gorev_olustur - empty baslik",
				tool:    "gorev_olustur",
				params:  map[string]interface{}{"title": ""},
				wantErr: true,
			},
			{
				name:    "gorev_detay - missing id",
				tool:    "gorev_detay",
				params:  map[string]interface{}{},
				wantErr: true,
			},
			{
				name:    "gorev_detay - non-existent id",
				tool:    "gorev_detay",
				params:  map[string]interface{}{"id": "non-existent"},
				wantErr: true,
			},
			{
				name:    "gorev_guncelle - invalid status",
				tool:    "gorev_guncelle",
				params:  map[string]interface{}{"id": "test", "status": "invalid"},
				wantErr: true,
			},
			{
				name:    "proje_olustur - missing name",
				tool:    "proje_olustur",
				params:  map[string]interface{}{},
				wantErr: true,
			},
			{
				name:    "gorev_sil - wrong confirmation",
				tool:    "gorev_sil",
				params:  map[string]interface{}{"id": "test", "confirm": false},
				wantErr: true,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				result := callTool(t, handlers, tc.tool, tc.params)
				if tc.wantErr {
					if !result.IsError {
						t.Logf("Expected error but got success. Result: %+v", result)
					}
					assert.True(t, result.IsError, "Expected error for %s", tc.name)
				} else {
					assert.False(t, result.IsError, "Unexpected error for %s", tc.name)
				}
			})
		}
	})
}

// TestMCPHandlers_TemplateIntegration runs the template operations one after the
// other in one workspace: the templates are listed, listed by their category, and a
// task is created from one of them, by its alias and with every required field
func TestMCPHandlers_TemplateIntegration(t *testing.T) {
	h := schemaEnvironment(t).Handlers

	// 1. List the templates
	list := answersText(t, h.TemplateListele, map[string]interface{}{})
	assert.Contains(t, list, "#### Bug Report")
	assert.Contains(t, list, "#### Feature Request")

	// 2. List the templates of one category: the technical ones, without the feature request
	technical := answersText(t, h.TemplateListele, map[string]interface{}{constants.ParamCategory: "Technical"})
	assert.Contains(t, technical, "#### Bug Report")
	assert.NotContains(t, technical, "#### Feature Request")

	// 3. Create a task from the bug template
	created := answersText(t, h.TemplatedenGorevOlustur, map[string]interface{}{
		constants.ParamTemplateID: "bug",
		constants.ParamValues: map[string]interface{}{
			"title":       "Login button does nothing",
			"description": "Clicking the login button has no effect",
			"module":      "auth",
			"environment": "production",
			"steps":       "Open the login page and click the button",
			"expected":    "The user is taken to the home page",
			"actual":      "Nothing happens",
			"priority":    constants.PriorityHigh,
		},
	})
	id := extractTaskIDFromText(created)
	require.NotEmpty(t, id, created)

	// The task exists, titled and described by the template, in the active project
	detail := answersText(t, h.GorevDetay, map[string]interface{}{"id": id})
	assert.Contains(t, detail, "# 🐛 [auth] Login button does nothing")
	assert.Contains(t, detail, "## 🐛 Bug Description\nClicking the login button has no effect")
	assert.Contains(t, detail, "**Project:** Schema tests")
	assert.Contains(t, detail, "**Priority:** "+constants.PriorityHigh)
}

func TestMCPHandlers_ProjectManagement(t *testing.T) {
	// Setup test environment with templates
	config := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     false, // Use temp file
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: true, // Initialize default templates
		InitializeI18n:  true,
	}

	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	veriYonetici := isYonetici.VeriYonetici()
	handlers := YeniHandlers(isYonetici)

	// Get the first available template
	templates, err := veriYonetici.TemplateListele(context.Background(), "")
	require.NoError(t, err)
	require.NotEmpty(t, templates)
	templateID := templates[0].ID

	t.Run("Project Lifecycle", func(t *testing.T) {
		// Create multiple projects
		projects := []map[string]interface{}{
			{"name": "Proje A", "definition": "İlk test projesi"},
			{"name": "Proje B", "definition": "İkinci test projesi"},
		}

		var projectIDs []string
		for _, proj := range projects {
			result := callTool(t, handlers, "proje_olustur", proj)
			assert.False(t, result.IsError)

			contentText := getResultText(result)
			projectID := extractProjectIDFromText(contentText)
			require.NotEmpty(t, projectID)
			projectIDs = append(projectIDs, projectID)
		}

		// List all projects
		result := callTool(t, handlers, "proje_listele", map[string]interface{}{})
		assert.False(t, result.IsError)
		contentText := getResultText(result)
		assert.Contains(t, contentText, "Proje A")
		assert.Contains(t, contentText, "Proje B")

		// Set active project
		result = callTool(t, handlers, "aktif_proje", map[string]interface{}{
			"action":     "set",
			"project_id": projectIDs[0],
		})
		assert.False(t, result.IsError)

		// Create tasks in the active project
		result = callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamTemplateID: templateID,
			constants.ParamValues: map[string]interface{}{
				"title":     "Proje A Görevi",
				"topic":     "Project A Research",
				"purpose":   "Test project A functionality",
				"questions": "Does project A work correctly?",
				"criteria":  "All project A tests must pass",
				"priority":  constants.PriorityMedium,
			},
		})
		assert.False(t, result.IsError)

		// Get project tasks
		result = callTool(t, handlers, "proje_gorevleri", map[string]interface{}{
			"project_id": projectIDs[0],
		})
		assert.False(t, result.IsError)
		assert.Contains(t, getResultText(result), "Project A Research")

		// Switch active project
		result = callTool(t, handlers, "aktif_proje", map[string]interface{}{
			"action":     "set",
			"project_id": projectIDs[1],
		})
		assert.False(t, result.IsError)

		// Verify active project changed
		result = callTool(t, handlers, "aktif_proje_goster", map[string]interface{}{})
		assert.False(t, result.IsError)
		assert.Contains(t, getResultText(result), "Proje B")

		// Remove active project
		result = callTool(t, handlers, "aktif_proje_kaldir", map[string]interface{}{})
		assert.False(t, result.IsError)

		// Verify no active project
		result = callTool(t, handlers, "aktif_proje_goster", map[string]interface{}{})
		assert.False(t, result.IsError)
		assert.Contains(t, getResultText(result), "aktif proje")
	})
}

func TestMCPHandlers_TaskDependencies(t *testing.T) {
	// Setup test environment with templates
	config := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     false, // Use temp file
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: true, // Initialize default templates
		InitializeI18n:  true,
	}

	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	veriYonetici := isYonetici.VeriYonetici()

	// Create and set active project
	proje := &gorev.Proje{
		ID:         constants.TestProjectIDDep,
		Name:       "Test Dependency Project",
		Definition: "Test project for dependencies",
	}
	err := veriYonetici.ProjeKaydet(context.Background(), proje)
	require.NoError(t, err)
	err = veriYonetici.AktifProjeAyarla(context.Background(), proje.ID)
	require.NoError(t, err)

	handlers := YeniHandlers(isYonetici)

	// Get the first available template
	templates, err := veriYonetici.TemplateListele(context.Background(), "")
	require.NoError(t, err)
	require.NotEmpty(t, templates)
	templateID := templates[0].ID

	t.Run("Task Dependencies", func(t *testing.T) {
		// Create tasks
		tasks := []map[string]interface{}{
			{
				"title":     "Görev 1",
				"topic":     "Task 1 Research",
				"purpose":   "Complete task 1",
				"questions": "Is task 1 complete?",
				"criteria":  "Task 1 criteria",
				"priority":  constants.PriorityHigh,
			},
			{
				"title":     "Görev 2",
				"topic":     "Task 2 Research",
				"purpose":   "Complete task 2",
				"questions": "Is task 2 complete?",
				"criteria":  "Task 2 criteria",
				"priority":  constants.PriorityMedium,
			},
			{
				"title":     "Görev 3",
				"topic":     "Task 3 Research",
				"purpose":   "Complete task 3",
				"questions": "Is task 3 complete?",
				"criteria":  "Task 3 criteria",
				"priority":  constants.PriorityLow,
			},
		}
		var taskIDs []string

		for _, taskData := range tasks {
			result := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
				constants.ParamTemplateID: templateID,
				constants.ParamValues:     taskData,
			})
			assert.False(t, result.IsError)

			contentText := getResultText(result)
			taskID := extractTaskIDFromText(contentText)
			require.NotEmpty(t, taskID)
			taskIDs = append(taskIDs, taskID)
		}

		// Task 3 waits for Task 1 and Task 2: the source of a link is done first, the
		// target waits for it
		links := []map[string]interface{}{
			{constants.ParamSourceID: taskIDs[0], constants.ParamTargetID: taskIDs[2], constants.ParamConnectionType: constants.DependencyTypeDependsOn},
			{constants.ParamSourceID: taskIDs[1], constants.ParamTargetID: taskIDs[2], constants.ParamConnectionType: constants.DependencyTypeDependsOn},
		}
		for _, link := range links {
			result := callTool(t, handlers, "gorev_bagimlilik_ekle", link)
			assert.False(t, result.IsError)
		}

		start := func(i int) *mcp.CallToolResult {
			return callTool(t, handlers, "gorev_guncelle", map[string]interface{}{
				constants.ParamID:     taskIDs[i],
				constants.ParamStatus: constants.TaskStatusInProgress,
			})
		}
		complete := func(i int) {
			result := callTool(t, handlers, "gorev_guncelle", map[string]interface{}{
				constants.ParamID:     taskIDs[i],
				constants.ParamStatus: constants.TaskStatusCompleted,
			})
			require.False(t, result.IsError, getResultText(result))
		}
		detail := func(i int) string {
			result := callTool(t, handlers, "gorev_detay", map[string]interface{}{constants.ParamID: taskIDs[i]})
			require.False(t, result.IsError)
			return getResultText(result)
		}

		// Task 3 cannot start while Task 1 and Task 2 are not completed, and the
		// refusal names them
		result := start(2)
		require.True(t, result.IsError, "a task that waits for two tasks cannot start")
		refusal := getResultText(result)
		assert.Contains(t, refusal, "Task 1 Research")
		assert.Contains(t, refusal, "Task 2 Research")

		// Task 1 is the source of its link: nothing holds it back
		complete(0)

		result = start(2)
		require.True(t, result.IsError, "a task that waits for one task cannot start")
		refusal = getResultText(result)
		assert.Contains(t, refusal, "Task 2 Research")
		assert.NotContains(t, refusal, "Task 1 Research")

		complete(1)
		assert.False(t, start(2).IsError, "nothing waits any more: the task starts")

		// The details of a task name the tasks it waits for and the tasks waiting for it
		third := detail(2)
		assert.Contains(t, third, i18n.T("headers.waitingTasks"))
		assert.Contains(t, third, "Task 1 Research")
		assert.Contains(t, third, "Task 2 Research")
		first := detail(0)
		assert.Contains(t, first, i18n.T("headers.dependentTasks"))
		assert.Contains(t, first, "Task 3 Research")
	})
}

// Performance and stress testing
func TestMCPHandlers_Performance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// Setup test environment with templates
	config := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     false, // Use temp file for performance testing
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: true, // Initialize default templates
		InitializeI18n:  true,
	}

	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	veriYonetici := isYonetici.VeriYonetici()

	// Create and set active project
	proje := &gorev.Proje{
		ID:         constants.TestProjectIDPerf,
		Name:       "Test Performance Project",
		Definition: "Test project for performance testing",
	}
	err := veriYonetici.ProjeKaydet(context.Background(), proje)
	require.NoError(t, err)
	err = veriYonetici.AktifProjeAyarla(context.Background(), proje.ID)
	require.NoError(t, err)

	handlers := YeniHandlers(isYonetici)

	// Get the first available template
	templates, err := veriYonetici.TemplateListele(context.Background(), "")
	require.NoError(t, err)
	require.NotEmpty(t, templates)
	templateID := templates[0].ID

	t.Run("Bulk Operations", func(t *testing.T) {
		// Create multiple tasks quickly
		taskCount := 100
		start := time.Now()

		for i := 0; i < taskCount; i++ {
			result := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
				constants.ParamTemplateID: templateID,
				constants.ParamValues: map[string]interface{}{
					"title":     fmt.Sprintf("Performance Test Task %d", i),
					"topic":     "Performance Testing",
					"purpose":   "Test system performance",
					"questions": "How fast can we create tasks?",
					"criteria":  "Speed and accuracy",
					"priority":  constants.PriorityMedium,
				},
			})
			if result.IsError {
				t.Logf("Task creation failed: %v", getResultText(result))
			}
			assert.False(t, result.IsError)
		}

		createDuration := time.Since(start)
		t.Logf("Created %d tasks in %v (avg: %v per task)", taskCount, createDuration, createDuration/time.Duration(taskCount))

		// List all tasks
		start = time.Now()
		result := callTool(t, handlers, "gorev_listele", map[string]interface{}{})
		assert.False(t, result.IsError)
		listDuration := time.Since(start)
		t.Logf("Listed %d tasks in %v", taskCount, listDuration)

		// The budgets are a coarse guard against a gross regression, not a benchmark:
		// they leave room for a machine that is busy with other work. The race detector
		// slows the instrumented code down many times over, so they are scaled accordingly.
		createBudget, listBudget := 10*time.Second, time.Second
		if testinghelpers.RaceDetectorEnabled {
			createBudget, listBudget = 100*time.Second, 10*time.Second
		}
		assert.Less(t, createDuration, createBudget, "Task creation took too long")
		assert.Less(t, listDuration, listBudget, "Task listing took too long")
	})
}

// TestTemplateHandlers tests all template-related MCP handlers
func TestTemplateHandlers(t *testing.T) {
	// Initialize i18n system for tests
	if !i18n.IsInitialized() {
		err := i18n.Initialize()
		if err != nil {
			t.Logf("Warning: i18n initialization failed: %v", err)
		}
	}
	t.Run("List Templates Empty", func(t *testing.T) {
		// Create fresh database without templates
		config := &testinghelpers.TestDatabaseConfig{
			UseMemoryDB:     false,
			UseTempFile:     true,
			MigrationsPath:  constants.TestMigrationsPath,
			CreateTemplates: false, // Don't initialize default templates
			InitializeI18n:  true,
		}

		isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
		defer cleanup()

		handlers := YeniHandlers(isYonetici)

		// List templates when none exist
		result := callTool(t, handlers, "template_listele", map[string]interface{}{})
		assert.False(t, result.IsError)

		text := getResultText(result)
		// The test environment might have default templates from migration
		// So we check if we get a valid response structure
		if !strings.Contains(text, "Henüz template bulunmuyor") {
			assert.Contains(t, text, "## 📋 Görev Template'leri")
		}
	})

	t.Run("Initialize Default Templates", func(t *testing.T) {
		// Initialize default templates through helper
		config := &testinghelpers.TestDatabaseConfig{
			UseMemoryDB:     false,
			UseTempFile:     true,
			MigrationsPath:  constants.TestMigrationsPath,
			CreateTemplates: true, // Initialize default templates
			InitializeI18n:  true,
		}

		isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
		defer cleanup()

		handlers := YeniHandlers(isYonetici)

		// List all templates
		result := callTool(t, handlers, "template_listele", map[string]interface{}{})
		assert.False(t, result.IsError)

		text := getResultText(result)
		assert.Contains(t, text, "## 📋 Görev Template'leri")
		assert.Contains(t, text, "Bug Raporu")
		assert.Contains(t, text, "Özellik İsteği")
		assert.Contains(t, text, "Teknik Borç")
		assert.Contains(t, text, "Araştırma Görevi")
		assert.Contains(t, text, "### Teknik")
		assert.Contains(t, text, "### Özellik")
		assert.Contains(t, text, "### Araştırma")
	})

	t.Run("List Templates By Category", func(t *testing.T) {
		// Setup with default templates
		config := &testinghelpers.TestDatabaseConfig{
			UseMemoryDB:     false,
			UseTempFile:     true,
			MigrationsPath:  constants.TestMigrationsPath,
			CreateTemplates: true, // Initialize default templates
			InitializeI18n:  true,
		}

		isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
		defer cleanup()

		handlers := YeniHandlers(isYonetici)

		// List only "Teknik" category templates
		result := callTool(t, handlers, "template_listele", map[string]interface{}{
			"category": "Teknik",
		})
		assert.False(t, result.IsError)

		text := getResultText(result)
		assert.Contains(t, text, "Bug Raporu")
		assert.Contains(t, text, "Teknik Borç")
		assert.NotContains(t, text, "Özellik İsteği")
		assert.NotContains(t, text, "Araştırma Görevi")
	})

	t.Run("Create Task From Template - Bug Report", func(t *testing.T) {
		// Setup with default templates
		config := &testinghelpers.TestDatabaseConfig{
			UseMemoryDB:     false,
			UseTempFile:     true,
			MigrationsPath:  constants.TestMigrationsPath,
			CreateTemplates: true, // Initialize default templates
			InitializeI18n:  true,
		}

		isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
		defer cleanup()

		veriYonetici := isYonetici.VeriYonetici()

		// Create and set active project
		proje := &gorev.Proje{
			ID:         constants.TestProjectIDBug,
			Name:       "Test Bug Project",
			Definition: "Test project for bug reports",
		}
		err := veriYonetici.ProjeKaydet(context.Background(), proje)
		require.NoError(t, err)
		err = veriYonetici.AktifProjeAyarla(context.Background(), proje.ID)
		require.NoError(t, err)

		// Get bug report template ID
		templates, err := veriYonetici.TemplateListele(context.Background(), "Teknik")
		require.NoError(t, err)

		var bugTemplateID string
		for _, tmpl := range templates {
			if tmpl.Name == "Bug Raporu" {
				bugTemplateID = tmpl.ID
				break
			}
		}
		require.NotEmpty(t, bugTemplateID)

		handlers := YeniHandlers(isYonetici)

		// Create task from bug report template
		result := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamTemplateID: bugTemplateID,
			constants.ParamValues: map[string]interface{}{
				"title":       "Login button not working",
				"description": "Users can't log in when clicking the login button",
				"module":      "Authentication",
				"environment": "production",
				"steps":       "1. Go to login page\n2. Enter credentials\n3. Click login button",
				"expected":    "User should be logged in and redirected to dashboard",
				"actual":      "Nothing happens when clicking the button",
				"attachments": "console-error.png",
				"solution":    "Check event handler binding",
				"priority":    constants.PriorityHigh,
				"tags":        "bug,urgent,auth",
			},
		})
		assert.False(t, result.IsError)

		text := getResultText(result)
		assert.Contains(t, text, "✓ Template kullanılarak görev oluşturuldu")
		assert.Contains(t, text, "🐛 [Authentication] Login button not working")

		// Extract task ID and verify details
		taskID := extractTaskIDFromText(text)
		require.NotEmpty(t, taskID)

		// Get task details
		detailResult := callTool(t, handlers, "gorev_detay", map[string]interface{}{
			"id": taskID,
		})
		assert.False(t, detailResult.IsError)

		detailText := getResultText(detailResult)
		assert.Contains(t, detailText, "## 🐛 Hata Açıklaması")
		assert.Contains(t, detailText, "Users can't log in when clicking the login button")
		assert.Contains(t, detailText, "**Modül/Bileşen:** Authentication")
		assert.Contains(t, detailText, "**Ortam:** production")
		assert.Contains(t, detailText, "## 🔄 Tekrar Üretme Adımları")
		assert.Contains(t, detailText, "1. Go to login page")
		assert.Contains(t, detailText, "## ✅ Beklenen Davranış")
		assert.Contains(t, detailText, "User should be logged in and redirected to dashboard")
		assert.Contains(t, detailText, "## ❌ Mevcut Davranış")
		assert.Contains(t, detailText, "Nothing happens when clicking the button")
		assert.Contains(t, detailText, "## 📸 Ekran Görüntüleri/Loglar")
		assert.Contains(t, detailText, "console-error.png")
		assert.Contains(t, detailText, "## 🔧 Olası Çözüm")
		assert.Contains(t, detailText, "Check event handler binding")
		assert.Contains(t, detailText, "## 📊 Öncelik: yuksek")
		assert.Contains(t, detailText, "## 🏷️ Tags: bug,urgent,auth")
		assert.Contains(t, detailText, "bug")
		assert.Contains(t, detailText, "urgent")
		assert.Contains(t, detailText, "auth")
	})

	t.Run("Create Task From Template - Missing Required Fields", func(t *testing.T) {
		// Setup with default templates
		config := &testinghelpers.TestDatabaseConfig{
			UseMemoryDB:     false,
			UseTempFile:     true,
			MigrationsPath:  constants.TestMigrationsPath,
			CreateTemplates: true, // Initialize default templates
			InitializeI18n:  true,
		}

		isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
		defer cleanup()

		veriYonetici := isYonetici.VeriYonetici()

		// Get bug report template ID
		templates, err := veriYonetici.TemplateListele(context.Background(), "Teknik")
		require.NoError(t, err)

		var bugTemplateID string
		for _, tmpl := range templates {
			if tmpl.Name == "Bug Raporu" {
				bugTemplateID = tmpl.ID
				break
			}
		}
		require.NotEmpty(t, bugTemplateID)

		handlers := YeniHandlers(isYonetici)

		// Try to create task without required fields
		result := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamTemplateID: bugTemplateID,
			constants.ParamValues: map[string]interface{}{
				"title": "Test bug",
				// Missing required fields: description, modul, ortam, adimlar, beklenen, mevcut, oncelik
			},
		})
		assert.True(t, result.IsError)

		text := getResultText(result)
		assert.Contains(t, text, "Zorunlu alanlar eksik")
	})

	t.Run("Create Task From Template - Invalid Template ID", func(t *testing.T) {
		// Setup fresh handlers
		_, handlers, cleanup := setupTestEnvironment(t)
		defer cleanup()

		// Try to create task with non-existent template
		result := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamTemplateID: constants.TestTemplateNonExistent,
			constants.ParamValues: map[string]interface{}{
				"title": "Test task",
			},
		})
		assert.True(t, result.IsError)

		text := getResultText(result)
		assert.Contains(t, text, "template bulunamadı")
	})

	t.Run("Create Task From Template - Feature Request", func(t *testing.T) {
		// Setup with default templates
		config := &testinghelpers.TestDatabaseConfig{
			UseMemoryDB:     false,
			UseTempFile:     true,
			MigrationsPath:  constants.TestMigrationsPath,
			CreateTemplates: true, // Initialize default templates
			InitializeI18n:  true,
		}

		isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
		defer cleanup()

		veriYonetici := isYonetici.VeriYonetici()

		// Get feature request template ID
		templates, err := veriYonetici.TemplateListele(context.Background(), "Özellik")
		require.NoError(t, err)

		var featureTemplateID string
		for _, tmpl := range templates {
			if tmpl.Name == "Özellik İsteği" {
				featureTemplateID = tmpl.ID
				break
			}
		}
		require.NotEmpty(t, featureTemplateID)

		handlers := YeniHandlers(isYonetici)

		// Create a project for the feature
		projectResult := callTool(t, handlers, "proje_olustur", map[string]interface{}{
			"name":       "Mobile App",
			"definition": "Mobile application project",
		})
		assert.False(t, projectResult.IsError)

		// Get project ID and set as active
		projectID := extractProjectIDFromText(getResultText(projectResult))
		require.NotEmpty(t, projectID)

		activeResult := callTool(t, handlers, "aktif_proje_ayarla", map[string]interface{}{
			"project_id": projectID,
		})
		assert.False(t, activeResult.IsError)

		// Create task from feature request template
		result := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamTemplateID: featureTemplateID,
			constants.ParamValues: map[string]interface{}{
				"title":       "Dark mode support",
				"description": "Add dark mode theme to the mobile app",
				"purpose":     "Improve user experience in low-light conditions and save battery",
				"users":       "All mobile app users",
				"criteria":    "- Theme toggle in settings\n- Persistent preference\n- Smooth transition",
				"ui_ux":       "Material Design 3 dark theme guidelines",
				"ilgili":      "Settings module, Theme manager",
				"efor":        constants.PriorityMedium,
				"priority":    constants.PriorityMedium,
				"tags":        "özellik,ui,mobile",
				"project_id":  projectID,
				"due_date":    "2025-08-15",
			},
		})
		assert.False(t, result.IsError)

		text := getResultText(result)
		assert.Contains(t, text, "✓ Template kullanılarak görev oluşturuldu")
		assert.Contains(t, text, "✨ Dark mode support")

		// Verify task was created with correct project
		taskID := extractTaskIDFromText(text)
		detailResult := callTool(t, handlers, "gorev_detay", map[string]interface{}{
			"id": taskID,
		})

		detailText := getResultText(detailResult)
		assert.Contains(t, detailText, "Mobile App")
		assert.Contains(t, detailText, "2025-08-15")
	})

	t.Run("Create Task From Template - Technical Debt", func(t *testing.T) {
		// Setup with default templates
		config := &testinghelpers.TestDatabaseConfig{
			UseMemoryDB:     false,
			UseTempFile:     true,
			MigrationsPath:  constants.TestMigrationsPath,
			CreateTemplates: true, // Initialize default templates
			InitializeI18n:  true,
		}

		isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
		defer cleanup()

		veriYonetici := isYonetici.VeriYonetici()

		// Create and set active project
		proje := &gorev.Proje{
			ID:         constants.TestProjectIDTechDebt,
			Name:       "Test Tech Debt Project",
			Definition: "Test project for technical debt",
		}
		err := veriYonetici.ProjeKaydet(context.Background(), proje)
		require.NoError(t, err)
		err = veriYonetici.AktifProjeAyarla(context.Background(), proje.ID)
		require.NoError(t, err)

		// Get technical debt template ID
		templates, err := veriYonetici.TemplateListele(context.Background(), "Teknik")
		require.NoError(t, err)

		var techDebtTemplateID string
		for _, tmpl := range templates {
			if tmpl.Name == "Teknik Borç" {
				techDebtTemplateID = tmpl.ID
				break
			}
		}
		require.NotEmpty(t, techDebtTemplateID)

		handlers := YeniHandlers(isYonetici)

		// Create task from technical debt template
		// Note: Teknik Borç template uses Turkish field names
		result := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamTemplateID: techDebtTemplateID,
			constants.ParamValues: map[string]interface{}{
				"title":          "Database query optimization",
				"description":    "Optimize slow database queries in user listing",
				"alan":           "Backend/Database",
				"dosyalar":       "user_repository.go, user_queries.sql",
				"neden":          "Page load time exceeds 5 seconds for user list",
				"analiz":         "N+1 query problem, missing indexes",
				"cozum":          "Add composite indexes, use JOIN instead of multiple queries",
				"riskler":        "Potential data inconsistency during migration",
				"iyilestirmeler": constants.TestPerformanceImprovement,
				"sure":           "2-3 gün",
				"priority":       constants.PriorityHigh,
				"tags":           "teknik-borç,performance,database",
			},
		})
		assert.False(t, result.IsError)

		text := getResultText(result)
		assert.Contains(t, text, "✓ Template kullanılarak görev oluşturuldu")
		assert.Contains(t, text, "🔧 [Backend/Database] Database query optimization")

		// Verify task details
		taskID := extractTaskIDFromText(text)
		detailResult := callTool(t, handlers, "gorev_detay", map[string]interface{}{
			"id": taskID,
		})

		detailText := getResultText(detailResult)
		assert.Contains(t, detailText, "## 🔧 Teknik Borç Açıklaması")
		assert.Contains(t, detailText, "Optimize slow database queries")
		assert.Contains(t, detailText, "**Alan/Modül:** Backend/Database")
		assert.Contains(t, detailText, "**Dosyalar:** user_repository.go, user_queries.sql")
		assert.Contains(t, detailText, "## ⏱️ Tahmini Süre: 2-3 gün")
		assert.Contains(t, detailText, "performance")
		assert.Contains(t, detailText, "database")
	})

	t.Run("Template Field Validation", func(t *testing.T) {
		// Setup with default templates
		config := &testinghelpers.TestDatabaseConfig{
			UseMemoryDB:     false,
			UseTempFile:     true,
			MigrationsPath:  constants.TestMigrationsPath,
			CreateTemplates: true, // Initialize default templates
			InitializeI18n:  true,
		}

		isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
		defer cleanup()

		handlers := YeniHandlers(isYonetici)

		// List templates to verify field information
		result := callTool(t, handlers, "template_listele", map[string]interface{}{})
		assert.False(t, result.IsError)

		text := getResultText(result)

		// Verify field types and requirements are shown
		assert.Contains(t, text, "(text) *(zorunlu)*")
		assert.Contains(t, text, "(select) *(zorunlu)*")
		assert.Contains(t, text, "(date)")
		assert.Contains(t, text, "varsayılan: orta")
		assert.Contains(t, text, "seçenekler: development, staging, production")
		assert.Contains(t, text, "seçenekler: dusuk, orta, yuksek")
	})

	t.Run("Template Parameters Validation", func(t *testing.T) {
		// Setup fresh handlers
		_, handlers, cleanup := setupTestEnvironment(t)
		defer cleanup()

		// Test missing template_id
		result := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamValues: map[string]interface{}{
				"title": "Test",
			},
		})
		assert.True(t, result.IsError)
		assert.Contains(t, getResultText(result), "template_id parametresi gerekli")

		// Test missing degerler
		result = callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamTemplateID: constants.TestTemplateSomeID,
		})
		assert.True(t, result.IsError)
		assert.Contains(t, getResultText(result), "values parametresi gerekli")

		// Test wrong type for degerler
		result = callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamTemplateID: constants.TestTemplateSomeID,
			constants.ParamValues:     "not-an-object",
		})
		assert.True(t, result.IsError)
		assert.Contains(t, getResultText(result), "values parametresi gerekli ve obje tipinde olmalı")
	})
}

// TestTemplateConcurrency tests template operations under concurrent access
func TestTemplateConcurrency(t *testing.T) {
	// Setup with default templates
	config := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     false,
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: true, // Initialize default templates
		InitializeI18n:  true,
	}

	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	veriYonetici := isYonetici.VeriYonetici()

	// Create and set active project for template tests
	proje := &gorev.Proje{
		ID:         constants.TestProjectIDConcurrent,
		Name:       "Test Concurrent Project",
		Definition: "Test project for concurrent operations",
	}
	err := veriYonetici.ProjeKaydet(context.Background(), proje)
	require.NoError(t, err)
	err = veriYonetici.AktifProjeAyarla(context.Background(), proje.ID)
	require.NoError(t, err)

	// Get bug report template ID
	templates, err := veriYonetici.TemplateListele(context.Background(), "Teknik")
	require.NoError(t, err)

	var bugTemplateID string
	for _, tmpl := range templates {
		if tmpl.Name == "Bug Raporu" {
			bugTemplateID = tmpl.ID
			break
		}
	}
	require.NotEmpty(t, bugTemplateID)

	handlers := YeniHandlers(isYonetici)

	// Test concurrent task creation from template
	numGoroutines := 10
	done := make(chan bool, numGoroutines)
	errors := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			defer func() { done <- true }()

			result := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
				constants.ParamTemplateID: bugTemplateID,
				constants.ParamValues: map[string]interface{}{
					"title":       fmt.Sprintf("Concurrent Bug %d", index),
					"description": fmt.Sprintf("Bug description %d", index),
					"module":      "TestModule",
					"environment": "development",
					"steps":       "Test steps",
					"expected":    "Expected behavior",
					"actual":      "Current behavior",
					"priority":    constants.PriorityMedium,
					"tags":        "test,concurrent",
				},
			})
			if result.IsError {
				errors <- fmt.Errorf("task %d creation failed: %v", index, result.Content)
			}
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
	close(errors)

	// Check for any errors during task creation
	var createErrors []error
	for err := range errors {
		createErrors = append(createErrors, err)
	}
	if len(createErrors) > 0 {
		t.Logf("Task creation errors: %v", createErrors)
	}

	// Small delay to let SQLite finish all writes
	time.Sleep(100 * time.Millisecond)

	// Verify tasks were created (at least half should succeed due to SQLite contention)
	result := callTool(t, handlers, "gorev_listele", map[string]interface{}{})
	assert.False(t, result.IsError)

	text := getResultText(result)

	// Count how many tasks were successfully created
	successCount := 0
	for i := 0; i < numGoroutines; i++ {
		if strings.Contains(text, fmt.Sprintf("Concurrent Bug %d", i)) {
			successCount++
		}
	}

	// With SQLite WAL mode and busy timeout, we should get at least 50% success
	minExpectedSuccess := numGoroutines / 2
	assert.GreaterOrEqual(t, successCount, minExpectedSuccess,
		"Expected at least %d tasks to be created, but only %d succeeded", minExpectedSuccess, successCount)

	t.Logf("Successfully created %d out of %d concurrent tasks", successCount, numGoroutines)
}

// TestGorevOlusturDeprecated was removed in v0.11.1 - gorev_olustur completely removed

// TestTemplateMandatoryWorkflow tests the complete workflow with mandatory templates
func TestTemplateMandatoryWorkflow(t *testing.T) {
	// Setup with default templates
	config := &testinghelpers.TestDatabaseConfig{
		UseMemoryDB:     false,
		UseTempFile:     true,
		MigrationsPath:  constants.TestMigrationsPath,
		CreateTemplates: true, // Initialize default templates
		InitializeI18n:  true,
	}

	isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
	defer cleanup()

	handlers := YeniHandlers(isYonetici)

	// First, set up a project
	projectResult := callTool(t, handlers, "proje_olustur", map[string]interface{}{
		"name":       "Template Test Project",
		"definition": "Project for testing mandatory templates",
	})
	assert.False(t, projectResult.IsError)

	t.Run("Complete template workflow", func(t *testing.T) {
		// 1. List available templates
		templatesResult := callTool(t, handlers, "template_listele", map[string]interface{}{})
		assert.False(t, templatesResult.IsError)

		templatesText := getResultText(templatesResult)
		assert.Contains(t, templatesText, "Bug Raporu")
		assert.Contains(t, templatesText, "Özellik İsteği")
		assert.Contains(t, templatesText, "Teknik Borç")

		// Get Bug Raporu template ID
		templates, err := isYonetici.VeriYonetici().TemplateListele(context.Background(), "Teknik")
		require.NoError(t, err)

		var bugTemplateID string
		for _, tmpl := range templates {
			if tmpl.Name == "Bug Raporu" {
				bugTemplateID = tmpl.ID
				break
			}
		}
		require.NotEmpty(t, bugTemplateID)

		// Set an active project before creating tasks
		projectText := getResultText(projectResult)
		projectID := extractProjectIDFromText(projectText)
		require.NotEmpty(t, projectID)

		setActiveResult := callTool(t, handlers, "aktif_proje", map[string]interface{}{
			"action":     "set",
			"project_id": projectID,
		})
		assert.False(t, setActiveResult.IsError)

		// 2. Create task from bug report template
		taskResult := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamTemplateID: bugTemplateID,
			constants.ParamValues: map[string]interface{}{
				"title":       "Login API fails with 500 error",
				"description": "Users cannot login due to server error",
				"module":      "Authentication",
				"environment": "production",
				"steps":       "1. Go to login page\n2. Enter valid credentials\n3. Click login",
				"expected":    "User should be logged in successfully",
				"actual":      "Server returns 500 internal server error",
				"priority":    constants.PriorityHigh,
				"tags":        "bug,login,critical",
			},
		})
		assert.False(t, taskResult.IsError)

		taskText := getResultText(taskResult)
		assert.Contains(t, taskText, "Login API fails with 500 error")
		assert.Contains(t, taskText, "ID:")

		// 3. Verify gorev_olustur tool was removed (would return error via callTool helper)
		result := callTool(t, handlers, "gorev_olustur", map[string]interface{}{
			"title":       "This should fail",
			"description": "Old method",
			"priority":    constants.PriorityHigh,
		})
		assert.True(t, result.IsError)
		assert.Contains(t, getResultText(result), "removed")
	})

	t.Run("Template validation works", func(t *testing.T) {
		// Get Bug Raporu template ID
		templates, err := isYonetici.VeriYonetici().TemplateListele(context.Background(), "Teknik")
		require.NoError(t, err)

		var bugTemplateID string
		for _, tmpl := range templates {
			if tmpl.Name == "Bug Raporu" {
				bugTemplateID = tmpl.ID
				break
			}
		}
		require.NotEmpty(t, bugTemplateID)

		// Try to create task with missing required fields
		result := callTool(t, handlers, "templateden_gorev_olustur", map[string]interface{}{
			constants.ParamTemplateID: bugTemplateID,
			constants.ParamValues: map[string]interface{}{
				"title": "Incomplete bug report",
				// Missing required fields like modul, ortam, adimlar, etc.
			},
		})
		assert.True(t, result.IsError)
		errorText := getResultText(result)
		assert.Contains(t, errorText, "Zorunlu alanlar eksik")
	})
}
