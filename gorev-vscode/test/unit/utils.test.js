const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { Config } = require('../../dist/utils/config');
const { parseDueDate } = require('../../dist/utils/date');

suite('Config Test Suite', () => {
  let helper;
  let sandbox;

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('settings', () => {
    test('get() reads a setting of the gorev section', () => {
      assert.strictEqual(Config.get('apiPort'), 5082);
      assert.strictEqual(Config.get('noSuchSetting'), undefined);
    });

    test('update() writes the setting globally unless told otherwise', async () => {
      const config = {
        get: sandbox.stub().returns('from config'),
        update: sandbox.stub().resolves(),
      };
      sandbox.stub(vscode.workspace, 'getConfiguration').withArgs('gorev').returns(config);

      await Config.update('apiPort', 6000);
      await Config.update('apiPort', 6001, false);

      assert(config.update.calledWithExactly('apiPort', 6000, true));
      assert(config.update.calledWithExactly('apiPort', 6001, false));
      assert.strictEqual(Config.get('apiHost'), 'from config');
    });
  });

  suite('extension state', () => {
    test('reads and writes the global and workspace state of the context', async () => {
      const context = helper.createMockContext();
      context.globalState.get.withArgs('activeProject', 'none').returns('none');
      context.workspaceState.get.withArgs('filter', 'all').returns('tag:ui');
      Config.initialize(context);

      assert.strictEqual(Config.getGlobalState('activeProject', 'none'), 'none');
      assert.strictEqual(Config.getWorkspaceState('filter', 'all'), 'tag:ui');

      await Config.updateGlobalState('activeProject', 'p1');
      await Config.updateWorkspaceState('filter', 'status');

      assert(context.globalState.update.calledWithExactly('activeProject', 'p1'));
      assert(context.workspaceState.update.calledWithExactly('filter', 'status'));
    });
  });

  suite('parseDueDate', () => {
    test('reads a calendar date as the local start of that day', () => {
      const due = parseDueDate('2026-03-14');

      assert.deepStrictEqual(
        [due.getFullYear(), due.getMonth(), due.getDate(), due.getHours(), due.getMinutes()],
        [2026, 2, 14, 0, 0]
      );
    });

    test('parses a timestamp as is', () => {
      assert.strictEqual(
        parseDueDate('2026-03-14T10:30:00Z').toISOString(),
        '2026-03-14T10:30:00.000Z'
      );
    });
  });
});
