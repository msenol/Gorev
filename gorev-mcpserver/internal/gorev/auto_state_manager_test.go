package gorev

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// TestYeniAutoStateManager tests the AutoStateManager constructor
func TestYeniAutoStateManager(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)

	if asm == nil {
		t.Fatal("YeniAutoStateManager returned nil")
	}

	if asm.veriYonetici == nil {
		t.Error("veriYonetici not properly set")
	}

	if asm.inactivityTimer != 30*time.Minute {
		t.Errorf("Expected default inactivity timer to be 30 minutes, got %v", asm.inactivityTimer)
	}

	if asm.activeTimers == nil {
		t.Error("activeTimers map not initialized")
	}

	if len(asm.activeTimers) != 0 {
		t.Error("activeTimers should be empty initially")
	}

	if asm.aiContextManager != nil {
		t.Error("aiContextManager should be nil initially")
	}

	if asm.nlpProcessor == nil {
		t.Error("nlpProcessor should be initialized")
	}
}

// TestSetAIContextManager tests the SetAIContextManager function
func TestAutoStateManager_SetAIContextManager(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)
	acy := YeniAIContextYonetici(vy)

	// Initially should be nil
	if asm.aiContextManager != nil {
		t.Error("aiContextManager should be nil initially")
	}

	// Set the AI context manager
	asm.SetAIContextManager(acy)

	// Verify it was set
	if asm.aiContextManager == nil {
		t.Error("aiContextManager not set properly")
	}
	if asm.aiContextManager != acy {
		t.Error("aiContextManager does not match the set value")
	}
}

// TestAutoTransitionToInProgress tests automatic transition to in-progress
func TestAutoStateManager_AutoTransitionToInProgress(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)
	acy := YeniAIContextYonetici(vy)
	asm.SetAIContextManager(acy)

	// Create test tasks with different statuses
	pendingTask := &Gorev{
		ID:        "pending-task",
		Title:     "Pending Task",
		Status:    constants.TaskStatusPending,
		CreatedAt: time.Now(),
	}

	inProgressTask := &Gorev{
		ID:        "inprogress-task",
		Title:     "In Progress Task",
		Status:    constants.TaskStatusInProgress,
		CreatedAt: time.Now(),
	}

	completedTask := &Gorev{
		ID:        "completed-task",
		Title:     "Completed Task",
		Status:    constants.TaskStatusCompleted,
		CreatedAt: time.Now(),
	}

	vy.gorevler["pending-task"] = pendingTask
	vy.gorevler["inprogress-task"] = inProgressTask
	vy.gorevler["completed-task"] = completedTask

	testCases := []struct {
		name           string
		taskID         string
		expectedStatus string
		expectError    bool
		expectTimer    bool
		description    string
	}{
		{
			name:           "Transition pending to in-progress",
			taskID:         "pending-task",
			expectedStatus: constants.TaskStatusInProgress,
			expectError:    false,
			expectTimer:    true,
			description:    "Should transition pending task to in-progress and start timer",
		},
		{
			name:           "Skip transition - already in progress",
			taskID:         "inprogress-task",
			expectedStatus: constants.TaskStatusInProgress,
			expectError:    false,
			expectTimer:    false,
			description:    "Should skip transition for task already in progress",
		},
		{
			name:           "Skip transition - already completed",
			taskID:         "completed-task",
			expectedStatus: constants.TaskStatusCompleted,
			expectError:    false,
			expectTimer:    false,
			description:    "Should skip transition for completed task",
		},
		{
			name:        "Non-existent task",
			taskID:      "non-existent",
			expectError: true,
			description: "Should return error for non-existent task",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Clear any existing timers
			asm.Cleanup()

			// Reset task states for each test
			if tc.taskID == "pending-task" {
				pendingTask.Status = constants.TaskStatusPending
			}

			err := asm.AutoTransitionToInProgress(context.Background(), tc.taskID)

			if tc.expectError {
				if err == nil {
					t.Errorf("Expected error but got none for %s", tc.description)
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error for %s: %v", tc.description, err)
				return
			}

			// Check if task status was updated correctly
			if tc.expectedStatus != "" {
				task, exists := vy.gorevler[tc.taskID]
				if !exists {
					t.Errorf("Task not found: %s", tc.taskID)
					return
				}

				if task.Status != tc.expectedStatus {
					t.Errorf("Expected status %s, got %s for %s", tc.expectedStatus, task.Status, tc.description)
				}
			}

			// Check if timer was started
			if tc.expectTimer {
				if _, exists := asm.activeTimers[tc.taskID]; !exists {
					t.Errorf("Expected timer to be started for %s", tc.description)
				}
			} else {
				if _, exists := asm.activeTimers[tc.taskID]; exists {
					t.Errorf("Expected no timer to be started for %s", tc.description)
				}
			}
		})
	}
}

