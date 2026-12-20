const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { FilterToolbar } = require('../../dist/ui/filterToolbar');

const ENGLISH = TestHelper.ENGLISH;

const PROJECTS = [
  { id: 'p1', name: 'Website', definition: '', created_at: '2026-01-01T00:00:00Z', task_count: 1 },
  { id: 'p2', name: 'API', definition: '', created_at: '2026-01-01T00:00:00Z', task_count: 1 },
];

/** A quick pick that lets the test act as the user */
function fakeQuickPick(sandbox) {
  const pick = {
    items: [],
    selectedItems: [],
    buttons: [],
    title: '',
    placeholder: '',
    canSelectMany: false,
    show: sandbox.stub(),
    hide: sandbox.stub(),
    dispose: sandbox.stub(),
    onDidChangeSelection(handler) {
      pick.select = handler;
      return { dispose() {} };
    },
    onDidTriggerButton(handler) {
      pick.trigger = handler;
      return { dispose() {} };
    },
    onDidHide(handler) {
      pick.hidden = handler;
      return { dispose() {} };
    },
  };
  sandbox.stub(vscode.window, 'createQuickPick').returns(pick);
  return pick;
}

suite('FilterToolbar Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let stubs;
  let items;
  let pick;
  let onFilterChange;
  let toolbar;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    ({ client, mockAxios } = helper.createMockAPIClient());
    stubs = helper.setupCommonStubs();
    items = helper.fakeStatusBarItems();
    pick = fakeQuickPick(sandbox);
    onFilterChange = sandbox.stub();
    mockAxios.onGet('/projects').reply(200, { success: true, data: PROJECTS });
    toolbar = new FilterToolbar(client, onFilterChange);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('status bar items', () => {
    test('creates five items that run the filter commands', () => {
      assert.deepStrictEqual(
        items.map((item) => item.command),
        [
          'gorev.showSearchInput',
          'gorev.showFilterMenu',
          'gorev.clearAllFilters',
          'gorev.showFilterProfiles',
          'gorev.toggleAllProjects',
        ]
      );
      assert.strictEqual(items[0].text, ENGLISH['filterToolbar.search']);
      assert.strictEqual(items[4].text, ENGLISH['filterToolbar.allProjects']);
    });

    test('show() shows the items and hide() hides them', () => {
      toolbar.show();
      items.forEach((item) => assert(item.show.calledOnce));

      toolbar.hide();
      items.forEach((item) => assert(item.hide.calledOnce));
    });

    test('dispose() disposes the items and the quick pick', () => {
      toolbar.dispose();

      items.forEach((item) => assert(item.dispose.calledOnce));
    });
  });

  suite('showSearchInput', () => {
    test('asks for a query pre-filled with the active one and applies it', async () => {
      stubs.showInputBox.onFirstCall().resolves('bug');
      await toolbar.showSearchInput();
      stubs.showInputBox.onSecondCall().resolves('login');

      await toolbar.showSearchInput();

      assert.strictEqual(stubs.showInputBox.secondCall.args[0].value, 'bug');
      assert.deepStrictEqual(onFilterChange.secondCall.args[0], { searchQuery: 'login' });
    });

    test('an empty query clears the search', async () => {
      stubs.showInputBox.resolves('');

      await toolbar.showSearchInput();

      assert.deepStrictEqual(onFilterChange.firstCall.args[0], { searchQuery: undefined });
    });

    test('a dismissed box changes nothing', async () => {
      stubs.showInputBox.resolves(undefined);

      await toolbar.showSearchInput();

      assert(onFilterChange.notCalled);
    });
  });

  suite('showFilterMenu', () => {
    test('offers statuses, priorities, special filters and the projects of the API', async () => {
      await toolbar.showFilterMenu();

      assert(pick.canSelectMany);
      assert.strictEqual(pick.title, ENGLISH['filterToolbar.advancedFilterTitle']);
      assert.deepStrictEqual(
        pick.items.slice(0, 3).map((item) => item.value),
        [{ durum: 'beklemede' }, { durum: 'devam_ediyor' }, { durum: 'tamamlandi' }]
      );
      assert.deepStrictEqual(
        pick.items.slice(3, 6).map((item) => item.value),
        [{ oncelik: 'dusuk' }, { oncelik: 'orta' }, { oncelik: 'yuksek' }]
      );
      assert.strictEqual(pick.items[6].value.showAllProjects, true);
      assert.deepStrictEqual(
        pick.items.slice(6, 12).map((item) => item.label),
        [
          ENGLISH['filterToolbar.allProjects'],
          ENGLISH['filterToolbar.menuOverdue'],
          ENGLISH['filterToolbar.menuDueToday'],
          ENGLISH['filterToolbar.menuDueThisWeek'],
          ENGLISH['filterToolbar.menuTagged'],
          ENGLISH['filterToolbar.menuWithDependencies'],
        ]
      );
      assert.deepStrictEqual(
        pick.items.slice(-2).map((item) => [item.label, item.value.projeId]),
        [
          ['$(folder) Website', 'p1'],
          ['$(folder) API', 'p2'],
        ]
      );
      assert.deepStrictEqual(pick.selectedItems, [pick.items[6]]);
      assert(pick.show.calledOnce);
    });

    test('a selection becomes the filter, keeping the search query', async () => {
      stubs.showInputBox.resolves('bug');
      await toolbar.showSearchInput();
      await toolbar.showFilterMenu();

      pick.select([pick.items[5], pick.items[12]]);

      assert.deepStrictEqual(onFilterChange.lastCall.args[0], {
        searchQuery: 'bug',
        oncelik: 'yuksek',
        projeId: 'p1',
      });
      assert.strictEqual(
        items[2].text,
        ENGLISH['filterToolbar.activeFilterCount'].replace('{0}', '3')
      );
      assert.strictEqual(
        items[2].tooltip,
        ENGLISH['filterToolbar.activeFiltersTooltip'].replace(
          '{0}',
          `${ENGLISH['filterToolbar.searchQuery'].replace('{0}', 'bug')} • ${ENGLISH['filterToolbar.priorityFilter'].replace('{0}', ENGLISH['priority.high'])} • ${ENGLISH['filterToolbar.projectFilter']}`
        )
      );
    });

    test('the clear-all button clears the filters and closes the menu', async () => {
      await toolbar.showFilterMenu();
      pick.select([pick.items[0]]);

      pick.trigger({ tooltip: ENGLISH['filterToolbar.clearAllFilters'] });

      assert.deepStrictEqual(onFilterChange.lastCall.args[0], {});
      assert(items[2].hide.called);
      assert(pick.hide.calledOnce);
    });

    test('the save button refuses to save an empty filter', async () => {
      await toolbar.showFilterMenu();

      pick.trigger({ tooltip: ENGLISH['filterToolbar.saveFilter'] });

      assert(
        stubs.showWarningMessage.calledOnceWithExactly(ENGLISH['filterToolbar.noActiveFilters'])
      );
    });
  });

  suite('filter profiles', () => {
    test('says so when no profile is saved', async () => {
      await toolbar.showFilterProfiles();

      assert(
        stubs.showInformationMessage.calledOnceWithExactly(ENGLISH['filterToolbar.noSavedProfiles'])
      );
    });

    test('applies a saved profile', async () => {
      const config = vscode.workspace.getConfiguration('gorev');
      await config.update(
        'filterProfiles',
        { bugs: { oncelik: 'yuksek' } },
        vscode.ConfigurationTarget.Global
      );
      try {
        const withProfiles = new FilterToolbar(client, onFilterChange);
        stubs.showQuickPick.resolves({ label: 'bugs', filter: { oncelik: 'yuksek' } });

        await withProfiles.showFilterProfiles();

        assert.deepStrictEqual(stubs.showQuickPick.firstCall.args[0], [
          {
            label: 'bugs',
            description: `${ENGLISH['filterToolbar.priorityFilter'].replace('{0}', ENGLISH['priority.high'])}`,
            filter: { oncelik: 'yuksek' },
          },
        ]);
        assert.deepStrictEqual(onFilterChange.lastCall.args[0], { oncelik: 'yuksek' });
        assert(
          stubs.showInformationMessage.calledOnceWithExactly(
            ENGLISH['filterToolbar.profileApplied'].replace('{0}', 'bugs')
          )
        );
      } finally {
        await config.update('filterProfiles', undefined, vscode.ConfigurationTarget.Global);
      }
    });

    test('switches the projects indicator when a profile shows the active project only', async () => {
      const config = vscode.workspace.getConfiguration('gorev');
      await config.update(
        'filterProfiles',
        { mine: { showAllProjects: false } },
        vscode.ConfigurationTarget.Global
      );
      try {
        const withProfiles = new FilterToolbar(client, onFilterChange);
        stubs.showQuickPick.resolves({ label: 'mine', filter: { showAllProjects: false } });

        await withProfiles.showFilterProfiles();
      } finally {
        await config.update('filterProfiles', undefined, vscode.ConfigurationTarget.Global);
      }

      const projects = items[items.length - 5 + 4];
      assert.strictEqual(projects.text, ENGLISH['filterToolbar.activeProject']);
      assert.strictEqual(projects.backgroundColor.id, 'statusBarItem.warningBackground');
    });
  });

  suite('clearAllFilters', () => {
    test('tells the listener and the user', () => {
      toolbar.clearAllFilters();

      assert(onFilterChange.calledOnceWithExactly({}));
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(
          ENGLISH['filterToolbar.allFiltersCleared']
        )
      );
      assert(items[2].hide.calledOnce);
    });
  });
});
