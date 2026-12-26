# 🧠 NLP Processor - Advanced Natural Language Processing

**Version**: v0.18.1  
**Last Updated**: December 26, 2026  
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

The **NLP Processor** is the pattern-based parser in `gorev-mcpserver/internal/gorev/nlp_processor.go`. It turns a task
query in Turkish or English into a `QueryIntent`: the action the query asks for, the filters it names, an optional
time range and any task references. It matches fixed phrases, `key:value` forms and regular expressions; it calls no
model and keeps no state between calls.

### 🎯 Key Capabilities

- **🌐 Bilingual Patterns**: Turkish and English phrases are matched in the same query; there is no language detection
- **🎯 Intent Recognition**: one of seven actions (`list`, `create`, `update`, `complete`, `delete`, `search`,
  `status`); `list` is the default
- **⏰ Time Expression Parsing**: relative words (`bugün`/`today`, `yarın`/`tomorrow`, `dün`/`yesterday`,
  `bu hafta`/`this week`, `gelecek hafta`/`next week`) and `YYYY-MM-DD` dates, in the processor's time zone
- **🔍 Filter Detection**: `durum`, `oncelik` and `etiket` filters, as `key:value` forms or as phrases such as
  `yüksek öncelikli`
- **🔗 Task References**: numeric IDs, quoted titles and "recent" phrases, returned as `id:`, `title:` and
  `recent:` references for the caller to resolve
- **🏗️ Small Footprint**: the processor holds only its `*time.Location`

### 🛠️ Where It Runs

- **`SearchEngine.Search`** (`internal/gorev/search_engine.go`): runs `ProcessQuery` on a non-empty query, merges the
  filters it finds and searches the remaining text with FTS5 and, when needed, fuzzy matching. `gorev_search` in
  `advanced` mode and the `search` action of `gorev_ai` reach it this way
- **`AutoStateManager.ProcessNaturalLanguageQuery`** (`internal/gorev/auto_state_manager.go`): parses a query,
  validates the intent, carries out the action and formats the answer. `AIContextYonetici.NLPQuery` calls it when
  an `AutoStateManager` is attached; otherwise it falls back to the keyword matching of `basicNLPQuery`.
  `YeniHandlers` attaches none, so the `nlp` mode of `gorev_search` uses that fallback today

---

## 🏗️ Architecture

### 🧩 Core Components

```text
┌─────────────────┐    ┌────────────────────┐    ┌────────────────────────┐
│   Query Input   │───▶│   NLP Processor    │───▶│  QueryIntent           │
│                 │    │                    │    │ • action, filters      │
│ • Turkish/Eng   │    │ • parseAction      │    │ • time range, text     │
│ • key:value     │    │ • parseTimeExpr.   │    │ • references           │
│ • Phrases       │    │ • searchFilters    │    │ • confidence           │
│                 │    │ • parseTaskRefs    │    └───────────┬────────────┘
└─────────────────┘    └────────────────────┘                │
                                                             ▼
                                          ┌──────────────────────────────────┐
                                          │ Callers                          │
                                          │ • SearchEngine (FTS5, filters)   │
                                          │ • AutoStateManager (actions)     │
                                          │ • AIContextYonetici.NLPQuery     │
                                          └──────────────────────────────────┘
```

### 📦 Module Structure

```text
internal/gorev/
├── nlp_processor.go        // NLPProcessor, QueryIntent, TimeRange and the parsers
├── nlp_processor_test.go   // tests and the two benchmarks
├── search_engine.go        // SearchEngine calls ProcessQuery
├── auto_state_manager.go   // ProcessNaturalLanguageQuery calls ProcessQuery
└── ai_context_yonetici.go  // NLPQuery calls ProcessNaturalLanguageQuery or basicNLPQuery
```

### 🔧 Processing Pipeline

1. **📝 Normalization**: lowercase and trim the query
2. **⏰ Time Expressions**: `parseTimeExpressions` reads relative words and `YYYY-MM-DD` dates; sets `TimeRange` and
   adds 0.3 to `Confidence`
3. **🎯 Action**: `parseAction` tries multi-word patterns first, then single-word patterns, and falls back to
   `list`; sets `Action` and adds 0.4
