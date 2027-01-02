# Testing Guide

This guide covers testing procedures for both the Gorev VS Code extension and MCP server.

## VS Code Extension Testing

### Unit Tests

`gorev-vscode/test/unit/` holds one `*.test.js` per extension module. The tests load the
compiled extension from `dist/` inside a headless VS Code, drive it through the real `vscode`
API and check the REST calls it makes with an axios mock. `test/utils/testHelper.js` builds
the client with that mock, the stubs and the fixtures; `test/utils/fakeWebviewPanel.js` is a
webview panel that records what the extension posts to it. The layout, the rules for a new
test and the way around the usual problems are in `gorev-vscode/test/README.md`.

#### Running Unit Tests

```bash
cd gorev-vscode
npm test               # compiles, lints and runs every unit test
xvfb-run -a npm test   # on a machine without a display
```

A module that cannot be loaded fails its test: no test falls back to a mock of it.

### End-to-End Tests

The `test:workflow` and `test:e2e` Playwright suites in
`gorev-vscode/test/integration/playwright/` run against the real server: `gorev serve` serves the
REST API and the embedded Web UI on `http://localhost:5082`. They are not part of `npm test`.

#### Running E2E Tests

```bash
cd gorev-mcpserver && make build
./gorev serve            # in one terminal; the suites need it on http://localhost:5082

cd ../gorev-vscode       # in another terminal
npm run test:e2e         # the API and the Web UI
npm run test:e2e:api     # the API
npm run test:e2e:ui      # the Web UI
npm run test:workflow    # the task workflow
```

The suites that need the mock server are described in the
[Playwright README](../../gorev-vscode/test/integration/playwright/README.md).

### Manual Testing

#### Advanced Filtering Toolbar Test

1. **Launch Extension:**

   ```bash
   cd gorev-vscode
   code .
   # Press F5 to launch Extension Development Host
   ```

2. **Status Bar Controls:**
   Check for new buttons in the status bar:
   - Search
   - Filter
   - Profiles
   - All Projects

3. **Search Test:**
   - Click the "Search" button
   - Search for terms like "bug", "frontend", or "urgent"
   - Verify tasks are filtered correctly

4. **Advanced Filter Menu:**
   - Click the "Filter" button
   - Multi-select quick pick should open
   - Test these filters:
     - **Status**: Pending, In Progress, Completed
     - **Priority**: High, Medium, Low
     - **Special Filters**: Overdue, Due Today, Due This Week
     - **Project**: Dynamic project list

5. **Filter Profiles:**
   - Select multiple filters
   - Click the Save Filter button (the save icon in the quick pick title bar)
   - Name the profile (e.g., "Urgent Tasks")
   - Load saved profile from the "Profiles" button

6. **Command Palette Tests (Ctrl+Shift+P):**
   - `Gorev: Search Tasks`
   - `Gorev: Show Filter Menu`
   - `Gorev Filter: Show Overdue Tasks`
   - `Gorev Filter: Show High Priority Tasks`
   - `Gorev Filter: Filter by Tag`

7. **Active Filter Indicator:**
   - When filters are applied, status bar shows "N filter(s) active"
   - Click to clear all filters

### Test Coverage

The extension has no coverage report: its tests run inside the VS Code extension host,
where no coverage collector is attached. The coverage of the server is reported by
`make test-coverage` (see "MCP Server Testing").

## MCP Server Testing

### Unit Tests

Located in `gorev-mcpserver/internal/gorev/`:

- `veri_yonetici_test.go` - Data layer tests
- `is_yonetici_test.go` - Business logic tests
- `ai_context_yonetici_test.go` - AI context thread-safety tests
- `export_import_test.go` - Data export/import functionality tests

Located in `gorev-mcpserver/internal/mcp/`:

- `handlers_test.go` - MCP protocol handler tests
- `server_test.go` - MCP server initialization tests
- `test_helpers_test.go` - DRY test infrastructure
- `table_driven_test.go` - Table-driven test patterns
- `concurrency_test.go` - DRY concurrency testing
- `benchmark_test.go` - Standardized benchmark suite
- `dry_validation_test.go` - Focused validation tests

### DRY Test Patterns

The testing infrastructure implements comprehensive DRY patterns to eliminate duplicate test code:

#### Table-Driven Test Structure

```go
// internal/mcp/test_helpers_test.go
type TestCase struct {
    Name           string
    Input          interface{}
    Expected       interface{}
    ExpectedError  error
    ShouldFail     bool
    Setup          func() interface{}
    Cleanup        func()
    PreConditions  func() error
    PostConditions func(result interface{}) error
}
```

#### Benchmark Configuration

