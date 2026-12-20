package gorev

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// AutoStateManager handles automatic task state transitions
type AutoStateManager struct {
	veriYonetici     VeriYoneticiInterface
	inactivityTimer  time.Duration
	activeTimers     map[string]*time.Timer
	aiContextManager *AIContextYonetici
	nlpProcessor     *NLPProcessor
}

// InactivityConfig represents configuration for inactivity detection
type InactivityConfig struct {
	Duration time.Duration
	Enabled  bool
}

// YeniAutoStateManager creates a new auto state manager
func YeniAutoStateManager(vy VeriYoneticiInterface) *AutoStateManager {
	return &AutoStateManager{
		veriYonetici:    vy,
		inactivityTimer: 30 * time.Minute, // Default 30 minutes
		activeTimers:    make(map[string]*time.Timer),
		nlpProcessor:    NewNLPProcessor(),
	}
}

// SetAIContextManager sets the AI context manager for integration
func (asm *AutoStateManager) SetAIContextManager(acm *AIContextYonetici) {
	asm.aiContextManager = acm
}

// AutoTransitionToInProgress automatically transitions a task to in-progress when accessed
func (asm *AutoStateManager) AutoTransitionToInProgress(ctx context.Context, taskID string) error {
	log.Printf("Debug: Auto-transitioning task to in-progress, taskID: %s", taskID)

	// Get current task
	task, err := asm.veriYonetici.GorevDetay(ctx, taskID)
	if err != nil {
		return err
	}

	// A task which is not pending, or which waits for a task that is not completed, is
	// left as it is: the rule of a change of status holds for an automatic start
	basladi, err := otomatikBaslat(ctx, asm.veriYonetici, task)
	if err != nil {
		return err
	}
	if !basladi {
		log.Printf("Task not started by the automatic transition, taskID=%s, currentStatus=%s", taskID, task.Status)
		return nil
	}

	// Record the interaction
	if asm.aiContextManager != nil {
		if recErr := asm.aiContextManager.recordInteraction(ctx, taskID, "auto_transition_start", map[string]interface{}{
			"from_status": constants.TaskStatusPending,
			"to_status":   constants.TaskStatusInProgress,
			"reason":      "task_accessed",
			"timestamp":   time.Now(),
		}); recErr != nil {
			log.Printf("Failed to record AI interaction (auto_transition_start): taskID=%s, error=%v", taskID, recErr)
		}
	}

	// Start inactivity timer
	asm.startInactivityTimer(taskID)

	log.Printf("Auto-transitioned task to in-progress: taskID=%s, reason=task_accessed", taskID)

	return nil
}

// AutoTransitionToPending automatically transitions a task back to pending after inactivity
func (asm *AutoStateManager) AutoTransitionToPending(ctx context.Context, taskID string) error {
	log.Printf("Auto-transitioning task to pending due to inactivity: taskID=%s", taskID)

	// Get current task
	task, err := asm.veriYonetici.GorevDetay(ctx, taskID)
	if err != nil {
		return err
	}

	// Only transition if currently in progress
	if task.Status != constants.TaskStatusInProgress {
		log.Printf("Task not in progress, skipping auto-transition: taskID=%s, currentStatus=%s", taskID, task.Status)
		return nil
	}

	// Transition back to pending
	err = asm.veriYonetici.GorevGuncelle(ctx, taskID, map[string]interface{}{"status": constants.TaskStatusPending})
	if err != nil {
		return err
	}

	// Record the interaction
	if asm.aiContextManager != nil {
		if recErr := asm.aiContextManager.recordInteraction(ctx, taskID, "auto_transition_pause", map[string]interface{}{
			"from_status": constants.TaskStatusInProgress,
			"to_status":   constants.TaskStatusPending,
			"reason":      "inactivity_timeout",
			"timeout":     asm.inactivityTimer.String(),
			"timestamp":   time.Now(),
		}); recErr != nil {
			log.Printf("Failed to record AI interaction (auto_transition_pause): taskID=%s, error=%v", taskID, recErr)
		}
	}

	// Clear inactivity timer
	asm.clearInactivityTimer(taskID)

	log.Printf("Auto-transitioned task to pending due to inactivity: taskID=%s, timeout=%v", taskID, asm.inactivityTimer)

	return nil
}

