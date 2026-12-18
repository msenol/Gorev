const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { ProjeTreeProvider, ProjeTreeItem } = require('../../dist/providers/projeTreeProvider');
const {
  TemplateTreeProvider,
  TemplateTreeItem,
} = require('../../dist/providers/templateTreeProvider');
const {
  EnhancedGorevTreeProvider,
  TaskTreeViewItem,
} = require('../../dist/providers/enhancedGorevTreeProvider');
const { GorevTreeItem } = require('../../dist/providers/gorevTreeProvider');
const { DragDataType } = require('../../dist/utils/dragDropTypes');
const { RefreshTarget } = require('../../dist/managers/refreshManager');
const { GroupingStrategy } = require('../../dist/models/treeModels');

const ENGLISH = TestHelper.ENGLISH;

// The shapes the server answers with (English field names)
const PROJECT = TestHelper.apiProject();

const TASKS = [
  TestHelper.apiTask('doing-high', {
    status: 'devam_ediyor',
    priority: 'yuksek',
    title: 'Write docs',
  }),
  TestHelper.apiTask('doing-low', { status: 'devam_ediyor', priority: 'dusuk', title: 'Ship it' }),
  TestHelper.apiTask('pending', {
    title: 'Review',
    subtasks: [TestHelper.apiTask('child', { title: 'Child' })],
  }),
];

const TEMPLATE = {
  id: 't1',
  name: 'Bug report',
  definition: 'A bug',
  default_title: 'Bug',
  description_template: 'Steps: {{steps}}',
  category: 'Bug',
  fields: [{ name: 'steps', type: 'text', required: true }],
  sample_values: { steps: 'open the app' },
  active: true,
};

