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

/** The result of a tool that answered `text` */
function answered(text) {
  return { content: [{ type: 'text', text }] };
}

/** A UUID that differs for every call, grouped by a prefix */
function idFactory(prefix) {
  let count = 0;
  return () => {
    count += 1;
    const serial = count.toString(16).padStart(12, '0');
    return `0000000${prefix}-0000-4000-8000-${serial}`;
  };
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

    // The tools the seeder calls, answered the way the MCP bridge does
    mockAxios.onGet('/templates').reply(200, { success: true, data: TEMPLATES });
    mockAxios
      .onPost('/mcp/proje_olustur')
      .reply(() => [200, answered(`✓ Project created\nID: ${nextProject()}`)]);
    mockAxios.onPost('/mcp/aktif_proje').reply(200, answered('✓ Active project set'));
    mockAxios
      .onPost('/mcp/templateden_gorev_olustur')
      .reply(() => [200, answered(`✓ Task created\nID: ${nextTask()}`)]);
    mockAxios.onPost('/mcp/gorev_duzenle').reply(200, answered('✓ Task updated'));
    mockAxios.onPost('/mcp/gorev_bagimlilik_ekle').reply(200, answered('✓ Dependency added'));
    mockAxios.onPost('/mcp/gorev_guncelle').reply(200, answered('✓ Task updated'));
    mockAxios
      .onPost('/mcp/gorev_hierarchy')
      .reply(() => [200, answered(`✓ Subtask created\nID: ${nextSubtask()}`)]);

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

      // Every call went to the bridge of the server, under the name of a tool
      const posts = TestHelper.sent(mockAxios, 'post');
      assert(posts.every(([url]) => url.startsWith('/mcp/')));

      const projectIds = TestHelper.sent(mockAxios, 'post', '/mcp/proje_olustur').map(
        ([, body]) => body.isim
      );
      assert.strictEqual(projectIds.length, 5);
      assert(projectIds.includes('🔧 Backend API'));
      // The first project becomes the active one
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post', '/mcp/aktif_proje'), [
        ['/mcp/aktif_proje', { action: 'set', proje_id: '0000000a-0000-4000-8000-000000000001' }],
      ]);

      const createdTasks = TestHelper.sent(mockAxios, 'post', '/mcp/templateden_gorev_olustur');
      assert(createdTasks.length > 10);
      for (const [, body] of createdTasks) {
        assert(TEMPLATES.some((template) => template.id === body.template_id));
        assert.strictEqual(typeof body.degerler, 'object');
      }
      // A task the seeder puts in its project: the task and the project by id
      for (const [, body] of TestHelper.sent(mockAxios, 'post', '/mcp/gorev_duzenle')) {
        assert(body.id.startsWith('0000000b-'));
        assert(body.project_id.startsWith('0000000a-'));
      }

      // Dependencies between the first tasks, in creation order
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post', '/mcp/gorev_bagimlilik_ekle'), [
        [
          '/mcp/gorev_bagimlilik_ekle',
          { source_id: taskId(0), target_id: taskId(4), baglanti_tipi: 'blocks' },
        ],
        [
          '/mcp/gorev_bagimlilik_ekle',
          { source_id: taskId(4), target_id: taskId(5), baglanti_tipi: 'blocks' },
        ],
        [
          '/mcp/gorev_bagimlilik_ekle',
          { source_id: taskId(7), target_id: taskId(8), baglanti_tipi: 'depends_on' },
        ],
      ]);

      // Statuses of the tasks at the indexes the seeder picks
      const statusUpdates = TestHelper.sent(mockAxios, 'post', '/mcp/gorev_guncelle').map(
        ([, body]) => [body.id, body.durum]
      );
      assert.deepStrictEqual(statusUpdates, [
        [taskId(1), 'devam_ediyor'],
        [taskId(4), 'devam_ediyor'],
        [taskId(7), 'devam_ediyor'],
        [taskId(2), 'tamamlandi'],
        [taskId(10), 'tamamlandi'],
      ]);

      const hierarchy = TestHelper.sent(mockAxios, 'post', '/mcp/gorev_hierarchy').map(
        ([, body]) => body
      );
      const subtasks = hierarchy.filter((body) => body.action === 'create_subtask');
      assert(subtasks.length > 3);
      for (const body of subtasks) {
        // Under a task, or under the first subtask for a nested one
        assert(/^0000000[bc]-/.test(body.parent_id));
        assert.strictEqual(typeof body.title, 'string');
        assert.strictEqual(typeof body.priority, 'string');
      }
      assert(subtasks.some((body) => body.parent_id.startsWith('0000000c-')));

      // The tasks of the hierarchy test are put under their parents
      const parents = hierarchy.filter((body) => body.action === 'change_parent');
      assert(parents.length > 0);
      for (const body of parents) {
        assert(body.task_id.startsWith('0000000b-'));
        assert(body.new_parent_id.startsWith('0000000b-'));
      }

      // One report per stage of the seeding, the last one saying so
      assert.strictEqual(progress.report.callCount, 10);
      assert.strictEqual(progress.report.lastCall.args[0].message, ENGLISH['testData.completed']);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.lastCall.args, [
        ENGLISH['testData.success'],
      ]);
      assert(helper.stubs.showErrorMessage.notCalled);
    });

    test('takes a tool that refused as a failed step, and goes on seeding', async () => {
      // Registered after the routes of the setup, so it answers first
      mockAxios.onPost('/mcp/proje_olustur').reply(200, {
        content: [{ type: 'text', text: 'isim is required' }],
        isError: true,
      });
      helper.stubs.showInformationMessage.onFirstCall().resolves(ENGLISH['testData.yesCreate']);

      await seeder.seedTestData();

      // No project came out of it, so none was made active; the tasks went on
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post', '/mcp/aktif_proje'), []);
      assert(TestHelper.sent(mockAxios, 'post', '/mcp/templateden_gorev_olustur').length > 10);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.lastCall.args, [
        ENGLISH['testData.success'],
      ]);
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
          TestHelper.apiTask('a1', { status: 'beklemede' }),
          TestHelper.apiTask('b2', { status: 'devam_ediyor' }),
          TestHelper.apiTask('c3', { status: 'tamamlandi' }),
        ],
      });
      mockAxios.onDelete(/\/tasks\/[abc][123]$/).reply(200, { success: true });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['testData.yesDelete']);

      await seeder.clearTestData();

      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'delete'), [
        '/tasks/a1',
        '/tasks/b2',
        '/tasks/c3',
      ]);
      assert.deepStrictEqual(helper.stubs.showInformationMessage.args, [
        [ENGLISH['testData.cleared']],
      ]);
    });

    test('goes on deleting when one task cannot be deleted', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(200, {
        success: true,
        data: [TestHelper.apiTask('a1'), TestHelper.apiTask('b2')],
      });
      mockAxios.onDelete('/tasks/a1').reply(500, { error: true, message: 'has subtasks' });
      mockAxios.onDelete('/tasks/b2').reply(200, { success: true });
      helper.stubs.showWarningMessage.onFirstCall().resolves(ENGLISH['testData.yesDelete']);

      await seeder.clearTestData();

      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'delete'), ['/tasks/a1', '/tasks/b2']);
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
