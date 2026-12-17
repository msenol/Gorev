const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const { DatabaseFileWatcher } = require('../../dist/managers/databaseFileWatcher');
const {
  RefreshReason,
  RefreshTarget,
  RefreshPriority,
} = require('../../dist/managers/refreshManager');

/** The delay the watcher waits for the database to settle before it refreshes */
const DEBOUNCE_MS = 500;

const REFRESH_EVERYTHING = [RefreshReason.DATA_CHANGE, [RefreshTarget.ALL], RefreshPriority.HIGH];
const EVENTS = ['onDidChange', 'onDidCreate', 'onDidDelete'];

suite('DatabaseFileWatcher Test Suite', () => {
  let helper;
  let sandbox;
  let clock;
  let watchers;
  let requestRefresh;
  let watcher;

  /** A fake file system watcher that hands out the handlers registered on it */
  function fakeFileSystemWatcher() {
    const fake = { handlers: {}, dispose: sandbox.stub() };
    for (const event of EVENTS) {
      fake[event] = (handler) => {
        fake.handlers[event] = handler;
        return { dispose: sandbox.stub() };
      };
    }
    return fake;
  }

  /**
   * Gives the workspace the given folders (the test host has none); returns
   * the stub, whose value a test changes later
   */
  function workspaceFolders(...paths) {
    const folders = paths.map((path, index) => ({
      uri: vscode.Uri.file(path),
      name: `folder ${index}`,
      index,
    }));
    return sandbox.stub(vscode.workspace, 'workspaceFolders').value(folders);
  }

  /** Advances the clock past the debounce of the watcher and lets it refresh */
  async function passDebounce() {
    clock.tick(DEBOUNCE_MS);
    await TestHelper.settle();
  }

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    clock = sandbox.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] });
    watchers = [];
    sandbox.stub(vscode.workspace, 'createFileSystemWatcher').callsFake(() => {
      const fake = fakeFileSystemWatcher();
      watchers.push(fake);
      return fake;
    });
    requestRefresh = sandbox.stub().resolves();
    watcher = new DatabaseFileWatcher({ requestRefresh });
  });

  teardown(() => {
    watcher.dispose();
    helper.cleanup();
  });

  suite('start', () => {
    test('watches nothing without a workspace folder', () => {
      watcher.start();

      assert(vscode.workspace.createFileSystemWatcher.notCalled);
    });

    test('watches .gorev/gorev.db of the first folder for every kind of event', () => {
      workspaceFolders('/work/first', '/work/second');

      watcher.start();

      assert.strictEqual(watchers.length, 1);
      const [glob, ...ignored] = vscode.workspace.createFileSystemWatcher.firstCall.args;
      assert(glob instanceof vscode.RelativePattern);
      assert.strictEqual(glob.pattern, '.gorev/gorev.db');
      assert.strictEqual(glob.baseUri.fsPath, '/work/first');
      assert.deepStrictEqual(ignored, [false, false, false]);
    });

    test('a second start replaces the watcher the first one created', () => {
      const folders = workspaceFolders('/work/project');
      watcher.start();

      folders.value([{ uri: vscode.Uri.file('/work/other'), name: 'other', index: 0 }]);
      watcher.start();

      assert.strictEqual(watchers[0].dispose.callCount, 1);
      assert.strictEqual(watchers[1].dispose.callCount, 0);
      const glob = vscode.workspace.createFileSystemWatcher.secondCall.args[0];
      assert.strictEqual(glob.baseUri.fsPath, '/work/other');
    });
  });

  suite('events', () => {
    setup(() => {
      workspaceFolders('/work/project');
      watcher.start();
    });

    for (const event of EVENTS) {
      test(`${event} refreshes everything with high priority once the debounce passed`, async () => {
        watchers[0].handlers[event]();

        assert(requestRefresh.notCalled);
        clock.tick(DEBOUNCE_MS - 1);
        assert(requestRefresh.notCalled);

        await passDebounce();

        assert.deepStrictEqual(requestRefresh.args, [REFRESH_EVERYTHING]);
      });
    }

    test('a burst of events refreshes once', async () => {
      for (const event of EVENTS) {
        watchers[0].handlers[event]();
        clock.tick(100);
      }
      watchers[0].handlers.onDidChange();

      await passDebounce();

      assert.deepStrictEqual(requestRefresh.args, [REFRESH_EVERYTHING]);
    });

    test('events apart from each other refresh once each', async () => {
      watchers[0].handlers.onDidCreate();
      await passDebounce();
      watchers[0].handlers.onDidDelete();
      await passDebounce();

      assert.strictEqual(requestRefresh.callCount, 2);
    });

    test('a refresh that fails is not thrown to the event', async () => {
      requestRefresh.rejects(new Error('busy'));
      watchers[0].handlers.onDidChange();

      await passDebounce();

      assert.strictEqual(requestRefresh.callCount, 1);
    });
  });

  suite('dispose', () => {
    test('stops the watcher and the refresh an event still owed', async () => {
      workspaceFolders('/work/project');
      watcher.start();
      watchers[0].handlers.onDidChange();

      watcher.dispose();

      assert.strictEqual(watchers[0].dispose.callCount, 1);
      await passDebounce();
      assert(requestRefresh.notCalled);
    });

    test('lets a later start watch again', async () => {
      workspaceFolders('/work/project');
      watcher.start();
      watcher.dispose();

      watcher.start();
      watchers[1].handlers.onDidChange();
      await passDebounce();

      assert.strictEqual(watchers.length, 2);
      assert.deepStrictEqual(requestRefresh.args, [REFRESH_EVERYTHING]);
    });

    test('is harmless before a start', () => {
      watcher.dispose();

      assert(vscode.workspace.createFileSystemWatcher.notCalled);
    });
  });
});
