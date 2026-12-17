const assert = require('assert');
const path = require('path');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const { initializeL10n, t } = require('../../dist/utils/l10n');
const { registerFilterCommands } = require('../../dist/commands/filterCommands');

suite('FilterCommands Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let providers;
  let commands;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();

    ({ client, mockAxios } = helper.createMockAPIClient());
    await initializeL10n({ extensionPath: path.resolve(__dirname, '../..') });

    commands = helper.captureCommands();
    providers = helper.fakeProviders();
    registerFilterCommands(helper.createMockContext(), client, providers);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('registration', () => {
    test('registers the filter commands', () => {
      assert.deepStrictEqual(
        [...commands.keys()].sort(),
        [
          'gorev.showSearchInput',
          'gorev.showFilterMenu',
          'gorev.showFilterProfiles',
          'gorev.clearAllFilters',
          'gorev.toggleAllProjects',
          'gorev.filterOverdue',
          'gorev.filterDueToday',
          'gorev.filterDueThisWeek',
          'gorev.filterHighPriority',
          'gorev.filterActiveProject',
          'gorev.filterByTag',
        ].sort()
      );
    });

    test('registers nothing without a filter toolbar', () => {
      commands.clear();

      registerFilterCommands(helper.createMockContext(), client, {
        gorevTreeProvider: providers.gorevTreeProvider,
      });

      assert.strictEqual(commands.size, 0);
    });
  });

  suite('toolbar commands', () => {
    for (const [commandId, method] of [
      ['gorev.showSearchInput', 'showSearchInput'],
      ['gorev.showFilterMenu', 'showFilterMenu'],
      ['gorev.showFilterProfiles', 'showFilterProfiles'],
      ['gorev.clearAllFilters', 'clearAllFilters'],
    ]) {
      test(`${commandId} calls ${method} of the toolbar`, async () => {
        await commands.get(commandId)();

        assert(providers.filterToolbar[method].calledOnce);
      });
    }
  });

  suite('toggleAllProjects', () => {
    test('limits the tree to the active project when all projects are shown', () => {
      providers.gorevTreeProvider.getFilter.returns({ showAllProjects: true, durum: 'beklemede' });

      commands.get('gorev.toggleAllProjects')();

      assert.deepStrictEqual(providers.gorevTreeProvider.updateFilter.args, [
        [{ showAllProjects: false, durum: 'beklemede' }],
      ]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('filter.showingActiveProject')],
      ]);
    });

    test('shows all projects when only the active one is shown', () => {
      providers.gorevTreeProvider.getFilter.returns({ showAllProjects: false });

      commands.get('gorev.toggleAllProjects')();

      assert.deepStrictEqual(providers.gorevTreeProvider.updateFilter.args, [
        [{ showAllProjects: true }],
      ]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('filter.showingAllProjects')],
      ]);
    });
  });

  suite('quick filters', () => {
    const cases = [
      ['gorev.filterOverdue', { overdue: true }, 'filter.showingOverdue'],
      ['gorev.filterDueToday', { dueToday: true }, 'filter.showingDueToday'],
      ['gorev.filterDueThisWeek', { dueThisWeek: true }, 'filter.showingDueThisWeek'],
      ['gorev.filterHighPriority', { oncelik: 'yuksek' }, 'filter.showingHighPriority'],
    ];

    for (const [commandId, filter, messageKey] of cases) {
      test(`${commandId} applies ${JSON.stringify(filter)}`, () => {
        commands.get(commandId)();

        assert.deepStrictEqual(providers.gorevTreeProvider.updateFilter.args, [[filter]]);
        assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [[t(messageKey)]]);
      });
    }
  });

  suite('filterActiveProject', () => {
    test('filters by the active project of the server', async () => {
      mockAxios.onGet('/active-project').reply(200, {
        success: true,
        data: { id: 'p1', name: 'Web' },
      });

      await commands.get('gorev.filterActiveProject')();

      assert.deepStrictEqual(providers.gorevTreeProvider.updateFilter.args, [[{ projeId: 'p1' }]]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('filter.showingActiveProject')],
      ]);
    });

    test('warns when no project is active', async () => {
      mockAxios.onGet('/active-project').reply(200, { success: true, data: null });

      await commands.get('gorev.filterActiveProject')();

      assert(providers.gorevTreeProvider.updateFilter.notCalled);
      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [t('filter.activeProjectNotFound')],
      ]);
    });

    test('reports a server that cannot be reached', async () => {
      mockAxios.onGet('/active-project').reply(500, { error: true, message: 'boom' });

      await commands.get('gorev.filterActiveProject')();

      assert(providers.gorevTreeProvider.updateFilter.notCalled);
      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [t('filter.activeProjectFetchFailed')],
      ]);
    });
  });

  suite('filterByTag', () => {
    test('filters by the tag that was entered', async () => {
      helper.stubs.showInputBox.onFirstCall().resolves('urgent');

      await commands.get('gorev.filterByTag')();

      assert.deepStrictEqual(providers.gorevTreeProvider.updateFilter.args, [
        [{ tags: ['urgent'] }],
      ]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [t('filter.showingTagged', 'urgent')],
      ]);
    });

    test('keeps the filter when nothing is entered', async () => {
      helper.stubs.showInputBox.onFirstCall().resolves(undefined);

      await commands.get('gorev.filterByTag')();

      assert(providers.gorevTreeProvider.updateFilter.notCalled);
      assert(helper.stubs.showInformationMessage.notCalled);
    });
  });
});
