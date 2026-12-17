const assert = require('assert');
const path = require('path');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { createFakeWebviewPanel, lastPosted } = require('../utils/fakeWebviewPanel');
const { initializeL10n } = require('../../dist/utils/l10n');
const { TemplateWizard } = require('../../dist/ui/templateWizard');

const ENGLISH = require('../../l10n/bundle.l10n.json');
const EXTENSION_ROOT = path.resolve(__dirname, '../..');

// The shape the server answers with
const TEMPLATES = [
  {
    id: 'bug',
    name: 'Bug report',
    definition: 'Something is broken',
    default_title: 'Bug',
    description_template: 'Steps: {{steps}}',
    category: 'Bug',
    fields: [
      { name: 'baslik', type: 'text', required: false },
      { name: 'steps', type: 'text', required: true },
    ],
    sample_values: { steps: 'open the app' },
    active: true,
  },
  {
    id: 'feature',
    name: 'Feature',
    definition: 'A new capability',
    default_title: 'Feature',
    description_template: '',
    category: 'Özellik',
    fields: [],
    sample_values: null,
    active: true,
  },
];

suite('TemplateWizard Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let stubs;
  let panel;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    ({ client, mockAxios } = helper.createMockAPIClient());
    stubs = helper.setupCommonStubs();
    sandbox.stub(vscode.commands, 'executeCommand').resolves();
    panel = createFakeWebviewPanel(sandbox);
    await initializeL10n({ extensionPath: EXTENSION_ROOT });
    mockAxios.onGet('/templates').reply(200, { success: true, data: TEMPLATES });
  });

  teardown(() => {
    panel.didDispose?.();
    helper.cleanup();
  });

  /** The wizard loads its templates without awaiting; give that a moment */
  const settle = () => new Promise((resolve) => setImmediate(resolve));

  function show(templateId) {
    return TemplateWizard.show(client, vscode.Uri.file(EXTENSION_ROOT), templateId);
  }

  suite('show', () => {
    test('opens a panel with the wizard page and loads the templates', async () => {
      await show();
      await settle();

      const [viewType, title, column, options] = vscode.window.createWebviewPanel.firstCall.args;
      assert.strictEqual(viewType, 'gorevTemplateWizard');
      assert.strictEqual(title, ENGLISH['templateWizard.title']);
      assert.strictEqual(column, vscode.ViewColumn.One);
      assert.strictEqual(options.enableScripts, true);
      assert(panel.webview.html.includes('/media/templateWizard.js'));
      assert(panel.webview.html.includes('/media/templateWizard.css'));
      assert.deepStrictEqual(lastPosted(panel, 'templatesLoaded').templates, TEMPLATES);
      assert.strictEqual(mockAxios.history.get[0].url, '/templates');
    });

    test('reveals the open panel instead of opening a second one', async () => {
      await show();
      await show('feature');

      assert.strictEqual(vscode.window.createWebviewPanel.callCount, 1);
      assert(panel.reveal.calledOnceWithExactly(vscode.ViewColumn.One));
      assert.strictEqual(lastPosted(panel, 'templateSelected').template.id, 'feature');
    });

    test('opens a new panel once the old one was closed', async () => {
      await show();
      panel.didDispose();
      await show();

      assert.strictEqual(vscode.window.createWebviewPanel.callCount, 2);
    });
  });

  suite('messages from the webview', () => {
    test('loadTemplates asks for a category', async () => {
      await show();
      mockAxios
        .onGet('/templates?kategori=Bug')
        .reply(200, { success: true, data: [TEMPLATES[0]] });

      await panel.onMessage({ command: 'loadTemplates', category: 'Bug' });

      assert.strictEqual(mockAxios.history.get[1].url, '/templates?kategori=Bug');
      assert.deepStrictEqual(lastPosted(panel, 'templatesLoaded').templates, [TEMPLATES[0]]);
    });

    test('searchTemplates filters the templates by name, definition and category', async () => {
      await show();

      await panel.onMessage({ command: 'searchTemplates', query: 'broken' });
      assert.deepStrictEqual(lastPosted(panel, 'searchResults').templates, [TEMPLATES[0]]);

      await panel.onMessage({ command: 'searchTemplates', query: 'özellik' });
      assert.deepStrictEqual(lastPosted(panel, 'searchResults').templates, [TEMPLATES[1]]);

      await panel.onMessage({ command: 'searchTemplates', query: 'nothing' });
      assert.deepStrictEqual(lastPosted(panel, 'searchResults').templates, []);
    });

    test('selectTemplate posts the template, or reports one that does not exist', async () => {
      await show();

      await panel.onMessage({ command: 'selectTemplate', templateId: 'bug' });
      assert.deepStrictEqual(lastPosted(panel, 'templateSelected').template, TEMPLATES[0]);

      await panel.onMessage({ command: 'selectTemplate', templateId: 'nope' });

      assert(
        stubs.showErrorMessage.calledOnceWithExactly(ENGLISH['templateWizard.loadTemplateFailed'])
      );
    });

    test('createTask without a selected template is refused', async () => {
      await show();

      await panel.onMessage({ command: 'createTask', values: { steps: 'x' } });

      assert(stubs.showErrorMessage.calledOnceWithExactly(ENGLISH['templateWizard.notSelected']));
      assert.strictEqual(mockAxios.history.post.length, 0);
    });

    test('createTask reports the required fields that are empty', async () => {
      await show('bug');

      await panel.onMessage({ command: 'createTask', values: { baslik: 'Crash', steps: '' } });

      assert.deepStrictEqual(lastPosted(panel, 'validationError').fields, ['steps']);
      assert.strictEqual(mockAxios.history.post.length, 0);
    });

    test('createTask creates the task from the template and closes the panel', async () => {
      await show('bug');
      mockAxios.onPost('/tasks/from-template').reply(200, { success: true });

      await panel.onMessage({
        command: 'createTask',
        values: { baslik: 'Crash', steps: 'open the app', severity: 5 },
      });

      assert.deepStrictEqual(JSON.parse(mockAxios.history.post[0].data), {
        template_id: 'bug',
        degerler: { baslik: 'Crash', steps: 'open the app', severity: '5' },
      });
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(ENGLISH['templateWizard.taskCreated'])
      );
      assert(panel.dispose.calledOnce);
      assert(vscode.commands.executeCommand.calledOnceWithExactly('gorev.refreshTasks'));
    });

    test('createTask reports a failure of the API', async () => {
      await show('feature');
      mockAxios.onPost('/tasks/from-template').reply(500, { error: true, message: 'boom' });

      await panel.onMessage({ command: 'createTask', values: {} });

      assert(stubs.showErrorMessage.calledOnceWithExactly(ENGLISH['templateWizard.createFailed']));
      assert(panel.dispose.notCalled);
    });

    test('previewTask posts a markdown preview of the values', async () => {
      await show('bug');

      await panel.onMessage({
        command: 'previewTask',
        values: {
          baslik: 'Crash',
          aciklama: 'It crashes',
          oncelik: 'yuksek',
          steps: 'open the app',
        },
      });

      const preview = lastPosted(panel, 'previewGenerated').preview;
      assert(preview.startsWith(`# Crash\n`));
      assert(preview.includes(`## ${ENGLISH['templateWizard.description']}\nIt crashes`));
      assert(preview.includes(`${ENGLISH['templateWizard.priorityLabel']}** yuksek`));
      assert(preview.includes('**steps:** open the app'));
      assert(!preview.includes('**baslik:**'), 'the built-in fields are not repeated as details');
    });

    test('loadFavorites answers with the favorite templates it knows', async () => {
      await show();

      await panel.onMessage({ command: 'loadFavorites' });

      assert.deepStrictEqual(lastPosted(panel, 'favoritesLoaded'), {
        command: 'favoritesLoaded',
        templates: [],
      });
    });

    test('saveAsFavorite confirms the favorite', async () => {
      await show();

      await panel.onMessage({ command: 'saveAsFavorite', templateId: 'bug' });

      assert.deepStrictEqual(lastPosted(panel, 'favoriteAdded'), {
        command: 'favoriteAdded',
        templateId: 'bug',
      });
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(
          ENGLISH['templateWizard.addedToFavorites']
        )
      );
    });
  });
});
