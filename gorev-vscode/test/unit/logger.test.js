const assert = require('assert');

suite('Logger Test Suite', () => {
  let Logger;

  setup(() => {
    Logger = require('../../dist/utils/logger').Logger;
  });

  test('should have Logger class', () => {
    assert(Logger);
    assert(typeof Logger.info === 'function');
    assert(typeof Logger.error === 'function');
    assert(typeof Logger.warn === 'function');
  });

  test('should log info messages', () => {
    assert.doesNotThrow(() => {
      Logger.info('Test message');
    });
  });

  test('should log error messages', () => {
    assert.doesNotThrow(() => {
      Logger.error('Test error');
    });
  });

  test('should log warning messages', () => {
    assert.doesNotThrow(() => {
      Logger.warn('Test warning');
    });
  });
});
