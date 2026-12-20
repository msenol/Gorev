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
  'gorev.mcp.call',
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

    test('the mcp call command is declared with a title from both bundles, out of the palette', () => {
      const declared = MANIFEST.contributes.commands.find((c) => c.command === 'gorev.mcp.call');
      assert.strictEqual(declared.title, '%command.mcpCall%');
      const english = require('../../package.nls.json')['command.mcpCall'];
      const turkish = require('../../package.nls.tr.json')['command.mcpCall'];
      assert(english && turkish && english !== turkish);
      // An internal command: the palette offers it to nobody
      assert.deepStrictEqual(
        MANIFEST.contributes.menus.commandPalette.filter((e) => e.command === 'gorev.mcp.call'),
        [{ command: 'gorev.mcp.call', when: 'false' }]
      );
    });

    test('every registered command is declared in the manifest', () => {
      const undeclared = [...commands.keys()].filter(
        (command) => !declaredCommands().includes(command)
      );

      assert.deepStrictEqual(undeclared, []);
    });
  });

  suite('registerCommands', () => {
    test('keeps the disposable of every command in the subscriptions of the context', () => {
      const fresh = helper.createMockContext();
      const before = vscode.commands.registerCommand.callCount;

      registerCommands(fresh, client, providers);

      const registered = vscode.commands.registerCommand.callCount - before;
      assert.strictEqual(fresh.subscriptions.length, registered);
      assert(fresh.subscriptions.every((disposable) => typeof disposable.dispose === 'function'));
    });

    test('registers the filter commands only when the providers have a filter toolbar', () => {
      const withToolbar = helper.captureCommands();
      registerCommands(helper.createMockContext(), client, providers);
      const withoutToolbar = helper.captureCommands();
      registerCommands(helper.createMockContext(), client, {
        ...providers,
        filterToolbar: undefined,
      });

      assert.deepStrictEqual(
        [...withToolbar.keys()].filter((id) => !withoutToolbar.has(id)),
        [
          'gorev.showSearchInput',
          'gorev.showFilterMenu',
          'gorev.showFilterProfiles',
          'gorev.clearAllFilters',
          'gorev.toggleAllProjects',
          'gorev.filterOverdue',
          'gorev.filterDueToday',
          'gorev.filterDueThisWeek',
          'gorev.filterHighPriority',
          'gorev.filterActiveProject',
          'gorev.filterByTag',
        ]
      );
      // Everything else is registered either way
      assert([...withoutToolbar.keys()].every((id) => withToolbar.has(id)));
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

  suite('the summary dashboard', () => {
    /** Shows the summary the server sends as `data` and returns the HTML of the panel */
    async function dashboard(data) {
      helper.stubConnected(client);
      mockAxios.onGet('/summary').reply(200, { success: true, data });
      await commands.get('gorev.showSummary')();
      return panel.webview.html;
    }

    test('escapes what the server sends', async () => {
      const definition = 'Sites <b>for</b> everyone & friends';
      const html = await dashboard({
        ...SUMMARY,
        active_project: { name: '<Web> & "Co"', definition },
        recent_tasks: [
          { id: 'a', title: '<script>alert(1)</script>', status: 'beklemede', priority: 'orta' },
          { id: 'b', baslik: 'Görev <b>', status: 'devam_ediyor', priority: 'yuksek' },
          { id: 'c', status: 'tamamlandi', priority: 'dusuk' },
          { id: 'd', title: 'odd', status: 'a"onclick="x', priority: '<i>' },
        ],
      });

      for (const escaped of [
        '&lt;Web&gt; &amp; &quot;Co&quot;',
        '<div class="project-desc">Sites &lt;b&gt;for&lt;/b&gt; everyone &amp; friends</div>',
        '&lt;script&gt;alert(1)&lt;/script&gt;',
        'Görev &lt;b&gt;',
        'Untitled',
        'task-status a&quot;onclick=&quot;x">⏳',
        'task-priority &lt;i&gt;">Low',
      ]) {
        assert(html.includes(escaped), `not in the dashboard: ${escaped}`);
      }
      assert(!html.includes('<script>alert(1)'));
      assert(!html.includes('onclick="x'));
    });

    test('shows the icon of the status and the badge of the priority, Turkish or English', async () => {
      const html = await dashboard({
        recent_tasks: [
          { id: 'a', title: 'done', status: 'tamamlandi', priority: 'yuksek' },
          { id: 'b', title: 'going', status: 'in_progress', priority: 'medium' },
          { id: 'c', title: 'waiting', status: 'beklemede', priority: 'dusuk' },
          { id: 'd', title: 'pending', status: 'pending', priority: 'low' },
        ],
      });

      for (const fragment of [
        'task-status tamamlandi">✅',
        'task-status in_progress">🔄',
        'task-status beklemede">⏳',
        'task-status pending">⏳',
        'task-priority yuksek">High',
        'task-priority medium">Medium',
        'task-priority dusuk">Low',
        'task-priority low">Low',
      ]) {
        assert(html.includes(fragment), `not in the dashboard: ${fragment}`);
      }
    });

    test('sizes the status bar by the share of each status', async () => {
      const html = await dashboard({
        status_counts: { pending: 5, in_progress: 2, completed: 5 },
      });
      const widths = [...html.matchAll(/status-segment [a-z-]+" style="width: ([\d.]+)%"/g)].map(
        (m) => m[1]
      );

      assert.deepStrictEqual(widths, [
        '41.66666666666667',
        '16.666666666666664',
        '41.66666666666667',
      ]);
      assert.deepStrictEqual(
        [...html.matchAll(/legend-count">(\d+)</g)].map((m) => m[1]),
        ['5', '2', '5']
      );
    });

    test('leaves the status bar empty without tasks', async () => {
      const html = await dashboard({});

      const widths = [...html.matchAll(/status-segment [a-z-]+" style="width: ([\d.]+)%"/g)].map(
        (m) => m[1]
      );
      assert.deepStrictEqual(widths, ['0', '0', '0']);
      assert(html.includes('<div class="stat-value">0%</div>'));
    });

    test('counts the tasks by due date', async () => {
      const html = await dashboard({
        due_date_summary: { overdue: 3, due_today: 0, due_this_week: 12 },
      });

      const counts = [
        ...html.matchAll(/due-count">(\d+)<\/div>\s*<div class="due-label">([^<]+)</g),
      ].map((m) => [m[2], m[1]]);
      assert.deepStrictEqual(counts, [
        [TestHelper.ENGLISH['summary.overdue'], '3'],
        [TestHelper.ENGLISH['summary.dueToday'], '0'],
        [TestHelper.ENGLISH['summary.dueThisWeek'], '12'],
      ]);
    });

    test('names the active project with the start of its definition', async () => {
      const definition = 'd'.repeat(120);
      const html = await dashboard({ active_project: { name: 'Web', definition } });

      assert(html.includes('<div class="project-name">Web</div>'));
      assert(html.includes(`<div class="project-desc">${'d'.repeat(100)}...</div>`));
      assert(!html.includes(definition));
    });

    test('cuts the definition of the active project before escaping it', async () => {
      // The cut falls between the two characters of what becomes an entity
      const definition = `${'<'.repeat(99)}&co <b>tail</b>`;
      const html = await dashboard({ active_project: { name: 'Web', definition } });

      const shown = html.match(/<div class="project-desc">([^<]*)<\/div>/)[1];
      assert.strictEqual(shown, `${'&lt;'.repeat(99)}&amp;...`);
      assert(!html.includes('&co'));
      assert(!html.includes('&lt;b'));
    });

    test('says so when there is no project, no urgent task and no recent task', async () => {
      const html = await dashboard({});

      for (const key of [
        'summary.noActiveProject',
        'summary.noHighPriorityTasks',
        'summary.noTasks',
      ]) {
        assert(html.includes(`<div class="empty-state">${TestHelper.ENGLISH[key]}</div>`), key);
      }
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
