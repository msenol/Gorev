const assert = require('assert');
const net = require('net');
const vscode = require('vscode');
const sinon = require('sinon');
const TestHelper = require('../utils/testHelper');
const { createFakeWebviewPanel } = require('../utils/fakeWebviewPanel');

const { activate, deactivate } = require('../../dist/extension');
const { UnifiedServerManager } = require('../../dist/managers/unifiedServerManager');
const {
  RefreshManager,
  RefreshReason,
  RefreshTarget,
  RefreshPriority,
} = require('../../dist/managers/refreshManager');
const { AIStatusBar } = require('../../dist/statusbar/aiStatusBar');
const { AIPanelProvider } = require('../../dist/panels/aiPanel');

const DECLARED = require('../../package.json').contributes.commands.map(
  (command) => command.command
);
/** The commands only the development mode registers */
const DEVELOPMENT_ONLY = ['gorev.debug.seedTestData', 'gorev.debug.clearTestData'];
const HEALTHY = { status: 'ok' };
const TEST = vscode.ExtensionMode.Test;
const PRODUCTION = vscode.ExtensionMode.Production;
const DEVELOPMENT = vscode.ExtensionMode.Development;

/** A port nobody listens on: a server took it, and is closed again */
async function unusedPort() {
  const probe = net.createServer();
  await new Promise((resolve) => probe.listen(0, '127.0.0.1', resolve));
  const { port } = probe.address();
  await new Promise((resolve) => probe.close(resolve));
  return port;
}

