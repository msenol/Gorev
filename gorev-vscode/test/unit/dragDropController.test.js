const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { DragDropController } = require('../../dist/providers/dragDropController');
const { GroupingStrategy } = require('../../dist/models/treeModels');
const { DragDataType } = require('../../dist/utils/dragDropTypes');

const ENGLISH = TestHelper.ENGLISH;

function item(gorev, groupKey) {
  return { task: gorev, groupKey, parent: groupKey ? { groupKey } : undefined };
}

const STATUS_GROUP = item(undefined, 'devam_ediyor');
const PRIORITY_GROUP = item(undefined, 'yuksek');
const PROJECT_GROUP = item(undefined, 'p2');

suite('DragDropController Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let stubs;
  let controller;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    ({ client, mockAxios } = helper.createMockAPIClient());
    stubs = helper.setupCommonStubs();
    controller = new DragDropController(client);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('handleDrag', () => {
    test('offers one dragged task under the task mime type', async () => {
      const transfer = new vscode.DataTransfer();

      await controller.handleDrag([item(TestHelper.gorev('a'), 'beklemede')], transfer, undefined);

      assert.deepStrictEqual(transfer.get(DragDataType.Task).value, {
        type: DragDataType.Task,
        task: TestHelper.gorev('a'),
        sourceGroupKey: 'beklemede',
      });
      assert.strictEqual(transfer.get(DragDataType.Tasks), undefined);
    });

    test('offers several dragged tasks under the tasks mime type', async () => {
      const transfer = new vscode.DataTransfer();

      await controller.handleDrag(
        [item(TestHelper.gorev('a'), 'beklemede'), item(TestHelper.gorev('b'))],
        transfer,
        undefined
      );

      assert.deepStrictEqual(transfer.get(DragDataType.Tasks).value, {
        type: DragDataType.Tasks,
        tasks: [TestHelper.gorev('a'), TestHelper.gorev('b')],
        sourceGroupKey: 'beklemede',
      });
      assert.strictEqual(transfer.get(DragDataType.Task), undefined);
    });

    test('offers nothing when the items carry no task', async () => {
      const transfer = new vscode.DataTransfer();

      await controller.handleDrag([STATUS_GROUP], transfer, undefined);

      assert.strictEqual(transfer.get(DragDataType.Task), undefined);
      assert.strictEqual(transfer.get(DragDataType.Tasks), undefined);
    });

    test('declares the mime types it handles', () => {
      assert.deepStrictEqual(controller.dragMimeTypes, [DragDataType.Task, DragDataType.Tasks]);
      assert.deepStrictEqual(controller.dropMimeTypes, [DragDataType.Task, DragDataType.Tasks]);
    });
  });

  suite('canDrop', () => {
    function transferWith(gorev) {
      const transfer = new vscode.DataTransfer();
      transfer.set(
        DragDataType.Task,
        new vscode.DataTransferItem({ type: DragDataType.Task, task: gorev })
      );
      return transfer;
    }

    test('refuses a transfer without task data', () => {
      assert.strictEqual(controller.canDrop(STATUS_GROUP, new vscode.DataTransfer()), false);
    });

    test('accepts a status group while grouping by status', () => {
      assert.strictEqual(
        controller.canDrop(STATUS_GROUP, transferWith(TestHelper.gorev('a'))),
        true
      );
    });

    test('refuses a group of a grouping it cannot interpret', () => {
      controller.setGroupingStrategy(GroupingStrategy.ByTag);
      try {
        assert.strictEqual(
          controller.canDrop(item(undefined, 'ui'), transferWith(TestHelper.gorev('a'))),
          false
        );
      } finally {
        controller.setGroupingStrategy(GroupingStrategy.ByStatus);
      }
    });

    test('accepts a task target and a root task dropped on empty space', () => {
      assert.strictEqual(
        controller.canDrop(item(TestHelper.gorev('b')), transferWith(TestHelper.gorev('a'))),
        true
      );
      assert.strictEqual(
        controller.canDrop(undefined, transferWith(TestHelper.gorev('a', { parent_id: 'p' }))),
        true
      );
      assert.strictEqual(controller.canDrop(undefined, transferWith(TestHelper.gorev('a'))), false);
    });
  });

  suite('handleDrop', () => {
    /** Drags the items and returns the transfer the controller filled */
    async function dragged(...items) {
      const transfer = new vscode.DataTransfer();
      await controller.handleDrag(items, transfer, undefined);
      return transfer;
    }

    test('changes the status of a task dropped on a status group', async () => {
      mockAxios.onPut('/tasks/a').reply(200, { success: true });

      await controller.handleDrop(
        STATUS_GROUP,
        await dragged(item(TestHelper.gorev('a'))),
        undefined
      );

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { durum: 'devam_ediyor' });
      assert(stubs.showErrorMessage.notCalled);
      assert(stubs.showInformationMessage.notCalled);
    });

    test('does nothing when the task already has the status of the group', async () => {
      await controller.handleDrop(
        STATUS_GROUP,
        await dragged(item(TestHelper.gorev('a', { durum: 'devam_ediyor' }))),
        undefined
      );

      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('changes the priority on a priority group of the current grouping', async () => {
      mockAxios.onPut('/tasks/a').reply(200, { success: true });
      controller.setGroupingStrategy(GroupingStrategy.ByPriority);

      await controller.handleDrop(
        PRIORITY_GROUP,
        await dragged(item(TestHelper.gorev('a'))),
        undefined
      );

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { oncelik: 'yuksek' });
    });

    test('moves a task to the project of a project group, or out of any project', async () => {
      mockAxios.onPut('/tasks/a').reply(200, { success: true });
      controller.setGroupingStrategy(GroupingStrategy.ByProject);

      await controller.handleDrop(
        PROJECT_GROUP,
        await dragged(item(TestHelper.gorev('a', { proje_id: 'p1' }))),
        undefined
      );
      await controller.handleDrop(
        item(undefined, 'no-project'),
        await dragged(item(TestHelper.gorev('a', { proje_id: 'p1' }))),
        undefined
      );

      assert.deepStrictEqual(
        TestHelper.sent(mockAxios, 'put').map(([, body]) => body),
        [{ proje_id: 'p2' }, { proje_id: '' }]
      );
      assert.strictEqual(stubs.showInformationMessage.callCount, 2);
      assert(
        stubs.showInformationMessage.alwaysCalledWithExactly(
          ENGLISH['dragDrop.taskMoved'].replace('{0}', 'Task a')
        )
      );
    });

    test('does nothing for a group of a grouping it cannot interpret', async () => {
      controller.setGroupingStrategy(GroupingStrategy.ByTag);

      await controller.handleDrop(
        item(undefined, 'ui'),
        await dragged(item(TestHelper.gorev('a'))),
        undefined
      );

      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('makes the task a subtask of the task it is dropped on', async () => {
      mockAxios.onPut('/tasks/a/parent').reply(200, { success: true });
      stubs.showQuickPick.resolves({ value: 'make_subtask' });

      await controller.handleDrop(
        item(TestHelper.gorev('b')),
        await dragged(item(TestHelper.gorev('a'))),
        undefined
      );

      const [options] = stubs.showQuickPick.firstCall.args;
      assert.deepStrictEqual(
        options.map((option) => option.value),
        ['make_subtask', 'create_dependency']
      );
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { new_parent_id: 'b' });
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(
          ENGLISH['dragDrop.nowSubtaskOf'].replace('{0}', 'Task a').replace('{1}', 'Task b')
        )
      );
    });

    suite('a dependency between the dragged task and the task it is dropped on', () => {
      const BLOCKS = ENGLISH['dragDrop.dependencyType.blocks'];
      const DEPENDS_ON = ENGLISH['dragDrop.dependencyType.dependsOn'];
      const RELATED_TO = ENGLISH['dragDrop.dependencyType.relatedTo'];

      /**
       * Drops `a` on `b` and picks the choice with the given label, or none
       * when no label is given; returns the choices offered
       */
      async function link(label) {
        mockAxios.onPost(/\/tasks\/[ab]\/dependencies/).reply(200, { success: true });
        stubs.showQuickPick.onFirstCall().resolves({ value: 'create_dependency' });
        stubs.showQuickPick
          .onSecondCall()
          .callsFake((items) => Promise.resolve(items.find((option) => option.label === label)));

        await controller.handleDrop(
          item(TestHelper.gorev('b')),
          await dragged(item(TestHelper.gorev('a'))),
          undefined
        );

        return stubs.showQuickPick.secondCall.args[0];
      }

      test('offers the three sentences, each with the type it sends, who waits and the message', async () => {
        const options = await link(undefined);

        const sentence = (key) => ENGLISH[key].replace('{0}', 'Task a').replace('{1}', 'Task b');
        assert.deepStrictEqual(
          options.map((option) => [option.label, option.type, option.waits, option.description]),
          [
            [BLOCKS, 'depends_on', 'dropped', sentence('dragDrop.dependencyType.blocksDesc')],
            [
              DEPENDS_ON,
              'depends_on',
              'dragged',
              sentence('dragDrop.dependencyType.dependsOnDesc'),
            ],
            [RELATED_TO, 'related', 'dropped', sentence('dragDrop.dependencyType.relatedDesc')],
          ]
        );
        assert.strictEqual(
          stubs.showQuickPick.secondCall.args[1].placeHolder,
          ENGLISH['dragDrop.selectDependencyType']
        );
        assert.strictEqual(mockAxios.history.post.length, 0);
      });

      test('"Blocks": the task dropped on waits for the dragged one, through a depends_on link', async () => {
        await link(BLOCKS);

        // The server makes the task of the route wait for `kaynak_id`; the
        // direction says which task waits, so the type is the one of the schema
        assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post'), [
          ['/tasks/b/dependencies', { kaynak_id: 'a', baglanti_tipi: 'depends_on' }],
        ]);
        assert(
          stubs.showInformationMessage.calledOnceWithExactly(
            ENGLISH['dragDrop.dependencyType.blocksDesc']
              .replace('{0}', 'Task a')
              .replace('{1}', 'Task b')
          )
        );
      });

      test('"Depends on": the dragged task waits for the one it is dropped on', async () => {
        await link(DEPENDS_ON);

        assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post'), [
          ['/tasks/a/dependencies', { kaynak_id: 'b', baglanti_tipi: 'depends_on' }],
        ]);
        assert(
          stubs.showInformationMessage.calledOnceWithExactly(
            ENGLISH['dragDrop.dependencyType.dependsOnDesc']
              .replace('{0}', 'Task a')
              .replace('{1}', 'Task b')
          )
        );
      });

      test('"Related to" holds nothing back: stored from the task dropped on, like "Blocks"', async () => {
        await link(RELATED_TO);

        assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post'), [
          ['/tasks/b/dependencies', { kaynak_id: 'a', baglanti_tipi: 'related' }],
        ]);
        assert(
          stubs.showInformationMessage.calledOnceWithExactly(
            ENGLISH['dragDrop.dependencyType.relatedDesc']
              .replace('{0}', 'Task a')
              .replace('{1}', 'Task b')
          )
        );
      });

      test('stores nothing when no type is chosen', async () => {
        stubs.showQuickPick.onFirstCall().resolves({ value: 'create_dependency' });
        stubs.showQuickPick.onSecondCall().resolves(undefined);

        await controller.handleDrop(
          item(TestHelper.gorev('b')),
          await dragged(item(TestHelper.gorev('a'))),
          undefined
        );

        assert.strictEqual(mockAxios.history.post.length, 0);
        assert(stubs.showInformationMessage.notCalled);
      });
    });

    test('reports a circular parent change in the words of the product', async () => {
      mockAxios
        .onPut('/tasks/a/parent')
        .reply(400, { error: true, message: 'dairesel bağımlılık' });
      stubs.showQuickPick.resolves({ value: 'make_subtask' });

      await controller.handleDrop(
        item(TestHelper.gorev('b')),
        await dragged(item(TestHelper.gorev('a'))),
        undefined
      );

      assert(stubs.showErrorMessage.calledOnceWithExactly(ENGLISH['dragDrop.circularDependency']));
    });

    test('a subtask dropped on empty space becomes a root task', async () => {
      mockAxios.onPut('/tasks/a/parent').reply(200, { success: true });

      await controller.handleDrop(
        undefined,
        await dragged(item(TestHelper.gorev('a', { parent_id: 'b' }))),
        undefined
      );

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0][1], { new_parent_id: '' });
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(
          ENGLISH['dragDrop.nowRootTask'].replace('{0}', 'Task a')
        )
      );
    });

    test('a root task dropped on empty space stays as it is', async () => {
      await controller.handleDrop(undefined, await dragged(item(TestHelper.gorev('a'))), undefined);

      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('refuses to drop a task on itself', async () => {
      stubs.showQuickPick.resolves({ value: 'make_subtask' });

      await controller.handleDrop(
        item(TestHelper.gorev('a')),
        await dragged(item(TestHelper.gorev('a'))),
        undefined
      );

      assert(stubs.showWarningMessage.calledOnceWithExactly(ENGLISH['dragDrop.cannotSelfDepend']));
      assert.strictEqual(mockAxios.history.put.length, 0);
    });

    test('shows the error when the change fails', async () => {
      mockAxios.onPut('/tasks/a').reply(500, { error: true, message: 'boom' });

      await controller.handleDrop(
        STATUS_GROUP,
        await dragged(item(TestHelper.gorev('a'))),
        undefined
      );

      assert(
        stubs.showErrorMessage.calledOnceWithExactly(
          ENGLISH['dragDrop.dropFailed'].replace('{0}', 'API Error 500 at /tasks/a: boom')
        )
      );
    });

    test('several tasks dropped on a status group are all updated under a progress bar', async () => {
      mockAxios.onPut(/\/tasks\/[ab]$/).reply(200, { success: true });
      const { report } = helper.stubProgress();

      await controller.handleDrop(
        STATUS_GROUP,
        await dragged(item(TestHelper.gorev('a')), item(TestHelper.gorev('b'))),
        undefined
      );

      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'put'), ['/tasks/a', '/tasks/b']);
      // One share per operation: the bar is full after the last one, not beyond
      assert.deepStrictEqual(report.args, [[{ increment: 50 }], [{ increment: 50 }]]);
      assert(
        stubs.showInformationMessage.calledOnceWithExactly(
          ENGLISH['dragDrop.tasksMoved'].replace('{0}', '2')
        )
      );
    });
  });

  suite('configuration', () => {
    test('respects the allowStatusChange setting', async () => {
      const config = vscode.workspace.getConfiguration('gorev.dragDrop');
      await config.update('allowStatusChange', false, vscode.ConfigurationTarget.Global);
      try {
        const restricted = new DragDropController(client);
        const transfer = new vscode.DataTransfer();
        await restricted.handleDrag([item(TestHelper.gorev('a'))], transfer, undefined);

        assert.strictEqual(restricted.canDrop(STATUS_GROUP, transfer), false);
        await restricted.handleDrop(STATUS_GROUP, transfer, undefined);

        assert.strictEqual(mockAxios.history.put.length, 0);
      } finally {
        await config.update('allowStatusChange', undefined, vscode.ConfigurationTarget.Global);
      }
    });
  });
});