4. **🔍 Filters and Text**: `searchFilters` reads `key:value` forms and phrases; sets `Filters` and the remaining
   `Text`, and adds 0.3 when at least one filter was found
5. **🔗 Task References**: `parseTaskReferences` sets `Parameters["task_references"]` and adds 0.2
6. **🔄 Log and Return**: logs the query, action and confidence and returns the intent; the error is always `nil`

---

## 📚 API Reference

### 🏗️ Core Structure

#### QueryIntent

```go
type QueryIntent struct {
    Action     string                 `json:"action"`       // Detected action
    Filters    map[string]interface{} `json:"filters"`      // Filters read from the query
    Parameters map[string]interface{} `json:"parameters"`   // Holds "task_references"
    TimeRange  *TimeRange             `json:"time_range,omitempty"`
    Confidence float64                `json:"confidence"`   // Sum of the weights of the matches
    Raw        string                 `json:"raw"`          // Original query text
    Text       string                 `json:"text"`         // Query text left without its filters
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

Main method that matches the query against the action, time, filter and reference patterns. It never returns a
non-nil error.

**Parameters**:

- `query`: Raw natural language input string

**Returns**:

- `*QueryIntent` - The action, filters, text, time range, references and confidence

**Example**:

```go
intent, err := nlp.ProcessQuery("yeni görev oluştur: API entegrasyonu yarın deadline ile")
if err != nil {
    log.Printf("Processing error: %v", err)
    return
}

fmt.Printf("Action: %s, Confidence: %.2f\n", intent.Action, intent.Confidence)
// Output: Action: create, Confidence: 0.70
```

#### ExtractTaskContent(query string) map[string]interface{}

```go
func (nlp *NLPProcessor) ExtractTaskContent(query string) map[string]interface{}
```

Extracts task content from a create query: it removes the action words, splits the title from the description at
the first `:` or ` - `, and adds a `due_date` when `parseTimeExpressions` finds a time expression. The `due_date` is
the start of the day of that expression, in the processor's time zone, formatted as RFC 3339.

**Parameters**:

- `query`: Natural language task description

**Returns**:

- `map[string]interface{}` - Extracted keys: `title`, `description`, `due_date`

**Example**:

```go
content := nlp.ExtractTaskContent("Frontend geliştirme: Kullanıcı login sayfası yarın teslim")
// Returns:
// {
//   "title": "Frontend geliştirme",
//   "description": "Kullanıcı login sayfası yarın teslim",
//   "due_date": "2026-12-27T00:00:00+03:00" // tomorrow 00:00 in the processor's time zone
// }
```

#### ValidateIntent(ctx context.Context, intent *QueryIntent) error

```go
func (nlp *NLPProcessor) ValidateIntent(ctx context.Context, intent *QueryIntent) error
```

Checks that the intent can be acted on. It refuses a `Confidence` below 0.3, an empty `Action`, a `create` whose raw
query names neither `görev` nor `task`, and an `update`, `complete` or `delete` without `task_references`. Its
messages come from i18n keys (`error.queryConfidenceTooLow`, `error.noActionIdentified`,
`error.createActionRequiresContent`, `error.actionRequiresTaskReference`).

**Parameters**:

- `ctx`: The context; it carries the language of the messages
- `intent`: QueryIntent to validate

**Returns**:

- `error` - Validation error or nil if valid

**Example**:

```go
if err := nlp.ValidateIntent(ctx, intent); err != nil {
    return fmt.Errorf("invalid intent: %w", err)
}
```

#### FormatResponse(action string, results interface{}, lang string) string

```go
func (nlp *NLPProcessor) FormatResponse(action string, results interface{}, lang string) string
```

Formats the answer from the Turkish and English templates of the processor. `lang` `"en"` selects English; every
other value, including an empty one, selects Turkish. `list` and `search` read `[]*Gorev`; `create` reads a task
title string; `update`, `complete`, `delete` and `status` read the internal `*taskActionOutcome` and write one line
per task, followed by the reasons of the references that named no task.

**Parameters**:

- `action`: Action that was performed
- `results`: Operation results
- `lang`: Response language (`"tr"` or `"en"`)

**Returns**:

- `string` - Formatted response message

**Example**:

```go
response := nlp.FormatResponse("create", "API entegrasyonu", "tr")
// Returns: "Görev başarıyla oluşturuldu: API entegrasyonu"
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