// TestAutoTransitionToPending tests automatic transition back to pending
func TestAutoStateManager_AutoTransitionToPending(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)
	acy := YeniAIContextYonetici(vy)
	asm.SetAIContextManager(acy)

	// Create test tasks
	inProgressTask := &Gorev{
		ID:        "inprogress-task",
		Title:     "In Progress Task",
		Status:    constants.TaskStatusInProgress,
		CreatedAt: time.Now(),
	}

	pendingTask := &Gorev{
		ID:        "pending-task",
		Title:     "Pending Task",
		Status:    constants.TaskStatusPending,
		CreatedAt: time.Now(),
	}

	completedTask := &Gorev{
		ID:        "completed-task",
		Title:     "Completed Task",
		Status:    constants.TaskStatusCompleted,
		CreatedAt: time.Now(),
	}

	vy.gorevler["inprogress-task"] = inProgressTask
	vy.gorevler["pending-task"] = pendingTask
	vy.gorevler["completed-task"] = completedTask

	// Add timers for some tasks
	asm.startInactivityTimer("inprogress-task")
	asm.startInactivityTimer("pending-task")

	testCases := []struct {
		name           string
		taskID         string
		expectedStatus string
		expectError    bool
		expectNoTimer  bool
		description    string
	}{
		{
			name:           "Transition in-progress to pending",
			taskID:         "inprogress-task",
			expectedStatus: constants.TaskStatusPending,
			expectError:    false,
			expectNoTimer:  true,
			description:    "Should transition in-progress task back to pending and clear timer",
		},
		{
			name:           "Skip transition - already pending",
			taskID:         "pending-task",
			expectedStatus: constants.TaskStatusPending,
			expectError:    false,
			expectNoTimer:  false, // Timer may or may not be cleared in this case
			description:    "Should skip transition for task already pending",
		},
		{
			name:           "Skip transition - completed task",
			taskID:         "completed-task",
			expectedStatus: constants.TaskStatusCompleted,
			expectError:    false,
			expectNoTimer:  false,
			description:    "Should skip transition for completed task",
		},
		{
			name:        "Non-existent task",
			taskID:      "non-existent",
			expectError: true,
			description: "Should return error for non-existent task",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Reset task states for each test
			if tc.taskID == "inprogress-task" {
				inProgressTask.Status = constants.TaskStatusInProgress
			}

			err := asm.AutoTransitionToPending(context.Background(), tc.taskID)

			if tc.expectError {
				if err == nil {
					t.Errorf("Expected error but got none for %s", tc.description)
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error for %s: %v", tc.description, err)
				return
			}

			// Check if task status was updated correctly
			if tc.expectedStatus != "" {
				task, exists := vy.gorevler[tc.taskID]
				if !exists {
					t.Errorf("Task not found: %s", tc.taskID)
					return
				}

				if task.Status != tc.expectedStatus {
					t.Errorf("Expected status %s, got %s for %s", tc.expectedStatus, task.Status, tc.description)
				}
			}

			// Check if timer was cleared
			if tc.expectNoTimer {
				if _, exists := asm.activeTimers[tc.taskID]; exists {
					t.Errorf("Expected timer to be cleared for %s", tc.description)
				}
			}
		})
	}
}

