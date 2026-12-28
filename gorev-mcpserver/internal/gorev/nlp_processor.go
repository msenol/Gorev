package gorev

import (
	"log"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/msenol/gorev/internal/constants"
)

// NLPProcessor reads a query in natural language for the search: the filters it
// asks for, the time it names and what is left to search for
type NLPProcessor struct {
	TimeZone *time.Location
}

// NewNLPProcessor creates a new NLP processor with the system timezone
func NewNLPProcessor() *NLPProcessor {
	return &NLPProcessor{
		TimeZone: time.Local,
	}
}

// QueryIntent is what a query in natural language asks for
type QueryIntent struct {
	// Action is the action of the query; list is the one a query asks for which
	// names none
	Action string `json:"action"`
	// Filters are the filters of the search which the query asks for, in the
	// shape the search applies them
	Filters map[string]interface{} `json:"filters"`
	// TimeRange is the time the query names, when it names one
	TimeRange *TimeRange `json:"time_range,omitempty"`
	// Text is the query without the filter forms and phrases that became Filters
	Text string `json:"text"`
}

// TimeRange represents a parsed time range
type TimeRange struct {
	Start    *time.Time `json:"start,omitempty"`
	End      *time.Time `json:"end,omitempty"`
	Relative string     `json:"relative,omitempty"`
}

// ProcessQuery reads a query in natural language and gives what it asks for:
// the time it names, the filters of the search in it and the text which is
// left of the query without them
func (nlp *NLPProcessor) ProcessQuery(query string) (*QueryIntent, error) {
	intent := &QueryIntent{
		Filters: make(map[string]interface{}),
	}

	// Normalize query
	normalized := strings.ToLower(strings.TrimSpace(query))

	// Parse time expressions first
	intent.TimeRange = nlp.parseTimeExpressions(normalized)

	// Parse action intent
	intent.Action = nlp.parseAction(normalized)

	// Parse the filters of the query; what is left of it is the text to search for
	intent.Filters, intent.Text = nlp.searchFilters(normalized)

	log.Printf("NLP Query processed: %s -> Action: %s", query, intent.Action)

	return intent, nil
}

// actionOfPhrase gives, for a phrase of a query in Turkish or in English, the
// action it asks for
var actionOfPhrase = map[string]string{
	// list
	"görevleri göster": "list",
	"listele":          "list",
	"görevler":         "list",
	"ne var":           "list",
	"neler var":        "list",
	"show tasks":       "list",
	"list tasks":       "list",
	"what tasks":       "list",
	"tasks":            "list",

	// create
	"görev oluştur": "create",
	"yeni görev":    "create",
	"ekle":          "create",
	"oluştur":       "create",
	"yap":           "create",
	"create task":   "create",
	"new task":      "create",
	"add task":      "create",
	"make task":     "create",

	// update
	"güncelle":    "update",
	"değiştir":    "update",
	"düzenle":     "update",
	"revize et":   "update",
	"update task": "update",
	"modify":      "update",
	"edit":        "update",
	"change":      "update",

	// complete
	"tamamla":       "complete",
	"bitir":         "complete",
	"kapat":         "complete",
	"hallettim":     "complete",
	"bitti":         "complete",
	"complete task": "complete",
	"complete":      "complete",
	"finish":        "complete",
	"close":         "complete",
	"done":          "complete",

	// delete
	"sil":         "delete",
	"kaldır":      "delete",
	"iptal et":    "delete",
	"delete task": "delete",
	"delete":      "delete",
	"remove":      "delete",
	"cancel":      "delete",

	// search
	"ara":      "search",
	"bul":      "search",
	"araştır":  "search",
	"search":   "search",
	"find":     "search",
	"look for": "search",

	// status
	"durum":      "status",
	"durumu":     "status",
	"nasıl":      "status",
	"ne durumda": "status",
	"status":     "status",
	"state":      "status",
	"how is":     "status",
}

// parseAction gives the action a query asks for: of its phrases which the query
// names as words of their own, the one which the query names first names the
// action. A query which names none asks for the list
func (nlp *NLPProcessor) parseAction(query string) string {
	if phrase, named := firstPhraseNamed(query, actionOfPhrase, wordPlace); named {
		return actionOfPhrase[phrase]
	}
	return "list"
}

// firstPhraseNamed gives the key of a table which the query names first: of its
// keys which the query holds, the one at the earliest place; two at one place,
// the lesser name, so that a query is read the same way at every run. place
// gives where a query holds a phrase, -1 when it does not. The second value
// says whether the query names one
func firstPhraseNamed[V any](query string, table map[string]V, place func(query, phrase string) int) (string, bool) {
	named, at := "", len(query)
	for phrase := range table {
		if first := place(query, phrase); first >= 0 && (first < at || (first == at && phrase < named)) {
			named, at = phrase, first
		}
	}
	return named, named != ""
}

// wordPlace gives the place where a query names a phrase as words of its own,
// and -1 when it does not: a phrase inside a longer word names nothing, as
// "ekle" is not named by "bekleyen", nor does the key of a key:value form,
// as "durum" is not by "durum:beklemede"
func wordPlace(query, phrase string) int {
	for at := 0; at <= len(query); at++ {
		first := strings.Index(query[at:], phrase)
		if first < 0 {
			return -1
		}
		first += at
		before, _ := utf8.DecodeLastRuneInString(query[:first])
		if !isWordRune(before) && endsAWord(query[first+len(phrase):]) {
			return first
		}
		at = first
	}
	return -1
}

// endsAWord says whether a phrase ends where rest begins: at the end of the
// query, or before a rune which does not continue its word. A letter, a digit
// and the colon of a key:value form continue it
func endsAWord(rest string) bool {
	r, _ := utf8.DecodeRuneInString(rest)
	if r == ':' {
		next, _ := utf8.DecodeRuneInString(rest[len(":"):])
		return !isWordRune(next)
	}
	return !isWordRune(r)
}

// isWordRune says whether a rune continues a word
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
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
