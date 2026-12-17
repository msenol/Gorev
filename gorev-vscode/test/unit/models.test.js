const assert = require('assert');

suite('Models Test Suite', () => {
  test('should load common models', () => {
    assert(require('../../dist/models/common'));
  });

  test('should load gorev model', () => {
    assert(require('../../dist/models/gorev'));
  });

  test('should load proje model', () => {
    assert(require('../../dist/models/proje'));
  });

  test('should load template model', () => {
    assert(require('../../dist/models/template'));
  });
});
