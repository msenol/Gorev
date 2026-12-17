package gorev

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// NLPProcessor handles natural language queries for task management
type NLPProcessor struct {
	TimeZone *time.Location
}

// NewNLPProcessor creates a new NLP processor with the system timezone
func NewNLPProcessor() *NLPProcessor {
	return &NLPProcessor{
		TimeZone: time.Local,
	}
}

// QueryIntent represents the parsed intent from natural language
type QueryIntent struct {
	Action     string                 `json:"action"`
	Filters    map[string]interface{} `json:"filters"`
	Parameters map[string]interface{} `json:"parameters"`
	TimeRange  *TimeRange             `json:"time_range,omitempty"`
	Confidence float64                `json:"confidence"`
	Raw        string                 `json:"raw"`
	// Text is the query without the filter forms and phrases that became Filters
	Text string `json:"text"`
}

// TimeRange represents a parsed time range
type TimeRange struct {
	Start    *time.Time `json:"start,omitempty"`
	End      *time.Time `json:"end,omitempty"`
	Relative string     `json:"relative,omitempty"`
}

// ProcessQuery analyzes natural language and returns structured intent
func (nlp *NLPProcessor) ProcessQuery(query string) (*QueryIntent, error) {
	intent := &QueryIntent{
		Filters:    make(map[string]interface{}),
		Parameters: make(map[string]interface{}),
		Confidence: 0.0,
		Raw:        query,
	}

	// Normalize query
	normalized := strings.ToLower(strings.TrimSpace(query))

	// Parse time expressions first
	if timeRange := nlp.parseTimeExpressions(normalized); timeRange != nil {
		intent.TimeRange = timeRange
		intent.Confidence += constants.ConfidenceWeightMedium
	}

	// Parse action intent
	action := nlp.parseAction(normalized)
	if action != "" {
		intent.Action = action
		intent.Confidence += constants.ConfidenceWeightHigh
	}

	// Parse the filters of the query; what is left of it is the text to search for
	intent.Filters, intent.Text = nlp.searchFilters(normalized)
	if len(intent.Filters) > 0 {
		intent.Confidence += constants.ConfidenceWeightMedium
	}

	// Parse task references
	if refs := nlp.parseTaskReferences(normalized); len(refs) > 0 {
		intent.Parameters["task_references"] = refs
		intent.Confidence += constants.ConfidenceWeightLow
	}

	log.Printf("NLP Query processed: %s -> Action: %s, Confidence: %.2f",
		query, intent.Action, intent.Confidence)

	return intent, nil
}

// parseAction determines the main action from the query
func (nlp *NLPProcessor) parseAction(query string) string {
	actionPatterns := map[string][]string{
		"list": {
			"görevleri göster", "listele", "görevler", "ne var", "neler var",
			"show tasks", "list tasks", "what tasks", "tasks",
		},
		"create": {
			"görev oluştur", "yeni görev", "ekle", "oluştur", "yap",
			"create task", "new task", "add task", "make task",
		},
		"update": {
			"güncelle", "değiştir", "düzenle", "revize et",
			"update task", "modify", "edit", "change",
		},
		"complete": {
			"tamamla", "bitir", "kapat", "hallettim", "bitti",
			"complete", "finish", "close", "done",
		},
		"delete": {
			"sil", "kaldır", "iptal et",
			"delete", "remove", "cancel",
		},
		"search": {
			"ara", "bul", "araştır",
			"search", "find", "look for",
		},
		"status": {
			"durum", "durumu", "nasıl", "ne durumda",
			"status", "state", "how is",
		},
	}

	// First check for more specific multi-word patterns
	specificPatterns := []struct {
		action  string
		pattern string
	}{
		{"create", "create task"},
		{"create", "new task"},
		{"create", "add task"},
		{"create", "make task"},
		{"create", "görev oluştur"},
		{"create", "yeni görev"},
		{"update", "update task"},
		{"list", "show tasks"},
		{"list", "list tasks"},
		{"list", "görevleri göster"},
		{"complete", "complete task"},
		{"delete", "delete task"},
	}

	// Check specific patterns first
	for _, sp := range specificPatterns {
		if strings.Contains(query, sp.pattern) {
			return sp.action
		}
	}

	// Then check single word patterns
	for action, patterns := range actionPatterns {
		for _, pattern := range patterns {
			// Skip patterns that have already been checked as multi-word
			if len(strings.Fields(pattern)) > 1 {
				continue
			}
			if strings.Contains(query, pattern) {
				return action
			}
		}
	}

	return "list" // Default action
}

