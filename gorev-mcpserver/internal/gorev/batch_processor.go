package gorev

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// BatchProcessor handles batch operations on multiple tasks
type BatchProcessor struct {
	veriYonetici     VeriYoneticiInterface
	aiContextManager *AIContextYonetici
}

// NewBatchProcessor creates a new batch processor
func NewBatchProcessor(vy VeriYoneticiInterface) *BatchProcessor {
	return &BatchProcessor{
		veriYonetici: vy,
	}
}

// SetAIContextManager sets the AI context manager for interaction tracking
func (bp *BatchProcessor) SetAIContextManager(acm *AIContextYonetici) {
	bp.aiContextManager = acm
}

// BatchUpdateResult represents the result of a batch update operation
type BatchUpdateResult struct {
	Successful     []string             `json:"successful"`
	Failed         []BatchUpdateError   `json:"failed"`
	Warnings       []BatchUpdateWarning `json:"warnings"`
	TotalProcessed int                  `json:"total_processed"`
	ExecutionTime  time.Duration        `json:"execution_time"`
	Summary        string               `json:"summary"`
}

// BatchUpdateError represents a failed update in a batch operation
type BatchUpdateError struct {
	TaskID string `json:"task_id"`
	Error  string `json:"error"`
	Field  string `json:"field,omitempty"`
}

