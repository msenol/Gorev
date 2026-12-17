const assert = require('assert');
const path = require('path');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const { initializeL10n, t } = require('../../dist/utils/l10n');
const { COMMANDS } = require('../../dist/utils/constants');
const { registerInlineEditCommands } = require('../../dist/commands/inlineEditCommands');
const { GorevTreeItem } = require('../../dist/providers/gorevTreeProvider');

function treeItem(id = 't1', baslik = 'Release notes') {
  return new GorevTreeItem({
    id,
    baslik,
    durum: 'beklemede',
    oncelik: 'orta',
    proje_id: 'p1',
    son_tarih: '2026-06-30',
  });
}

function puts(mockAxios) {
  return mockAxios.history.put.map((request) => [request.url, JSON.parse(request.data)]);
}

suite('InlineEditCommands Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let providers;
  let tree;
  let commands;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();
    helper.stubExecuteCommand();

    ({ client, mockAxios } = helper.createMockAPIClient());
    await initializeL10n({ extensionPath: path.resolve(__dirname, '../..') });

    commands = helper.captureCommands();
    providers = helper.fakeProviders();
    tree = providers.gorevTreeProvider;
    registerInlineEditCommands(helper.createMockContext(), client, providers);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('registration', () => {
    test('registers the inline edit commands', () => {
      assert.deepStrictEqual(
        [...commands.keys()].sort(),
        [
          COMMANDS.EDIT_TASK_TITLE,
          COMMANDS.QUICK_STATUS_CHANGE,
          COMMANDS.QUICK_PRIORITY_CHANGE,
          COMMANDS.QUICK_DATE_CHANGE,
          COMMANDS.DETAILED_EDIT,
        ].sort()
      );
    });
  });

  suite('editTaskTitle', () => {
    test('saves the new title and refreshes the tree', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });
      helper.stubs.showInputBox.onFirstCall().resolves('New title');

      await commands.get(COMMANDS.EDIT_TASK_TITLE)(treeItem());

      assert.strictEqual(helper.stubs.showInputBox.firstCall.args[0].value, 'Release notes');
      assert.deepStrictEqual(puts(mockAxios), [['/tasks/t1', { baslik: 'New title' }]]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('inlineEdit.taskTitleUpdated')],
      ]);
      assert(tree.refresh.calledOnce);
    });

    test('saves nothing when the title is not changed', async () => {
      helper.stubs.showInputBox.onFirstCall().resolves('Release notes');

      await commands.get(COMMANDS.EDIT_TASK_TITLE)(treeItem());

      assert.strictEqual(mockAxios.history.put.length, 0);
      assert(helper.stubs.showInformationMessage.notCalled);
      assert(tree.refresh.calledOnce);
    });

    test('saves nothing when the input is dismissed', async () => {
      helper.stubs.showInputBox.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.EDIT_TASK_TITLE)(treeItem());

      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('edits the single selected task when no item is given', async () => {
      mockAxios.onPut('/tasks/t9').reply(200, { success: true });
      tree.getSelectedTasks.returns([{ id: 't9', baslik: 'Selected' }]);
      helper.stubs.showInputBox.onFirstCall().resolves('Renamed');

      await commands.get(COMMANDS.EDIT_TASK_TITLE)();

      assert.deepStrictEqual(puts(mockAxios), [['/tasks/t9', { baslik: 'Renamed' }]]);
    });

    for (const [selected, name] of [
      [[], 'none'],
      [[{ id: 'a' }, { id: 'b' }], 'two'],
    ]) {
      test(`asks to select a task when ${name} is selected and no item is given`, async () => {
        tree.getSelectedTasks.returns(selected);

        await commands.get(COMMANDS.EDIT_TASK_TITLE)();

        assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
          [t('inlineEdit.selectTaskToEdit')],
        ]);
        assert(helper.stubs.showInputBox.notCalled);
        assert(tree.refresh.notCalled);
      });
    }
  });

  suite('quickStatusChange', () => {
    test('saves the chosen status and refreshes both trees', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });
      helper.stubs.showQuickPick.onFirstCall().resolves({ value: 'tamamlandi' });

      await commands.get(COMMANDS.QUICK_STATUS_CHANGE)(treeItem());

      assert.deepStrictEqual(puts(mockAxios), [['/tasks/t1', { durum: 'tamamlandi' }]]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('inlineEdit.taskStatusUpdated')],
      ]);
      assert.deepStrictEqual(helper.stubs.executeCommand.args, [['gorev.refreshTasks']]);
      assert(tree.refresh.calledOnce);
      assert(providers.projeTreeProvider.refresh.calledOnce);
    });

    test('refreshes the two trees at the same time', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });
      helper.stubs.showQuickPick.onFirstCall().resolves({ value: 'tamamlandi' });
      let finishTaskTree;
      tree.refresh.returns(
        new Promise((resolve) => {
          finishTaskTree = resolve;
        })
      );

      const changing = commands.get(COMMANDS.QUICK_STATUS_CHANGE)(treeItem());
      await TestHelper.settle();

      // The project tree does not wait for the task tree to finish
      assert(tree.refresh.calledOnce);
      assert(providers.projeTreeProvider.refresh.calledOnce);

      finishTaskTree();
      await changing;
    });

    test('refreshes both trees when the pick is dismissed', async () => {
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.QUICK_STATUS_CHANGE)(treeItem());

      assert.strictEqual(mockAxios.history.put.length, 0);
      assert(tree.refresh.calledOnce);
      assert(providers.projeTreeProvider.refresh.calledOnce);
    });
  });

  suite('quickPriorityChange', () => {
    test('saves the chosen priority and refreshes the tree', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });
      helper.stubs.showQuickPick.onFirstCall().resolves({ value: 'yuksek' });

      await commands.get(COMMANDS.QUICK_PRIORITY_CHANGE)(treeItem());

      assert.deepStrictEqual(puts(mockAxios), [['/tasks/t1', { oncelik: 'yuksek' }]]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('inlineEdit.taskPriorityUpdated')],
      ]);
      assert(tree.refresh.calledOnce);
    });
  });

  suite('quickDateChange', () => {
    test('saves the entered due date and refreshes the tree', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });
      helper.stubs.showInputBox.onFirstCall().resolves('2026-07-01');

      await commands.get(COMMANDS.QUICK_DATE_CHANGE)(treeItem());

      assert.strictEqual(helper.stubs.showInputBox.firstCall.args[0].value, '2026-06-30');
      assert.deepStrictEqual(puts(mockAxios), [['/tasks/t1', { son_tarih: '2026-07-01' }]]);
      assert(tree.refresh.calledOnce);
    });
  });

  suite('detailedEdit', () => {
    test('edits the title when that is chosen', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });
      helper.stubs.showQuickPick.onFirstCall().resolves({ label: 'Title', action: 'title' });
      helper.stubs.showInputBox.onFirstCall().resolves('New title');

      await commands.get(COMMANDS.DETAILED_EDIT)(treeItem());

      assert.deepStrictEqual(puts(mockAxios), [['/tasks/t1', { baslik: 'New title' }]]);
      assert(tree.refresh.calledOnce);
    });

    test('refreshes the tree when nothing is chosen', async () => {
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.DETAILED_EDIT)(treeItem());

      assert.strictEqual(mockAxios.history.put.length, 0);
      assert(tree.refresh.calledOnce);
    });
  });

  suite('without a task', () => {
    for (const commandId of [
      COMMANDS.QUICK_STATUS_CHANGE,
      COMMANDS.QUICK_PRIORITY_CHANGE,
      COMMANDS.QUICK_DATE_CHANGE,
      COMMANDS.DETAILED_EDIT,
    ]) {
      test(`${commandId} asks to select a task`, async () => {
        await commands.get(commandId)();

        assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
          [t('inlineEdit.selectTask')],
        ]);
        assert(helper.stubs.showQuickPick.notCalled);
        assert(helper.stubs.showInputBox.notCalled);
        assert(tree.refresh.notCalled);
      });
    }
  });
});