// TestOnTaskAccessed tests the OnTaskAccessed event handler
func TestAutoStateManager_OnTaskAccessed(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)

	// Create test task
	testTask := &Gorev{
		ID:        "test-task",
		Title:     "Test Task",
		Status:    constants.TaskStatusPending,
		CreatedAt: time.Now(),
	}
	vy.gorevler["test-task"] = testTask

	// Call OnTaskAccessed
	err := asm.OnTaskAccessed(context.Background(), "test-task")
	if err != nil {
		t.Errorf("OnTaskAccessed returned error: %v", err)
	}

	// Verify task was transitioned to in-progress
	if testTask.Status != constants.TaskStatusInProgress {
		t.Errorf("Expected task to be in progress, got %s", testTask.Status)
	}

	// Verify timer was started
	if _, exists := asm.activeTimers["test-task"]; !exists {
		t.Error("Expected timer to be started")
	}
}

// TestOnTaskCompleted tests the OnTaskCompleted event handler
func TestAutoStateManager_OnTaskCompleted(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)

	// Create test task
	testTask := &Gorev{
		ID:        "test-task",
		Title:     "Test Task",
		Status:    constants.TaskStatusCompleted,
		CreatedAt: time.Now(),
	}
	vy.gorevler["test-task"] = testTask

	// Start a timer first
	asm.startInactivityTimer("test-task")

	// Verify timer exists
	if _, exists := asm.activeTimers["test-task"]; !exists {
		t.Error("Expected timer to exist before OnTaskCompleted")
	}

	// Call OnTaskCompleted
	err := asm.OnTaskCompleted(context.Background(), "test-task")
	if err != nil {
		t.Errorf("OnTaskCompleted returned error: %v", err)
	}

	// Verify timer was cleared
	if _, exists := asm.activeTimers["test-task"]; exists {
		t.Error("Expected timer to be cleared after OnTaskCompleted")
	}
}

// TestInactivityConfiguration tests inactivity duration configuration
func TestAutoStateManager_InactivityConfiguration(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)

	// Test default duration
	defaultDuration := asm.GetInactivityDuration()
	if defaultDuration != 30*time.Minute {
		t.Errorf("Expected default duration to be 30 minutes, got %v", defaultDuration)
	}

	// Test setting custom duration
	customDuration := 15 * time.Minute
	asm.SetInactivityDuration(customDuration)

	newDuration := asm.GetInactivityDuration()
	if newDuration != customDuration {
		t.Errorf("Expected custom duration %v, got %v", customDuration, newDuration)
	}

	// Test with zero duration
	asm.SetInactivityDuration(0)
	zeroDuration := asm.GetInactivityDuration()
	if zeroDuration != 0 {
		t.Errorf("Expected zero duration, got %v", zeroDuration)
	}
}

// TestCleanup tests the cleanup functionality
func TestAutoStateManager_Cleanup(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)

	// Start multiple timers
	asm.startInactivityTimer("task-1")
	asm.startInactivityTimer("task-2")
	asm.startInactivityTimer("task-3")

	// Verify timers exist
	if len(asm.activeTimers) != 3 {
		t.Errorf("Expected 3 timers, got %d", len(asm.activeTimers))
	}

	// Call cleanup
	asm.Cleanup()

	// Verify all timers were cleared
	if len(asm.activeTimers) != 0 {
		t.Errorf("Expected 0 timers after cleanup, got %d", len(asm.activeTimers))
	}
}

// TestTimerManagement tests timer start/stop/reset functionality
func TestAutoStateManager_TimerManagement(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)

	taskID := "test-task"

	// Test starting timer
	asm.startInactivityTimer(taskID)
	if _, exists := asm.activeTimers[taskID]; !exists {
		t.Error("Expected timer to be started")
	}

	// Test clearing timer
	asm.clearInactivityTimer(taskID)
	if _, exists := asm.activeTimers[taskID]; exists {
		t.Error("Expected timer to be cleared")
	}

	// Test ScheduleInactivityCheck
	asm.ScheduleInactivityCheck(taskID)
	if _, exists := asm.activeTimers[taskID]; !exists {
		t.Error("Expected timer to be started by ScheduleInactivityCheck")
	}

	// Test ResetInactivityTimer
	asm.ResetInactivityTimer(taskID)
	if _, exists := asm.activeTimers[taskID]; !exists {
		t.Error("Expected timer to exist after reset")
	}

	// Clear for cleanup
	asm.clearInactivityTimer(taskID)
}

