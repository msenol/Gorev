const assert = require('assert');
const vscode = require('vscode');
const sinon = require('sinon');
const TestHelper = require('../utils/testHelper');
const { createFakeWebviewPanel } = require('../utils/fakeWebviewPanel');

const { AIPanelProvider } = require('../../dist/panels/aiPanel');
const { AIStatusBar } = require('../../dist/statusbar/aiStatusBar');
const { escapeHtml } = require('../../dist/utils/html');

const EXTENSION_URI = vscode.Uri.file('/extensions/gorev');
const MCP_CALL = ['gorev.mcp.call', 'gorev_ai'];
const ANSWER = { content: [{ type: 'text', text: '✓ Done' }] };
const ENGLISH = TestHelper.ENGLISH;

suite('AIPanelProvider Test Suite', () => {
  let helper;
  let sandbox;
  let panel;
  let executeCommand;
  let provider;
  let statusBar;
  let hostInstances;
  let createWebviewPanel;

  const posted = () => panel.webview.postMessage.args.map(([message]) => message);
  /** The webview says it listens */
  const ready = () => panel.onMessage({ type: 'ready' });

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    // The activation of the test host created the one instance there is; the
    // tests get their own and hand the host's back afterwards
    hostInstances = { aiPanel: AIPanelProvider.instance, aiStatusBar: AIStatusBar.instance };
    AIPanelProvider.instance = undefined;
    AIStatusBar.instance = undefined;
    helper.setupCommonStubs();
    helper.stubs.showInformationMessage.resolves();
    executeCommand = helper.stubExecuteCommand();
    helper.fakeStatusBarItems();
    createWebviewPanel = vscode.window.createWebviewPanel.bind(vscode.window);
    panel = createFakeWebviewPanel(sandbox);
    statusBar = AIStatusBar.getInstance();
    provider = AIPanelProvider.getInstance(EXTENSION_URI, statusBar);
  });

  teardown(() => {
    provider.dispose();
    AIPanelProvider.instance = hostInstances.aiPanel;
    AIStatusBar.instance = hostInstances.aiStatusBar;
    helper.cleanup();
  });

  suite('instance', () => {
    test('is the same for every caller', () => {
      assert.strictEqual(AIPanelProvider.getInstance(EXTENSION_URI, statusBar), provider);
    });
  });

  suite('show', () => {
    test('opens the assistant beside the editor, with scripts and its own resources', () => {
      provider.show();

      const [viewType, title, column, options] = vscode.window.createWebviewPanel.firstCall.args;
      assert.strictEqual(viewType, 'gorev.aiPanel');
      assert.strictEqual(title, ENGLISH['ai.panelTitle']);
      assert.strictEqual(column, vscode.ViewColumn.Beside);
      assert.deepStrictEqual(options, {
        enableScripts: true,
        retainContextWhenHidden: true,
        localResourceRoots: [
          vscode.Uri.joinPath(EXTENSION_URI, 'media'),
          vscode.Uri.joinPath(EXTENSION_URI, 'dist'),
        ],
      });
      const { html } = panel.webview;
      const [, nonce] = html.match(/<script nonce="([A-Za-z0-9]+)">/);
      // Only the scripts and the styles of the panel run
      assert(html.includes(`script-src 'nonce-${nonce}';`));
      assert(!html.includes("'unsafe-inline'"));
      assert(html.includes(`<title>${ENGLISH['ai.panelTitle']}</title>`));
      assert(html.includes('<html lang="en">'));
    });

    test('gives the page its texts from the bundle', () => {
      provider.show();

      const { html } = panel.webview;
      for (const key of [
        'ai.tab.chat',
        'ai.tab.analyze',
        'ai.tab.decompose',
        'ai.tab.estimate',
        'ai.tab.search',
        'ai.tab.configure',
        'ai.greeting',
        'ai.chatPlaceholder',
        'ai.send',
        'ai.label.projectId',
        'ai.placeholder.projectId',
        'ai.analyzeProject',
        'ai.label.taskId',
        'ai.placeholder.taskId',
        'ai.label.maxDepth',
        'ai.decomposeTask',
        'ai.label.taskTitle',
        'ai.placeholder.taskTitle',
        'ai.label.taskDescription',
        'ai.placeholder.taskDescription',
        'ai.label.tags',
        'ai.placeholder.tags',
        'ai.estimateTime',
        'ai.label.query',
        'ai.placeholder.query',
        'ai.label.limit',
        'ai.search',
        'ai.label.provider',
        'ai.label.apiKey',
        'ai.placeholder.apiKey',
        'ai.label.model',
        'ai.placeholder.model',
        'ai.configureAI',
      ]) {
        assert(html.includes(escapeHtml(ENGLISH[key])), `${key} is not in the page`);
      }
      // The texts the page shows while a request is on its way reach its script
      const script = html.slice(html.indexOf('<script nonce='));
      for (const key of [
        'ai.status.analyzing',
        'ai.status.decomposing',
        'ai.status.estimating',
        'ai.status.searching',
        'ai.status.configuring',
      ]) {
        assert(script.includes(JSON.stringify(ENGLISH[key])), `${key} is not in the script`);
      }
    });

    test('tells the open panel nothing until its webview listens', () => {
      provider.show('analyze');

      assert.deepStrictEqual(posted(), []);
    });

    test('shows the tab it was asked for once the webview listens', async () => {
      provider.show('analyze');

      await ready();

      assert.deepStrictEqual(posted(), [{ type: 'tab', tab: 'analyze' }]);
    });

    test('the tab asked for last is the one the webview gets', async () => {
      provider.show('search');
      provider.show('estimate');

      await ready();

      assert.deepStrictEqual(posted(), [{ type: 'tab', tab: 'estimate' }]);
    });

    test('reveals the open panel instead of opening another', () => {
      provider.show();
      provider.show('configure');

      assert.strictEqual(panel.reveal.callCount, 1);
      assert.strictEqual(vscode.window.createWebviewPanel.callCount, 1);
    });

    test('is visible while open; hide closes it, and the next show opens a new one', () => {
      assert.strictEqual(provider.isVisible(), false);

      provider.show();
      assert.strictEqual(provider.isVisible(), true);

      provider.hide();
      assert.strictEqual(panel.dispose.callCount, 1);
      assert.strictEqual(provider.isVisible(), false);

      provider.show();
      assert.strictEqual(vscode.window.createWebviewPanel.callCount, 2);
    });
  });

  suite('messages from the webview', () => {
    /** Sends a message as the webview would, on a panel that listens */
    async function receive(message) {
      provider.show();
      await ready();
      await panel.onMessage(message);
    }

    const CALLS = {
      configure: {
        payload: { provider: 'openrouter', apiKey: 'sk-123', model: 'gpt-4o-mini' },
        params: {
          action: 'configure',
          provider: 'openrouter',
          api_key: 'sk-123',
          model: 'gpt-4o-mini',
        },
      },
      'configure without a model': {
        type: 'configure',
        payload: { provider: 'anannas', apiKey: 'sk-1' },
        params: { action: 'configure', provider: 'anannas', api_key: 'sk-1' },
      },
      chat: {
        payload: { message: 'How are you? & why' },
        params: { action: 'chat', message: 'How are you? & why' },
        posted: 'chatResponse',
      },
      analyze: {
        payload: { projectId: 'p1' },
        params: { action: 'analyze', project_id: 'p1' },
      },
      'analyze without a project': {
        type: 'analyze',
        payload: {},
        params: { action: 'analyze' },
      },
      decompose: {
        payload: { taskId: 't1', maxDepth: 2 },
        params: { action: 'decompose', task_id: 't1', max_depth: 2 },
      },
      'decompose without a depth': {
        type: 'decompose',
        payload: { taskId: 't1' },
        params: { action: 'decompose', task_id: 't1' },
      },
      estimate: {
        payload: { title: 'T', description: 'D', tags: ['a', 'b c'] },
        params: { action: 'estimate', title: 'T', description: 'D', tags: ['a', 'b c'] },
      },
      search: {
        payload: { query: 'login form' },
        params: { action: 'search', query: 'login form' },
      },
      'search with a limit': {
        type: 'search',
        payload: { query: 'q', limit: 25 },
        params: { action: 'search', query: 'q', limit: 25 },
      },
    };

    for (const [name, call] of Object.entries(CALLS)) {
      test(`${name}: calls the AI tool and posts its answer back`, async () => {
        executeCommand.resolves(ANSWER);

        await receive({ type: call.type || name, payload: call.payload });

        assert.deepStrictEqual(executeCommand.args, [[...MCP_CALL, call.params]]);
        assert.deepStrictEqual(posted(), [
          { type: 'tab', tab: 'chat' },
          { type: call.posted || `${call.type || name}Result`, success: true, text: '✓ Done' },
        ]);
      });
    }

    test('joins the text items of an answer', async () => {
      executeCommand.resolves({
        content: [
          { type: 'text', text: 'First' },
          { type: 'image', data: '...' },
          { type: 'text', text: 'Second' },
        ],
      });

      await receive({ type: 'analyze', payload: {} });

      assert.strictEqual(posted()[1].text, 'First\nSecond');
    });

    test('posts a tool that refused back as a failure with its text', async () => {
      executeCommand.resolves({
        content: [{ type: 'text', text: 'AI not configured for this project.' }],
        isError: true,
      });

      await receive({ type: 'chat', payload: { message: 'hi' } });

      assert.deepStrictEqual(posted(), [
        { type: 'tab', tab: 'chat' },
        { type: 'chatResponse', success: false, text: 'AI not configured for this project.' },
      ]);
    });

    test('posts a failed call back with its message', async () => {
      executeCommand.rejects(new Error("command 'gorev.mcp.call' not found"));

      await receive({ type: 'chat', payload: { message: 'hi' } });

      assert.deepStrictEqual(posted(), [
        { type: 'tab', tab: 'chat' },
        { type: 'chatResponse', success: false, text: "command 'gorev.mcp.call' not found" },
      ]);
    });

    test('posts a rejection that is no error as an unknown error', async () => {
      executeCommand.callsFake(() => Promise.reject('down'));

      await receive({ type: 'search', payload: { query: 'q' } });

      assert.deepStrictEqual(posted(), [
        { type: 'tab', tab: 'chat' },
        { type: 'searchResult', success: false, text: ENGLISH['ai.unknownError'] },
      ]);
    });

    test('never posts the API key back to the page', async () => {
      executeCommand.resolves({
        content: [
          { type: 'text', text: '✓ AI configured for project p1\nProvider: openrouter\nModel: m' },
        ],
      });

      await receive({
        type: 'configure',
        payload: { provider: 'openrouter', apiKey: 'sk-secret' },
      });

      assert(!JSON.stringify(posted()).includes('sk-secret'));
    });

    test('ignores a message of a type it does not know', async () => {
      await receive({ type: 'teleport', payload: {} });

      assert(executeCommand.notCalled);
      assert.deepStrictEqual(posted(), [{ type: 'tab', tab: 'chat' }]);
    });

    suite('the status bar', () => {
      /** The answer of the status action for the project of the status bar */
      const statusAnswer = (configured) => ({
        content: [
          {
            type: 'text',
            text: configured
              ? 'Project: p1\nConfigured: yes\nProvider: anannas\nModel: anannas/claude'
              : 'Project: p1\nConfigured: no',
          },
        ],
      });
      const STATUS_CALL = [...MCP_CALL, { action: 'status', project_id: 'p1' }];
      const statusCalls = () =>
        executeCommand.args.filter(([, , params]) => params?.action === 'status');

      /** The status action answers the given results in turn, for the project of the status bar */
      function statusAnswers(...results) {
        const status = executeCommand.withArgs(
          'gorev.mcp.call',
          'gorev_ai',
          sinon.match({ action: 'status' })
        );
        results.forEach((result, call) => status.onCall(call).resolves(result));
      }

      /** The status bar with the project of the panel, which has no AI configuration */
      async function statusBarWithoutConfiguration() {
        statusAnswers(statusAnswer(false), statusAnswer(true));
        statusBar.update('p1');
        await TestHelper.settle();
        assert.strictEqual(statusBar.isAIConfigured(), false);
      }

      test('asks the server for the configuration once a provider was configured', async () => {
        await statusBarWithoutConfiguration();
        executeCommand.resolves({
          content: [
            {
              type: 'text',
              text: '✓ AI configured for project p1\nProvider: openrouter\nModel: m',
            },
          ],
        });

        await receive({ type: 'configure', payload: { provider: 'anannas', apiKey: 'sk-1' } });

        // What the server stores now, not what the configure action answered
        assert.strictEqual(statusBar.isAIConfigured(), true);
        assert.strictEqual(statusBar.getProviderInfo(), 'anannas: anannas/claude');
        assert.deepStrictEqual(statusCalls(), [STATUS_CALL, STATUS_CALL]);
      });

      test('shows what the status answers when the configure answer names no provider or model', async () => {
        await statusBarWithoutConfiguration();
        executeCommand.resolves({ content: [{ type: 'text', text: '✓ AI configured' }] });

        await receive({ type: 'configure', payload: { provider: 'openrouter', apiKey: 'sk-1' } });

        assert.strictEqual(statusBar.getProviderInfo(), 'anannas: anannas/claude');
        assert.strictEqual(statusCalls().length, 2);
      });

      test('asks nothing of the status bar when the configure action was refused', async () => {
        executeCommand.resolves({
          content: [{ type: 'text', text: 'api_key is required' }],
          isError: true,
        });

        await receive({ type: 'configure', payload: { provider: 'anannas' } });

        assert.deepStrictEqual(statusCalls(), []);
        assert.strictEqual(statusBar.isAIConfigured(), false);
      });

      test('asks nothing of the status bar from the other actions', async () => {
        executeCommand.resolves(ANSWER);

        await receive({ type: 'chat', payload: { message: 'hi' } });

        assert.deepStrictEqual(statusCalls(), []);
        assert.strictEqual(statusBar.isAIConfigured(), false);
      });
    });
  });

  suite('a request from a command', () => {
    test("waits for the webview to listen, shows the message of the chat as the user's, then runs it", async () => {
      executeCommand.resolves({ content: [{ type: 'text', text: 'Hello' }] });

      provider.show('chat', { type: 'chat', payload: { message: 'hi' } });
      assert(executeCommand.notCalled);

      await ready();

      assert.deepStrictEqual(executeCommand.args, [
        [...MCP_CALL, { action: 'chat', message: 'hi' }],
      ]);
      assert.deepStrictEqual(posted(), [
        { type: 'tab', tab: 'chat' },
        { type: 'chat', message: 'hi' },
        { type: 'chatResponse', success: true, text: 'Hello' },
      ]);
    });

    test('runs right away on a webview that listens', async () => {
      provider.show();
      await ready();
      executeCommand.resolves(ANSWER);

      provider.show('estimate', { type: 'estimate', payload: { title: 'T', description: '' } });
      await TestHelper.waitFor(() => posted().length === 3, 'the answer was not posted');

      assert.deepStrictEqual(executeCommand.args, [
        [...MCP_CALL, { action: 'estimate', title: 'T' }],
      ]);
      assert.deepStrictEqual(posted().slice(1), [
        { type: 'tab', tab: 'estimate' },
        { type: 'estimateResult', success: true, text: '✓ Done' },
      ]);
    });

    test('runs a queued request once, however often the webview says it listens', async () => {
      executeCommand.resolves(ANSWER);
      provider.show('search', { type: 'search', payload: { query: 'q' } });

      await ready();
      await ready();

      assert.strictEqual(executeCommand.callCount, 1);
    });

    test('forgets a request when the panel closes before the webview listens', async () => {
      provider.show('chat', { type: 'chat', payload: { message: 'hi' } });

      panel.didDispose();
      provider.show();
      await ready();

      assert(executeCommand.notCalled);
      assert.deepStrictEqual(posted(), [{ type: 'tab', tab: 'chat' }]);
    });
  });

  suite('closing', () => {
    test('forgets a closed panel and its listeners, and opens a new one next time', async () => {
      provider.show();

      panel.didDispose();
      provider.show();

      assert.strictEqual(vscode.window.createWebviewPanel.callCount, 2);
      assert(
        panel.listenerDisposables.slice(0, 2).every((disposable) => disposable.dispose.calledOnce)
      );
    });

    test('dispose closes the panel and disposes its listeners', async () => {
      provider.show();
      assert(panel.listenerDisposables.every((disposable) => disposable.dispose.notCalled));

      provider.dispose();

      assert.strictEqual(panel.dispose.callCount, 1);
      assert(panel.listenerDisposables.every((disposable) => disposable.dispose.calledOnce));
    });

    test('dispose is harmless with no panel', () => {
      provider.dispose();

      assert(vscode.window.createWebviewPanel.notCalled);
    });
  });

  suite('the script in a real webview', () => {
    let real;
    let received;

    /**
     * The page of the panel with a probe that reports what it shows and
     * does what a user would: it shares the vscode API the script acquired
     */
    function pageWithProbe() {
      provider.show();
      const html = panel.webview.html;
      provider.hide();
      const nonce = html.match(/<script nonce="([A-Za-z0-9]+)">/)[1];
      const probe = `<script nonce="${nonce}">
        window.addEventListener('message', (event) => {
          const text = (id) => document.getElementById(id).textContent;
          if (event.data.type === 'probe') {
            vscode.postMessage({
              type: 'probe',
              tab: document.querySelector('.tab.active').dataset.tab,
              chat: text('chatMessages'),
              boxes: Object.fromEntries(
                ['analyzeResult', 'decomposeResult', 'estimateResult', 'searchResult', 'configureResult']
                  .map((id) => [id, text(id)])
              ),
              failures: [...document.querySelectorAll('.error')].map((node) => node.textContent),
            });
          }
          if (event.data.type === 'act') {
            for (const [id, value] of Object.entries(event.data.inputs || {})) {
              document.getElementById(id).value = value;
            }
            document.querySelector('[data-tab="' + event.data.tab + '"]').click();
            document.getElementById(event.data.click).click();
          }
        });
      </script>`;
      return html.replace('</body>', `${probe}</body>`);
    }

    setup(async () => {
      real = createWebviewPanel('gorev.aiPanel.probe', 'AI panel', vscode.ViewColumn.One, {
        enableScripts: true,
        retainContextWhenHidden: true,
      });
      received = [];
      real.webview.onDidReceiveMessage((message) => received.push(message));
      real.webview.html = pageWithProbe();
      await TestHelper.waitFor(
        () => received.some((message) => message.type === 'ready'),
        'the script never said it listens'
      );
    });

    teardown(() => {
      real.dispose();
    });

    /** Ask the page what it shows */
    async function probe() {
      const before = received.length;
      await real.webview.postMessage({ type: 'probe' });
      await TestHelper.waitFor(() => received.length > before, 'the probe was not answered');
      return received[received.length - 1];
    }

    /** Let the user fill the inputs of a tab and click its button */
    async function act(tab, inputs, click) {
      const before = received.length;
      await real.webview.postMessage({ type: 'act', tab, inputs, click });
      await TestHelper.waitFor(() => received.length > before, 'the page asked for nothing');
      return received.slice(before).filter((message) => message.type !== 'probe')[0];
    }

    test('greets in the language of the window', async () => {
      const state = await probe();

      assert.strictEqual(state.tab, 'chat');
      assert(state.chat.includes(ENGLISH['ai.greeting']));
      assert.deepStrictEqual(state.failures, []);
    });

    test('shows the tab the extension names', async () => {
      await real.webview.postMessage({ type: 'tab', tab: 'search' });

      assert.strictEqual((await probe()).tab, 'search');
    });

    test('shows the message of the user and the answer of the chat', async () => {
      await real.webview.postMessage({ type: 'chat', message: 'hi' });
      await real.webview.postMessage({ type: 'chatResponse', success: true, text: 'Hello' });
      await real.webview.postMessage({ type: 'chatResponse', success: false, text: 'down' });

      const state = await probe();
      assert(state.chat.includes('hi'));
      assert(state.chat.includes('Hello'));
      assert.deepStrictEqual(state.failures, ['down']);
    });

    test('shows the answer of an action under its tab, a failure in red', async () => {
      await real.webview.postMessage({ type: 'tab', tab: 'analyze' });
      await real.webview.postMessage({ type: 'analyzeResult', success: true, text: 'Risk: low' });
      await real.webview.postMessage({ type: 'searchResult', success: false, text: 'no provider' });

      const state = await probe();
      assert.strictEqual(state.boxes.analyzeResult, 'Risk: low');
      assert(state.boxes.searchResult.includes('no provider'));
      assert.deepStrictEqual(state.failures, ['no provider']);
    });

    test('asks for the chat with the message typed, and clears the input', async () => {
      const message = await act('chat', { chatInput: '  hello there  ' }, 'sendButton');

      assert.deepStrictEqual(message, { type: 'chat', payload: { message: 'hello there' } });
      assert((await probe()).chat.includes('hello there'));
    });

    test('asks for the other actions with what the user entered, as the tool takes it', async () => {
      assert.deepStrictEqual(await act('analyze', { analyzeProjectId: 'p1' }, 'analyzeButton'), {
        type: 'analyze',
        payload: { projectId: 'p1' },
      });
      assert.deepStrictEqual(
        await act(
          'decompose',
          { decomposeTaskId: 't1', decomposeMaxDepth: '2' },
          'decomposeButton'
        ),
        { type: 'decompose', payload: { taskId: 't1', maxDepth: 2 } }
      );
      assert.deepStrictEqual(
        await act(
          'estimate',
          { estimateTitle: 'T', estimateDescription: ' D ', estimateTags: 'a, b c,' },
          'estimateButton'
        ),
        { type: 'estimate', payload: { title: 'T', description: 'D', tags: ['a', 'b c'] } }
      );
      assert.deepStrictEqual(
        await act('search', { searchQuery: 'q', searchLimit: '' }, 'searchButton'),
        { type: 'search', payload: { query: 'q' } }
      );
      assert.deepStrictEqual(
        await act('configure', { configApiKey: ' sk-1 ' }, 'configureButton'),
        { type: 'configure', payload: { provider: 'openrouter', apiKey: ' sk-1 ', model: '' } }
      );
    });

    test('says what it is doing while a request is on its way', async () => {
      await act('search', { searchQuery: 'q' }, 'searchButton');

      assert.strictEqual((await probe()).boxes.searchResult, ENGLISH['ai.status.searching']);
    });
  });
});
