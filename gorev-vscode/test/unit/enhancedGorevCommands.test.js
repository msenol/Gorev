const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const ENGLISH = TestHelper.ENGLISH;

const { COMMANDS } = require('../../dist/utils/constants');
const { registerEnhancedGorevCommands } = require('../../dist/commands/enhancedGorevCommands');

const TASKS = [
  TestHelper.apiTask({ id: 'a', title: 'First' }),
  TestHelper.apiTask({ id: 'b', title: 'Second' }),
];

const byValue = (value) => (items) => items.find((item) => item.value === value);

function labels(items) {
  return items.map((item) => item.label);
}

function updatedStatuses(mockAxios) {
  return mockAxios.history.put.map((request) => ({
    url: request.url,
    body: JSON.parse(request.data),
  }));
}

suite('EnhancedGorevCommands Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let tree;
  let commands;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();

    ({ client, mockAxios } = helper.createMockAPIClient());

    commands = helper.captureCommands();
    const providers = helper.fakeProviders();
    tree = providers.gorevTreeProvider;
    registerEnhancedGorevCommands(helper.createMockContext(), client, providers);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('registration', () => {
    test('registers the enhanced task commands', () => {
      assert.deepStrictEqual(
        [...commands.keys()].sort(),
        [
          COMMANDS.SELECT_TASK,
          COMMANDS.SET_GROUPING,
          COMMANDS.SET_SORTING,
          COMMANDS.FILTER_TASKS,
          COMMANDS.CLEAR_FILTER,
          COMMANDS.TOGGLE_SHOW_COMPLETED,
          COMMANDS.SELECT_ALL,
          COMMANDS.DESELECT_ALL,
          COMMANDS.BULK_UPDATE_STATUS,
          COMMANDS.BULK_DELETE,
        ].sort()
      );
    });
  });

  suite('selectTask', () => {
    test('selects a task', () => {
      commands.get(COMMANDS.SELECT_TASK)('a');

      assert.deepStrictEqual(tree.selectTask.args, [['a', false, false]]);
    });

    test('adds to the selection with ctrl or meta and selects a range with shift', () => {
      commands.get(COMMANDS.SELECT_TASK)('a', { ctrlKey: true });
      commands.get(COMMANDS.SELECT_TASK)('b', { metaKey: true });
      commands.get(COMMANDS.SELECT_TASK)('b', { shiftKey: true });

      assert.deepStrictEqual(tree.selectTask.args, [
        ['a', true, false],
        ['b', true, false],
        ['b', false, true],
      ]);
    });
  });

  suite('setGrouping', () => {
    test('applies the chosen strategy', async () => {
      const offered = helper.pickQuickPick(0, 3);

      await commands.get(COMMANDS.SET_GROUPING)();

      assert.deepStrictEqual(labels(offered[0]), [
        ENGLISH['grouping.none'],
        ENGLISH['grouping.byStatus'],
        ENGLISH['grouping.byPriority'],
        ENGLISH['grouping.byProject'],
        ENGLISH['grouping.byTag'],
        ENGLISH['grouping.byDueDate'],
      ]);
      assert.deepStrictEqual(tree.setGrouping.args, [[offered[0][3].value]]);
    });

    test('keeps the strategy when the pick is dismissed', async () => {
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.SET_GROUPING)();

      assert(tree.setGrouping.notCalled);
    });
  });

  suite('setSorting', () => {
    test('applies the chosen criterion and order', async () => {
      const criteria = helper.pickQuickPick(0, 2);
      const orders = helper.pickQuickPick(1, 1);

      await commands.get(COMMANDS.SET_SORTING)();

      assert.deepStrictEqual(labels(criteria[0]), [
        ENGLISH['sorting.byTitle'],
        ENGLISH['sorting.byPriority'],
        ENGLISH['sorting.byDueDate'],
        ENGLISH['sorting.byCreatedDate'],
        ENGLISH['sorting.byStatus'],
      ]);
      assert.deepStrictEqual(labels(orders[0]), [
        ENGLISH['sorting.ascending'],
        ENGLISH['sorting.descending'],
      ]);
      assert.deepStrictEqual(tree.setSorting.args, [[criteria[0][2].value, false]]);
    });

    test('keeps the sorting when no criterion is picked', async () => {
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.SET_SORTING)();

      assert(helper.stubs.showQuickPick.calledOnce);
      assert(tree.setSorting.notCalled);
    });

    test('keeps the sorting when no order is picked', async () => {
      helper.stubs.showQuickPick.onFirstCall().resolves({ value: 'title' });
      helper.stubs.showQuickPick.onSecondCall().resolves(undefined);

      await commands.get(COMMANDS.SET_SORTING)();

      assert(tree.setSorting.notCalled);
    });
  });

  suite('filterTasks', () => {
    const actions = [
      ['search', 'filter.searchByText'],
      ['status', 'filter.byStatus'],
      ['priority', 'filter.byPriority'],
      ['tag', 'filter.byTag'],
      ['dueDate', 'filter.byDueDate'],
      ['quick', 'filter.quickFilters'],
    ];

    const pickAction = (value) => helper.pickQuickPick(0, byValue(value));

    test('offers the filter types', async () => {
      const offered = pickAction('status');
      helper.stubs.showQuickPick.onSecondCall().resolves(undefined);

      await commands.get(COMMANDS.FILTER_TASKS)();

      assert.deepStrictEqual(
        labels(offered[0]),
        actions.map(([, key]) => ENGLISH[key])
      );
    });

    test('does nothing when no filter type is picked', async () => {
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.FILTER_TASKS)();

      assert(tree.updateFilter.notCalled);
    });

    test('filters by the search text', async () => {
      pickAction('search');
      helper.stubs.showInputBox.onFirstCall().resolves('login');

      await commands.get(COMMANDS.FILTER_TASKS)();

      assert.strictEqual(
        helper.stubs.showInputBox.firstCall.args[0].prompt,
        ENGLISH['filter.searchPrompt']
      );
      assert.deepStrictEqual(tree.updateFilter.args, [[{ searchQuery: 'login' }]]);
    });

    test('filters by the first status that is picked', async () => {
      pickAction('status');
      const statuses = helper.pickQuickPick(1, (items) => [items[1], items[2]]);

      await commands.get(COMMANDS.FILTER_TASKS)();

      assert.strictEqual(helper.stubs.showQuickPick.secondCall.args[1].canPickMany, true);
      assert.deepStrictEqual(
        statuses[0].map((item) => [item.label, item.picked]),
        [
          [ENGLISH['status.pending'], true],
          [ENGLISH['status.inProgress'], true],
          [ENGLISH['status.completed'], false],
        ]
      );
      assert.deepStrictEqual(tree.updateFilter.args, [[{ durum: 'devam_ediyor' }]]);
    });

    test('filters by the first priority that is picked', async () => {
      pickAction('priority');
      const priorities = helper.pickQuickPick(1, (items) => [items[2]]);

      await commands.get(COMMANDS.FILTER_TASKS)();

      assert.deepStrictEqual(labels(priorities[0]), [
        ENGLISH['priority.high'],
        ENGLISH['priority.medium'],
        ENGLISH['priority.low'],
      ]);
      assert.deepStrictEqual(tree.updateFilter.args, [[{ oncelik: 'dusuk' }]]);
    });

    test('filters by the tag that is entered', async () => {
      pickAction('tag');
      helper.stubs.showInputBox.onFirstCall().resolves('urgent');

      await commands.get(COMMANDS.FILTER_TASKS)();

      assert.deepStrictEqual(tree.updateFilter.args, [[{ tags: ['urgent'] }]]);
    });

    suite('by due date', () => {
      const dueCases = [
        ['overdue', { dueDateRange: { end: new Date(2026, 5, 15) } }],
        ['today', { dueDateRange: { start: new Date(2026, 5, 15), end: new Date(2026, 5, 16) } }],
        ['week', { dueDateRange: { start: new Date(2026, 5, 15), end: new Date(2026, 5, 22) } }],
        ['month', { dueDateRange: { start: new Date(2026, 5, 15), end: new Date(2026, 6, 15) } }],
        ['hasDue', {}],
        ['noDue', {}],
      ];

      setup(() => {
        sandbox.useFakeTimers({ now: new Date(2026, 5, 15, 10, 30), toFake: ['Date'] });
      });

      for (const [value, filter] of dueCases) {
        test(`filters by "${value}"`, async () => {
          pickAction('dueDate');
          helper.pickQuickPick(1, byValue(value));

          await commands.get(COMMANDS.FILTER_TASKS)();

          assert.deepStrictEqual(tree.updateFilter.args, [[filter]]);
        });
      }
    });

    suite('quick filters', () => {
      const quickCases = [
        ['highPriority', { oncelik: 'yuksek' }],
        ['overdue', { overdue: true }],
        ['inProgress', { durum: 'devam_ediyor' }],
        ['completedToday', { durum: 'tamamlandi' }],
      ];

      for (const [value, filter] of quickCases) {
        test(`filters by "${value}"`, async () => {
          pickAction('quick');
          helper.pickQuickPick(1, byValue(value));

          await commands.get(COMMANDS.FILTER_TASKS)();

          assert.deepStrictEqual(tree.updateFilter.args, [[filter]]);
        });
      }

      test('filters by "today"', async () => {
        sandbox.useFakeTimers({ now: new Date(2026, 5, 15, 10, 30), toFake: ['Date'] });
        pickAction('quick');
        helper.pickQuickPick(1, byValue('today'));

        await commands.get(COMMANDS.FILTER_TASKS)();

        assert.deepStrictEqual(tree.updateFilter.args, [
          [
            {
              dueDateRange: {
                start: new Date(2026, 5, 15, 10, 30),
                end: new Date(2026, 5, 16, 10, 30),
              },
            },
          ],
        ]);
      });
    });
  });

  suite('clearFilter', () => {
    test('clears the filter and says so', () => {
      commands.get(COMMANDS.CLEAR_FILTER)();

      assert.deepStrictEqual(tree.updateFilter.args, [[{}]]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['filter.cleared']],
      ]);
    });
  });

  suite('toggleShowCompleted', () => {
    let config;

    setup(() => {
      config = { get: sandbox.stub().returns(true), update: sandbox.stub().resolves() };
      sandbox.stub(vscode.workspace, 'getConfiguration').returns(config);
    });

    test('hides the completed tasks when they are shown', async () => {
      await commands.get(COMMANDS.TOGGLE_SHOW_COMPLETED)();

      assert.deepStrictEqual(config.update.args, [
        ['showCompleted', false, vscode.ConfigurationTarget.Global],
      ]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['toggle.hidingCompleted']],
      ]);
    });

    test('shows the completed tasks when they are hidden', async () => {
      config.get.returns(false);

      await commands.get(COMMANDS.TOGGLE_SHOW_COMPLETED)();

      assert.strictEqual(config.update.args[0][1], true);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['toggle.showingCompleted']],
      ]);
    });
  });

  suite('selection', () => {
    test('select all reports how many tasks are selected', () => {
      tree.getSelectedTasks.returns(TASKS);

      commands.get(COMMANDS.SELECT_ALL)();

      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['selectAll.currentlySelected'].replace('{count}', '2')],
      ]);
    });

    test('deselect all clears the selection', () => {
      commands.get(COMMANDS.DESELECT_ALL)();

      assert(tree.clearSelection.calledOnce);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['selectAll.allCleared']],
      ]);
    });
  });

  suite('bulkUpdateStatus', () => {
    test('warns when no task is selected', async () => {
      tree.getSelectedTasks.returns([]);

      await commands.get(COMMANDS.BULK_UPDATE_STATUS)();

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [ENGLISH['bulk.noTasksSelected']],
      ]);
      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('updates every selected task and refreshes the tree', async () => {
      const progress = helper.stubProgress();
      tree.getSelectedTasks.returns(TASKS);
      mockAxios.onPut(/\/tasks\/[ab]$/).reply(200, { success: true });
      helper.stubs.showQuickPick.onFirstCall().callsFake((items) => Promise.resolve(items[1]));

      await commands.get(COMMANDS.BULK_UPDATE_STATUS)();

      assert.deepStrictEqual(updatedStatuses(mockAxios), [
        { url: '/tasks/a', body: { durum: 'devam_ediyor' } },
        { url: '/tasks/b', body: { durum: 'devam_ediyor' } },
      ]);
      // The increment of a report adds up, so every task counts the same
      assert.deepStrictEqual(progress.report.args, [
        [{ increment: 50, message: '1/2' }],
        [{ increment: 50, message: '2/2' }],
      ]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [
          ENGLISH['bulk.updatedTasks']
            .replace('{0}', '2')
            .replace('{1}', ENGLISH['status.inProgress']),
        ],
      ]);
      assert(tree.refresh.calledOnce);
    });

    test('does nothing when no status is picked', async () => {
      helper.stubProgress();
      tree.getSelectedTasks.returns(TASKS);
      helper.stubs.showQuickPick.onFirstCall().resolves(undefined);

      await commands.get(COMMANDS.BULK_UPDATE_STATUS)();

      assert.strictEqual(mockAxios.history.put.length, 0);
      assert(helper.stubs.showInformationMessage.notCalled);
    });

    test('reports a failed update without claiming success', async () => {
      const progress = helper.stubProgress();
      tree.getSelectedTasks.returns(TASKS);
      mockAxios.onPut('/tasks/a').reply(500, { error: true, message: 'locked' });
      mockAxios.onPut('/tasks/b').reply(200, { success: true });
      helper.stubs.showQuickPick.onFirstCall().resolves({ label: 'Done', value: 'tamamlandi' });

      await commands.get(COMMANDS.BULK_UPDATE_STATUS)();

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['bulk.failedToUpdate'].replace('{0}', 'API Error 500 at /tasks/a: locked')],
      ]);
      assert(helper.stubs.showInformationMessage.notCalled);
      assert(tree.refresh.notCalled);
    });
  });

  suite('bulkDelete', () => {
    test('warns when no task is selected', async () => {
      tree.getSelectedTasks.returns([]);

      await commands.get(COMMANDS.BULK_DELETE)();

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [ENGLISH['bulk.noTasksSelected']],
      ]);
      assert.strictEqual(mockAxios.history.delete.length, 0);
    });

    test('asks before deleting and keeps the tasks when declined', async () => {
      tree.getSelectedTasks.returns(TASKS);
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['confirm.no']);

      await commands.get(COMMANDS.BULK_DELETE)();

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [
          ENGLISH['bulk.deleteConfirm'].replace('{0}', '2'),
          ENGLISH['confirm.yes'],
          ENGLISH['confirm.no'],
        ],
      ]);
      assert.strictEqual(mockAxios.history.delete.length, 0);
    });

    test('deletes every confirmed task and refreshes the tree', async () => {
      const progress = helper.stubProgress();
      tree.getSelectedTasks.returns(TASKS);
      mockAxios.onDelete(/\/tasks\/[ab]$/).reply(200, { success: true });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['confirm.yes']);

      await commands.get(COMMANDS.BULK_DELETE)();

      assert.deepStrictEqual(
        mockAxios.history.delete.map((request) => request.url),
        ['/tasks/a', '/tasks/b']
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['bulk.deletedTasks'].replace('{0}', '2')],
      ]);
      assert(tree.refresh.calledOnce);
    });

    test('reports a failed delete without claiming success', async () => {
      const progress = helper.stubProgress();
      tree.getSelectedTasks.returns(TASKS);
      mockAxios.onDelete('/tasks/a').reply(500, { error: true, message: 'has subtasks' });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['confirm.yes']);

      await commands.get(COMMANDS.BULK_DELETE)();

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [ENGLISH['bulk.failedToDelete'].replace('{0}', 'API Error 500 at /tasks/a: has subtasks')],
      ]);
      assert(helper.stubs.showInformationMessage.notCalled);
      assert.strictEqual(mockAxios.history.delete.length, 1);
    });
  });
});
