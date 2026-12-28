package gorev

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// AIInteraction represents a single AI interaction with a task
type AIInteraction struct {
	ID         string    `json:"id"`
	GorevID    string    `json:"gorev_id"`
	ActionType string    `json:"action_type"`
	Context    string    `json:"context,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
}

// AIContext represents the current AI session context
type AIContext struct {
	ActiveTaskID string                 `json:"active_task_id,omitempty"`
	RecentTasks  []string               `json:"recent_tasks"`
	SessionData  map[string]interface{} `json:"session_data"`
	LastUpdated  time.Time              `json:"last_updated"`
}

// AIContextSummary provides a summary optimized for AI usage
type AIContextSummary struct {
	ActiveTask     *Gorev   `json:"active_task,omitempty"`
	RecentTasks    []*Gorev `json:"recent_tasks"`
	WorkingProject *Proje   `json:"working_project,omitempty"`
	SessionSummary struct {
		Created   int `json:"created"`
		Updated   int `json:"updated"`
		Completed int `json:"completed"`
	} `json:"session_summary"`
	NextPriorities []*Gorev `json:"next_priorities"`
	Blockers       []*Gorev `json:"blockers"`
}

// AIContextYonetici manages AI context and interactions
type AIContextYonetici struct {
	veriYonetici VeriYoneticiInterface
	mu           sync.RWMutex // Protects concurrent access to context operations
}

// YeniAIContextYonetici creates a new AI context manager
func YeniAIContextYonetici(vy VeriYoneticiInterface) *AIContextYonetici {
	return &AIContextYonetici{
		veriYonetici: vy,
	}
}

// SetActiveTask sets the active task for the AI session. The task is named as every
// method names one, by a full or a short ID; the context holds its full ID. A task which
// is pending moves to in progress when it becomes the active one, unless it waits for a
// task that is not completed (see beklemedeOlanGoreviBaslat)
func (acy *AIContextYonetici) SetActiveTask(ctx context.Context, taskID string) error {
	acy.mu.Lock()
	defer acy.mu.Unlock()

	// Validate task exists
	gorev, err := acy.veriYonetici.GorevGetir(ctx, taskID)
	if err != nil {
		return err
	}

	// Get current context
	context, err := acy.getContextUnsafe(ctx)
	if err != nil {
		// Initialize new context if not exists
		context = &AIContext{
			RecentTasks: []string{},
			SessionData: make(map[string]interface{}),
		}
	}

	// Update context
	context.ActiveTaskID = gorev.ID
	context.LastUpdated = time.Now()

	// Add to recent tasks if not already there
	if !contains(context.RecentTasks, gorev.ID) {
		context.RecentTasks = append([]string{gorev.ID}, context.RecentTasks...)
		if len(context.RecentTasks) > constants.MaxRecentTasks {
			context.RecentTasks = context.RecentTasks[:constants.MaxRecentTasks]
		}
	}

	// Save context
	if err := acy.saveContextUnsafe(ctx, context); err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.contextSaveFailed", map[string]interface{}{"Error": err}))
	}

	// Record interaction
	if err := acy.recordInteraction(ctx, gorev.ID, constants.InteractionSetActive, nil); err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.interactionSaveFailed", map[string]interface{}{"Error": err}))
	}

	return acy.beklemedeOlanGoreviBaslat(ctx, gorev)
}

// GetActiveTask returns the current active task
func (acy *AIContextYonetici) GetActiveTask(ctx context.Context) (*Gorev, error) {
	acy.mu.RLock()
	defer acy.mu.RUnlock()

	context, err := acy.getContextUnsafe(ctx)
	if err != nil {
		return nil, err
	}

	if context.ActiveTaskID == "" {
		return nil, nil
	}

	return acy.veriYonetici.GorevGetir(ctx, context.ActiveTaskID)
}

// GetRecentTasks returns the recent tasks interacted with
func (acy *AIContextYonetici) GetRecentTasks(ctx context.Context, limit int) ([]*Gorev, error) {
	acy.mu.RLock()
	defer acy.mu.RUnlock()

	context, err := acy.getContextUnsafe(ctx)
	if err != nil {
		return nil, err
	}

	if limit <= 0 || limit > len(context.RecentTasks) {
		limit = len(context.RecentTasks)
	}

	tasks := make([]*Gorev, 0, limit)
	for i := 0; i < limit; i++ {
		gorev, err := acy.veriYonetici.GorevGetir(ctx, context.RecentTasks[i])
		if err != nil {
			continue // Skip if task not found
		}
		tasks = append(tasks, gorev)
	}

	return tasks, nil
}

// GetContextSummary returns an AI-optimized summary of the current context
func (acy *AIContextYonetici) GetContextSummary(ctx context.Context) (*AIContextSummary, error) {
	summary := &AIContextSummary{}

	// Get active task
	activeTask, _ := acy.GetActiveTask(ctx)
	summary.ActiveTask = activeTask

	// Get recent tasks
	recentTasks, _ := acy.GetRecentTasks(ctx, constants.DefaultRecentTaskLimit)
	summary.RecentTasks = recentTasks

	// Get working project
	if activeTask != nil && activeTask.ProjeID != "" {
		proje, _ := acy.veriYonetici.ProjeGetir(ctx, activeTask.ProjeID)
		summary.WorkingProject = proje
	}

	// What the session did to the tasks, from the interactions
	interactions, err := acy.getSessionInteractions(ctx)
	if err == nil {
		for _, interaction := range interactions {
			switch interaction.oturumEylemi() {
			case oturumOlusturdu:
				summary.SessionSummary.Created++
			case oturumGuncelledi:
				summary.SessionSummary.Updated++
			case oturumTamamladi:
				summary.SessionSummary.Completed++
			}
		}
	}

	// Get next priorities (high priority, not completed)
	gorevler, _ := acy.veriYonetici.GorevleriGetir(ctx, constants.TaskStatusPending, "", "")
	// A blocker is a task which a link that is not completed holds back: the counts
	// of the links of the tasks are filled before they are read
	bagimlilikSayilariniIsaretle(acy.veriYonetici, gorevler)
	for _, g := range gorevler {
		if g.Priority == constants.PriorityHigh {
			summary.NextPriorities = append(summary.NextPriorities, g)
			if len(summary.NextPriorities) >= constants.MaxSummaryItems {
				break
			}
		}
	}

	// Get blockers (tasks with unfinished dependencies)
	for _, g := range gorevler {
		if g.UncompletedDependencyCount > 0 {
			summary.Blockers = append(summary.Blockers, g)
			if len(summary.Blockers) >= constants.MaxSummaryItems {
				break
			}
		}
	}

	return summary, nil
}

// RecordTaskView records when a task is viewed, and starts the task when it is pending
// and nothing holds it back (see beklemedeOlanGoreviBaslat). The task is named as every
// method names one, by a full or a short ID; the record holds its full ID
func (acy *AIContextYonetici) RecordTaskView(ctx context.Context, taskID string) error {
	// Get task, so that the record names the task by its full ID
	gorev, err := acy.veriYonetici.GorevGetir(ctx, taskID)
	if err != nil {
		return err
	}

	// Record interaction
	if err := acy.recordInteraction(ctx, gorev.ID, constants.InteractionViewed, nil); err != nil {
		return err
	}

	// A task which is pending moves to in progress when it is viewed
	if err := acy.beklemedeOlanGoreviBaslat(ctx, gorev); err != nil {
		return err
	}

	// The view notes the time of the last interaction and puts the task in front of the
	// recent ones
	if err := acy.updateLastInteraction(ctx, gorev.ID); err != nil {
		return err
	}
	return acy.addToRecentTasks(ctx, gorev.ID)
}

// beklemedeOlanGoreviBaslat moves a task which is pending to in progress and records the
// change. A task which waits for one that is not completed is left as it is: the rule of
// a change of status holds when a task is viewed or made the active one, as it holds for
// a tool which changes the status
func (acy *AIContextYonetici) beklemedeOlanGoreviBaslat(ctx context.Context, gorev *Gorev) error {
	basladi, err := otomatikBaslat(ctx, acy.veriYonetici, gorev)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.autoStatusUpdateFailed", map[string]interface{}{"Error": err}))
	}
	if !basladi {
		return nil
	}

	// Record the state change
	return acy.recordInteraction(ctx, gorev.ID, constants.InteractionUpdated, map[string]interface{}{
		"auto_state_change": true,
		"from":              constants.TaskStatusPending,
		"to":                constants.TaskStatusInProgress,
	})
}

// oturumEylemi names what an interaction did to a task, for the summary of a session
type oturumEylemi int

const (
	oturumDegisikligiYok oturumEylemi = iota
	oturumOlusturdu
	oturumGuncelledi
	oturumTamamladi
)

// The actions of the interactions which the batch processor records, besides
// the actions of one call on one task (constants.Interaction...)
const (
	topluGuncelleme    = "batch_update"
	topluDurumDegisimi = "bulk_status_change"
	topluEtiketIslemi  = "bulk_tag_operation"
	topluSilme         = "bulk_delete"
)

// oturumEylemi says which counter of the summary of a session an interaction counts in. A
// view, a search or a deletion counts in none of them
func (i *AIInteraction) oturumEylemi() oturumEylemi {
	switch i.ActionType {
	case constants.InteractionCreated:
		return oturumOlusturdu
	case constants.InteractionCompleted:
		return oturumTamamladi
	case constants.InteractionUpdated, topluEtiketIslemi:
		return oturumGuncelledi
	case topluGuncelleme, topluDurumDegisimi:
		// The record of either names the status the tasks moved to
		if topluTamamladi(i.Context) {
			return oturumTamamladi
		}
		return oturumGuncelledi
	}
	return oturumDegisikligiYok
}

// topluTamamladi says whether a record of the batch processor names the status completed
// under the key of its operation: the tasks were updated to it, or moved to it
func topluTamamladi(kayit string) bool {
	var degisim struct {
		Status    string `json:"status"`
		NewStatus string `json:"new_status"`
	}
	return json.Unmarshal([]byte(kayit), &degisim) == nil &&
		(degisim.Status == constants.TaskStatusCompleted || degisim.NewStatus == constants.TaskStatusCompleted)
}

// Helper functions

func (acy *AIContextYonetici) GetContext(ctx context.Context) (*AIContext, error) {
	acy.mu.RLock()
	defer acy.mu.RUnlock()
	return acy.getContextUnsafe(ctx)
}

func (acy *AIContextYonetici) saveContext(ctx context.Context, context *AIContext) error {
	acy.mu.Lock()
	defer acy.mu.Unlock()
	return acy.saveContextUnsafe(ctx, context)
}

// getContextUnsafe is the internal method without mutex protection
func (acy *AIContextYonetici) getContextUnsafe(ctx context.Context) (*AIContext, error) {
	return acy.veriYonetici.AIContextGetir(ctx)
}

// saveContextUnsafe is the internal method without mutex protection
func (acy *AIContextYonetici) saveContextUnsafe(ctx context.Context, context *AIContext) error {
	return acy.veriYonetici.AIContextKaydet(ctx, context)
}

func (acy *AIContextYonetici) RecordInteraction(ctx context.Context, taskID, actionType string, context interface{}) error {
	return acy.recordInteraction(ctx, taskID, actionType, context)
}

// recordInteraction is the internal method for recording interactions
func (acy *AIContextYonetici) recordInteraction(ctx context.Context, taskID, actionType string, context interface{}) error {
	// Convert context to JSON string if provided
	contextJSON := ""
	if context != nil {
		if ctxBytes, err := json.Marshal(context); err == nil {
			contextJSON = string(ctxBytes)
		}
	}

	interaction := &AIInteraction{
		ID:         "", // Will be auto-generated by database
		GorevID:    taskID,
		ActionType: actionType,
		Context:    contextJSON,
		Timestamp:  time.Now(),
	}

	return acy.veriYonetici.AIInteractionKaydet(ctx, interaction)
}

func (acy *AIContextYonetici) getSessionInteractions(ctx context.Context) ([]*AIInteraction, error) {
	return acy.veriYonetici.AIInteractionlariGetir(ctx, constants.MaxInteractionHistory) // Get last 50 interactions for session
}

func (acy *AIContextYonetici) updateLastInteraction(ctx context.Context, taskID string) error {
	return acy.veriYonetici.AILastInteractionGuncelle(ctx, taskID, time.Now())
}

func (acy *AIContextYonetici) addToRecentTasks(ctx context.Context, taskID string) error {
	// Get current AI context
	context, err := acy.GetContext(ctx)
	if err != nil {
		// If no context exists, create new one
		context = &AIContext{
			RecentTasks: []string{},
		}
	}

	// Remove taskID if it already exists (to move it to front)
	newRecentTasks := []string{}
	for _, id := range context.RecentTasks {
		if id != taskID {
			newRecentTasks = append(newRecentTasks, id)
		}
	}

	// Add taskID to front
	context.RecentTasks = append([]string{taskID}, newRecentTasks...)

	// Keep only last 10 tasks
	if len(context.RecentTasks) > constants.MaxRecentTasks {
		context.RecentTasks = context.RecentTasks[:constants.MaxRecentTasks]
	}

	// Save updated context
	return acy.saveContext(ctx, context)
}

// BatchUpdate represents a single update in a batch operation
type BatchUpdate struct {
	ID      string                 `json:"id"`
	Updates map[string]interface{} `json:"updates"`
}

// BatchUpdate performs multiple task updates in a single operation
func (acy *AIContextYonetici) BatchUpdate(ctx context.Context, updates []BatchUpdate) (*BatchUpdateResult, error) {
	result := &BatchUpdateResult{
		Successful: []string{},
		Failed:     []BatchUpdateError{},
	}

	for _, update := range updates {
		// The task is named as every method names one, by a full or a short ID; what is
		// written and answered names it by its full ID
		gorev, err := acy.veriYonetici.GorevGetir(ctx, update.ID)
		if err != nil {
			result.Failed = append(result.Failed, BatchUpdateError{
				TaskID: update.ID,
				Error:  err.Error(),
			})
			continue
		}

		// Apply updates based on fields
		updateFields := make(map[string]interface{})

		// Validate and collect all supported field updates
		if durum, ok := update.Updates["status"].(string); ok {
			// Validate status values
			validStatuses := constants.GetValidTaskStatuses()
			isValid := false
			for _, status := range validStatuses {
				if durum == status {
					isValid = true
					break
				}
			}
			if !isValid {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: update.ID,
					Error:  i18n.TWithLang(i18n.FromContext(ctx), "error.invalidStatusBatch", map[string]interface{}{"Status": durum}),
				})
				continue
			}
			// The rules of a change of status hold for a task among many, as for one
			if err := durumGecisiniKontrolEt(ctx, acy.veriYonetici, gorev, durum); err != nil {
				result.Failed = append(result.Failed, BatchUpdateError{TaskID: gorev.ID, Error: err.Error()})
				continue
			}
			updateFields["status"] = durum
		}

		if oncelik, ok := update.Updates["priority"].(string); ok {
			// Validate priority values
			validPriorities := constants.GetValidPriorities()
			isValid := false
			for _, priority := range validPriorities {
				if oncelik == priority {
					isValid = true
					break
				}
			}
			if !isValid {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: update.ID,
					Error:  i18n.TWithLang(i18n.FromContext(ctx), "error.invalidPriorityBatch", map[string]interface{}{"Priority": oncelik}),
				})
				continue
			}
			updateFields["priority"] = oncelik
		}

		if baslik, ok := update.Updates["title"].(string); ok {
			if strings.TrimSpace(baslik) == "" {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: update.ID,
					Error:  i18n.TWithLang(i18n.FromContext(ctx), "error.titleCannotBeEmpty"),
				})
				continue
			}
			updateFields["title"] = baslik
		}

		if aciklama, ok := update.Updates["description"].(string); ok {
			updateFields["description"] = aciklama
		}

		if sonTarih, ok := update.Updates["due_date"].(string); ok {
			if sonTarih != "" {
				// Validate date format (YYYY-MM-DD)
				if _, err := time.Parse("2006-01-02", sonTarih); err != nil {
					result.Failed = append(result.Failed, BatchUpdateError{
						TaskID: update.ID,
						Error:  i18n.TWithLang(i18n.FromContext(ctx), "error.invalidDateFormatBatch", map[string]interface{}{"Date": sonTarih}),
					})
					continue
				}
			}
			updateFields["due_date"] = sonTarih
		}

		// Apply all validated updates at once
		if len(updateFields) > 0 {
			if err := acy.veriYonetici.GorevGuncelle(ctx, gorev.ID, updateFields); err != nil {
				result.Failed = append(result.Failed, BatchUpdateError{
					TaskID: update.ID,
					Error:  i18n.TWithLang(i18n.FromContext(ctx), "error.taskUpdateError", map[string]interface{}{"Error": err}),
				})
				continue
			}
		}

		result.Successful = append(result.Successful, gorev.ID)

		// Record batch operation. Best effort: the update itself succeeded.
		if err := acy.recordInteraction(ctx, gorev.ID, "bulk_operation", update.Updates); err != nil {
			log.Printf("Warning: failed to record the bulk operation on task %s: %v", gorev.ID, err)
		}
	}

	result.TotalProcessed = len(updates)
	return result, nil
}

// NLPQuery answers a query in natural language with the tasks it asks for. A query
// which holds one of the phrases of the AI context, as "bugün" or "son
// oluşturduğum", or of a listing, as "yüksek öncelik", "tamamlanan" or
// "gecikmiş", is answered as that phrase asks; of two phrases in one query, the
// one which the query names first answers. One which names a tag, with "etiket:"
// or "tag:", gives the tasks which hold it; one which names a project gives none.
// Every other query gives the tasks whose title or description holds each of its
// words
func (acy *AIContextYonetici) NLPQuery(ctx context.Context, query string) ([]*Gorev, error) {
	// Normalize the query to lowercase for easier matching
	normalizedQuery := strings.ToLower(query)

	// Define query patterns and their corresponding actions
	patterns := map[string]func() ([]*Gorev, error){
		"bugün": func() ([]*Gorev, error) {
			// Tasks interacted with today
			interactions, err := acy.getTodayInteractions(ctx)
			if err != nil {
				return nil, err
			}
			return acy.getTasksFromInteractions(ctx, interactions)
		},
		"son oluşturduğum": func() ([]*Gorev, error) {
			// Last created task
			return acy.getLastCreatedTasks(ctx, constants.LastCreatedCount)
		},
		"son oluşturulan": func() ([]*Gorev, error) {
			// Recently created tasks
			return acy.getLastCreatedTasks(ctx, constants.RecentlyCreatedCount)
		},
		"yüksek öncelik": func() ([]*Gorev, error) {
			// Tasks of high priority, whatever their status
			return acy.tasksWhich(ctx, func(task *Gorev) bool { return task.Priority == constants.PriorityHigh })
		},
		"tamamlanmamış": func() ([]*Gorev, error) {
			// The tasks which are not completed: pending or in progress
			return acy.tasksWhich(ctx, func(task *Gorev) bool {
				return task.Status == constants.TaskStatusPending || task.Status == constants.TaskStatusInProgress
			})
		},
		"devam eden": func() ([]*Gorev, error) {
			// In progress tasks
			return acy.veriYonetici.GorevleriGetir(ctx, constants.TaskStatusInProgress, "", "")
		},
		"tamamlanan": func() ([]*Gorev, error) {
			// Completed tasks
			return acy.veriYonetici.GorevleriGetir(ctx, constants.TaskStatusCompleted, "", "")
		},
		"blokaj": func() ([]*Gorev, error) {
			// The tasks which wait for a task that is not completed
			gorevler, err := acy.veriYonetici.GorevleriGetir(ctx, "", "", "")
			if err != nil {
				return nil, err
			}
			bagimlilikSayilariniIsaretle(acy.veriYonetici, gorevler)
			var blocked []*Gorev
			for _, g := range gorevler {
				if g.UncompletedDependencyCount > 0 {
					blocked = append(blocked, g)
				}
			}
			return blocked, nil
		},
		"acil": func() ([]*Gorev, error) {
			// Urgent tasks (due soon)
			return acy.veriYonetici.GorevleriGetir(ctx, "", "", "acil")
		},
		"gecikmiş": func() ([]*Gorev, error) {
			// Overdue tasks
			return acy.veriYonetici.GorevleriGetir(ctx, "", "", "gecmis")
		},
	}

	// Of the phrases the query holds, the one it names first answers
	// A phrase holds inside a longer word, as "yüksek öncelik" does in "yüksek öncelikli"
	if phrase, named := firstPhraseNamed(normalizedQuery, patterns, strings.Index); named {
		return patterns[phrase]()
	}

	// Check for tag queries
	if strings.Contains(normalizedQuery, "etiket:") || strings.Contains(normalizedQuery, "tag:") {
		// Extract tag name
		parts := strings.Split(normalizedQuery, ":")
		if len(parts) > 1 {
			tagName := strings.TrimSpace(parts[1])
			// Filter by tag - we need to filter the results manually
			allTasks, err := acy.veriYonetici.GorevleriGetir(ctx, "", "", "")
			if err != nil {
				return nil, err
			}
			var taggedTasks []*Gorev
			for _, task := range allTasks {
				for _, tag := range task.Tags {
					if strings.EqualFold(tag.Name, tagName) {
						taggedTasks = append(taggedTasks, task)
						break
					}
				}
			}
			return taggedTasks, nil
		}
	}

	// Check for project-specific queries
	if strings.Contains(normalizedQuery, "proje:") || strings.Contains(normalizedQuery, "project:") {
		// This would need project name search functionality
		// For now, return empty
		return []*Gorev{}, nil
	}

	// Default: search in task titles and descriptions
	allTasks, err := acy.veriYonetici.GorevleriGetir(ctx, "", "", "")
	if err != nil {
		return nil, err
	}

	var matchedTasks []*Gorev
	searchTerms := strings.Fields(normalizedQuery)

	for _, task := range allTasks {
		taskText := strings.ToLower(task.Title + " " + task.Description)
		matched := true

		// Check if all search terms are present
		for _, term := range searchTerms {
			if !strings.Contains(taskText, term) {
				matched = false
				break
			}
		}

		if matched {
			matchedTasks = append(matchedTasks, task)
		}
	}

	return matchedTasks, nil
}

// Helper functions for NLP queries

// tasksWhich gives the tasks which keep holds: the listing of the data layer
// takes one status and no priority
func (acy *AIContextYonetici) tasksWhich(ctx context.Context, keep func(*Gorev) bool) ([]*Gorev, error) {
	allTasks, err := acy.veriYonetici.GorevleriGetir(ctx, "", "", "")
	if err != nil {
		return nil, err
	}

	var kept []*Gorev
	for _, task := range allTasks {
		if keep(task) {
			kept = append(kept, task)
		}
	}
	return kept, nil
}

func (acy *AIContextYonetici) getTodayInteractions(ctx context.Context) ([]*AIInteraction, error) {
	return acy.veriYonetici.AITodayInteractionlariGetir(ctx)
}

func (acy *AIContextYonetici) getTasksFromInteractions(ctx context.Context, interactions []*AIInteraction) ([]*Gorev, error) {
	seen := make(map[string]bool)
	var tasks []*Gorev

	for _, interaction := range interactions {
		if !seen[interaction.GorevID] {
			task, err := acy.veriYonetici.GorevGetir(ctx, interaction.GorevID)
			if err == nil {
				tasks = append(tasks, task)
				seen[interaction.GorevID] = true
			}
		}
	}

	return tasks, nil
}

func (acy *AIContextYonetici) getLastCreatedTasks(ctx context.Context, limit int) ([]*Gorev, error) {
	// Get all tasks sorted by creation date
	allTasks, err := acy.veriYonetici.GorevleriGetir(ctx, "", "", "")
	if err != nil {
		return nil, err
	}

	// Sort by creation date (newest first)
	sort.Slice(allTasks, func(i, j int) bool {
		return allTasks[i].CreatedAt.After(allTasks[j].CreatedAt)
	})

	// Return requested number of tasks
	if limit > len(allTasks) {
		limit = len(allTasks)
	}

	return allTasks[:limit], nil
}