// BatchUpdateWarning represents a warning during batch operation
type BatchUpdateWarning struct {
	TaskID  string `json:"task_id"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

// BulkStatusTransitionRequest represents a bulk status change request
type BulkStatusTransitionRequest struct {
	TaskIDs           []string `json:"task_ids"`
	NewStatus         string   `json:"new_status"`
	Force             bool     `json:"force,omitempty"`
	CheckDependencies bool     `json:"check_dependencies,omitempty"`
	DryRun            bool     `json:"dry_run,omitempty"`
}

// BulkTagOperationRequest represents a bulk tag operation request
type BulkTagOperationRequest struct {
	TaskIDs   []string `json:"task_ids"`
	Tags      []string `json:"tags"`
	Operation string   `json:"operation"` // "add", "remove", "replace"
	DryRun    bool     `json:"dry_run,omitempty"`
}

// BulkDeleteRequest represents a bulk delete request
type BulkDeleteRequest struct {
	TaskIDs        []string `json:"task_ids"`
	Confirmation   string   `json:"confirmation"`
	Force          bool     `json:"force,omitempty"`
	DeleteSubtasks bool     `json:"delete_subtasks,omitempty"`
	DryRun         bool     `json:"dry_run,omitempty"`
}

// BulkStatusTransition changes status for multiple tasks
func (bp *BatchProcessor) BulkStatusTransition(ctx context.Context, request BulkStatusTransitionRequest) (*BatchUpdateResult, error) {
	startTime := time.Now()

	result := &BatchUpdateResult{
		Successful: []string{},
		Failed:     []BatchUpdateError{},
		Warnings:   []BatchUpdateWarning{},
	}

	log.Printf("Starting bulk status transition: count=%d, newStatus=%s", len(request.TaskIDs), request.NewStatus)

	// Validate new status
	if !constants.IsValidTaskStatus(request.NewStatus) {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.invalidStatusBatch", map[string]interface{}{"Status": request.NewStatus}))
	}

	for _, taskID := range request.TaskIDs {
		if request.DryRun {
			task, err := bp.veriYonetici.GorevGetir(ctx, taskID)
			if err != nil {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: taskID,
					Error:  err.Error(),
				})
			} else if !bp.validateStatusTransition(task.Status, request.NewStatus) {
				result.Warnings = append(result.Warnings, BatchUpdateWarning{
					TaskID:  taskID,
					Message: fmt.Sprintf("invalid transition: %s -> %s", task.Status, request.NewStatus),
				})
			} else {
				result.Warnings = append(result.Warnings, BatchUpdateWarning{
					TaskID:  taskID,
					Message: "dry run - would be updated",
				})
			}
			continue
		}

		// Get task, named as every method names one, by a full or a short ID; what is
		// written and answered names it by its full ID
		task, err := bp.veriYonetici.GorevGetir(ctx, taskID)
		if err != nil {
			result.Failed = append(result.Failed, BatchUpdateError{
				TaskID: taskID,
				Error:  err.Error(),
			})
			continue
		}

		// Check current status
		if task.Status == request.NewStatus {
			result.Warnings = append(result.Warnings, BatchUpdateWarning{
				TaskID:  taskID,
				Message: fmt.Sprintf("already in status %s", request.NewStatus),
			})
			continue
		}

		// Validate transition
		if !request.Force && !bp.validateStatusTransition(task.Status, request.NewStatus) {
			result.Failed = append(result.Failed, BatchUpdateError{
				TaskID: taskID,
				Error:  fmt.Sprintf("invalid status transition: %s -> %s", task.Status, request.NewStatus),
				Field:  "status",
			})
			continue
		}

		// Check dependencies if required
		if request.CheckDependencies && request.NewStatus == constants.TaskStatusInProgress {
			bekleyenler, err := tamamlanmamisBekleyenler(ctx, bp.veriYonetici, task.ID)
			if err != nil {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: taskID,
					Error:  fmt.Sprintf("dependency check failed: %v", err),
				})
				continue
			}
			if len(bekleyenler) > 0 {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: taskID,
					Error:  "task has incomplete dependencies",
					Field:  "dependencies",
				})
				continue
			}
		}

		// Update status
		if err := bp.veriYonetici.GorevGuncelle(ctx, task.ID, map[string]interface{}{"status": request.NewStatus}); err != nil {
			result.Failed = append(result.Failed, BatchUpdateError{
				TaskID: taskID,
				Error:  fmt.Sprintf("update failed: %v", err),
			})
			continue
		}

		result.Successful = append(result.Successful, task.ID)

		// Record interaction
		if bp.aiContextManager != nil {
			if recErr := bp.aiContextManager.RecordInteraction(ctx, task.ID, topluDurumDegisimi, map[string]interface{}{
				"old_status": task.Status,
				"new_status": request.NewStatus,
			}); recErr != nil {
				log.Printf("Failed to record AI interaction (bulk_status_change): taskID=%s, error=%v", task.ID, recErr)
			}
		}
	}

	result.TotalProcessed = len(request.TaskIDs)
	result.ExecutionTime = time.Since(startTime)
	result.Summary = fmt.Sprintf("Status transition to '%s': %d successful, %d failed",
		request.NewStatus, len(result.Successful), len(result.Failed))

	log.Printf("Bulk status transition completed: newStatus=%s, total=%d, successful=%d, failed=%d, duration=%v", request.NewStatus, result.TotalProcessed, len(result.Successful), len(result.Failed), result.ExecutionTime)

	return result, nil
}

// BulkTagOperation adds, removes, or replaces tags for multiple tasks
func (bp *BatchProcessor) BulkTagOperation(ctx context.Context, request BulkTagOperationRequest) (*BatchUpdateResult, error) {
	startTime := time.Now()

	result := &BatchUpdateResult{
		Successful: []string{},
		Failed:     []BatchUpdateError{},
		Warnings:   []BatchUpdateWarning{},
	}

	log.Printf("Starting bulk tag operation: count=%d, operation=%s, tags=%v", len(request.TaskIDs), request.Operation, request.Tags)

	// Validate operation
	if request.Operation != "add" && request.Operation != "remove" && request.Operation != "replace" {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.invalidOperationBatch", map[string]interface{}{"Operation": request.Operation}))
	}

	// Get or create tags for add/replace operations
	var tags []*Etiket
	if request.Operation == "add" || request.Operation == "replace" {
		var err error
		tags, err = bp.veriYonetici.EtiketleriGetirVeyaOlustur(ctx, request.Tags)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.tagsGetCreateFailed", map[string]interface{}{"Error": err}))
		}
	}

	for _, taskID := range request.TaskIDs {
		if request.DryRun {
			if _, err := bp.veriYonetici.GorevTamIDGetir(ctx, taskID); err != nil {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: taskID,
					Error:  err.Error(),
				})
			} else {
				result.Warnings = append(result.Warnings, BatchUpdateWarning{
					TaskID:  taskID,
					Message: fmt.Sprintf("dry run - would %s tags: %v", request.Operation, request.Tags),
				})
			}
			continue
		}

		// Get current task, named as every method names one, by a full or a short ID;
		// what is written and answered names it by its full ID
		task, err := bp.veriYonetici.GorevGetir(ctx, taskID)
		if err != nil {
			result.Failed = append(result.Failed, BatchUpdateError{
				TaskID: taskID,
				Error:  err.Error(),
			})
			continue
		}

		var newTags []*Etiket
		var updated bool

		switch request.Operation {
		case "add":
			// Add new tags to existing ones
			existingTagMap := make(map[string]*Etiket)
			for _, tag := range task.Tags {
				existingTagMap[tag.Name] = tag
			}

			newTags = task.Tags
			for _, tag := range tags {
				if _, exists := existingTagMap[tag.Name]; !exists {
					newTags = append(newTags, tag)
					updated = true
				}
			}

		case "remove":
			// Remove specified tags
			removeMap := make(map[string]bool)
			for _, tagName := range request.Tags {
				removeMap[tagName] = true
			}

			for _, tag := range task.Tags {
				if !removeMap[tag.Name] {
					newTags = append(newTags, tag)
				} else {
					updated = true
				}
			}

		case "replace":
			// Replace all tags
			newTags = tags
			updated = len(task.Tags) != len(tags)
			if !updated {
				// Check if tags are actually different
				existingNames := make(map[string]bool)
				for _, tag := range task.Tags {
					existingNames[tag.Name] = true
				}
				for _, tag := range tags {
					if !existingNames[tag.Name] {
						updated = true
						break
					}
				}
			}
		}

		if updated {
			if err := bp.veriYonetici.GorevEtiketleriniAyarla(ctx, task.ID, newTags); err != nil {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: taskID,
					Error:  fmt.Sprintf("tag operation failed: %v", err),
				})
				continue
			}

			result.Successful = append(result.Successful, task.ID)

			// Record interaction
			if bp.aiContextManager != nil {
				if recErr := bp.aiContextManager.RecordInteraction(ctx, task.ID, topluEtiketIslemi, map[string]interface{}{
					"operation": request.Operation,
					"tags":      request.Tags,
				}); recErr != nil {
					log.Printf("Failed to record AI interaction (bulk_tag_operation): taskID=%s, error=%v", task.ID, recErr)
				}
			}
		} else {
			result.Warnings = append(result.Warnings, BatchUpdateWarning{
				TaskID:  taskID,
				Message: "no changes needed",
			})
		}
	}

	result.TotalProcessed = len(request.TaskIDs)
	result.ExecutionTime = time.Since(startTime)
	result.Summary = fmt.Sprintf("Tag %s operation: %d successful, %d failed",
		request.Operation, len(result.Successful), len(result.Failed))

	log.Printf("Bulk tag operation completed: operation=%s, total=%d, successful=%d, failed=%d, duration=%v", request.Operation, result.TotalProcessed, len(result.Successful), len(result.Failed), result.ExecutionTime)

	return result, nil
}

// BulkDelete deletes multiple tasks with safety checks
func (bp *BatchProcessor) BulkDelete(ctx context.Context, request BulkDeleteRequest) (*BatchUpdateResult, error) {
	startTime := time.Now()

	result := &BatchUpdateResult{
		Successful: []string{},
		Failed:     []BatchUpdateError{},
		Warnings:   []BatchUpdateWarning{},
	}

	log.Printf("Starting bulk delete operation: count=%d", len(request.TaskIDs))

	// Safety check: require confirmation
	expectedConfirmation := fmt.Sprintf("DELETE %d TASKS", len(request.TaskIDs))
	if !request.Force && request.Confirmation != expectedConfirmation {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.bulkDeleteConfirmRequired", map[string]interface{}{"Confirmation": expectedConfirmation}))
	}

	for _, taskID := range request.TaskIDs {
		if request.DryRun {
			if _, err := bp.veriYonetici.GorevTamIDGetir(ctx, taskID); err != nil {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: taskID,
					Error:  err.Error(),
				})
			} else {
				result.Warnings = append(result.Warnings, BatchUpdateWarning{
					TaskID:  taskID,
					Message: "dry run - would be deleted",
				})
			}
			continue
		}

		// Check if task exists, named as every method names one, by a full or a short
		// ID; what is written and answered below names it by its full ID
		task, err := bp.veriYonetici.GorevGetir(ctx, taskID)
		if err != nil {
			result.Failed = append(result.Failed, BatchUpdateError{
				TaskID: taskID,
				Error:  err.Error(),
			})
			continue
		}

		// Check for subtasks
		if !request.DeleteSubtasks {
			subtasks, err := bp.veriYonetici.AltGorevleriGetir(ctx, task.ID)
			if err == nil && len(subtasks) > 0 {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: taskID,
					Error:  fmt.Sprintf("task has %d subtasks, use delete_subtasks=true to force", len(subtasks)),
				})
				continue
			}
		}

		// Check for dependencies (tasks that depend on this one)
		// This would require a reverse dependency lookup - for now, we'll skip this check

		// Delete the task
		if err := bp.veriYonetici.GorevSil(ctx, task.ID); err != nil {
			result.Failed = append(result.Failed, BatchUpdateError{
				TaskID: taskID,
				Error:  fmt.Sprintf("deletion failed: %v", err),
			})
			continue
		}

		result.Successful = append(result.Successful, task.ID)

		// Record interaction
		if bp.aiContextManager != nil {
			if err := bp.aiContextManager.RecordInteraction(ctx, task.ID, topluSilme, map[string]interface{}{
				"batch_operation": true,
				"deleted":         true,
			}); err != nil {
				// Log error but continue processing
				log.Printf("Failed to record AI interaction for bulk delete: taskID=%s, error=%v", task.ID, err)
			}
		}
	}

	result.TotalProcessed = len(request.TaskIDs)
	result.ExecutionTime = time.Since(startTime)
	result.Summary = fmt.Sprintf("Bulk delete: %d successful, %d failed",
		len(result.Successful), len(result.Failed))

	log.Printf("Bulk delete completed: total=%d, successful=%d, failed=%d, duration=%v", result.TotalProcessed, len(result.Successful), len(result.Failed), result.ExecutionTime)

	return result, nil
}

// Helper validation methods

func (bp *BatchProcessor) validateStatusTransition(from, to string) bool {
	// Define valid transitions
	validTransitions := map[string][]string{
		constants.TaskStatusPending:    {constants.TaskStatusInProgress, constants.TaskStatusCancelled},
		constants.TaskStatusInProgress: {constants.TaskStatusPending, constants.TaskStatusCompleted, constants.TaskStatusCancelled},
		constants.TaskStatusCompleted:  {constants.TaskStatusInProgress}, // Allow reopening
		constants.TaskStatusCancelled:  {constants.TaskStatusPending},    // Allow reactivation
	}

	allowed, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, allowedTo := range allowed {
		if to == allowedTo {
			return true
		}
	}
	return false
}
