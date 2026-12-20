const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { InlineEditProvider } = require('../../dist/providers/inlineEditProvider');

const ENGLISH = TestHelper.ENGLISH;

const TASK = {
  id: 't1',
  baslik: 'Write the release notes',
  aciklama: '',
  durum: 'beklemede',
  oncelik: 'orta',
};

suite('InlineEditProvider Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let stubs;
  let provider;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    ({ client, mockAxios } = helper.createMockAPIClient());
    stubs = helper.setupCommonStubs();
    helper.stubExecuteCommand();
    provider = new InlineEditProvider(client);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('startEdit', () => {
    test('does nothing for an item without a task', async () => {
      await provider.startEdit({});

      assert(stubs.showInputBox.notCalled);
      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('asks for a title pre-filled with the current one and saves the change', async () => {
      stubs.showInputBox.resolves('New title');
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await provider.startEdit({ task: TASK });

      const options = stubs.showInputBox.firstCall.args[0];
      assert.strictEqual(options.value, TASK.baslik);
      assert.strictEqual(options.prompt, ENGLISH['inlineEdit.editTaskTitle']);
      assert.strictEqual(options.validateInput('  '), ENGLISH['inlineEdit.taskTitleEmpty']);
      assert.strictEqual(
        options.validateInput('x'.repeat(201)),
        ENGLISH['inlineEdit.taskTitleTooLong']
      );
      assert.strictEqual(options.validateInput('Fine'), null);
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { baslik: 'New title' });
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(ENGLISH['inlineEdit.taskTitleUpdated'])
      );
    });

    test('keeps the title when the box is dismissed or unchanged', async () => {
      stubs.showInputBox.resolves(undefined);
      await provider.startEdit({ task: TASK });
      stubs.showInputBox.resolves(TASK.baslik);
      await provider.startEdit({ task: TASK });

      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('shows the error when the update fails', async () => {
      stubs.showInputBox.resolves('New title');
      mockAxios.onPut('/tasks/t1').reply(500, { error: true, message: 'database is locked' });

      await provider.startEdit({ task: TASK });

      assert(
        stubs.showErrorMessage.calledOnceWithExactly(
          ENGLISH['inlineEdit.updateFailed'].replace(
            '{0}',
            'API Error 500 at /tasks/t1: database is locked'
          )
        )
      );
    });
  });

  suite('quickStatusChange', () => {
    test('offers the statuses, marks the current one and saves the choice', async () => {
      stubs.showQuickPick.resolves({ value: 'devam_ediyor' });
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await provider.quickStatusChange(TASK);

      const [items, options] = stubs.showQuickPick.firstCall.args;
      assert.deepStrictEqual(
        items.map((item) => item.value),
        ['beklemede', 'devam_ediyor', 'tamamlandi']
      );
      assert.strictEqual(items[0].description, ENGLISH['inlineEdit.currentStatus']);
      assert.strictEqual(items[1].description, '');
      assert.strictEqual(
        options.title,
        ENGLISH['inlineEdit.changeStatusFor'].replace('{0}', TASK.baslik)
      );
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { durum: 'devam_ediyor' });
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(ENGLISH['inlineEdit.taskStatusUpdated'])
      );
      assert(vscode.commands.executeCommand.calledOnceWithExactly('gorev.refreshTasks'));
    });

    test('does nothing when the picker is dismissed or the status is unchanged', async () => {
      stubs.showQuickPick.resolves(undefined);
      await provider.quickStatusChange(TASK);
      stubs.showQuickPick.resolves({ value: 'beklemede' });
      await provider.quickStatusChange(TASK);

      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('shows the error when the update fails', async () => {
      stubs.showQuickPick.resolves({ value: 'tamamlandi' });
      mockAxios.onPut('/tasks/t1').reply(400, { error: true, message: 'blocked by a dependency' });

      await provider.quickStatusChange(TASK);

      assert(
        stubs.showErrorMessage.calledOnceWithExactly(
          ENGLISH['inlineEdit.statusUpdateFailed'].replace(
            '{0}',
            'API Error 400 at /tasks/t1: blocked by a dependency'
          )
        )
      );
      assert(vscode.commands.executeCommand.notCalled);
    });
  });

  suite('quickPriorityChange', () => {
    test('saves the chosen priority', async () => {
      stubs.showQuickPick.resolves({ value: 'yuksek' });
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await provider.quickPriorityChange(TASK);

      const [items] = stubs.showQuickPick.firstCall.args;
      assert.deepStrictEqual(
        items.map((item) => item.value),
        ['yuksek', 'orta', 'dusuk']
      );
      assert.strictEqual(items[1].description, ENGLISH['inlineEdit.currentPriority']);
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { oncelik: 'yuksek' });
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(
          ENGLISH['inlineEdit.taskPriorityUpdated']
        )
      );
    });

    test('does nothing when the picker is dismissed', async () => {
      stubs.showQuickPick.resolves(undefined);

      await provider.quickPriorityChange(TASK);

      assert.strictEqual(mockAxios.history.put.length, 0);
    });
  });

  suite('quickDateChange', () => {
    test('validates the date and saves it', async () => {
      stubs.showInputBox.resolves('2026-12-31');
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await provider.quickDateChange(TASK);

      const options = stubs.showInputBox.firstCall.args[0];
      assert.strictEqual(options.value, '');
      assert.strictEqual(options.validateInput(''), null);
      assert.strictEqual(
        options.validateInput('31/12/2026'),
        ENGLISH['inlineEdit.invalidDateFormat']
      );
      assert.strictEqual(options.validateInput('2026-13-40'), ENGLISH['inlineEdit.invalidDate']);
      assert.strictEqual(options.validateInput('2026-12-31'), null);
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { son_tarih: '2026-12-31' });
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(ENGLISH['inlineEdit.dueDateUpdated'])
      );
    });

    test('clears the due date when the box is emptied', async () => {
      stubs.showInputBox.resolves('');
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await provider.quickDateChange({ ...TASK, son_tarih: '2026-01-01' });

      assert(stubs.showInputBox.firstCall.args[0].value === '2026-01-01');
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { son_tarih: '' });
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(ENGLISH['inlineEdit.dueDateRemoved'])
      );
    });

    test('does nothing when the date is dismissed or unchanged', async () => {
      stubs.showInputBox.resolves(undefined);
      await provider.quickDateChange({ ...TASK, son_tarih: '2026-01-01' });
      stubs.showInputBox.resolves('2026-01-01');
      await provider.quickDateChange({ ...TASK, son_tarih: '2026-01-01' });

      assert.strictEqual(mockAxios.history.put.length, 0);
    });
  });

  suite('showDetailedEdit', () => {
    test('runs the chosen edit', async () => {
      stubs.showQuickPick.onFirstCall().resolves({ action: 'status' });
      stubs.showQuickPick.onSecondCall().resolves({ value: 'devam_ediyor' });
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await provider.showDetailedEdit(TASK);

      assert.deepStrictEqual(
        stubs.showQuickPick.firstCall.args[0].map((option) => option.action),
        ['title', 'description', 'status', 'priority', 'dueDate', 'tags']
      );
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { durum: 'devam_ediyor' });
    });

    test('asks for the tags with examples as the placeholder and validates them', async () => {
      stubs.showQuickPick.onFirstCall().resolves({ action: 'tags' });
      stubs.showInputBox.resolves(undefined);

      await provider.showDetailedEdit({ ...TASK, etiketler: [{ id: 'a', isim: 'api' }] });

      const options = stubs.showInputBox.firstCall.args[0];
      assert.strictEqual(options.prompt, ENGLISH['inlineEdit.editTagsPrompt']);
      assert.strictEqual(options.placeHolder, ENGLISH['inlineEdit.tagsPlaceholder']);
      assert.strictEqual(options.value, 'api');
      assert.strictEqual(options.validateInput('bug, frontend'), null);
      assert.strictEqual(options.validateInput('a b'), ENGLISH['inlineEdit.tagsInvalidChars']);
      assert.strictEqual(options.validateInput('x'.repeat(51)), ENGLISH['inlineEdit.tagsTooLong']);
    });

    test('edits the description when asked to', async () => {
      stubs.showQuickPick.onFirstCall().resolves({ action: 'description' });
      stubs.showInputBox.resolves('A longer description');
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await provider.showDetailedEdit(TASK);

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], {
        aciklama: 'A longer description',
      });
    });

    test('edits the title when asked to', async () => {
      stubs.showQuickPick.onFirstCall().resolves({ action: 'title' });
      stubs.showInputBox.resolves('New title');
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await provider.showDetailedEdit(TASK);

      assert.strictEqual(stubs.showInputBox.firstCall.args[0].value, TASK.baslik);
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { baslik: 'New title' });
    });

    test('validates the tags but does not save them yet', async () => {
      stubs.showQuickPick.onFirstCall().resolves({ action: 'tags' });
      stubs.showInputBox.resolves('ui, not allowed');

      await provider.showDetailedEdit({ ...TASK, etiketler: [{ id: '1', isim: 'ui' }] });

      const options = stubs.showInputBox.firstCall.args[0];
      assert.strictEqual(options.value, 'ui');
      assert.strictEqual(options.validateInput('ui, backend'), null);
      assert.strictEqual(
        options.validateInput('ui, not allowed'),
        ENGLISH['inlineEdit.tagsInvalidChars']
      );
      assert.strictEqual(mockAxios.history.put.length, 0);
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(
          ENGLISH['inlineEdit.tagsFeatureComingSoon']
        )
      );
    });

    test('does nothing when the menu is dismissed', async () => {
      stubs.showQuickPick.onFirstCall().resolves(undefined);

      await provider.showDetailedEdit(TASK);

      assert.strictEqual(mockAxios.history.put.length, 0);
    });
  });
});
