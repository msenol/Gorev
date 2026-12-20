package gorev

import (
	"context"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
)

// TestNewBatchProcessor tests the NewBatchProcessor constructor
func TestNewBatchProcessor(t *testing.T) {
	vy := NewMockVeriYonetici()
	bp := NewBatchProcessor(vy)

	if bp == nil {
		t.Fatal("NewBatchProcessor returned nil")
	}

	if bp.veriYonetici == nil {
		t.Error("veriYonetici not properly set")
	}

	if bp.aiContextManager != nil {
		t.Error("aiContextManager should be nil initially")
	}
}

// TestSetAIContextManager tests the SetAIContextManager function
func TestSetAIContextManager(t *testing.T) {
	vy := NewMockVeriYonetici()
	bp := NewBatchProcessor(vy)
	acy := YeniAIContextYonetici(vy)

	// Initially should be nil
	if bp.aiContextManager != nil {
		t.Error("aiContextManager should be nil initially")
	}

	// Set the AI context manager
	bp.SetAIContextManager(acy)

	// Verify it was set
	if bp.aiContextManager == nil {
		t.Error("aiContextManager not set properly")
	}
	if bp.aiContextManager != acy {
		t.Error("aiContextManager does not match the set value")
	}
}

// TestBatchProcessor_ValidStatusTransition tests which change of status the transition
// of many tasks accepts
func TestBatchProcessor_ValidStatusTransition(t *testing.T) {
	bp := NewBatchProcessor(NewMockVeriYonetici())

	t.Run("validateStatusTransition", func(t *testing.T) {
		validTransitionTests := []struct {
			from     string
			to       string
			expected bool
			desc     string
		}{
			// Valid transitions
			{constants.TaskStatusPending, constants.TaskStatusInProgress, true, "pending -> in progress"},
			{constants.TaskStatusPending, constants.TaskStatusCancelled, true, "pending -> cancelled"},
			{constants.TaskStatusInProgress, constants.TaskStatusPending, true, "in progress -> pending"},
			{constants.TaskStatusInProgress, constants.TaskStatusCompleted, true, "in progress -> completed"},
			{constants.TaskStatusInProgress, constants.TaskStatusCancelled, true, "in progress -> cancelled"},
			{constants.TaskStatusCompleted, constants.TaskStatusInProgress, true, "completed -> in progress (reopen)"},
			{constants.TaskStatusCancelled, constants.TaskStatusPending, true, "cancelled -> pending (reactivate)"},

			// Invalid transitions
			{constants.TaskStatusPending, constants.TaskStatusCompleted, false, "pending -> completed (not allowed)"},
			{constants.TaskStatusCompleted, constants.TaskStatusPending, false, "completed -> pending (not allowed)"},
			{constants.TaskStatusCompleted, constants.TaskStatusCancelled, false, "completed -> cancelled (not allowed)"},
			{constants.TaskStatusCancelled, constants.TaskStatusCompleted, false, "cancelled -> completed (not allowed)"},
			{constants.TaskStatusCancelled, constants.TaskStatusInProgress, false, "cancelled -> in progress (not allowed)"},

			// Same status
			{constants.TaskStatusPending, constants.TaskStatusPending, false, "pending -> pending (same status)"},
			{constants.TaskStatusInProgress, constants.TaskStatusInProgress, false, "in progress -> in progress (same status)"},

			// Invalid statuses
			{"invalid-from", constants.TaskStatusInProgress, false, "invalid from status"},
			{constants.TaskStatusPending, "invalid-to", false, "invalid to status"},
			{"", constants.TaskStatusInProgress, false, "empty from status"},
			{constants.TaskStatusPending, "", false, "empty to status"},
		}

		for _, test := range validTransitionTests {
			result := bp.validateStatusTransition(test.from, test.to)
			if result != test.expected {
				t.Errorf("validateStatusTransition(%q, %q) = %v, expected %v (%s)",
					test.from, test.to, result, test.expected, test.desc)
			}
		}
	})
}