`AIContextYonetici.NLPQuery` runs `AutoStateManager.ProcessNaturalLanguageQuery` when an `AutoStateManager` is
attached, and `basicNLPQuery` otherwise. `basicNLPQuery` matches its own keywords (`bugün`, `son oluşturduğum`,
`yüksek öncelik`, `blokaj`, `etiket:` and others). `YeniHandlers` does not attach an `AutoStateManager`.

#### Basic Integration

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

#### Advanced Integration with Error Handling

`AutoStateManager.ProcessNaturalLanguageQuery` runs the whole action path: parse, validate, execute and format. It
records the query in the AI context and returns a map with the `response`, the `intent` and the `result`.

```go
// In internal/gorev/auto_state_manager.go (ProcessNaturalLanguageQuery)
intent, err := asm.nlpProcessor.ProcessQuery(query)
if err != nil {
    return nil, err
}

if err := asm.nlpProcessor.ValidateIntent(ctx, intent); err != nil {
    return nil, err
}

result, err := asm.executeAction(ctx, intent)
if err != nil {
    return nil, err
}

response := asm.nlpProcessor.FormatResponse(intent.Action, result, lang)

return map[string]interface{}{
    "response": response,
    "intent":   intent,
    "result":   result,
}, nil
```

`executeAction` routes the seven actions: `list`, `create`, `update`, `complete`, `delete`, `search` and `status`.
`create` calls `ExtractTaskContent` and `GorevOlustur`; `update` and `complete` check the rule of a change of status
through `durumGecisiniKontrolEt`; a reference that names no task is returned in `Unresolved` and written after the
tasks by `FormatResponse`.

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

`NewNLPProcessor` returns a struct holding only `TimeZone`; `ProcessQuery` allocates a new intent and new maps on
every call and writes no shared state, so one instance can serve concurrent calls (see
`TestNLPProcessor_ConcurrentAccess`).

---

## 🧪 Testing Strategy

### 📋 Test Coverage Overview

The tests in `internal/gorev/nlp_processor_test.go` cover `ProcessQuery`, `parseTimeExpressions`, `searchFilters`,
`parseTaskReferences`, `ExtractTaskContent`, `FormatResponse`, `ValidateIntent`, `BuildQuery` and concurrent access;
two benchmarks sit in the same file. `internal/gorev/ai_context_nlp_test.go` covers `AIContextYonetici.NLPQuery`,
including the `AutoStateManager` path and the `basicNLPQuery` fallback. `internal/gorev/search_engine_fts_test.go`
covers the FTS5 search and the filters the processor reads from a query.

The repository reports the coverage of the whole server: 70.7% of its statements (`make test-coverage`, goal 80%+).
No separate figure for the NLP processor is reported.

### 🏗️ Test Structure

```text
internal/gorev/
├── nlp_processor.go          // implementation
├── nlp_processor_test.go     // tests and the two benchmarks
├── ai_context_nlp_test.go    // AIContextYonetici.NLPQuery tests
└── search_engine_fts_test.go // FTS5 search and query filter tests
```

### 🧪 Example Test Cases

#### Intent Recognition Tests

