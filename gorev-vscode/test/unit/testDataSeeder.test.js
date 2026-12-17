const assert = require('assert');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');

const ENGLISH = TestHelper.ENGLISH;

const { TestDataSeeder } = require('../../dist/debug/testDataSeeder');

const TEMPLATES = ['bug', 'feature', 'research', 'debt'].map((alias) => ({
  id: `tpl-${alias}`,
  name: alias,
  definition: '',
  alias,
  category: 'development',
  fields: [],
  active: true,
}));

/** A UUID that differs for every call, grouped by a prefix */
function idFactory(prefix) {
  let count = 0;
  return () => {
    count += 1;
    const serial = count.toString(16).padStart(12, '0');
    return `0000000${prefix}-0000-4000-8000-${serial}`;
  };
}

function json(request) {
  return JSON.parse(request.data);
}

/** The id the task factory hands out for the task created at `index` */
function taskId(index) {
  return `0000000b-0000-4000-8000-${(index + 1).toString(16).padStart(12, '0')}`;
}

suite('TestDataSeeder Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let seeder;
  let progress;
  const nextProject = idFactory('a');
  const nextTask = idFactory('b');
  const nextSubtask = idFactory('c');

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    helper.setupCommonStubs();
    progress = helper.stubProgress();

    ({ client, mockAxios } = helper.createMockAPIClient());

    mockAxios.onGet('/templates').reply(200, { success: true, data: TEMPLATES });
    mockAxios
      .onPost('/projects')
      .reply(() => [200, { success: true, data: { id: nextProject() } }]);
    mockAxios.onPut(/\/projects\/[^/]+\/activate$/).reply(200, { success: true, data: {} });
    mockAxios
      .onPost('/tasks/from-template')
      .reply(() => [200, { success: true, data: { id: nextTask(), title: 'T' } }]);
    mockAxios.onPut(/\/tasks\/[^/]+$/).reply(200, { success: true, data: {} });
    mockAxios.onPost(/\/tasks\/[^/]+\/dependencies$/).reply(200, { success: true });
    mockAxios
      .onPost(/\/tasks\/[^/]+\/subtasks$/)
      .reply(() => [200, { success: true, data: { id: nextSubtask(), title: 'S' } }]);

    seeder = new TestDataSeeder(client);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('seedTestData', () => {
    test('creates nothing when the user declines', async () => {
      helper.stubs.showInformationMessage.onFirstCall().resolves(ENGLISH['testData.no']);

      await seeder.seedTestData();

      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['testData.confirmSeed'], ENGLISH['testData.yesCreate'], ENGLISH['testData.no']],
      ]);
      assert.strictEqual(mockAxios.history.get.length, 0);
      assert.strictEqual(mockAxios.history.post.length, 0);
    });

    test('creates the projects, the tasks from the templates, their relations and reports the progress', async () => {
      helper.stubs.showInformationMessage.onFirstCall().resolves(ENGLISH['testData.yesCreate']);

      await seeder.seedTestData();

      const projectIds = mockAxios.history.post
        .filter((request) => request.url === '/projects')
        .map((request) => json(request).isim);
      assert.strictEqual(projectIds.length, 5);
      assert(projectIds.includes('🔧 Backend API'));
      assert.deepStrictEqual(
        mockAxios.history.put
          .filter((request) => request.url.endsWith('/activate'))
          .map((request) => request.url),
        ['/projects/0000000a-0000-4000-8000-000000000001/activate']
      );

      const createdTasks = mockAxios.history.post.filter((r) => r.url === '/tasks/from-template');
      assert(createdTasks.length > 10);
      for (const request of createdTasks) {
        const body = json(request);
        assert(TEMPLATES.some((template) => template.id === body.template_id));
        assert.strictEqual(typeof body.degerler, 'object');
      }

      // Dependencies between the first tasks, in creation order
      assert.deepStrictEqual(
        mockAxios.history.post
          .filter((request) => request.url.endsWith('/dependencies'))
          .map((request) => [request.url, json(request)]),
        [
          [`/tasks/${taskId(4)}/dependencies`, { kaynak_id: taskId(0), baglanti_tipi: 'blocks' }],
          [`/tasks/${taskId(5)}/dependencies`, { kaynak_id: taskId(4), baglanti_tipi: 'blocks' }],
          [
            `/tasks/${taskId(8)}/dependencies`,
            { kaynak_id: taskId(7), baglanti_tipi: 'depends_on' },
          ],
        ]
      );

      // Statuses of the tasks at the indexes the seeder picks
      const statusUpdates = mockAxios.history.put
        .filter((request) => /^\/tasks\/[^/]+$/.test(request.url) && json(request).durum)
        .map((request) => [request.url, json(request).durum]);
      assert.deepStrictEqual(statusUpdates, [
        [`/tasks/${taskId(1)}`, 'devam_ediyor'],
        [`/tasks/${taskId(4)}`, 'devam_ediyor'],
        [`/tasks/${taskId(7)}`, 'devam_ediyor'],
        [`/tasks/${taskId(2)}`, 'tamamlandi'],
        [`/tasks/${taskId(10)}`, 'tamamlandi'],
      ]);

      const subtasks = mockAxios.history.post.filter((r) => r.url.endsWith('/subtasks'));
      assert(subtasks.length > 3);
      for (const request of subtasks) {
        // Under a task, or under the first subtask for a nested one
        assert(/^\/tasks\/0000000[bc]-/.test(request.url));
        assert.strictEqual(typeof json(request).title, 'string');
      }
      assert(subtasks.some((request) => request.url.startsWith('/tasks/0000000c-')));

      // One report per stage of the seeding, the last one saying so
      assert.strictEqual(progress.report.callCount, 10);
      assert.strictEqual(progress.report.lastCall.args[0].message, ENGLISH['testData.completed']);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.lastCall.args, [
        ENGLISH['testData.success'],
      ]);
      assert(helper.stubs.showErrorMessage.notCalled);
    });

    test('stops with a message when the templates cannot be loaded', async () => {
      mockAxios.onGet('/templates').reply(500, { error: true, message: 'down' });
      helper.stubs.showInformationMessage.onFirstCall().resolves(ENGLISH['testData.yesCreate']);

      await seeder.seedTestData();

      assert.deepStrictEqual(helper.stubs.showErrorMessage.args, [
        [
          ENGLISH['testData.failed'].replace(
            '{0}',
            'Failed to fetch templates. Make sure the server is running.'
          ),
        ],
      ]);
      assert.strictEqual(mockAxios.history.post.length, 0);
    });
  });

  suite('clearTestData', () => {
    test('deletes nothing when the user declines', async () => {
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['testData.no']);

      await seeder.clearTestData();

      assert.deepStrictEqual(helper.stubs.showWarningMessage.args, [
        [ENGLISH['testData.confirmClear'], ENGLISH['testData.yesDelete'], ENGLISH['testData.no']],
      ]);
      assert.strictEqual(mockAxios.history.get.length, 0);
    });

    test('deletes every task the server lists', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(200, {
        success: true,
        data: [
          TestHelper.apiTask({ id: 'a1', status: 'beklemede' }),
          TestHelper.apiTask({ id: 'b2', status: 'devam_ediyor' }),
          TestHelper.apiTask({ id: 'c3', status: 'tamamlandi' }),
        ],
      });
      mockAxios.onDelete(/\/tasks\/[abc][123]$/).reply(200, { success: true });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['testData.yesDelete']);

      await seeder.clearTestData();

      assert.deepStrictEqual(
        mockAxios.history.delete.map((request) => request.url),
        ['/tasks/a1', '/tasks/b2', '/tasks/c3']
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['testData.cleared']],
      ]);
    });

    test('goes on deleting when one task cannot be deleted', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(200, {
        success: true,
        data: [TestHelper.apiTask({ id: 'a1' }), TestHelper.apiTask({ id: 'b2' })],
      });
      mockAxios.onDelete('/tasks/a1').reply(500, { error: true, message: 'has subtasks' });
      mockAxios.onDelete('/tasks/b2').reply(200, { success: true });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['testData.yesDelete']);

      await seeder.clearTestData();

      assert.deepStrictEqual(
        mockAxios.history.delete.map((request) => request.url),
        ['/tasks/a1', '/tasks/b2']
      );
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['testData.cleared']],
      ]);
    });

    test('reports a list that cannot be read', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(500, { error: true, message: 'down' });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['testData.yesDelete']);

      await seeder.clearTestData();

      assert.strictEqual(
        helper.stubs.showErrorMessage.args[0][0],
        ENGLISH['testData.clearFailed'].replace(
          '{0}',
          'API Error 500 at /tasks?tum_projeler=true: down'
        )
      );
      assert.strictEqual(mockAxios.history.delete.length, 0);
    });
  });
});
