const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const loggerPath = require.resolve('../../dist/utils/logger');

// The logger's levels, Debug being the most verbose and Error the least
const LEVEL_DEBUG = 0;
const LEVEL_ERROR = 3;

// Logger creates its output channel when the module is evaluated, so the
// module is loaded again with the channel captured to see what it writes.
function loadLogger(helper) {
  delete require.cache[loggerPath];
  const channels = helper.fakeOutputChannels();
  const logger = require(loggerPath);
  return { ...logger, channel: channels[0] };
}

suite('Logger Test Suite', () => {
  let helper;
  let channel;
  let Logger;

  setup(() => {
    helper = new TestHelper();
    ({ Logger, channel } = loadLogger(helper));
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

  test('masks what a name that says secret holds, at any depth, and keeps the rest', () => {
    Logger.info('[ApiClient] Request:', {
      action: 'configure',
      api_key: 'sk-or-1',
      model: 'openai/gpt-4o-mini',
      nested: [{ token: 'abc', keep: 1 }],
      when: new Date('2026-01-02T03:04:05Z'),
      nothing: null,
    });

    const [line] = channel.appendLine.firstCall.args;
    assert(line.includes('"api_key": "***"'));
    assert(line.includes('"token": "***"'));
    assert(line.includes('"model": "openai/gpt-4o-mini"'));
    assert(line.includes('"keep": 1'));
    assert(line.includes('"when": "2026-01-02T03:04:05.000Z"'));
    assert(line.includes('"nothing": null'));
    assert(!line.includes('sk-or-1'));
    assert(!line.includes('abc'));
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
    Logger.setLogLevel(LEVEL_DEBUG);
    Logger.debug('d');

    assert(channel.appendLine.calledOnce);
    assert(channel.appendLine.firstCall.args[0].includes('[DEBUG] d'));
  });

  test('logs only errors at the Error level', () => {
    Logger.setLogLevel(LEVEL_ERROR);
    Logger.info('i');
    Logger.warn('w');
    Logger.error('e');

    assert(channel.appendLine.calledOnce);
    assert(channel.appendLine.firstCall.args[0].includes('[ERROR] e'));
  });
});
