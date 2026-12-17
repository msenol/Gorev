const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const ENGLISH = TestHelper.ENGLISH;

const { COMMANDS } = require('../../dist/utils/constants');
const { registerProjeCommands } = require('../../dist/commands/projeCommands');
const { RefreshManager, RefreshTarget } = require('../../dist/managers/refreshManager');
const { ProjeTreeItem } = require('../../dist/providers/projeTreeProvider');

const WEB = { id: 'p1', name: 'Web', definition: 'Site', task_count: 3 };
const API = { id: 'p2', name: 'API', definition: '', task_count: 0 };

function projectItem(project, isActive = false) {
  return new ProjeTreeItem(
    {
      id: project.id,
      isim: project.name,
      tanim: project.definition,
      gorev_sayisi: project.task_count,
    },
    isActive
  );
}

suite('ProjeCommands Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let providers;
  let commands;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();

    ({ client, mockAxios } = helper.createMockAPIClient());

    commands = helper.captureCommands();
    providers = helper.fakeProviders();
    registerProjeCommands(helper.createMockContext(), client, providers);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('registration', () => {
    test('registers the project commands', () => {
      assert.deepStrictEqual(
        [...commands.keys()].sort(),
        [COMMANDS.CREATE_PROJECT, COMMANDS.SET_ACTIVE_PROJECT, COMMANDS.REFRESH_PROJECTS].sort()
      );
    });
  });

  suite('createProject', () => {
    test('asks for a name that is not blank', async () => {
      helper.stubs.showInputBox.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.CREATE_PROJECT)();

      const options = helper.stubs.showInputBox.firstCall.args[0];
      assert.strictEqual(options.prompt, ENGLISH['project.namePrompt']);
      assert.strictEqual(options.validateInput('  '), ENGLISH['project.nameRequired']);
      assert.strictEqual(options.validateInput('Web'), null);
      assert.strictEqual(mockAxios.history.post.length, 0);
    });

    test('creates the project and refreshes the project tree', async () => {
      mockAxios.onPost('/projects').reply(200, { success: true, data: WEB });
      helper.stubs.showInputBox.onFirstCall().resolves('Web');
      helper.stubs.showInputBox.onSecondCall().resolves('The site');

      await commands.get(COMMANDS.CREATE_PROJECT)();

      assert.deepStrictEqual(
        mockAxios.history.post.map((request) => [request.url, JSON.parse(request.data)]),
        [['/projects', { isim: 'Web', tanim: 'The site' }]]
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['project.createdSuccess']],
      ]);
      assert(providers.projeTreeProvider.refresh.calledOnce);
    });

    test('creates the project without a description when none is given', async () => {
      mockAxios.onPost('/projects').reply(200, { success: true, data: WEB });
      helper.stubs.showInputBox.onFirstCall().resolves('Web');
      helper.stubs.showInputBox.onSecondCall().resolves(undefined);

      await commands.get(COMMANDS.CREATE_PROJECT)();

      assert.strictEqual(JSON.parse(mockAxios.history.post[0].data).tanim, '');
    });

    test('shows the error of the server', async () => {
      mockAxios.onPost('/projects').reply(409, { error: true, message: 'exists' });
      helper.stubs.showInputBox.onFirstCall().resolves('Web');
      helper.stubs.showInputBox.onSecondCall().resolves(undefined);

      await commands.get(COMMANDS.CREATE_PROJECT)();

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['project.createFailed'].replace('{0}', 'exists')],
      ]);
      assert(providers.projeTreeProvider.refresh.notCalled);
    });
  });

  suite('setActiveProject', () => {
    test('activates the project of the item and refreshes both trees', async () => {
      mockAxios.onPut('/projects/p1/activate').reply(200, { success: true, data: WEB });

      await commands.get(COMMANDS.SET_ACTIVE_PROJECT)(projectItem(WEB));

      assert.deepStrictEqual(
        mockAxios.history.put.map((r) => r.url),
        ['/projects/p1/activate']
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['project.nowActive'].replace('{0}', 'Web')],
      ]);
      assert(providers.projeTreeProvider.refresh.calledOnce);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
      assert(providers.statusBarManager.update.calledOnce);
    });

    test('offers to deactivate the project that is already active', async () => {
      mockAxios.onDelete('/active-project').reply(200, { success: true });
      helper.stubs.showQuickPick.onFirstCall().resolves(ENGLISH['project.deactivateOption']);

      await commands.get(COMMANDS.SET_ACTIVE_PROJECT)(projectItem(WEB, true));

      assert.deepStrictEqual(helper.stubs.showQuickPick.args, [
        [
          [ENGLISH['project.deactivateOption'], ENGLISH['project.cancelOption']],
          { placeHolder: ENGLISH['project.alreadyActivePrompt'] },
        ],
      ]);
      assert.deepStrictEqual(
        mockAxios.history.delete.map((r) => r.url),
        ['/active-project']
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['project.deactivated']],
      ]);
    });

    test('keeps the active project when the offer is cancelled', async () => {
      helper.stubs.showQuickPick.onFirstCall().resolves(ENGLISH['project.cancelOption']);

      await commands.get(COMMANDS.SET_ACTIVE_PROJECT)(projectItem(WEB, true));

      assert.strictEqual(mockAxios.history.put.length, 0);
      assert.strictEqual(mockAxios.history.delete.length, 0);
      assert(helper.stubs.showInformationMessage.notCalled);
    });

    test('offers the projects of the server when no item is given', async () => {
      mockAxios.onGet('/projects').reply(200, { success: true, data: [WEB, API] });
      mockAxios.onPut('/projects/p2/activate').reply(200, { success: true, data: API });
      helper.stubs.showQuickPick.onFirstCall().callsFake((items) => Promise.resolve(items[1]));

      await commands.get(COMMANDS.SET_ACTIVE_PROJECT)();

      const [items, options] = helper.stubs.showQuickPick.firstCall.args;
      assert.deepStrictEqual(
        items.map((item) => [item.label, item.description, item.detail]),
        [
          ['Web', ENGLISH['project.taskCount'].replace('{0}', '3'), undefined],
          ['API', ENGLISH['project.taskCount'].replace('{0}', '0'), undefined],
        ]
      );
      assert.strictEqual(options.placeHolder, ENGLISH['project.selectToActivate']);
      assert.deepStrictEqual(
        mockAxios.history.put.map((r) => r.url),
        ['/projects/p2/activate']
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['project.nowActive'].replace('{0}', 'API')],
      ]);
    });

    test('warns when the server has no project', async () => {
      mockAxios.onGet('/projects').reply(200, { success: true, data: [] });

      await commands.get(COMMANDS.SET_ACTIVE_PROJECT)();

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [ENGLISH['project.noProjectsFound']],
      ]);
      assert(helper.stubs.showQuickPick.notCalled);
    });

    test('keeps the active project when the pick is dismissed', async () => {
      mockAxios.onGet('/projects').reply(200, { success: true, data: [WEB] });
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.SET_ACTIVE_PROJECT)();

      assert.strictEqual(mockAxios.history.put.length, 0);
      assert(providers.projeTreeProvider.refresh.notCalled);
    });

    test('shows the error of the server', async () => {
      mockAxios.onPut('/projects/p1/activate').reply(500, { error: true, message: 'locked' });

      await commands.get(COMMANDS.SET_ACTIVE_PROJECT)(projectItem(WEB));

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['project.updateActiveFailed'].replace('{0}', 'locked')],
      ]);
      assert(providers.projeTreeProvider.refresh.notCalled);
    });
  });

  suite('refreshProjects', () => {
    let provider;

    setup(() => {
      provider = {
        refresh: sandbox.stub().resolves(),
        getName: () => 'test projects',
        supportsTarget: (target) => target === RefreshTarget.PROJECTS,
      };
      RefreshManager.getInstance().registerProvider([RefreshTarget.PROJECTS], provider);
    });

    teardown(() => {
      RefreshManager.getInstance().unregisterProvider(provider);
    });

    test('refreshes the project providers through the refresh manager', async () => {
      await commands.get(COMMANDS.REFRESH_PROJECTS)();

      assert(provider.refresh.calledOnce);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['project.refreshed']],
      ]);
    });
  });
});