// CheckParentCompletion checks if a parent task can be completed based on subtask completion
func (asm *AutoStateManager) CheckParentCompletion(ctx context.Context, taskID string) error {
	log.Printf("Checking parent completion eligibility: taskID=%s", taskID)

	// Get task details
	task, err := asm.veriYonetici.GorevDetay(ctx, taskID)
	if err != nil {
		return err
	}

	// If task has no parent, nothing to check
	if task.ParentID == "" {
		return nil
	}

	parentID := task.ParentID

	// Get all subtasks of the parent
	subtasks, err := asm.getSubtasks(ctx, parentID)
	if err != nil {
		return err
	}

	// Check if all subtasks are completed
	allCompleted := true
	for _, subtask := range subtasks {
		if subtask.Status != constants.TaskStatusCompleted {
			allCompleted = false
			break
		}
	}

	if allCompleted {
		// Get parent task
		parentTask, err := asm.veriYonetici.GorevDetay(ctx, parentID)
		if err != nil {
			return err
		}

		// Auto-complete parent if not already completed
		if parentTask.Status != constants.TaskStatusCompleted {
			err = asm.veriYonetici.GorevGuncelle(ctx, parentID, map[string]interface{}{"status": constants.TaskStatusCompleted})
			if err != nil {
				return err
			}

			// Record the interaction
			if asm.aiContextManager != nil {
				if recErr := asm.aiContextManager.recordInteraction(ctx, parentID, "auto_complete_parent", map[string]interface{}{
					"reason":        "all_subtasks_completed",
					"subtask_count": len(subtasks),
					"timestamp":     time.Now(),
				}); recErr != nil {
					log.Printf("Failed to record AI interaction (auto_complete_parent): parentID=%s, error=%v", parentID, recErr)
				}
			}

			log.Printf("Auto-completed parent task: parentID=%s, subtaskCount=%d, reason=all_subtasks_completed", parentID, len(subtasks))

			// Recursively check grandparent
			return asm.CheckParentCompletion(ctx, parentID)
		}
	}

	return nil
}

// ScheduleInactivityCheck starts a timer for inactivity detection
func (asm *AutoStateManager) ScheduleInactivityCheck(taskID string) {
	asm.startInactivityTimer(taskID)
}

// ResetInactivityTimer resets the inactivity timer for a task
func (asm *AutoStateManager) ResetInactivityTimer(taskID string) {
	asm.clearInactivityTimer(taskID)
	asm.startInactivityTimer(taskID)
}

// OnTaskAccessed should be called whenever a task is accessed by AI
func (asm *AutoStateManager) OnTaskAccessed(ctx context.Context, taskID string) error {
	// Auto-transition to in-progress if needed
	err := asm.AutoTransitionToInProgress(ctx, taskID)
	if err != nil {
		return err
	}

	// Reset inactivity timer
	asm.ResetInactivityTimer(taskID)

	return nil
}

// OnTaskCompleted should be called when a task is completed
func (asm *AutoStateManager) OnTaskCompleted(ctx context.Context, taskID string) error {
	// Clear inactivity timer
	asm.clearInactivityTimer(taskID)

	// Check if parent can be completed
	return asm.CheckParentCompletion(ctx, taskID)
}

// SetInactivityDuration sets the inactivity timeout duration
func (asm *AutoStateManager) SetInactivityDuration(duration time.Duration) {
	asm.inactivityTimer = duration
}

// GetInactivityDuration returns the current inactivity timeout duration
func (asm *AutoStateManager) GetInactivityDuration() time.Duration {
	return asm.inactivityTimer
}

