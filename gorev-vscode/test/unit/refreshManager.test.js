const assert = require('assert');
const TestHelper = require('../utils/testHelper');
const {
  RefreshManager,
  RefreshReason,
  RefreshPriority,
  RefreshTarget,
} = require('../../dist/managers/refreshManager');

function fakeProvider(sandbox, name, targets) {
  const refresh = sandbox.stub().resolves();
  return {
    refresh,
    getName: () => name,
    supportsTarget: (target) => targets.includes(target),
  };
}

suite('RefreshManager Test Suite', () => {
  let helper;
  let sandbox;
  let clock;
  let manager;
  let tasks;
  let projects;

  /**
   * Fires a refresh request without waiting for its debounce. A request that is
   * still waiting when the manager is disposed is rejected; that is expected
   * and nothing a test needs to see.
   */
  function request(...args) {
    const promise = manager.requestRefresh(...args);
    promise.catch(() => {});
    return promise;
  }

  /**
   * Advances the clock past the debounce timers that were due and past the
   * turn the manager takes before it refreshes the providers, then lets the
   * bookkeeping of that refresh finish. The manager's statistics accumulate
   * over the whole run, so tests compare deltas.
   */
  async function advance(milliseconds) {
    clock.tick(milliseconds);
    clock.tick(1);
    await new Promise((resolve) => setImmediate(resolve));
  }

  /** Lets the bookkeeping of a refresh that already ran finish */
  function settle() {
    return new Promise((resolve) => setImmediate(resolve));
  }

  /** Runs an immediate refresh to completion */
  async function runImmediate(promise) {
    clock.tick(0);
    await promise;
    await settle();
  }

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    clock = sandbox.useFakeTimers({
      toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date'],
    });
    manager = RefreshManager.getInstance();
    manager.dispose();
    manager.updateConfiguration({
      debounceDelayLow: 2000,
      debounceDelayNormal: 500,
      debounceDelayHigh: 100,
      maxBatchSize: 10,
      enableBatching: true,
      enableDeduplication: true,
    });
    tasks = fakeProvider(sandbox, 'tasks', [RefreshTarget.TASKS]);
    projects = fakeProvider(sandbox, 'projects', [RefreshTarget.PROJECTS]);
    manager.registerProvider([RefreshTarget.TASKS], tasks);
    manager.registerProvider([RefreshTarget.PROJECTS], projects);
  });

  teardown(async () => {
    // Let every debounced refresh finish before the manager is torn down
    await advance(3000);
    manager.dispose();
    helper.cleanup();
  });

  suite('requestRefresh', () => {
    test('refreshes the providers of the target after the debounce delay', async () => {
      request(RefreshReason.DATA_CHANGE, [RefreshTarget.TASKS], RefreshPriority.HIGH);

      await advance(99);
      assert(tasks.refresh.notCalled);

      await advance(1);
      assert(tasks.refresh.calledOnce);
      assert(projects.refresh.notCalled);
    });

    test('waits longer for normal and low priority requests', async () => {
      request(RefreshReason.INTERVAL, [RefreshTarget.PROJECTS], RefreshPriority.LOW);
      request(RefreshReason.COMMAND, [RefreshTarget.PROJECTS], RefreshPriority.NORMAL);

      await advance(500);
      assert.strictEqual(projects.refresh.callCount, 1);
      await advance(1500);
      assert.strictEqual(projects.refresh.callCount, 2);
    });

    test('refreshes every provider for the ALL target', async () => {
      request(RefreshReason.CONNECTION, [RefreshTarget.ALL], RefreshPriority.HIGH);

      await advance(100);

      assert(tasks.refresh.calledOnce);
      assert(projects.refresh.calledOnce);
    });

    test('does not refresh providers that do not support the target', async () => {
      request(RefreshReason.DATA_CHANGE, [RefreshTarget.TEMPLATES], RefreshPriority.HIGH);

      await advance(100);

      assert(tasks.refresh.notCalled);
      assert(projects.refresh.notCalled);
    });

    test('collapses identical requests within a second into one refresh', async () => {
      const before = manager.getStats();
      request(RefreshReason.DATA_CHANGE, [RefreshTarget.TASKS], RefreshPriority.NORMAL);
      request(RefreshReason.DATA_CHANGE, [RefreshTarget.TASKS], RefreshPriority.NORMAL);

      await advance(500);

      assert(tasks.refresh.calledOnce);
      const stats = manager.getStats();
      assert.strictEqual(stats.totalRequests - before.totalRequests, 2);
      assert.strictEqual(stats.deduplicatedRequests - before.deduplicatedRequests, 1);
      assert.strictEqual(stats.processedRequests - before.processedRequests, 1);
      assert.strictEqual(stats.pendingRequests, 0);
    });

    test('processes a different reason as its own request, in the same batch', async () => {
      const before = manager.getStats();
      request(RefreshReason.DATA_CHANGE, [RefreshTarget.TASKS], RefreshPriority.NORMAL);
      request(RefreshReason.COMMAND, [RefreshTarget.TASKS], RefreshPriority.NORMAL);

      await advance(500);

      assert(tasks.refresh.calledOnce);
      const stats = manager.getStats();
      assert.strictEqual(stats.deduplicatedRequests - before.deduplicatedRequests, 0);
      assert.strictEqual(stats.processedRequests - before.processedRequests, 2);
    });

    test('keeps duplicates when deduplication is off', async () => {
      const before = manager.getStats();
      manager.updateConfiguration({ enableDeduplication: false });

      request(RefreshReason.DATA_CHANGE, [RefreshTarget.TASKS], RefreshPriority.NORMAL);
      request(RefreshReason.DATA_CHANGE, [RefreshTarget.TASKS], RefreshPriority.NORMAL);

      await advance(500);

      const stats = manager.getStats();
      assert.strictEqual(stats.deduplicatedRequests - before.deduplicatedRequests, 0);
      assert.strictEqual(stats.processedRequests - before.processedRequests, 2);
    });

    test('refreshes right away for critical and realtime priorities', async () => {
      request(RefreshReason.EXTERNAL_CHANGE, [RefreshTarget.TASKS], RefreshPriority.REALTIME);
      request(RefreshReason.MANUAL, [RefreshTarget.TASKS], RefreshPriority.CRITICAL);

      clock.tick(0);
      await settle();

      assert.strictEqual(tasks.refresh.callCount, 2);
      assert.strictEqual(manager.getStats().pendingRequests, 0);
    });
  });

  suite('requestImmediateRefresh', () => {
    test('refreshes the target without waiting and outside the request statistics', async () => {
      const before = manager.getStats().totalRequests;
      await runImmediate(
        manager.requestImmediateRefresh(RefreshReason.STARTUP, [RefreshTarget.PROJECTS])
      );

      assert(projects.refresh.calledOnce);
      assert.strictEqual(manager.getStats().totalRequests, before);
    });
  });

  suite('providers', () => {
    test('a failing provider does not stop the others', async () => {
      projects.refresh.rejects(new Error('offline'));
      manager.registerProvider([RefreshTarget.ALL], tasks);

      await runImmediate(
        manager.requestImmediateRefresh(RefreshReason.STARTUP, [RefreshTarget.ALL])
      );

      assert(projects.refresh.calledOnce);
      assert(tasks.refresh.called);
    });

    test('unregisterProvider() stops refreshing a provider', async () => {
      manager.unregisterProvider(tasks);

      await runImmediate(
        manager.requestImmediateRefresh(RefreshReason.STARTUP, [RefreshTarget.ALL])
      );

      assert(tasks.refresh.notCalled);
      assert(projects.refresh.calledOnce);
    });

    test('clearAllCaches() asks the providers that have a cache to clear it', () => {
      const clearCache = sandbox.stub();
      const cached = { ...tasks, clearCache };
      manager.registerProvider([RefreshTarget.TASKS], cached);

      manager.clearAllCaches();

      assert(clearCache.calledOnce);
      assert.strictEqual(manager.getStats().pendingRequests, 0);
    });
  });

  suite('pending requests', () => {
    test('clearPendingRequests() drops what is waiting', async () => {
      request(RefreshReason.DATA_CHANGE, [RefreshTarget.TASKS], RefreshPriority.HIGH);
      assert.strictEqual(manager.getStats().pendingRequests, 1);

      manager.clearPendingRequests();
      await advance(100);

      assert.strictEqual(manager.getStats().pendingRequests, 0);
      assert(tasks.refresh.notCalled);
    });

    test('dispose() drops the waiting requests and the providers', async () => {
      request(RefreshReason.DATA_CHANGE, [RefreshTarget.TASKS], RefreshPriority.HIGH);

      manager.dispose();
      await advance(100);

      assert(tasks.refresh.notCalled);
    });
  });

  test('is a singleton', () => {
    assert.strictEqual(RefreshManager.getInstance(), manager);
  });
});
