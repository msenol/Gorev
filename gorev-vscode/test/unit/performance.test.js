const assert = require('assert');
const TestHelper = require('../utils/testHelper');

const loggerPath = require.resolve('../../dist/utils/logger');
const performancePath = require.resolve('../../dist/utils/performance');

const STARTED = /^\[DEBUG\] \[Performance\] Started: load\.tasks \(ID: load\.tasks-\d+-[0-9a-z]+\)/;

// The monitor logs through the Logger, which creates its output channel when
// its module is evaluated, so both modules are loaded again with the channel
// captured, at the debug level the monitor writes at.
function loadPerformance(helper) {
  delete require.cache[loggerPath];
  delete require.cache[performancePath];
  const channels = helper.fakeOutputChannels();
  const { Logger } = require(loggerPath);
  Logger.setLogLevel(0); // the debug level, the most verbose one
  return { measureAsync: require(performancePath).measureAsync, channel: channels[0] };
}

/** The log lines without their timestamp */
function messages(channel) {
  return channel.lines.map((line) => line.replace(/^\[[^\]]+\] /, ''));
}

suite('Performance Test Suite', () => {
  let helper;
  let measureAsync;
  let channel;
  let now;

  setup(() => {
    helper = new TestHelper();
    now = helper.sandbox.stub(performance, 'now').returns(0);
    ({ measureAsync, channel } = loadPerformance(helper));
  });

  teardown(() => {
    helper.cleanup();
    delete require.cache[loggerPath];
    delete require.cache[performancePath];
  });

  test('returns the result of the operation', async () => {
    assert.strictEqual(await measureAsync('load.tasks', async () => 'tasks'), 'tasks');
  });

  test('logs the start and the end of the operation with its reason', async () => {
    await measureAsync('load.tasks', async () => undefined, 'initial');

    assert.match(messages(channel)[0], STARTED);
    assert.strictEqual(messages(channel)[0].endsWith(' - Reason: initial'), true);
    assert.strictEqual(
      messages(channel)[1],
      '[DEBUG] [Performance] SUCCESS: load.tasks (0.00ms) - initial'
    );
    assert.strictEqual(channel.lines.length, 2);
  });

  test('logs a failing operation as failed and lets its error through', async () => {
    await assert.rejects(
      measureAsync('load.tasks', async () => {
        throw new Error('offline');
      }),
      /offline/
    );

    assert.match(messages(channel)[0], STARTED);
    assert.strictEqual(messages(channel)[1], '[DEBUG] [Performance] FAILED: load.tasks (0.00ms)');
    assert.strictEqual(channel.lines.length, 2);
  });

  test('warns about an operation that takes longer than a second', async () => {
    now.onFirstCall().returns(0).onSecondCall().returns(1500);

    await measureAsync('load.tasks', async () => undefined);

    assert.strictEqual(
      messages(channel)[1],
      '[DEBUG] [Performance] SUCCESS: load.tasks (1500.00ms)'
    );
    assert.strictEqual(
      messages(channel)[2],
      '[WARN] [Performance] Slow operation detected: load.tasks took 1500.00ms'
    );
    assert.strictEqual(channel.lines.length, 3);
  });
});