// TestCheckParentCompletion tests the parent completion checking functionality
func TestAutoStateManager_CheckParentCompletion(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)
	acy := YeniAIContextYonetici(vy)
	asm.SetAIContextManager(acy)

	// Create parent task
	parentTask := &Gorev{
		ID:        "parent-task",
		Title:     "Parent Task",
		Status:    constants.TaskStatusInProgress,
		CreatedAt: time.Now(),
	}

	// Create child task
	childTask := &Gorev{
		ID:        "child-task",
		Title:     "Child Task",
		Status:    constants.TaskStatusCompleted,
		ParentID:  "parent-task",
		CreatedAt: time.Now(),
	}

	// Create task without parent
	orphanTask := &Gorev{
		ID:        "orphan-task",
		Title:     "Orphan Task",
		Status:    constants.TaskStatusCompleted,
		CreatedAt: time.Now(),
	}

	vy.gorevler["parent-task"] = parentTask
	vy.gorevler["child-task"] = childTask
	vy.gorevler["orphan-task"] = orphanTask

	testCases := []struct {
		name                 string
		taskID               string
		expectedParentStatus string
		expectError          bool
		description          string
	}{
		{
			name:                 "Complete parent when child completed",
			taskID:               "child-task",
			expectedParentStatus: constants.TaskStatusCompleted,
			expectError:          false,
			description:          "Should complete parent task when all children are done",
		},
		{
			name:        "Skip for task without parent",
			taskID:      "orphan-task",
			expectError: false,
			description: "Should skip completion check for task without parent",
		},
		{
			name:        "Error for non-existent task",
			taskID:      "non-existent",
			expectError: true,
			description: "Should return error for non-existent task",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Reset parent status for each test
			if tc.taskID == "child-task" {
				parentTask.Status = constants.TaskStatusInProgress
			}

			err := asm.CheckParentCompletion(context.Background(), tc.taskID)

			if tc.expectError {
				if err == nil {
					t.Errorf("Expected error but got none for %s", tc.description)
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error for %s: %v", tc.description, err)
				return
			}

			// Check parent status if expected
			if tc.expectedParentStatus != "" {
				parent := vy.gorevler["parent-task"]
				if parent.Status != tc.expectedParentStatus {
					t.Errorf("Expected parent status %s, got %s for %s", tc.expectedParentStatus, parent.Status, tc.description)
				}
			}
		})
	}
}

// TestCheckDependenciesCompleted tests the dependency checking functionality
func TestAutoStateManager_CheckDependenciesCompleted(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)

	// Create dependency tasks
	dep1 := &Gorev{
		ID:        "dep-1",
		Title:     "Dependency 1",
		Status:    constants.TaskStatusCompleted,
		CreatedAt: time.Now(),
	}

	dep2 := &Gorev{
		ID:        "dep-2",
		Title:     "Dependency 2",
		Status:    constants.TaskStatusInProgress,
		CreatedAt: time.Now(),
	}

	mainTask := &Gorev{
		ID:        "main-task",
		Title:     "Main Task",
		Status:    constants.TaskStatusPending,
		CreatedAt: time.Now(),
	}

	vy.gorevler["dep-1"] = dep1
	vy.gorevler["dep-2"] = dep2
	vy.gorevler["main-task"] = mainTask

	// Test with no dependencies (empty slice returned by mock)
	bekleyenler, err := tamamlanmamisBekleyenler(context.Background(), asm.veriYonetici, "main-task")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if len(bekleyenler) > 0 {
		t.Error("Expected task to be able to start with no dependencies")
	}

	// Note: The mock implementation always returns empty dependencies,
	// so we can't easily test the case with actual dependencies without
	// a more sophisticated mock or modifying the mock to return test data
}

