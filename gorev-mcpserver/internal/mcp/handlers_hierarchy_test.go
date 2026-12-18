package mcp

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test for gorevHiyerarsiYazdirVeIsaretle
func TestGorevHiyerarsiYazdirVeIsaretle(t *testing.T) {
	_, handlers, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Create test tasks
	parentTask := &gorev.Gorev{
		ID:       "parent-123",
		Title:    "Parent Task",
		Status:   "beklemede",
		Priority: constants.PriorityHigh,
		ProjeID:  "proj-1",
	}

	childTask1 := &gorev.Gorev{
		ID:       "child-1",
		Title:    "Child 1",
		Status:   "devam_ediyor",
		Priority: constants.PriorityMedium,
		ProjeID:  "proj-1",
		ParentID: parentTask.ID,
	}

	childTask2 := &gorev.Gorev{
		ID:       "child-2",
		Title:    "Child 2",
		Status:   "tamamlandi",
		Priority: constants.PriorityLow,
		ProjeID:  "proj-1",
		ParentID: parentTask.ID,
	}

	grandchildTask := &gorev.Gorev{
		ID:       "grandchild-1",
		Title:    "Grandchild",
		Status:   "beklemede",
		Priority: constants.PriorityMedium,
		ProjeID:  "proj-1",
		ParentID: childTask1.ID,
	}

	gorevMap := map[string]*gorev.Gorev{
		parentTask.ID:     parentTask,
		childTask1.ID:     childTask1,
		childTask2.ID:     childTask2,
		grandchildTask.ID: grandchildTask,
	}

	tests := []struct {
		name              string
		gorev             *gorev.Gorev
		gorevMap          map[string]*gorev.Gorev
		seviye            int
		projeGoster       bool
		initialShownIDs   map[string]bool
		expectShownIDs    []string
		expectNotShownIDs []string
	}{
		{
			name:            "mark parent and all children",
			gorev:           parentTask,
			gorevMap:        gorevMap,
			seviye:          0,
			projeGoster:     true,
			initialShownIDs: make(map[string]bool),
			expectShownIDs: []string{
				parentTask.ID,
				childTask1.ID,
				childTask2.ID,
				grandchildTask.ID,
			},
		},
		{
			name:        "mark only specific subtree",
			gorev:       childTask1,
			gorevMap:    gorevMap,
			seviye:      1,
			projeGoster: false,
			initialShownIDs: map[string]bool{
				parentTask.ID: true, // Parent already shown
			},
			expectShownIDs: []string{
				childTask1.ID,
				grandchildTask.ID,
			},
			expectNotShownIDs: []string{
				childTask2.ID, // Sibling not shown
			},
		},
		{
			name:     "skip already shown tasks",
			gorev:    parentTask,
			gorevMap: gorevMap,
			seviye:   0,
			initialShownIDs: map[string]bool{
				parentTask.ID: true,
				childTask1.ID: true,
			},
			expectShownIDs: []string{
				childTask2.ID,     // Only unshown child
				grandchildTask.ID, // Grandchild of shown parent
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shownIDs := make(map[string]bool)
			for k, v := range tt.initialShownIDs {
				shownIDs[k] = v
			}

			result := handlers.gorevHiyerarsiYazdirVeIsaretle(context.Background(), "tr",
				tt.gorev,
				tt.gorevMap,
				tt.seviye,
				tt.projeGoster,
				shownIDs,
			)

			// Check that output contains task information
			assert.Contains(t, result, tt.gorev.Title)

			// Verify shown IDs
			for _, id := range tt.expectShownIDs {
				assert.True(t, shownIDs[id], "Expected %s to be marked as shown", id)
			}

			// Verify not shown IDs
			for _, id := range tt.expectNotShownIDs {
				assert.False(t, shownIDs[id], "Expected %s to NOT be marked as shown", id)
			}
		})
	}
}

