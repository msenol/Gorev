const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const {
  EnhancedGorevTreeProvider,
  TaskTreeViewItem,
} = require('../../dist/providers/enhancedGorevTreeProvider');
const { GroupingStrategy, SortingCriteria } = require('../../dist/models/treeModels');

const ENGLISH = TestHelper.ENGLISH;

// A root with a nested subtask, a subtask whose root is not in the list, and a lone task
const TASKS = [
  TestHelper.apiTask('root', {
    subtasks: [
      TestHelper.apiTask('level1', {
        parent_id: 'root',
        subtasks: [TestHelper.apiTask('level2', { parent_id: 'level1' })],
      }),
    ],
  }),
  TestHelper.apiTask('orphan', { parent_id: 'missing-root' }),
  TestHelper.apiTask('lone', { due_date: '2026-03-01' }),
  TestHelper.apiTask('blocked', { dependency_count: 2, uncompleted_dependency_count: 1 }),
];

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
    helper.stubConnected(client);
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
      assert.deepStrictEqual(TestHelper.taskIds(items), ['root', 'lone', 'blocked', 'orphan']);
      // Every item carries the uri of its task, the one its decoration is asked for
      assert.deepStrictEqual(
        items.map((item) => item.resourceUri.toString()),
        ['root', 'lone', 'blocked', 'orphan'].map((id) => `gorev:task/${id}`)
      );
      assert.strictEqual(items[0].collapsibleState, vscode.TreeItemCollapsibleState.Collapsed);
      assert.strictEqual(items[3].collapsibleState, vscode.TreeItemCollapsibleState.None);
    });

    test('expands a root to its subtasks, level by level', async () => {
      const [root] = await provider.getChildren();
      const [level1] = await provider.getChildren(root);
      const [level2] = await provider.getChildren(level1);

      assert.deepStrictEqual(TestHelper.taskIds(await provider.getChildren(root)), ['level1']);
      assert.strictEqual(level1.task.parent_id, 'root');
      assert.deepStrictEqual(TestHelper.taskIds(await provider.getChildren(level1)), ['level2']);
      assert.deepStrictEqual(await provider.getChildren(level2), []);
    });

    test('sorts the roots by the configured criteria', async () => {
      provider.setSorting(SortingCriteria.CreatedDate, false);
      assert.deepStrictEqual(TestHelper.taskIds(await provider.getChildren()), [
        'root',
        'lone',
        'blocked',
        'orphan',
      ]);

      mockAxios.onGet(/\/tasks\?/).reply(200, {
        success: true,
        data: [
          TestHelper.apiTask('older', { created_at: '2025-01-01T00:00:00Z' }),
          TestHelper.apiTask('newer', { created_at: '2026-06-01T00:00:00Z' }),
        ],
        total: 2,
      });
      await provider.refresh();

      assert.deepStrictEqual(TestHelper.taskIds(await provider.getChildren()), ['newer', 'older']);
    });
  });

  suite('with grouping', () => {
    test('keeps the hierarchy inside a group', async () => {
      provider.setGrouping(GroupingStrategy.ByStatus);
      const [group] = await provider.getChildren();
      const items = await provider.getChildren(group);

      assert.strictEqual(group.groupKey, 'beklemede');
      assert.deepStrictEqual(TestHelper.taskIds(items), ['root', 'lone', 'blocked', 'orphan']);
      assert(items.every((item) => item.parent === group));
    });
  });

  suite('filters', () => {
    test('finds the tasks that depend on others by the counts the API reports', async () => {
      provider.updateFilter({ hasDependency: true });

      assert.deepStrictEqual(TestHelper.taskIds(await provider.getChildren()), ['blocked']);
    });

    test('a search matches the top-level tasks, not the subtasks inside them', async () => {
      provider.updateFilter({ searchQuery: 'Task root' });
      assert.deepStrictEqual(TestHelper.taskIds(await provider.getChildren()), ['root']);

      provider.updateFilter({ searchQuery: 'level2' });
      const items = await provider.getChildren();
      assert.strictEqual(
        items[0].label,
        ENGLISH['enhancedTree.searchNoResults'].replace('{0}', 'level2')
      );
    });
  });
});
