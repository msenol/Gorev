const assert = require('assert');
const TestHelper = require('../utils/testHelper');

const CHILD = TestHelper.apiTask('s1', {
  title: 'Child',
  description: 'Draft',
  updated_at: '2026-01-02T00:00:00Z',
  project_id: undefined,
});
const API_TASK = TestHelper.apiTask('t1', {
  title: 'Write the release notes',
  description: 'Draft',
  updated_at: '2026-01-02T00:00:00Z',
  due_date: '2026-06-30T00:00:00Z',
  tags: [{ id: 'g1', name: 'urgent' }],
  dependency_count: 2,
  subtasks: [CHILD],
});
const TASK = {
  id: 't1',
  baslik: 'Write the release notes',
  aciklama: 'Draft',
  durum: 'beklemede',
  oncelik: 'orta',
  olusturma_tarihi: '2026-01-01T00:00:00Z',
  guncelleme_tarihi: '2026-01-02T00:00:00Z',
  son_tarih: '2026-06-30T00:00:00Z',
  proje_id: 'p1',
  proje_name: undefined,
  parent_id: undefined,
  etiketler: [{ id: 'g1', isim: 'urgent' }],
  alt_gorevler: [
    {
      id: 's1',
      baslik: 'Child',
      aciklama: 'Draft',
      durum: 'beklemede',
      oncelik: 'orta',
      olusturma_tarihi: '2026-01-01T00:00:00Z',
      guncelleme_tarihi: '2026-01-02T00:00:00Z',
      son_tarih: undefined,
      proje_id: undefined,
      proje_name: undefined,
      parent_id: undefined,
      etiketler: [],
      alt_gorevler: undefined,
      bagimli_gorev_sayisi: undefined,
      tamamlanmamis_bagimlilik_sayisi: undefined,
      bu_goreve_bagimli_sayisi: undefined,
      bagimliliklar: undefined,
    },
  ],
  bagimli_gorev_sayisi: 2,
  tamamlanmamis_bagimlilik_sayisi: undefined,
  bu_goreve_bagimli_sayisi: undefined,
  bagimliliklar: undefined,
};

