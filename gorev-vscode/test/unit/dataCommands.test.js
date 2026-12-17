const assert = require('assert');
const path = require('path');
const os = require('os');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const { initializeL10n } = require('../../dist/utils/l10n');
const ENGLISH = require('../../l10n/bundle.l10n.json');
const { COMMANDS } = require('../../dist/utils/constants');
const dataCommands = require('../../dist/commands/dataCommands');
const { ImportWizard } = require('../../dist/ui/importWizard');
const { ExportDialog } = require('../../dist/ui/exportDialog');

const EXPORT_RESULT = {
  path: '/tmp/gorev-export.json',
  format: 'json',
  tasks: 12,
  projects: 3,
  tags: 4,
  templates: 0,
};

suite('DataCommands Test Suite', () => {
  let helper;
  let sandbox;
  let mockApiClient;
  let mockAxios;
  let mockContext;
  let mockProviders;
  let commands;
  let progress;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();
    helper.stubExecuteCommand();
    progress = helper.stubProgress();

    ({ client: mockApiClient, mockAxios } = helper.createMockAPIClient());
    helper.setupMockAPIClient(mockAxios);

    await initializeL10n({ extensionPath: path.resolve(__dirname, '../..') });

    commands = helper.captureCommands();
    mockContext = helper.createMockContext();
    mockProviders = helper.fakeProviders();
    sandbox.stub(mockApiClient, 'isConnected').returns(true);

    dataCommands.registerDataCommands(mockContext, mockApiClient, mockProviders);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('Registration', () => {
    test('registers the four data commands', () => {
      assert.deepStrictEqual([...commands.keys()].sort(), [
        COMMANDS.EXPORT_CURRENT_VIEW,
        COMMANDS.EXPORT_DATA,
        COMMANDS.IMPORT_DATA,
        COMMANDS.QUICK_EXPORT,
      ]);
      assert.strictEqual(mockContext.subscriptions.length, 4);
    });

    test('warns and does nothing when the client is not connected', async () => {
      mockApiClient.isConnected.returns(false);

      await commands.get(COMMANDS.EXPORT_DATA)();
      await commands.get(COMMANDS.IMPORT_DATA)();
      await commands.get(COMMANDS.EXPORT_CURRENT_VIEW)();
      await commands.get(COMMANDS.QUICK_EXPORT)();

      assert.strictEqual(helper.stubs.showWarningMessage.callCount, 4);
      assert.strictEqual(mockAxios.history.post.length, 0);
    });
  });

  suite('Export Data Command', () => {
    test('opens the export dialog', async () => {
      const show = sandbox.stub(ExportDialog.prototype, 'show').resolves();

      await commands.get(COMMANDS.EXPORT_DATA)();

      assert(show.calledOnce);
      assert(helper.stubs.showErrorMessage.notCalled);
    });

    test('shows an error when the dialog fails', async () => {
      sandbox.stub(ExportDialog.prototype, 'show').rejects(new Error('panel is gone'));

      await commands.get(COMMANDS.EXPORT_DATA)();

      assert(helper.stubs.showErrorMessage.calledOnce);
    });
  });

  suite('Import Data Command', () => {
    test('opens the import wizard with the providers', async () => {
      const show = sandbox.stub(ImportWizard.prototype, 'show').resolves();

      await commands.get(COMMANDS.IMPORT_DATA)();

      assert(show.calledOnce);
      assert.strictEqual(helper.stubs.showErrorMessage.callCount, 0);
    });

    test('shows an error when the wizard fails', async () => {
      sandbox.stub(ImportWizard.prototype, 'show').rejects(new Error('panel is gone'));

      await commands.get(COMMANDS.IMPORT_DATA)();

      assert(helper.stubs.showErrorMessage.calledOnce);
    });
  });

  suite('Export Current View Command', () => {
    test('exports the view to the chosen file and offers to open it', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(vscode.Uri.file('/tmp/view.csv'));
      mockAxios.onPost('/export').reply(200, {
        success: true,
        message: 'Export completed successfully',
        data: { ...EXPORT_RESULT, path: '/tmp/view.csv', format: 'csv' },
      });
      helper.stubs.showInformationMessage.onCall(0).resolves('Open File');

      await commands.get(COMMANDS.EXPORT_CURRENT_VIEW)();

      const request = JSON.parse(mockAxios.history.post[0].data);
      assert.strictEqual(request.output_path, '/tmp/view.csv');
      assert.strictEqual(request.format, 'csv');
      assert.strictEqual(request.include_completed, true);
      assert.strictEqual(request.include_dependencies, true);
      assert.strictEqual(request.project_filter, undefined);
      assert(helper.stubs.showInformationMessage.calledOnce);
    });

    test('filters by the project the command was run from', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(vscode.Uri.file('/tmp/view.json'));
      mockAxios.onPost('/export').reply(200, { success: true, message: 'ok', data: EXPORT_RESULT });
      helper.stubs.showInformationMessage.resolves(undefined);

      await commands.get(COMMANDS.EXPORT_CURRENT_VIEW)({
        id: 'project-1',
        contextValue: 'project',
      });

      assert.deepStrictEqual(JSON.parse(mockAxios.history.post[0].data).project_filter, [
        'project-1',
      ]);
    });

    test('reports the stages of an export in shares that fill the progress bar', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(vscode.Uri.file('/tmp/view.json'));
      mockAxios.onPost('/export').reply(200, { success: true, message: 'ok', data: EXPORT_RESULT });
      helper.stubs.showInformationMessage.resolves(undefined);

      await commands.get(COMMANDS.EXPORT_CURRENT_VIEW)();
      await commands.get(COMMANDS.QUICK_EXPORT)();

      assert.deepStrictEqual(
        progress.report.args.map(([update]) => [update.increment, update.message]),
        [
          [10, ENGLISH['export.preparing']],
          [30, ENGLISH['export.exporting']],
          [50, ENGLISH['export.completing']],
          [10, ENGLISH['export.complete']],
          [20, ENGLISH['export.preparing']],
          [50, ENGLISH['export.exporting']],
          [30, ENGLISH['export.complete']],
        ]
      );
    });

    test('does not filter when the element has no project context', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(vscode.Uri.file('/tmp/view.json'));
      mockAxios.onPost('/export').reply(200, { success: true, message: 'ok', data: EXPORT_RESULT });
      helper.stubs.showInformationMessage.resolves(undefined);

      await commands.get(COMMANDS.EXPORT_CURRENT_VIEW)({ id: 'task-1', contextValue: 'task' });

      assert.strictEqual(JSON.parse(mockAxios.history.post[0].data).project_filter, undefined);
    });

    test('shows a fallback when a 200 answer reports no success and no message', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(vscode.Uri.file('/tmp/view.json'));
      mockAxios.onPost('/export').reply(200, { success: false });

      await commands.get(COMMANDS.EXPORT_CURRENT_VIEW)();
      await commands.get(COMMANDS.QUICK_EXPORT)();

      assert.match(helper.stubs.showErrorMessage.firstCall.args[0], /Export failed/);
      assert.match(helper.stubs.showErrorMessage.secondCall.args[0], /Quick export failed/);
    });

    test('does not export when the user cancels the save dialog', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(undefined);

      await commands.get(COMMANDS.EXPORT_CURRENT_VIEW)();

      assert.strictEqual(mockAxios.history.post.length, 0);
      assert(helper.stubs.showInformationMessage.notCalled);
    });

    test('shows the message of a 200 answer that reports no success', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(vscode.Uri.file('/tmp/view.json'));
      mockAxios.onPost('/export').reply(200, { success: false, message: 'Export refused' });

      await commands.get(COMMANDS.EXPORT_CURRENT_VIEW)();

      assert.match(helper.stubs.showErrorMessage.firstCall.args[0], /Export refused/);
      assert(helper.stubs.showInformationMessage.notCalled);
    });

    test('shows the message of a 500 answer', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(vscode.Uri.file('/tmp/view.json'));
      mockAxios.onPost('/export').reply(500, {
        error: true,
        message: 'Export failed: database is locked',
      });

      await commands.get(COMMANDS.EXPORT_CURRENT_VIEW)();

      assert(helper.stubs.showErrorMessage.calledOnce);
      assert.match(helper.stubs.showErrorMessage.firstCall.args[0], /database is locked/);
    });
  });

  suite('Quick Export Command', () => {
    test('exports JSON to the Downloads folder with default settings', async () => {
      mockAxios.onPost('/export').reply(200, {
        success: true,
        message: 'Export completed successfully',
        data: EXPORT_RESULT,
      });
      helper.stubs.showInformationMessage.resolves(undefined);

      await commands.get(COMMANDS.QUICK_EXPORT)();

      const request = JSON.parse(mockAxios.history.post[0].data);
      assert.strictEqual(path.dirname(request.output_path), path.join(os.homedir(), 'Downloads'));
      assert.match(
        path.basename(request.output_path),
        /^gorev-quick-export-\d{4}-\d{2}-\d{2}\.json$/
      );
      assert.strictEqual(request.format, 'json');
      assert.strictEqual(request.include_templates, false);
      assert.strictEqual(request.include_ai_context, false);
      assert(helper.stubs.showInformationMessage.calledOnce);
    });

    test('reveals the folder when the user asks for it', async () => {
      mockAxios.onPost('/export').reply(200, { success: true, message: 'ok', data: EXPORT_RESULT });
      helper.stubs.showInformationMessage.onCall(0).resolves('Open Folder');

      await commands.get(COMMANDS.QUICK_EXPORT)();

      const [message, ...actions] = helper.stubs.showInformationMessage.firstCall.args;
      assert.match(message, /Quick export completed/);
      assert.deepStrictEqual(actions, ['Open File', 'Open Folder']);
    });

    test('opens the file when the user asks for it', async () => {
      mockAxios.onPost('/export').reply(200, { success: true, message: 'ok', data: EXPORT_RESULT });
      helper.stubs.showInformationMessage.onCall(0).resolves('Open File');

      await commands.get(COMMANDS.QUICK_EXPORT)();

      const request = JSON.parse(mockAxios.history.post[0].data);
      assert.deepStrictEqual(helper.stubs.executeCommand.firstCall.args, [
        'vscode.open',
        vscode.Uri.file(request.output_path),
      ]);
    });

    test('shows the message of a 200 answer that reports no success', async () => {
      mockAxios.onPost('/export').reply(200, { success: false, message: 'Quick export refused' });

      await commands.get(COMMANDS.QUICK_EXPORT)();

      assert.match(helper.stubs.showErrorMessage.firstCall.args[0], /Quick export refused/);
    });

    test('shows the message of a 400 answer', async () => {
      mockAxios.onPost('/export').reply(400, { error: true, message: 'Invalid output path' });

      await commands.get(COMMANDS.QUICK_EXPORT)();

      assert(helper.stubs.showErrorMessage.calledOnce);
      assert.match(helper.stubs.showErrorMessage.firstCall.args[0], /Invalid output path/);
    });

    test('shows a network error', async () => {
      mockAxios.onPost('/export').networkError();

      await commands.get(COMMANDS.QUICK_EXPORT)();

      assert(helper.stubs.showErrorMessage.calledOnce);
      assert.match(helper.stubs.showErrorMessage.firstCall.args[0], /Network Error/);
    });

    test('shows a timeout', async () => {
      mockAxios.onPost('/export').timeout();

      await commands.get(COMMANDS.QUICK_EXPORT)();

      assert(helper.stubs.showErrorMessage.calledOnce);
      assert.match(helper.stubs.showErrorMessage.firstCall.args[0], /timeout/);
    });
  });

  suite('Export option helpers', () => {
    test('requires an output path and a known format', () => {
      const missing = dataCommands.validateExportOptions({ output_path: '' });
      assert.strictEqual(missing.isValid, false);
      assert.strictEqual(missing.errors.length, 1);

      const format = dataCommands.validateExportOptions({
        output_path: '/tmp/out.json',
        format: 'yaml',
      });
      assert.strictEqual(format.isValid, false);
      assert.strictEqual(format.errors.length, 1);

      const range = dataCommands.validateExportOptions({
        output_path: '/tmp/out.json',
        date_range: { from: '2026-02-01', to: '2026-01-01' },
      });
      assert.strictEqual(range.isValid, false);
      assert.strictEqual(range.errors.length, 1);
    });

    test('accepts a valid set of options', () => {
      const valid = dataCommands.validateExportOptions({
        output_path: '/tmp/out.csv',
        format: 'csv',
        date_range: { from: '2026-01-01', to: '2026-02-01' },
      });

      assert.strictEqual(valid.isValid, true);
      assert.deepStrictEqual(valid.errors, []);
    });

    test('estimates the size from the summary and says so when it cannot', async () => {
      mockAxios.onGet('/summary').reply(200, {
        success: true,
        data: { projects: 2, tasks: 2000, templates: 0 },
      });
      assert.strictEqual(await dataCommands.estimateExportSize(mockApiClient, {}), '977 KB');

      mockAxios.onGet('/summary').networkError();
      assert.strictEqual(await dataCommands.estimateExportSize(mockApiClient, {}), 'Unknown');

      mockAxios.onGet('/summary').reply(200, { success: false, message: 'Summary refused' });
      assert.strictEqual(await dataCommands.estimateExportSize(mockApiClient, {}), 'Unknown');

      mockAxios.onGet('/summary').reply(200, {
        success: true,
        data: { projects: 1, tasks: 0, templates: 0 },
      });
      assert.strictEqual(await dataCommands.estimateExportSize(mockApiClient, {}), '200 bytes');

      mockAxios.onGet('/summary').reply(200, {
        success: true,
        data: { projects: 0, tasks: 3000, templates: 0 },
      });
      assert.strictEqual(await dataCommands.estimateExportSize(mockApiClient, {}), '1 MB');
    });
  });
});