// Test for gorevHiyerarsiYazdirInternal
func TestGorevHiyerarsiYazdirInternal(t *testing.T) {
	_, handlers, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Create a complex hierarchy
	rootTask := &gorev.Gorev{
		ID:                         "root-task",
		Title:                      "Root Task with Dependencies",
		Status:                     "devam_ediyor",
		Priority:                   constants.PriorityHigh,
		ProjeID:                    "proj-main",
		DependencyCount:            3,
		UncompletedDependencyCount: 2,
		Tags:                       []*gorev.Etiket{{Name: "important"}, {Name: "milestone"}},
	}

	completedChild := &gorev.Gorev{
		ID:       "completed-child",
		Title:    "Completed Subtask",
		Status:   "tamamlandi",
		Priority: constants.PriorityMedium,
		ProjeID:  "proj-main",
		ParentID: rootTask.ID,
		Tags:     []*gorev.Etiket{{Name: "done"}},
	}

	inProgressChild := &gorev.Gorev{
		ID:                         "progress-child",
		Title:                      "In Progress Subtask",
		Status:                     "devam_ediyor",
		Priority:                   constants.PriorityHigh,
		ProjeID:                    "proj-main",
		ParentID:                   rootTask.ID,
		DependencyCount:            1,
		UncompletedDependencyCount: 1,
	}

	deepChild := &gorev.Gorev{
		ID:       "deep-child",
		Title:    "Deep Nested Task",
		Status:   "beklemede",
		Priority: constants.PriorityLow,
		ProjeID:  "proj-main",
		ParentID: inProgressChild.ID,
	}

	gorevMap := map[string]*gorev.Gorev{
		rootTask.ID:        rootTask,
		completedChild.ID:  completedChild,
		inProgressChild.ID: inProgressChild,
		deepChild.ID:       deepChild,
	}

	tests := []struct {
		name            string
		gorev           *gorev.Gorev
		seviye          int
		projeGoster     bool
		expectPrefix    bool
		expectCompleted bool
		expectTags      bool
		expectDeps      bool
		expectChildren  int
	}{
		{
			name:            "root task with all features",
			gorev:           rootTask,
			seviye:          0,
			projeGoster:     true,
			expectPrefix:    false,
			expectCompleted: false,
			expectTags:      true,
			expectDeps:      true,
			expectChildren:  2,
		},
		{
			name:            "completed child task",
			gorev:           completedChild,
			seviye:          1,
			projeGoster:     false,
			expectPrefix:    true,
			expectCompleted: true,
			expectTags:      true,
			expectDeps:      false,
			expectChildren:  0,
		},
		{
			name:            "in-progress with dependencies",
			gorev:           inProgressChild,
			seviye:          1,
			projeGoster:     false,
			expectPrefix:    true,
			expectCompleted: false,
			expectTags:      false,
			expectDeps:      true,
			expectChildren:  1,
		},
		{
			name:            "deep nested task",
			gorev:           deepChild,
			seviye:          3,
			projeGoster:     true,
			expectPrefix:    true,
			expectCompleted: false,
			expectTags:      false,
			expectDeps:      false,
			expectChildren:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shownIDs := make(map[string]bool)
			result := handlers.gorevHiyerarsiYazdirInternal(context.Background(), "tr",
				tt.gorev,
				gorevMap,
				tt.seviye,
				tt.projeGoster,
				shownIDs,
			)

			// Check basic structure
			lines := strings.Split(result, "\n")
			assert.NotEmpty(t, lines)

			// Check indentation
			if tt.seviye > 0 {
				assert.True(t, strings.HasPrefix(lines[0], strings.Repeat("  ", tt.seviye)))
			}

			// Check prefix
			if tt.expectPrefix {
				assert.Contains(t, result, "└─")
			}

			// Check completed status format
			if tt.expectCompleted {
				assert.Contains(t, result, "(O)") // Completed format changed from ~~strikethrough~~
			}

			// Check tags
			if tt.expectTags && len(tt.gorev.Tags) > 0 {
				for _, tag := range tt.gorev.Tags {
					assert.Contains(t, result, tag.Name) // Use tag name, not struct
				}
			}

			// Check dependencies (format may have changed)
			if tt.expectDeps && tt.gorev.UncompletedDependencyCount > 0 {
				assert.Contains(t, result, "**Bekleyen:**") // Dependencies shown differently
			}

			// Check children count
			childCount := 0
			for _, line := range lines {
				if strings.Contains(line, "└─") && !strings.Contains(line, tt.gorev.Title) {
					childCount++
				}
			}
			// Note: This is approximate as children may have their own children
			if tt.expectChildren > 0 {
				assert.True(t, childCount >= tt.expectChildren)
			}
		})
	}
}

