const assert = require('assert');
const TestHelper = require('../utils/testHelper');
const {
  PerformanceMonitor,
  performanceMonitorInstance,
  performanceMonitor,
  measureAsync,
  measureSync,
} = require('../../dist/utils/performance');

suite('Performance Test Suite', () => {
  let helper;

  setup(() => {
    helper = new TestHelper();
    performanceMonitorInstance.clear();
    performanceMonitorInstance.setEnabled(true);
  });

  teardown(() => {
    performanceMonitorInstance.clear();
    performanceMonitorInstance.setEnabled(true);
    helper.cleanup();
  });

  suite('PerformanceMonitor', () => {
    test('is a singleton', () => {
      assert.strictEqual(PerformanceMonitor.getInstance(), performanceMonitorInstance);
    });

    test('records a completed operation with its reason and metadata', () => {
      performanceMonitorInstance.startOperation('op-1', 'tree.refresh', 'manual', {
        view: 'tasks',
      });
      const metric = performanceMonitorInstance.endOperation('op-1');

      assert.strictEqual(metric.operation, 'tree.refresh');
      assert.strictEqual(metric.reason, 'manual');
      assert.deepStrictEqual(metric.metadata, { view: 'tasks' });
      assert.strictEqual(metric.success, true);
      assert(metric.duration >= 0);
      assert(Number.isFinite(metric.memoryUsage.heapUsed));
      assert.deepStrictEqual(performanceMonitorInstance.getTrackedOperations(), ['tree.refresh']);
    });

    test('returns undefined when ending an operation that never started', () => {
      assert.strictEqual(performanceMonitorInstance.endOperation('unknown'), undefined);
      assert.deepStrictEqual(performanceMonitorInstance.getTrackedOperations(), []);
    });

    test('a metric can only be completed once', () => {
      performanceMonitorInstance.startOperation('op-1', 'tree.refresh');
      performanceMonitorInstance.endOperation('op-1');

      assert.strictEqual(performanceMonitorInstance.endOperation('op-1'), undefined);
      assert.strictEqual(
        performanceMonitorInstance.getAggregates('tree.refresh').totalOperations,
        1
      );
    });

    test('records a failed operation with the error message', () => {
      performanceMonitorInstance.startOperation('op-1', 'tree.refresh');
      const metric = performanceMonitorInstance.endOperation(
        'op-1',
        false,
        new Error('server is down')
      );

      assert.strictEqual(metric.success, false);
      assert.strictEqual(metric.metadata.error, 'server is down');
      assert.strictEqual(
        performanceMonitorInstance.getAggregates('tree.refresh').failedOperations,
        1
      );
    });

    test('aggregates the metrics of an operation', () => {
      ['a', 'b', 'c'].forEach((id, index) => {
        performanceMonitorInstance.startOperation(id, 'tree.refresh');
        performanceMonitorInstance.endOperation(id, index !== 1);
      });

      const aggregates = performanceMonitorInstance.getAggregates('tree.refresh');

      assert.strictEqual(aggregates.totalOperations, 3);
      assert.strictEqual(aggregates.successfulOperations, 2);
      assert.strictEqual(aggregates.failedOperations, 1);
      assert.strictEqual(aggregates.totalDuration, aggregates.averageDuration * 3);
      assert(aggregates.minDuration <= aggregates.maxDuration);
      assert.strictEqual(aggregates.lastOperation.success, true);
    });

    test('returns undefined for an operation without metrics', () => {
      assert.strictEqual(performanceMonitorInstance.getAggregates('nothing'), undefined);
      assert.deepStrictEqual(performanceMonitorInstance.getPerformanceSummary(), {});
    });

    test('keeps only the most recent 100 metrics of an operation', () => {
      for (let i = 0; i < 101; i++) {
        performanceMonitorInstance.startOperation(`op-${i}`, 'tree.refresh', undefined, { i });
        performanceMonitorInstance.endOperation(`op-${i}`);
      }

      const aggregates = performanceMonitorInstance.getAggregates('tree.refresh');

      assert.strictEqual(aggregates.totalOperations, 100);
      assert.deepStrictEqual(aggregates.lastOperation.metadata, { i: 100 });
    });

    test('clear() forgets every metric', () => {
      performanceMonitorInstance.startOperation('op-1', 'tree.refresh');
      performanceMonitorInstance.endOperation('op-1');
      performanceMonitorInstance.clear();

      assert.deepStrictEqual(performanceMonitorInstance.getPerformanceSummary(), {});
    });

    test('records nothing while disabled', () => {
      performanceMonitorInstance.setEnabled(false);

      performanceMonitorInstance.startOperation('op-1', 'tree.refresh');

      assert.strictEqual(performanceMonitorInstance.isEnabled(), false);
      assert.strictEqual(performanceMonitorInstance.endOperation('op-1'), undefined);
      assert.deepStrictEqual(performanceMonitorInstance.getTrackedOperations(), []);
    });

    test('generateReport() describes every tracked operation', () => {
      performanceMonitorInstance.startOperation('bad', 'tree.refresh');
      performanceMonitorInstance.endOperation('bad', false, new Error('boom'));
      performanceMonitorInstance.startOperation('ok', 'tree.refresh', 'manual');
      performanceMonitorInstance.endOperation('ok');
      performanceMonitorInstance.startOperation('other', 'search');

      const report = performanceMonitorInstance.generateReport();

      assert(report.startsWith('=== Gorev Extension Performance Report ==='));
      assert(report.includes('Monitoring Enabled: true'));
      assert(report.includes('Operation: tree.refresh'));
      assert(report.includes('  Total Operations: 2'));
      assert(report.includes('  Success Rate: 50.0%'));
      assert(report.includes('  Last Reason: manual'));
      assert(!report.includes('Operation: search'), 'an operation without a metric has no entry');
    });

    test('generateReport() says so when there is no data', () => {
      const report = performanceMonitorInstance.generateReport();

      assert(report.includes('No performance data available.'));
    });
  });

  suite('measureAsync', () => {
    test('returns the result and records a successful operation', async () => {
      const result = await measureAsync('load.tasks', async () => 'tasks', 'initial', { page: 1 });

      assert.strictEqual(result, 'tasks');
      const metric = performanceMonitorInstance.getAggregates('load.tasks').lastOperation;
      assert.strictEqual(metric.success, true);
      assert.strictEqual(metric.reason, 'initial');
      assert.deepStrictEqual(metric.metadata, { page: 1 });
    });

    test('propagates the error and records a failed operation', async () => {
      await assert.rejects(
        measureAsync('load.tasks', async () => {
          throw new Error('offline');
        }),
        /offline/
      );

      const aggregates = performanceMonitorInstance.getAggregates('load.tasks');
      assert.strictEqual(aggregates.failedOperations, 1);
      assert.strictEqual(aggregates.lastOperation.metadata.error, 'offline');
    });
  });

  suite('measureSync', () => {
    test('returns the result and records a successful operation', () => {
      assert.strictEqual(
        measureSync('group.tasks', () => 7),
        7
      );
      assert.strictEqual(
        performanceMonitorInstance.getAggregates('group.tasks').successfulOperations,
        1
      );
    });

    test('propagates the error and records a failed operation', () => {
      assert.throws(
        () =>
          measureSync('group.tasks', () => {
            throw new Error('bad data');
          }),
        /bad data/
      );
      assert.strictEqual(
        performanceMonitorInstance.getAggregates('group.tasks').failedOperations,
        1
      );
    });
  });

  suite('performanceMonitor decorator', () => {
    // The decorator is applied the way TypeScript emits it for a method
    class Sample {
      async run(value) {
        if (value === 'fail') {
          throw new Error('decorated failure');
        }
        return value * 2;
      }
    }
    Object.defineProperty(
      Sample.prototype,
      'run',
      performanceMonitor('decorated.run')(
        Sample.prototype,
        'run',
        Object.getOwnPropertyDescriptor(Sample.prototype, 'run')
      )
    );

    test('records a successful call and returns its result', async () => {
      assert.strictEqual(await new Sample().run(21), 42);
      assert.strictEqual(
        performanceMonitorInstance.getAggregates('decorated.run').successfulOperations,
        1
      );
    });

    test('records a failed call and rethrows', async () => {
      await assert.rejects(new Sample().run('fail'), /decorated failure/);
      assert.strictEqual(
        performanceMonitorInstance.getAggregates('decorated.run').failedOperations,
        1
      );
    });
  });
});
