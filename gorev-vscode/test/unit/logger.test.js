const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const loggerPath = require.resolve('../../dist/utils/logger');

// Logger creates its output channel when the module is evaluated, so the
// module is loaded again with the channel captured to see what it writes.
function loadLogger(sandbox, channel) {
  delete require.cache[loggerPath];
  sandbox.stub(vscode.window, 'createOutputChannel').returns(channel);
  return require(loggerPath);
}

suite('Logger Test Suite', () => {
  let helper;
  let sandbox;
  let channel;
  let Logger;
  let LogLevel;

  setup(() => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    channel = { appendLine: sandbox.stub(), show: sandbox.stub() };
    ({ Logger, LogLevel } = loadLogger(sandbox, channel));
  });

  teardown(() => {
    helper.cleanup();
    delete require.cache[loggerPath];
  });

  test('writes to an output channel named Gorev', () => {
    assert(vscode.window.createOutputChannel.calledWithExactly('Gorev'));
  });

  test('show() reveals the output channel', () => {
    Logger.show();

    assert(channel.show.calledOnce);
  });

  test('writes a timestamped line with the level and the message', () => {
    Logger.info('Task created', 42);

    assert.strictEqual(channel.appendLine.callCount, 1);
    const [line] = channel.appendLine.firstCall.args;
    assert.match(line, /^\[\d{4}-\d{2}-\d{2}T[\d:.]+Z\] \[INFO\] Task created 42$/);
  });

  test('writes object arguments as indented JSON', () => {
    const circular = {};
    circular.self = circular;

    Logger.warn({ id: 'abc' }, circular);

    const [line] = channel.appendLine.firstCall.args;
    assert(line.endsWith(`[WARN] {\n  "id": "abc"\n} [object Object]`), line);
  });

  test('writes an error with its stack instead of an empty object', () => {
    const failure = new TypeError('thing is undefined');

    Logger.error('Failed to update:', failure);

    const [line] = channel.appendLine.firstCall.args;
    assert(line.includes(`[ERROR] Failed to update: TypeError: thing is undefined`));
    assert(line.includes('logger.test.js'), 'the stack names where the error was thrown');
  });

  test('logs info, warning and error at the default level but not debug', () => {
    Logger.debug('d');
    Logger.info('i');
    Logger.warn('w');
    Logger.error('e');

    assert.deepStrictEqual(
      channel.appendLine.args.map(([line]) => line.match(/\] \[(\w+)\] /)[1]),
      ['INFO', 'WARN', 'ERROR']
    );
  });

  test('logs debug messages once the level is Debug', () => {
    Logger.setLogLevel(LogLevel.Debug);
    Logger.debug('d');

    assert(channel.appendLine.calledOnce);
    assert(channel.appendLine.firstCall.args[0].includes('[DEBUG] d'));
  });

  test('logs only errors at the Error level', () => {
    Logger.setLogLevel(LogLevel.Error);
    Logger.info('i');
    Logger.warn('w');
    Logger.error('e');

    assert(channel.appendLine.calledOnce);
    assert(channel.appendLine.firstCall.args[0].includes('[ERROR] e'));
  });
});