// startInactivityTimer starts the inactivity timer for a task
func (asm *AutoStateManager) startInactivityTimer(taskID string) {
	// Clear existing timer if any
	asm.clearInactivityTimer(taskID)

	// Create new timer
	timer := time.AfterFunc(asm.inactivityTimer, func() {
		err := asm.AutoTransitionToPending(context.Background(), taskID)
		if err != nil {
			log.Printf("Failed to auto-transition task to pending: taskID=%s, error=%v", taskID, err)
		}
	})

	asm.activeTimers[taskID] = timer
	log.Printf("Started inactivity timer: taskID=%s, duration=%v", taskID, asm.inactivityTimer)
}

// clearInactivityTimer clears the inactivity timer for a task
func (asm *AutoStateManager) clearInactivityTimer(taskID string) {
	if timer, exists := asm.activeTimers[taskID]; exists {
		timer.Stop()
		delete(asm.activeTimers, taskID)
		log.Printf("Cleared inactivity timer: taskID=%s", taskID)
	}
}

// getSubtasks returns all subtasks for a given parent task
func (asm *AutoStateManager) getSubtasks(ctx context.Context, parentID string) ([]*Gorev, error) {
	// Query all tasks and filter by ParentID
	allTasks, err := asm.veriYonetici.GorevleriGetir(ctx, "", "", "")
	if err != nil {
		return nil, err
	}

	var subtasks []*Gorev
	for _, task := range allTasks {
		if task.ParentID == parentID {
			subtasks = append(subtasks, task)
		}
	}

	return subtasks, nil
}

// Cleanup stops all active timers
func (asm *AutoStateManager) Cleanup() {
	for taskID, timer := range asm.activeTimers {
		timer.Stop()
		log.Printf("Stopped timer during cleanup: taskID=%s", taskID)
	}
	asm.activeTimers = make(map[string]*time.Timer)
}

// ProcessNaturalLanguageQuery processes natural language queries and executes corresponding actions
func (asm *AutoStateManager) ProcessNaturalLanguageQuery(ctx context.Context, query string, lang string) (interface{}, error) {
	log.Printf("Processing natural language query: query=%s, lang=%s", query, lang)

	// Parse the query using NLP processor
	intent, err := asm.nlpProcessor.ProcessQuery(query)
	if err != nil {
		return nil, err
	}

	// Validate the intent
	if err := asm.nlpProcessor.ValidateIntent(ctx, intent); err != nil {
		return nil, err
	}

	// Record the query in AI context
	if asm.aiContextManager != nil {
		if recErr := asm.aiContextManager.recordInteraction(ctx, "system", "nlp_query", map[string]interface{}{
			"query":      query,
			"intent":     intent,
			"confidence": intent.Confidence,
			"timestamp":  time.Now(),
		}); recErr != nil {
			log.Printf("Failed to record AI interaction (nlp_query): error=%v", recErr)
		}
	}

	// Execute the action based on intent
	result, err := asm.executeAction(ctx, intent)
	if err != nil {
		return nil, err
	}

	// Format natural language response
	response := asm.nlpProcessor.FormatResponse(intent.Action, result, lang)

	log.Printf("Natural language query processed: query=%s, action=%s, confidence=%f", query, intent.Action, intent.Confidence)

	return map[string]interface{}{
		"response": response,
		"intent":   intent,
		"result":   result,
	}, nil
}

// executeAction executes the parsed action from NLP intent
func (asm *AutoStateManager) executeAction(ctx context.Context, intent *QueryIntent) (interface{}, error) {
	switch intent.Action {
	case "list":
		return asm.executeListAction(ctx, intent)
	case "create":
		return asm.executeCreateAction(ctx, intent)
	case "update":
		return asm.executeUpdateAction(ctx, intent)
	case "complete":
		return asm.executeCompleteAction(ctx, intent)
	case "delete":
		return asm.executeDeleteAction(ctx, intent)
	case "search":
		return asm.executeSearchAction(ctx, intent)
	case "status":
		return asm.executeStatusAction(ctx, intent)
	default:
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.unsupportedAction", map[string]interface{}{"Action": intent.Action}))
	}
}

