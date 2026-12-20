const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { createFakeWebviewPanel, lastPosted } = require('../utils/fakeWebviewPanel');
const { TaskDetailPanel } = require('../../dist/ui/taskDetailPanel');

const ENGLISH = TestHelper.ENGLISH;

// The shape the server answers with for a task
const API_TASK = {
  id: 't1',
  title: 'Write the release notes',
  description: 'Draft',
  status: 'beklemede',
  priority: 'yuksek',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-02T00:00:00Z',
  project_id: 'p1',
};

const EMPTY_HIERARCHY = {
  gorev: API_TASK,
  parent_tasks: [],
  total_subtasks: 0,
  completed_subtasks: 0,
  in_progress_subtasks: 0,
  pending_subtasks: 0,
  progress_percentage: 0,
};

suite('TaskDetailPanel Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let stubs;
  let panel;
  let opened;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    ({ client, mockAxios } = helper.createMockAPIClient());
    stubs = helper.setupCommonStubs();
    helper.stubExecuteCommand();
    panel = createFakeWebviewPanel(sandbox);
    mockAxios.onGet('/tasks/t1').reply(200, { success: true, data: API_TASK });
    mockAxios.onGet('/tasks/t1/hierarchy').reply(200, { success: true, data: EMPTY_HIERARCHY });
    mockAxios.onGet('/tasks/t1/dependencies').reply(200, { success: true, data: [] });
    await TaskDetailPanel.createOrShow(
      client,
      API_TASK,
      vscode.Uri.file(TestHelper.EXTENSION_ROOT)
    );
    mockAxios.resetHistory();
  });

  teardown(() => {
    panel.didDispose?.();
    helper.cleanup();
  });

  suite('opening', () => {
    test('creates a panel titled after the task and loads its details', () => {
      assert.strictEqual(
        panel.title,
        ENGLISH['taskDetail.taskTitle'].replace('{0}', 'Write the release notes')
      );
      assert(panel.webview.html.includes('Write the release notes'));
      assert(panel.webview.html.includes(ENGLISH['taskDetail.hierarchy']));
    });

    test('createOrShow() resolves once the first load is done', async () => {
      const other = { ...API_TASK, id: 't2', title: 'Other' };
      mockAxios.onGet('/tasks/t2').reply(200, { success: true, data: other });
      mockAxios.onGet('/tasks/t2/hierarchy').reply(200, { success: true, data: EMPTY_HIERARCHY });
      mockAxios.onGet('/tasks/t2/dependencies').reply(200, { success: true, data: [] });

      await TaskDetailPanel.createOrShow(client, other, vscode.Uri.file(TestHelper.EXTENSION_ROOT));

      assert(panel.webview.html.includes('Other'));
      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'get'), [
        '/tasks/t2',
        '/tasks/t2/hierarchy',
        '/tasks/t2/dependencies',
      ]);
    });

    test('refreshIfOpen() reloads the open task only for its id', async () => {
      await TaskDetailPanel.refreshIfOpen('other');
      assert.strictEqual(mockAxios.history.get.length, 0);

      await TaskDetailPanel.refreshIfOpen('t1');
      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'get'), [
        '/tasks/t1',
        '/tasks/t1/hierarchy',
        '/tasks/t1/dependencies',
      ]);
    });

    test('marks the due date badge of an overdue task, and of one due today', async () => {
      /** Opens a task due on the given date and returns the class of its due date badge */
      async function dueDateClass(days, status = 'beklemede') {
        const task = { ...API_TASK, id: 'due', due_date: TestHelper.isoDate(days), status };
        mockAxios.onGet('/tasks/due').reply(200, { success: true, data: task });
        mockAxios.onGet('/tasks/due/hierarchy').reply(200, {
          success: true,
          data: { ...EMPTY_HIERARCHY, gorev: task },
        });
        mockAxios.onGet('/tasks/due/dependencies').reply(200, { success: true, data: [] });
        await TaskDetailPanel.createOrShow(
          client,
          task,
          vscode.Uri.file(TestHelper.EXTENSION_ROOT)
        );
        return panel.webview.html.match(/due-date-badge ([^"\s]*)/)[1];
      }

      assert.strictEqual(await dueDateClass(-1), 'overdue');
      assert.strictEqual(await dueDateClass(0), 'due-today');
      assert.strictEqual(await dueDateClass(5), '');
      assert.strictEqual(await dueDateClass(-1, 'tamamlandi'), '');
    });

    test('createOrShow() replaces the panel of another task', async () => {
      const other = { ...API_TASK, id: 't2', title: 'Other' };
      mockAxios.onGet('/tasks/t2').reply(200, { success: true, data: other });
      mockAxios.onGet('/tasks/t2/hierarchy').reply(404, { error: true, message: 'none' });
      mockAxios.onGet('/tasks/t2/dependencies').reply(200, { success: true, data: [] });

      await TaskDetailPanel.createOrShow(client, other, vscode.Uri.file(TestHelper.EXTENSION_ROOT));

      assert(panel.dispose.called);
      assert.strictEqual(vscode.window.createWebviewPanel.callCount, 2);
    });

    test('shows the title and the description escaped', async () => {
      const task = {
        ...API_TASK,
        id: 'markup',
        title: '<b>Bold</b> & "co"',
        description: "<script>alert('x')</script>",
      };
      mockAxios.onGet('/tasks/markup').reply(200, { success: true, data: task });
      mockAxios
        .onGet('/tasks/markup/hierarchy')
        .reply(200, { success: true, data: { ...EMPTY_HIERARCHY, gorev: task } });
      mockAxios.onGet('/tasks/markup/dependencies').reply(200, { success: true, data: [] });

      await TaskDetailPanel.createOrShow(client, task, vscode.Uri.file(TestHelper.EXTENSION_ROOT));

      const html = panel.webview.html;
      assert(html.includes('&lt;b&gt;Bold&lt;/b&gt; &amp; &quot;co&quot;'));
      assert(!html.includes('<b>Bold</b>'));
      assert(html.includes('&lt;script&gt;alert(&#039;x&#039;)&lt;/script&gt;'));
    });

    test('counts the tasks of a dependency line: one task, or a number of them', async () => {
      // A link: the target waits for the source
      const link = (source, target) => ({
        source_id: source,
        target_id: target,
        connection_type: 'depends_on',
        source_title: 'First',
        source_status: 'beklemede',
      });

      /** Opens a task whose dependencies answer holds the links, and returns what its stat lines say */
      async function statLines(links) {
        const task = { ...API_TASK, id: 'links' };
        mockAxios.onGet('/tasks/links').reply(200, { success: true, data: task });
        mockAxios
          .onGet('/tasks/links/hierarchy')
          .reply(200, { success: true, data: { ...EMPTY_HIERARCHY, gorev: task } });
        mockAxios.onGet('/tasks/links/dependencies').reply(200, { success: true, data: links });
        await TaskDetailPanel.createOrShow(
          client,
          task,
          vscode.Uri.file(TestHelper.EXTENSION_ROOT)
        );
        return panel.webview.html
          .match(/<span class="stat-value">[^<]*<\/span>/g)
          .map((line) => line.replace(/<[^>]+>/g, ''));
      }

      // What this task waits for, and what waits for it
      assert.deepStrictEqual(await statLines([link('t9', 'links')]), ['1 task']);
      assert.deepStrictEqual(await statLines([link('t9', 'links'), link('t8', 'links')]), [
        '2 tasks',
      ]);
      assert.deepStrictEqual(await statLines([link('links', 't9')]), ['1 task']);
      assert.deepStrictEqual(await statLines([link('links', 't9'), link('links', 't8')]), [
        '2 tasks',
      ]);
    });
  });

  suite('messages from the webview', () => {
    test('updateTitle saves the title and tells the user', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await panel.onMessage({ command: 'updateTitle', title: 'New title' });

      assert.deepStrictEqual(
        TestHelper.sent(mockAxios, 'put').map(([, body]) => body),
        [{ baslik: 'New title' }]
      );
      assert(stubs.showInformationMessage.calledOnceWithExactly(ENGLISH['taskDetail.taskUpdated']));
    });

    test('updateDescription saves the description', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await panel.onMessage({ command: 'updateDescription', description: 'Longer text' });

      assert.deepStrictEqual(
        TestHelper.sent(mockAxios, 'put').map(([, body]) => body),
        [{ aciklama: 'Longer text' }]
      );
    });

    test('addTag adds the tag to the tags of the task', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await panel.onMessage({ command: 'addTag', tag: 'docs' });

      assert.deepStrictEqual(
        TestHelper.sent(mockAxios, 'put').map(([, body]) => body),
        [{ etiketler: 'docs' }]
      );
    });

    test('updateStatus asks for the status, saves it and reloads the panel', async () => {
      stubs.showQuickPick.resolves({ value: 'devam_ediyor' });
      mockAxios.onPut('/tasks/t1').reply(200, { success: true });

      await panel.onMessage({ command: 'updateStatus' });

      assert.deepStrictEqual(
        stubs.showQuickPick.firstCall.args[0].map((option) => option.value),
        ['beklemede', 'devam_ediyor', 'tamamlandi']
      );
      assert.deepStrictEqual(
        TestHelper.sent(mockAxios, 'put').map(([, body]) => body),
        [{ durum: 'devam_ediyor' }]
      );
    });

    test('updateStatus does nothing when the picker is dismissed', async () => {
      stubs.showQuickPick.resolves(undefined);

      await panel.onMessage({ command: 'updateStatus' });

      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('createSubtask, changeParent and removeParent run their commands for the task', async () => {
      await panel.onMessage({ command: 'createSubtask' });
      await panel.onMessage({ command: 'changeParent' });
      await panel.onMessage({ command: 'removeParent' });

      assert.deepStrictEqual(
        vscode.commands.executeCommand.args.map(([command]) => command),
        ['gorev.createSubtask', 'gorev.changeParent', 'gorev.removeParent']
      );
      assert.strictEqual(vscode.commands.executeCommand.firstCall.args[1].task.id, 't1');
    });

    test('editTask and addDependency run their commands for the task', async () => {
      await panel.onMessage({ command: 'editTask' });
      await panel.onMessage({ command: 'addDependency' });

      assert.deepStrictEqual(
        vscode.commands.executeCommand.args.map(([command]) => command),
        ['gorev.detailedEdit', 'gorev.addDependency']
      );
    });

    test('deleteTask deletes after confirmation and closes the panel', async () => {
      mockAxios.onDelete('/tasks/t1').reply(200, { success: true });
      stubs.showWarningMessage.resolves(ENGLISH['taskDetail.yesDelete']);

      await panel.onMessage({ command: 'deleteTask' });

      assert(stubs.showWarningMessage.firstCall.args[0].includes('Write the release notes'));
      assert.strictEqual(mockAxios.history.delete[0].url, '/tasks/t1');
      assert(panel.dispose.called);
      assert(stubs.showInformationMessage.calledOnceWithExactly(ENGLISH['taskDetail.taskDeleted']));
      assert(vscode.commands.executeCommand.calledOnceWithExactly('gorev.refreshTasks'));
    });

    test('deleteTask keeps the task when the confirmation is cancelled', async () => {
      stubs.showWarningMessage.resolves(ENGLISH['common.cancel']);

      await panel.onMessage({ command: 'deleteTask' });

      assert.strictEqual(mockAxios.history.delete.length, 0);
      assert(panel.dispose.notCalled);
    });

    test('openTask opens the panel for another task', async () => {
      const other = { ...API_TASK, id: 't2', title: 'Other' };
      mockAxios.onGet('/tasks/t2').reply(200, { success: true, data: other });
      mockAxios
        .onGet('/tasks/t2/hierarchy')
        .reply(200, { success: true, data: { ...EMPTY_HIERARCHY, gorev: other } });
      mockAxios.onGet('/tasks/t2/dependencies').reply(200, { success: true, data: [] });

      await panel.onMessage({ command: 'openTask', taskId: 't2' });
      await TaskDetailPanel.refreshIfOpen('t2');

      assert.strictEqual(vscode.window.createWebviewPanel.callCount, 2);
    });

    test('insertLink, insertImage, insertCodeBlock and insertTable post markdown to the editor', async () => {
      stubs.showInputBox
        .onCall(0)
        .resolves('https://example.com')
        .onCall(1)
        .resolves('Example')
        .onCall(2)
        .resolves('https://example.com/logo.png')
        .onCall(3)
        .resolves('Logo')
        .onCall(4)
        .resolves('js')
        .onCall(5)
        .resolves('2');

      await panel.onMessage({ command: 'insertLink', selectedText: '' });
      assert.deepStrictEqual(lastPosted(panel, 'insertText'), {
        command: 'insertText',
        text: '[Example](https://example.com)',
      });

      await panel.onMessage({ command: 'insertImage' });
      assert.strictEqual(
        lastPosted(panel, 'insertText').text,
        '![Logo](https://example.com/logo.png)'
      );

      await panel.onMessage({ command: 'insertCodeBlock' });
      assert.strictEqual(lastPosted(panel, 'insertText').text, '\n```js\n\n```\n');
      assert.strictEqual(lastPosted(panel, 'insertText').cursorOffset, -5);

      await panel.onMessage({ command: 'insertTable' });
      const table = lastPosted(panel, 'insertText').text;
      assert(
        table.includes(
          `| ${ENGLISH['taskDetail.headerN'].replace('{0}', '1')} | ${ENGLISH['taskDetail.headerN'].replace('{0}', '2')} |`
        )
      );
      assert(table.includes(`| --- | --- |`));
    });

    test('a failing update is reported', async () => {
      mockAxios.onPut('/tasks/t1').reply(400, { error: true, message: 'invalid title' });

      await panel.onMessage({ command: 'updateTitle', title: 'New title' });

      assert(stubs.showErrorMessage.calledOnce);
      assert(stubs.showErrorMessage.firstCall.args[0].includes('invalid title'));
    });
  });
});
