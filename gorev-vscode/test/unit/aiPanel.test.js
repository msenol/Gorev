const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { createFakeWebviewPanel } = require('../utils/fakeWebviewPanel');

const { AIPanelProvider } = require('../../dist/panels/aiPanel');

const EXTENSION_URI = vscode.Uri.file('/extensions/gorev');
const NOT_CONFIGURED =
  'AI is not configured. Use the gorev_ai tool with action=configure to set up AI for this project.';
const CONFIGURE_NOW = 'Configure Now';
const MCP_CALL = ['gorev.mcp.call', 'gorev_ai'];

suite('AIPanelProvider Test Suite', () => {
  let helper;
  let sandbox;
  let panel;
  let executeCommand;
  let provider;
  let hostInstance;

  const posted = () => panel.webview.postMessage.args.map(([message]) => message);

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    // The activation of the test host created the one instance there is; the
    // tests get their own and hand the host's back afterwards
    hostInstance = AIPanelProvider.instance;
    AIPanelProvider.instance = undefined;
    helper.setupCommonStubs();
    executeCommand = helper.stubExecuteCommand();
    // The panel chains what the user answers to its messages
    helper.stubs.showInformationMessage.resolves();
    panel = createFakeWebviewPanel(sandbox);
    provider = AIPanelProvider.getInstance(EXTENSION_URI, helper.createMockContext());
  });

  teardown(() => {
    provider.dispose();
    AIPanelProvider.instance = hostInstance;
    helper.cleanup();
  });

  suite('instance', () => {
    test('is the same for every caller', () => {
      assert.strictEqual(AIPanelProvider.getInstance(EXTENSION_URI, {}), provider);
    });
  });

  suite('show', () => {
    test('asks to configure instead of opening a panel when AI is not configured', async () => {
      await provider.show(false);

      assert(vscode.window.createWebviewPanel.notCalled);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [NOT_CONFIGURED, CONFIGURE_NOW],
      ]);
    });

    test('opens the configuration when the user asks for it', async () => {
      helper.stubs.showInformationMessage.resolves(CONFIGURE_NOW);

      await provider.show(false);

      assert.deepStrictEqual(executeCommand.args, [['gorev.ai.configure']]);
    });

    test('opens nothing when the message is dismissed', async () => {
      helper.stubs.showInformationMessage.resolves(undefined);

      await provider.show(false);

      assert(executeCommand.notCalled);
      assert(vscode.window.createWebviewPanel.notCalled);
    });

    test('opens the assistant beside the editor, with scripts and its own resources', async () => {
      await provider.show(true);

      const [viewType, title, column, options] = vscode.window.createWebviewPanel.firstCall.args;
      assert.strictEqual(viewType, 'gorev.aiPanel');
      assert.strictEqual(title, 'Gorev AI Assistant');
      assert.strictEqual(column, vscode.ViewColumn.Beside);
      assert.deepStrictEqual(options, {
        enableScripts: true,
        retainContextWhenHidden: true,
        localResourceRoots: [
          vscode.Uri.joinPath(EXTENSION_URI, 'media'),
          vscode.Uri.joinPath(EXTENSION_URI, 'dist'),
        ],
      });
      const [, nonce] = panel.webview.html.match(/<script nonce="([A-Za-z0-9]+)">/);
      assert(panel.webview.html.includes(`script-src 'nonce-${nonce}' 'unsafe-inline';`));
      assert(panel.webview.html.includes('<title>Gorev AI Assistant</title>'));
      assert(panel.webview.html.includes('acquireVsCodeApi()'));
      for (const tab of ['chat', 'analyze', 'decompose', 'estimate', 'search', 'configure']) {
        assert(panel.webview.html.includes(`switchTab('${tab}')`), `no ${tab} tab`);
      }
    });

    test('reveals the open panel instead of opening another', async () => {
      await provider.show(true);
      await provider.show(true);

      assert.strictEqual(panel.reveal.callCount, 1);
      assert.strictEqual(vscode.window.createWebviewPanel.callCount, 1);
    });
  });

  suite('messages from the webview', () => {
    /** Sends a message as the webview would, once the panel is open */
    async function receive(message) {
      await provider.show(true);
      await panel.onMessage(message);
    }

    const CALLS = {
      configure: {
        payload: { provider: 'openrouter', apiKey: 'sk-123', model: 'gpt-4o-mini' },
        args: 'action=configure provider=openrouter api_key=sk-123 model=gpt-4o-mini',
      },
      'configure without a model': {
        type: 'configure',
        payload: { provider: 'anthropic', apiKey: 'sk-1' },
        args: 'action=configure provider=anthropic api_key=sk-1 model=',
      },
      chat: {
        payload: { message: 'How are you? & why' },
        args: `action=chat message=${encodeURIComponent('How are you? & why')}`,
        posted: 'chatResponse',
      },
      analyze: {
        payload: { projectId: 'p1', projectName: 'Web', taskCount: 3 },
        args: 'action=analyze project_id=p1',
      },
      'analyze without a project': {
        type: 'analyze',
        payload: {},
        args: 'action=analyze project_id=',
      },
      decompose: {
        payload: { taskId: 't1', title: 'Build it', description: 'Do it well' },
        args: 'action=decompose&task_id=t1&title=Build+it&description=Do+it+well&max_depth=3',
      },
      'decompose with a depth': {
        type: 'decompose',
        payload: { taskId: 't1', title: 'B', description: 'D', maxDepth: 2 },
        args: 'action=decompose&task_id=t1&title=B&description=D&max_depth=2',
      },
      estimate: {
        payload: { taskId: 't1', title: 'T', description: 'D', tags: ['a', 'b c'] },
        args: 'action=estimate&task_id=t1&title=T&description=D&tags=a%2Cb+c',
      },
      search: {
        payload: { query: 'login form' },
        args: `action=search query=${encodeURIComponent('login form')} limit=10`,
      },
      'search with a limit': {
        type: 'search',
        payload: { query: 'q', limit: 25 },
        args: 'action=search query=q limit=25',
      },
    };

    for (const [name, call] of Object.entries(CALLS)) {
      test(`${name}: calls the AI tool and posts its answer back`, async () => {
        executeCommand.resolves({ answer: 42 });

        await receive({ type: call.type || name, payload: call.payload });

        assert.deepStrictEqual(executeCommand.args, [[...MCP_CALL, call.args]]);
        assert.deepStrictEqual(posted(), [
          {
            type: call.posted || `${call.type || name}Result`,
            success: true,
            result: { answer: 42 },
          },
        ]);
      });
    }

    test('posts a failed call back with its message', async () => {
      executeCommand.rejects(new Error("command 'gorev.mcp.call' not found"));

      await receive({ type: 'chat', payload: { message: 'hi' } });

      assert.deepStrictEqual(posted(), [
        {
          type: 'chatResponse',
          success: false,
          error: "command 'gorev.mcp.call' not found",
        },
      ]);
    });

    test('posts a rejection that is no error as an unknown error', async () => {
      executeCommand.callsFake(() => Promise.reject('down'));

      await receive({ type: 'search', payload: { query: 'q' } });

      assert.deepStrictEqual(posted(), [
        { type: 'searchResult', success: false, error: 'Unknown error' },
      ]);
    });

    test('ignores a message of a type it does not know', async () => {
      await receive({ type: 'teleport', payload: {} });

      assert(executeCommand.notCalled);
      assert.deepStrictEqual(posted(), []);
    });
  });

  suite('closing', () => {
    test('forgets a closed panel and its listeners, and opens a new one next time', async () => {
      await provider.show(true);

      panel.didDispose();
      await provider.show(true);

      assert.strictEqual(vscode.window.createWebviewPanel.callCount, 2);
      assert(
        panel.listenerDisposables.slice(0, 2).every((disposable) => disposable.dispose.calledOnce)
      );
    });

    test('dispose closes the panel and disposes its listeners', async () => {
      await provider.show(true);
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
});