// executeListAction lists the tasks that match every filter of the intent and
// fall in its time range
func (asm *AutoStateManager) executeListAction(ctx context.Context, intent *QueryIntent) (interface{}, error) {
	tasks, err := asm.veriYonetici.GorevListele(ctx, map[string]interface{}{})
	if err != nil {
		return nil, err
	}

	kept := make([]*Gorev, 0, len(tasks))
	for _, task := range tasks {
		if matchesFilters(task, intent.Filters) && inTimeRange(task.CreatedAt, intent.TimeRange) {
			kept = append(kept, task)
		}
	}

	return kept, nil
}

// inTimeRange reports whether the moment falls in the range; a nil range takes
// every moment
func inTimeRange(moment time.Time, timeRange *TimeRange) bool {
	if timeRange == nil {
		return true
	}
	if timeRange.Start != nil && moment.Before(*timeRange.Start) {
		return false
	}
	if timeRange.End != nil && moment.After(*timeRange.End) {
		return false
	}
	return true
}

// executeCreateAction creates a new task from natural language
func (asm *AutoStateManager) executeCreateAction(ctx context.Context, intent *QueryIntent) (interface{}, error) {
	// Extract task content from the query
	content := asm.nlpProcessor.ExtractTaskContent(intent.Raw)

	// Validate required fields
	title, ok := content["title"].(string)
	if !ok || title == "" {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.taskTitleRequired"))
	}

	// Create task parameters
	taskParams := map[string]interface{}{
		"title":      title,
		"status":     constants.TaskStatusPending,
		"created_at": time.Now(),
	}

	// Add optional fields
	if desc, ok := content["description"].(string); ok && desc != "" {
		taskParams["description"] = desc
	}

	if dueDate, ok := content["due_date"].(string); ok && dueDate != "" {
		taskParams["due_date"] = dueDate
	}

	// The priority the query asks for is the one of the new task
	if oncelik, ok := intent.Filters["oncelik"].(string); ok {
		taskParams["priority"] = oncelik
	}

	// Create the task
	taskID, err := asm.veriYonetici.GorevOlustur(ctx, taskParams)
	if err != nil {
		return nil, err
	}

	// Record the creation
	if asm.aiContextManager != nil {
		if recErr := asm.aiContextManager.recordInteraction(ctx, taskID, nlpIleOlusturma, map[string]interface{}{
			"original_query":    intent.Raw,
			"extracted_content": content,
			"timestamp":         time.Now(),
		}); recErr != nil {
			log.Printf("Failed to record AI interaction (nlp_create): taskID=%s, error=%v", taskID, recErr)
		}
	}

	return title, nil
}

// executeUpdateAction updates the tasks the references of the intent name
func (asm *AutoStateManager) executeUpdateAction(ctx context.Context, intent *QueryIntent) (interface{}, error) {
	tasks, unresolved, err := asm.referencedTasks(ctx, intent, "error.taskReferenceRequiredUpdate")
	if err != nil {
		return nil, err
	}

	// Extract update content
	content := asm.nlpProcessor.ExtractTaskContent(intent.Raw)
	updateParams := make(map[string]interface{})

	// Apply updates
	if title, ok := content["title"].(string); ok && title != "" {
		updateParams["title"] = title
	}

	if desc, ok := content["description"].(string); ok && desc != "" {
		updateParams["description"] = desc
	}

	// The status and the priority the query asks for are written to the tasks
	if durum, ok := intent.Filters["durum"].(string); ok {
		updateParams["status"] = durum
	}
	if oncelik, ok := intent.Filters["oncelik"].(string); ok {
		updateParams["priority"] = oncelik
	}

	if durum, ok := updateParams["status"].(string); ok {
		if err := asm.gecisiKontrolEt(ctx, tasks, durum); err != nil {
			return nil, err
		}
	}

	for _, task := range tasks {
		if err := asm.veriYonetici.GorevGuncelle(ctx, task.ID, updateParams); err != nil {
			return nil, err
		}
	}

	return &taskActionOutcome{Tasks: tasks, Unresolved: unresolved}, nil
}