suite('ApiClient Test Suite', () => {
  let helper;
  let client;
  let mockAxios;

  setup(() => {
    helper = new TestHelper();
    ({ client, mockAxios } = helper.createMockAPIClient());
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('Connection', () => {
    test('connects to a healthy server and tells its listeners', async () => {
      mockAxios.onGet('/health').reply(200, { status: 'ok' });
      const events = [];
      client.on('connected', () => events.push('connected'));

      await client.connect();

      assert.strictEqual(client.isConnected(), true);
      assert.deepStrictEqual(events, ['connected']);
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'get')[0], ['/health', undefined]);
    });

    test('does not connect to a server that answers but is not healthy', async () => {
      mockAxios.onGet('/health').reply(200, { status: 'starting' });

      await assert.rejects(() => client.connect(), /Server is not healthy: starting/);

      assert.strictEqual(client.isConnected(), false);
    });

    test('does not connect to a server that cannot be reached', async () => {
      mockAxios.onGet('/health').reply(500, { error: true, message: 'down' });

      await assert.rejects(() => client.connect(), /API Error 500 at \/health: down/);

      assert.strictEqual(client.isConnected(), false);
    });

    test('checkHealth tells a healthy server from one that answers otherwise', async () => {
      mockAxios.onGet('/health').reply(200, { status: 'ok' });
      assert.deepStrictEqual(await client.checkHealth(), { status: 'ok', healthy: true });

      mockAxios.onGet('/health').reply(200, { status: 'starting' });
      assert.deepStrictEqual(await client.checkHealth(), { status: 'starting', healthy: false });

      mockAxios.onGet('/health').reply(200, {});
      assert.deepStrictEqual(await client.checkHealth(), { status: undefined, healthy: false });
    });

    test('checkHealth is rejected for a server that cannot be reached', async () => {
      mockAxios.onGet('/health').reply(500, { error: true, message: 'down' });

      await assert.rejects(() => client.checkHealth(), /API Error 500 at \/health: down/);
    });

    test('disconnects and tells its listeners', () => {
      const events = [];
      client.on('disconnected', () => events.push('disconnected'));

      client.disconnect();

      assert.strictEqual(client.isConnected(), false);
      assert.deepStrictEqual(events, ['disconnected']);
    });
  });

  suite('Tasks', () => {
    test('lists the tasks of the server in the shape of the extension', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(200, { success: true, data: [API_TASK] });

      const result = await client.getTasks({ durum: 'beklemede', limit: 10 });

      assert.strictEqual(result.success, true);
      assert.deepStrictEqual(result.data, [TASK]);
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'get')[0], [
        '/tasks?durum=beklemede&limit=10',
        undefined,
      ]);
    });

    test('lists all projects when asked to', async () => {
      mockAxios.onGet(/^\/tasks\?/).reply(200, { success: true, data: [] });

      await client.getTasks({ tum_projeler: true });

      assert.strictEqual(TestHelper.sent(mockAxios, 'get')[0][0], '/tasks?tum_projeler=true');
    });

    test('loads one task', async () => {
      mockAxios.onGet('/tasks/t1').reply(200, { success: true, data: API_TASK });

      const result = await client.getTask('t1');

      assert.deepStrictEqual(result.data, TASK);
    });

    test('creates a task from a template', async () => {
      mockAxios.onPost('/tasks/from-template').reply(200, { success: true, data: API_TASK });

      const result = await client.createTaskFromTemplate({
        template_id: 'tpl-bug',
        degerler: { hata: 'Login fails' },
      });

      assert.deepStrictEqual(result.data?.id, 't1');
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post')[0], [
        '/tasks/from-template',
        { template_id: 'tpl-bug', degerler: { hata: 'Login fails' } },
      ]);
    });

    test('updates a task', async () => {
      mockAxios.onPut('/tasks/t1').reply(200, { success: true, data: API_TASK });

      await client.updateTask('t1', { durum: 'tamamlandi' });

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0], [
        '/tasks/t1',
        { durum: 'tamamlandi' },
      ]);
    });

    test('deletes a task', async () => {
      mockAxios.onDelete('/tasks/t1').reply(200, { success: true });

      await client.deleteTask('t1');

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'delete')[0], ['/tasks/t1', undefined]);
    });

    test('creates a subtask with the field names of the server', async () => {
      mockAxios.onPost('/tasks/t1/subtasks').reply(200, { success: true, data: CHILD });

      await client.createSubtask('t1', {
        baslik: 'Child',
        aciklama: 'Draft',
        oncelik: 'yuksek',
        son_tarih: '2026-07-01',
        etiketler: 'a,b',
      });

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post')[0], [
        '/tasks/t1/subtasks',
        {
          title: 'Child',
          description: 'Draft',
          priority: 'yuksek',
          due_date: '2026-07-01',
          etiketler: 'a,b',
        },
      ]);
    });

    test('changes the parent of a task, to the root included', async () => {
      mockAxios.onPut('/tasks/t1/parent').reply(200, { success: true, data: API_TASK });

      await client.changeParent('t1', 'p9');
      await client.changeParent('t1', '');

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put'), [
        ['/tasks/t1/parent', { new_parent_id: 'p9' }],
        ['/tasks/t1/parent', { new_parent_id: '' }],
      ]);
    });

    test('loads the hierarchy of a task', async () => {
      mockAxios.onGet('/tasks/t1/hierarchy').reply(200, {
        success: true,
        data: {
          gorev: API_TASK,
          parent_tasks: [TestHelper.apiTask('p0', { title: 'Parent' })],
          total_subtasks: 3,
          completed_subtasks: 1,
          progress_percentage: 33,
        },
      });

      const result = await client.getHierarchy('t1');

      assert.deepStrictEqual(result.data.gorev, TASK);
      assert.strictEqual(result.data.parent_tasks[0].baslik, 'Parent');
      assert.deepStrictEqual(
        [
          result.data.total_subtasks,
          result.data.completed_subtasks,
          result.data.progress_percentage,
        ],
        [3, 1, 33]
      );
    });

    test('adds and removes a dependency', async () => {
      mockAxios.onPost('/tasks/t1/dependencies').reply(200, { success: true });
      mockAxios.onDelete('/tasks/t1/dependencies/s1').reply(200, { success: true });

      await client.addDependency('t1', { kaynak_id: 's1', baglanti_tipi: 'bagimli' });
      await client.removeDependency('t1', 's1');

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post')[0], [
        '/tasks/t1/dependencies',
        { kaynak_id: 's1', baglanti_tipi: 'bagimli' },
      ]);
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'delete')[0], [
        '/tasks/t1/dependencies/s1',
        undefined,
      ]);
    });

    test('lists the dependencies of a task as the server sends them', async () => {
      const dependencies = [{ source_id: 's1', target_id: 't1', connection_type: 'bagimli' }];
      mockAxios.onGet('/tasks/t1/dependencies').reply(200, { success: true, data: dependencies });

      const result = await client.getDependencies('t1');

      assert.deepStrictEqual(result.data, dependencies);
    });
  });

  suite('Projects', () => {
    const API_PROJECT = { id: 'p1', name: 'Web', definition: 'Site', task_count: 3 };

    test('lists, creates and activates projects, and manages the active one', async () => {
      mockAxios.onGet('/projects').reply(200, { success: true, data: [API_PROJECT] });
      mockAxios.onPost('/projects').reply(200, { success: true, data: API_PROJECT });
      mockAxios.onPut('/projects/p1/activate').reply(200, { success: true, data: API_PROJECT });
      mockAxios.onGet('/active-project').reply(200, { success: true, data: API_PROJECT });
      mockAxios.onDelete('/active-project').reply(200, { success: true });

      const listed = await client.getProjects();
      const created = await client.createProject({ isim: 'Web', tanim: 'Site' });
      await client.activateProject('p1');
      const active = await client.getActiveProject();
      await client.removeActiveProject();

      assert.deepStrictEqual(listed.data, [API_PROJECT]);
      assert.strictEqual(created.data.id, 'p1');
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post')[0], [
        '/projects',
        { isim: 'Web', tanim: 'Site' },
      ]);
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'put')[0], [
        '/projects/p1/activate',
        undefined,
      ]);
      assert.strictEqual(active.data.name, 'Web');
      assert.deepStrictEqual(TestHelper.sentUrls(mockAxios, 'get'), [
        '/projects',
        '/active-project',
      ]);
      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'delete')[0], [
        '/active-project',
        undefined,
      ]);
    });
  });

  suite('Templates', () => {
    test('lists the templates as the server sends them, without fields becoming null', async () => {
      mockAxios.onGet('/templates').reply(200, {
        success: true,
        data: [
          { id: 'tpl-bug', name: 'Bug fix', fields: null, active: true },
          { id: 'tpl-doc', name: 'Doc', fields: [], active: true },
        ],
      });

      const result = await client.getTemplates();

      assert.deepStrictEqual(
        result.data.map((template) => [template.id, template.fields]),
        [
          ['tpl-bug', []],
          ['tpl-doc', []],
        ]
      );
      assert.strictEqual(TestHelper.sent(mockAxios, 'get')[0][0], '/templates');
    });

    test('filters the templates by category', async () => {
      mockAxios.onGet(/^\/templates\?/).reply(200, { success: true, data: [] });

      await client.getTemplates('development & ops');

      assert.strictEqual(
        TestHelper.sent(mockAxios, 'get')[0][0],
        '/templates?kategori=development%20%26%20ops'
      );
    });
  });

  suite('Summary', () => {
    test('loads the summary of the server', async () => {
      mockAxios.onGet('/summary').reply(200, {
        success: true,
        data: { total_tasks: 12, total_projects: 3, completion_rate: 41.5 },
      });

      const result = await client.getSummary();

      assert.deepStrictEqual(result.data, {
        total_tasks: 12,
        total_projects: 3,
        completion_rate: 41.5,
      });
    });
  });

  suite('callTool', () => {
    const ANSWER = { content: [{ type: 'text', text: '✓ Done' }] };
    const REFUSAL = { content: [{ type: 'text', text: 'provider is required' }], isError: true };

    test('posts the parameters to the bridge of the server, under the name of the tool', async () => {
      mockAxios.onPost('/mcp/gorev_ai').reply(200, ANSWER);

      const result = await client.callTool('gorev_ai', { action: 'chat', message: 'hi' });

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post'), [
        ['/mcp/gorev_ai', { action: 'chat', message: 'hi' }],
      ]);
      assert.deepStrictEqual(result, ANSWER);
    });

    test('sends an empty object of parameters to a tool that takes none', async () => {
      mockAxios.onPost('/mcp/ozet_goster').reply(200, ANSWER);

      await client.callTool('ozet_goster');

      assert.deepStrictEqual(TestHelper.sent(mockAxios, 'post'), [['/mcp/ozet_goster', {}]]);
    });

    test('answers a tool that refused as its result, not as a failed call', async () => {
      mockAxios.onPost('/mcp/gorev_ai').reply(200, REFUSAL);

      const result = await client.callTool('gorev_ai', { action: 'configure' });

      assert.strictEqual(result.isError, true);
      assert.strictEqual(result.content[0].text, 'provider is required');
    });

    test('rejects with the error of the server when the call fails', async () => {
      mockAxios.onPost('/mcp/no_such_tool').reply(404, { error: 'Unknown tool: no_such_tool' });

      await assert.rejects(
        () => client.callTool('no_such_tool'),
        (error) => {
          assert.strictEqual(error.statusCode, 404);
          assert.strictEqual(error.apiError, 'Unknown tool: no_such_tool');
          return true;
        }
      );
    });

    test('logs a call by the tool and the names of its parameters, never their values', async () => {
      // The logger makes its channel when it is loaded: load it, and the
      // client with it, over a channel the test can read; the modules every
      // other test shares go back into the cache afterwards
      const loggerPath = require.resolve('../../dist/utils/logger');
      const clientPath = require.resolve('../../dist/api/client');
      const shared = {
        [loggerPath]: require.cache[loggerPath],
        [clientPath]: require.cache[clientPath],
      };
      delete require.cache[loggerPath];
      const channels = helper.fakeOutputChannels();
      delete require.cache[clientPath];
      try {
        const { Logger } = require(loggerPath);
        const { ApiClient: LoggedClient } = require(clientPath);
        Logger.setLogLevel(0);
        const logged = new LoggedClient('http://localhost:5082');
        helper.mockApi(logged).onPost('/mcp/gorev_ai').reply(200, ANSWER);

        await logged.callTool('gorev_ai', {
          action: 'configure',
          provider: 'openrouter',
          api_key: 'sk-or-1',
        });

        const lines = channels[0].appendLine.args.map(([line]) => line).join('\n');
        assert(
          lines.includes(
            '[INFO] [ApiClient] Calling tool: gorev_ai [\n  "action",\n  "provider",\n  "api_key"\n]'
          ),
          lines
        );
        assert(lines.includes('[DEBUG] [ApiClient] Request: POST /mcp/gorev_ai'));
        assert(lines.includes('"api_key": "***"'), 'the key is masked, not the rest of the body');
        assert(!lines.includes('sk-or-1'), 'the key reached the log');
      } finally {
        delete require.cache[loggerPath];
        delete require.cache[clientPath];
        Object.assign(require.cache, shared);
      }
    });

    test('carries the headers of the workspace the bridge needs', async () => {
      mockAxios.onPost('/mcp/gorev_ai').reply(200, ANSWER);
      client.setWorkspaceHeaders({
        workspaceId: 'ws-1',
        workspacePath: '/work/project',
        workspaceName: 'project',
      });

      await client.callTool('gorev_ai', { action: 'configure' });

      const { headers } = mockAxios.history.post[0];
      assert.strictEqual(headers['X-Workspace-Id'], 'ws-1');
      assert.strictEqual(headers['X-Workspace-Path'], '/work/project');
      assert.strictEqual(headers['X-Workspace-Name'], 'project');
    });
  });

  suite('Export/Import contract', () => {
    test('exportData returns what the server wrote and what the file holds', async () => {
      mockAxios.onPost('/export').reply(200, {
        success: true,
        message: 'Export completed successfully',
        data: {
          path: '/tmp/gorev-export.csv',
          format: 'csv',
          tasks: 12,
          projects: 3,
          tags: 4,
          templates: 0,
        },
      });

      const result = await client.exportData({
        output_path: '/tmp/gorev-export.csv',
        format: 'csv',
        include_templates: false,
      });

      assert.strictEqual(result.success, true);
      assert.deepStrictEqual(result.data, {
        path: '/tmp/gorev-export.csv',
        format: 'csv',
        tasks: 12,
        projects: 3,
        tags: 4,
        templates: 0,
      });
      assert.deepStrictEqual(JSON.parse(mockAxios.history.post[0].data), {
        output_path: '/tmp/gorev-export.csv',
        format: 'csv',
        include_templates: false,
      });
    });

    test('importData returns the ImportResult of a dry run', async () => {
      mockAxios.onPost('/import').reply(200, {
        success: true,
        message: 'Dry run completed: nothing was imported',
        data: {
          success: true,
          total_tasks: 5,
          total_projects: 2,
          imported_tasks: 0,
          imported_projects: 0,
          imported_tags: 0,
          imported_templates: 0,
          conflicts: [
            {
              type: 'task',
              resolution: 'skip',
              existing: { id: 'task-1' },
              incoming: { id: 'task-1', title: 'Write report' },
            },
          ],
        },
      });

      const result = await client.importData({
        file_path: '/tmp/backup.json',
        dry_run: true,
        conflict_resolution: 'skip',
      });

      assert.strictEqual(result.data.total_tasks, 5);
      assert.strictEqual(result.data.imported_tasks, 0);
      assert.strictEqual(result.data.conflicts.length, 1);
      const request = JSON.parse(mockAxios.history.post[0].data);
      assert.strictEqual(request.file_path, '/tmp/backup.json');
      assert.strictEqual(request.dry_run, true);
    });

    test('a 400 answer is rejected as an ApiError with the message of the server', async () => {
      mockAxios.onPost('/export').reply(400, {
        error: true,
        message: 'Invalid output path: /tmp',
      });

      await assert.rejects(
        () => client.exportData({ output_path: '/tmp' }),
        (error) => {
          assert.strictEqual(error.name, 'ApiError');
          assert.strictEqual(error.statusCode, 400);
          assert.strictEqual(error.endpoint, '/export');
          assert.strictEqual(error.apiError, 'Invalid output path: /tmp');
          assert.strictEqual(error.message, 'API Error 400 at /export: Invalid output path: /tmp');
          assert.strictEqual(error.isBadRequest(), true);
          return true;
        }
      );
    });

    test('a 500 answer is rejected as an ApiError with the message of the server', async () => {
      mockAxios.onPost('/import').reply(500, {
        error: true,
        message: 'Import failed: database is locked',
        data: { success: false, total_tasks: 0, total_projects: 0 },
      });

      await assert.rejects(
        () => client.importData({ file_path: '/tmp/backup.json' }),
        (error) => {
          assert.strictEqual(error.apiError, 'Import failed: database is locked');
          assert.strictEqual(error.isServerError(), true);
          return true;
        }
      );
    });

    test('an answer without a message falls back to the error string and the status', async () => {
      mockAxios.onPost('/export').reply(404, { error: 'Export not found' });

      await assert.rejects(
        () => client.exportData({ output_path: '/tmp/x.json' }),
        (error) => {
          assert.strictEqual(error.apiError, 'Export not found');
          assert.strictEqual(error.isNotFound(), true);
          return true;
        }
      );
    });

    test('a network error is rejected as it is', async () => {
      mockAxios.onPost('/export').networkError();

      await assert.rejects(
        () => client.exportData({ output_path: '/tmp/x.json' }),
        (error) => {
          assert.strictEqual(error.isAxiosError, true);
          assert.strictEqual(error.message, 'Network Error');
          return true;
        }
      );
    });

    test('a timeout is rejected as it is', async () => {
      mockAxios.onPost('/import').timeout();

      await assert.rejects(
        () => client.importData({ file_path: '/tmp/backup.json' }),
        (error) => {
          assert.strictEqual(error.code, 'ECONNABORTED');
          return true;
        }
      );
    });
  });
});
