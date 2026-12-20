package gorev

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// SuggestionEngine provides intelligent suggestions for task management
type SuggestionEngine struct {
	veriYonetici     VeriYoneticiInterface
	aiContextManager *AIContextYonetici
}

// NewSuggestionEngine creates a new suggestion engine
func NewSuggestionEngine(vy VeriYoneticiInterface) *SuggestionEngine {
	return &SuggestionEngine{
		veriYonetici: vy,
	}
}

// SetAIContextManager sets the AI context manager for better suggestions
// aracCagrisi words the call of a tool as the action of a suggestion names it: the
// tool, then its parameters, each with the value the assistant gives it
func aracCagrisi(arac string, parametreler ...string) string {
	cagri := arac
	for i := 0; i+1 < len(parametreler); i += 2 {
		cagri += fmt.Sprintf(" %s='%s'", parametreler[i], parametreler[i+1])
	}
	return cagri
}

// oneriOncelikSkoru ranks the priority a suggestion names, as the answer of the
// suggestion engine words it
var oneriOncelikSkoru = map[string]int{
	"high":   constants.PriorityScoreHigh,
	"medium": constants.PriorityScoreMedium,
	"low":    constants.PriorityScoreLow,
}

func (se *SuggestionEngine) SetAIContextManager(acm *AIContextYonetici) {
	se.aiContextManager = acm
}

// Suggestion represents a suggested action
type Suggestion struct {
	Type        string                 `json:"type"`              // "next_action", "similar_task", "template", "deadline_risk"
	Priority    string                 `json:"priority"`          // "high", "medium", "low"
	Title       string                 `json:"title"`             // Human readable title
	Description string                 `json:"description"`       // Detailed description
	Action      string                 `json:"action"`            // Suggested action to take
	Context     map[string]interface{} `json:"context"`           // Additional context data
	Confidence  float64                `json:"confidence"`        // Confidence score (0-1)
	TaskID      string                 `json:"task_id,omitempty"` // Related task ID if applicable
}

// SuggestionRequest represents a request for suggestions
type SuggestionRequest struct {
	SessionID    string   `json:"session_id,omitempty"`
	ActiveTaskID string   `json:"active_task_id,omitempty"`
	Limit        int      `json:"limit,omitempty"`
	Types        []string `json:"types,omitempty"` // Filter by suggestion types
}

// SuggestionResponse contains suggestions and metadata
type SuggestionResponse struct {
	Suggestions   []Suggestion  `json:"suggestions"`
	TotalCount    int           `json:"total_count"`
	GeneratedAt   time.Time     `json:"generated_at"`
	ExecutionTime time.Duration `json:"execution_time"`
}

// GetSuggestions returns intelligent suggestions based on context. The title and the
// description of a suggestion come from the bundles, in the language of the context
func (se *SuggestionEngine) GetSuggestions(ctx context.Context, request SuggestionRequest) (*SuggestionResponse, error) {
	startTime := time.Now()

	log.Printf("Generating suggestions: sessionId=%s, activeTask=%s", request.SessionID, request.ActiveTaskID)

	var allSuggestions []Suggestion

	// Generate different types of suggestions
	if len(request.Types) == 0 || contains(request.Types, "next_action") {
		nextActions, err := se.generateNextActionSuggestions(ctx, request)
		if err != nil {
			log.Printf("Failed to generate next action suggestions: error=%v", err)
		} else {
			allSuggestions = append(allSuggestions, nextActions...)
		}
	}

	if len(request.Types) == 0 || contains(request.Types, "similar_task") {
		similarTasks, err := se.generateSimilarTaskSuggestions(ctx, request)
		if err != nil {
			log.Printf("Failed to generate similar task suggestions: error=%v", err)
		} else {
			allSuggestions = append(allSuggestions, similarTasks...)
		}
	}

	if len(request.Types) == 0 || contains(request.Types, "template") {
		templateSuggestions, err := se.generateTemplateSuggestions(ctx, request)
		if err != nil {
			log.Printf("Failed to generate template suggestions: error=%v", err)
		} else {
			allSuggestions = append(allSuggestions, templateSuggestions...)
		}
	}

	if len(request.Types) == 0 || contains(request.Types, "deadline_risk") {
		deadlineRisks, err := se.generateDeadlineRiskSuggestions(ctx, startTime, request)
		if err != nil {
			log.Printf("Failed to generate deadline risk suggestions: error=%v", err)
		} else {
			allSuggestions = append(allSuggestions, deadlineRisks...)
		}
	}

	// Sort by priority and confidence
	sort.Slice(allSuggestions, func(i, j int) bool {
		// First by priority (high > medium > low)
		if oneriOncelikSkoru[allSuggestions[i].Priority] != oneriOncelikSkoru[allSuggestions[j].Priority] {
			return oneriOncelikSkoru[allSuggestions[i].Priority] > oneriOncelikSkoru[allSuggestions[j].Priority]
		}
		// Then by confidence
		return allSuggestions[i].Confidence > allSuggestions[j].Confidence
	})

	// Apply limit
	limit := request.Limit
	if limit <= 0 {
		limit = constants.DefaultSuggestionLimit // Default limit
	}
	if len(allSuggestions) > limit {
		allSuggestions = allSuggestions[:limit]
	}

	response := &SuggestionResponse{
		Suggestions:   allSuggestions,
		TotalCount:    len(allSuggestions),
		GeneratedAt:   time.Now(),
		ExecutionTime: time.Since(startTime),
	}

	log.Printf("Suggestions generated: count=%d, duration=%v", len(allSuggestions), response.ExecutionTime)

	return response, nil
}