// executeCompleteAction marks the tasks the references of the intent name as completed
func (asm *AutoStateManager) executeCompleteAction(ctx context.Context, intent *QueryIntent) (interface{}, error) {
	tasks, unresolved, err := asm.referencedTasks(ctx, intent, "error.taskReferenceRequiredCompletion")
	if err != nil {
		return nil, err
	}

	if err := asm.gecisiKontrolEt(ctx, tasks, constants.TaskStatusCompleted); err != nil {
		return nil, err
	}

	for _, task := range tasks {
		if err := asm.veriYonetici.GorevGuncelle(ctx, task.ID, map[string]interface{}{"status": constants.TaskStatusCompleted}); err != nil {
			return nil, err
		}

		// Trigger auto-completion check for parent
		if err := asm.OnTaskCompleted(ctx, task.ID); err != nil {
			log.Printf("Failed to check parent completion: taskID=%s, error=%v", task.ID, err)
		}
	}

	return &taskActionOutcome{Tasks: tasks, Unresolved: unresolved}, nil
}

// gecisiKontrolEt reports the mistake of the caller when the rule of a change of status
// holds one of the tasks of a query back: the action of the query then writes nothing,
// none of its tasks. The refusal is logged too, because a query which is not carried out
// is answered as a search
func (asm *AutoStateManager) gecisiKontrolEt(ctx context.Context, tasks []*Gorev, durum string) error {
	for _, task := range tasks {
		if err := durumGecisiniKontrolEt(ctx, asm.veriYonetici, task, durum); err != nil {
			if IsInvalidInput(err) {
				log.Printf("The query would move the task %s to %s: the rule of a change of status holds it back, %v", task.ID, durum, err)
			}
			return err
		}
	}
	return nil
}

// executeDeleteAction deletes the tasks the references of the intent name
func (asm *AutoStateManager) executeDeleteAction(ctx context.Context, intent *QueryIntent) (interface{}, error) {
	tasks, unresolved, err := asm.referencedTasks(ctx, intent, "error.taskReferenceRequiredDeletion")
	if err != nil {
		return nil, err
	}

	for _, task := range tasks {
		if err := asm.veriYonetici.GorevSil(ctx, task.ID); err != nil {
			return nil, err
		}

		// Clear any active timers
		asm.clearInactivityTimer(task.ID)
	}

	return &taskActionOutcome{Tasks: tasks, Unresolved: unresolved}, nil
}

// executeSearchAction searches for tasks
func (asm *AutoStateManager) executeSearchAction(ctx context.Context, intent *QueryIntent) (interface{}, error) {
	// Use the list action with search-specific filters
	return asm.executeListAction(ctx, intent)
}

// executeStatusAction shows the status of the tasks the references of the intent
// name, or of the workspace when the query names none
func (asm *AutoStateManager) executeStatusAction(ctx context.Context, intent *QueryIntent) (interface{}, error) {
	refs, _ := intent.Parameters["task_references"].([]string)
	if len(refs) == 0 {
		return asm.executeListAction(ctx, intent)
	}

	tasks, unresolved, err := asm.resolveTaskReferences(ctx, refs)
	if err != nil {
		return nil, err
	}
	return &taskActionOutcome{Tasks: tasks, Unresolved: unresolved}, nil
}

// taskActionOutcome is what an action made of the task references of a query
type taskActionOutcome struct {
	// Tasks are the tasks the action was applied to
	Tasks []*Gorev `json:"tasks"`
	// Unresolved are the references that name no task, with the reason
	Unresolved []*UnresolvedReference `json:"unresolved"`
}

// UnresolvedReference is a task reference that names no task. It is the error of a
// lookup that finds nothing, and an action reports it next to the tasks it found
type UnresolvedReference struct {
	Reference string `json:"reference"`
	Reason    string `json:"reason"`
}

func (u *UnresolvedReference) Error() string {
	return u.Reason
}

