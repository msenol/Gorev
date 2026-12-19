const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const { AIStatusBar } = require('../../dist/statusbar/aiStatusBar');
const { Logger } = require('../../dist/utils/logger');

const ENGLISH = TestHelper.ENGLISH;
const UNKNOWN_TEXT = '$(robot) Gorev AI';
/** The call the item makes for a project: the status action of the AI tool */
const statusCall = (projectId) => [
  'gorev.mcp.call',
  'gorev_ai',
  { action: 'status', project_id: projectId },
];

/** The answer of the status action: the lines the server writes, the same in every language */
function answer(project, configured, provider, model) {
  return {
    content: [
      {
        type: 'text',
        text: configured
          ? `Project: ${project}\nConfigured: yes\nProvider: ${provider}\nModel: ${model}`
          : `Project: ${project}\nConfigured: no`,
      },
    ],
  };
}

suite('AIStatusBar Test Suite', () => {
  let helper;
  let sandbox;
  let items;
  let executeCommand;
  let hostInstances;

  const item = () => items[0];
  const statusBar = () => AIStatusBar.getInstance();
  const statusCalls = () => executeCommand.args.filter(([command]) => command === 'gorev.mcp.call');
  /** Let the call the item made answer */
  const settle = () => TestHelper.settle();

  /** A fresh status bar, the first one any test creates */
  function createStatusBar() {
    return AIStatusBar.getInstance();
  }

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    // The activation of the test host created the one instance there are; the
    // tests get their own and hand the host's back afterwards
    hostInstances = AIStatusBar.instance;
    AIStatusBar.instance = undefined;
    items = helper.fakeStatusBarItems();
    executeCommand = helper.stubExecuteCommand();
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
      const bar = createStatusBar();

      bar.show();
      bar.hide();

      assert.strictEqual(item().show.callCount, 1);
      assert.strictEqual(item().hide.callCount, 1);
    });

    test('dispose disposes the item', () => {
      createStatusBar().dispose();

      assert.strictEqual(item().dispose.callCount, 1);
    });
  });

  suite('states', () => {
    test('knows nothing about any project at first and asks nothing', () => {
      createStatusBar();

      assert.strictEqual(item().text, UNKNOWN_TEXT);
      assert.strictEqual(item().tooltip, ENGLISH['ai.statusUnknown']);
      assert.strictEqual(item().color, undefined);
      assert.strictEqual(statusBar().isAIConfigured(), false);
      assert.strictEqual(statusBar().getProviderInfo(), '');
      assert(executeCommand.notCalled);
    });

    test('asks the server about the project it is given, and shows the provider and the model it has', async () => {
      executeCommand.resolves(answer('p1', true, 'openrouter', 'openai/gpt-4o-mini'));

      statusBar().update('p1');
      await settle();

      assert.deepStrictEqual(statusCalls(), [statusCall('p1')]);
      const providerInfo = 'openrouter: openai/gpt-4o-mini';
      assert.strictEqual(item().text, `$(robot) ${providerInfo}`);
      assert.strictEqual(
        item().tooltip,
        ENGLISH['ai.statusConfigured'].replace('{0}', providerInfo)
      );
      assert(item().color instanceof vscode.ThemeColor);
      assert.strictEqual(item().color.id, 'terminal.ansiGreen');
      assert.strictEqual(statusBar().isAIConfigured(), true);
      assert.strictEqual(statusBar().getProviderInfo(), providerInfo);
    });

    test('shows that AI is not configured when the project has no configuration', async () => {
      executeCommand.resolves(answer('p1', false));

      statusBar().update('p1');
      await settle();

      assert.strictEqual(item().text, `$(robot) ${ENGLISH['ai.statusNotConfigured']}`);
      assert.strictEqual(item().tooltip, ENGLISH['ai.statusNotConfiguredTooltip']);
      assert.strictEqual(item().color, undefined);
      assert.strictEqual(statusBar().isAIConfigured(), false);
      assert.strictEqual(statusBar().getProviderInfo(), '');
    });

    test('asks once for a project, however often the same one is given again', async () => {
      executeCommand.resolves(answer('p1', false));

      statusBar().update('p1');
      await settle();
      statusBar().update('p1');
      await settle();

      assert.strictEqual(statusCalls().length, 1);
    });

    test('asks again for the same project while no answer came', async () => {
      executeCommand.rejects(new Error('down'));

      statusBar().update('p1');
      await settle();
      statusBar().update('p1');
      await settle();

      assert.strictEqual(statusCalls().length, 2);
    });

    test('asks the server once for a project while its answer is on its way', async () => {
      let answerArrives;
      executeCommand.returns(
        new Promise((resolve) => {
          answerArrives = () => resolve(answer('p1', false));
        })
      );

      statusBar().update('p1');
      statusBar().update('p1');
      statusBar().update('p1');
      await settle();

      assert.strictEqual(statusCalls().length, 1);

      answerArrives();
      await settle();
      assert.strictEqual(statusBar().isAIConfigured(), false);
      statusBar().update('p1');
      await settle();
      assert.strictEqual(statusCalls().length, 1);
    });

    test('asks about a new project while the answer about the old one is on its way', async () => {
      let firstAnswerArrives;
      executeCommand.onFirstCall().returns(
        new Promise((resolve) => {
          firstAnswerArrives = () => resolve(answer('p1', true, 'openrouter', 'gpt-4o-mini'));
        })
      );
      executeCommand.onSecondCall().resolves(answer('p2', false));

      statusBar().update('p1');
      statusBar().update('p2');
      await settle();

      assert.deepStrictEqual(statusCalls(), [statusCall('p1'), statusCall('p2')]);
      assert.strictEqual(statusBar().isAIConfigured(), false);

      firstAnswerArrives();
      await settle();
      assert.strictEqual(statusBar().isAIConfigured(), false);
    });

    test('tells the provider of the project it shows', async () => {
      executeCommand.resolves(answer('p1', true, 'openrouter', 'gpt-4o-mini'));
      statusBar().update('p1');
      await settle();
      executeCommand.resolves(answer('p2', true, 'anannas', 'anannas/claude-sonnet-4'));

      statusBar().update('p2');
      await settle();

      assert.deepStrictEqual(statusCalls(), [statusCall('p1'), statusCall('p2')]);
      assert.strictEqual(statusBar().getProviderInfo(), 'anannas: anannas/claude-sonnet-4');
      assert.strictEqual(item().text, '$(robot) anannas: anannas/claude-sonnet-4');
    });

    test('starts over as unknown when the active project changes, before the answer comes', async () => {
      let answerP2;
      executeCommand.onFirstCall().resolves(answer('p1', true, 'openrouter', 'gpt-4o-mini'));
      executeCommand.onSecondCall().returns(new Promise((resolve) => (answerP2 = resolve)));
      statusBar().update('p1');
      await settle();

      statusBar().update('p2');

      assert.strictEqual(item().text, UNKNOWN_TEXT);
      assert.strictEqual(item().tooltip, ENGLISH['ai.statusUnknown']);
      assert.strictEqual(item().color, undefined);
      assert.strictEqual(statusBar().isAIConfigured(), false);
      assert.strictEqual(statusBar().getProviderInfo(), '');

      answerP2(answer('p2', false));
      await settle();
      assert.strictEqual(item().text, `$(robot) ${ENGLISH['ai.statusNotConfigured']}`);
    });

    test('drops an answer that arrives after the project changed', async () => {
      let answerP1;
      executeCommand.onFirstCall().returns(new Promise((resolve) => (answerP1 = resolve)));
      executeCommand.onSecondCall().resolves(answer('p2', false));
      statusBar().update('p1');
      statusBar().update('p2');
      await settle();

      answerP1(answer('p1', true, 'openrouter', 'gpt-4o-mini'));
      await settle();

      assert.strictEqual(item().text, `$(robot) ${ENGLISH['ai.statusNotConfigured']}`);
      assert.strictEqual(statusBar().getProviderInfo(), '');
    });

    test('says that no project is active, and asks nothing, when the active project is cleared', async () => {
      executeCommand.resolves(answer('p1', true, 'openrouter', 'gpt-4o-mini'));
      statusBar().update('p1');
      await settle();

      statusBar().update(null);
      await statusBar().refresh();
      await settle();

      assert.strictEqual(item().text, UNKNOWN_TEXT);
      assert.strictEqual(item().tooltip, ENGLISH['ai.statusNoProject']);
      assert.strictEqual(item().color, undefined);
      assert.strictEqual(statusBar().isAIConfigured(), false);
      assert.strictEqual(statusCalls().length, 1, 'nothing is asked once no project is active');
    });

    test('asks nothing when no project was ever given', async () => {
      await statusBar().refresh();

      assert(executeCommand.notCalled);
    });
  });

  suite('a failed call', () => {
    let warn;

    /** What the item logged for the one call that failed */
    function logged() {
      assert.strictEqual(warn.callCount, 1);
      assert.strictEqual(warn.firstCall.args[0], '[Extension] Failed to read the AI status:');
      return warn.firstCall.args[1];
    }

    setup(() => {
      warn = sandbox.stub(Logger, 'warn');
    });

    test('leaves the item as it was when the call rejects, and logs the error', async () => {
      executeCommand.resolves(answer('p1', true, 'openrouter', 'openai/gpt-4o-mini'));
      statusBar().update('p1');
      await settle();
      const failure = new Error("command 'gorev.mcp.call' not found");
      executeCommand.rejects(failure);

      await statusBar().refresh();

      assert.strictEqual(statusBar().getProviderInfo(), 'openrouter: openai/gpt-4o-mini');
      assert.strictEqual(item().text, '$(robot) openrouter: openai/gpt-4o-mini');
      assert.strictEqual(logged(), failure);
    });

    test('leaves the item as it was when the tool refuses, and logs what it said', async () => {
      executeCommand.onCall(0).resolves(answer('p1', false));
      statusBar().update('p1');
      await settle();
      executeCommand.onCall(1).resolves({
        content: [{ type: 'text', text: 'proje_id not specified and no active project set' }],
        isError: true,
      });

      await statusBar().refresh();

      assert.strictEqual(item().text, `$(robot) ${ENGLISH['ai.statusNotConfigured']}`);
      assert.strictEqual(statusBar().isAIConfigured(), false);
      assert.strictEqual(
        logged().message,
        'The AI tool reported no status: proje_id not specified and no active project set'
      );
    });

    test('leaves the item as it was when the answer is no status, and logs it', async () => {
      executeCommand.resolves({ content: [{ type: 'text', text: '✓ Done' }] });

      statusBar().update('p1');
      await settle();

      assert.strictEqual(item().text, UNKNOWN_TEXT);
      assert.strictEqual(statusBar().isAIConfigured(), false);
      assert.strictEqual(logged().message, 'The AI tool reported no status: ✓ Done');
    });
  });
});
