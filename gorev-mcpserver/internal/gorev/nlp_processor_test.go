package gorev

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNLPProcessor_ProcessQuery(t *testing.T) {
	nlp := NewNLPProcessor()

	tests := []struct {
		name           string
		query          string
		expectedAction string
	}{
		{
			name:           "Turkish task list",
			query:          "görevleri göster",
			expectedAction: "list",
		},
		{
			name:           "English task list",
			query:          "show tasks",
			expectedAction: "list",
		},
		{
			name:           "Turkish task creation",
			query:          "yeni görev oluştur: Frontend API entegrasyonu",
			expectedAction: "create",
		},
		{
			name:           "English task creation",
			query:          "create task: Update user authentication",
			expectedAction: "create",
		},
		{
			name:           "Turkish completion",
			query:          "görev #123 tamamla",
			expectedAction: "complete",
		},
		{
			name:           "English completion",
			query:          "complete task #456",
			expectedAction: "complete",
		},
		{
			// A query which names no action asks for the list
			name:           "a text to search for",
			query:          "login form",
			expectedAction: "list",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			intent, err := nlp.ProcessQuery(tt.query)
			if err != nil {
				t.Fatalf("ProcessQuery failed: %v", err)
			}

			if intent.Action != tt.expectedAction {
				t.Errorf("Expected action %s, got %s", tt.expectedAction, intent.Action)
			}
		})
	}
}

// TestTheActionOfAQueryIsTheOneItNamesFirst pins that a query is read the same
// way at every run: of the phrases of the table which the query holds, the one
// it names first names the action, be it one word or several. The single words
// were tried in the order of a map, which changes at every run; a phrase of
// several words won wherever it stood when a list apart held it, and named no
// action when it did not, as "revize et" did
func TestTheActionOfAQueryIsTheOneItNamesFirst(t *testing.T) {
	nlp := NewNLPProcessor()

	for _, tt := range []struct{ query, action string }{
		{"tasks done last week", "list"},
		{"done with the tasks", "complete"},
		{"remove the old ones and show tasks", "delete"},
		{"revize et", "update"},
		{"iptal et", "delete"},
		{"look for the login", "search"},
		{"how is the login task", "status"},
	} {
		t.Run(tt.query, func(t *testing.T) {
			for run := 0; run < 200; run++ {
				intent, err := nlp.ProcessQuery(tt.query)
				require.NoError(t, err)
				require.Equal(t, tt.action, intent.Action, "at every run")
			}
		})
	}
}

// TestFirstPhraseNamed pins the rule which reads a query the same way at every
// run: of the phrases of a table which the query holds, the one at the earliest
// place; two at one place, the lesser name
func TestFirstPhraseNamed(t *testing.T) {
	table := map[string]int{"ab": 1, "abc": 2, "z": 3}

	for run := 0; run < 200; run++ {
		require.Equal(t, "z", firstPhraseNamed("z abc", table, strings.Index), "the phrase at the earliest place")
		require.Equal(t, "ab", firstPhraseNamed("abc, z", table, strings.Index), "two at one place: the lesser name")
		require.Empty(t, firstPhraseNamed("nothing here", table, strings.Index), "the query names none")
	}
}

// TestTheActionOfAQueryIsNamedByAWordOfItsOwn pins that a phrase names the
// action of a query only as a word or words of its own. A word inside a longer
// one named it: "bekleyen" named create, through "ekle", and so did
// "yapılacak", through "yap". So did the key of a key:value form: "login
// durum:beklemede" named status
func TestTheActionOfAQueryIsNamedByAWordOfItsOwn(t *testing.T) {
	nlp := NewNLPProcessor()

	for _, tt := range []struct{ query, action string }{
		{"bekleyen görevler", "list"},
		{"yüksek öncelikli beklemede görevler", "list"},
		{"tamamlanacak görevler", "list"},
		{"güncellenen görevler", "list"},
		{"bugün yapılacak görevler", "list"},
		{"show completed tasks", "list"},
		{"login durum:beklemede", "list"},
		{"status:pending login", "list"},
		{"hallettim", "complete"},
		{"görev #123 tamamla", "complete"},
		{"«görevleri göster»", "list"},
		{"create task: review the pull request", "create"},
	} {
		t.Run(tt.query, func(t *testing.T) {
			intent, err := nlp.ProcessQuery(tt.query)
			require.NoError(t, err)
			require.Equal(t, tt.action, intent.Action)
		})
	}
}

