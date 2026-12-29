# 🧪 Gorev Testing Strategy - Comprehensive Test Infrastructure

**Version**: v0.19.0
**Last Updated**: December 29, 2026
**Coverage**: Server 70.7% of statements (goal 80%+) | VS Code extension: no coverage report
**Status**: Production Ready
**Compliance**: Rule 15 Compliant

---

## 📋 Table of Contents

1. [Overview](#-overview)
2. [Testing Philosophy](#-testing-philosophy)
3. [Test Suite Architecture](#%EF%B8%8F-test-suite-architecture)
4. [New Test Files Analysis](#-new-test-files-analysis)
5. [Testing Methodologies](#-testing-methodologies)
6. [CI/CD Integration](#-cicd-integration)
7. [Performance Testing](#-performance-testing)
8. [Best Practices](#-best-practices)
9. [Troubleshooting](#-troubleshooting)

---

## 📝 Overview

Gorev v0.14.0 introduced a **comprehensive testing infrastructure expansion** with 8 critical test suites. Today the
Go server is at **70.7% of its statements** (`make test-coverage`; goal 80%+), and the VS Code extension has no
coverage report: its suite runs inside the extension host, where no collector is attached. This document outlines our
testing strategy, methodologies, and best practices following **Rule 15 compliance** principles.

### 🎯 Testing Objectives

- **🔒 Zero Regression**: Prevent any existing functionality breakage
- **⚡ Performance Validation**: Ensure optimal performance across all operations
- **🛡️ Security Assurance**: Validate security measures and compliance
- **🌍 Cross-Platform Reliability**: Ensure consistent behavior across platforms
- **🧠 AI Integration Stability**: Validate AI context and NLP processing
- **📊 Resource Management**: Verify efficient resource usage and cleanup

### 📊 Coverage Metrics

| Area | Coverage | Where the tests live |
|------|----------|----------------------|
| **Go server** | 70.7% of statements (`make test-coverage`; goal 80%+) | `gorev-mcpserver/internal`, `cmd/gorev` and `test/` |
| **VS Code extension** | No coverage report (runs inside the extension host) | `gorev-vscode/test/unit/` and `test/integration/playwright/` |

---

## 🎯 Testing Philosophy

### 📖 Rule 15 Testing Principles

Our testing strategy strictly adheres to **Rule 15 compliance**:

#### ✅ Zero Suppressions Policy

```go
// ✅ GOOD: Proper error handling in tests
func TestDatabaseOperations(t *testing.T) {
    vy, cleanup := testinghelpers.SetupTestDatabase(t, testinghelpers.DefaultTestDatabaseConfig())
    t.Cleanup(cleanup)

    _, err := vy.GorevleriGetir(context.Background(), "", "", "")
    require.NoError(t, err)
}
```

A test that discards an error returned by a call, or disables a check (`@ts-ignore`, `eslint-disable`), is refused
under **Rule 15**.

#### 🏗️ DRY Test Patterns

`internal/testing/helpers.go` holds the one setup pattern the suites share:

```go
// ✅ GOOD: Reusable test helpers in internal/testing
func TestUserOperations(t *testing.T) {
    isYonetici, cleanup := testinghelpers.SetupTestEnvironmentBasic(t)
    defer cleanup()

    task, err := testinghelpers.StoreTask(context.Background(), isYonetici,
        "Başlık", "", "orta", "", "", nil)
    require.NoError(t, err)
    assert.NotEmpty(t, task.ID)
}
```

#### 🔧 Comprehensive Resource Cleanup

```go
func TestDatabaseOperations(t *testing.T) {
    vy, cleanup := testinghelpers.SetupTestDatabase(t, testinghelpers.DefaultTestDatabaseConfig())
    t.Cleanup(cleanup) // closes the database, and fails the test if it cannot

    _, err := vy.GorevleriGetir(context.Background(), "", "", "")
    require.NoError(t, err)
}
```

---

## 🏗️ Test Suite Architecture

### 📁 Directory Structure

```text
gorev-mcpserver/
├── internal/
│   ├── gorev/
│   │   ├── *_test.go                    # Core business logic and data layer tests
│   │   ├── ai_context_nlp_test.go       # AI context NLP query tests
│   │   ├── ai_context_query_rules_test.go # A phrase of a query is answered as it asks
│   │   ├── ai_context_search_test.go    # A search in natural language changes no task
│   │   ├── ai_context_yonetici_error_test.go     # AI context error scenarios
│   │   ├── ai_context_yonetici_missing_test.go   # AI context fallback branches
│   │   ├── batch_processor_tag_delete_test.go     # Bulk tag and delete operations
│   │   ├── batch_processor_test.go                # Bulk status transitions
│   │   ├── file_watcher_test.go                   # File system monitoring
│   │   └── nlp_processor_test.go                  # Natural language processing
│   ├── mcp/
│   │   ├── handlers_test.go             # MCP handler integration tests
│   │   ├── concurrency_test.go          # Concurrent operation tests
│   │   ├── benchmark_test.go            # Performance benchmarks
│   │   └── *_test.go                    # One test file or more per MCP module
│   ├── testing/
│   │   ├── helpers.go                   # Test database and environment helpers
│   │   ├── tasks.go                     # StoreTask helper
│   │   ├── task_ids.go                  # Short ID fixtures
│   │   ├── links.go                     # Dependency link fixtures
│   │   ├── seeder.go                    # TestDataSeeder
│   │   ├── exportshape.go               # Export/import shape fixtures
│   │   ├── race_enabled.go              # RaceDetectorEnabled under -race
│   │   ├── race_disabled.go             # RaceDetectorEnabled without -race
│   │   └── fixtures/
│   │       └── sample_data.go           # Sample projects, tasks, subtasks and tags
│   ├── api/                             # REST API, workspace and MCP bridge tests
│   ├── daemon/                          # Daemon lock file and health tests
│   └── ai/                              # AI provider tests
├── cmd/gorev/                           # CLI command tests
├── test/
│   ├── integration_test.go              # End-to-end integration scenarios
│   ├── mcp_server_integration_test.go   # MCP server integration tests
│   ├── export_import_integration_test.go
│   └── ide_integration_test.go
└── ../docs/development/testing-strategy.md  # This document
```

### 🧩 Test Categories

#### 1. **Unit Tests** (`*_test.go`)

- **Scope**: Individual function/method testing
- **Purpose**: Validate core business logic in isolation
- **Coverage**: the server is at 70.7% of its statements (`make test-coverage`; goal 80%+)

#### 2. **Integration Tests** (`test/*_test.go`)

- **Scope**: Component interaction testing
- **Purpose**: Validate system integration points
- **Coverage**: All major feature workflows (no separate build tag; the `test` package runs with the suite)

#### 3. **Performance Tests** (`benchmark_test.go`)

- **Scope**: Performance validation and regression detection
- **Purpose**: Ensure optimal resource usage
- **Coverage**: Critical path operations

#### 4. **End-to-End Tests** (`gorev-vscode/test/integration/playwright/`)

- **Scope**: Full system workflow testing through the REST API and the Web UI
- **Purpose**: Validate complete user scenarios against a running `gorev serve`
- **Coverage**: Major user journeys; they are not part of `npm test`

---

## 🆕 New Test Files Analysis

### 1. **ai_context_nlp_test.go**, **ai_context_query_rules_test.go** - NLP Query Through the AI Context

**Purpose**: Test `AIContextYonetici.NLPQuery` over a mock data manager (`NewMockVeriYonetici`)

**Key Test Cases**:

```go
func TestAIContextYonetici_NLPQueryComprehensive(t *testing.T) {
    vy := NewMockVeriYonetici()
    acy := YeniAIContextYonetici(vy)
    now := time.Now()

    // ... pending-1, progress-1, completed-1 and recent-1 are stored, pending-1 waits
    // for progress-1, and pending-1 and progress-1 have interactions today

    testCases := []struct {
        name           string
        query          string
        expectedCount  int
        expectedTasks  []string // Task IDs we expect to find
        description    string
        validateResult func(t *testing.T, tasks []*Gorev, query string)
    }{
        {
            name:          "Today interactions query",
            query:         "bugün",
            expectedCount: 2,
            expectedTasks: []string{"pending-1", "progress-1"},
            description:   "Should return tasks interacted with today",
            validateResult: func(t *testing.T, tasks []*Gorev, query string) {
                taskIDs := make(map[string]bool)
                for _, task := range tasks {
                    taskIDs[task.ID] = true
                }
                if !taskIDs["pending-1"] || !taskIDs["progress-1"] {
                    t.Errorf("Expected tasks from today's interactions for query '%s'", query)
                }
            },
        },
        // ... the other cases
    }

    for _, tc := range testCases {
        t.Run(tc.name, func(t *testing.T) {
            result, err := acy.NLPQuery(context.Background(), tc.query)
            if err != nil {
                t.Errorf("Unexpected error for query '%s': %v", tc.query, err)
                return
            }
            if len(result) != tc.expectedCount {
                t.Errorf("Expected %d tasks for query '%s', got %d. Description: %s",
                    tc.expectedCount, tc.query, len(result), tc.description)
            }
            if tc.validateResult != nil {
                tc.validateResult(t, result, tc.query)
            }
        })
    }
}
```

**Coverage Areas**:

- Queries for today's interactions, last created and recently created tasks
- Status, priority and blocked-task queries (`tamamlanmamış`, `devam eden`, `blokaj`)
- Tag, project and free-text queries, case-insensitive text search and empty queries
- Database errors and edge-case queries (long, special characters, Unicode)
- That a phrase is answered as it asks, at every run (`TestAPhraseOfAQueryIsAnsweredAsItAsks`):
  `yüksek öncelik` gives the tasks of high priority, `tamamlanmamış` the tasks which are not completed, of two
  phrases in one query the one which the query names first answers, and `blokaj` gives the error of the data layer

### 2. **ai_context_yonetici_error_test.go** - AI Context Error Scenarios

**Purpose**: Validate error handling and edge cases of `AIContextYonetici` over `NewMockVeriYonetici`

**Key Test Cases**:

```go
func TestAIContextYonetici_GetContext_ErrorHandling(t *testing.T) {
    vy := NewMockVeriYonetici()
    acy := YeniAIContextYonetici(vy)

    vy.shouldReturnError = true
    vy.errorToReturn = errors.New("database connection failed")

    _, err := acy.GetContext(context.Background())
    if err == nil {
        t.Error("Expected error but got none")
    }
}
```

**Coverage Areas**:

- `addToRecentTasks` ordering, duplicates and the 10-task limit
- Database errors from `GetContext` and `NLPQuery` through `shouldReturnError`
- `BatchUpdate` with valid, missing, empty, invalid-status and mixed updates
- Edge cases of `GetActiveTask` and `recordInteraction`

### 3. **ai_context_yonetici_missing_test.go** - Fallback Paths and Missing Dependencies

**Purpose**: Test the branches of `AIContextYonetici` which run with a data layer which holds little, and over errors

**Key Test Cases**:

```go
func TestAIContextYonetici_NLPQueryBasic(t *testing.T) {
    vy := NewMockVeriYonetici()
    acy := YeniAIContextYonetici(vy)

    task := &Gorev{ID: "task-1", Title: "Test Task 1", Status: constants.TaskStatusPending,
        Priority: constants.PriorityHigh, CreatedAt: time.Now(),
        Tags: []*Etiket{{ID: "tag-1", Name: "urgent"}}}
    vy.gorevler["task-1"] = task
    vy.allTasks = []*Gorev{task}

    tasks, err := acy.NLPQuery(context.Background(), "etiket: urgent")
    if err != nil {
        t.Errorf("Expected no error but got: %v", err)
    }
    if len(tasks) != 1 {
        t.Errorf("Expected 1 task, got %d", len(tasks))
    }
}
```

**Coverage Areas**:

- Public `RecordInteraction` persistence
- `getTodayInteractions`, `getTasksFromInteractions` and `getLastCreatedTasks` ordering
- Text, tag and project searches of the query in natural language
- Database errors from `NLPQuery`

### 4. **ai_context_search_test.go** - A Search Changes No Task

**Purpose**: Pin that a query in natural language only reads

**Key Test Cases**:

```go
func TestASearchInNaturalLanguageChangesNoTask(t *testing.T) {
    vy := NewMockVeriYonetici()
    acy := YeniAIContextYonetici(vy)
    before := howTheTasksStand(vy)

    for _, query := range []string{"show the last task I closed", "remove the last task",
        "complete task #1", "create task: review the pull request", "tasks done last week", "görev #2 tamamla"} {
        tasks, err := acy.NLPQuery(context.Background(), query)
        require.NoError(t, err)
        assert.Equal(t, before, howTheTasksStand(vy), "no task was made, changed or removed")
    }
}
```

**Coverage Areas**:

- Queries which read as an action, in English and in Turkish: no task is made, changed or removed
- The answer of such a query names tasks which were there

### 5. **batch_processor_tag_delete_test.go** - Bulk Tag and Delete Operations

**Purpose**: Validate bulk tag changes and bulk deletion with confirmation

**Key Test Cases**:

```go
func TestBatchProcessor_BulkTagOperation(t *testing.T) {
    vy := NewMockVeriYonetici()
    bp := NewBatchProcessor(vy)
    acy := YeniAIContextYonetici(vy)
    bp.SetAIContextManager(acy)

    // ... task-1, task-2 and task-3 are stored, and task-3 has the tag "existing"

    testCases := []struct {
        name           string
        request        BulkTagOperationRequest
        expectedResult struct {
            successful  int
            failed      int
            warnings    int
            errorResult bool
        }
        description string
    }{
        {
            name: "Add tags to tasks",
            request: BulkTagOperationRequest{
                TaskIDs:   []string{"task-1", "task-2"},
                Tags:      []string{"important", "frontend"},
                Operation: "add",
            },
            expectedResult: struct {
                successful  int
                failed      int
                warnings    int
                errorResult bool
            }{
                successful:  2,
                failed:      0,
                warnings:    0,
                errorResult: false,
            },
            description: "Should add tags to tasks that don't have them",
        },
        // ... remove, replace, no changes needed, invalid operation, dry run and
        // non-existent task cases, each run through bp.BulkTagOperation
    }
}
```

**Coverage Areas**:

- Bulk tag operations: add, remove, replace, invalid operation, dry run and missing task
- Bulk delete: the expected confirmation text, `Force`, `DeleteSubtasks` and `DryRun`
- Parent tasks with subtasks, non-existent tasks and error reporting

### 6. **batch_processor_test.go** - Bulk Status Transitions

**Purpose**: Test `BatchProcessor` construction and bulk status transitions

**Key Test Cases**:

```go
func TestBulkStatusTransition_Basic(t *testing.T) {
    vy := NewMockVeriYonetici()
    bp := NewBatchProcessor(vy)

    // ... task-1 and task-2 are pending, and task-3 is completed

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
        // ... empty list, non-existent task, already-in-target, mixed and invalid status cases
    }
}
```

**Coverage Areas**:

- `NewBatchProcessor` and `SetAIContextManager`
- Allowed and refused status transitions (`validateStatusTransition`)
- `BulkStatusTransition` results for valid, invalid and mixed requests, including `DryRun`
- Updates through the AI context

### 7. **file_watcher_test.go** - File System Monitoring

**Purpose**: Test file watching, task-path associations and automatic status updates

**Key Test Cases**:

```go
func TestFileWatcher_AddTaskPath(t *testing.T) {
    vy := NewMockVeriYonetici()
    fw, err := NewFileWatcher(vy, DefaultFileWatcherConfig())
    require.NoError(t, err)
    t.Cleanup(func() { require.NoError(t, fw.Close()) })

    err = fw.AddTaskPath(context.Background(), "task-1", filepath.Join(t.TempDir(), "test.go"))
    require.NoError(t, err)
}
```

**Coverage Areas**:

- Default configuration: watched extensions, ignore patterns, 500 ms debounce, 10 MB limit
- `AddTaskPath`, `RemoveTaskPath`, `RemoveTask`, `GetWatchedPaths` and `GetTaskPaths`
- `shouldIgnore`, event operation names, `GetStats`, `Stop`, `Close` and discarding pending events
- Status update on a file change; a pending task starts only when nothing holds it back
- Directory detection and concurrent operations

### 8. **nlp_processor_test.go** - Natural Language Processing

**Purpose**: Validate what `NLPProcessor` reads from a query, with benchmarks

**Key Test Cases**:

```go
func TestNLPProcessor_ProcessQuery(t *testing.T) {
    nlp := NewNLPProcessor()
    intent, err := nlp.ProcessQuery("show tasks")
    require.NoError(t, err)
    assert.Equal(t, "list", intent.Action)
}
```

**Coverage Areas**:

- Turkish and English queries which name an action, and one which names none
- The action of a query is the one it names first, be the phrase one word or several, and a phrase names it
  only as a word of its own (`TestTheActionOfAQueryIsTheOneItNamesFirst`, `TestTheActionOfAQueryIsNamedByAWordOfItsOwn`,
  `TestFirstPhraseNamed`, `TestWordPlace`)
- Time expressions, search filters and filters carried by the intent
- Concurrent access and the benchmarks `BenchmarkNLPProcessor_ProcessQuery` and
  `BenchmarkNLPProcessor_ParseTimeExpressions`

---

## 🔬 Testing Methodologies

### 1. **Table-Driven Tests**

**Philosophy**: Systematic test case organization with comprehensive coverage

`internal/mcp/test_helpers_test.go` wraps the pattern in `TestCase`, `ValidationTestCase` and
`HandlerTestCase`, run by `runTableDrivenTest`, `ValidationTestRunner` and `HandlerTestRunner`.

```go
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
```

### 2. **Race Condition Testing**

**Philosophy**: Ensure thread safety under concurrent load

`internal/mcp/concurrency_test.go` provides `RunConcurrencyTest`, which runs an operation in each of
`Goroutines` goroutines, `OperationsPerGoroutine` times per goroutine, collects the errors under a
mutex and fails the test when the failures exceed `AllowedFailures`; `internal/gorev/veri_yonetici_test.go`
runs its own goroutine tests over the real data layer (see Load Testing).

```go
func TestConcurrentToolRegistration(t *testing.T) {
    config := &testinghelpers.TestDatabaseConfig{
        UseTempFile:     true, // a file, since ":memory:" gives every connection its own database
        MigrationsPath:  constants.TestMigrationsPathMCP,
        CreateTemplates: true,
        InitializeI18n:  true,
    }
    isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
    defer cleanup()

    result := RunConcurrencyTest(t, ConcurrencyTestConfig{
        Name:                   "ConcurrentToolRegistration",
        Setup: func() interface{} { return YeniHandlers(isYonetici) },
        Cleanup: func() {},
        Operation: func(data interface{}) error {
            handlers := data.(*Handlers)
            s := server.NewMCPServer("concurrent-server", "1.0.0")
            registry := NewToolRegistry(handlers)
            registry.RegisterAllTools(s)
            return nil
        },
        Goroutines:             constants.TestConcurrencyMedium,
        OperationsPerGoroutine: constants.TestConcurrencySmall,
        Timeout:                constants.TestTimeoutLargeSeconds * time.Second,
        ExpectRaceCondition:    false,
        AllowedFailures:        0,
    })
    if result.ExecutionTime > constants.TestTimeoutMediumSeconds*time.Second {
        t.Errorf("Tool registration took too long: %v", result.ExecutionTime)
    }
}
```

### 3. **Resource Cleanup Testing**

**Philosophy**: Ensure proper resource management following Rule 15

```go
func TestResourceCleanup(t *testing.T) {
    _, cleanup := testinghelpers.SetupTestDatabase(t, testinghelpers.DefaultTestDatabaseConfig())
    defer cleanup() // closes the database and fails the test if Kapat fails

    t.Run("temporary home", func(t *testing.T) {
        testinghelpers.UseTempHome(t) // sets HOME and USERPROFILE to a directory of the test
    })

    t.Run("working directory", func(t *testing.T) {
        testinghelpers.Chdir(t, t.TempDir()) // the previous directory is restored when it ends
    })
}
```

### 4. **Error Boundary Testing**

**Philosophy**: Validate system behavior under error conditions

```go
func TestTheMistakesOfACallerAreInvalidInput(t *testing.T) {
    alan := yeniKimlikAlani(t) // a workspace with chosen task IDs
    ctx := context.Background()

    tests := []struct {
        name  string
        cagri func() error
        want  string
    }{
        {
            name:  "a status a task cannot have",
            cagri: func() error { return alan.iy.GorevDurumGuncelle(ctx, alan.tek.ID, "archived") },
            want: i18n.TWithLang("en", "error.invalidStatus", map[string]interface{}{
                "Status":        "archived",
                "ValidStatuses": "beklemede, devam_ediyor, tamamlandi, iptal",
            }),
        },
        {
            name: "a start while the task waits for one that is not completed",
            cagri: func() error {
                return alan.iy.GorevDurumGuncelle(ctx, alan.tek.ID, constants.TaskStatusInProgress)
            },
            want: i18n.TWithLang("en", "error.taskCannotStartDependencies", map[string]interface{}{
                "Dependencies": []string{alan.tek2.Title},
            }),
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.cagri()
            var invalid *gorev.InvalidInputError
            require.ErrorAs(t, err, &invalid, "%v", err)
            assert.Equal(t, tt.want, err.Error())
        })
    }
}
```

---

## 🚀 CI/CD Integration

### 🔧 GitHub Actions Configuration

Three test and quality workflows run on every pull request and every push to `main` or `develop`, and each can
also be started by hand.

#### Complete Test Pipeline

```yaml
# .github/workflows/go-test.yml
# working-directory: ./gorev-mcpserver
- uses: ./.github/actions/web-ui   # builds the Web UI that the binary embeds
- uses: actions/setup-go@v4
  with:
    go-version: '1.23'
- run: go mod download
- run: go mod verify
- uses: golangci/golangci-lint-action@v8
  with:
    version: v2.16.0
- run: go test -race -p 1 -coverprofile=coverage.txt -covermode=atomic -timeout 60m ./...
- uses: actions/upload-artifact@v4  # keeps the coverage profile (coverage.txt) for 14 days
```

The workflow writes the profile with `-coverprofile=coverage.txt -covermode=atomic` before it uploads it.

The extension workflow compiles, lints and runs the suite inside the extension host:

```yaml
# .github/workflows/vscode-extension.yml
# working-directory: ./gorev-vscode
- run: npm ci
- run: xvfb-run -a npm test
```

The `npm test` script is `npm run compile && npm run lint && node ./test/runTest.js`; the headless VS Code needs a
display, which `xvfb-run -a` gives it. The documentation workflow checks the Markdown pages:

```yaml
# .github/workflows/docs-quality.yml
- run: npm run lint:md:check
- run: ./scripts/check-links.sh
- run: npm run docs:links
- run: npm run docs:spelling
- run: ./scripts/validate-docs.sh --versions --verbose
- run: ./scripts/validate-docs.sh --verbose
```

#### Quality Gates Configuration

The workflows have no coverage threshold: the server is at 70.7% of its statements and the goal of 80%+ is a rule
of `CLAUDE.md`, not a failing check in CI. The gates that run are:

- `go-test.yml` fails on a lint or test failure and uploads `coverage.txt` as an artifact
- `vscode-extension.yml` fails when compile, lint or the extension-host suite fails
- `docs-quality.yml` fails on `npm run lint:md:check`, `npm run docs:spelling`, the version consistency check,
  the required documentation files and a broken internal link in `./scripts/check-links.sh`; the
  `npm run docs:links` step and the external link checks run with `continue-on-error: true` / `|| true`
- No workflow runs a duplication check such as `cpd`

### 📊 Test Reporting and Metrics

#### Coverage Reporting

```bash
cd gorev-mcpserver

# Generate coverage.out and coverage.html: go test -v -coverprofile=coverage.out ./...
make test-coverage

# The same from the repository root
make server-coverage

# Function-level coverage
go tool cover -func=coverage.out
```

#### Performance Benchmarking

```bash
# Run benchmarks
cd gorev-mcpserver

# CPU benchmarks
go test -bench=. -benchmem -cpuprofile=cpu.prof ./internal/gorev/

# Memory benchmarks
go test -bench=. -benchmem -memprofile=mem.prof ./internal/gorev/

# Repeat a benchmark in the MCP package
go test -bench=. -benchmem ./internal/mcp/
```

---

## 📈 Performance Testing

### 🏃‍♂️ Benchmark Suite

#### NLP Processor Benchmarks

```go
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
```

`TestNLPProcessor_ConcurrentAccess` runs queries from several goroutines; the race detector of the suite checks it.

#### Database Operation Benchmarks

`internal/gorev/veri_yonetici_test.go` holds `BenchmarkVeriYonetici_GorevKaydet`,
`BenchmarkVeriYonetici_GorevleriGetir`, `BenchmarkVeriYonetici_ProjeKaydet` and
`BenchmarkVeriYonetici_GorevGuncelle`; `internal/mcp/benchmark_test.go` holds benchmarks and no test.

```go
func BenchmarkVeriYonetici_GorevKaydet(b *testing.B) {
    vy, err := YeniVeriYonetici(":memory:", "file://../../internal/veri/migrations")
    if err != nil {
        b.Fatalf("failed to create VeriYonetici: %v", err)
    }
    b.Cleanup(func() { require.NoError(b, vy.Kapat()) })

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        gorev := &Gorev{
            ID:        fmt.Sprintf("benchmark-%d", i),
            Title:     fmt.Sprintf("Benchmark Task %d", i),
            Status:    "beklemede",
            Priority:  "orta",
            CreatedAt: time.Now(),
            UpdatedAt: time.Now(),
        }
        if err := vy.GorevKaydet(context.Background(), gorev); err != nil {
            b.Fatalf("failed to save task: %v", err)
        }
    }
}
```

### 📊 Load Testing

#### Database Under Concurrent Load

`internal/gorev/veri_yonetici_test.go` holds the load tests. They open a temporary file database with
`openFileVeriYonetici(t)`, since `:memory:` gives every pooled connection a database of its own, and skip in
`-short` mode. `TestVeriYonetici_HighConcurrencyAccess` and `TestVeriYonetici_ConnectionPoolStress` also read the
database back at the end to check it is not corrupted.

- `TestVeriYonetici_HighConcurrencyAccess` runs 100 goroutines, half writing a task and half listing the tasks;
  at least 50% have to succeed
- `TestVeriYonetici_MixedOperationsConcurrency` mixes creates, reads and updates
- `TestVeriYonetici_ConnectionPoolStress` runs 20 create-and-read goroutines; at least 30% have to succeed
- `TestVeriYonetici_LongRunningConcurrency` runs 5 workers for 5 seconds and accepts at most 1% errors
  (at least 5)

```go
func TestVeriYonetici_HighConcurrencyAccess(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping high concurrency test in short mode")
    }

    vy := openFileVeriYonetici(t)

    // 100 goroutines: even IDs write a task, odd IDs list the tasks
    concurrentOps := 100
    done := make(chan error, concurrentOps)
    for i := 0; i < concurrentOps; i++ {
        go func(id int) {
            if id%2 == 0 {
                gorev := &Gorev{
                    ID:        fmt.Sprintf("high-concurrent-%d", id),
                    Title:     fmt.Sprintf("High Concurrent Task %d", id),
                    Status:    "beklemede",
                    Priority:  "orta",
                    CreatedAt: time.Now(),
                    UpdatedAt: time.Now(),
                }
                done <- vy.GorevKaydet(context.Background(), gorev)
            } else {
                _, err := vy.GorevleriGetir(context.Background(), "", "", "")
                done <- err
            }
        }(i)
    }

    var errors int
    for i := 0; i < concurrentOps; i++ {
        if err := <-done; err != nil {
            errors++
        }
    }
    if errors > concurrentOps/2 {
        t.Errorf("Too many high concurrency failures: %d/%d", errors, concurrentOps)
    }
}
```

---

## 📖 Best Practices

### ✅ Test Writing Guidelines

#### 1. **Descriptive Test Names**

Test names say what is exercised, as `TestNLPProcessor_ProcessQuery`, `TestAIContextYonetici_GetContext_ErrorHandling`
and `TestBatchProcessor_BulkTagOperation` do. Names such as `TestNLP` or `TestValidation` say nothing about the
case that failed.

#### 2. **Comprehensive Error Testing**

```go
func TestAIContextYonetici_GetContext_ErrorHandling(t *testing.T) {
    vy := NewMockVeriYonetici()
    acy := YeniAIContextYonetici(vy)

    vy.shouldReturnError = true
    vy.errorToReturn = errors.New("database connection failed")

    _, err := acy.GetContext(context.Background())
    if err == nil {
        t.Error("Expected error but got none")
    }
    if err.Error() != "database connection failed" {
        t.Errorf("Expected 'database connection failed', got %s", err.Error())
    }
}
```

Table-driven sub-tests cover success and failure cases together, as `TestBatchProcessor_BulkTagOperation` and
`TestBulkStatusTransition_Basic` do with their tables of expected results.

#### 3. **Resource Management in Tests**

```go
func TestSetupTestEnvironmentBasic(t *testing.T) {
    isYonetici, cleanup := testinghelpers.SetupTestEnvironmentBasic(t)
    defer cleanup()

    if isYonetici == nil {
        t.Fatal("Expected IsYonetici to be initialized")
    }
}
```

The cleanup returned by the helpers closes the database and fails the test when `Kapat` fails.

#### 4. **Mock and Stub Usage**

```go
func TestNewBatchProcessor(t *testing.T) {
    vy := NewMockVeriYonetici()
    bp := NewBatchProcessor(vy)

    if bp == nil {
        t.Fatal("NewBatchProcessor returned nil")
    }
    if bp.veriYonetici == nil {
        t.Error("veriYonetici not properly set")
    }
}
```

Server tests stub the data manager with `NewMockVeriYonetici` (`internal/gorev/is_yonetici_test.go`) and stand in for
the daemon with `httptest.Server` through `testinghelpers.DaemonStandingIn`, `DaemonStandingInAs` and
`DaemonStandingInWith`. Extension unit tests build the real `ApiClient` over an axios mock adapter with
`TestHelper.createMockAPIClient()`.

### 🔧 Test Organization

#### 1. **Test File Structure**

```text
internal/gorev/
├── nlp_processor.go
├── nlp_processor_test.go          # Unit tests and benchmarks of the NLP processor
├── veri_yonetici_test.go          # Data layer tests, concurrency tests and benchmarks
└── ai_context_yonetici_test.go    # AI context tests
```

A benchmark sits in a `_test.go` file of its package, next to the tests of what it measures;
`internal/mcp/benchmark_test.go` holds benchmarks and no test.
Integration tests live in `gorev-mcpserver/test/`.

#### 2. **Test Helper Functions**

```go
// internal/testing/helpers.go
func SetupTestDatabase(t testing.TB, config *TestDatabaseConfig) (*gorev.VeriYonetici, func())
func SetupTestEnvironmentBasic(t testing.TB) (*gorev.IsYonetici, func())
func SetupTestEnvironmentWithConfig(t testing.TB, config *TestDatabaseConfig) (*gorev.IsYonetici, func())

// internal/testing/helpers.go: the defaults are a :memory: database, the migrations under
// internal/veri/migrations, the default templates and i18n initialized
config := DefaultTestDatabaseConfig()

// internal/testing/tasks.go
func StoreTask(ctx context.Context, iy *gorev.IsYonetici, baslik, aciklama, oncelik, projeID,
    sonTarihStr string, etiketIsimleri []string) (*gorev.Gorev, error)
```

`:memory:` gives every pooled connection a database of its own: a test that works from several goroutines uses
`UseTempFile` or `CustomPath`. `UseTempHome`, `Chdir`, `FreePort`, `HoldsTable` and `InTheLanguages` cover the
other needs of the tests.

### 📊 Test Data Management

#### 1. **Fixtures and Test Data**

```go
// internal/testing/fixtures/sample_data.go
type SampleTask struct {
    TemplateAlias string            // bug, feature, debt, research, bug2, spike, performance, security, refactor
    ProjectIndex  int               // Index into SampleProjects
    Values        map[string]string // Template field values
    Status        string            // beklemede, devam_ediyor, tamamlandi, iptal
    Priority      string            // dusuk, orta, yuksek
    DueDaysOffset int               // Days from now (negative = overdue)
    Tags          []string          // Tag names
    IsParent      bool              // If true, this task will have subtasks
}
```

The package defines `SampleProject`, `SampleTask`, `SampleSubtask`, `SampleDependency` and `SampleTag`, with the
lists `SampleProjects`, `SampleTasks`, `SampleSubtasks`, `SampleDependencies` and `SampleTags` for the full set,
and `MinimalSampleProjects` and `MinimalSampleTasks` for the minimal set that `SeederConfig.Minimal` selects.

#### 2. **Database Seeding**

```go
// SetupTestEnvironmentWithConfig seeds the database when SeedTestData is true
config := &testinghelpers.TestDatabaseConfig{
    UseMemoryDB:     true,
    MigrationsPath:  constants.TestMigrationsPathMCP,
    CreateTemplates: true,
    InitializeI18n:  true,
    SeedTestData:    true,
    SeederConfig:    testinghelpers.DefaultSeederConfig(),
}
isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
defer cleanup()
```

`SeedTestData` runs `NewTestDataSeeder(isYonetici, config.SeederConfig)` and `SeedAll()`, which writes the
projects, tasks, subtasks and dependencies (with the tags of the sample tasks), then sets the first project
active. `SeederConfig` selects the language, the subtask and dependency sets and the minimal set. The command line
exposes the same data: `./gorev seed-test-data`, with the flags `--lang`, `--minimal` and `--force`
(`cmd/gorev/seed.go`).

---

## 🔍 Troubleshooting

### 🚨 Common Testing Issues

#### 1. **Test Isolation Problems**

**Problem**: Tests interfere with each other

**Symptoms**:

```text
Test A passes when run alone
Test A fails when run with Test B
Random test failures in CI/CD
```

**Solutions**:

```go
// ✅ SOLUTION: Proper test isolation
func TestTaskOperations(t *testing.T) {
    // Each subtest gets its own database
    t.Run("create task", func(t *testing.T) {
        isYonetici, cleanup := testinghelpers.SetupTestEnvironmentBasic(t)
        defer cleanup()

        task, err := testinghelpers.StoreTask(context.Background(), isYonetici,
            "Başlık", "", "orta", "", "", nil)
        require.NoError(t, err)
        assert.NotEmpty(t, task.ID)
    })

    t.Run("update task", func(t *testing.T) {
        isYonetici, cleanup := testinghelpers.SetupTestEnvironmentBasic(t)
        defer cleanup()

        task, err := testinghelpers.StoreTask(context.Background(), isYonetici,
            "Başlık", "", "orta", "", "", nil)
        require.NoError(t, err)
        require.NoError(t, isYonetici.GorevDurumGuncelle(context.Background(), task.ID,
            constants.TaskStatusInProgress))
    })
}
```

#### 2. **Race Condition in Tests**

**Problem**: Tests fail intermittently due to race conditions

**Symptoms**:

```text
go test -race -count=10 ./...
WARNING: DATA RACE
Read at 0x... by goroutine 2:
Write at 0x... by goroutine 1:
```

**Solutions**:

```go
func TestNLPProcessor_ConcurrentAccess(t *testing.T) {
    nlp := NewNLPProcessor()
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

    for i := 0; i < len(queries); i++ {
        if err := <-results; err != nil {
            t.Errorf("Concurrent query failed: %v", err)
        }
    }
}
```

#### 3. **Resource Leak in Tests**

**Problem**: Tests cause resource leaks affecting subsequent tests

**Symptoms**:

```text
Too many open files
Database connection pool exhausted
Memory usage continuously increasing
```

**Solutions**:

```go
// ✅ SOLUTION: The cleanup closes the database; t.TempDir removes the file
func TestWithResourceCleanup(t *testing.T) {
    vy, cleanup := testinghelpers.SetupTestDatabase(t, &testinghelpers.TestDatabaseConfig{
        UseTempFile:    true,
        MigrationsPath: constants.TestMigrationsPathMCP,
    })
    defer cleanup() // Kapat fails the test when the database cannot be closed

    _, err := vy.GorevleriGetir(context.Background(), "", "", "")
    require.NoError(t, err)
}
```

#### 4. **Flaky Test Debugging**

**Problem**: Tests pass/fail inconsistently

**Diagnosis Commands**:

```bash
# Run tests multiple times to identify flaky tests
go test -count=100 -failfast ./internal/gorev/

# Run with race detection
go test -race -count=10 ./...

# Run with verbose output
go test -v -count=5 ./... 

# Run specific test multiple times
go test -run TestNLPProcessor_ProcessQuery -count=20
```

**Common Fixes**:

Goroutine tests bound their work with `ConcurrencyTestConfig.Timeout` (`internal/mcp/concurrency_test.go`), and
load tests skip under `-short` (`internal/gorev/veri_yonetici_test.go`). A test that checks an order uses that
order on the same database:

```go
func TestOrderedOperations(t *testing.T) {
    isYonetici, cleanup := testinghelpers.SetupTestEnvironmentBasic(t)
    defer cleanup()

    ctx := context.Background()
    task1, err := testinghelpers.StoreTask(ctx, isYonetici, "Task 1", "", "orta", "", "", nil)
    require.NoError(t, err)
    task2, err := testinghelpers.StoreTask(ctx, isYonetici, "Task 2", "", "orta", "", "", nil)
    require.NoError(t, err)

    tasks, err := isYonetici.GorevListele(ctx, map[string]interface{}{})
    require.NoError(t, err)
    assert.Equal(t, task1.ID, testinghelpers.TaskIn(t, tasks, "Task 1").ID)
    assert.Equal(t, task2.ID, testinghelpers.TaskIn(t, tasks, "Task 2").ID)
}
```

### 📊 Test Performance Issues

#### Slow Test Identification

```bash
# Each test reports its elapsed time with -v
go test -v ./...

# Profile test execution
go test -cpuprofile cpu.prof -memprofile mem.prof ./...

# Analyze profiles
go tool pprof cpu.prof
go tool pprof mem.prof
```

#### Test Optimization

Tests that share one database do not call `t.Parallel`: `:memory:` gives every pooled connection its own
database, so concurrency tests open a temporary file with `openFileVeriYonetici(t)` instead. A suite with an
expensive setup calls it once and runs its sub-tests under it:

```go
func TestSuiteWithSharedSetup(t *testing.T) {
    config := testinghelpers.DefaultTestDatabaseConfig()
    isYonetici, cleanup := testinghelpers.SetupTestEnvironmentWithConfig(t, config)
    defer cleanup()

    t.Run("create task", func(t *testing.T) {
        _, err := testinghelpers.StoreTask(context.Background(), isYonetici,
            "Task", "", "orta", "", "", nil)
        require.NoError(t, err)
    })

    t.Run("list tasks", func(t *testing.T) {
        tasks, err := isYonetici.GorevListele(context.Background(), map[string]interface{}{})
        require.NoError(t, err)
        assert.Len(t, tasks, 1)
    })
}
```

---

## 🎯 Conclusion

Gorev v0.14.0's testing strategy represents a **comprehensive approach to software quality assurance**, with significant
emphasis on **Rule 15 compliance**, **DRY principles**, and **production readiness**. The 8 test suites added in
v0.14.0, together with the shared helpers and the CI workflows, provide:

### 🏆 Key Achievements

1. **70.7% Server Statement Coverage** - measured with `make test-coverage`; the goal is 80%+ (`CLAUDE.md`);
   the extension has no coverage report
2. **Race Detector in CI** - the server suite runs with `go test -race -p 1 -timeout 60m ./...`, one package at a
   time
3. **Resource Cleanup** - the test database helpers close what they open and `t.TempDir` removes the files
4. **Performance Validation** - benchmarks and load tests exercise the data layer and the MCP tools
5. **Error Boundary Testing** - caller mistakes are checked as `InvalidInputError` with their message
6. **CI/CD Integration** - the Go, extension and documentation workflows validate every pull request

### 🚀 Future Enhancements

1. **Mutation Testing** - Enhanced test quality validation
2. **Property-Based Testing** - Automated test case generation
3. **Contract Testing** - API contract validation
4. **Visual Testing** - UI component validation for VS Code extension
5. **A/B Testing Framework** - Feature testing infrastructure

### 📚 Additional Resources

- **[Testing Guide](testing-guide.md)**: Extension, server, CI and performance testing procedures
- **[Development Guide](contributing.md)**: The contributor guide, including its Writing Tests section
- **[Concurrency Guide](concurrency-guide.md)**: Concurrent programming patterns and testing
- **[Security Testing](../security/thread-safety.md)**: Security validation testing

---

<div align="center">

**[⬆ Back to Top](#-gorev-testing-strategy---comprehensive-test-infrastructure)**

Made with ❤️ by the Gorev Team | Enhanced by Claude (Anthropic)

</div>
