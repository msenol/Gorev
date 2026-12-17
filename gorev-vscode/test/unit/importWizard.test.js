const assert = require('assert');
const path = require('path');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const { initializeL10n } = require('../../dist/utils/l10n');
const { summarizeImportResult } = require('../../dist/ui/importResult');
const { ImportWizard } = require('../../dist/ui/importWizard');

const EXTENSION_ROOT = path.resolve(__dirname, '../..');

/** A dry run: nothing is imported, the conflicts name what exists already */
const DRY_RUN_RESULT = {
  success: true,
  total_tasks: 5,
  total_projects: 2,
  imported_tasks: 0,
  imported_projects: 0,
  imported_tags: 0,
  imported_templates: 0,
  conflicts: [
    {
      type: 'task',
      resolution: 'skip',
      existing: { id: 'task-1', title: 'Write report' },
      incoming: { id: 'task-1', title: 'Write report' },
    },
    {
      type: 'task',
      resolution: 'overwrite',
      existing: { id: 'task-2', title: 'Ship release' },
      incoming: { id: 'task-2', title: 'Ship release' },
    },
    {
      type: 'project',
      resolution: 'skip',
      existing: { id: 'project-1', name: 'Website' },
      incoming: { id: 'project-1', name: 'Website' },
    },
  ],
  warnings: ['Template "bug" has no fields'],
};

const IMPORT_RESULT = {
  success: true,
  total_tasks: 5,
  total_projects: 2,
  imported_tasks: 4,
  imported_projects: 1,
  imported_tags: 3,
  imported_templates: 1,
  conflicts: [
    {
      type: 'task',
      resolution: 'skip',
      existing: { id: 'task-1', title: 'Write report' },
      incoming: { id: 'task-1', title: 'Write report' },
    },
  ],
  errors: ['Dependency of task-7 not found, its link was skipped'],
  warnings: [],
};