suite('Extension Test Suite', () => {
  let helper;
  let sandbox;
  let config;
  let commands;
  let views;
  let watchers;
  let items;
  let channels;
  let listeners;
  let client;
  let mockAxios;
  /** The server manager of the extension, replaced by stubs on its class */
  let server;
  let context;
  let hostInstances;
  /** The stubs of the views and the folders, of the sandbox of the current test */
  let createTreeView;
  let workspaceFolders;
  /** The file decoration providers the extension registered, and what registering them returned */
  let decorationRegistrations;

  /** The tree views the extension creates, with the providers it gives them */
  function fakeTreeViews() {
    const views = [];
    createTreeView ??= sandbox.stub(vscode.window, 'createTreeView');
    createTreeView.callsFake((id, options) => {
      const view = { id, options, dispose: sandbox.stub() };
      views.push(view);
      return view;
    });
    return views;
  }

  /** The configuration listeners the extension registers, handed back to the test */
  function fakeConfigurationListener() {
    const listeners = [];
    sandbox.stub(vscode.workspace, 'onDidChangeConfiguration').callsFake((handler) => {
      listeners.push(handler);
      return { dispose: sandbox.stub() };
    });
    return listeners;
  }

  /** Activates the extension in `mode` with the given workspace folders */
  async function start(mode = TEST, folders = []) {
    workspaceFolders ??= sandbox.stub(vscode.workspace, 'workspaceFolders');
    workspaceFolders.value(folders);
    context = helper.createMockContext({ extensionMode: mode });
    await activate(context);
  }

  /** Disposes what activate pushed to the context, as the host does after deactivate */
  function disposeSubscriptions() {
    for (const disposable of context.subscriptions) {
      disposable.dispose();
    }
  }

  const provider = (id) => views.find((view) => view.id === id).options.treeDataProvider;
  const subscription = (predicate) => context.subscriptions.find(predicate);

  /** The answer of the status action for the project of the AI status bar */
  const statusAnswer = (configured) => ({
    content: [
      {
        type: 'text',
        text: configured
          ? 'Project: p1\nConfigured: yes\nProvider: anannas\nModel: m'
          : 'Project: p1\nConfigured: no',
      },
    ],
  });
  const STATUS_CALL = ['gorev.mcp.call', 'gorev_ai', { action: 'status', project_id: 'p1' }];
  const statusCalls = () =>
    helper.stubs.executeCommand.args.filter(([, , params]) => params?.action === 'status');
  const aiStatusBar = () => AIStatusBar.instance;

  /** The provider of every view refreshes nothing while the test fires configuration changes */
  function silenceProviders() {
    for (const view of views) {
      sandbox.stub(view.options.treeDataProvider, 'refresh').resolves();
    }
  }

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    // The activation of the test host is undone for every test; the
    // instances it created come back afterwards
    hostInstances = { aiStatusBar: AIStatusBar.instance, aiPanel: AIPanelProvider.instance };
    AIStatusBar.instance = undefined;
    AIPanelProvider.instance = undefined;
    await deactivate();

    // The extension reads its settings through getConfiguration('gorev'): bare keys
    config = helper.fakeConfiguration({
      refreshInterval: 0,
      showStatusBar: true,
      apiHost: '127.0.0.1',
      apiPort: 5082,
    });
    helper.setupCommonStubs();
    helper.stubs.showInformationMessage.resolves();
    helper.stubs.showWarningMessage.resolves();
    helper.stubExecuteCommand();
    createTreeView = undefined;
    workspaceFolders = undefined;
    commands = helper.captureCommands();
    views = fakeTreeViews();
    decorationRegistrations = [];
    sandbox.stub(vscode.window, 'registerFileDecorationProvider').callsFake((provider) => {
      const disposable = { dispose: sandbox.stub() };
      decorationRegistrations.push({ provider, disposable });
      return disposable;
    });
    watchers = helper.fakeFileSystemWatchers();
    items = helper.fakeStatusBarItems();
    channels = helper.fakeOutputChannels();
    listeners = fakeConfigurationListener();
    ({ client, mockAxios } = helper.createMockAPIClient());
    // The server manager has its own tests; the extension gets its stubs
    server = {
      initialize: sandbox.stub().resolves(),
      getApiClient: sandbox.stub().returns(client),
      getWorkspaceContext: sandbox.stub().returns(undefined),
      dispose: sandbox.stub().resolves(),
    };
    for (const method of Object.keys(server)) {
      sandbox.stub(UnifiedServerManager.prototype, method).callsFake(server[method]);
    }
  });

  teardown(async () => {
    if (context) {
      disposeSubscriptions();
    }
    await deactivate();
    AIStatusBar.instance = hostInstances.aiStatusBar;
    AIPanelProvider.instance = hostInstances.aiPanel;
    helper.cleanup();
  });

  suite('activation', () => {
    test('registers every command but the two of the development mode, and nothing else', async () => {
      await start();

      assert.deepStrictEqual(
        DECLARED.filter((id) => !commands.has(id)),
        DEVELOPMENT_ONLY
      );
      assert.deepStrictEqual(
        [...commands.keys()].filter((id) => id.startsWith('gorev.') && !DECLARED.includes(id)),
        []
      );
    });

    test('keeps everything it registers in the subscriptions of the context', async () => {
      await start();

      // The commands, the three views, the decoration provider, the
      // configuration listener, the database watcher, the status bar, the
      // filter toolbar, the AI status bar and its two listeners
      assert.strictEqual(
        context.subscriptions.length,
        commands.size + 3 + 1 + 1 + 1 + 1 + 1 + 1 + 2
      );
      assert.strictEqual(vscode.commands.registerCommand.callCount, commands.size);
    });

    test('creates the three views with their providers, the tasks one with drag and drop', async () => {
      await start();

      assert.deepStrictEqual(
        views.map((view) => view.id),
        ['gorevTasks', 'gorevProjects', 'gorevTemplates']
      );
      const [tasks, projects, templates] = views;
      assert.strictEqual(tasks.options.dragAndDropController, tasks.options.treeDataProvider);
      assert.strictEqual(tasks.options.canSelectMany, true);
      assert.strictEqual(tasks.options.showCollapseAll, true);
      assert.strictEqual(projects.options.showCollapseAll, false);
      assert.strictEqual(templates.options.showCollapseAll, true);
      assert.notStrictEqual(projects.options.treeDataProvider, tasks.options.treeDataProvider);
      assert.notStrictEqual(templates.options.treeDataProvider, tasks.options.treeDataProvider);
      for (const view of views) {
        assert(context.subscriptions.includes(view), `${view.id} is not disposed with the context`);
      }
    });

    test('registers the decoration provider of the task tree, for the context to dispose', async () => {
      await start();

      assert.deepStrictEqual(
        decorationRegistrations.map((registration) => registration.provider),
        [provider('gorevTasks').decorations]
      );
      assert(context.subscriptions.includes(decorationRegistrations[0].disposable));
    });

    test('registers the views with the refresh manager', async () => {
      await start();
      silenceProviders();

      await RefreshManager.getInstance().requestRefresh(
        RefreshReason.DATA_CHANGE,
        [RefreshTarget.ALL],
        RefreshPriority.REALTIME
      );

      for (const view of views) {
        assert.strictEqual(view.options.treeDataProvider.refresh.callCount, 1, view.id);
      }
    });

    test('reaches no server in the test host and says nothing about one', async () => {
      await start();

      assert(server.initialize.notCalled);
      assert(helper.stubs.showInformationMessage.notCalled);
      assert(helper.stubs.showWarningMessage.notCalled);
      assert(!channels.some((channel) => channel.name === 'Gorev WebSocket'));
      assert.strictEqual(client.isConnected(), false);
      // Nothing is asked for the AI status bar either
      assert(mockAxios.history.get.every((request) => request.url !== '/active-project'));
      assert(
        helper.stubs.executeCommand.neverCalledWith('gorev.mcp.call', 'gorev_ai', sinon.match.any)
      );
    });

    test('shows the status bar, the filter toolbar and the AI status bar for the context to dispose', async () => {
      await start();

      assert(subscription((disposable) => typeof disposable.isVisible === 'function').isVisible());
      assert.strictEqual(
        typeof subscription((d) => typeof d.clearAllFilters === 'function').clearAllFilters,
        'function'
      );
      const aiStatusBar = subscription((d) => typeof d.isAIConfigured === 'function');
      assert.strictEqual(aiStatusBar, AIStatusBar.instance);
      assert.strictEqual(aiStatusBar.isAIConfigured(), false);
      assert.strictEqual(items.at(-1).text, '$(robot) Gorev AI');
      assert.strictEqual(items.at(-1).show.callCount, 1);
    });

    test('leaves the status bar out when it is switched off', async () => {
      config.values.showStatusBar = false;

      await start();

      assert(!subscription((disposable) => typeof disposable.isVisible === 'function'));
      assert.strictEqual(items[0].show.callCount, 0);
      // The AI status bar is shown regardless
      assert.strictEqual(items.at(-1).show.callCount, 1);
    });

    test('refreshes everything on the refresh interval, until the context is disposed', async () => {
      const clock = sandbox.useFakeTimers({
        toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout'],
      });
      config.values.refreshInterval = 1;
      const request = sandbox.stub(RefreshManager.getInstance(), 'requestRefresh').resolves();

      await start();
      clock.tick(1000);
      await TestHelper.settle();

      assert.deepStrictEqual(request.args, [
        [RefreshReason.INTERVAL, [RefreshTarget.ALL], RefreshPriority.LOW],
      ]);

      disposeSubscriptions();
      clock.tick(10000);
      await TestHelper.settle();
      assert.strictEqual(request.callCount, 1);
    });

    test('refreshes nothing on its own without a refresh interval', async () => {
      const clock = sandbox.useFakeTimers({
        toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout'],
      });
      const request = sandbox.stub(RefreshManager.getInstance(), 'requestRefresh').resolves();

      await start();
      clock.tick(3600000);
      await TestHelper.settle();

      assert(request.notCalled);
    });

    test('watches the database file of the first folder until the context is disposed', async () => {
      const folder = { uri: vscode.Uri.file('/work/project'), name: 'project', index: 0 };

      await start(TEST, [folder, { uri: vscode.Uri.file('/work/other'), name: 'other', index: 1 }]);

      assert.strictEqual(watchers.length, 1);
      const [glob] = vscode.workspace.createFileSystemWatcher.firstCall.args;
      assert.strictEqual(glob.pattern, '.gorev/gorev.db');
      assert.strictEqual(glob.baseUri.fsPath, '/work/project');

      disposeSubscriptions();
      assert.strictEqual(watchers[0].dispose.callCount, 1);
    });

    test('watches no database without a workspace folder', async () => {
      await start();

      assert.strictEqual(watchers.length, 0);
    });

    test('refreshes the views when a gorev setting changes', async () => {
      await start();
      silenceProviders();
      const request = sandbox.stub(RefreshManager.getInstance(), 'requestRefresh').resolves();
      const change = (section) => (handler) =>
        handler({ affectsConfiguration: (s) => s === section });

      listeners.forEach(change('gorev'));
      await TestHelper.waitFor(() => request.called, 'no refresh came');
      assert.deepStrictEqual(request.args, [
        [RefreshReason.CONFIG_CHANGE, [RefreshTarget.ALL], RefreshPriority.NORMAL],
      ]);

      listeners.forEach(change('other'));
      await TestHelper.settle();
      assert.strictEqual(request.callCount, 1);
    });

    test('hides and shows the status bar as the setting is switched', async () => {
      await start();
      silenceProviders();
      const change = (handler) => handler({ affectsConfiguration: () => true });

      config.values.showStatusBar = false;
      listeners.forEach(change);
      assert.strictEqual(items[0].hide.callCount, 1);
      assert.strictEqual(items[0].show.callCount, 1);

      config.values.showStatusBar = true;
      listeners.forEach(change);
      // The second change falls in the cooldown of the debounce: it runs after it
      await TestHelper.waitFor(
        () => items[0].show.callCount === 2,
        'the status bar was not shown again'
      );
    });

    test('forwards the AI panel commands to the panel', async () => {
      await start();

      await commands.get('gorev.ai.togglePanel')();
      await commands.get('gorev.ai.configure')();
      await commands.get('gorev.ai.analyzeProject')();

      // The tool analyzes the active project when it is given none
      assert.deepStrictEqual(helper.stubs.executeCommand.args, [
        ['gorev.ai.showPanel'],
        ['gorev.ai.showPanel', 'configure'],
        ['gorev.ai.showPanel', 'analyze', { type: 'analyze', payload: {} }],
      ]);
    });
  });

  suite('the AI commands', () => {
    const PROJECT = { success: true, data: TestHelper.apiProject() };
    const ANSWER = { content: [{ type: 'text', text: 'Hello' }] };
    let panel;
    let posted;

    /** The panel of the extension, with the project active and the webview listening */
    async function openPanel(request, tab = 'chat', answer = ANSWER) {
      panel = createFakeWebviewPanel(sandbox);
      posted = () => panel.webview.postMessage.args.map(([message]) => message);
      mockAxios.onGet('/active-project').reply(200, PROJECT);
      helper.stubs.executeCommand
        .withArgs('gorev.mcp.call', 'gorev_ai', sinon.match.any)
        .resolves(answer);
      await commands.get('gorev.ai.showPanel')(tab, request);
      await panel.onMessage({ type: 'ready' });
    }

    test('showPanel warns and opens nothing when there is no active project', async () => {
      await start();
      panel = createFakeWebviewPanel(sandbox);
      mockAxios.onGet('/active-project').reply(200, { success: true, data: null });

      await commands.get('gorev.ai.showPanel')();

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [TestHelper.ENGLISH['ai.requiresActiveProject']],
      ]);
      assert(vscode.window.createWebviewPanel.notCalled);
    });

    test('showPanel says what went wrong when the project cannot be read', async () => {
      await start();
      mockAxios.onGet('/active-project').reply(500, { error: true, message: 'down' });

      await commands.get('gorev.ai.showPanel')();

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [
          TestHelper.ENGLISH['ai.panelOpenFailed'].replace(
            '{0}',
            'ApiError: API Error 500 at /active-project: down'
          ),
        ],
      ]);
    });

    test('chat asks for a message and hands it to the panel as a chat request', async () => {
      await start();
      helper.stubs.showInputBox.resolves('hi');

      await commands.get('gorev.ai.chat')();

      assert.deepStrictEqual(helper.stubs.showInputBox.args, [
        [
          {
            prompt: TestHelper.ENGLISH['ai.chatPrompt'],
            placeHolder: TestHelper.ENGLISH['ai.chatPlaceholder'],
          },
        ],
      ]);
      assert.deepStrictEqual(helper.stubs.executeCommand.args, [
        ['gorev.ai.showPanel', 'chat', { type: 'chat', payload: { message: 'hi' } }],
      ]);
    });

    test('chat opens nothing when the user gives no message', async () => {
      await start();
      helper.stubs.showInputBox.resolves('given');
      await commands.get('gorev.ai.chat')();
      helper.stubs.showInputBox.resolves(undefined);
      helper.stubs.executeCommand.resetHistory();

      await commands.get('gorev.ai.chat')();

      assert(helper.stubs.executeCommand.notCalled);
    });

    test('a request runs on the panel once its webview listens, and the answer reaches it', async () => {
      await start();

      await openPanel({ type: 'chat', payload: { message: 'hi' } });

      assert.deepStrictEqual(
        helper.stubs.executeCommand.args.filter(([command]) => command === 'gorev.mcp.call'),
        [['gorev.mcp.call', 'gorev_ai', { action: 'chat', message: 'hi' }]]
      );
      assert.deepStrictEqual(posted(), [
        { type: 'tab', tab: 'chat' },
        { type: 'chat', message: 'hi' },
        { type: 'chatResponse', success: true, text: 'Hello' },
      ]);
    });

    test('the AI status bar asks for the project the projects tree sees, and again after a configure', async () => {
      await start();
      // Of two fakes that match a call, the one defined last answers: the status
      // calls are matched last
      helper.stubs.executeCommand
        .withArgs('gorev.mcp.call', 'gorev_ai', sinon.match({ action: 'configure' }))
        .resolves({
          content: [
            { type: 'text', text: '✓ AI configured for project p1\nProvider: anannas\nModel: m' },
          ],
        });
      const status = helper.stubs.executeCommand.withArgs(
        'gorev.mcp.call',
        'gorev_ai',
        sinon.match({ action: 'status' })
      );
      status.onCall(0).resolves(statusAnswer(false));
      status.onCall(1).resolves(statusAnswer(true));
      mockAxios.onGet('/projects').reply(200, { success: true, data: [] });
      mockAxios.onGet('/active-project').reply(200, PROJECT);

      // The tree reads the active project on every refresh and tells the AI status bar
      await provider('gorevProjects').refresh();
      await TestHelper.settle();
      assert.strictEqual(aiStatusBar().isAIConfigured(), false);
      assert.strictEqual(
        items.at(-1).text,
        `$(robot) ${TestHelper.ENGLISH['ai.statusNotConfigured']}`
      );

      // The panel on its configure tab, without the catch-all fake of openPanel():
      // it would answer the status calls as well
      panel = createFakeWebviewPanel(sandbox);
      await commands.get('gorev.ai.showPanel')('configure');
      await panel.onMessage({ type: 'ready' });
      await panel.onMessage({
        type: 'configure',
        payload: { provider: 'anannas', apiKey: 'sk-1' },
      });

      assert.deepStrictEqual(statusCalls(), [STATUS_CALL, STATUS_CALL]);
      assert.strictEqual(aiStatusBar().isAIConfigured(), true);
      assert.strictEqual(items.at(-1).text, '$(robot) anannas: m');
    });

    test('the AI status bar says that no project is active once the tree sees none', async () => {
      await start();
      helper.stubs.executeCommand
        .withArgs('gorev.mcp.call', 'gorev_ai', sinon.match({ action: 'status' }))
        .resolves(statusAnswer(true));
      mockAxios.onGet('/projects').reply(200, { success: true, data: [] });
      mockAxios.onGet('/active-project').reply(200, PROJECT);
      await provider('gorevProjects').refresh();
      await TestHelper.settle();
      assert.strictEqual(aiStatusBar().isAIConfigured(), true);

      mockAxios.onGet('/active-project').reply(200, { success: true, data: null });
      await provider('gorevProjects').refresh();

      assert.strictEqual(aiStatusBar().isAIConfigured(), false);
      assert.strictEqual(items.at(-1).text, '$(robot) Gorev AI');
      assert.strictEqual(items.at(-1).tooltip, TestHelper.ENGLISH['ai.statusNoProject']);
      assert.strictEqual(statusCalls().length, 1, 'nothing is asked for a project that is gone');
    });

    test('toggle hides the open panel and shows a closed one', async () => {
      await start();
      await openPanel(undefined);
      assert.strictEqual(panel.dispose.callCount, 0);

      await commands.get('gorev.ai.togglePanel')();
      assert.strictEqual(panel.dispose.callCount, 1);

      helper.stubs.executeCommand.resetHistory();
      await commands.get('gorev.ai.togglePanel')();
      assert.deepStrictEqual(helper.stubs.executeCommand.args, [['gorev.ai.showPanel']]);
    });

    test('estimate picks a task and hands its title, description and tags to the panel', async () => {
      await start();
      const task = TestHelper.apiTask('t1', {
        title: 'Ship it',
        description: 'Do it',
        tags: [{ id: 'g1', name: 'urgent' }],
      });
      mockAxios.onGet(/\/tasks\?/).reply(200, { success: true, data: [task], total: 1 });
      mockAxios.onGet('/tasks/t1').reply(200, { success: true, data: task });
      const offered = helper.pickQuickPick(0, (items) => items[0]);

      await commands.get('gorev.ai.estimateTask')();

      assert.deepStrictEqual(offered[0], [{ label: 'Ship it', description: '', taskId: 't1' }]);
      assert.deepStrictEqual(helper.stubs.executeCommand.args, [
        [
          'gorev.ai.showPanel',
          'estimate',
          {
            type: 'estimate',
            payload: { title: 'Ship it', description: 'Do it', tags: ['urgent'] },
          },
        ],
      ]);
    });

    test('estimate estimates the task it was given without a pick', async () => {
      await start();
      mockAxios.onGet('/tasks/t1').reply(200, {
        success: true,
        data: TestHelper.apiTask('t1', { title: 'Ship it' }),
      });

      await commands.get('gorev.ai.estimateTask')('t1');

      assert(helper.stubs.showQuickPick.notCalled);
      assert.deepStrictEqual(helper.stubs.executeCommand.args, [
        [
          'gorev.ai.showPanel',
          'estimate',
          { type: 'estimate', payload: { title: 'Ship it', description: '', tags: [] } },
        ],
      ]);
    });

    test('estimate says so when there is no task to pick from', async () => {
      await start();
      mockAxios.onGet(/\/tasks\?/).reply(200, { success: true, data: [], total: 0 });

      await commands.get('gorev.ai.estimateTask')();

      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [TestHelper.ENGLISH['ai.noTasksToEstimate']],
      ]);
      assert(helper.stubs.executeCommand.notCalled);
    });

    test('estimate says what went wrong when the task cannot be read', async () => {
      await start();
      mockAxios.onGet('/tasks/t1').reply(500, { error: true, message: 'down' });

      await commands.get('gorev.ai.estimateTask')('t1');

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [
          TestHelper.ENGLISH['ai.estimateFailed'].replace(
            '{0}',
            'ApiError: API Error 500 at /tasks/t1: down'
          ),
        ],
      ]);
    });
  });

  suite('the mcp call command', () => {
    const ANSWER = { content: [{ type: 'text', text: '✓ Done' }] };
    const REFUSAL = { content: [{ type: 'text', text: 'provider is required' }], isError: true };

    test('calls the tool on the bridge of the server and answers its result', async () => {
      await start();
      mockAxios.onPost('/mcp/gorev_ai').reply(200, ANSWER);

      const result = await commands.get('gorev.mcp.call')('gorev_ai', {
        action: 'chat',
        message: 'hi',
      });

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post'), [
        ['/mcp/gorev_ai', { action: 'chat', message: 'hi' }],
      ]);
      assert.deepStrictEqual(result, ANSWER);
    });

    test('answers a tool that refused as its result, not as a failed call', async () => {
      await start();
      mockAxios.onPost('/mcp/gorev_ai').reply(200, REFUSAL);

      const result = await commands.get('gorev.mcp.call')('gorev_ai', { action: 'configure' });

      assert.deepStrictEqual(result, REFUSAL);
    });

    test('rejects with the error of the server when the call fails', async () => {
      await start();
      mockAxios.onPost('/mcp/no_such_tool').reply(404, { error: 'Unknown tool: no_such_tool' });

      await assert.rejects(
        () => commands.get('gorev.mcp.call')('no_such_tool'),
        /Unknown tool: no_such_tool/
      );
    });

    test('refuses a call that names no tool, before it reaches the server', async () => {
      await start();
      const call = commands.get('gorev.mcp.call');
      const message = TestHelper.ENGLISH['mcp.toolNameRequired'];

      await assert.rejects(() => call(), { message });
      await assert.rejects(() => call(''), { message });
      assert.strictEqual(mockAxios.history.post.length, 0);
    });
  });

  suite('deactivate', () => {
    test('disposes the tasks view, the server manager, the status bars and the refresh manager', async () => {
      await start();
      silenceProviders();
      const tasksDispose = sandbox.stub(provider('gorevTasks'), 'dispose');
      const manager = RefreshManager.getInstance();
      await manager.requestRefresh(
        RefreshReason.DATA_CHANGE,
        [RefreshTarget.PROJECTS],
        RefreshPriority.REALTIME
      );
      assert.strictEqual(provider('gorevProjects').refresh.callCount, 1);

      await deactivate();

      assert.strictEqual(tasksDispose.callCount, 1);
      assert(server.dispose.calledOnce);
      // The three items of the status bar and the one of the AI status bar
      assert(items.slice(0, 3).every((item) => item.dispose.calledOnce));
      assert.strictEqual(items.at(-1).dispose.callCount, 1);
      await manager.requestRefresh(
        RefreshReason.DATA_CHANGE,
        [RefreshTarget.PROJECTS],
        RefreshPriority.REALTIME
      );
      assert.strictEqual(
        provider('gorevProjects').refresh.callCount,
        1,
        'refreshed after deactivate'
      );
    });

    test('lets the extension activate again', async () => {
      await start();
      await deactivate();
      const first = [...commands.keys()].sort();
      disposeSubscriptions();
      commands = helper.captureCommands();
      views = fakeTreeViews();

      await start();

      assert.deepStrictEqual([...commands.keys()].sort(), first);
      assert.deepStrictEqual(
        views.map((view) => view.id),
        ['gorevTasks', 'gorevProjects', 'gorevTemplates']
      );
      assert.strictEqual(client.isConnected(), false);
    });
  });

  suite('outside the test host', () => {
    test('asks the AI status of the active project at activation, and again when the client reconnects', async () => {
      config.values.apiPort = await unusedPort();
      mockAxios.onGet('/health').reply(200, HEALTHY);
      mockAxios
        .onGet('/active-project')
        .reply(200, { success: true, data: TestHelper.apiProject() });
      const status = helper.stubs.executeCommand.withArgs(
        'gorev.mcp.call',
        'gorev_ai',
        sinon.match({ action: 'status' })
      );
      // The first call fails: the item stays as it was and the user hears nothing
      status.onCall(0).rejects(new Error("command 'gorev.mcp.call' not found"));
      status.onCall(1).resolves(statusAnswer(true));

      await start(PRODUCTION);
      await TestHelper.waitFor(() => statusCalls().length === 1, 'the AI status was not asked');
      await TestHelper.settle();

      assert.deepStrictEqual(statusCalls(), [STATUS_CALL]);
      assert.strictEqual(aiStatusBar().isAIConfigured(), false);
      assert.strictEqual(items.at(-1).text, '$(robot) Gorev AI');
      assert(helper.stubs.showWarningMessage.notCalled);
      assert(helper.stubs.showErrorMessage.notCalled);

      // The next connection of the client asks again
      await client.connect();
      await TestHelper.waitFor(() => aiStatusBar().isAIConfigured(), 'the AI status was not read');

      assert.deepStrictEqual(statusCalls(), [STATUS_CALL, STATUS_CALL]);
      assert.strictEqual(items.at(-1).text, '$(robot) anannas: m');
    });

    test('asks nothing for the AI status bar when the active project cannot be read', async () => {
      config.values.apiPort = await unusedPort();
      mockAxios.onGet('/health').reply(200, HEALTHY);
      mockAxios.onGet('/active-project').reply(500, { error: true, message: 'down' });

      await start(PRODUCTION);
      await TestHelper.waitFor(
        () => mockAxios.history.get.some((request) => request.url === '/active-project'),
        'the active project was not read'
      );
      await TestHelper.settle();

      assert.deepStrictEqual(statusCalls(), []);
      assert.strictEqual(items.at(-1).text, '$(robot) Gorev AI');
      assert(helper.stubs.showWarningMessage.notCalled);
      assert(helper.stubs.showErrorMessage.notCalled);
    });

    test('connects to the server the manager starts and names the workspace it registered', async () => {
      config.values.apiPort = await unusedPort();
      server.getWorkspaceContext.returns({
        workspaceId: 'ws-1',
        workspacePath: '/work/project',
        workspaceName: 'project',
      });
      mockAxios.onGet('/health').reply(200, HEALTHY);

      await start(PRODUCTION);

      assert(server.initialize.calledOnce);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        ['Gorev: Workspace "project" registered successfully'],
      ]);
      assert(helper.stubs.showWarningMessage.notCalled);
      // The daemon is followed over a WebSocket, for the workspace
      const socketChannel = channels.find((channel) => channel.name === 'Gorev WebSocket');
      const socketLine = `[WebSocket] Connecting to ws://127.0.0.1:${config.values.apiPort}/ws?workspace_id=ws-1`;
      assert(socketChannel.lines.includes(socketLine), String(socketChannel.lines));
    });

    test('keeps the client for the offline mode and warns when the server cannot be reached', async () => {
      server.initialize.rejects(new Error('spawn npx ENOENT'));
      mockAxios.onGet('/health').reply(200, HEALTHY);

      await start(PRODUCTION);

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        ['Gorev: Could not connect to API server. Please make sure the server is running.'],
      ]);
      assert(commands.has('gorev.showSummary'));
      assert(helper.stubs.showInformationMessage.notCalled);
    });

    test('says nothing about a server that is still starting', async () => {
      mockAxios.onGet('/health').reply(200, { status: 'starting' });

      await start(PRODUCTION);

      assert(helper.stubs.showWarningMessage.notCalled);
      assert(helper.stubs.showInformationMessage.notCalled);
    });

    test('tells how to start a server that cannot be asked', async () => {
      mockAxios.onGet('/health').reply(500, { error: true, message: 'down' });

      await start(PRODUCTION);

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [
          'Gorev API server is not running. Please start the server with: ./gorev serve --api-port 5082',
        ],
      ]);
    });

    test('says nothing about a healthy server outside the development mode', async () => {
      mockAxios.onGet('/health').reply(200, HEALTHY);

      await start(PRODUCTION);

      assert(helper.stubs.showWarningMessage.notCalled);
      assert(helper.stubs.showInformationMessage.notCalled);
    });

    test('in the development mode, registers the debug commands and offers to seed an empty workspace', async () => {
      const clock = sandbox.useFakeTimers({
        toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout'],
      });
      mockAxios.onGet('/health').reply(200, HEALTHY);
      mockAxios.onGet(/\/tasks\?/).reply(200, { success: true, data: [], total: 0 });
      helper.stubs.showInformationMessage.resolves(TestHelper.ENGLISH['debug.yesCreate']);

      await start(DEVELOPMENT);
      assert.deepStrictEqual(
        DECLARED.filter((id) => !commands.has(id)),
        []
      );

      // The offer comes two seconds after the server answered
      clock.tick(1999);
      assert(helper.stubs.showInformationMessage.notCalled);
      clock.tick(1);
      await TestHelper.waitFor(() => helper.stubs.showInformationMessage.called, 'no offer came');

      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [
          TestHelper.ENGLISH['debug.noTasksFound'],
          TestHelper.ENGLISH['debug.yesCreate'],
          TestHelper.ENGLISH['debug.no'],
        ],
      ]);
      assert.deepStrictEqual(
        helper.stubs.executeCommand.args.filter(([command]) => command !== 'setContext'),
        [['gorev.debug.seedTestData']]
      );
    });

    test('in the development mode, seeds nothing the user declines, and asks nothing about a workspace with tasks', async () => {
      const clock = sandbox.useFakeTimers({
        toFake: ['setInterval', 'clearInterval', 'setTimeout', 'clearTimeout'],
      });
      mockAxios.onGet('/health').reply(200, HEALTHY);
      mockAxios.onGet(/\/tasks\?/).reply(200, { success: true, data: [], total: 0 });
      helper.stubs.showInformationMessage.resolves(TestHelper.ENGLISH['debug.no']);

      await start(DEVELOPMENT);
      clock.tick(2000);
      await TestHelper.waitFor(() => helper.stubs.showInformationMessage.called, 'no offer came');
      assert(helper.stubs.executeCommand.neverCalledWith('gorev.debug.seedTestData'));

      disposeSubscriptions();
      await deactivate();
      commands = helper.captureCommands();
      views = fakeTreeViews();
      helper.stubs.showInformationMessage.resetHistory();
      mockAxios.onGet(/\/tasks\?/).reply(200, {
        success: true,
        data: [TestHelper.apiTask('t1')],
        total: 1,
      });
      await start(DEVELOPMENT);
      clock.tick(5000);
      await TestHelper.settle();
      assert(helper.stubs.showInformationMessage.notCalled);
      assert(helper.stubs.executeCommand.neverCalledWith('gorev.debug.seedTestData'));
    });
  });
});