// TestTheTimeOfAQueryIsTheOneItNamesFirst pins that a query is read the same
// way at every run where it names two times: of the time words it holds, the one
// which it names first names the time. They were tried in the order of a map
func TestTheTimeOfAQueryIsTheOneItNamesFirst(t *testing.T) {
	nlp := NewNLPProcessor()

	for _, tt := range []struct{ query, relative string }{
		{"tasks due tomorrow and today", "tomorrow"},
		{"today and tomorrow", "today"},
		{"bugün ve gelecek hafta", "today"},
		{"bu haftaki ve yarınki görevler", "this_week"},
	} {
		t.Run(tt.query, func(t *testing.T) {
			for run := 0; run < 200; run++ {
				intent, err := nlp.ProcessQuery(tt.query)
				require.NoError(t, err)
				require.Equal(t, tt.relative, intent.TimeRange.Relative, "at every run")
			}
		})
	}
}

// TestWordPlace pins where a query names a phrase as a word of its own
func TestWordPlace(t *testing.T) {
	const phrase = "sil"

	for _, tt := range []struct {
		query string
		want  string // the word the query names, nothing when it names none
	}{
		{"sil", "sil"},
		{"görevleri sil", "sil"},
		{"\"sil\"", "sil"},
		{"arsil", ""},
		{"silmek", ""},
		{"sil:", "sil"},
		{"sil:görevleri", ""},
		{"nothing here", ""},
	} {
		at := wordPlace(tt.query, phrase)
		if tt.want == "" {
			require.Equal(t, -1, at, "%q", tt.query)
			continue
		}
		require.GreaterOrEqual(t, at, 0, "%q", tt.query)
		require.Equal(t, tt.want, tt.query[at:at+len(phrase)], "%q", tt.query)
	}
}

func TestNLPProcessor_ParseTimeExpressions(t *testing.T) {
	nlp := NewNLPProcessor()

	tests := []struct {
		name     string
		query    string
		expected bool
	}{
		{
			name:     "Turkish today",
			query:    "bugün yapmam gereken görevler",
			expected: true,
		},
		{
			name:     "English today",
			query:    "tasks for today",
			expected: true,
		},
		{
			name:     "Turkish tomorrow",
			query:    "yarın deadline olan görevler",
			expected: true,
		},
		{
			name:     "English tomorrow",
			query:    "tasks due tomorrow",
			expected: true,
		},
		{
			name:     "Turkish this week",
			query:    "bu hafta tamamlanması gereken görevler",
			expected: true,
		},
		{
			name:     "English this week",
			query:    "tasks for this week",
			expected: true,
		},
		{
			name:     "Specific date",
			query:    "2025-12-25 tarihli görevler",
			expected: true,
		},
		{
			name:     "No time expression",
			query:    "tüm görevleri göster",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timeRange := nlp.parseTimeExpressions(tt.query)
			hasTime := timeRange != nil

			if hasTime != tt.expected {
				t.Errorf("Expected time expression: %v, got: %v", tt.expected, hasTime)
			}

			if hasTime && timeRange.Start == nil {
				t.Error("Time range found but start time is nil")
			}
		})
	}
}

