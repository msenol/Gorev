const assert = require('assert');
const path = require('path');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { initializeL10n } = require('../../dist/utils/l10n');
const {
  EnhancedGorevTreeProvider,
  TaskTreeViewItem,
} = require('../../dist/providers/enhancedGorevTreeProvider');
const { GroupingStrategy, SortingCriteria } = require('../../dist/models/treeModels');

const ENGLISH = require('../../l10n/bundle.l10n.json');
const { RefreshManager, RefreshTarget } = require('../../dist/managers/refreshManager');

const PROJECT = {
  id: 'p1',
  name: 'Website',
  definition: '',
  created_at: '2026-01-01T00:00:00Z',
  task_count: 3,
};

function apiTask(id, overrides = {}) {
  return {
    id,
    title: `Task ${id}`,
    description: '',
    status: 'beklemede',
    priority: 'orta',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    project_id: 'p1',
    ...overrides,
  };
}

const TASKS = [
  apiTask('high', { status: 'devam_ediyor', priority: 'yuksek' }),
  apiTask('low', { status: 'devam_ediyor', priority: 'dusuk' }),
  apiTask('other-project', { project_id: 'p2' }),
];

const taskIds = (items) => items.map((item) => item.task.id);

suite('EnhancedGorevTreeProvider Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let provider;
  let today;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    ({ client, mockAxios } = helper.createMockAPIClient());
    sandbox.stub(client, 'isConnected').returns(true);
    await initializeL10n({ extensionPath: path.resolve(__dirname, '../..') });
    mockAxios.onGet('/projects').reply(200, { success: true, data: [PROJECT] });
    mockAxios.onGet(/\/tasks\?/).reply(200, { success: true, data: TASKS, total: TASKS.length });
    provider = new EnhancedGorevTreeProvider(client);
  });

  teardown(() => {
    provider.dispose();
    helper.cleanup();
  });

  suite('configuration', () => {
    test('regroups and resorts on demand and tells the event handlers', async () => {
      const events = { grouping: sandbox.stub(), sorting: sandbox.stub(), filter: sandbox.stub() };
      provider.setEventHandlers({
        onGroupingChanged: events.grouping,
        onSortingChanged: events.sorting,
        onFilterChanged: events.filter,
      });

      provider.setGrouping(GroupingStrategy.ByPriority);
      provider.setSorting(SortingCriteria.Title, true);
      provider.updateFilter({ oncelik: 'yuksek' });

      assert(events.grouping.calledWithExactly(GroupingStrategy.ByPriority));
      assert(events.sorting.calledWithExactly(SortingCriteria.Title, true));
      assert.deepStrictEqual(events.filter.firstCall.args[0], {
        showAllProjects: true,
        oncelik: 'yuksek',
      });

      const groups = await provider.getChildren();
      assert.deepStrictEqual(
        groups.map((group) => group.groupKey),
        ['yuksek']
      );
      assert.strictEqual(groups[0].collapsibleState, vscode.TreeItemCollapsibleState.Expanded);
      assert.deepStrictEqual(taskIds(await provider.getChildren(groups[0])), ['high']);
    });

    test('names project groups after the project and tells the controller the grouping', async () => {
      const setGrouping = sandbox.stub(provider.dragDropController, 'setGroupingStrategy');

      provider.setGrouping(GroupingStrategy.ByProject);

      const groups = await provider.getChildren();

      assert(setGrouping.calledWithExactly(GroupingStrategy.ByProject));
      assert.deepStrictEqual(
        groups.map((group) => [group.label, group.groupKey]),
        [
          ['Website', 'p1'],
          ['p2', 'p2'],
        ]
      );
      assert.strictEqual(groups[0].contextValue, 'group:project:p1');
    });

    test('hides completed tasks when they are configured away', async () => {
      mockAxios.onGet(/\/tasks\?/).reply(200, {
        success: true,
        data: [...TASKS, apiTask('done', { status: 'tamamlandi' })],
        total: 4,
      });
      const config = vscode.workspace.getConfiguration('gorev.treeView');
      await config.update('showCompleted', false, vscode.ConfigurationTarget.Global);

      try {
        const groups = await provider.getChildren();
        assert(!groups.some((group) => group.groupKey === 'tamamlandi'));
      } finally {
        await config.update('showCompleted', undefined, vscode.ConfigurationTarget.Global);
      }
    });
  });

  suite('selection', () => {
    async function groupItems() {
      const [doing] = await provider.getChildren();
      return provider.getChildren(doing);
    }

    test('selects one task, then toggles more with multi-select', async () => {
      const items = await groupItems();
      const selected = sandbox.stub();
      provider.setEventHandlers({ onTaskSelected: selected, onTasksSelected: selected });

      provider.selectTask('high');

      assert.deepStrictEqual(
        provider.getSelectedTasks().map((t) => t.id),
        ['high']
      );
      assert.strictEqual(items[0].parent.groupKey, 'devam_ediyor');
      assert(selected.calledOnce);
      assert.strictEqual(selected.firstCall.args[0].id, 'high');

      provider.selectTask('low', true);
      assert.deepStrictEqual(
        provider
          .getSelectedTasks()
          .map((t) => t.id)
          .sort(),
        ['high', 'low']
      );
      const reselected = await groupItems();
      assert(reselected.every((item) => item.contextValue === 'task:selected'));

      provider.selectTask('high', true);
      assert.deepStrictEqual(
        provider.getSelectedTasks().map((t) => t.id),
        ['low']
      );
    });

    test('selects the tasks between the anchor and a shift-clicked task', async () => {
      await groupItems();

      provider.selectTask('high');
      provider.selectTask('other-project', false, true);

      assert.deepStrictEqual(
        provider.getSelectedTasks().map((t) => t.id),
        ['high', 'low', 'other-project']
      );
    });

    test('clearSelection() empties the selection', async () => {
      await groupItems();
      provider.selectTask('high');

      provider.clearSelection();

      assert.deepStrictEqual(provider.getSelectedTasks(), []);
      assert((await groupItems()).every((item) => item.contextValue === 'task'));
    });
  });

  suite('events', () => {
    test('collapses a group whose expansion is toggled', async () => {
      const collapsed = sandbox.stub();
      const expanded = sandbox.stub();
      provider.setEventHandlers({ onGroupCollapsed: collapsed, onGroupExpanded: expanded });

      provider.toggleGroupExpansion('devam_ediyor');
      provider.toggleGroupExpansion('devam_ediyor');

      const [group] = await provider.getChildren();

      assert(collapsed.calledOnceWithExactly('devam_ediyor'));
      assert(expanded.calledOnceWithExactly('devam_ediyor'));
      assert.strictEqual(group.collapsibleState, vscode.TreeItemCollapsibleState.Expanded);
    });
  });

  suite('drag and drop', () => {
    test('delegates drag and drop to its controller', async () => {
      const items = [new TaskTreeViewItem(TASKS[0], { selectedTasks: new Set() })];
      const transfer = new vscode.DataTransfer();
      const target = { task: TASKS[1] };
      const handleDrag = sandbox.stub(provider.dragDropController, 'handleDrag').resolves();
      const handleDrop = sandbox.stub(provider.dragDropController, 'handleDrop').resolves();

      await provider.handleDrag(items, transfer, undefined);
      await provider.handleDrop(target, transfer, undefined);

      assert(handleDrag.calledOnceWithExactly(items, transfer, undefined));
      assert(handleDrop.calledOnceWithExactly(target, transfer, undefined));
    });
  });

  suite('due dates', () => {
    /** A pending task due on the given date, read at its description and tooltip */
    function due(son_tarih, durum = 'beklemede') {
      const item = new TaskTreeViewItem(
        { id: 'due', baslik: 'Due', durum, oncelik: 'orta', son_tarih },
        {
          selectedTasks: new Set(),
        }
      );
      return {
        description: item.description.split(' │ ')[1] || '',
        tooltip: item.tooltip.value.match(/\*\*Son Tarih:\*\* (.*)/)[1],
      };
    }

    setup(() => {
      sandbox.useFakeTimers({ now: new Date('2026-12-17T04:00:00Z') });
      today = (days) => TestHelper.isoDate(days, new Date(2026, 11, 17));
    });

    test('a pending task is described by how far off its due date is', () => {
      assert.deepStrictEqual(
        [-3, 0, 1, 7, 8].map((days) => due(today(days)).description),
        ['📅 3g gecikmiş!', '📅 Bugün!', '📅 Yarın', '📅 7g kaldı', '📅 25 Ara']
      );
      assert.deepStrictEqual(
        [-3, 0, 1, 7, 8].map((days) => due(today(days)).tooltip),
        [
          `⚠️ <span style="color: red">${ENGLISH['enhancedTree.daysOverdue'].replace('{0}', '3')}</span>`,
          `📅 <span style="color: orange">${ENGLISH['enhancedTree.today']}</span>`,
          `📅 <span style="color: orange">${ENGLISH['enhancedTree.tomorrow']}</span>`,
          `📅 ${ENGLISH['enhancedTree.daysLeft'].replace('{0}', '7')}`,
          '25 Aralık 2026 Cuma',
        ]
      );
    });

    test('a completed task shows the date only', () => {
      assert.deepStrictEqual(due(today(-3), 'tamamlandi'), {
        description: '',
        tooltip: '14 Aralık 2026 Pazartesi',
      });
    });
  });

  suite('lifecycle', () => {
    test('is a refresh provider for tasks', () => {
      assert.strictEqual(provider.getName(), 'EnhancedGorevTreeProvider');
      assert.strictEqual(provider.supportsTarget(RefreshTarget.TASKS), true);
      assert.strictEqual(provider.supportsTarget(RefreshTarget.ALL), true);
      assert.strictEqual(provider.supportsTarget(RefreshTarget.TEMPLATES), false);
    });

    test('clearCache() empties the caches', async () => {
      await provider.getChildren();

      provider.clearCache();

      assert.deepStrictEqual(provider.getCacheStats(), {
        treeDataSize: 0,
        expansionStateSize: 0,
      });
    });

    test('dispose() disposes its listener for configuration changes', () => {
      const listener = { dispose: sandbox.stub() };
      sandbox.stub(vscode.workspace, 'onDidChangeConfiguration').returns(listener);

      new EnhancedGorevTreeProvider(client).dispose();

      assert(listener.dispose.calledOnce);
    });

    test('dispose() removes the provider from the refresh manager', () => {
      const unregister = sandbox.stub(RefreshManager.getInstance(), 'unregisterProvider');

      provider.dispose();

      assert(unregister.calledOnceWithExactly(provider));
    });
  });
});
