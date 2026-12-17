const assert = require('assert');
const TestHelper = require('../utils/testHelper');
const { debounce, debounceRefresh, debounceConfig } = require('../../dist/utils/debounce');

const DELAY = 500;
const RESULT = 'refreshed';

suite('Debounce Test Suite', () => {
  let helper;
  let clock;
  let calls;
  let func;

  setup(() => {
    helper = new TestHelper();
    clock = helper.sandbox.useFakeTimers();
    calls = [];
    func = (...args) => {
      calls.push(args);
      return RESULT;
    };
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('debounce (trailing)', () => {
    test('runs the function once with the last arguments after the delay', async () => {
      const debounced = debounce(func, { delay: DELAY });
      const promise = debounced('a');
      debounced('b', 1);

      clock.tick(DELAY - 1);
      assert.strictEqual(calls.length, 0);
      assert.strictEqual(debounced.pending(), true);

      clock.tick(1);
      await promise;
      assert.deepStrictEqual(calls, [['b', 1]]);
      assert.strictEqual(debounced.pending(), false);
    });

    test('resolves with the return value of the function', async () => {
      const promise = debounce(func, { delay: DELAY })('a');
      clock.tick(DELAY);
      assert.strictEqual(await promise, RESULT);
    });

    test('calls during the wait do not start a new wait', async () => {
      const debounced = debounce(func, { delay: DELAY });
      const first = debounced('a');
      clock.tick(400);
      const second = debounced('b');
      assert.strictEqual(second, first);

      clock.tick(DELAY - 1);
      assert.strictEqual(calls.length, 0);
      clock.tick(1);
      await first;
      assert.deepStrictEqual(calls, [['b']]);
    });

    test('starts a new cycle after the function ran', async () => {
      const debounced = debounce(func, { delay: DELAY });
      const first = debounced('a');
      clock.tick(DELAY);
      await first;
      const second = debounced('b');
      assert.notStrictEqual(second, first);

      clock.tick(DELAY);
      await second;
      assert.deepStrictEqual(calls, [['a'], ['b']]);
    });

    test('rejects when the function throws', async () => {
      const failing = debounce(
        () => {
          throw new Error('refresh failed');
        },
        { delay: DELAY }
      );
      const promise = failing();
      clock.tick(DELAY);
      await assert.rejects(promise, /refresh failed/);
    });

    test('runs the function within maxWait even while calls keep coming', async () => {
      const debounced = debounce(func, { delay: DELAY, maxWait: 3 * DELAY });
      const promise = debounced(0);

      for (let i = 1; i <= 14; i++) {
        clock.tick(100);
        debounced(i);
      }
      assert.strictEqual(calls.length, 0);

      clock.tick(100);
      await promise;
      assert.deepStrictEqual(calls, [[14]]);
      assert.strictEqual(debounced.pending(), false);
    });

    test('cancel() drops the pending call and rejects its promise', async () => {
      const debounced = debounce(func, { delay: DELAY });
      const promise = debounced('a');
      debounced.cancel();

      clock.tick(2 * DELAY);
      assert.strictEqual(calls.length, 0);
      assert.strictEqual(debounced.pending(), false);
      await assert.rejects(promise, /cancelled/);
    });

    test('flush() runs the pending call now and resolves its promise', async () => {
      const debounced = debounce(func, { delay: DELAY, maxWait: 3 * DELAY });
      const promise = debounced('a');
      clock.tick(100);

      assert.strictEqual(await debounced.flush(), RESULT);
      await promise;
      assert.deepStrictEqual(calls, [['a']]);
      assert.strictEqual(debounced.pending(), false);

      clock.tick(2 * DELAY);
      assert.strictEqual(calls.length, 1);
    });
  });

  suite('debounce (immediate)', () => {
    test('runs the function right away and resolves with its result', async () => {
      const debounced = debounce(func, { delay: DELAY, immediate: true });
      const promise = debounced('a');

      assert.deepStrictEqual(calls, [['a']]);
      assert.strictEqual(await promise, RESULT);
    });

    test('resolves with undefined when the function returns nothing', async () => {
      const debounced = debounce(
        () => {
          calls.push('ran');
        },
        { delay: DELAY, immediate: true }
      );

      assert.strictEqual(await debounced(), undefined);
      assert.deepStrictEqual(calls, ['ran']);
    });

    test('does not run the function again for calls within the delay', async () => {
      const debounced = debounce(func, { delay: DELAY, immediate: true });
      debounced('a');
      debounced('b');

      assert.deepStrictEqual(calls, [['a']]);
      assert.strictEqual(debounced.pending(), true);
    });

    test('runs the function again for the calls made during the wait', async () => {
      const debounced = debounce(func, { delay: DELAY, immediate: true });
      debounced('a');
      const trailing = debounced('b');

      clock.tick(DELAY);
      await trailing;
      assert.deepStrictEqual(calls, [['a'], ['b']]);
    });

    test('runs the function again on the next call after the delay', async () => {
      const debounced = debounce(func, { delay: DELAY, immediate: true });
      debounced('a');
      clock.tick(DELAY + 1);
      debounced('b');

      assert.deepStrictEqual(calls, [['a'], ['b']]);
    });
  });

  suite('debounceRefresh', () => {
    test('waits for the delay and runs at the latest after three times the delay', async () => {
      const debounced = debounceRefresh(func, DELAY);
      const promise = debounced('a');

      clock.tick(DELAY);
      await promise;
      assert.deepStrictEqual(calls, [['a']]);

      const steady = debounceRefresh(func, DELAY);
      const steadyPromise = steady(0);
      for (let i = 1; i <= 14; i++) {
        clock.tick(100);
        steady(i);
      }
      clock.tick(100);
      await steadyPromise;
      assert.deepStrictEqual(calls, [['a'], [14]]);
    });
  });

  suite('debounceConfig', () => {
    test('runs the function immediately', async () => {
      const debounced = debounceConfig(func, DELAY);
      const promise = debounced('a');

      assert.deepStrictEqual(calls, [['a']]);
      assert.strictEqual(await promise, RESULT);
    });
  });
});
