const assert = require('assert');

suite('TreeModels Test Suite', () => {
  let module;

  setup(() => {
    module = require('../../dist/models/treeModels');
  });

  test('should load model module', () => {
    assert(module !== undefined, 'Model module should be defined');
  });

  test('should export model types', () => {
    assert(typeof module === 'object');
  });
});