```go
// internal/mcp/benchmark_test.go
type BenchmarkConfig struct {
    Name                   string
    Setup                  func() interface{}
    Cleanup                func()
    Operation              func(interface{}) error
    Goroutines             int
    OperationsPerGoroutine int
    Timeout                time.Duration
}
```

#### Concurrency Test Patterns

```go
// internal/mcp/concurrency_test.go
type ConcurrencyTestConfig struct {
    Name                   string
    Setup                  func() interface{}
    Cleanup                func()
    Operation              func(interface{}) error
    Goroutines             int
    OperationsPerGoroutine int
    Timeout                time.Duration
    ExpectRaceCondition    bool
    AllowedFailures        int
}
```

#### Running Tests

```bash
cd gorev-mcpserver
# All tests with coverage
make test

# Specific package
go test ./internal/gorev/...
go test ./internal/mcp/...

# With race detection (60 minutes, as in CI: the detector needs them)
go test -race -p 1 -timeout 60m ./...

# Generate coverage report
make test-coverage
# Current coverage: 76.7% of the statements of the module (2026-12-20)
```

### Integration Tests

Located in `gorev-mcpserver/test/`:

- `integration_test.go` - MCP handler tests

#### Running Integration Tests

```bash
cd gorev-mcpserver
go test ./test/...
```

### Manual MCP Testing

Test MCP tools directly:

```bash
# Start server in debug mode
./gorev serve --debug

# In another terminal, test with MCP protocol
echo '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"gorev_listele","arguments":{}},"id":1}' | ./gorev serve
```

## DRY Testing Patterns (v0.11.1+)

### Constants Usage in Tests

All test files must use centralized constants from `internal/constants/test_constants.go`:

#### Template Constants

```go
// ✅ Correct - Use the constants of the parameter names, and a built-in alias
result, _ := handlers.TemplatedenGorevOlustur(map[string]interface{}{
    constants.ParamTemplateID: "feature",
    constants.ParamValues: map[string]interface{}{
        constants.ParamTitle: constants.TestTaskTitleEN,
        "description":        "A task a test creates",
        "purpose":            "Show a task created from a template",
        "users":              "The tests",
        "criteria":           "The task is created",
        "priority":           constants.PriorityMedium,
    },
})

// ❌ Wrong - Hardcoded parameter names
result, _ := handlers.TemplatedenGorevOlustur(map[string]interface{}{
    "template_id": "feature",
    "values": map[string]interface{}{
        "title":       "Test Task",
        "description": "A task a test creates",
        "purpose":     "Show a task created from a template",
        "users":       "The tests",
        "criteria":    "The task is created",
        "priority":    "orta",
    },
})
```

