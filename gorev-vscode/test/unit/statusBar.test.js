const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { StatusBarManager } = require('../../dist/ui/statusBar');
const { COMMANDS } = require('../../dist/utils/constants');

const ENGLISH = TestHelper.ENGLISH;

function color(item) {
  return item.backgroundColor && item.backgroundColor.id;
}

suite('StatusBar Test Suite', () => {
  let helper;
  let items;
  let manager;

  setup(async () => {
    helper = new TestHelper();
    items = helper.fakeStatusBarItems();
    manager = new StatusBarManager();
  });

  teardown(() => {
    helper.cleanup();
  });

  test('creates three items, the first of which runs the summary command', () => {
    assert.strictEqual(items.length, 3);
    assert.strictEqual(items[0].command, COMMANDS.SHOW_SUMMARY);
    assert.strictEqual(items[1].text, '🌐 Global');
    assert.strictEqual(items[2].text, ENGLISH['statusBar.noWorkspace']);
  });

  suite('connection state', () => {
    test('setConnecting()', () => {
      manager.setConnecting();

      assert.strictEqual(items[0].text, ENGLISH['statusBar.connecting']);
      assert.strictEqual(items[0].tooltip, ENGLISH['statusBar.connectingTooltip']);
      assert.strictEqual(color(items[0]), 'statusBarItem.warningBackground');
    });

    test('setConnected() clears the warning color', () => {
      manager.setConnecting();
      manager.setConnected();

      assert.strictEqual(items[0].text, ENGLISH['statusBar.connected']);
      assert.strictEqual(items[0].backgroundColor, undefined);
    });

    test('setDisconnected()', () => {
      manager.setDisconnected();

      assert.strictEqual(items[0].text, ENGLISH['statusBar.disconnected']);
      assert.strictEqual(color(items[0]), 'statusBarItem.errorBackground');
    });

    test('setConnectionStatus() names the connection mode in the tooltip', () => {
      manager.setConnectionStatus(true, 'api');

      assert.strictEqual(items[0].text, ENGLISH['statusBar.connected']);
      assert.strictEqual(items[0].tooltip, `${ENGLISH['statusBar.connectedTooltip']} (API)`);

      manager.setConnectionStatus(false);
      assert.strictEqual(items[0].text, ENGLISH['statusBar.disconnected']);
    });
  });

  suite('task count', () => {
    test('update() shows the task count and the active project', () => {
      manager.update(12, 'Website');

      assert.strictEqual(
        items[0].text,
        ENGLISH['statusBar.taskCount']
          .replace('{0}', '12')
          .replace('{1}', ENGLISH['statusBar.inProject'].replace('{0}', 'Website'))
      );
      assert.strictEqual(
        items[0].tooltip,
        ENGLISH['statusBar.taskCountTooltip']
          .replace('{0}', '12')
          .replace('{1}', ENGLISH['statusBar.inProject'].replace('{0}', 'Website'))
      );
    });

    test('update() without a count leaves the item alone', () => {
      manager.setDisconnected();
      manager.update();

      assert.strictEqual(items[0].text, ENGLISH['statusBar.disconnected']);
    });
  });

  suite('database mode indicator', () => {
    test('shows the mode and path it is given', () => {
      manager.setDatabaseMode('workspace', '/home/me/project/.gorev/gorev.db');

      assert.strictEqual(items[1].text, '📁 Workspace');
      assert.strictEqual(
        items[1].tooltip,
        'Database Mode: Workspace\nPath: /home/me/project/.gorev/gorev.db'
      );

      manager.setDatabaseMode('global');
      assert.strictEqual(items[1].text, '🌐 Global');
      assert.strictEqual(items[1].tooltip, 'Database Mode: Global');
    });
  });

  suite('workspace indicator', () => {
    test('shows the registered workspace', () => {
      manager.setWorkspaceContext({
        workspaceId: 'abc',
        workspaceName: 'project',
        workspacePath: '/home/me/project',
      });

      assert.strictEqual(items[2].text, '$(folder) project');
      assert.strictEqual(
        items[2].tooltip,
        ENGLISH['statusBar.workspaceTooltip']
          .replace('{0}', 'project')
          .replace('{1}', 'abc')
          .replace('{2}', '/home/me/project')
      );
      assert.strictEqual(items[2].backgroundColor, undefined);
    });

    test('warns when no workspace is registered', () => {
      manager.setWorkspaceContext(undefined);

      assert.strictEqual(items[2].text, ENGLISH['statusBar.noWorkspace']);
      assert.strictEqual(color(items[2]), 'statusBarItem.warningBackground');
    });
  });

  suite('visibility', () => {
    test('show() and hide() toggle the three items', () => {
      manager.show();

      assert.strictEqual(manager.isVisible(), true);
      items.forEach((item) => assert(item.show.calledOnce));

      manager.hide();

      assert.strictEqual(manager.isVisible(), false);
      items.forEach((item) => assert(item.hide.calledOnce));
    });

    test('dispose() disposes the three items', () => {
      manager.dispose();

      items.forEach((item) => assert(item.dispose.calledOnce));
    });
  });
});
