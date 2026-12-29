# 🧠 NLP Processor - Advanced Natural Language Processing

**Version**: v0.19.0  
**Last Updated**: December 28, 2026  
**Status**: Production Ready  
**Languages**: Turkish 🇹🇷 | English 🇺🇸  
**Coverage**: the server is at 70.7% of its statements (`make test-coverage`; goal 80%+)

---

## 📋 Table of Contents

1. [Overview](#-overview)
2. [Architecture](#%EF%B8%8F-architecture)  
3. [API Reference](#-api-reference)
4. [Integration Guide](#-integration-guide)
5. [Performance & Benchmarks](#-performance--benchmarks)
6. [Testing Strategy](#-testing-strategy)
7. [Best Practices](#-best-practices)
8. [Troubleshooting](#-troubleshooting)

---

## 📝 Overview

The **NLP Processor** is the pattern-based parser in `gorev-mcpserver/internal/gorev/nlp_processor.go`. It turns a
query in Turkish or English into a `QueryIntent`: the filters it names, an optional time range and the text which
is left to search for. It matches fixed phrases, `key:value` forms and regular expressions; it calls no model and
keeps no state between calls.

### 🎯 Key Capabilities

- **🌐 Bilingual Patterns**: Turkish and English phrases are matched in the same query; there is no language detection
- **🎯 Action**: the action the query names, `list` when it names none. The search reads it for its suggestions
- **⏰ Time Expression Parsing**: relative words (`bugün`/`today`, `yarın`/`tomorrow`, `dün`/`yesterday`,
  `bu hafta`/`this week`, `gelecek hafta`/`next week`) and `YYYY-MM-DD` dates, in the processor's time zone
- **🔍 Filter Detection**: `durum`, `oncelik` and `etiket` filters, as `key:value` forms or as phrases such as
  `yüksek öncelikli`
- **🏗️ Small Footprint**: the processor holds only its `*time.Location`

### 🛠️ Where It Runs

- **`SearchEngine.Search`** (`internal/gorev/search_engine.go`): runs `ProcessQuery` on a non-empty query, merges the
  filters it finds and searches the remaining text with FTS5 and, when needed, fuzzy matching. `gorev_search` in
  `advanced` mode and the `search` action of `gorev_ai` reach it this way
- **`AIContextYonetici.NLPQuery`** (`internal/gorev/ai_context_yonetici.go`): the `nlp` mode of `gorev_search`. It
  goes through no processor: it matches the phrases of its own, then searches for the words of the query in the
  titles and the descriptions of the tasks (see [Integration Guide](#-integration-guide))

---

## 🏗️ Architecture

### 🧩 Core Components

```text
┌─────────────────┐    ┌────────────────────┐    ┌────────────────────────┐
│   Query Input   │───▶│   NLP Processor    │───▶│  QueryIntent           │
│                 │    │                    │    │                        │
│ • Turkish/Eng   │    │ • parseAction      │    │ • action, filters      │
│ • key:value     │    │ • parseTimeExpr.   │    │ • time range, text     │
│ • Phrases       │    │ • searchFilters    │    └───────────┬────────────┘
└─────────────────┘    └────────────────────┘                │
                                                             ▼
                                          ┌──────────────────────────────────┐
                                          │ SearchEngine                    │
                                          │ FTS5 and fuzzy search of Text,  │
                                          │ the filters applied in memory   │
                                          └──────────────────────────────────┘
```

### 📦 Module Structure

```text
internal/gorev/
├── nlp_processor.go        // NLPProcessor, QueryIntent, TimeRange and the parsers
├── nlp_processor_test.go   // tests and the two benchmarks
├── search_engine.go        // SearchEngine calls ProcessQuery
└── ai_context_yonetici.go  // NLPQuery matches its own phrases and searches for words
```

### 🔧 Processing Pipeline

1. **📝 Normalization**: lowercase and trim the query
2. **⏰ Time Expressions**: `parseTimeExpressions` reads relative words and `YYYY-MM-DD` dates, of two words in one
   query the one which the query names first, and sets `TimeRange`
3. **🎯 Action**: `parseAction` looks for the phrases of `actionOfPhrase` in the query, as words of their own: the
   one which the query names first names the action, and a query which names none asks for `list`; sets `Action`
4. **🔍 Filters and Text**: `searchFilters` reads `key:value` forms and phrases; sets `Filters` and the remaining
   `Text`
5. **🔄 Log and Return**: logs the query and the action and returns the intent; the error is always `nil`

---

## 📚 API Reference

### 🏗️ Core Structure

#### QueryIntent

```go
type QueryIntent struct {
    Action    string                 `json:"action"`                 // Detected action, list by default
    Filters   map[string]interface{} `json:"filters"`                // Filters read from the query
    TimeRange *TimeRange             `json:"time_range,omitempty"`   // The time the query names
    Text      string                 `json:"text"`                   // Query text left without its filters
}
```

#### TimeRange

```go
type TimeRange struct {
    Start    *time.Time `json:"start,omitempty"`    // Start of the range
    End      *time.Time `json:"end,omitempty"`      // End of the range
    Relative string     `json:"relative,omitempty"` // today, tomorrow, yesterday, this_week,
                                                    // next_week or specific_date
}
```

### 🛠️ Core Methods

#### NewNLPProcessor()

```go
func NewNLPProcessor() *NLPProcessor
```

Creates a processor whose `TimeZone` is `time.Local`.

**Returns**: `*NLPProcessor` - Configured processor instance

**Example**:

```go
nlp := NewNLPProcessor()
```

#### ProcessQuery(query string) (*QueryIntent, error)

```go
func (nlp *NLPProcessor) ProcessQuery(query string) (*QueryIntent, error)
```

Main method that matches the query against the action, time and filter patterns. It never returns a non-nil error.

**Parameters**:

- `query`: Raw natural language input string

**Returns**:

- `*QueryIntent` - The action, the filters, the time range and the text which is left

**Example**:

```go
intent, err := nlp.ProcessQuery("görevleri göster durum:beklemede")
if err != nil {
    log.Printf("Processing error: %v", err)
    return
}

fmt.Printf("Action: %s, Filters: %v, Text: %s\n", intent.Action, intent.Filters, intent.Text)
// Output: Action: list, Filters: map[durum:beklemede], Text: görevleri göster
```

---

## 🔗 Integration Guide

### 🤖 MCP Handler Integration

`gorev_search` with `mode: "nlp"` and a required `query` (also accepted as `arama_metni`) is handled by
`Handlers.GorevNLPQuery`. It calls `h.aiContextYonetici.NLPQuery(ctx, query)`, records the search in the history of
the workspace and answers with a compact list, or with the no-results message.

```go
// In internal/mcp/handlers.go (GorevNLPQuery)
query, result := h.toolHelpers.Validator.ValidateRequiredString(params, "query")
if result != nil {
    return result, nil
}

started := time.Now()
tasks, err := h.aiContextYonetici.NLPQuery(ctx, query)
if err != nil {
    return mcp.NewToolResultError(i18n.TQueryFailed(lang, "nlp_query", err)), nil
}
h.aramaKaydet(ctx, query, nil, len(tasks), time.Since(started))
```

`AIContextYonetici.NLPQuery` matches the phrases of its own: those of the AI context (`bugün`, `son oluşturduğum`,
`son oluşturulan`) and those of a listing (`yüksek öncelik`, `tamamlanmamış`, `devam eden`, `tamamlanan`,
`acil`, `gecikmiş`, `blokaj`); each is answered as it asks, `yüksek öncelik` by the tasks of high priority. Where a
query holds two of them, the one which the query names first answers. A query which names none of them and a tag,
with `etiket:` or `tag:`, is answered by the tasks which hold it; one which names a project, with `proje:` or
`project:`, by none; every other one by the tasks whose title or description holds each of its words.

The phrase which a query names first is read by one rule for this table and for the phrases which name an action
of the advanced search (`firstPhraseNamed` in `nlp_processor.go`): of the phrases which the query holds, the one at
the earliest place, two at one place the lesser name, so that a query is read the same way at every run. A phrase
of the AI context holds inside a longer word, as `yüksek öncelik` does in `yüksek öncelikli`. A phrase which names
an action has to be a word or words of its own (`wordPlace`): `bekleyen` names no action through `ekle`, and the
key of a `key:value` form names none, as `durum` does not in `durum:beklemede`.

A query in natural language only reads. `TestASearchInNaturalLanguageChangesNoTask`, in
`internal/gorev/ai_context_search_test.go`, pins that a query which reads as an action, as `remove the last task`
does, makes, changes and removes no task. `TestAPhraseOfAQueryIsAnsweredAsItAsks`, in
`internal/gorev/ai_context_query_rules_test.go`, pins that `yüksek öncelik` gives the tasks of high priority, that
`tamamlanmamış` gives the tasks which are not completed, that of two phrases the one named first answers and that
`blokaj` gives the error of the data layer.

### 🔍 SearchEngine Integration

`SearchEngine.Search` is the production caller of the processor: it runs `ProcessQuery` on a non-empty query, merges
the filters it finds, and uses the text that is left of them for the full-text search.

```go
// In internal/gorev/search_engine.go (Search)
if strings.TrimSpace(options.Query) != "" {
    if intent, err := se.nlpProcessor.ProcessQuery(options.Query); err == nil {
        nlpIntent = intent

        // Merge NLP-detected filters with provided filters
        for key, value := range intent.Filters {
            if _, exists := options.Filters[key]; !exists {
                options.Filters[key] = value
            }
        }

        // The filters of the query are applied to the results; the text that is
        // left of the query without them is the one searched
        options.Query = intent.Text
    }
}
```

A filter the caller set is not replaced by the same key from the query. `performFTSSearch` matches `options.Query`
with FTS5 and the filters are applied in memory by `matchesFilters`; `gorev_search` mode `advanced` and `gorev_ai`
action `search` both reach this code.

---

## ⚡ Performance & Benchmarks

The repository stores no latency, throughput or memory measurement for the processor. The package holds two
benchmarks in `internal/gorev/nlp_processor_test.go`:

- `BenchmarkNLPProcessor_ProcessQuery`
- `BenchmarkNLPProcessor_ParseTimeExpressions`

Run them from `gorev-mcpserver`:

```bash
go test -bench=BenchmarkNLPProcessor ./internal/gorev/
```

`NewNLPProcessor` returns a struct holding only `TimeZone`; `ProcessQuery` allocates a new intent and a new map on
every call and writes no shared state, so one instance can serve concurrent calls (see
`TestNLPProcessor_ConcurrentAccess`).

---

## 🧪 Testing Strategy

### 📋 Test Coverage Overview

The tests in `internal/gorev/nlp_processor_test.go` cover `ProcessQuery`, the phrase of a query which names its
action as a word of its own, `firstPhraseNamed`, `wordPlace`, `parseTimeExpressions`, `searchFilters`, the filters
an intent carries and concurrent access; two benchmarks sit in the same file. `internal/gorev/ai_context_nlp_test.go`
covers `AIContextYonetici.NLPQuery`, `internal/gorev/ai_context_query_rules_test.go` that a phrase of it is answered
as it asks, and `internal/gorev/ai_context_search_test.go` that such a query changes no task.
`internal/gorev/search_engine_fts_test.go` covers the FTS5 search and the filters the processor reads from a query.

The repository reports the coverage of the whole server: 70.7% of its statements (`make test-coverage`, goal 80%+).
No separate figure for the NLP processor is reported.

### 🏗️ Test Structure

```text
internal/gorev/
├── nlp_processor.go            // implementation
├── nlp_processor_test.go       // tests and the two benchmarks
├── ai_context_nlp_test.go      // AIContextYonetici.NLPQuery tests
├── ai_context_query_rules_test.go // a phrase of a query is answered as it asks
├── ai_context_search_test.go   // a search in natural language changes no task
└── search_engine_fts_test.go   // FTS5 search and query filter tests
```

### 🧪 Example Test Cases

#### Intent Recognition Tests

```go
// In internal/gorev/nlp_processor_test.go (TestNLPProcessor_ProcessQuery)
tests := []struct {
    name           string
    query          string
    expectedAction string
}{
    {name: "Turkish task list", query: "görevleri göster", expectedAction: "list"},
    {name: "English task list", query: "show tasks", expectedAction: "list"},
    {name: "Turkish task creation", query: "yeni görev oluştur: Frontend API entegrasyonu",
        expectedAction: "create"},
    {name: "English task creation", query: "create task: Update user authentication",
        expectedAction: "create"},
    {name: "Turkish completion", query: "görev #123 tamamla", expectedAction: "complete"},
    {name: "English completion", query: "complete task #456", expectedAction: "complete"},
}

// The test then checks intent.Action.
```

#### Time Expression Tests

```go
// In internal/gorev/nlp_processor_test.go (TestNLPProcessor_ParseTimeExpressions)
tests := []struct {
    name     string
    query    string
    expected bool
}{
    {name: "Turkish today", query: "bugün yapmam gereken görevler", expected: true},
    {name: "English today", query: "tasks for today", expected: true},
    {name: "Turkish tomorrow", query: "yarın deadline olan görevler", expected: true},
    {name: "English tomorrow", query: "tasks due tomorrow", expected: true},
    {name: "Turkish this week", query: "bu hafta tamamlanması gereken görevler", expected: true},
    {name: "English this week", query: "tasks for this week", expected: true},
    {name: "Specific date", query: "2025-12-25 tarihli görevler", expected: true},
    {name: "No time expression", query: "tüm görevleri göster", expected: false},
}

// The test calls nlp.parseTimeExpressions(tt.query) and checks whether it is nil.
```

### 🔄 CI/CD Integration

#### GitHub Actions Test Configuration

The repository runs one Go workflow, `.github/workflows/go-test.yml` ("Go Test and Lint"). It works from
`gorev-mcpserver`; `golangci-lint` v2.16.0 runs before the tests, and the tests run under the race detector with a
coverage profile:

```yaml
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.23'
        cache-dependency-path: gorev-mcpserver/go.sum

    - name: Run tests
      run: go test -race -p 1 -coverprofile=coverage.txt -covermode=atomic -timeout 60m ./...
```

---

## 📖 Best Practices

### ✅ Development Guidelines

#### 1. **Rule 15 Compliance**

`ProcessQuery` has no failure path. It reads a query and gives an intent, and nothing of what it finds is acted on
by the processor itself.

#### 2. **DRY Principles**

The filter names a query can write live in one map, and one regular expression matches them:

```go
// In internal/gorev/nlp_processor.go
var searchFilterKeys = map[string]string{
    "durum":    "durum",
    "status":   "durum",
    "oncelik":  "oncelik",
    "öncelik":  "oncelik",
    "priority": "oncelik",
    "etiket":   "etiket",
    "tag":      "etiket",
}

var searchFilterExpression = regexp.MustCompile(
    `(?:^|\s)(durum|status|oncelik|öncelik|priority|etiket|tag):([\p{L}\p{N}_]+)`)
```

`searchFilterPhrases` lists the phrases that name one status or one priority. `searchFilterSpecs` in
`search_engine.go` is the one place where the filters `gorev_search` applies, the values they take and how a task
matches them are defined; `searchFilters` checks a status or a priority value against it before accepting it.
`actionOfPhrase` gives the action each phrase asks for, and `firstPhraseNamed` is the one rule which reads a table
of phrases.

#### 3. **Thread Safety**

`NLPProcessor` holds only its time zone, and `ProcessQuery` writes nothing to it:

```go
// In internal/gorev/nlp_processor.go
type NLPProcessor struct {
    TimeZone *time.Location
}
```

`NewNLPProcessor` sets `TimeZone` to `time.Local`. `TestNLPProcessor_ConcurrentAccess` runs queries in goroutines on
one instance.

### 🎯 Usage Recommendations

- **Use the filters the parser knows**: `durum:beklemede`, `durum:devam_ediyor`, `durum:tamamlandi`, `durum:iptal`,
  `oncelik:dusuk`, `oncelik:orta`, `oncelik:yuksek` and `etiket:<name>`. The English names `status:`, `priority:` and
  `tag:` map to the same filters
- **Use the phrases of `searchFilterPhrases`**: `yüksek öncelikli`, `düşük öncelikli`, `pending`, `in progress`,
  `completed`, and their Turkish and English forms
- **Use the time words of `parseTimeExpressions`**: `bugün`, `yarın`, `bu hafta`, `gelecek hafta` and their English
  forms, or a `YYYY-MM-DD` date

### 🎯 Error Handling and Language

`ProcessQuery` never fails. The `nlp` mode of `gorev_search` answers with the message of `i18n.TQueryFailed` when
`NLPQuery` returns the error of the data layer.

`QueryIntent` carries no language. The parser matches its Turkish and English patterns against every query.

---

## 🔧 Troubleshooting

### 🚨 Common Issues and Solutions

#### 1. **Language Detection Issues**

There is no language detection step. `parseTimeExpressions` checks Turkish and English words in one map, and
`parseAction` reads the phrases of both languages from one table. Write a phrase they contain (`oluştur` or
`create`, `bugün` or `today`);
a query mixing words of both languages matches the patterns it actually contains.

#### 2. **Time Expression Parsing Failures**

`parseTimeExpressions` recognizes the fixed words `bugün`, `yarın`, `dün`, `bu hafta`, `gelecek hafta` and the
English `today`, `tomorrow`, `yesterday`, `this week` and `next week`, then a `YYYY-MM-DD` date matched by
`(\d{4}-\d{2}-\d{2})`. The words return a day or week range whose `Start` and `End` are in the processor's
`TimeZone`; a date returns a one-day range with `Relative` set to `specific_date`. Expressions outside this list
(for example "in 3 days") are not recognized.

### 🔍 Testing Queries

Run the processor tests and benchmarks from `gorev-mcpserver`:

```bash
cd gorev-mcpserver

# The processor, the query in natural language and the search which changes nothing
go test -v -run 'TestNLPProcessor|TestAIContextYonetici_.*NLP|TestASearchInNaturalLanguage' ./internal/gorev/

# The two benchmarks
go test -bench=BenchmarkNLPProcessor ./internal/gorev/
```

---

## 🎯 Conclusion

The NLP Processor parses Turkish and English task queries with fixed patterns, `key:value` forms and regular
expressions into a `QueryIntent`. Its public API is small: `ProcessQuery` and the two types it works with. The
advanced search reads the intent; a query in natural language changes no task.

### 📚 Additional Resources

- **[API Documentation](../api/reference.md)**: REST API endpoints
- **[Testing Guide](testing-strategy.md)**: Testing documentation
- **[Testing Strategy](testing-strategy.md)**: Test layout and commands
- **[Contributing](contributing.md)**: How to contribute to NLP development

---

<div align="center">

**[⬆ Back to Top](#-nlp-processor---advanced-natural-language-processing)**

Made with ❤️ by the Gorev Team | Enhanced by Claude (Anthropic)

</div>
