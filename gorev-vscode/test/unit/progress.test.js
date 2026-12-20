const assert = require('assert');
const TestHelper = require('../utils/testHelper');
const { stepShare, ProgressBudget } = require('../../dist/utils/progress');

/** The increments a budget or a share reported */
function increments(progress) {
  return progress.report.args.map(([update]) => update.increment);
}

suite('Progress utilities', () => {
  let helper;
  let sandbox;
  let progress;

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    progress = { report: sandbox.stub() };
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('stepShare', () => {
    test('gives every one of the steps the same share, 100 in total', () => {
      for (const total of [1, 2, 3, 7]) {
        progress.report.resetHistory();
        for (let step = 0; step < total; step++) {
          progress.report({ increment: stepShare(total) });
        }

        assert.strictEqual(progress.report.callCount, total);
        assert.strictEqual(new Set(increments(progress)).size, 1);
        assert(Math.abs(increments(progress).reduce((sum, value) => sum + value, 0) - 100) < 1e-9);
      }
    });
  });

  suite('ProgressBudget', () => {
    test('reports every stage in order with shares by weight that add up to 100', () => {
      const budget = new ProgressBudget(progress, [
        { message: 'preparing', weight: 1 },
        { message: 'exporting', weight: 3 },
        { message: 'completing', weight: 5 },
        { message: 'complete', weight: 1 },
      ]);

      for (let stage = 0; stage < 4; stage++) {
        budget.next();
      }

      assert.deepStrictEqual(
        progress.report.args.map(([update]) => update.message),
        ['preparing', 'exporting', 'completing', 'complete']
      );
      assert.deepStrictEqual(increments(progress), [10, 30, 50, 10]);
    });

    test('splits the bar equally when no stage is weighted', () => {
      const budget = new ProgressBudget(progress, [
        { message: 'a' },
        { message: 'b' },
        { message: 'c' },
      ]);

      for (let stage = 0; stage < 3; stage++) {
        budget.next();
      }

      assert.strictEqual(new Set(increments(progress)).size, 1);
      assert(Math.abs(increments(progress).reduce((sum, value) => sum + value, 0) - 100) < 1e-9);
    });
  });
});