// TestNaturalLanguageProcessing tests the NLP query processing
func TestAutoStateManager_ProcessNaturalLanguageQuery(t *testing.T) {
	vy := NewMockVeriYonetici()
	asm := YeniAutoStateManager(vy)
	acy := YeniAIContextYonetici(vy)
	asm.SetAIContextManager(acy)

	// Add some test tasks for queries to work with
	testTask1 := &Gorev{
		ID:        "task-1",
		Title:     "Complete project setup",
		Status:    constants.TaskStatusPending,
		Priority:  constants.PriorityHigh,
		CreatedAt: time.Now(),
	}

	testTask2 := &Gorev{
		ID:        "task-2",
		Title:     "Write documentation",
		Status:    constants.TaskStatusInProgress,
		Priority:  constants.PriorityMedium,
		CreatedAt: time.Now(),
	}

	vy.gorevler["task-1"] = testTask1
	vy.gorevler["task-2"] = testTask2

	testCases := []struct {
		name        string
		query       string
		lang        string
		expectError bool
		description string
	}{
		{
			name:        "Simple list query",
			query:       "show me all tasks",
			lang:        "en",
			expectError: false,
			description: "Should process basic list query",
		},
		{
			name:        "Priority query",
			query:       "show high priority tasks",
			lang:        "en",
			expectError: false,
			description: "Should process priority-based queries",
		},
		{
			name:        "Status query",
			query:       "what tasks are in progress",
			lang:        "en",
			expectError: false,
			description: "Should process status-based queries",
		},
		{
			name:        "Turkish query",
			query:       "tüm görevleri göster",
			lang:        "tr",
			expectError: false,
			description: "Should process Turkish queries",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := asm.ProcessNaturalLanguageQuery(context.Background(), tc.query, tc.lang)

			if tc.expectError {
				if err == nil {
					t.Errorf("Expected error but got none for %s", tc.description)
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error for %s: %v", tc.description, err)
				return
			}

			// Verify response structure
			if result == nil {
				t.Errorf("Expected non-nil result for %s", tc.description)
				return
			}

			// Check if result has expected structure
			responseMap, ok := result.(map[string]interface{})
			if !ok {
				t.Errorf("Expected result to be map[string]interface{} for %s", tc.description)
				return
			}

			if _, exists := responseMap["response"]; !exists {
				t.Errorf("Expected 'response' field in result for %s", tc.description)
			}

			if _, exists := responseMap["intent"]; !exists {
				t.Errorf("Expected 'intent' field in result for %s", tc.description)
			}
		})
	}
}

// newReferencedTasks puts three tasks in the mock, named by the digits the NLP
// parser reads as IDs and by their titles
func newReferencedTasks(vy *MockVeriYonetici) map[string]*Gorev {
	tasks := map[string]*Gorev{
		"1": {ID: "1", Title: "Write documentation", Status: constants.TaskStatusPending, CreatedAt: time.Now()},
		"2": {ID: "2", Title: "Fix login", Status: constants.TaskStatusPending, CreatedAt: time.Now()},
		"3": {ID: "3", Title: "Deploy", Status: constants.TaskStatusPending, CreatedAt: time.Now()},
	}
	for id, task := range tasks {
		vy.gorevler[id] = task
	}
	return tasks
}

// intentWith builds an intent of the action that names the references
func intentWith(action string, refs ...string) *QueryIntent {
	intent := &QueryIntent{
		Action:     action,
		Filters:    map[string]interface{}{},
		Parameters: map[string]interface{}{},
		Confidence: 1,
		Raw:        action,
	}
	if len(refs) > 0 {
		intent.Parameters["task_references"] = refs
	}
	return intent
}

// outcomeOf reads the outcome of an action from what executeAction returned
func outcomeOf(t *testing.T, result interface{}) *taskActionOutcome {
	t.Helper()
	outcome, ok := result.(*taskActionOutcome)
	if !ok {
		t.Fatalf("expected a *taskActionOutcome, got %T", result)
	}
	return outcome
}

