const assert = require('assert');
const os = require('os');
const path = require('path');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const { initializeL10n } = require('../../dist/utils/l10n');
const { ExportDialog } = require('../../dist/ui/exportDialog');

const EXTENSION_ROOT = path.resolve(__dirname, '../..');

const EXPORT_RESULT = {
  path: '/tmp/gorev-export.json',
  format: 'json',
  tasks: 12,
  projects: 3,
  tags: 4,
  templates: 0,
};

suite('ExportDialog Test Suite', () => {
  let helper;
  let sandbox;
  let mockApiClient;
  let mockAxios;
  let dialog;
  let panel;
  let send;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();

    const result = helper.createMockAPIClient();
    mockApiClient = result.client;
    mockAxios = result.mockAxios;
    helper.setupMockAPIClient(mockAxios);

    await initializeL10n({ extensionPath: EXTENSION_ROOT });

    panel = createPanel(sandbox);
    send = (message) => panel.onMessage(message);

    const context = helper.createMockContext({ extensionUri: vscode.Uri.file(EXTENSION_ROOT) });
    dialog = new ExportDialog(context, mockApiClient);
    await dialog.show();
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('initial data', () => {
    test('loads the projects, no tags yet and the default output path', () => {
      assert.deepStrictEqual(posted('setProjects').projects, []);
      assert.deepStrictEqual(posted('setTags').tags, []);
      assert.match(posted('setDefaultPath').path, /gorev-export-\d{4}-\d{2}-\d{2}\.json$/);
    });

    test('loads the projects of the workspace', async () => {
      mockAxios.onGet('/projects').reply(200, {
        success: true,
        data: [{ id: 'project-1', name: 'Website' }],
      });

      await send({ command: 'loadProjects' });

      assert.deepStrictEqual(posted('setProjects').projects, [
        { id: 'project-1', name: 'Website' },
      ]);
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
      const saveDialog = sandbox.stub(vscode.window, 'showSaveDialog');
      stubProgress();

      for (const command of ['loadProjects', 'loadTags', 'selectOutputPath']) {
        await send({ command });
      }
      for (const command of ['validateOptions', 'estimateSize', 'startExport']) {
        await send({ command, options: { output_path: '/tmp/out.json' } });
      }

      assert(saveDialog.notCalled);
      assert.strictEqual(mockAxios.history.post.length, 0);
      assert.strictEqual(panel.webview.postMessage.callCount, 3, 'nothing new was posted');
    });

    test('sends no tags until the server has a tags endpoint', async () => {
      await send({ command: 'loadTags' });

      assert.deepStrictEqual(posted('setTags').tags, []);
    });

    test('logs and carries on when the projects cannot be loaded', async () => {
      mockAxios.onGet('/projects').reply(200, { success: false, message: 'Workspace is gone' });
      await send({ command: 'loadProjects' });

      mockAxios.onGet('/projects').reply(500, { error: true, message: 'Database is locked' });
      await send({ command: 'loadProjects' });

      assert.strictEqual(panel.webview.postMessage.callCount, 3, 'nothing new was posted');
    });

    test('puts the default file into the workspace folder when one is open', async () => {
      sandbox.stub(vscode.workspace, 'rootPath').value('/home/user/project');

      await dialog.show();

      assert.match(
        posted('setDefaultPath').path,
        /^\/home\/user\/project\/gorev-export-\d{4}-\d{2}-\d{2}\.json$/
      );
    });

    test('puts the default file into Downloads when no folder is open', async () => {
      sandbox.stub(vscode.workspace, 'rootPath').value(undefined);

      await dialog.show();

      assert.match(
        posted('setDefaultPath').path,
        new RegExp(
          `^${path.join(os.homedir(), 'Downloads')}/gorev-export-\\d{4}-\\d{2}-\\d{2}\\.json$`
        )
      );
    });

    test('logs a message command it does not know', async () => {
      await send({ command: 'unknown' });

      assert.strictEqual(
        panel.webview.postMessage.callCount,
        3,
        'only the initial data was posted'
      );
    });
  });

  suite('options', () => {
    test('reports a missing output path as invalid', async () => {
      await send({ command: 'validateOptions', options: { output_path: '', format: 'json' } });

      const message = posted('validationResult');
      assert.strictEqual(message.isValid, false);
      assert.strictEqual(message.errors.length, 1);
    });

    test('reports valid options as valid', async () => {
      await send({
        command: 'validateOptions',
        options: { output_path: '/tmp/out.json', format: 'csv', include_completed: true },
      });

      assert.strictEqual(posted('validationResult').isValid, true);
      assert.deepStrictEqual(posted('validationResult').errors, []);
    });

    test('estimates the size from the summary of the workspace', async () => {
      mockAxios.onGet('/summary').reply(200, {
        success: true,
        data: { projects: 2, tasks: 10, templates: 0 },
      });

      await send({ command: 'estimateSize', options: { output_path: '/tmp/out.json' } });

      assert.strictEqual(posted('sizeEstimate').size, '5 KB');
    });

    test('estimates an unknown size when the summary cannot be read', async () => {
      mockAxios.onGet('/summary').reply(500, { error: true, message: 'Database is locked' });

      await send({ command: 'estimateSize', options: { output_path: '/tmp/out.json' } });

      assert.strictEqual(posted('sizeEstimate').size, 'Unknown');
    });

    test('sets the output path the user picks', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(vscode.Uri.file('/tmp/chosen.csv'));

      await send({ command: 'selectOutputPath', format: 'csv' });

      assert.strictEqual(posted('setOutputPath').path, '/tmp/chosen.csv');
    });

    test('keeps the output path when the user cancels the dialog', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(undefined);
      const postedBefore = panel.webview.postMessage.callCount;

      await send({ command: 'selectOutputPath', format: 'json' });

      assert.strictEqual(panel.webview.postMessage.callCount, postedBefore);
    });
  });

  suite('export', () => {
    test('exports and offers to open the file the server wrote', async () => {
      sandbox.useFakeTimers();
      stubProgress();
      const executeCommand = sandbox.stub(vscode.commands, 'executeCommand').resolves();
      mockAxios.onPost('/export').reply(200, {
        success: true,
        message: 'Export completed successfully',
        data: EXPORT_RESULT,
      });
      helper.stubs.showInformationMessage.onCall(0).resolves('Open File');

      await send({
        command: 'startExport',
        options: {
          output_path: '/tmp/gorev-export.json',
          format: 'json',
          include_templates: false,
        },
      });

      assert(posted('exportStarted'));
      assert.strictEqual(posted('exportCompleted').path, '/tmp/gorev-export.json');

      const request = JSON.parse(mockAxios.history.post[0].data);
      assert.strictEqual(request.output_path, '/tmp/gorev-export.json');
      assert.strictEqual(request.format, 'json');

      assert(helper.stubs.showInformationMessage.calledOnce);
      assert(helper.stubs.showErrorMessage.notCalled);
      assert(executeCommand.calledOnce);
      assert.deepStrictEqual(executeCommand.firstCall.args, [
        'vscode.open',
        vscode.Uri.file('/tmp/gorev-export.json'),
      ]);

      // The dialog closes two seconds after a successful export
      sandbox.clock.tick(2000);
      assert(panel.dispose.calledOnce);
    });

    test('reveals the file when the user asks for the folder', async () => {
      sandbox.useFakeTimers();
      stubProgress();
      const executeCommand = sandbox.stub(vscode.commands, 'executeCommand').resolves();
      mockAxios.onPost('/export').reply(200, { success: true, message: 'ok', data: EXPORT_RESULT });
      helper.stubs.showInformationMessage.onCall(0).resolves('Open Folder');

      await send({ command: 'startExport', options: { output_path: '/tmp/gorev-export.json' } });

      assert.deepStrictEqual(executeCommand.firstCall.args, [
        'revealFileInOS',
        vscode.Uri.file('/tmp/gorev-export.json'),
      ]);
    });

    test('completes the export even when the panel is closed while it runs', async () => {
      sandbox.useFakeTimers();
      sandbox.stub(vscode.window, 'withProgress').callsFake(async (_options, task) => {
        panel.didDispose();
        return task({ report: sandbox.stub() });
      });
      const executeCommand = sandbox.stub(vscode.commands, 'executeCommand').resolves();
      mockAxios.onPost('/export').reply(200, { success: true, message: 'ok', data: EXPORT_RESULT });
      helper.stubs.showInformationMessage.resolves(undefined);
      const postedBefore = panel.webview.postMessage.callCount;

      await send({ command: 'startExport', options: { output_path: '/tmp/gorev-export.json' } });

      // Only the start was announced before the panel went away
      assert.strictEqual(panel.webview.postMessage.callCount, postedBefore + 1);
      assert(helper.stubs.showInformationMessage.calledOnce);
      assert(executeCommand.notCalled);
    });

    test('shows the message of a 200 answer that reports no success', async () => {
      stubProgress();
      mockAxios.onPost('/export').reply(200, { success: false, message: 'Export refused' });

      await send({ command: 'startExport', options: { output_path: '/tmp/gorev-export.json' } });

      assert.strictEqual(posted('exportFailed').error, 'Error: Export refused');
      assert(helper.stubs.showErrorMessage.calledOnce);
    });

    test('shows the message of a 500 answer', async () => {
      stubProgress();
      mockAxios.onPost('/export').reply(500, {
        error: true,
        message: 'Export failed: cannot write /tmp/gorev-export.json',
      });

      await send({
        command: 'startExport',
        options: { output_path: '/tmp/gorev-export.json', format: 'json' },
      });

      assert.strictEqual(
        posted('exportFailed').error,
        'ApiError: API Error 500 at /export: Export failed: cannot write /tmp/gorev-export.json'
      );
      assert(helper.stubs.showErrorMessage.calledOnce);
      assert.match(helper.stubs.showErrorMessage.firstCall.args[0], /Export failed/);
      assert.strictEqual(
        panel.webview.postMessage.callCount,
        5,
        'only the initial data, exportStarted and exportFailed were posted'
      );
    });

    test('shows the message of a 400 answer', async () => {
      stubProgress();
      mockAxios.onPost('/export').reply(400, {
        error: true,
        message: 'Invalid output path',
      });

      await send({ command: 'startExport', options: { output_path: '/tmp/x.json' } });

      assert.strictEqual(
        posted('exportFailed').error,
        'ApiError: API Error 400 at /export: Invalid output path'
      );
    });
  });

  function stubProgress() {
    sandbox
      .stub(vscode.window, 'withProgress')
      .callsFake(async (_options, task) => task({ report: sandbox.stub() }));
  }

  /** The last message the dialog posted with this command */
  function posted(command) {
    const call = panel.webview.postMessage
      .getCalls()
      .filter((c) => c.args[0].command === command)
      .pop();
    assert(call, `nothing was posted with the command ${command}`);
    return call.args[0];
  }
});

/** A webview panel that records what the dialog posts and lets a test post to it */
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