// parseTimeExpressions extracts time-related information
func (nlp *NLPProcessor) parseTimeExpressions(query string) *TimeRange {
	now := time.Now().In(nlp.TimeZone)

	// Turkish time expressions
	turkishPatterns := map[string]func() *TimeRange{
		"bugün": func() *TimeRange {
			start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, nlp.TimeZone)
			end := start.Add(24 * time.Hour).Add(-time.Nanosecond)
			return &TimeRange{Start: &start, End: &end, Relative: "today"}
		},
		"yarın": func() *TimeRange {
			tomorrow := now.Add(24 * time.Hour)
			start := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, nlp.TimeZone)
			end := start.Add(24 * time.Hour).Add(-time.Nanosecond)
			return &TimeRange{Start: &start, End: &end, Relative: "tomorrow"}
		},
		"dün": func() *TimeRange {
			yesterday := now.Add(-24 * time.Hour)
			start := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, nlp.TimeZone)
			end := start.Add(24 * time.Hour).Add(-time.Nanosecond)
			return &TimeRange{Start: &start, End: &end, Relative: "yesterday"}
		},
		"bu hafta": func() *TimeRange {
			weekday := int(now.Weekday())
			if weekday == 0 {
				weekday = 7
			} // Sunday = 7
			start := now.Add(-time.Duration(weekday-1) * 24 * time.Hour)
			start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, nlp.TimeZone)
			end := start.Add(7 * 24 * time.Hour).Add(-time.Nanosecond)
			return &TimeRange{Start: &start, End: &end, Relative: "this_week"}
		},
		"gelecek hafta": func() *TimeRange {
			weekday := int(now.Weekday())
			if weekday == 0 {
				weekday = 7
			}
			nextWeekStart := now.Add(time.Duration(7-weekday+1) * 24 * time.Hour)
			start := time.Date(nextWeekStart.Year(), nextWeekStart.Month(), nextWeekStart.Day(), 0, 0, 0, 0, nlp.TimeZone)
			end := start.Add(7 * 24 * time.Hour).Add(-time.Nanosecond)
			return &TimeRange{Start: &start, End: &end, Relative: "next_week"}
		},
	}

	// English time expressions
	englishPatterns := map[string]func() *TimeRange{
		"today":     turkishPatterns["bugün"],
		"tomorrow":  turkishPatterns["yarın"],
		"yesterday": turkishPatterns["dün"],
		"this week": turkishPatterns["bu hafta"],
		"next week": turkishPatterns["gelecek hafta"],
	}

	// Merge patterns
	allPatterns := make(map[string]func() *TimeRange)
	for k, v := range turkishPatterns {
		allPatterns[k] = v
	}
	for k, v := range englishPatterns {
		allPatterns[k] = v
	}

	for pattern, timeFunc := range allPatterns {
		if strings.Contains(query, pattern) {
			return timeFunc()
		}
	}

	// Parse specific dates (YYYY-MM-DD format)
	dateRegex := regexp.MustCompile(`(\d{4}-\d{2}-\d{2})`)
	if matches := dateRegex.FindStringSubmatch(query); len(matches) > 1 {
		if date, err := time.Parse("2006-01-02", matches[1]); err == nil {
			date = date.In(nlp.TimeZone)
			start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, nlp.TimeZone)
			end := start.Add(24 * time.Hour).Add(-time.Nanosecond)
			return &TimeRange{Start: &start, End: &end, Relative: "specific_date"}
		}
	}

	return nil
}

// searchFilterKeys names the key:value forms of the gorev_search filters that a query
// carries: the key gorev_search knows and the English word a client writes instead
var searchFilterKeys = map[string]string{
	"durum":    "durum",
	"status":   "durum",
	"oncelik":  "oncelik",
	"öncelik":  "oncelik",
	"priority": "oncelik",
	"etiket":   "etiket",
	"tag":      "etiket",
}

// searchFilterExpression matches the key:value forms of searchFilterKeys in a query
var searchFilterExpression = regexp.MustCompile(`(?:^|\s)(durum|status|oncelik|öncelik|priority|etiket|tag):([\p{L}\p{N}_]+)`)

// searchFilterPhrases are the phrases of a query, in Turkish and in English, that ask
// for one status or one priority, with the gorev_search filter and value each one is
var searchFilterPhrases = []struct {
	filter string
	phrase string
	value  string
}{
	{"oncelik", "yüksek öncelik", constants.PriorityHigh},
	{"oncelik", "high priority", constants.PriorityHigh},
	{"oncelik", "high-priority", constants.PriorityHigh},
	{"oncelik", "orta öncelik", constants.PriorityMedium},
	{"oncelik", "medium priority", constants.PriorityMedium},
	{"oncelik", "düşük öncelik", constants.PriorityLow},
	{"oncelik", "low priority", constants.PriorityLow},
	{"oncelik", "low-priority", constants.PriorityLow},
	{"durum", "bekleyen", constants.TaskStatusPending},
	{"durum", "pending", constants.TaskStatusPending},
	{"durum", "devam eden", constants.TaskStatusInProgress},
	{"durum", "in progress", constants.TaskStatusInProgress},
	{"durum", "in-progress", constants.TaskStatusInProgress},
	{"durum", "tamamlanan", constants.TaskStatusCompleted},
	{"durum", "completed", constants.TaskStatusCompleted},
	{"durum", "iptal edilen", constants.TaskStatusCancelled},
	{"durum", "cancelled", constants.TaskStatusCancelled},
	{"durum", "canceled", constants.TaskStatusCancelled},
}