func TestAutoStateManager_ActionsApplyToEveryReferencedTask(t *testing.T) {
	setupTestI18n()
	ctx := i18n.WithLanguage(context.Background(), "en")

	tests := []struct {
		name       string
		action     string
		refs       []string
		check      func(t *testing.T, vy *MockVeriYonetici, outcome *taskActionOutcome)
		unresolved []string
	}{
		{
			name:   "complete applies to every task the references name",
			action: "complete",
			refs:   []string{"id:1", "id:2", "title:Deploy"},
			check: func(t *testing.T, vy *MockVeriYonetici, outcome *taskActionOutcome) {
				for _, id := range []string{"1", "2", "3"} {
					if vy.gorevler[id].Status != constants.TaskStatusCompleted {
						t.Errorf("task %s was not completed, status %q", id, vy.gorevler[id].Status)
					}
				}
				if len(outcome.Tasks) != 3 {
					t.Errorf("expected 3 tasks in the outcome, got %d", len(outcome.Tasks))
				}
			},
		},
		{
			name:   "delete applies to every task the references name",
			action: "delete",
			refs:   []string{"id:1", "id:2", "id:3"},
			check: func(t *testing.T, vy *MockVeriYonetici, outcome *taskActionOutcome) {
				if len(vy.gorevler) != 0 {
					t.Errorf("expected every task deleted, %d left", len(vy.gorevler))
				}
			},
		},
		{
			name:   "update applies to every task the references name",
			action: "update",
			refs:   []string{"id:1", "id:2"},
			check: func(t *testing.T, vy *MockVeriYonetici, outcome *taskActionOutcome) {
				for _, id := range []string{"1", "2"} {
					if vy.gorevler[id].Priority != constants.PriorityHigh {
						t.Errorf("task %s was not updated, priority %q", id, vy.gorevler[id].Priority)
					}
				}
				if vy.gorevler["3"].Priority == constants.PriorityHigh {
					t.Error("task 3 was not referenced but was updated")
				}
			},
		},
		{
			name:   "status shows every task the references name",
			action: "status",
			refs:   []string{"id:1", "id:3"},
			check: func(t *testing.T, vy *MockVeriYonetici, outcome *taskActionOutcome) {
				if len(outcome.Tasks) != 2 || outcome.Tasks[0].ID != "1" || outcome.Tasks[1].ID != "3" {
					t.Errorf("expected tasks 1 and 3, got %v", outcome.Tasks)
				}
			},
		},
		{
			name:       "a reference that names no task is reported next to the ones that did",
			action:     "complete",
			refs:       []string{"id:1", "id:nope", "title:No such task", "id:2"},
			unresolved: []string{"id:nope", "title:No such task"},
			check: func(t *testing.T, vy *MockVeriYonetici, outcome *taskActionOutcome) {
				if len(outcome.Tasks) != 2 {
					t.Errorf("expected 2 tasks in the outcome, got %d", len(outcome.Tasks))
				}
				if vy.gorevler["2"].Status != constants.TaskStatusCompleted {
					t.Error("task 2 was not completed after an unresolved reference")
				}
			},
		},
		{
			name:   "a task that several references name gets the action once",
			action: "delete",
			refs:   []string{"id:1", "title:Write documentation", "recent:1"},
			check: func(t *testing.T, vy *MockVeriYonetici, outcome *taskActionOutcome) {
				if _, exists := vy.gorevler["1"]; exists {
					t.Error("task 1 was not deleted")
				}
			},
		},
		{
			name:   "a title matches without regard to case",
			action: "complete",
			refs:   []string{"title:FIX login"},
			check: func(t *testing.T, vy *MockVeriYonetici, outcome *taskActionOutcome) {
				if vy.gorevler["2"].Status != constants.TaskStatusCompleted {
					t.Error("task 2 was not completed through its title in another case")
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vy := NewMockVeriYonetici()
			newReferencedTasks(vy)
			asm := YeniAutoStateManager(vy)

			intent := intentWith(tc.action, tc.refs...)
			intent.Filters["oncelik"] = constants.PriorityHigh
			result, err := asm.executeAction(ctx, intent)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			outcome := outcomeOf(t, result)

			if len(outcome.Unresolved) != len(tc.unresolved) {
				t.Fatalf("expected %d unresolved references, got %v", len(tc.unresolved), outcome.Unresolved)
			}
			for i, ref := range tc.unresolved {
				if outcome.Unresolved[i].Reference != ref {
					t.Errorf("unresolved %d: expected %q, got %q", i, ref, outcome.Unresolved[i].Reference)
				}
				if outcome.Unresolved[i].Reason == "" {
					t.Errorf("unresolved %q has no reason", ref)
				}
			}
			tc.check(t, vy, outcome)
		})
	}
}

func TestAutoStateManager_ActionsWithoutReference(t *testing.T) {
	setupTestI18n()
	ctx := i18n.WithLanguage(context.Background(), "en")

	tests := []struct {
		action string
		reason string
	}{
		{"update", "task reference required for update"},
		{"complete", "task reference required for completion"},
		{"delete", "task reference required for deletion"},
	}
	for _, tc := range tests {
		t.Run(tc.action, func(t *testing.T) {
			vy := NewMockVeriYonetici()
			newReferencedTasks(vy)
			asm := YeniAutoStateManager(vy)

			result, err := asm.executeAction(ctx, intentWith(tc.action))
			if err == nil {
				t.Fatal("expected an error for a query without a reference")
			}
			if err.Error() != tc.reason {
				t.Errorf("expected %q, got %q", tc.reason, err.Error())
			}
			if result != nil {
				t.Errorf("expected no result, got %v", result)
			}
			for id, task := range vy.gorevler {
				if task.Status != constants.TaskStatusPending {
					t.Errorf("task %s changed status without a reference", id)
				}
			}
		})
	}

	t.Run("status without a reference shows the workspace", func(t *testing.T) {
		vy := NewMockVeriYonetici()
		newReferencedTasks(vy)
		asm := YeniAutoStateManager(vy)

		result, err := asm.executeAction(ctx, intentWith("status"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		tasks, ok := result.([]*Gorev)
		if !ok || len(tasks) != 3 {
			t.Errorf("expected the 3 tasks of the workspace, got %v", result)
		}
	})
}

func TestAutoStateManager_RecentReference(t *testing.T) {
	setupTestI18n()
	ctx := i18n.WithLanguage(context.Background(), "en")

	t.Run("names the most recent tasks", func(t *testing.T) {
		vy := NewMockVeriYonetici()
		asm := YeniAutoStateManager(vy)
		vy.gorevler["1"] = &Gorev{ID: "1", Title: "Only task", Status: constants.TaskStatusPending}

		result, err := asm.executeAction(ctx, intentWith("status", "recent:1"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		outcome := outcomeOf(t, result)
		if len(outcome.Tasks) != 1 || outcome.Tasks[0].ID != "1" || len(outcome.Unresolved) != 0 {
			t.Errorf("expected the only task, got %v", outcome)
		}
	})

	t.Run("names no task in an empty workspace", func(t *testing.T) {
		vy := NewMockVeriYonetici()
		asm := YeniAutoStateManager(vy)

		result, err := asm.executeAction(ctx, intentWith("status", "recent:1"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		outcome := outcomeOf(t, result)
		if len(outcome.Tasks) != 0 || len(outcome.Unresolved) != 1 || outcome.Unresolved[0].Reason != "no recent tasks found" {
			t.Errorf("expected the reference to be unresolved, got %v", outcome)
		}
	})
}

func TestAutoStateManager_FailedLookupAppliesNothing(t *testing.T) {
	ctx := i18n.WithLanguage(context.Background(), "en")
	vy := NewMockVeriYonetici()
	newReferencedTasks(vy)
	asm := YeniAutoStateManager(vy)
	vy.shouldFailGorevListele = true

	result, err := asm.executeAction(ctx, intentWith("complete", "id:1", "title:Fix login"))
	if err == nil || err.Error() != "mock error: gorev listele failed" {
		t.Fatalf("expected the lookup error, got %v", err)
	}
	if result != nil {
		t.Errorf("expected no result, got %v", result)
	}
	for id, task := range vy.gorevler {
		if task.Status != constants.TaskStatusPending {
			t.Errorf("task %s was completed although a lookup failed", id)
		}
	}
}

func TestAutoStateManager_ProcessNaturalLanguageQueryReportsReferences(t *testing.T) {
	setupTestI18n()
	vy := NewMockVeriYonetici()
	newReferencedTasks(vy)
	asm := YeniAutoStateManager(vy)

	result, err := asm.ProcessNaturalLanguageQuery(i18n.WithLanguage(context.Background(), "tr"), "complete task #1 ve #2 ve #7", "tr")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	response := result.(map[string]interface{})
	outcome := outcomeOf(t, response["result"])
	if len(outcome.Tasks) != 2 || len(outcome.Unresolved) != 1 || outcome.Unresolved[0].Reference != "id:7" {
		t.Fatalf("expected tasks 1 and 2 done and 7 unresolved, got %v", outcome)
	}

	text := response["response"].(string)
	for _, expected := range []string{"Görev tamamlandı: Write documentation", "Görev tamamlandı: Fix login", "7"} {
		if !strings.Contains(text, expected) {
			t.Errorf("expected the response to mention %q, got %q", expected, text)
		}
	}
	if vy.gorevler["3"].Status == constants.TaskStatusCompleted {
		t.Error("task 3 was not referenced and must stay as it was")
	}
}

func TestAutoStateManager_ListActionAppliesTheFiltersOfTheQuery(t *testing.T) {
	ctx := context.Background()

	t.Run("keeps the tasks of the status and the priority asked for", func(t *testing.T) {
		vy := NewMockVeriYonetici()
		newReferencedTasks(vy)
		vy.gorevler["1"].Status = constants.TaskStatusInProgress
		vy.gorevler["2"].Priority = constants.PriorityHigh
		vy.gorevler["3"].Status = constants.TaskStatusInProgress
		vy.gorevler["3"].Priority = constants.PriorityHigh
		asm := YeniAutoStateManager(vy)

		intent := intentWith("list")
		intent.Filters["durum"] = constants.TaskStatusInProgress
		intent.Filters["oncelik"] = constants.PriorityHigh
		result, err := asm.executeAction(ctx, intent)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		tasks := result.([]*Gorev)
		if len(tasks) != 1 || tasks[0].ID != "3" {
			t.Errorf("expected task 3 only, got %v", tasks)
		}
	})

	t.Run("keeps the tasks created in the time range", func(t *testing.T) {
		vy := NewMockVeriYonetici()
		asm := YeniAutoStateManager(vy)
		now := time.Now()
		vy.gorevler["old"] = &Gorev{ID: "old", Title: "Old", Status: constants.TaskStatusPending, CreatedAt: now.AddDate(0, 0, -2)}
		vy.gorevler["new"] = &Gorev{ID: "new", Title: "New", Status: constants.TaskStatusPending, CreatedAt: now}

		intent := intentWith("list")
		start := now.AddDate(0, 0, -1)
		intent.TimeRange = &TimeRange{Start: &start}
		result, err := asm.executeAction(ctx, intent)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		tasks := result.([]*Gorev)
		if len(tasks) != 1 || tasks[0].ID != "new" {
			t.Errorf("expected the task of today only, got %v", tasks)
		}
	})
}

func TestAutoStateManager_CreateAndWriteThePriorityOfTheQuery(t *testing.T) {
	ctx := context.Background()

	t.Run("a created task gets the priority asked for", func(t *testing.T) {
		vy := NewMockVeriYonetici()
		asm := YeniAutoStateManager(vy)

		intent := intentWith("create")
		intent.Raw = "create task Fix login"
		intent.Filters["oncelik"] = constants.PriorityHigh
		result, err := asm.executeAction(ctx, intent)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result != "Fix login" {
			t.Errorf("expected the title of the new task, got %v", result)
		}
		if len(vy.gorevler) != 1 {
			t.Fatalf("expected one task, got %d", len(vy.gorevler))
		}
		for _, task := range vy.gorevler {
			if task.Priority != constants.PriorityHigh {
				t.Errorf("expected the priority of the query, got %q", task.Priority)
			}
		}
	})

	t.Run("the status and the priority of the query are written to the tasks", func(t *testing.T) {
		vy := NewMockVeriYonetici()
		newReferencedTasks(vy)
		asm := YeniAutoStateManager(vy)

		intent := intentWith("update", "id:1", "id:3")
		intent.Raw = "update task"
		intent.Filters["durum"] = constants.TaskStatusInProgress
		intent.Filters["oncelik"] = constants.PriorityLow
		if _, err := asm.executeAction(ctx, intent); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, id := range []string{"1", "3"} {
			if vy.gorevler[id].Status != constants.TaskStatusInProgress || vy.gorevler[id].Priority != constants.PriorityLow {
				t.Errorf("task %s: expected %s/%s, got %s/%s", id, constants.TaskStatusInProgress, constants.PriorityLow, vy.gorevler[id].Status, vy.gorevler[id].Priority)
			}
		}
	})
}