// generateNextActionSuggestions suggests next actions based on priorities and context
func (se *SuggestionEngine) generateNextActionSuggestions(ctx context.Context, request SuggestionRequest) ([]Suggestion, error) {
	var suggestions []Suggestion
	lang := i18n.FromContext(ctx)

	// Get high priority pending tasks
	gorevler, err := se.veriYonetici.GorevListele(ctx, map[string]interface{}{"status": constants.TaskStatusPending})
	if err != nil {
		return suggestions, err
	}

	// Filter for high priority tasks
	var highPriorityTasks []*Gorev
	for _, gorev := range gorevler {
		if gorev.Priority == constants.PriorityHigh {
			highPriorityTasks = append(highPriorityTasks, gorev)
		}
	}

	// Suggest starting high priority tasks
	for i, gorev := range highPriorityTasks {
		if i >= constants.MaxSuggestionsToShow { // Limit to top suggestions
			break
		}

		// Check if task can be started (no blocking dependencies)
		canStart, err := se.checkCanStartTask(gorev.ID)
		if err != nil {
			continue
		}

		if canStart {
			suggestions = append(suggestions, Suggestion{
				Type:        "next_action",
				Priority:    "high",
				Title:       i18n.TWithLang(lang, "suggestions.startHighPriorityTitle"),
				Description: i18n.TWithLang(lang, "suggestions.startHighPriorityDescription", map[string]interface{}{"Title": gorev.Title}),
				Action:      aracCagrisi(constants.ToolGorevGuncelle, constants.ParamID, gorev.ID, constants.ParamStatus, constants.TaskStatusInProgress),
				Context: map[string]interface{}{
					"task_title":    gorev.Title,
					"task_priority": gorev.Priority,
					"task_id":       gorev.ID,
				},
				Confidence: constants.ConfidenceVeryHigh,
				TaskID:     gorev.ID,
			})
		}
	}

	// Suggest completing tasks in progress
	devamEdenGorevler, err := se.veriYonetici.GorevListele(ctx, map[string]interface{}{"status": constants.TaskStatusInProgress})
	if err == nil {
		for i, gorev := range devamEdenGorevler {
			if i >= 2 { // Limit to top 2
				break
			}

			suggestions = append(suggestions, Suggestion{
				Type:        "next_action",
				Priority:    "medium",
				Title:       i18n.TWithLang(lang, "suggestions.completeInProgressTitle"),
				Description: i18n.TWithLang(lang, "suggestions.completeInProgressDescription", map[string]interface{}{"Title": gorev.Title}),
				Action:      aracCagrisi(constants.ToolGorevGuncelle, constants.ParamID, gorev.ID, constants.ParamStatus, constants.TaskStatusCompleted),
				Context: map[string]interface{}{
					"task_title": gorev.Title,
					"task_id":    gorev.ID,
				},
				Confidence: constants.ConfidenceMedium,
				TaskID:     gorev.ID,
			})
		}
	}

	return suggestions, nil
}

