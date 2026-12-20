# Gorev VS Code Extension Tests

The tests load the compiled extension from `dist/` inside a headless VS Code and
drive it through the real `vscode` API and the REST calls it makes to the server.

## Structure

```text
test/
├── unit/                 # One *.test.js per extension module, run by npm test
├── utils/
│   ├── testHelper.js     # TestHelper: API client with an axios mock, stubs, fixtures
│   └── fakeWebviewPanel.js # A webview panel that records what the extension posts
├── integration/
│   └── playwright/       # Browser tests against the web UI and the mock server
├── index.js              # Loads every unit test file into mocha (tdd ui)
└── runTest.js            # Starts the headless VS Code (@vscode/test-electron)
```

## Running

```bash
npm test         # compiles, lints and runs every unit test
```

`npm test` compiles first because the tests load `dist/`; a module that cannot be
loaded fails its test. The headless VS Code is downloaded on the first run and
kept in `.vscode-test/`. On a machine without a display, run it under
`xvfb-run -a npm test`.

The extension under test activates in the headless VS Code as well. The host
runs it in `ExtensionMode.Test`, in which it registers its commands and views
but starts no server, reaches none and shows no startup notification: the
tests bring their own API clients. The runner waits for that activation to
finish before the first test runs, because the tests stub the `vscode` API the
activation registers with, and fails the run when it does not happen.

The Playwright tests in `test/integration/playwright/` are not part of
`npm test`; see the [Playwright README](integration/playwright/README.md) for
the `npm run test:*` scripts that run them.

## Writing a test

Every test file follows the same shape:

- `new TestHelper()` creates a sinon sandbox that the teardown restores with
  `helper.cleanup()`.
- `helper.setupCommonStubs()` stubs the notifications, input boxes and quick
  picks of `vscode.window`; `helper.stubExecuteCommand()`,
  `helper.stubProgress()`, `helper.fakeStatusBarItems()` and
  `helper.fakeProviders()` cover the other places a command reaches.
- `helper.createMockAPIClient()` returns the real `ApiClient` with an
  axios-mock-adapter; the test answers the REST calls the extension makes
  (`mockAxios.onGet('/tasks/t1').reply(...)`) and asserts on
  `mockAxios.history`, so that the test checks the request and not a mock.
- Commands are not registered for real, because the extension itself activates
  in the test host: `helper.captureCommands()` returns the callbacks by id, and
  `helper.createMockContext()` a context rooted at `TestHelper.EXTENSION_ROOT`.
- `helper.pickQuickPick(call, choose)` makes the nth quick pick of a test
  resolve with an item and returns the items that were offered.
- `TestHelper.ENGLISH` is the English message bundle: the expected message of
  a key is `ENGLISH['key']`, with its `{0}` placeholders replaced by hand. The
  runner initializes l10n once, so no test loads it.
- `TestHelper.settle()` lets the work a timer started finish, such as the
  refresh a debounced request of the refresh manager triggers.
- `TestHelper.waitFor(condition, message)` waits, up to five seconds, for
  what shows only in time and nothing lets a test await (a socket, a
  process); it holds under fake timers.
- `helper.fakeFileSystemWatchers()` replaces
  `vscode.workspace.createFileSystemWatcher` with watchers that record the
  handlers registered on them; `helper.mockApi(client)` answers the REST
  calls of a client the extension made itself.
- `createFakeWebviewPanel(sandbox)` replaces `vscode.window.createWebviewPanel`
  with a panel whose `webview.html` and posted messages a test can read,
  and whose listener disposals record their disposal.

Server answers use the English field names of the REST API
(`title`, `status`, `priority`, `project_id`, `created_at`, `due_date`);
`TestHelper.apiTask()` builds one. The extension maps them to its Turkish
models (`baslik`, `durum`, `oncelik`, `proje_id`).

A test that changes a configuration writes it to the global target: the test
host has no workspace folder, so a workspace target fails there.