suite('ImportWizard Test Suite', () => {
  let helper;
  let sandbox;
  let mockApiClient;
  let mockAxios;
  let wizard;
  let panel;
  let send;
  let providers;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();

    const result = helper.createMockAPIClient();
    mockApiClient = result.client;
    mockAxios = result.mockAxios;
    helper.setupMockAPIClient(mockAxios);

    // The wizard translates the type and resolution of a conflict; the test
    // host runs in English, so the English bundle is what t() reads.
    await initializeL10n({ extensionPath: EXTENSION_ROOT });

    panel = createPanel(sandbox);
    send = (message) => panel.onMessage(message);

    providers = {
      gorevTreeProvider: { refresh: sandbox.stub().resolves() },
      projeTreeProvider: { refresh: sandbox.stub().resolves() },
      templateTreeProvider: { refresh: sandbox.stub().resolves() },
    };
    const context = helper.createMockContext({
      extensionUri: vscode.Uri.file(EXTENSION_ROOT),
    });
    wizard = new ImportWizard(context, mockApiClient, providers);
    await wizard.show();
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('ImportResult mapping', () => {
    test('maps a dry run: what the file holds, what would be imported and the conflicts', () => {
      const summary = summarizeImportResult(DRY_RUN_RESULT);

      assert.strictEqual(summary.totalTasks, 5);
      assert.strictEqual(summary.totalProjects, 2);
      assert.strictEqual(summary.tasksToImport, 4, 'the skipped task is not imported');
      assert.strictEqual(summary.projectsToImport, 1, 'the skipped project is not imported');
      assert.strictEqual(summary.tasksImported, 0);
      assert.strictEqual(summary.projectsImported, 0);
      assert.strictEqual(summary.skipped, 2);
      assert.deepStrictEqual(summary.conflicts, [
        'Task "Write report" will be skipped',
        'Task "Ship release" will overwrite the existing item',
        'Project "Website" will be skipped',
      ]);
      assert.deepStrictEqual(summary.warnings, ['Template "bug" has no fields']);
      assert.deepStrictEqual(summary.errors, []);
    });

    test('maps an import with its counts and errors', () => {
      const summary = summarizeImportResult(IMPORT_RESULT);

      assert.strictEqual(summary.tasksImported, 4);
      assert.strictEqual(summary.projectsImported, 1);
      assert.strictEqual(summary.totalTasks, 5);
      assert.strictEqual(summary.skipped, 1);
      assert.deepStrictEqual(summary.errors, [
        'Dependency of task-7 not found, its link was skipped',
      ]);
      assert.deepStrictEqual(summary.conflicts, ['Task "Write report" will be skipped']);
    });

    test('leaves warnings, errors and conflicts empty when the server sends none', () => {
      const summary = summarizeImportResult({
        success: true,
        total_tasks: 3,
        total_projects: 1,
        imported_tasks: 3,
        imported_projects: 1,
        imported_tags: 0,
        imported_templates: 0,
      });

      assert.deepStrictEqual(summary.warnings, []);
      assert.deepStrictEqual(summary.errors, []);
      assert.deepStrictEqual(summary.conflicts, []);
      assert.strictEqual(summary.skipped, 0);
      assert.strictEqual(summary.tasksToImport, 3);
    });

    test('describes a conflict without a title or name by its type and resolution only', () => {
      const base = { type: 'task', resolution: 'skip', existing: { id: 'task-9' } };

      assert.strictEqual(
        summarizeImportResult(withConflict({ ...base, incoming: 'task-9' })).conflicts[0],
        'Task will be skipped'
      );
      assert.strictEqual(
        summarizeImportResult(withConflict({ ...base, incoming: { id: 'task-9' } })).conflicts[0],
        'Task will be skipped'
      );
      assert.strictEqual(
        summarizeImportResult(withConflict({ ...base, incoming: null })).conflicts[0],
        'Task will be skipped'
      );
    });

    test('describes a rename and a tag or template conflict', () => {
      assert.strictEqual(
        summarizeImportResult(
          withConflict({
            type: 'task',
            resolution: 'rename',
            existing: { id: 'task-1', title: 'Dup' },
            incoming: { id: 'task-9', title: 'Dup' },
            new_value: { title: 'Dup (2)' },
          })
        ).conflicts[0],
        'Task "Dup" will be imported under a new name'
      );
      assert.strictEqual(
        summarizeImportResult(
          withConflict({ type: 'tag', resolution: 'skip', incoming: { name: 'urgent' } })
        ).conflicts[0],
        'Tag "urgent" will be skipped'
      );
      assert.strictEqual(
        summarizeImportResult(
          withConflict({ type: 'template', resolution: 'overwrite', incoming: { name: 'bug' } })
        ).conflicts[0],
        'Template "bug" will overwrite the existing item'
      );
    });

    test('shows a type or resolution the extension does not know as the server sends it', () => {
      const summary = summarizeImportResult(
        withConflict({ type: 'dependency', resolution: 'prompt', incoming: { title: 'Link' } })
      );

      assert.deepStrictEqual(summary.conflicts, ['dependency "Link" prompt']);
      assert.strictEqual(summary.skipped, 0, 'only "skip" counts as skipped');
    });
  });

  suite('wizard steps', () => {
    test('loads the projects of the workspace for the mapping step', () => {
      mockAxios.onGet('/projects').reply(200, {
        success: true,
        data: [{ id: 'project-1', name: 'Website' }],
      });

      return wizard.show().then(() => {
        const message = posted('setProjects');
        assert.deepStrictEqual(message.projects, [{ id: 'project-1', name: 'Website' }]);
      });
    });

    test('shows the analysis of a JSON file from the data of its dry run', async () => {
      mockAxios.onPost('/import').reply(200, {
        success: true,
        message: 'Dry run completed: nothing was imported',
        data: DRY_RUN_RESULT,
      });

      await send({ command: 'analyzeFile', filePath: '/tmp/backup.json' });

      assert(posted('analysisStarted'));
      const message = posted('analysisCompleted');
      assert.strictEqual(message.format, 'json');
      assert.strictEqual(message.result.totalTasks, 5);
      assert.strictEqual(message.result.totalProjects, 2);
      assert.deepStrictEqual(message.result.warnings, ['Template "bug" has no fields']);
      assert.deepStrictEqual(message.result.conflicts, [
        'Task "Write report" will be skipped',
        'Task "Ship release" will overwrite the existing item',
        'Project "Website" will be skipped',
      ]);

      const request = JSON.parse(mockAxios.history.post[0].data);
      assert.strictEqual(request.file_path, '/tmp/backup.json');
      assert.strictEqual(request.dry_run, true);
    });

    test('analyses a CSV file as CSV', async () => {
      mockAxios.onPost('/import').reply(200, { success: true, data: DRY_RUN_RESULT });

      await send({ command: 'analyzeFile', filePath: '/tmp/backup.csv' });

      assert.strictEqual(posted('analysisCompleted').format, 'csv');
    });

    test('shows the dry run preview with what would be imported and the conflicts', async () => {
      mockAxios.onPost('/import').reply(200, {
        success: true,
        message: 'Dry run completed: nothing was imported',
        data: DRY_RUN_RESULT,
      });

      await send({
        command: 'performDryRun',
        options: {
          file_path: '/tmp/backup.json',
          conflict_resolution: 'skip',
          project_mapping: {},
        },
      });

      assert(posted('dryRunStarted'));
      const message = posted('dryRunCompleted');
      assert.strictEqual(message.result.tasksToImport, 4);
      assert.strictEqual(message.result.projectsToImport, 1);
      assert.strictEqual(message.result.skipped, 2);
      assert.deepStrictEqual(message.result.conflicts, [
        'Task "Write report" will be skipped',
        'Task "Ship release" will overwrite the existing item',
        'Project "Website" will be skipped',
      ]);

      const request = JSON.parse(mockAxios.history.post[0].data);
      assert.strictEqual(request.dry_run, true);
      assert.strictEqual(request.conflict_resolution, 'skip');
    });

    test('imports and reports the counts, then refreshes the views', async () => {
      sandbox.useFakeTimers();
      stubProgress();
      mockAxios.onPost('/import').reply(200, {
        success: true,
        message: 'Import completed successfully',
        data: IMPORT_RESULT,
      });

      await send({
        command: 'startImport',
        options: {
          file_path: '/tmp/backup.json',
          conflict_resolution: 'skip',
          project_mapping: {},
        },
      });

      const message = posted('importCompleted');
      assert.strictEqual(message.result.tasksImported, 4);
      assert.strictEqual(message.result.projectsImported, 1);
      assert.strictEqual(message.result.skipped, 1);
      assert.deepStrictEqual(message.result.errors, [
        'Dependency of task-7 not found, its link was skipped',
      ]);

      const request = JSON.parse(mockAxios.history.post[0].data);
      assert.strictEqual(request.dry_run, false);

      assert(providers.gorevTreeProvider.refresh.calledOnce);
      assert(providers.projeTreeProvider.refresh.calledOnce);
      assert(providers.templateTreeProvider.refresh.calledOnce);
      assert(helper.stubs.showInformationMessage.calledOnce);
      assert(helper.stubs.showErrorMessage.notCalled);

      // The wizard closes three seconds after a successful import
      sandbox.clock.tick(3000);
      assert(panel.dispose.calledOnce);
    });

    test('still completes the import when a refresh of the views fails', async () => {
      sandbox.useFakeTimers();
      stubProgress();
      providers.gorevTreeProvider.refresh.rejects(new Error('tree is gone'));
      mockAxios.onPost('/import').reply(200, { success: true, message: 'ok', data: IMPORT_RESULT });

      await send({ command: 'startImport', options: { file_path: '/tmp/backup.json' } });

      assert.strictEqual(posted('importCompleted').result.tasksImported, 4);
      assert(providers.projeTreeProvider.refresh.notCalled, 'the refreshes stop at the failure');
      assert(helper.stubs.showErrorMessage.notCalled);
    });

    test('completes the import even when the panel is closed while it runs', async () => {
      sandbox.useFakeTimers();
      sandbox.stub(vscode.window, 'withProgress').callsFake(async (_options, task) => {
        panel.didDispose();
        return task({ report: sandbox.stub() });
      });
      mockAxios.onPost('/import').reply(200, { success: true, message: 'ok', data: IMPORT_RESULT });
      const postedBefore = panel.webview.postMessage.callCount;

      await send({ command: 'startImport', options: { file_path: '/tmp/backup.json' } });

      // Only the start was announced before the panel went away
      assert.strictEqual(panel.webview.postMessage.callCount, postedBefore + 1);
      assert(providers.gorevTreeProvider.refresh.calledOnce);
      assert(helper.stubs.showInformationMessage.calledOnce);
    });

    test('closes on cancel', async () => {
      await send({ command: 'cancel' });

      assert(panel.dispose.calledOnce);
    });

    test('forgets the panel once it is disposed', async () => {
      panel.didDispose();
      await send({ command: 'cancel' });

      assert(panel.dispose.notCalled);
    });

    test('ignores every message once the panel is disposed', async () => {
      panel.didDispose();
      const openDialog = sandbox.stub(vscode.window, 'showOpenDialog');

      for (const command of ['selectFile', 'loadProjects', 'performDryRun', 'startImport']) {
        await send({ command, filePath: '/tmp/backup.json', options: {} });
      }
      await send({ command: 'analyzeFile', filePath: '/tmp/backup.json' });

      assert(openDialog.notCalled);
      assert.strictEqual(mockAxios.history.post.length, 0);
      assert.strictEqual(panel.webview.postMessage.callCount, 1, 'nothing new was posted');
    });

    test('analyses the file the user picks', async () => {
      sandbox.stub(vscode.window, 'showOpenDialog').resolves([vscode.Uri.file('/tmp/picked.json')]);
      mockAxios.onPost('/import').reply(200, { success: true, data: DRY_RUN_RESULT });

      await send({ command: 'selectFile' });

      assert.strictEqual(posted('setSelectedFile').path, '/tmp/picked.json');
      assert.strictEqual(posted('analysisCompleted').result.totalTasks, 5);
      assert.strictEqual(JSON.parse(mockAxios.history.post[0].data).file_path, '/tmp/picked.json');
    });

    test('does nothing when the user cancels the file dialog', async () => {
      sandbox.stub(vscode.window, 'showOpenDialog').resolves([]);

      await send({ command: 'selectFile' });

      assert.strictEqual(panel.webview.postMessage.callCount, 1, 'only the projects were sent');
      assert.strictEqual(mockAxios.history.post.length, 0);
    });

    test('reloads the projects on request', async () => {
      mockAxios.onGet('/projects').reply(200, {
        success: true,
        data: [{ id: 'project-1', name: 'Website' }],
      });

      await send({ command: 'loadProjects' });

      assert.deepStrictEqual(posted('setProjects').projects, [
        { id: 'project-1', name: 'Website' },
      ]);
    });

    test('logs and carries on when the projects cannot be loaded', async () => {
      mockAxios.onGet('/projects').reply(200, { success: false, message: 'Workspace is gone' });
      await send({ command: 'loadProjects' });

      mockAxios.onGet('/projects').reply(500, { error: true, message: 'Database is locked' });
      await send({ command: 'loadProjects' });

      assert.strictEqual(panel.webview.postMessage.callCount, 1, 'nothing new was posted');
    });

    test('logs a message command it does not know', async () => {
      await send({ command: 'unknown', filePath: '/tmp/backup.json' });

      assert.strictEqual(mockAxios.history.post.length, 0);
      assert.strictEqual(panel.webview.postMessage.callCount, 1, 'only the projects were sent');
    });
  });

  suite('failed calls', () => {
    test('shows the message of a 400 answer on the analysis', async () => {
      mockAxios.onPost('/import').reply(400, {
        error: true,
        message: 'File not found: /tmp/none.json',
      });

      await send({ command: 'analyzeFile', filePath: '/tmp/none.json' });

      assert(posted('analysisFailed'));
      assert.match(posted('analysisFailed').error, /File not found: \/tmp\/none\.json/);
      assert.strictEqual(
        panel.webview.postMessage.callCount,
        3,
        'only the projects, analysisStarted and analysisFailed were posted'
      );
    });

    test('shows the message of a 400 answer on the dry run', async () => {
      mockAxios.onPost('/import').reply(400, {
        error: true,
        message: 'Unsupported file format',
      });

      await send({ command: 'performDryRun', options: { file_path: '/tmp/x.txt' } });

      assert.match(posted('dryRunFailed').error, /Unsupported file format/);
    });

    test('shows the message of a 500 answer on the import and refreshes nothing', async () => {
      stubProgress();
      mockAxios.onPost('/import').reply(500, {
        error: true,
        message: 'Import failed: database is locked',
        data: { ...IMPORT_RESULT, success: false, imported_tasks: 0, imported_projects: 0 },
      });

      await send({ command: 'startImport', options: { file_path: '/tmp/backup.json' } });

      assert.strictEqual(
        posted('importFailed').error,
        'ApiError: API Error 500 at /import: Import failed: database is locked'
      );
      assert(helper.stubs.showErrorMessage.calledOnce);
      assert.match(helper.stubs.showErrorMessage.firstCall.args[0], /Import failed/);
      assert(providers.gorevTreeProvider.refresh.notCalled);
      assert.strictEqual(
        panel.webview.postMessage.callCount,
        3,
        'only the projects, importStarted and importFailed were posted'
      );
    });

    test('treats a 200 answer without data as a failure', async () => {
      mockAxios
        .onPost('/import')
        .reply(200, { success: true, message: 'Import completed successfully' });

      await send({ command: 'analyzeFile', filePath: '/tmp/backup.json' });

      assert.strictEqual(posted('analysisFailed').error, 'Error: Import returned no result');
    });

    test('treats a 200 answer without success as a failure and shows its message', async () => {
      mockAxios.onPost('/import').reply(200, { success: false, message: 'Dry run refused' });

      await send({ command: 'performDryRun', options: { file_path: '/tmp/backup.json' } });

      assert.strictEqual(posted('dryRunFailed').error, 'Error: Dry run refused');
    });
  });

  function stubProgress() {
    sandbox
      .stub(vscode.window, 'withProgress')
      .callsFake(async (_options, task) => task({ report: sandbox.stub() }));
  }

  /** The last message the wizard posted with this command */
  function posted(command) {
    const call = panel.webview.postMessage
      .getCalls()
      .filter((c) => c.args[0].command === command)
      .pop();
    assert(call, `nothing was posted with the command ${command}`);
    return call.args[0];
  }
});

/** Puts one conflict into a minimal ImportResult */
function withConflict(conflict) {
  return {
    success: true,
    total_tasks: 1,
    total_projects: 0,
    imported_tasks: 0,
    imported_projects: 0,
    imported_tags: 0,
    imported_templates: 0,
    conflicts: [conflict],
  };
}

/** A webview panel that records what the wizard posts and lets a test post to it */
function createPanel(sandbox) {
  const panel = {
    webview: {
      html: '',
      postMessage: sandbox.stub().resolves(true),
      onDidReceiveMessage: (handler) => {
        panel.onMessage = handler;
        return { dispose: () => {} };
      },
    },
    onDidDispose: (handler) => {
      panel.didDispose = handler;
      return { dispose: () => {} };
    },
    dispose: sandbox.stub(),
  };
  sandbox.stub(vscode.window, 'createWebviewPanel').returns(panel);
  return panel;
}