// TestNLPProcessor_SearchFilters pins the filters a query asks for, in the shape
// gorev_search applies them, and the text that is left to search for
func TestNLPProcessor_SearchFilters(t *testing.T) {
	nlp := NewNLPProcessor()

	tests := []struct {
		name        string
		query       string
		wantFilters map[string]interface{}
		wantText    string
	}{
		{
			name:        "Turkish high priority phrase",
			query:       "yüksek öncelik görevleri",
			wantFilters: map[string]interface{}{"oncelik": "yuksek"},
			wantText:    "görevleri",
		},
		{
			name:        "Turkish adjectival phrase keeps only the other words",
			query:       "yüksek öncelikli login görevleri",
			wantFilters: map[string]interface{}{"oncelik": "yuksek"},
			wantText:    "login görevleri",
		},
		{
			name:        "Turkish low priority phrase",
			query:       "düşük öncelikli görevler",
			wantFilters: map[string]interface{}{"oncelik": "dusuk"},
			wantText:    "görevler",
		},
		{
			name:        "English high priority phrase",
			query:       "show high priority tasks",
			wantFilters: map[string]interface{}{"oncelik": "yuksek"},
			wantText:    "show tasks",
		},
		{
			name:        "English hyphenated priority phrase",
			query:       "high-priority tasks",
			wantFilters: map[string]interface{}{"oncelik": "yuksek"},
			wantText:    "tasks",
		},
		{
			name:        "Turkish status phrase",
			query:       "açık görevleri göster",
			wantFilters: map[string]interface{}{},
			wantText:    "açık görevleri göster",
		},
		{
			name:        "Turkish in progress phrase",
			query:       "devam eden görevler",
			wantFilters: map[string]interface{}{"durum": "devam_ediyor"},
			wantText:    "görevler",
		},
		{
			name:        "English completed phrase",
			query:       "show completed tasks",
			wantFilters: map[string]interface{}{"durum": "tamamlandi"},
			wantText:    "show tasks",
		},
		{
			name:        "English pending phrase",
			query:       "pending login tasks",
			wantFilters: map[string]interface{}{"durum": "beklemede"},
			wantText:    "login tasks",
		},
		{
			name:        "status form in the Turkish key",
			query:       "login durum:beklemede",
			wantFilters: map[string]interface{}{"durum": "beklemede"},
			wantText:    "login",
		},
		{
			name:        "status form in the English alias",
			query:       "login status:devam_ediyor",
			wantFilters: map[string]interface{}{"durum": "devam_ediyor"},
			wantText:    "login",
		},
		{
			name:        "priority form in the Turkish key with the Turkish letter",
			query:       "login öncelik:yuksek",
			wantFilters: map[string]interface{}{"oncelik": "yuksek"},
			wantText:    "login",
		},
		{
			name:        "priority form in the English alias",
			query:       "login priority:dusuk",
			wantFilters: map[string]interface{}{"oncelik": "dusuk"},
			wantText:    "login",
		},
		{
			name:        "tag form in the Turkish key",
			query:       "etiket:bug görevleri",
			wantFilters: map[string]interface{}{"etiket": "bug"},
			wantText:    "görevleri",
		},
		{
			name:        "tag form in the English alias with a Turkish word",
			query:       "tag:özel görevleri",
			wantFilters: map[string]interface{}{"etiket": "özel"},
			wantText:    "görevleri",
		},
		{
			name:        "every filter of a query",
			query:       "login durum:beklemede oncelik:yuksek etiket:frontend",
			wantFilters: map[string]interface{}{"durum": "beklemede", "oncelik": "yuksek", "etiket": "frontend"},
			wantText:    "login",
		},
		{
			name:        "the explicit form wins over the phrase",
			query:       "pending login durum:devam_ediyor",
			wantFilters: map[string]interface{}{"durum": "devam_ediyor"},
			wantText:    "pending login",
		},
		{
			name:        "a status the search does not know stays in the text",
			query:       "login durum:foo",
			wantFilters: map[string]interface{}{},
			wantText:    "login durum:foo",
		},
		{
			name:        "a priority the search does not know stays in the text",
			query:       "login priority:urgent",
			wantFilters: map[string]interface{}{},
			wantText:    "login priority:urgent",
		},
		{
			name:        "the first of several tag forms is the filter",
			query:       "etiket:bug tag:frontend",
			wantFilters: map[string]interface{}{"etiket": "bug"},
			wantText:    "tag:frontend",
		},
		{
			name:        "a word without filters",
			query:       "release notes",
			wantFilters: map[string]interface{}{},
			wantText:    "release notes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters, text := nlp.searchFilters(tt.query)
			assert.Equal(t, tt.wantFilters, filters)
			assert.Equal(t, tt.wantText, text)
		})
	}
}

// TestNLPProcessor_ProcessQueryCarriesFilters pins that the intent of a query holds
// its filters and the text that is left to search for
func TestNLPProcessor_ProcessQueryCarriesFilters(t *testing.T) {
	nlp := NewNLPProcessor()

	intent, err := nlp.ProcessQuery("login durum:beklemede yüksek öncelikli")
	assert.NoError(t, err)
	assert.Equal(t, map[string]interface{}{"durum": "beklemede", "oncelik": "yuksek"}, intent.Filters)
	assert.Equal(t, "login", intent.Text)
}

// Benchmark tests for performance
func BenchmarkNLPProcessor_ProcessQuery(b *testing.B) {
	nlp := NewNLPProcessor()
	query := "bugün tamamlanması gereken yüksek öncelik görevleri göster"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := nlp.ProcessQuery(query)
		if err != nil {
			b.Fatalf("ProcessQuery failed: %v", err)
		}
	}
}

func BenchmarkNLPProcessor_ParseTimeExpressions(b *testing.B) {
	nlp := NewNLPProcessor()
	query := "yarın deadline olan frontend görevleri listele"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		nlp.parseTimeExpressions(query)
	}
}

// Test for thread safety
func TestNLPProcessor_ConcurrentAccess(t *testing.T) {
	nlp := NewNLPProcessor()

	// Test concurrent query processing
	queries := []string{
		"görevleri göster",
		"yeni görev oluştur",
		"görev #123 tamamla",
		"bugün yapmam gereken görevler",
		"high priority tasks",
	}

	results := make(chan error, len(queries))

	for _, query := range queries {
		go func(q string) {
			_, err := nlp.ProcessQuery(q)
			results <- err
		}(query)
	}

	// Collect results
	for i := 0; i < len(queries); i++ {
		if err := <-results; err != nil {
			t.Errorf("Concurrent query failed: %v", err)
		}
	}
}