// TestBulkStatusTransition_Basic tests basic bulk status transition functionality
func TestBulkStatusTransition_Basic(t *testing.T) {
	vy := NewMockVeriYonetici()
	bp := NewBatchProcessor(vy)

	// Create test tasks with different statuses
	task1 := &Gorev{
		ID:        "task-1",
		Title:     "Task 1",
		Status:    constants.TaskStatusPending,
		CreatedAt: time.Now(),
	}
	task2 := &Gorev{
		ID:        "task-2",
		Title:     "Task 2",
		Status:    constants.TaskStatusPending,
		CreatedAt: time.Now(),
	}
	task3 := &Gorev{
		ID:        "task-3",
		Title:     "Task 3",
		Status:    constants.TaskStatusCompleted, // Already completed
		CreatedAt: time.Now(),
	}

	vy.gorevler["task-1"] = task1
	vy.gorevler["task-2"] = task2
	vy.gorevler["task-3"] = task3

	testCases := []struct {
		name               string
		request            BulkStatusTransitionRequest
		expectedSuccessful int
		expectedFailed     int
		expectedWarnings   int
		expectError        bool
	}{
		{
			name: "Valid status transition - pending to in progress",
			request: BulkStatusTransitionRequest{
				TaskIDs:   []string{"task-1", "task-2"},
				NewStatus: constants.TaskStatusInProgress,
			},
			expectedSuccessful: 2,
			expectedFailed:     0,
			expectedWarnings:   0,
		},
		{
			name: "Invalid status transition - pending to completed",
			request: BulkStatusTransitionRequest{
				TaskIDs:   []string{"task-1"},
				NewStatus: constants.TaskStatusCompleted,
			},
			expectedSuccessful: 0, // This transition is not allowed by validateStatusTransition
			expectedFailed:     1, // Should fail validation
			expectedWarnings:   0,
		},
		{
			name: "Empty task list",
			request: BulkStatusTransitionRequest{
				TaskIDs:   []string{},
				NewStatus: constants.TaskStatusInProgress,
			},
			expectedSuccessful: 0,
			expectedFailed:     0,
			expectedWarnings:   0,
		},
		{
			name: "Non-existent task",
			request: BulkStatusTransitionRequest{
				TaskIDs:   []string{"non-existent"},
				NewStatus: constants.TaskStatusInProgress,
			},
			expectedSuccessful: 0,
			expectedFailed:     1,
			expectedWarnings:   0,
		},
		{
			name: "Already in target status (warning)",
			request: BulkStatusTransitionRequest{
				TaskIDs:   []string{"task-3"}, // Already completed
				NewStatus: constants.TaskStatusCompleted,
			},
			expectedSuccessful: 0,
			expectedFailed:     0,
			expectedWarnings:   1, // Should warn already in status
		},
		{
			name: "Mixed scenarios",
			request: BulkStatusTransitionRequest{
				TaskIDs:   []string{"task-1", "non-existent", "task-3"}, // valid, invalid, completed->in progress (valid)
				NewStatus: constants.TaskStatusInProgress,
			},
			expectedSuccessful: 2, // task-1 and task-3 (completed -> in progress is allowed)
			expectedFailed:     1, // non-existent
			expectedWarnings:   0, // task-3 transition is valid according to validateStatusTransition
		},
		{
			name: "Invalid status",
			request: BulkStatusTransitionRequest{
				TaskIDs:   []string{"task-1"},
				NewStatus: "invalid-status",
			},
			expectError: true, // Should return error for invalid status
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Reset task states for each test
			task1.Status = constants.TaskStatusPending
			task2.Status = constants.TaskStatusPending
			task3.Status = constants.TaskStatusCompleted

			result, err := bp.BulkStatusTransition(context.Background(), tc.request)

			if tc.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Fatal("Result should not be nil")
			}

			if len(result.Successful) != tc.expectedSuccessful {
				t.Errorf("Expected %d successful transitions, got %d", tc.expectedSuccessful, len(result.Successful))
			}

			if len(result.Failed) != tc.expectedFailed {
				t.Errorf("Expected %d failed transitions, got %d", tc.expectedFailed, len(result.Failed))
			}

			if len(result.Warnings) != tc.expectedWarnings {
				t.Errorf("Expected %d warnings, got %d", tc.expectedWarnings, len(result.Warnings))
			}

			if result.TotalProcessed != len(tc.request.TaskIDs) {
				t.Errorf("Expected total processed %d, got %d", len(tc.request.TaskIDs), result.TotalProcessed)
			}

			if result.ExecutionTime == 0 {
				t.Error("ExecutionTime should be greater than 0")
			}

			if result.Summary == "" {
				t.Error("Summary should not be empty")
			}
		})
	}
}