// referencedTasks resolves the task references of the intent to the tasks they name.
// A query without a reference fails with the message under missingKey
func (asm *AutoStateManager) referencedTasks(ctx context.Context, intent *QueryIntent, missingKey string) ([]*Gorev, []*UnresolvedReference, error) {
	refs, ok := intent.Parameters["task_references"].([]string)
	if !ok || len(refs) == 0 {
		return nil, nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), missingKey))
	}
	return asm.resolveTaskReferences(ctx, refs)
}

// resolveTaskReferences resolves every reference to the tasks it names, each task once
// however many references name it. The references that name no task come back as
// unresolved; an error means a lookup failed and nothing was resolved
func (asm *AutoStateManager) resolveTaskReferences(ctx context.Context, refs []string) ([]*Gorev, []*UnresolvedReference, error) {
	tasks := make([]*Gorev, 0, len(refs))
	seen := make(map[string]bool, len(refs))
	var unresolved []*UnresolvedReference
	for _, ref := range refs {
		found, err := asm.resolveTaskReference(ctx, ref)
		var notFound *UnresolvedReference
		switch {
		case errors.As(err, &notFound):
			unresolved = append(unresolved, notFound)
		case err != nil:
			return nil, nil, err
		}
		for _, task := range found {
			if !seen[task.ID] {
				seen[task.ID] = true
				tasks = append(tasks, task)
			}
		}
	}
	return tasks, unresolved, nil
}

// resolveTaskReference resolves one reference to the tasks it names. parseTaskReferences
// writes an ID as id:<ID>, a quoted title as title:<title> and a recent task as
// recent:<count>; anything else is an ID. A reference that names no task fails with an
// *UnresolvedReference
func (asm *AutoStateManager) resolveTaskReference(ctx context.Context, ref string) ([]*Gorev, error) {
	switch {
	case strings.HasPrefix(ref, "title:"):
		return asm.tasksByTitle(ctx, ref)
	case strings.HasPrefix(ref, "recent:"):
		return asm.recentTasks(ctx, ref)
	}
	return asm.tasksByID(ctx, ref)
}

// tasksByID returns the task with the ID an id:<ID> or bare reference names
func (asm *AutoStateManager) tasksByID(ctx context.Context, ref string) ([]*Gorev, error) {
	id := strings.TrimPrefix(ref, "id:")
	task, err := asm.veriYonetici.GorevDetay(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &UnresolvedReference{Reference: ref, Reason: i18n.TEntityNotFoundByID(i18n.FromContext(ctx), "task", id)}
	}
	if err != nil {
		return nil, err
	}
	return []*Gorev{task}, nil
}

// tasksByTitle returns the most recent task with the title a reference names. The
// search filter of the listing keeps the tasks that mention the title; the match is
// on the title itself, without regard to case
func (asm *AutoStateManager) tasksByTitle(ctx context.Context, ref string) ([]*Gorev, error) {
	title := strings.TrimPrefix(ref, "title:")
	tasks, err := asm.veriYonetici.GorevListele(ctx, map[string]interface{}{"search": title})
	if err != nil {
		return nil, err
	}
	for _, task := range tasks {
		if strings.EqualFold(task.Title, title) {
			return []*Gorev{task}, nil
		}
	}
	return nil, &UnresolvedReference{Reference: ref, Reason: i18n.TWithLang(i18n.FromContext(ctx), "error.noTaskFoundWithTitle", map[string]interface{}{"Title": title})}
}

// recentTasks returns the count most recent tasks a recent:<count> reference names. The
// listing gives the tasks by creation date, the most recent first
func (asm *AutoStateManager) recentTasks(ctx context.Context, ref string) ([]*Gorev, error) {
	count := 1
	if c, err := strconv.Atoi(strings.TrimPrefix(ref, "recent:")); err == nil {
		count = c
	}
	if count < 1 {
		count = 1
	}

	tasks, err := asm.veriYonetici.GorevListele(ctx, map[string]interface{}{})
	if err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return nil, &UnresolvedReference{Reference: ref, Reason: i18n.TWithLang(i18n.FromContext(ctx), "error.noRecentTasksFound")}
	}
	if len(tasks) > count {
		tasks = tasks[:count]
	}
	return tasks, nil
}
