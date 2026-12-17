const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const { AIStatusBar } = require('../../dist/statusbar/aiStatusBar');

const NOT_CONFIGURED_TEXT = '$(robot) Gorev AI';
const NOT_CONFIGURED_TOOLTIP = 'AI is not configured for this project. Click to configure.';
const MCP_CONFIGURE_CALL = ['gorev.mcp.call', 'gorev_ai', 'action=configure'];

suite('AIStatusBar Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let items;
  let executeCommand;
  let hostInstance;

  const item = () => items[0];

  /** A fresh status bar for the client, the first one any test creates */
  function createStatusBar() {
    return AIStatusBar.getInstance(client);
  }

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    // The activation of the test host created the one instance there is; the
    // tests get their own and hand the host's back afterwards
    hostInstance = AIStatusBar.instance;
    AIStatusBar.instance = undefined;
    ({ client } = helper.createMockAPIClient());
    items = helper.fakeStatusBarItems();
    executeCommand = helper.stubExecuteCommand();
  });

  teardown(() => {
    AIStatusBar.instance = hostInstance;
    helper.cleanup();
  });

  suite('the item', () => {
    test('is one item on the right, under its own name, that clicks the AI panel command', () => {
      createStatusBar();

      assert.strictEqual(items.length, 1);
      const [id, alignment, priority] = vscode.window.createStatusBarItem.firstCall.args;
      assert.strictEqual(id, 'gorev.aiStatus');
      assert.strictEqual(alignment, vscode.StatusBarAlignment.Right);
      assert.strictEqual(priority, 100);
      assert.strictEqual(item().name, 'Gorev AI Status');
      assert.strictEqual(item().command, 'gorev.ai.togglePanel');
    });

    test('is the same instance for every caller', () => {
      const first = createStatusBar();
      const second = AIStatusBar.getInstance({});

      assert.strictEqual(second, first);
      assert.strictEqual(items.length, 1);
    });

    test('shows and hides through the item', () => {
      const statusBar = createStatusBar();

      statusBar.show();
      statusBar.hide();

      assert.strictEqual(item().show.callCount, 1);
      assert.strictEqual(item().hide.callCount, 1);
    });

    test('dispose disposes the item', () => {
      const statusBar = createStatusBar();

      statusBar.dispose();

      assert.strictEqual(item().dispose.callCount, 1);
    });
  });

  suite('states', () => {
    test('starts as not configured without asking anything', () => {
      const statusBar = createStatusBar();

      assert.strictEqual(item().text, NOT_CONFIGURED_TEXT);
      assert.strictEqual(item().tooltip, NOT_CONFIGURED_TOOLTIP);
      assert.strictEqual(item().color, undefined);
      assert.strictEqual(statusBar.isAIConfigured(), false);
      assert.strictEqual(statusBar.getProviderInfo(), '');
      assert(executeCommand.notCalled);
    });

    test('asks the AI tool about the project and shows the provider and model', async () => {
      const statusBar = createStatusBar();
      executeCommand.resolves({
        success: true,
        provider: 'openrouter',
        model: 'openai/gpt-4o-mini',
      });

      await statusBar.update('p1');

      assert.deepStrictEqual(executeCommand.args, [MCP_CONFIGURE_CALL]);
      assert.strictEqual(item().text, '$(robot) OR: gpt-4o-mini');
      assert.strictEqual(item().tooltip, 'AI configured: OR: gpt-4o-mini\nClick to open AI panel');
      assert(item().color instanceof vscode.ThemeColor);
      assert.strictEqual(item().color.id, 'terminal.ansiGreen');
      assert.strictEqual(statusBar.isAIConfigured(), true);
      assert.strictEqual(statusBar.getProviderInfo(), 'OR: gpt-4o-mini');
    });

    test('shortens the provider to two letters and the model to its last part', async () => {
      const statusBar = createStatusBar();
      const shown = {};
      for (const [provider, model] of [
        ['anannas', 'anannas/claude-sonnet-4'],
        ['anthropic', 'claude-sonnet-4-20250514'],
        ['Azure', 'gpt-4o'],
        ['x', 'a/b/c'],
        ['openrouter', undefined],
      ]) {
        executeCommand.resolves({ success: true, provider, model });
        await statusBar.update(`project of ${provider}`);
        shown[provider] = statusBar.getProviderInfo();
      }

      assert.deepStrictEqual(shown, {
        anannas: 'AN: claude-sonnet-4',
        anthropic: 'AN: claude-sonnet-4', // the first 15 characters of the model
        Azure: 'AZ: gpt-4o',
        x: 'X: c',
        openrouter: 'OR: unknown',
      });
    });

    test('is not configured when the tool reports a failure', async () => {
      const statusBar = createStatusBar();
      executeCommand
        .onFirstCall()
        .resolves({ success: true, provider: 'anthropic', model: 'haiku' });
      await statusBar.update('p1');
      executeCommand.onSecondCall().resolves({ success: false, error: 'no key' });

      await statusBar.update('p1');

      assert.strictEqual(item().text, NOT_CONFIGURED_TEXT);
      assert.strictEqual(item().tooltip, NOT_CONFIGURED_TOOLTIP);
      assert.strictEqual(item().color, undefined);
      assert.strictEqual(statusBar.isAIConfigured(), false);
    });

    test('is not configured when the tool cannot be called', async () => {
      const statusBar = createStatusBar();
      executeCommand.rejects(new Error("command 'gorev.mcp.call' not found"));

      await statusBar.update('p1');

      assert.strictEqual(item().text, NOT_CONFIGURED_TEXT);
      assert.strictEqual(statusBar.isAIConfigured(), false);
      assert.strictEqual(statusBar.getProviderInfo(), '');
    });

    test('is not configured when the tool answers nothing', async () => {
      const statusBar = createStatusBar();

      await statusBar.update('p1');

      assert.strictEqual(statusBar.isAIConfigured(), false);
      assert.strictEqual(item().text, NOT_CONFIGURED_TEXT);
    });

    test('asks about the project it was last given when update has no id', async () => {
      const statusBar = createStatusBar();
      executeCommand.resolves({ success: true, provider: 'openrouter', model: 'm' });
      await statusBar.update('p1');

      await statusBar.update();

      assert.strictEqual(executeCommand.callCount, 2);
      assert(executeCommand.alwaysCalledWith(...MCP_CONFIGURE_CALL));
    });

    test('asks nothing when update has no id and no project was given before', async () => {
      const statusBar = createStatusBar();

      await statusBar.update();

      assert(executeCommand.notCalled);
      assert.strictEqual(item().text, NOT_CONFIGURED_TEXT);
    });
  });
});