// generateSimilarTaskSuggestions detects similar tasks and suggests templates
func (se *SuggestionEngine) generateSimilarTaskSuggestions(ctx context.Context, request SuggestionRequest) ([]Suggestion, error) {
	var suggestions []Suggestion
	lang := i18n.FromContext(ctx)

	if request.ActiveTaskID == "" {
		return suggestions, nil
	}

	// Get active task
	activeTask, err := se.veriYonetici.GorevDetay(ctx, request.ActiveTaskID)
	if err != nil {
		return suggestions, err
	}

	// Find similar tasks based on title and description
	allTasks, err := se.veriYonetici.GorevListele(ctx, map[string]interface{}{})
	if err != nil {
		return suggestions, err
	}

	var similarTasks []*Gorev
	activeWords := extractKeywords(activeTask.Title + " " + activeTask.Description)

	for _, task := range allTasks {
		if task.ID == activeTask.ID {
			continue
		}

		taskWords := extractKeywords(task.Title + " " + task.Description)
		similarity := calculateSimilarity(activeWords, taskWords)

		if similarity > constants.SimilarityThreshold { // Similarity threshold
			similarTasks = append(similarTasks, task)
		}
	}

	// Suggest reviewing similar completed tasks
	for i, task := range similarTasks {
		if i >= constants.MaxSuggestionsToShow { // Limit to top suggestions
			break
		}

		if task.Status == constants.TaskStatusCompleted {
			suggestions = append(suggestions, Suggestion{
				Type:        "similar_task",
				Priority:    "medium",
				Title:       i18n.TWithLang(lang, "suggestions.similarCompletedTitle"),
				Description: i18n.TWithLang(lang, "suggestions.similarCompletedDescription", map[string]interface{}{"Title": task.Title}),
				Action:      aracCagrisi(constants.ToolGorevDetay, constants.ParamID, task.ID),
				Context: map[string]interface{}{
					"similar_task_title": task.Title,
					"similar_task_id":    task.ID,
					"active_task_id":     request.ActiveTaskID,
				},
				Confidence: constants.ConfidenceLow,
				TaskID:     task.ID,
			})
		}
	}

	return suggestions, nil
}

// generateTemplateSuggestions recommends templates based on task content
func (se *SuggestionEngine) generateTemplateSuggestions(ctx context.Context, request SuggestionRequest) ([]Suggestion, error) {
	var suggestions []Suggestion
	lang := i18n.FromContext(ctx)

	// Get available templates
	templates, err := se.veriYonetici.TemplateListele(ctx, "")
	if err != nil {
		return suggestions, err
	}

	// Analyze recent tasks to suggest relevant templates
	recentTasks, err := se.veriYonetici.GorevListele(ctx, map[string]interface{}{})
	if err != nil {
		return suggestions, err
	}

	// Simple keyword-based template matching
	keywordCounts := make(map[string]int)
	for _, task := range recentTasks {
		words := extractKeywords(task.Title + " " + task.Description)
		for _, word := range words {
			keywordCounts[word]++
		}
	}

	// Suggest templates based on frequent keywords
	for _, template := range templates {
		templateWords := extractKeywords(template.Name + " " + template.Definition)
		score := 0
		for _, word := range templateWords {
			score += keywordCounts[word]
		}

		if score >= 2 { // Minimum relevance threshold
			suggestions = append(suggestions, Suggestion{
				Type:        "template",
				Priority:    "low",
				Title:       i18n.TWithLang(lang, "suggestions.relevantTemplateTitle"),
				Description: i18n.TWithLang(lang, "suggestions.relevantTemplateDescription", map[string]interface{}{"Name": template.Name}),
				Action:      aracCagrisi(constants.ToolTemplateListele, constants.ParamCategory, template.Category),
				Context: map[string]interface{}{
					constants.ParamTemplateID: template.ID,
					"template_name":           template.Name,
					"template_category":       template.Category,
					"relevance_score":         score,
				},
				Confidence: float64(score) / constants.ConfidenceNormalizer, // Normalize score
				TaskID:     "",
			})
		}
	}

	return suggestions, nil
}

// daysUntilDue gives how many calendar days lie between today and the due date of a
// task: 0 for a task due today, negative once its date has passed. A due date is
// stored as the midnight of its day in UTC, and the days are counted by date, the way
// the quick filters of the task list count them
func daysUntilDue(now, due time.Time) int {
	year, month, day := now.UTC().Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	year, month, day = due.UTC().Date()
	dueDay := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	return int(dueDay.Sub(today).Hours() / 24)
}

