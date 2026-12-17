const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const ENGLISH = TestHelper.ENGLISH;

const { registerDebugCommands } = require('../../dist/commands/debugCommands');

suite('DebugCommands Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let providers;
  let statusBars;
  let progress;
  let commands;
  let context;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();
    helper.stubExecuteCommand();
    progress = helper.stubProgress();

    ({ client, mockAxios } = helper.createMockAPIClient());

    commands = helper.captureCommands();
    statusBars = helper.fakeStatusBarItems();
    providers = helper.fakeProviders();
    context = helper.createMockContext();
    registerDebugCommands(context, client, providers);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('registration', () => {
    test('registers the test data commands, marks the debug mode and shows it in the status bar', () => {
      assert.deepStrictEqual(
        [...commands.keys()].sort(),
        ['gorev.debug.clearTestData', 'gorev.debug.seedTestData'].sort()
      );
      assert.deepStrictEqual(helper.stubs.executeCommand.args, [['setContext', 'debugMode', true]]);
      assert.strictEqual(statusBars.length, 1);
      assert.strictEqual(statusBars[0].text, ENGLISH['debug.modeLabel']);
      assert.strictEqual(statusBars[0].tooltip, ENGLISH['debug.modeTooltip']);
      assert.strictEqual(statusBars[0].command, 'gorev.debug.seedTestData');
      assert(statusBars[0].show.calledOnce);
      assert.strictEqual(context.subscriptions.length, 3);
    });
  });

  suite('seedTestData', () => {
    test('creates nothing when the seeding is declined and still refreshes the trees', async () => {
      helper.stubs.showInformationMessage.onFirstCall().resolves(ENGLISH['testData.no']);

      await commands.get('gorev.debug.seedTestData')();

      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['testData.confirmSeed'], ENGLISH['testData.yesCreate'], ENGLISH['testData.no']],
      ]);
      assert.strictEqual(mockAxios.history.get.length, 0);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
      assert(providers.projeTreeProvider.refresh.calledOnce);
      assert(providers.templateTreeProvider.refresh.calledOnce);
    });

    test('starts the seeding when it is confirmed and lets the seeder report a failure', async () => {
      mockAxios.onGet('/templates').reply(500, { error: true, message: 'down' });
      helper.stubs.showInformationMessage.onFirstCall().resolves(ENGLISH['testData.yesCreate']);

      await commands.get('gorev.debug.seedTestData')();

      assert.deepStrictEqual(
        mockAxios.history.get.map((request) => request.url),
        ['/templates']
      );
      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [
          ENGLISH['testData.failed'].replace(
            '{0}',
            'Failed to fetch templates. Make sure the server is running.'
          ),
        ],
      ]);
    });
  });

  suite('clearTestData', () => {
    test('clears nothing when the clearing is declined', async () => {
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['testData.no']);

      await commands.get('gorev.debug.clearTestData')();

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [ENGLISH['testData.confirmClear'], ENGLISH['testData.yesDelete'], ENGLISH['testData.no']],
      ]);
      assert.strictEqual(mockAxios.history.get.length, 0);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
      assert(providers.templateTreeProvider.refresh.calledOnce);
    });

    test('deletes every task of the server when the clearing is confirmed', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(200, {
        success: true,
        data: [TestHelper.apiTask({ id: 'a1' }), TestHelper.apiTask({ id: 'b2' })],
      });
      mockAxios.onDelete(/\/tasks\/[ab][12]$/).reply(200, { success: true });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['testData.yesDelete']);

      await commands.get('gorev.debug.clearTestData')();

      assert.deepStrictEqual(
        mockAxios.history.delete.map((request) => request.url),
        ['/tasks/a1', '/tasks/b2']
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['testData.cleared']],
      ]);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
      assert(providers.projeTreeProvider.refresh.calledOnce);
    });
  });
});
