const assert = require('assert');

suite('Utils Test Suite', () => {
  test('should load config utils', () => {
    assert(require('../../dist/utils/config'));
  });

  test('should load logger utils', () => {
    assert(require('../../dist/utils/logger'));
  });

  test('should load constants', () => {
    assert(require('../../dist/utils/constants'));
  });
});