A template is named by its alias; the built-in aliases are listed under `templateden_gorev_olustur` in
[MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md#7-templateden_gorev_olustur). `test_constants.go` holds no
constant for one. `constants.TestTemplateSomeID` names a template which does not exist, for the tests of the answer
to a template that is not found. Every required field of the template takes a value, `priority` among them.

#### Test Iteration Constants

```go
// ✅ Correct - Use constants for pagination and loops
for i := 0; i < constants.TestIterationSmall; i++ {
    // test logic
}

params := map[string]interface{}{
    "limit": float64(constants.TestPaginationLimit),
}

// ❌ Wrong - Magic numbers
for i := 0; i < 10; i++ {
    // test logic
}

params := map[string]interface{}{
    "limit": float64(10),
}
```

#### Concurrency Test Constants

```go
// ✅ Correct - Use predefined concurrency levels
config := ConcurrencyTestConfig{
    Goroutines:             constants.TestConcurrencyLarge, // 50
    OperationsPerGoroutine: constants.TestIterationMedium,  // 50
    Timeout:                constants.TestTimeoutLargeSeconds * time.Second,
}

// ❌ Wrong - Hardcoded concurrency values
config := ConcurrencyTestConfig{
    Goroutines:             50,
    OperationsPerGoroutine: 50,
    Timeout:                30 * time.Second,
}
```

### DRY Test Infrastructure

The testing infrastructure includes comprehensive reusable patterns:

#### Test Helper Functions

```go
// Use centralized test environment setup
env := SetupTestEnvironment(t)
defer env.Cleanup()

// Use helper functions for common operations
projectID := CreateTestProject(t, env, constants.TestProjectNameEN, constants.TestProjectDescriptionEN)
taskID := CreateTestTask(t, env, "feature", taskValues) // taskValues holds a value for every required field
```

#### Table-Driven Test Patterns

```go
// Use standardized TestCase struct
testCases := []TestCase{
    {
        Name:       "ValidInput",
        Input:      constants.TestIDBasic,
        Expected:   expectedResult,
        ShouldFail: false,
    },
}

runTableDrivenTest(t, "ValidationTest", testCases, testFunc)
```

### Rule 15 Compliance in Tests

All test code must follow Rule 15 principles:

- ✅ **Use constants** for all repeated values
- ✅ **No hardcoded strings** in test parameters
- ✅ **No magic numbers** in test configurations
- ✅ **DRY helper functions** for common test operations
- ❌ **No copy-paste** test patterns
- ❌ **No temporary** test values

## Test Data Management

### Creating Test Data

VS Code Extension:

```javascript
// Use test data seeder
vscode.commands.executeCommand('gorev.debug.seedTestData');
```

MCP Server:

```bash
# Fill the workspace database with sample data (its flags are listed by --help)
./gorev seed-test-data
```

### Cleaning Test Data

```bash
# Remove database
rm -f .gorev/gorev.db

# Or clean specific tables
sqlite3 .gorev/gorev.db "DELETE FROM gorevler; DELETE FROM projeler;"
```

## Continuous Integration

### GitHub Actions Workflow

The workflows are in `.github/workflows/`: `go-test.yml` ("Go Test and Lint") runs the tests of
`gorev-mcpserver` with the race detector, `vscode-extension.yml` ("VS Code Extension") runs
`xvfb-run -a npm test` in `gorev-vscode`. The three workflows which run on every pull request, and
what each of them checks, are listed in
[CONTRIBUTING.md](../../CONTRIBUTING.md#before-a-commit-and-a-pull-request).

## Race Condition Testing (v0.11.1+)

### Go Race Detector

The Go race detector is essential for detecting race conditions in concurrent code. All tests must pass with the race
detector enabled.

#### Running Tests with Race Detector

```bash
# Run all tests with race detector
cd gorev-mcpserver
go test -race ./...

# Run specific concurrent tests
go test -race -v -run TestAIContextRaceCondition ./internal/gorev/

# Build and run server with race detector
go build -race ./cmd/gorev
./gorev serve --debug
```

#### Continuous Integration

The CI pipeline includes race detection: the workflow `go-test.yml` runs this in `gorev-mcpserver`:

```bash
go test -race -p 1 -coverprofile=coverage.txt -covermode=atomic -timeout 60m ./...
```

### Concurrent Testing Patterns

The patterns are in the [Concurrency Guide](concurrency-guide.md): a `sync.WaitGroup` waits for every goroutine,
the errors are collected from a channel closed after the wait, and the test runs under `-race`. The test of the AI
context manager is `TestAIContextRaceCondition` (`internal/gorev/ai_context_yonetici_test.go`).

### Load Testing for Concurrency

#### MCP Tool Concurrent Access

```bash
#!/bin/bash
# test_concurrent_mcp.sh

echo "Testing concurrent MCP tool access..."

call_mcp_tool() {
    local task_id="$1"
    ./gorev mcp call gorev_context action=set_active task_id="$task_id" 2>&1
}

# Launch concurrent MCP calls, one per task ID the script is given
for task_id in "$@"; do
    call_mcp_tool "$task_id" &
done

wait
echo "Concurrent MCP test completed"
```

### Benchmarking Concurrent Performance

#### Concurrent Benchmark Pattern

```go
func BenchmarkConcurrentAccess(b *testing.B) {
    component := setupBenchmarkComponent()
    
    b.ResetTimer()
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            // Mix of operations to benchmark
            switch rand.Intn(3) {
            case 0:
                component.WriteOperation()
            case 1:
                component.ReadOperation()
            case 2:
                component.QueryOperation()
            }
        }
    })
}
```

### Thread-Safety Verification Checklist

When testing concurrent components:

- [ ] **Race Detector**: All tests pass with `go test -race`
- [ ] **Stress Testing**: 50+ goroutines performing mixed operations
- [ ] **Error Collection**: Proper error handling from concurrent operations
- [ ] **Final State Verification**: Consistent state after concurrent access
- [ ] **Performance**: No significant degradation under concurrency
- [ ] **Deadlock Detection**: Tests complete without hanging

## Best Practices

1. **Test Isolation**
   - Each test should be independent
   - Use setup/teardown properly
   - Don't rely on test execution order

2. **Mock External Dependencies**
   - Stub the parts of the VS Code API a test touches (`helper.setupCommonStubs()`) in the real
     extension host
   - Mock MCP server responses
   - Use test doubles for database

3. **Test Naming**
   - Use descriptive test names
   - Follow the naming of the suite: `TestSubject_Behaviour` in Go, descriptive `suite`/`it` names in gorev-vscode

4. **Test Coverage**
   - Aim for >80% coverage
   - Focus on critical paths

5. **Concurrent Testing (v0.11.1+)**
   - Always test concurrent components with race detector
   - Use high goroutine counts (50+) for stress testing
   - Verify final state consistency after concurrent operations
   - Include concurrent scenarios in integration tests
   - Don't just chase numbers

6. **Performance Testing**
   - Test with large datasets (1000+ tasks)
   - Monitor memory usage
   - Check response times

## Troubleshooting

### Common Issues

1. **"Extension not found" in tests**

   ```bash
   npm run compile
   ```

2. **"Server not found" in E2E tests**

   ```bash
   cd ../gorev-mcpserver && make build
   ```

3. **Timeout errors**

   ```javascript
   this.timeout(10000); // Increase timeout
   ```

4. **Flaky tests**
   - Add proper waits
   - Check for race conditions
   - Use stable selectors

### Debug Tips

1. **VS Code Extension**
   - Set breakpoints in test files
   - Use `console.log` for debugging
   - Check test output panel

2. **MCP Server**
   - Use `t.Logf()` for debug output
   - Run with `-v` flag: `go test -v`
   - Use debugger: `dlv test`

## Testing Refactored Code (v0.11.1+)

### Architecture Verification Testing

After the major refactoring in v0.11.1, ensure that architectural improvements maintain functionality:

#### 1. Tool Registration Testing

Verify that the new `ToolRegistry` pattern correctly registers all 27 MCP tools:

```bash
# Test tool registration (mcp list prints each tool with its description and parameters)
./gorev mcp list | grep -c '^[a-z_][a-z_0-9]*$'  # Should show 27 tools

# Test specific tool categories
./gorev mcp list | grep -E "(gorev_|proje_|template_|aktif_|ozet_)"
```

#### 2. Helper Class Unit Testing

Test the extracted helper classes individually:

```go
func TestParameterValidator(t *testing.T) {
    validator := NewParameterValidator()

    // Test required string validation
    result, toolResult := validator.ValidateRequiredString(params, "test_param")
    assert.Nil(t, toolResult)
    assert.Equal(t, "expected_value", result)
}

func TestTaskFormatter(t *testing.T) {
    formatter := NewTaskFormatter()

    // Test status emoji formatting
    emoji := formatter.GetStatusEmoji("tamamlandi")
    assert.Equal(t, "✅", emoji)
}
```

#### 3. Integration Testing Pattern

Verify that refactored components work together correctly:

```bash
# Test complete workflow after refactoring
make test  # Run all tests
go test -v ./internal/mcp/  # Specific MCP package tests
```

#### 4. Regression Testing Checklist

After any refactoring, verify:

- [ ] **All MCP tools register correctly** (`./gorev mcp list`)
- [ ] **Build succeeds without errors** (`make build`)
- [ ] **All tests pass** (`make test`)
- [ ] **No performance degradation** (benchmark if needed)
- [ ] **API compatibility maintained** (existing clients work)

#### 5. Code Quality Verification

```bash
# Verify code formatting
make fmt

# Run static analysis
go vet ./...

# Check for code smells (manual review)
wc -l internal/mcp/*.go  # Verify reasonable file sizes
```

### Refactoring Testing Best Practices

1. **Test Before Refactoring**: Ensure comprehensive test coverage exists
2. **Incremental Testing**: Test after each refactoring step
3. **Functional Verification**: Verify behavior unchanged after refactoring
4. **Performance Testing**: Ensure refactoring doesn't degrade performance
5. **Integration Testing**: Test interactions between refactored components

### Testing the Tool Registry Pattern

The new tool registry pattern should be tested to ensure:

- All tool categories are registered
- Tools have correct schemas and handlers
- Registration order doesn't affect functionality
- Error handling works properly

```go
func TestToolRegistryCategories(t *testing.T) {
    env := SetupTestEnvironment(t)
    t.Cleanup(func() { _ = env.DataManager.Kapat() })

    s := server.NewMCPServer("test", "1.0.0")
    registry := NewToolRegistry(env.Handlers)
    registry.RegisterAllTools(s)

    // Verify all categories registered
    tools := registeredTools(t, s)
    assert.Len(t, tools, 27)  // Expected tool count
}
```

## Additional Resources

- [VS Code Testing Guide](https://code.visualstudio.com/api/working-with-extensions/testing-extension)
- [Go Testing Guide](https://go.dev/doc/tutorial/add-a-test)
- [Mocha Documentation](https://mochajs.org/)
- [Sinon.js Documentation](https://sinonjs.org/)
- [Architecture v2](../architecture/architecture-v2.md) - a design, not a description of the binary
- [Concurrency Guide](concurrency-guide.md) - Thread-safety testing patterns