// searchFilterPhrase matches the phrases of searchFilterPhrases in a query, with the
// Turkish suffix that turns them into an adjective (yüksek öncelikli görevler)
var searchFilterPhrase = regexp.MustCompile(`(` + strings.Join(phrasePatterns(), "|") + `)(?:l[ıiuü])?`)

// phrasePatterns lists the phrases of searchFilterPhrases for a regular expression
func phrasePatterns() []string {
	patterns := make([]string, 0, len(searchFilterPhrases))
	for _, entry := range searchFilterPhrases {
		patterns = append(patterns, regexp.QuoteMeta(entry.phrase))
	}
	return patterns
}

// searchFilters reads the filters of gorev_search that a query asks for, in the shape
// the search applies them, and the text that is left of the query without them: the
// key:value forms and the phrases that name one status or one priority. A status or a
// priority counts only when the search knows it as one, and the first form of a
// filter is the one applied; a form that does not count stays in the text
func (nlp *NLPProcessor) searchFilters(query string) (map[string]interface{}, string) {
	filters := make(map[string]interface{})
	text := query

	for _, match := range searchFilterExpression.FindAllStringSubmatch(query, -1) {
		filter := searchFilterKeys[match[1]]
		value := match[2]
		// A tag is any word; a status and a priority are among the values of the search
		if values := searchFilterSpecs[filter].values; values != nil && !slices.Contains(values, value) {
			continue
		}
		if _, exists := filters[filter]; exists {
			continue
		}
		filters[filter] = value
		text = strings.Replace(text, match[0], " ", 1)
	}

	for _, match := range searchFilterPhrase.FindAllStringSubmatch(query, -1) {
		for _, entry := range searchFilterPhrases {
			if entry.phrase == match[1] {
				if _, exists := filters[entry.filter]; !exists {
					filters[entry.filter] = entry.value
					text = strings.Replace(text, match[0], " ", 1)
				}
				break
			}
		}
	}

	return filters, strings.Join(strings.Fields(text), " ")
}

// parseTaskReferences extracts references to specific tasks
func (nlp *NLPProcessor) parseTaskReferences(query string) []string {
	var references []string

	// Task ID references
	idRegex := regexp.MustCompile(`(?:görev |task )?\#?(\d+)`)
	if matches := idRegex.FindAllStringSubmatch(query, -1); len(matches) > 0 {
		for _, match := range matches {
			if len(match) > 1 {
				references = append(references, "id:"+match[1])
			}
		}
	}

	// Recent task references
	recentPatterns := []string{
		"son oluşturduğum", "son görev", "en son", "last task", "latest task",
		"recent task", "son eklediğim",
	}

	for _, pattern := range recentPatterns {
		if strings.Contains(query, pattern) {
			references = append(references, "recent:1")
			break
		}
	}

	// Title-based references
	titleRegex := regexp.MustCompile(`"([^"]+)"`)
	if matches := titleRegex.FindAllStringSubmatch(query, -1); len(matches) > 0 {
		for _, match := range matches {
			if len(match) > 1 {
				references = append(references, "title:"+match[1])
			}
		}
	}

	return references
}

// BuildQuery converts NLP intent back to structured query
func (nlp *NLPProcessor) BuildQuery(intent *QueryIntent) map[string]interface{} {
	query := make(map[string]interface{})

	if intent.Action != "" {
		query["action"] = intent.Action
	}

	if len(intent.Filters) > 0 {
		query["filters"] = intent.Filters
	}

	if intent.TimeRange != nil {
		query["time_range"] = intent.TimeRange
	}

	if len(intent.Parameters) > 0 {
		query["parameters"] = intent.Parameters
	}

	query["confidence"] = intent.Confidence

	return query
}

