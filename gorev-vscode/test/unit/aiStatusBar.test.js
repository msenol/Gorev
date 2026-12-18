const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const { AIStatusBar } = require('../../dist/statusbar/aiStatusBar');

const UNKNOWN_TEXT = '$(robot) Gorev AI';
const UNKNOWN_TOOLTIP = TestHelper.ENGLISH['ai.statusUnknown'];
const CONFIGURED = TestHelper.ENGLISH['ai.statusConfigured'];

suite('AIStatusBar Test Suite', () => {
  let helper;
  let sandbox;
  let items;
  let hostInstances;

  const item = () => items[0];

  /** A fresh status bar, the first one any test creates */
  function createStatusBar() {
    return AIStatusBar.getInstance();
  }

  /** What the item shows for a provider, with or without a model */
  function shown(providerInfo) {
    return {
      text: `$(robot) ${providerInfo}`,
      tooltip: CONFIGURED.replace('{0}', providerInfo),
    };
  }

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    // The activation of the test host created the one instance there is; the
    // tests get their own and hand the host's back afterwards
    hostInstances = AIStatusBar.instance;
    AIStatusBar.instance = undefined;
    items = helper.fakeStatusBarItems();
  });

  teardown(() => {
    AIStatusBar.instance = hostInstances;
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

      assert.strictEqual(AIStatusBar.getInstance(), first);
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
      createStatusBar().dispose();

      assert.strictEqual(item().dispose.callCount, 1);
    });
  });

  suite('states', () => {
    test('starts as unknown, asking nothing: the server does not report a provider', () => {
      const statusBar = createStatusBar();

      assert.strictEqual(item().text, UNKNOWN_TEXT);
      assert.strictEqual(item().tooltip, UNKNOWN_TOOLTIP);
      assert.strictEqual(item().color, undefined);
      assert.strictEqual(statusBar.isAIConfigured(), false);
      assert.strictEqual(statusBar.getProviderInfo(), '');
    });

    test('shows the provider and the model as they are, once one was configured', () => {
      const statusBar = createStatusBar();

      statusBar.setConfigured('openrouter', 'openai/gpt-4o-mini');

      assert.strictEqual(item().text, shown('openrouter: openai/gpt-4o-mini').text);
      assert.strictEqual(item().tooltip, shown('openrouter: openai/gpt-4o-mini').tooltip);
      assert(item().color instanceof vscode.ThemeColor);
      assert.strictEqual(item().color.id, 'terminal.ansiGreen');
      assert.strictEqual(statusBar.isAIConfigured(), true);
      assert.strictEqual(statusBar.getProviderInfo(), 'openrouter: openai/gpt-4o-mini');
    });

    test('shows the provider alone when the model is not known', () => {
      const statusBar = createStatusBar();

      statusBar.setConfigured('anannas');

      assert.strictEqual(item().text, '$(robot) anannas');
      assert.strictEqual(item().tooltip, CONFIGURED.replace('{0}', 'anannas'));
      assert.strictEqual(statusBar.getProviderInfo(), 'anannas');
    });

    test('tells the last provider configured', () => {
      const statusBar = createStatusBar();
      statusBar.setConfigured('openrouter', 'gpt-4o-mini');

      statusBar.setConfigured('anannas', 'anannas/claude-sonnet-4');

      assert.strictEqual(statusBar.getProviderInfo(), 'anannas: anannas/claude-sonnet-4');
      assert.strictEqual(item().text, '$(robot) anannas: anannas/claude-sonnet-4');
    });

    test('starts over as unknown when the active project changes', () => {
      const statusBar = createStatusBar();
      statusBar.update('p1');
      statusBar.setConfigured('openrouter', 'gpt-4o-mini');

      // The same project again changes nothing
      statusBar.update('p1');
      assert.strictEqual(statusBar.isAIConfigured(), true);

      statusBar.update('p2');
      assert.strictEqual(item().text, UNKNOWN_TEXT);
      assert.strictEqual(item().tooltip, UNKNOWN_TOOLTIP);
      assert.strictEqual(item().color, undefined);
      assert.strictEqual(statusBar.isAIConfigured(), false);
      assert.strictEqual(statusBar.getProviderInfo(), '');
    });

    test('keeps what it knows when the same project is given again, or none', () => {
      const statusBar = createStatusBar();
      statusBar.update('p1');
      statusBar.setConfigured('openrouter', 'gpt-4o-mini');

      statusBar.update('p1');
      statusBar.update();

      assert.strictEqual(statusBar.isAIConfigured(), true);
      assert.strictEqual(item().text, '$(robot) openrouter: gpt-4o-mini');
    });
  });
});
