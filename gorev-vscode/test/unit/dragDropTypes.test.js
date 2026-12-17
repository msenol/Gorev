const assert = require('assert');
const { DragDataType, DropTargetType } = require('../../dist/utils/dragDropTypes');

suite('DragDropTypes Test Suite', () => {
  test('DragDataType holds one mime type per kind of dragged data', () => {
    const mimeTypes = Object.values(DragDataType);

    assert.deepStrictEqual(mimeTypes, [
      'application/vnd.gorev.task',
      'application/vnd.gorev.tasks',
      'application/vnd.gorev.status',
      'application/vnd.gorev.priority',
      'application/vnd.gorev.project',
    ]);
    assert.strictEqual(new Set(mimeTypes).size, mimeTypes.length);
  });

  test('DropTargetType names the places a task can be dropped on', () => {
    assert.deepStrictEqual(Object.values(DropTargetType), [
      'status-group',
      'priority-group',
      'project-group',
      'task',
      'empty-area',
    ]);
  });
});