suite('TreeProviders Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    ({ client, mockAxios } = helper.createMockAPIClient());
    helper.stubConnected(client);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('GorevTreeItem', () => {
    test('describes a task with a due date as overdue or due soon within a week', () => {
      sandbox.useFakeTimers({ now: new Date('2026-12-17T04:00:00Z') });
      const item = (days) =>
        new GorevTreeItem(
          {
            id: 't1',
            baslik: 'Due',
            durum: 'beklemede',
            son_tarih: TestHelper.isoDate(days, new Date(2026, 11, 17)),
          },
          vscode.TreeItemCollapsibleState.None
        );

      assert.deepStrictEqual(
        [-3, 0, 7, 8].map((days) => item(days).description),
        ['⚠️ Overdue', '⏰ Due soon', '⏰ Due soon', '']
      );
      assert.strictEqual(item(-3).tooltip.includes('Due'), true);
    });

    test('names the tags of a task without a due date', () => {
      const item = new GorevTreeItem(
        {
          id: 't1',
          baslik: 'Tags',
          durum: 'beklemede',
          etiketler: [
            { id: '1', isim: 'api' },
            { id: '2', isim: 'ui' },
          ],
        },
        vscode.TreeItemCollapsibleState.None
      );

      assert.strictEqual(item.description, '[api, ui]');
    });
  });

  suite('ProjeTreeProvider', () => {
    test('lists the projects of the API and marks the active one', async () => {
      mockAxios.onGet('/projects').reply(200, { success: true, data: [PROJECT] });
      mockAxios.onGet('/active-project').reply(200, { success: true, data: PROJECT });
      const provider = new ProjeTreeProvider(client);

      const items = await provider.getChildren();

      assert.strictEqual(items.length, 1);
      assert(items[0] instanceof ProjeTreeItem);
      assert.strictEqual(items[0].label, 'Website');
      assert.strictEqual(items[0].contextValue, 'project-active');
      assert.strictEqual(
        items[0].description,
        `${ENGLISH['projectTree.active']} • ${ENGLISH['projectTree.tasks'].replace('{0}', '2')}`
      );
      assert.strictEqual(provider.getTreeItem(items[0]), items[0]);
    });

    test('describes a project that is not active', async () => {
      mockAxios.onGet('/projects').reply(200, { success: true, data: [PROJECT] });
      mockAxios.onGet('/active-project').reply(200, { success: true, data: null });
      const items = await new ProjeTreeProvider(client).getChildren();

      assert.strictEqual(items[0].contextValue, 'project');
      assert.strictEqual(items[0].description, ENGLISH['projectTree.tasks'].replace('{0}', '2'));
      assert.strictEqual(items[0].iconPath.id, 'folder');
    });

    test('refresh() reloads and fires a tree change', async () => {
      mockAxios.onGet('/projects').reply(200, { success: true, data: [] });
      mockAxios.onGet('/active-project').reply(200, { success: true, data: null });
      const provider = new ProjeTreeProvider(client);
      const changed = sandbox.stub();
      provider.onDidChangeTreeData(changed);

      await provider.getChildren();
      mockAxios.onGet('/projects').reply(200, { success: true, data: [PROJECT] });
      await provider.refresh();

      assert(changed.calledOnce);
      assert.strictEqual((await provider.getChildren()).length, 1);
    });

    test('tells when the active project changes, and stays silent while it does not', async () => {
      mockAxios.onGet('/projects').reply(200, { success: true, data: [PROJECT] });
      mockAxios.onGet('/active-project').reply(200, { success: true, data: null });
      const provider = new ProjeTreeProvider(client);
      const changed = sandbox.stub();
      provider.onDidChangeActiveProject(changed);

      // None active at first: nothing to tell
      await provider.getChildren();
      assert(changed.notCalled);

      mockAxios.onGet('/active-project').reply(200, { success: true, data: PROJECT });
      await provider.refresh();
      // The same project again
      await provider.refresh();
      assert.deepStrictEqual(changed.args, [[PROJECT.id]]);

      // A read that fails leaves no project active, as far as the tree can tell
      mockAxios.onGet('/active-project').reply(500, { error: true, message: 'down' });
      await provider.refresh();
      mockAxios.onGet('/active-project').reply(200, { success: true, data: PROJECT });
      await provider.refresh();
      assert.deepStrictEqual(changed.args, [[PROJECT.id], [null], [PROJECT.id]]);
    });

    test('shows nothing while not connected', async () => {
      client.isConnected.returns(false);

      assert.deepStrictEqual(await new ProjeTreeProvider(client).getChildren(), []);
      assert.strictEqual(mockAxios.history.get.length, 0);
    });

    test('shows nothing when the API fails', async () => {
      mockAxios.onGet('/projects').reply(500, { error: true, message: 'boom' });

      assert.deepStrictEqual(await new ProjeTreeProvider(client).getChildren(), []);
    });

    test('refreshes projects for the manager', () => {
      const provider = new ProjeTreeProvider(client);

      assert.strictEqual(provider.getName(), 'ProjeTreeProvider');
      assert.strictEqual(provider.supportsTarget(RefreshTarget.PROJECTS), true);
      assert.strictEqual(provider.supportsTarget(RefreshTarget.ALL), true);
      assert.strictEqual(provider.supportsTarget(RefreshTarget.TASKS), false);
    });
  });

  suite('TemplateTreeProvider', () => {
    test('lists the template categories and the templates of a category', async () => {
      mockAxios.onGet('/templates').reply(200, { success: true, data: [TEMPLATE] });
      const provider = new TemplateTreeProvider(client);

      const categories = await provider.getChildren();

      assert.strictEqual(categories.length, 1);
      assert.strictEqual(categories[0].collapsibleState, vscode.TreeItemCollapsibleState.Expanded);
      assert.strictEqual(categories[0].label, 'Bug');
      const templates = await provider.getChildren(categories[0]);

      assert.strictEqual(templates.length, 1);
      assert(templates[0] instanceof TemplateTreeItem);
      assert.strictEqual(templates[0].template.isim, 'Bug report');
      assert.strictEqual(templates[0].template.alanlar[0].isim, 'steps');
      assert.strictEqual(templates[0].template.alanlar[0].tur, 'metin');
      assert.strictEqual(templates[0].contextValue, 'template');
    });

    test('groups templates of several categories in first-seen order', async () => {
      mockAxios.onGet('/templates').reply(200, {
        success: true,
        data: [TEMPLATE, { ...TEMPLATE, id: 't2', name: 'Feature', category: 'Özellik' }],
      });

      const categories = await new TemplateTreeProvider(client).getChildren();

      assert.deepStrictEqual(
        categories.map((c) => c.label),
        ['Bug', 'Özellik']
      );
    });

    test('shows nothing while not connected or when the API fails', async () => {
      client.isConnected.returns(false);
      assert.deepStrictEqual(await new TemplateTreeProvider(client).getChildren(), []);

      client.isConnected.returns(true);
      mockAxios.onGet('/templates').reply(500, { error: true, message: 'boom' });
      assert.deepStrictEqual(await new TemplateTreeProvider(client).getChildren(), []);
    });

    test('refreshes templates for the manager', async () => {
      mockAxios.onGet('/templates').reply(200, { success: true, data: [TEMPLATE] });
      const provider = new TemplateTreeProvider(client);
      const changed = sandbox.stub();
      provider.onDidChangeTreeData(changed);

      await provider.refresh();

      assert(changed.calledOnce);
      assert.strictEqual(provider.getName(), 'TemplateTreeProvider');
      assert.strictEqual(provider.supportsTarget(RefreshTarget.TEMPLATES), true);
      assert.strictEqual(provider.supportsTarget(RefreshTarget.PROJECTS), false);
    });
  });

  suite('EnhancedGorevTreeProvider', () => {
    let provider;

    setup(() => {
      mockAxios.onGet('/projects').reply(200, { success: true, data: [PROJECT] });
      mockAxios.onGet(/\/tasks\?/).reply(200, { success: true, data: TASKS, total: TASKS.length });
      provider = new EnhancedGorevTreeProvider(client);
    });

    teardown(() => {
      provider.dispose();
    });

    test('declares the drag-and-drop mime types of its controller', () => {
      assert.deepStrictEqual([...provider.dropMimeTypes], [DragDataType.Task, DragDataType.Tasks]);
      assert.deepStrictEqual([...provider.dragMimeTypes], [DragDataType.Task, DragDataType.Tasks]);
    });

    test('shows a not-connected item while the client is not connected', async () => {
      client.isConnected.returns(false);

      const items = await provider.getChildren();

      assert.strictEqual(items.length, 1);
      assert.strictEqual(items[0].contextValue, 'empty');
      assert.strictEqual(items[0].label, ENGLISH['enhancedTree.notConnected']);
      assert.strictEqual(mockAxios.history.get.length, 0);
    });

    test('loads the projects and tasks of the API and groups them by status', async () => {
      const items = await provider.getChildren();

      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'get'), [
        '/projects',
        '/tasks?limit=100&offset=0&tum_projeler=true',
      ]);
      assert.deepStrictEqual(
        items.map((item) => item.label),
        [ENGLISH['status.inProgress'], ENGLISH['status.pending']]
      );
      items.forEach((item) => {
        assert(/^group:/.test(item.contextValue), `${item.label} is a group`);
        assert.strictEqual(item.collapsibleState, vscode.TreeItemCollapsibleState.Expanded);
      });
      assert.strictEqual(items[0].description, '2 tasks');
      assert.strictEqual(items[0].contextValue, 'group:status:devam_ediyor');
      assert.strictEqual(provider.getTreeItem(items[0]), items[0]);
    });

    test('a group says how many of its tasks are done once part of them is', async () => {
      mockAxios.onGet(/\/tasks\?/).reply(200, {
        success: true,
        data: [
          ...TASKS,
          TestHelper.apiTask('done-high', { status: 'tamamlandi', priority: 'yuksek' }),
          TestHelper.apiTask('done-late', {
            status: 'tamamlandi',
            due_date: TestHelper.isoDate(-1),
          }),
          TestHelper.apiTask('pending-late', { due_date: TestHelper.isoDate(-2) }),
        ],
        total: 6,
      });
      const descriptions = async (grouping) => {
        provider.setGrouping(grouping);
        return Object.fromEntries(
          (await provider.getChildren()).map((group) => [group.groupKey, group.description])
        );
      };

      assert.deepStrictEqual(await descriptions(GroupingStrategy.ByPriority), {
        yuksek: '1/2 tasks',
        orta: '1/3 tasks',
        dusuk: '1 tasks',
      });
      assert.deepStrictEqual(await descriptions(GroupingStrategy.ByDueDate), {
        overdue: '1/2 tasks • Overdue!',
        'no-due-date': '1/4 tasks',
      });
      // A group where everything is done, or nothing, counts its tasks only
      assert.strictEqual((await descriptions(GroupingStrategy.ByStatus)).tamamlandi, '2 tasks');
    });

    test('pages through the tasks until the total is reached', async () => {
      mockAxios.onGet(/\/tasks\?/).reply((config) => {
        const offset = Number(new URL(config.url, 'http://localhost').searchParams.get('offset'));
        const page = Array.from({ length: offset === 0 ? 100 : 50 }, (_, i) =>
          TestHelper.apiTask(`t${offset + i}`)
        );
        return [200, { success: true, data: page, total: 150 }];
      });

      const groups = await provider.getChildren();

      assert.deepStrictEqual(
        mockAxios.history.get
          .map((request) => request.url)
          .filter((url) => url.startsWith('/tasks')),
        [
          '/tasks?limit=100&offset=0&tum_projeler=true',
          '/tasks?limit=100&offset=100&tum_projeler=true',
        ]
      );
      assert.strictEqual(
        groups.reduce((sum, group) => sum + group.tasks.length, 0),
        150
      );
    });

    test('lists the tasks of a group, highest priority first', async () => {
      const [doing] = await provider.getChildren();

      const items = await provider.getChildren(doing);

      assert(items[0] instanceof TaskTreeViewItem);
      assert.deepStrictEqual(TestHelper.taskIds(items), ['doing-high', 'doing-low']);
      assert.strictEqual(items[0].label, 'Write docs');
      assert.strictEqual(items[0].contextValue, 'task');
      assert.strictEqual(items[0].command.command, 'gorev.showTaskDetail');
      assert.strictEqual(items[0].command.title, ENGLISH['enhancedTree.showTaskDetail']);
      assert.strictEqual(items[0].command.arguments[0], items[0]);
      assert.strictEqual(items[0].iconPath.color.id, 'gorev.highPriorityForeground');
    });

    test('expands a task with subtasks to its subtasks', async () => {
      const [, pending] = await provider.getChildren();
      const [parent] = await provider.getChildren(pending);

      assert.strictEqual(parent.collapsibleState, vscode.TreeItemCollapsibleState.Collapsed);
      const children = await provider.getChildren(parent);
      assert.deepStrictEqual(TestHelper.taskIds(children), ['child']);
      assert.strictEqual(children[0].collapsibleState, vscode.TreeItemCollapsibleState.None);
      assert.deepStrictEqual(await provider.getChildren(children[0]), []);
    });

    test('shows a load-failed item when the API fails', async () => {
      mockAxios.onGet(/\/tasks\?/).reply(500, { error: true, message: 'boom' });

      const items = await provider.getChildren();

      assert.strictEqual(items.length, 1);
      assert.strictEqual(items[0].label, ENGLISH['enhancedTree.loadFailed']);
    });

    test('shows a message when there are no tasks', async () => {
      mockAxios.onGet(/\/tasks\?/).reply(200, { success: true, data: [], total: 0 });

      const items = await provider.getChildren();

      assert.strictEqual(items[0].label, ENGLISH['enhancedTree.noTasks']);
    });

    test('fires a tree change on refresh only when the data changed', async () => {
      const changed = sandbox.stub();
      provider.onDidChangeTreeData(changed);
      await provider.getChildren();

      await provider.refresh();
      assert.strictEqual(changed.callCount, 1);

      await provider.refresh();
      assert.strictEqual(changed.callCount, 1);

      mockAxios.onGet(/\/tasks\?/).reply(200, { success: true, data: [TASKS[0]], total: 1 });
      await provider.refresh();
      assert.strictEqual(changed.callCount, 2);

      await provider.forceRefresh();
      assert.strictEqual(changed.callCount, 3);
    });

    test('filters by a search query and clears the filter', async () => {
      const changed = sandbox.stub();
      provider.onDidChangeTreeData(changed);

      provider.updateFilter({ searchQuery: 'review' });

      assert(changed.calledOnce);
      assert.deepStrictEqual(provider.getFilter(), {
        showAllProjects: true,
        searchQuery: 'review',
      });
      const groups = await provider.getChildren();
      assert.deepStrictEqual(
        groups.map((group) => group.groupKey),
        ['beklemede']
      );
      assert.deepStrictEqual(TestHelper.taskIds(await provider.getChildren(groups[0])), [
        'pending',
      ]);

      provider.updateFilter({ searchQuery: 'nothing matches' });
      const items = await provider.getChildren();
      assert.strictEqual(
        items[0].label,
        ENGLISH['enhancedTree.searchNoResults'].replace('{0}', 'nothing matches')
      );

      provider.clearFilters();
      assert.deepStrictEqual(provider.getFilter(), {});
      assert.strictEqual((await provider.getChildren()).length, 2);
    });
  });
});