// Test pagination edge cases with hierarchy
func TestHierarchyWithPagination(t *testing.T) {
	_, handlers, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Initialize templates
	err := handlers.isYonetici.VeriYonetici().VarsayilanTemplateleriOlustur(context.Background())
	require.NoError(t, err)

	// Create a large hierarchy
	var taskIDs []string

	// Task creation requires an active project
	proje, err := handlers.isYonetici.ProjeOlustur(context.Background(), "Hierarchy Project", "Project for the pagination test")
	require.NoError(t, err)
	require.NoError(t, handlers.isYonetici.AktifProjeAyarla(context.Background(), proje.ID))

	// Create multiple root tasks from the feature template
	for i := 0; i < constants.TestIterationSmall; i++ {
		rootResult, err := handlers.TemplatedenGorevOlustur(map[string]interface{}{
			constants.ParamTemplateID: "feature",
			constants.ParamValues: map[string]interface{}{
				"title":       fmt.Sprintf("Root Task %d", i),
				"description": "Root task description",
				"purpose":     "Test pagination over a task hierarchy",
				"users":       "Test users",
				"criteria":    "Every created root is listed page by page",
				"priority":    constants.PriorityMedium,
			},
		})
		require.NoError(t, err)
		rootID := extractTaskIDFromText(getResultText(rootResult))
		require.NotEmpty(t, rootID, getResultText(rootResult))
		taskIDs = append(taskIDs, rootID)

		// Create subtasks for some roots
		if i%2 == 0 {
			for j := 0; j < 3; j++ {
				subResult, _ := handlers.GorevAltGorevOlustur(map[string]interface{}{
					"parent_id": rootID,
					"title":     fmt.Sprintf("Subtask %d-%d", i, j),
				})
				subID := extractTaskIDFromText(getResultText(subResult))

				// Create grandchildren for first subtask
				if j == 0 {
					for k := 0; k < 2; k++ {
						_, _ = handlers.GorevAltGorevOlustur(map[string]interface{}{
							"parent_id": subID,
							"title":     fmt.Sprintf("Grandchild %d-%d-%d", i, j, k),
						})
					}
				}
			}
		}
	}

	// Test listing with pagination: a page lists as many of the roots as fit between
	// its offset and its limit
	tests := []struct {
		name   string
		limit  int
		offset int
	}{
		{name: "first page", limit: 5, offset: 0},
		{name: "second page", limit: 5, offset: 5},
		{name: "page with subtasks", limit: 3, offset: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := handlers.GorevListele(map[string]interface{}{
				"limit":  float64(tt.limit),
				"offset": float64(tt.offset),
			})
			require.NoError(t, err)

			rootCount := 0
			for _, line := range strings.Split(getResultText(result), "\n") {
				if strings.Contains(line, "Root Task") {
					rootCount++
				}
			}

			assert.Equal(t, min(tt.limit, len(taskIDs)-tt.offset), rootCount)
		})
	}
}

// TestCircularDependencyPrevention pins that change_parent refuses to move a task
// under itself or under one of its own subtasks and leaves it where it was, while a
// move that closes no circle goes through
func TestCircularDependencyPrevention(t *testing.T) {
	h := schemaEnvironment(t).Handlers

	// A chain of four tasks, each the subtask of the one before it
	chain := []string{featureTask(t, h, featureTaskSpec{title: "Task 1"})}
	for _, title := range []string{"Task 2", "Task 3", "Task 4"} {
		created := answersText(t, h.GorevHierarchy, map[string]interface{}{
			"action": "create_subtask", "parent_id": chain[len(chain)-1], "title": title,
		})
		id := extractTaskIDFromText(created)
		require.NotEmpty(t, id, created)
		chain = append(chain, id)
	}
	task1, task2, task3, task4 := chain[0], chain[1], chain[2], chain[3]

	change := func(params map[string]interface{}) (*mcp.CallToolResult, error) {
		params["action"] = "change_parent"
		return h.GorevHierarchy(params)
	}

	t.Run("a task cannot move under itself", func(t *testing.T) {
		assert.Equal(t, "failed to update task: circular dependency detected",
			answersError(t, change, map[string]interface{}{"task_id": task1, "parent_id": task1}))
		assert.Empty(t, parentTitle(t, h, task1))
	})

	t.Run("nor under one of its own subtasks", func(t *testing.T) {
		for _, descendant := range []string{task2, task3, task4} {
			assert.Equal(t, "failed to update task: circular dependency detected",
				answersError(t, change, map[string]interface{}{"task_id": task1, "parent_id": descendant}), descendant)
			assert.Empty(t, parentTitle(t, h, task1))
		}
	})

	t.Run("the aliases of the first handler are checked the same way", func(t *testing.T) {
		assert.Equal(t, "failed to update task: circular dependency detected",
			answersError(t, change, map[string]interface{}{"gorev_id": task1, "new_parent_id": task3}))
		assert.Empty(t, parentTitle(t, h, task1))
	})

	t.Run("a move that closes no circle goes through", func(t *testing.T) {
		answersText(t, change, map[string]interface{}{"task_id": task3, "parent_id": task1})
		assert.Equal(t, sparkled("Task 1"), parentTitle(t, h, task3))
		answersText(t, change, map[string]interface{}{"task_id": task4, "parent_id": ""})
		assert.Empty(t, parentTitle(t, h, task4))
	})
}