// generateDeadlineRiskSuggestions analyzes deadline risks as of now
func (se *SuggestionEngine) generateDeadlineRiskSuggestions(ctx context.Context, now time.Time, request SuggestionRequest) ([]Suggestion, error) {
	var suggestions []Suggestion
	lang := i18n.FromContext(ctx)

	// Get tasks with deadlines
	allTasks, err := se.veriYonetici.GorevListele(ctx, map[string]interface{}{})
	if err != nil {
		return suggestions, err
	}

	var riskyTasks []*Gorev

	for _, task := range allTasks {
		if task.DueDate == nil || task.Status == constants.TaskStatusCompleted {
			continue
		}

		daysUntilDeadline := daysUntilDue(now, *task.DueDate)

		// Tasks due within 3 days are high risk, the ones due today the most
		if daysUntilDeadline >= 0 && daysUntilDeadline <= 3 {
			riskyTasks = append(riskyTasks, task)
		}

		// Overdue tasks are critical
		if daysUntilDeadline < 0 {
			suggestions = append(suggestions, Suggestion{
				Type:        "deadline_risk",
				Priority:    "high",
				Title:       i18n.TWithLang(lang, "suggestions.overdueTitle"),
				Description: i18n.TWithLang(lang, "suggestions.overdueDescription", map[string]interface{}{"Title": task.Title, "Days": -daysUntilDeadline}),
				Action:      aracCagrisi(constants.ToolGorevDetay, constants.ParamID, task.ID),
				Context: map[string]interface{}{
					"task_title":   task.Title,
					"task_id":      task.ID,
					"days_overdue": -daysUntilDeadline,
					"deadline":     task.DueDate.Format(constants.DateFormatISO),
				},
				Confidence: constants.ConfidenceVeryHigh,
				TaskID:     task.ID,
			})
		}
	}

	// Sort risky tasks by deadline proximity
	sort.Slice(riskyTasks, func(i, j int) bool {
		return riskyTasks[i].DueDate.Before(*riskyTasks[j].DueDate)
	})

	// Add deadline risk suggestions
	for i, task := range riskyTasks {
		if i >= constants.MaxSuggestionsToShow { // Limit to top suggestions
			break
		}

		daysUntil := daysUntilDue(now, *task.DueDate)
		suggestions = append(suggestions, Suggestion{
			Type:        "deadline_risk",
			Priority:    "high",
			Title:       i18n.TWithLang(lang, "suggestions.deadlineSoonTitle"),
			Description: i18n.TWithLang(lang, "suggestions.deadlineSoonDescription", map[string]interface{}{"Title": task.Title, "Days": daysUntil}),
			Action:      aracCagrisi(constants.ToolGorevGuncelle, constants.ParamID, task.ID, constants.ParamStatus, constants.TaskStatusInProgress),
			Context: map[string]interface{}{
				"task_title": task.Title,
				"task_id":    task.ID,
				"days_until": daysUntil,
				"deadline":   task.DueDate.Format(constants.DateFormatISO),
			},
			Confidence: constants.ConfidenceHigh,
			TaskID:     task.ID,
		})
	}

	return suggestions, nil
}

// Helper functions

func (se *SuggestionEngine) checkCanStartTask(taskID string) (bool, error) {
	// Simple check - if no blocking dependencies, task can start
	// This could be enhanced with more sophisticated dependency analysis
	dependencies, err := se.veriYonetici.GorevBagimlilikGetir(context.Background(), taskID)
	if err != nil {
		return true, nil // Assume can start if we can't check dependencies
	}

	for _, dep := range dependencies {
		if dep.Status != constants.TaskStatusCompleted {
			return false, nil
		}
	}

	return true, nil
}

func extractKeywords(text string) []string {
	// Simple keyword extraction - split on spaces and common separators
	words := strings.FieldsFunc(strings.ToLower(text), func(c rune) bool {
		return c == ' ' || c == ',' || c == '.' || c == ';' || c == ':' || c == '!' || c == '?'
	})

	// Filter out common stop words and short words
	stopWords := map[string]bool{
		"ve": true, "ile": true, "için": true, "bir": true, "bu": true, "şu": true,
		"the": true, "and": true, "or": true, "but": true, "in": true, "on": true, "at": true,
	}

	var keywords []string
	for _, word := range words {
		if len(word) > constants.MinWordLength && !stopWords[word] {
			keywords = append(keywords, word)
		}
	}

	return keywords
}

func calculateSimilarity(words1, words2 []string) float64 {
	if len(words1) == 0 || len(words2) == 0 {
		return 0.0
	}

	// Simple Jaccard similarity
	set1 := make(map[string]bool)
	for _, word := range words1 {
		set1[word] = true
	}

	set2 := make(map[string]bool)
	for _, word := range words2 {
		set2[word] = true
	}

	intersection := 0
	for word := range set1 {
		if set2[word] {
			intersection++
		}
	}

	union := len(set1) + len(set2) - intersection
	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
