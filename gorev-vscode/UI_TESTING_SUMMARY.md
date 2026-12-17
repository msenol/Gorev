# UI Testing Implementation Summary

## Overview

This document summarizes the UI testing suite of the Gorev VS Code extension: the Playwright suites under
`test/integration/playwright/` that drive the Web UI and the extension against a mock API server. It was written when
those suites were added, in answer to the feedback that the tests "only check loading, not UI functionality".

The unit tests of the extension are a separate suite and are described in [test/README.md](test/README.md): every file
under `test/unit/` loads the compiled extension from `dist/` inside a headless VS Code and drives it through the real
`vscode` API and the REST calls it makes. Counts are deliberately not repeated here; `npm test` and `npx playwright
test --list` report them.

## Problem Statement

When the UI suites were added, nothing tested the user-facing functionality of the extension:

- The unit tests loaded a `out/` directory that did not exist, so they passed without testing anything. They were made
  real later (see [test/README.md](test/README.md)).
- The Web UI had no tests at all: no tree view interactions, no task creation or editing, no status changes, no
  search and filtering.

## Solution Implemented

### 1. Playwright-Based Test Framework

**Package**: `@playwright/test`

**Key Benefits**:

- Real browser automation (Chromium, Firefox, WebKit)
- Headless and headed modes
- Screenshot and video on failure
- Automatic waiting for elements
- Network request interception

**Configuration**: `playwright.config.ts`, with parallel execution, automatic retries on CI, HTML, JSON and JUnit
reporters, screenshots and videos on failure.

### 2. Mock API Server

**File**: `test/integration/playwright/mock-server.ts`

**Purpose**: Lightweight Express.js server that simulates the Gorev API

**Features**:

- Port 5083 (configurable)
- The major API endpoints (tasks, projects, templates, subtasks)
- In-memory data store with test fixtures
- CORS enabled for the VS Code extension
- Pre-populated with realistic test data (a project, tasks in every status, a subtask, two templates, an isolated
  workspace)

### 3. Test Suites

#### API Integration Tests

**File**: `api-integration.spec.ts`

**Coverage**: health check, task CRUD, subtask, project and template operations, summary statistics, pagination, error
handling, CORS headers, concurrent requests and data consistency.

#### Task Workflow Tests

**File**: `task-workflow.spec.ts`

**Coverage**: loading tasks into the tree view, filtering by project, creating a task from a template, editing through
the context menu, status updates, subtask hierarchy, deletion, search, refresh, priority display and statistics.

#### VS Code Extension Integration Tests

**File**: `vscode-extension.spec.ts`

**Coverage**: the connection to the API server, status transitions, creation from templates, deletion, project
management, template loading, subtask hierarchy, summary statistics, pagination, the Turkish and English field names,
workspace isolation, CORS preflight, error responses and concurrent requests.

### 4. NPM Scripts

Defined in `package.json`:

```json
{
  "scripts": {
    "test:ui": "playwright test",
    "test:ui:headed": "playwright test --headed",
    "test:ui:debug": "playwright test --debug",
    "test:api": "playwright test api-integration.spec.ts",
    "test:workflow": "playwright test task-workflow.spec.ts"
  }
}
```

### 5. Documentation

**File**: `test/integration/playwright/README.md`: usage guide, test categories, running instructions, how to write a
test, debugging tips, CI integration examples and troubleshooting.

## What the Suites Cover

| Suite | What it drives | How to run it |
|----------|-----------|----------|
| Unit tests | The compiled extension in a headless VS Code, through the `vscode` API and its REST calls | `npm test` |
| API integration | The endpoints of the mock server | `npm run test:api` |
| Task workflows | User workflows in the Web UI | `npm run test:workflow` |
| Extension integration | The extension against the mock server | `npx playwright test vscode-extension.spec.ts` |

The task workflow suite runs against the real server (`gorev serve` serves the REST API and the embedded Web UI);
the API integration and extension integration suites need only the mock server.

## Running the Tests

### Prerequisites

```bash
cd gorev-vscode
npm install
npx playwright install chromium
```

### Run All Tests

```bash
# Run all Playwright tests
npm run test:ui

# Run with browser visible (for debugging)
npm run test:ui:headed

# Debug mode with Playwright Inspector
npm run test:ui:debug
```

### Run Specific Test Suites

```bash
# API integration tests only
npm run test:api

# UI workflow tests only
npm run test:workflow

# Individual test file
npx playwright test api-integration.spec.ts
```

### View Results

```bash
# Open HTML report
open playwright-report/index.html

# View the JUnit results
cat test-results/results.xml
```

## Key Features

### 1. Real Browser Automation

Tests run in actual browsers (Chromium, Firefox, WebKit), not simulated environments.

