const assert = require('assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const ENGLISH = TestHelper.ENGLISH;
const { createFakeWebviewPanel, lastPosted } = require('../utils/fakeWebviewPanel');

const { COMMANDS } = require('../../dist/utils/constants');
const { registerTemplateCommands } = require('../../dist/commands/templateCommands');
const { TemplateWizard } = require('../../dist/ui/templateWizard');
const { RefreshManager, RefreshTarget } = require('../../dist/managers/refreshManager');
const { TemplateTreeItem } = require('../../dist/providers/templateTreeProvider');

const BUG = {
  id: 'tpl-bug',
  name: 'Bug fix',
  definition: 'Something is broken',
  alias: 'bug',
  category: 'development',
  fields: [
    { name: 'hata', type: 'text', required: true },
    { name: 'onem', type: 'select', required: false, options: ['dusuk', 'yuksek'] },
  ],
  sample_values: { hata: 'Login fails' },
  active: true,
};
const FEATURE = {
  id: 'tpl-feature',
  name: 'Feature',
  definition: 'A new feature',
  alias: 'feature',
  category: 'development',
  fields: null,
  active: true,
};

function templateItem(template) {
  return new TemplateTreeItem({
    id: template.id,
    isim: template.name,
    tanim: template.definition,
    varsayilan_baslik: '',
    aciklama_template: template.definition,
    alanlar: [],
    ornek_degerler: {},
    kategori: 'development',
    aktif: true,
  });
}

function listTemplates(mockAxios, templates) {
  mockAxios.onGet('/templates').reply(200, { success: true, data: templates });
}

suite('TemplateCommands Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let providers;
  let commands;
  let panel;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();
    helper.stubExecuteCommand();

    ({ client, mockAxios } = helper.createMockAPIClient());

    commands = helper.captureCommands();
    providers = helper.fakeProviders();
    panel = createFakeWebviewPanel(sandbox);
    registerTemplateCommands(helper.createMockContext(), client, providers);
  });

  teardown(() => {
    panel.didDispose?.();
    helper.cleanup();
  });

  suite('registration', () => {
    test('registers the template commands', () => {
      assert.deepStrictEqual(
        [...commands.keys()].sort(),
        [
          COMMANDS.OPEN_TEMPLATE_WIZARD,
          COMMANDS.CREATE_FROM_TEMPLATE,
          COMMANDS.QUICK_CREATE_FROM_TEMPLATE,
          COMMANDS.REFRESH_TEMPLATES,
          COMMANDS.INIT_DEFAULT_TEMPLATES,
          COMMANDS.SHOW_TEMPLATE_DETAILS,
          COMMANDS.EXPORT_TEMPLATE,
        ].sort()
      );
    });
  });

  suite('openTemplateWizard', () => {
    test('opens the wizard on the given template', async () => {
      listTemplates(mockAxios, [BUG, FEATURE]);

      await commands.get(COMMANDS.OPEN_TEMPLATE_WIZARD)('tpl-feature');

      assert.strictEqual(vscode.window.createWebviewPanel.firstCall.args[0], 'gorevTemplateWizard');
      assert.strictEqual(lastPosted(panel, 'templateSelected').template.id, 'tpl-feature');
      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, []);
    });

    test('opens the wizard without a template', async () => {
      await commands.get(COMMANDS.OPEN_TEMPLATE_WIZARD)();

      assert.strictEqual(vscode.window.createWebviewPanel.firstCall.args[0], 'gorevTemplateWizard');
    });
  });

  suite('createFromTemplate', () => {
    test('opens the wizard on the template of the item', async () => {
      listTemplates(mockAxios, [BUG, FEATURE]);

      await commands.get(COMMANDS.CREATE_FROM_TEMPLATE)(templateItem(BUG));

      assert.strictEqual(lastPosted(panel, 'templateSelected').template.id, 'tpl-bug');
    });

    test('opens the wizard without a template when no item is given', async () => {
      await commands.get(COMMANDS.CREATE_FROM_TEMPLATE)();

      assert.deepStrictEqual(helper.stubs.executeCommand.args, [[COMMANDS.OPEN_TEMPLATE_WIZARD]]);
    });
  });

  suite('quickCreateFromTemplate', () => {
    test('offers the templates and opens the chosen one', async () => {
      listTemplates(mockAxios, [BUG, FEATURE]);
      const offered = helper.pickQuickPick(0, 1);

      await commands.get(COMMANDS.QUICK_CREATE_FROM_TEMPLATE)();

      assert.deepStrictEqual(
        offered[0].map((item) => [item.label, item.description, item.detail]),
        [
          ['Bug fix', 'development', 'Something is broken'],
          ['Feature', 'development', 'A new feature'],
        ]
      );
      assert.strictEqual(helper.stubs.showQuickPick.firstCall.args[1].matchOnDetail, true);
      assert.strictEqual(lastPosted(panel, 'templateSelected').template.id, 'tpl-feature');
    });

    test('lists a template that the server sends without fields', async () => {
      listTemplates(mockAxios, [FEATURE]);
      const offered = helper.pickQuickPick(0, () => undefined);

      await commands.get(COMMANDS.QUICK_CREATE_FROM_TEMPLATE)();

      assert.deepStrictEqual(
        offered[0].map((item) => item.template.alanlar),
        [[]]
      );
    });

    test('does not open the wizard when the pick is dismissed', async () => {
      listTemplates(mockAxios, [BUG]);
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.QUICK_CREATE_FROM_TEMPLATE)();

      assert(vscode.window.createWebviewPanel.notCalled);
    });

    test('tells when the server has no template', async () => {
      listTemplates(mockAxios, []);

      await commands.get(COMMANDS.QUICK_CREATE_FROM_TEMPLATE)();

      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['template.noTemplatesDefined']],
      ]);
      assert(helper.stubs.showQuickPick.notCalled);
    });

    test('shows the error of the server', async () => {
      mockAxios.onGet('/templates').reply(500, { error: true, message: 'down' });

      await commands.get(COMMANDS.QUICK_CREATE_FROM_TEMPLATE)();

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [`${ENGLISH['template.listLoadFailed']}: down`],
      ]);
    });
  });

  suite('refreshTemplates', () => {
    let provider;

    setup(() => {
      provider = {
        refresh: sandbox.stub().resolves(),
        getName: () => 'test templates',
        supportsTarget: (target) => target === RefreshTarget.TEMPLATES,
      };
      RefreshManager.getInstance().registerProvider([RefreshTarget.TEMPLATES], provider);
    });

    teardown(() => {
      RefreshManager.getInstance().unregisterProvider(provider);
    });

    test('refreshes the template providers through the refresh manager', async () => {
      await commands.get(COMMANDS.REFRESH_TEMPLATES)();

      assert(provider.refresh.calledOnce);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['template.refreshed']],
      ]);
    });
  });

  suite('initDefaultTemplates', () => {
    test('loads the defaults after the confirmation', async () => {
      mockAxios.onPost('/api/v1/template/init').reply(200, { success: true });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['template.initConfirmYes']);

      await commands.get(COMMANDS.INIT_DEFAULT_TEMPLATES)();

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [ENGLISH['template.initConfirm'], { modal: true }, ENGLISH['template.initConfirmYes']],
      ]);
      assert.deepStrictEqual(
        mockAxios.history.post.map((request) => [request.url, JSON.parse(request.data)]),
        [['/api/v1/template/init', {}]]
      );
      assert(providers.templateTreeProvider.refresh.calledOnce);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['template.defaultsLoaded']],
      ]);
    });

    test('keeps the templates when the confirmation is declined', async () => {
      helper.stubs.showWarningMessage.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.INIT_DEFAULT_TEMPLATES)();

      assert.strictEqual(mockAxios.history.post.length, 0);
      assert(providers.templateTreeProvider.refresh.notCalled);
    });

    test('shows the error of the server', async () => {
      mockAxios.onPost('/api/v1/template/init').reply(500, { error: true, message: 'exists' });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['template.initConfirmYes']);

      await commands.get(COMMANDS.INIT_DEFAULT_TEMPLATES)();

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['template.initFailed']],
      ]);
      assert(providers.templateTreeProvider.refresh.notCalled);
    });
  });

  suite('showTemplateDetails', () => {
    test('shows the details of the template of the item', async () => {
      await commands.get(COMMANDS.SHOW_TEMPLATE_DETAILS)(templateItem(BUG));

      const [viewType, title] = vscode.window.createWebviewPanel.firstCall.args;
      assert.strictEqual(viewType, 'templateDetails');
      assert.strictEqual(title, 'Bug fix');
      assert(panel.webview.html.includes('<h1>Bug fix</h1>'));
      assert(panel.webview.html.includes('Something is broken'));
    });

    test('does nothing without an item', async () => {
      await commands.get(COMMANDS.SHOW_TEMPLATE_DETAILS)();

      assert(vscode.window.createWebviewPanel.notCalled);
    });
  });

  suite('exportTemplate', () => {
    let exportDir;

    setup(() => {
      exportDir = fs.mkdtempSync(path.join(os.tmpdir(), 'gorev-export-'));
    });

    teardown(() => {
      fs.rmSync(exportDir, { recursive: true, force: true });
    });

    test('writes the template as JSON to the chosen file', async () => {
      const target = vscode.Uri.file(path.join(exportDir, 'Bug_fix.json'));
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(target);
      const item = templateItem(BUG);

      await commands.get(COMMANDS.EXPORT_TEMPLATE)(item);

      const [options] = vscode.window.showSaveDialog.firstCall.args;
      assert.strictEqual(options.defaultUri.path, '/Bug_fix.json');
      assert.deepStrictEqual(JSON.parse(fs.readFileSync(target.fsPath, 'utf-8')), item.template);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['template.exported']],
      ]);
    });

    test('writes nothing when the dialog is cancelled', async () => {
      sandbox.stub(vscode.window, 'showSaveDialog').resolves(undefined);

      await commands.get(COMMANDS.EXPORT_TEMPLATE)(templateItem(BUG));

      assert.deepStrictEqual(fs.readdirSync(exportDir), []);
      assert(helper.stubs.showInformationMessage.notCalled);
    });

    test('does nothing without an item', async () => {
      const saveDialog = sandbox.stub(vscode.window, 'showSaveDialog');

      await commands.get(COMMANDS.EXPORT_TEMPLATE)();

      assert(saveDialog.notCalled);
    });
  });
});