```go
// In internal/gorev/nlp_processor_test.go (TestNLPProcessor_ProcessQuery)
tests := []struct {
    name           string
    query          string
    expectedAction string
    minConfidence  float64
}{
    {name: "Turkish task list", query: "görevleri göster", expectedAction: "list", minConfidence: 0.4},
    {name: "English task list", query: "show tasks", expectedAction: "list", minConfidence: 0.4},
    {name: "Turkish task creation", query: "yeni görev oluştur: Frontend API entegrasyonu",
        expectedAction: "create", minConfidence: 0.4},
    {name: "English task creation", query: "create task: Update user authentication",
        expectedAction: "create", minConfidence: 0.4},
    {name: "Turkish completion", query: "görev #123 tamamla", expectedAction: "complete", minConfidence: 0.6},
    {name: "English completion", query: "complete task #456", expectedAction: "complete", minConfidence: 0.6},
}

// The test then checks intent.Action, intent.Confidence >= minConfidence and intent.Raw == tt.query.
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

`ProcessQuery` has no failure path. `ValidateIntent` builds its messages with `i18n.TWithLang` and returns them as
errors that the caller can wrap with context:

```go
// In internal/gorev/nlp_processor.go (ValidateIntent)
if intent.Confidence < constants.ConfidenceThreshold {
    return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.queryConfidenceTooLow",
        map[string]interface{}{"Confidence": fmt.Sprintf("%.2f", intent.Confidence), "Query": intent.Raw}))
}
```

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

#### 1. **Query Optimization**

- **Use the filters the parser knows**: `durum:beklemede`, `durum:devam_ediyor`, `durum:tamamlandi`, `durum:iptal`,
  `oncelik:dusuk`, `oncelik:orta`, `oncelik:yuksek` and `etiket:<name>`. The English names `status:`, `priority:` and
  `tag:` map to the same filters
- **Use the phrases of `searchFilterPhrases`**: `yüksek öncelikli`, `düşük öncelikli`, `pending`, `in progress`,
  `completed`, and their Turkish and English forms
- **Use the time words of `parseTimeExpressions`**: `bugün`, `yarın`, `bu hafta`, `gelecek hafta` and their English
  forms, or a `YYYY-MM-DD` date
- **Use the phrases of `parseAction`**: `görevleri göster` or `show tasks` for `list`, `yeni görev oluştur` or
  `create task` for `create`, `görev #123 tamamla` or `complete task #456` for `complete`

#### 2. **Error Handling Strategy**

`ProcessQuery` never fails. Check an intent with `ValidateIntent` before acting on it; it refuses a confidence below
0.3, an empty action, a `create` without `görev`/`task`, and an `update`, `complete` or `delete` without a task
reference:

```go
if err := asm.nlpProcessor.ValidateIntent(ctx, intent); err != nil {
    return nil, err
}
```

The `nlp` mode of `gorev_search` answers with the message of `i18n.TQueryFailed` when `NLPQuery` returns an error.

#### 3. **Language Handling**

`QueryIntent` carries no language. `FormatResponse` selects Turkish or English from its `lang` argument (`"en"` is
English, every other value Turkish). The parser itself matches its Turkish and English patterns against every query.

---

## 🔧 Troubleshooting

### 🚨 Common Issues and Solutions

#### 1. **Low Confidence Scores**

`Confidence` starts at 0 and adds a weight for each kind of match: `0.4` for an action, `0.3` for a time range, `0.3`
for filters and `0.2` for task references. `parseAction` returns `list` when no pattern matches, so a query from
`ProcessQuery` has at least 0.4. `ValidateIntent` refuses a confidence below `constants.ConfidenceThreshold` (0.3).
A confidence of 0.4 (only the action matched) is valid; adding a filter or a time word raises it.

#### 2. **Language Detection Issues**

There is no language detection step. `parseTimeExpressions` checks Turkish and English words in one map, and
`parseAction` checks both word lists. Write a phrase the lists contain (`oluştur` or `create`, `bugün` or `today`);
a query mixing words of both languages matches the patterns it actually contains.

#### 3. **Time Expression Parsing Failures**

`parseTimeExpressions` recognizes the fixed words `bugün`, `yarın`, `dün`, `bu hafta`, `gelecek hafta` and the
English `today`, `tomorrow`, `yesterday`, `this week` and `next week`, then a `YYYY-MM-DD` date matched by
`(\d{4}-\d{2}-\d{2})`. The words return a day or week range whose `Start` and `End` are in the processor's
`TimeZone`; a date returns a one-day range with `Relative` set to `specific_date`. Expressions outside this list
(for example "in 3 days") are not recognized.

### 🔍 Testing Queries

Run the processor tests and benchmarks from `gorev-mcpserver`:

```bash
cd gorev-mcpserver

# The processor and NLPQuery tests
go test -v -run 'TestNLPProcessor|TestAIContextYonetici_NLPQuery' ./internal/gorev/

# The two benchmarks
go test -bench=BenchmarkNLPProcessor ./internal/gorev/
```

---

## 🎯 Conclusion

The NLP Processor parses Turkish and English task queries with fixed patterns, key:value forms and regular
expressions into a `QueryIntent` that callers can validate and act on. Its public API is small: parsing,
extracting task content, validating an intent, building a structured query and formatting an answer.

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
