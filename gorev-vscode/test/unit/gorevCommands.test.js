const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const ENGLISH = TestHelper.ENGLISH;
const { createFakeWebviewPanel } = require('../utils/fakeWebviewPanel');

const { COMMANDS } = require('../../dist/utils/constants');
const { registerGorevCommands } = require('../../dist/commands/gorevCommands');
const { TaskDetailPanel } = require('../../dist/ui/taskDetailPanel');
const { GorevTreeItem } = require('../../dist/providers/gorevTreeProvider');

const TASK = TestHelper.apiTask('t1', { title: 'Release notes', project_id: 'p1' });
const OTHER_PROJECT_TASK = TestHelper.apiTask('t2', {
  title: 'Other project',
  project_id: 'p2',
});
const SAME_PROJECT_TASK = TestHelper.apiTask('t3', { title: 'Same project', project_id: 'p1' });
const COMPLETED_TASK = TestHelper.apiTask('t4', {
  title: 'Done already',
  project_id: 'p1',
  status: 'tamamlandi',
});

/** The tree item of a task the server sent, in the shape of the model */
function treeItem(apiTask = TASK) {
  const { id, title, project_id, status } = apiTask;
  return new GorevTreeItem(
    TestHelper.gorev(id, { baslik: title, proje_id: project_id, durum: status })
  );
}

