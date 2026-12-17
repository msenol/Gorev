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

// A root with a nested subtask, a subtask whose root is not in the list, and a lone task
const TASKS = [
  apiTask('root', {
    subtasks: [
      apiTask('level1', {
        parent_id: 'root',
        subtasks: [apiTask('level2', { parent_id: 'level1' })],
      }),
    ],
  }),
  apiTask('orphan', { parent_id: 'missing-root' }),
  apiTask('lone', { due_date: '2026-03-01' }),
  apiTask('blocked', { dependency_count: 2, uncompleted_dependency_count: 1 }),
];

const taskIds = (items) => items.map((item) => item.task.id);

suite('EnhancedTreeViewHierarchy Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let provider;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    ({ client, mockAxios } = helper.createMockAPIClient());
    sandbox.stub(client, 'isConnected').returns(true);
    await initializeL10n({ extensionPath: path.resolve(__dirname, '../..') });
    mockAxios.onGet('/projects').reply(200, { success: true, data: [] });
    mockAxios.onGet(/\/tasks\?/).reply(200, { success: true, data: TASKS, total: TASKS.length });
    provider = new EnhancedGorevTreeProvider(client);
    provider.setGrouping(GroupingStrategy.None);
  });

  teardown(() => {
    provider.dispose();
    helper.cleanup();
  });

  suite('without grouping', () => {
    test('shows root tasks and subtasks whose root is missing, not subtasks of a shown root', async () => {
      const items = await provider.getChildren();

      assert(items.every((item) => item instanceof TaskTreeViewItem));
      assert.deepStrictEqual(taskIds(items), ['root', 'lone', 'blocked', 'orphan']);
      assert.strictEqual(items[0].collapsibleState, vscode.TreeItemCollapsibleState.Collapsed);
      assert.strictEqual(items[3].collapsibleState, vscode.TreeItemCollapsibleState.None);
    });

    test('expands a root to its subtasks, level by level', async () => {
      const [root] = await provider.getChildren();
      const [level1] = await provider.getChildren(root);
      const [level2] = await provider.getChildren(level1);

      assert.deepStrictEqual(taskIds(await provider.getChildren(root)), ['level1']);
      assert.strictEqual(level1.task.parent_id, 'root');
      assert.deepStrictEqual(taskIds(await provider.getChildren(level1)), ['level2']);
      assert.deepStrictEqual(await provider.getChildren(level2), []);
    });

    test('sorts the roots by the configured criteria', async () => {
      provider.setSorting(SortingCriteria.CreatedDate, false);
      assert.deepStrictEqual(taskIds(await provider.getChildren()), [
        'root',
        'lone',
        'blocked',
        'orphan',
      ]);

      mockAxios.onGet(/\/tasks\?/).reply(200, {
        success: true,
        data: [
          apiTask('older', { created_at: '2025-01-01T00:00:00Z' }),
          apiTask('newer', { created_at: '2026-06-01T00:00:00Z' }),
        ],
        total: 2,
      });
      await provider.refresh();

      assert.deepStrictEqual(taskIds(await provider.getChildren()), ['newer', 'older']);
    });
  });

  suite('with grouping', () => {
    test('keeps the hierarchy inside a group', async () => {
      provider.setGrouping(GroupingStrategy.ByStatus);
      const [group] = await provider.getChildren();
      const items = await provider.getChildren(group);

      assert.strictEqual(group.groupKey, 'beklemede');
      assert.deepStrictEqual(taskIds(items), ['root', 'lone', 'blocked', 'orphan']);
      assert(items.every((item) => item.parent === group));
    });
  });

  suite('filters', () => {
    test('finds the tasks that depend on others by the counts the API reports', async () => {
      provider.updateFilter({ hasDependency: true });

      assert.deepStrictEqual(taskIds(await provider.getChildren()), ['blocked']);
    });

    test('a search matches the top-level tasks, not the subtasks inside them', async () => {
      provider.updateFilter({ searchQuery: 'Task root' });
      assert.deepStrictEqual(taskIds(await provider.getChildren()), ['root']);

      provider.updateFilter({ searchQuery: 'level2' });
      const items = await provider.getChildren();
      assert.strictEqual(
        items[0].label,
        ENGLISH['enhancedTree.searchNoResults'].replace('{0}', 'level2')
      );
    });
  });
});