// FormatResponse generates a natural language response
func (nlp *NLPProcessor) FormatResponse(action string, results interface{}, lang string) string {
	if lang == "" {
		lang = "tr" // Default to Turkish
	}

	templates := map[string]map[string]string{
		"tr": {
			"list_empty":       "Belirtilen kriterlere uygun görev bulunamadı.",
			"list_found":       "%d görev bulundu.",
			"create_success":   "Görev başarıyla oluşturuldu: %s",
			"update_success":   "Görev güncellendi: %s",
			"complete_success": "Görev tamamlandı: %s",
			"delete_success":   "Görev silindi: %s",
			"status_success":   "Görev: %s (%s)",
			"error":            "İşlem sırasında hata oluştu: %s",
		},
		"en": {
			"list_empty":       "No tasks found matching the specified criteria.",
			"list_found":       "Found %d tasks.",
			"create_success":   "Task created successfully: %s",
			"update_success":   "Task updated: %s",
			"complete_success": "Task completed: %s",
			"delete_success":   "Task deleted: %s",
			"status_success":   "Task: %s (%s)",
			"error":            "Error occurred during operation: %s",
		},
	}

	template := templates[lang]
	if template == nil {
		template = templates["tr"]
	}

	switch action {
	case "list", "search":
		tasks, _ := results.([]*Gorev)
		if len(tasks) == 0 {
			return template["list_empty"]
		}
		return fmt.Sprintf(template["list_found"], len(tasks))

	case "create":
		if title, ok := results.(string); ok {
			return fmt.Sprintf(template["create_success"], title)
		}
		return template["create_success"]

	case "update", "complete", "delete":
		outcome, _ := results.(*taskActionOutcome)
		lines := make([]string, 0, len(outcome.Tasks)+len(outcome.Unresolved))
		for _, task := range outcome.Tasks {
			lines = append(lines, fmt.Sprintf(template[action+"_success"], task.Title))
		}
		return joinOutcome(lines, outcome)

	case "status":
		outcome, _ := results.(*taskActionOutcome)
		lines := make([]string, 0, len(outcome.Tasks)+len(outcome.Unresolved))
		for _, task := range outcome.Tasks {
			lines = append(lines, fmt.Sprintf(template["status_success"], task.Title, task.Status))
		}
		return joinOutcome(lines, outcome)

	default:
		if err, ok := results.(error); ok {
			return fmt.Sprintf(template["error"], err.Error())
		}
		return template["error"]
	}
}

// joinOutcome adds one line per reference that named no task to the lines of an
// action's outcome, so that nothing the query asked for goes unmentioned
func joinOutcome(lines []string, outcome *taskActionOutcome) string {
	for _, unresolved := range outcome.Unresolved {
		lines = append(lines, unresolved.Reason)
	}
	return strings.Join(lines, "\n")
}

// ValidateIntent checks if the parsed intent is actionable
func (nlp *NLPProcessor) ValidateIntent(ctx context.Context, intent *QueryIntent) error {
	if intent.Confidence < constants.ConfidenceThreshold {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.queryConfidenceTooLow", map[string]interface{}{"Confidence": fmt.Sprintf("%.2f", intent.Confidence), "Query": intent.Raw}))
	}

	if intent.Action == "" {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.noActionIdentified", map[string]interface{}{"Query": intent.Raw}))
	}

	// Validate action-specific requirements
	switch intent.Action {
	case "create":
		// Create actions should have some content indication
		if !strings.Contains(strings.ToLower(intent.Raw), "görev") &&
			!strings.Contains(strings.ToLower(intent.Raw), "task") {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.createActionRequiresContent"))
		}
	case "update", "complete", "delete":
		// These actions need task reference
		if refs, ok := intent.Parameters["task_references"]; !ok || len(refs.([]string)) == 0 {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.actionRequiresTaskReference", map[string]interface{}{"Action": intent.Action}))
		}
	}

	return nil
}

// ExtractTaskContent extracts task content from natural language
func (nlp *NLPProcessor) ExtractTaskContent(query string) map[string]interface{} {
	content := make(map[string]interface{})

	// Extract title (usually the main part after action words)
	normalized := strings.ToLower(query)

	// Remove action words to get the content
	actionWords := []string{
		"görev oluştur", "yeni görev", "ekle", "oluştur", "yap",
		"create task", "new task", "add task", "make task",
	}

	title := query
	for _, action := range actionWords {
		if strings.Contains(normalized, action) {
			parts := strings.Split(query, action)
			if len(parts) > 1 {
				title = strings.TrimSpace(parts[1])
				break
			}
		}
	}

	// Clean title
	title = strings.Trim(title, `"'`)
	if title != "" {
		content["title"] = title
	}

	// Extract description if separated by colon or dash
	if strings.Contains(title, ":") {
		parts := strings.SplitN(title, ":", 2)
		content["title"] = strings.TrimSpace(parts[0])
		content["description"] = strings.TrimSpace(parts[1])
	} else if strings.Contains(title, " - ") {
		parts := strings.SplitN(title, " - ", 2)
		content["title"] = strings.TrimSpace(parts[0])
		content["description"] = strings.TrimSpace(parts[1])
	}

	// Extract due date from time expressions
	if timeRange := nlp.parseTimeExpressions(normalized); timeRange != nil && timeRange.Start != nil {
		content["due_date"] = timeRange.Start.Format("2006-01-02T15:04:05Z07:00")
	}

	return content
}
