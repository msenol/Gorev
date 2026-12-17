const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { createFakeWebviewPanel } = require('../utils/fakeWebviewPanel');

const { registerCommands } = require('../../dist/commands');
const { registerDebugCommands } = require('../../dist/commands/debugCommands');
const { registerMCPDebugCommands } = require('../../dist/commands/mcpDebugCommands');

const MANIFEST = require('../../package.json');

const ENGLISH = TestHelper.ENGLISH;
const SUMMARY = {
  total_tasks: 12,
  total_projects: 3,
  total_templates: 6,
  completion_rate: 41.5,
  status_counts: { pending: 5, in_progress: 2, completed: 5 },
  priority_counts: { high: 3, medium: 6, low: 3 },
  due_date_summary: { overdue: 1, due_today: 2, due_this_week: 4 },
  active_project: { name: 'Web' },
  high_priority_tasks: [{ id: 'a', title: 'Ship it', status: 'beklemede', priority: 'yuksek' }],
  overdue_tasks: [],
  recent_tasks: [],
};

function declaredCommands() {
  return MANIFEST.contributes.commands.map((command) => command.command);
}

/** The commands activate registers itself; registerCommands registers the rest */
const ACTIVATE_COMMANDS = [
  'gorev.ai.showPanel',
  'gorev.ai.togglePanel',
  'gorev.ai.configure',
  'gorev.ai.chat',
  'gorev.ai.analyzeProject',
  'gorev.ai.estimateTask',
];

suite('Commands Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let providers;
  let panel;
  let commands;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();
    helper.stubExecuteCommand();

    ({ client, mockAxios } = helper.createMockAPIClient());

    commands = helper.captureCommands();
    helper.fakeStatusBarItems();
    providers = helper.fakeProviders();
    panel = createFakeWebviewPanel(sandbox);
    // The extension registers both in every mode
    registerCommands(helper.createMockContext(), client, providers);
    registerMCPDebugCommands(helper.createMockContext(), { dispose: sandbox.stub() });
  });

  teardown(() => {
    panel.didDispose?.();
    helper.cleanup();
  });

  suite('registration', () => {
    test('every command of the manifest is registered', () => {
      registerDebugCommands(helper.createMockContext(), client, providers);

      // The AI commands are activate's own; the suite after activation checks them
      const missing = declaredCommands().filter((command) => !commands.has(command));
      assert.deepStrictEqual(missing, ACTIVATE_COMMANDS);
    });

    test('only the development-only commands stay out of the default registration', () => {
      const unregistered = declaredCommands().filter((command) => !commands.has(command));

      // The debug commands are registered by registerDebugCommands in the
      // development mode only, the AI commands by activate
      assert.deepStrictEqual(unregistered, [
        'gorev.debug.seedTestData',
        'gorev.debug.clearTestData',
        ...ACTIVATE_COMMANDS,
      ]);
    });

    test('every registered command is declared in the manifest', () => {
      const undeclared = [...commands.keys()].filter(
        (command) => !declaredCommands().includes(command)
      );

      assert.deepStrictEqual(undeclared, []);
    });
  });

  // The commands of the manifest and the extension have to match in both
  // directions, checked against what the test host registered when it
  // activated the extension for real
  suite('after activation', () => {
    test('every command the manifest declares is registered', async () => {
      const registered = await vscode.commands.getCommands();
      const missing = declaredCommands().filter((command) => !registered.includes(command));

      // The development mode alone registers the test data commands: the
      // manifest hides them behind the debugMode context it sets
      assert.deepStrictEqual(missing, ['gorev.debug.seedTestData', 'gorev.debug.clearTestData']);
    });

    test('the extension registers no gorev command the manifest does not declare', async () => {
      const registered = await vscode.commands.getCommands();
      const undeclared = registered.filter(
        (command) => command.startsWith('gorev.') && !declaredCommands().includes(command)
      );

      assert.deepStrictEqual(undeclared, []);
    });
  });

  suite('showSummary', () => {
    test('warns when the server is not connected', async () => {
      helper.stubConnected(client, false);

      await commands.get('gorev.showSummary')();

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [ENGLISH['connection.notConnected']],
      ]);
      assert(vscode.window.createWebviewPanel.notCalled);
    });

    test('shows the summary of the server in a panel', async () => {
      helper.stubConnected(client);
      mockAxios.onGet('/summary').reply(200, { success: true, data: SUMMARY });

      await commands.get('gorev.showSummary')();

      const [viewType, title] = vscode.window.createWebviewPanel.firstCall.args;
      assert.strictEqual(viewType, 'gorevSummary');
      assert.strictEqual(title, ENGLISH['summary.panelTitle']);
      for (const expected of ['12', 'Web', 'Ship it', '42%']) {
        assert(panel.webview.html.includes(expected), `summary lacks ${expected}`);
      }
    });

    test('reports a summary that cannot be loaded', async () => {
      helper.stubConnected(client);
      mockAxios.onGet('/summary').reply(500, { error: true, message: 'down' });

      await commands.get('gorev.showSummary')();

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['error.showSummaryFailed'].replace('{0}', 'down')],
      ]);
      assert(vscode.window.createWebviewPanel.notCalled);
    });
  });

  suite('connect', () => {
    test('connects to a healthy server, refreshes the trees and reports it', async () => {
      mockAxios.onGet('/health').reply(200, { status: 'ok' });

      await commands.get('gorev.connect')();

      assert(providers.statusBarManager.setConnecting.calledOnce);
      assert(providers.statusBarManager.setConnected.calledOnce);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
      assert(providers.projeTreeProvider.refresh.calledOnce);
      assert(providers.templateTreeProvider.refresh.calledOnce);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['connection.connected']],
      ]);
    });

    test('does not connect to a server that is not healthy', async () => {
      mockAxios.onGet('/health').reply(200, { status: 'starting' });

      await commands.get('gorev.connect')();

      assert(providers.statusBarManager.setDisconnected.calledOnce);
      assert(providers.statusBarManager.setConnected.notCalled);
      assert(providers.gorevTreeProvider.refresh.notCalled);
      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['error.connectFailed'].replace('{0}', 'Error: Server is not healthy: starting')],
      ]);
    });

    test('reports a server that cannot be reached', async () => {
      mockAxios.onGet('/health').reply(500, { error: true, message: 'down' });

      await commands.get('gorev.connect')();

      assert(providers.statusBarManager.setDisconnected.calledOnce);
      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['error.connectFailed'].replace('{0}', 'ApiError: API Error 500 at /health: down')],
      ]);
    });
  });

  suite('disconnect', () => {
    test('disconnects and reports it', () => {
      commands.get('gorev.disconnect')();

      assert.strictEqual(client.isConnected(), false);
      assert(providers.statusBarManager.setDisconnected.calledOnce);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['connection.disconnected']],
      ]);
    });
  });
});