suite('GorevCommands Test Suite', () => {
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
    helper.stubExecuteCommand();

    ({ client, mockAxios } = helper.createMockAPIClient());

    commands = helper.captureCommands();
    providers = helper.fakeProviders();
    registerGorevCommands(helper.createMockContext(), client, providers);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('registration', () => {
    test('registers the task commands', () => {
      assert.deepStrictEqual(
        [...commands.keys()].sort(),
        [
          COMMANDS.CREATE_TASK,
          COMMANDS.QUICK_CREATE_TASK,
          COMMANDS.REFRESH_TASKS,
          COMMANDS.SHOW_TASK_DETAIL,
          COMMANDS.UPDATE_TASK_STATUS,
          COMMANDS.DELETE_TASK,
          COMMANDS.CREATE_SUBTASK,
          COMMANDS.CHANGE_PARENT,
          COMMANDS.REMOVE_PARENT,
          COMMANDS.ADD_DEPENDENCY,
        ].sort()
      );
    });

    test('creating a task opens the template wizard, quickly or not', async () => {
      await commands.get(COMMANDS.CREATE_TASK)();
      await commands.get(COMMANDS.QUICK_CREATE_TASK)();

      assert.deepStrictEqual(
        helper.stubs.executeCommand.args.map(([command]) => command),
        [COMMANDS.OPEN_TEMPLATE_WIZARD, COMMANDS.QUICK_CREATE_FROM_TEMPLATE]
      );
    });
  });

  suite('refreshing', () => {
    test('refreshes the task tree', async () => {
      providers.gorevTreeProvider.refresh.rejects(new Error('offline'));

      await commands.get(COMMANDS.REFRESH_TASKS)();

      assert(providers.gorevTreeProvider.refresh.calledOnce);
      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['error.refreshTasks'].replace('{0}', 'Error: offline')],
      ]);
    });
  });

  suite('showing details', () => {
    let panel;

    setup(() => {
      panel = createFakeWebviewPanel(sandbox);
      mockAxios.onGet('/tasks/t1').reply(200, { success: true, data: TASK });
      mockAxios
        .onGet('/tasks/t1/hierarchy')
        .reply(200, { success: true, data: { gorev: TASK, parent_tasks: [] } });
      mockAxios.onGet('/tasks/t1/dependencies').reply(200, { success: true, data: [] });
    });

    teardown(() => {
      panel.didDispose?.();
    });

    test('opens the detail panel of the task and loads it', async () => {
      await commands.get(COMMANDS.SHOW_TASK_DETAIL)(treeItem());

      assert.strictEqual(
        vscode.window.createWebviewPanel.firstCall.args[1],
        ENGLISH['taskDetail.taskTitle'].replace('{0}', 'Release notes')
      );
      assert.strictEqual(TestHelper.sent(mockAxios, 'get', '/tasks/t1').length, 1);
    });

    test('leaves a failing load to the panel to report', async () => {
      mockAxios.onGet('/tasks/t1').reply(500, { error: true, message: 'boom' });

      await commands.get(COMMANDS.SHOW_TASK_DETAIL)(treeItem());

      // The panel reports the failure itself; the command has nothing to add
      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['taskDetail.loadFailed']],
      ]);
      assert.strictEqual(panel.webview.html, '');
    });
  });

  suite('updating the status', () => {
    test('sends the chosen status to the server and refreshes the tree', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true, data: TASK });
      helper.stubs.showQuickPick.onFirstCall().resolves({ value: 'devam_ediyor' });

      await commands.get(COMMANDS.UPDATE_TASK_STATUS)(treeItem());

      assert.deepStrictEqual(
        TestHelper.sent(mockAxios, 'put', '/tasks/t1').map(([, body]) => body),
        [{ durum: 'devam_ediyor' }]
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['success.taskStatusUpdated']],
      ]);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
    });

    test('keeps the status when the pick is dismissed', async () => {
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.UPDATE_TASK_STATUS)(treeItem());

      assert.strictEqual(mockAxios.history.put.length, 0);
      assert(helper.stubs.showInformationMessage.notCalled);
      assert(providers.gorevTreeProvider.refresh.notCalled);
    });

    test('shows the error of the server', async () => {
      mockAxios.onPut('/tasks/t1').reply(500, { error: true, message: 'cannot update' });
      helper.stubs.showQuickPick.onFirstCall().resolves({ value: 'tamamlandi' });

      await commands.get(COMMANDS.UPDATE_TASK_STATUS)(treeItem());

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['error.updateTaskStatus'].replace('{0}', 'cannot update')],
      ]);
      assert(providers.gorevTreeProvider.refresh.notCalled);
    });
  });

  suite('deleting', () => {
    test('asks for confirmation before deleting', async () => {
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['confirm.no']);

      await commands.get(COMMANDS.DELETE_TASK)(treeItem());

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [
          ENGLISH['confirm.deleteTask'].replace('{0}', 'Release notes'),
          ENGLISH['confirm.yes'],
          ENGLISH['confirm.no'],
        ],
      ]);
      assert.strictEqual(mockAxios.history.delete.length, 0);
    });

    test('deletes a confirmed task and refreshes the tree', async () => {
      mockAxios.onDelete('/tasks/t1').reply(200, { success: true });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['confirm.yes']);

      await commands.get(COMMANDS.DELETE_TASK)(treeItem());

      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'delete'), ['/tasks/t1']);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['success.taskDeleted']],
      ]);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
    });

    test('shows the error of the server', async () => {
      mockAxios.onDelete('/tasks/t1').reply(500, { error: true, message: 'has subtasks' });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['confirm.yes']);

      await commands.get(COMMANDS.DELETE_TASK)(treeItem());

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['error.deleteTask'].replace('{0}', 'has subtasks')],
      ]);
    });
  });

  suite('creating a subtask', () => {
    test('asks for a title that is not blank', async () => {
      const command = commands.get(COMMANDS.CREATE_SUBTASK);
      helper.stubs.showInputBox.onFirstCall().resolves(undefined);

      await command(treeItem());

      const options = helper.stubs.showInputBox.firstCall.args[0];
      assert.strictEqual(options.prompt, ENGLISH['input.subtaskTitle']);
      assert.strictEqual(options.validateInput('  '), ENGLISH['validation.subtaskTitleRequired']);
      assert.strictEqual(options.validateInput('Title'), null);
      assert.strictEqual(mockAxios.history.post.length, 0);
    });

    test('creates the subtask under the task and refreshes the tree', async () => {
      mockAxios.onPost('/tasks/t1/subtasks').reply(200, { success: true, data: TASK });
      helper.stubs.showInputBox.onFirstCall().resolves('Draft the notes');
      helper.stubs.showInputBox.onSecondCall().resolves('First pass');
      helper.stubs.showQuickPick.onFirstCall().resolves({ value: 'yuksek' });

      await commands.get(COMMANDS.CREATE_SUBTASK)(treeItem());

      assert.deepStrictEqual(
        TestHelper.sent(mockAxios, 'post', '/tasks/t1/subtasks').map(([, body]) => body),
        [{ title: 'Draft the notes', description: 'First pass', priority: 'yuksek' }]
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['success.subtaskCreated']],
      ]);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
    });

    test('creates the subtask without a description when none is given', async () => {
      mockAxios.onPost('/tasks/t1/subtasks').reply(200, { success: true, data: TASK });
      helper.stubs.showInputBox.onFirstCall().resolves('Draft the notes');
      helper.stubs.showInputBox.onSecondCall().resolves(undefined);
      helper.stubs.showQuickPick.onFirstCall().resolves({ value: 'orta' });

      await commands.get(COMMANDS.CREATE_SUBTASK)(treeItem());

      assert.strictEqual(
        TestHelper.sent(mockAxios, 'post', '/tasks/t1/subtasks').map(([, body]) => body)[0]
          .description,
        ''
      );
    });

    test('creates nothing when no priority is picked', async () => {
      helper.stubs.showInputBox.onFirstCall().resolves('Draft the notes');
      helper.stubs.showInputBox.onSecondCall().resolves(undefined);
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.CREATE_SUBTASK)(treeItem());

      assert.strictEqual(mockAxios.history.post.length, 0);
    });
  });

  suite('changing the parent', () => {
    const allTasks = [TASK, OTHER_PROJECT_TASK, SAME_PROJECT_TASK];

    function offerParents() {
      mockAxios.onGet(/^\/tasks\?/).reply(200, { success: true, data: allTasks });
      const options = {};
      helper.stubs.showQuickPick.onFirstCall().callsFake((items) => {
        Object.assign(options, { items });
        return Promise.resolve(items[1]);
      });
      return options;
    }

    test('offers the other tasks of the same project and moves the task', async () => {
      mockAxios.onPut('/tasks/t1/parent').reply(200, { success: true, data: TASK });
      const options = offerParents();

      await commands.get(COMMANDS.CHANGE_PARENT)(treeItem());

      assert.deepStrictEqual(
        options.items.map((item) => item.label),
        [ENGLISH['parent.noParent'], 'Same project']
      );
      assert.deepStrictEqual(
        TestHelper.sent(mockAxios, 'put', '/tasks/t1/parent').map(([, body]) => body),
        [{ new_parent_id: 't3' }]
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['success.parentChanged']],
      ]);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
    });

    test('moves the task to the root', async () => {
      mockAxios.onPut('/tasks/t1/parent').reply(200, { success: true, data: TASK });
      offerParents();
      helper.stubs.showQuickPick.onFirstCall().callsFake((items) => Promise.resolve(items[0]));

      await commands.get(COMMANDS.CHANGE_PARENT)(treeItem());

      assert.deepStrictEqual(
        TestHelper.sent(mockAxios, 'put', '/tasks/t1/parent').map(([, body]) => body),
        [{ new_parent_id: '' }]
      );
    });

    test('refreshes the detail panel of the task when it is open', async () => {
      mockAxios.onPut('/tasks/t1/parent').reply(200, { success: true, data: TASK });
      const panel = createFakeWebviewPanel(sandbox);
      mockAxios.onGet('/tasks/t1').reply(200, { success: true, data: TASK });
      mockAxios
        .onGet('/tasks/t1/hierarchy')
        .reply(200, { success: true, data: { gorev: TASK, parent_tasks: [] } });
      mockAxios.onGet('/tasks/t1/dependencies').reply(200, { success: true, data: [] });
      mockAxios.onGet(/^\/tasks\?/).reply(200, { success: true, data: [TASK] });
      await TaskDetailPanel.createOrShow(client, treeItem().task, vscode.Uri.file('/ext'));
      mockAxios.resetHistory();
      helper.stubs.showQuickPick.onFirstCall().callsFake((items) => Promise.resolve(items[0]));

      await commands.get(COMMANDS.CHANGE_PARENT)({ task: treeItem().task });
      panel.didDispose?.();

      assert.strictEqual(TestHelper.sent(mockAxios, 'get', '/tasks/t1').length, 1);
    });

    test('does nothing when the pick is dismissed', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(200, { success: true, data: allTasks });
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.CHANGE_PARENT)(treeItem());

      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('shows the error of the server', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(500, { error: true, message: 'no list' });

      await commands.get(COMMANDS.CHANGE_PARENT)(treeItem());

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['error.changeParent'].replace('{0}', 'no list')],
      ]);
    });
  });

  suite('removing the parent', () => {
    test('moves the task to the root and refreshes the tree', async () => {
      mockAxios.onPut('/tasks/t1/parent').reply(200, { success: true, data: TASK });

      await commands.get(COMMANDS.REMOVE_PARENT)(treeItem());

      assert.deepStrictEqual(
        TestHelper.sent(mockAxios, 'put', '/tasks/t1/parent').map(([, body]) => body),
        [{ new_parent_id: '' }]
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['success.taskIsRootNow']],
      ]);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
    });

    test('shows the error of the server', async () => {
      mockAxios.onPut('/tasks/t1/parent').reply(500, { error: true, message: 'no parent' });

      await commands.get(COMMANDS.REMOVE_PARENT)({ task: treeItem().task });

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['error.removeParent'].replace('{0}', 'no parent')],
      ]);
    });
  });

  suite('adding a dependency', () => {
    test('offers every other task and makes the task depend on the chosen one', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(200, {
        success: true,
        data: [TASK, OTHER_PROJECT_TASK, COMPLETED_TASK],
      });
      mockAxios.onPost('/tasks/t1/dependencies').reply(200, { success: true });
      const options = {};
      helper.stubs.showQuickPick.onFirstCall().callsFake((items) => {
        Object.assign(options, { items });
        return Promise.resolve(items[1]);
      });

      await commands.get(COMMANDS.ADD_DEPENDENCY)(treeItem());

      assert.deepStrictEqual(
        options.items.map((item) => item.label),
        ['○ Other project', '✓ Done already']
      );
      assert.strictEqual(options.items[1].description, ENGLISH['status.completed']);
      // The task is the route and the chosen task is the one it waits for
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post'), [
        ['/tasks/t1/dependencies', { kaynak_id: 't4', baglanti_tipi: 'depends_on' }],
      ]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['success.dependencyAdded']],
      ]);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
    });

    test('tells when there is no task to depend on', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(200, { success: true, data: [TASK] });

      await commands.get(COMMANDS.ADD_DEPENDENCY)({ task: treeItem().task });

      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['info.noTasksForDependency']],
      ]);
      assert.strictEqual(mockAxios.history.post.length, 0);
    });

    test('shows the error of the server', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(500, { error: true, message: 'no list' });

      await commands.get(COMMANDS.ADD_DEPENDENCY)(treeItem());

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['error.addDependency'].replace('{0}', 'no list')],
      ]);
    });
  });
});