### 2. Network Interception

Mock API responses for offline testing and deterministic results.

### 3. Screenshot and Video on Failure

Automatic visual documentation when tests fail.

### 4. Parallel Execution

Tests run in parallel for faster execution.

### 5. CI/CD Integration

JUnit XML output for CI systems, automatic retries on failure, artifact upload for screenshots and videos.

### 6. Debug Support

Headed mode for visual debugging, Playwright Inspector integration, network request logging and console output
capture.

## Architecture

```text
gorev-vscode/
├── test/
│   ├── unit/                               # Unit tests of the extension (npm test)
│   ├── utils/                              # TestHelper and the fake webview panel
│   └── integration/
│       └── playwright/
│           ├── README.md                   # Documentation
│           ├── playwright.config.ts        # Configuration
│           ├── mock-server.ts              # Mock API server
│           ├── api-integration.spec.ts     # API tests
│           ├── task-workflow.spec.ts       # Workflow tests
│           └── vscode-extension.spec.ts    # Extension tests
├── package.json                            # Playwright scripts
└── playwright.config.ts                    # Playwright config
```

## Best Practices Implemented

### 1. Test Isolation

Each test is independent, with fresh data in `beforeEach` and a clean teardown in `afterEach`.

### 2. Realistic Test Data

Pre-populated mock data, representative task hierarchies and realistic user scenarios.

### 3. Proper Waiting

Playwright's auto-waiting, explicit waits for specific elements and timeout handling.

### 4. Error Handling

Success and failure scenarios, proper HTTP status code validation and error message verification.

### 5. Network Testing

Actual HTTP requests, response structure validation, CORS headers and pagination.

## CI/CD Integration Example

```yaml
name: UI Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-node@v3
        with:
          node-version: '18'

      - name: Install dependencies
        run: npm install

      - name: Install Playwright
        run: npx playwright install chromium

      - name: Run tests
        run: npm run test:ui

      - name: Upload test results
        uses: actions/upload-artifact@v3
        if: failure()
        with:
          name: playwright-report
          path: playwright-report/
```

## Test Examples

### Example 1: Task Creation Workflow

```typescript
test('should create new task from template', async ({ page }) => {
  await page.goto('http://localhost:5001');

  // Click create task button
  await page.locator('[data-testid="create-task-button"]').click();

  // Select template
  await page.locator('[data-testid="template-option"]:has-text("Bug Report")').click();

  // Fill form
  await page.locator('[data-testid="input-title"]').fill('New Bug: Login fails');
  await page.locator('[data-testid="input-description"]').fill('Cannot log in');
  await page.locator('[data-testid="select-severity"]').selectOption('high');

  // Submit
  await page.locator('[data-testid="submit-task-button"]').click();

  // Verify
  await expect(page.locator('text=New Bug: Login fails')).toBeVisible();
});
```

### Example 2: API Integration Test

```typescript
test('should update task status', async ({ page }) => {
  const taskId = 'task-123';

  const response = await page.request.put(`http://localhost:5083/api/v1/tasks/${taskId}`, {
    data: { status: 'completed' }
  });

  expect(response.status()).toBe(200);
  const data = await response.json();
  expect(data.data.status).toBe('completed');
});
```

## Benefits

### 1. Quality Assurance

Detects UI regressions early, validates user workflows and ensures API compatibility.

### 2. Developer Confidence

Safe to refactor the UI code, catches breaking changes and speeds up debugging with visual feedback.

### 3. User Experience

Tests actual user interactions, validates critical workflows and ensures consistent behavior.

### 4. Maintenance

Documentation for developers, easy to add new tests and a reproducible test environment.

## Future Enhancements

### Planned Additions

1. **WebView Testing**: test task detail panels and template wizards
2. **Keyboard Navigation**: test accessibility features
3. **Dark/Light Theme**: test UI theme switching
4. **Performance Tests**: measure UI response times
5. **Accessibility Tests**: WCAG compliance checking

### CI/CD Improvements

1. Run on multiple browsers (Chromium, Firefox, WebKit)
2. Parallel job execution
3. Automated test reporting
4. Slack/Teams notifications on failure

## Conclusion

The Playwright suites test the Web UI and the extension the way a user works with them: real browser automation,
complete workflows, API endpoint validation and user interaction simulation, with visual feedback on failures and a
CI/CD integration. Together with the unit tests under `test/unit/`, they cover the user-facing functionality of the
extension. The suites are production-ready and extensible, with documentation in `test/integration/playwright/README.md`
and `test/README.md`.

## Quick Start

```bash
cd gorev-vscode
npm install
npx playwright install chromium
npm run test:ui
```

Open `playwright-report/index.html` to see the results.