// TestBulkStatusTransition_DryRun tests dry run functionality for status transitions
func TestBulkStatusTransition_DryRun(t *testing.T) {
	vy := NewMockVeriYonetici()
	bp := NewBatchProcessor(vy)

	// Create test task
	testTask := &Gorev{
		ID:        "task-1",
		Title:     "Test Task",
		Status:    constants.TaskStatusPending,
		CreatedAt: time.Now(),
	}
	vy.gorevler["task-1"] = testTask

	testCases := []struct {
		name               string
		request            BulkStatusTransitionRequest
		expectedSuccessful int
		expectedFailed     int
		expectedWarnings   int
	}{
		{
			name: "Valid dry run",
			request: BulkStatusTransitionRequest{
				TaskIDs:   []string{"task-1"},
				NewStatus: constants.TaskStatusInProgress,
				DryRun:    true,
			},
			expectedSuccessful: 0, // Dry run doesn't execute
			expectedFailed:     0,
			expectedWarnings:   1, // Should have dry run warning
		},
		{
			name: "Invalid dry run - non-existent task",
			request: BulkStatusTransitionRequest{
				TaskIDs:   []string{"non-existent"},
				NewStatus: constants.TaskStatusInProgress,
				DryRun:    true,
			},
			expectedSuccessful: 0,
			expectedFailed:     1, // Should fail validation
			expectedWarnings:   0,
		},
		{
			name: "Invalid transition dry run",
			request: BulkStatusTransitionRequest{
				TaskIDs:   []string{"task-1"},
				NewStatus: "invalid-status", // Will be caught by validation first
				DryRun:    true,
			},
			expectedSuccessful: 0,
			expectedFailed:     0,
			expectedWarnings:   0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Test dry run with invalid status should return error before processing
			if tc.request.NewStatus == "invalid-status" {
				_, err := bp.BulkStatusTransition(context.Background(), tc.request)
				if err == nil {
					t.Error("Expected error for invalid status but got none")
				}
				return
			}

			result, err := bp.BulkStatusTransition(context.Background(), tc.request)

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if len(result.Successful) != tc.expectedSuccessful {
				t.Errorf("Expected %d successful transitions, got %d", tc.expectedSuccessful, len(result.Successful))
			}

			if len(result.Failed) != tc.expectedFailed {
				t.Errorf("Expected %d failed transitions, got %d", tc.expectedFailed, len(result.Failed))
			}

			if len(result.Warnings) != tc.expectedWarnings {
				t.Errorf("Expected %d warnings, got %d", tc.expectedWarnings, len(result.Warnings))
			}
		})
	}
}

// TestBulkStatusTransition_WithAIContext tests bulk status transitions with AI context
func TestBulkStatusTransition_WithAIContext(t *testing.T) {
	vy := NewMockVeriYonetici()
	bp := NewBatchProcessor(vy)
	acy := YeniAIContextYonetici(vy)
	bp.SetAIContextManager(acy)

	// Create test task
	testTask := &Gorev{
		ID:        "task-1",
		Title:     "Test Task",
		Status:    constants.TaskStatusPending,
		CreatedAt: time.Now(),
	}
	vy.gorevler["task-1"] = testTask

	request := BulkStatusTransitionRequest{
		TaskIDs:   []string{"task-1"},
		NewStatus: constants.TaskStatusInProgress,
	}

	result, err := bp.BulkStatusTransition(context.Background(), request)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
		return
	}

	if len(result.Successful) != 1 {
		t.Errorf("Expected 1 successful transition, got %d", len(result.Successful))
	}

	// Verify AI interaction was recorded
	if len(vy.interactions) == 0 {
		t.Error("Expected AI interaction to be recorded")
	}

	if len(vy.interactions) > 0 {
		interaction := vy.interactions[0]
		if interaction.GorevID != "task-1" {
			t.Errorf("Expected interaction for task-1, got %s", interaction.GorevID)
		}
		if interaction.ActionType != "bulk_status_change" {
			t.Errorf("Expected action type 'bulk_status_change', got %s", interaction.ActionType)
		}
	}
}
