const assert = require('assert');
const TestHelper = require('../utils/testHelper');

suite('ApiClient Test Suite', () => {
  let helper;
  let mockApiClient;
  let mockAxios;

  setup(() => {
    helper = new TestHelper();
    const result = helper.createMockAPIClient();
    mockApiClient = result.client;
    mockAxios = result.mockAxios;
    helper.setupMockAPIClient(mockAxios);
  });

  teardown(() => {
    helper.cleanup();
  });

  suite('Connection', () => {
    test('should create API client instance', () => {
      assert(mockApiClient);
      assert.strictEqual(mockApiClient.baseURL, 'http://localhost:5082');
    });

    test('should have axios instance', () => {
      assert(mockApiClient.axiosInstance);
    });

    test('should respond to health check', async () => {
      const response = await mockApiClient.axiosInstance.get('/health');
      assert.strictEqual(response.status, 200);
      assert.strictEqual(response.data.status, 'ok');
    });
  });

  suite('Task Operations', () => {
    test('should fetch tasks', async () => {
      const response = await mockApiClient.axiosInstance.get('/tasks');
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
      assert(Array.isArray(response.data.data));
    });

    test('should fetch single task', async () => {
      const response = await mockApiClient.axiosInstance.get('/tasks/test-id');
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
      assert(response.data.data);
    });

    test('should create task', async () => {
      const response = await mockApiClient.axiosInstance.post('/tasks', {
        baslik: 'Test Task',
      });
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
    });

    test('should update task', async () => {
      const response = await mockApiClient.axiosInstance.put('/tasks/test-id', {
        durum: 'tamamlandi',
      });
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
    });

    test('should delete task', async () => {
      const response = await mockApiClient.axiosInstance.delete('/tasks/test-id');
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
    });
  });

  suite('Project Operations', () => {
    test('should fetch projects', async () => {
      const response = await mockApiClient.axiosInstance.get('/projects');
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
    });

    test('should fetch active project', async () => {
      const response = await mockApiClient.axiosInstance.get('/projects/active');
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
    });

    test('should create project', async () => {
      const response = await mockApiClient.axiosInstance.post('/projects', {
        isim: 'Test Project',
      });
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
    });
  });

  suite('Template Operations', () => {
    test('should fetch templates', async () => {
      const response = await mockApiClient.axiosInstance.get('/templates');
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
    });

    test('should create task from template', async () => {
      const response = await mockApiClient.axiosInstance.post('/tasks/from-template', {
        template_id: 'test',
        degerler: {},
      });
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
    });
  });

  suite('Export/Import Operations', () => {
    test('should export data', async () => {
      const response = await mockApiClient.axiosInstance.post('/export', {
        format: 'json',
      });
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
    });

    test('should import data', async () => {
      const response = await mockApiClient.axiosInstance.post('/import', {
        data: {},
      });
      assert.strictEqual(response.status, 200);
      assert(response.data.success);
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

      const result = await mockApiClient.exportData({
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

      const result = await mockApiClient.importData({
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
        () => mockApiClient.exportData({ output_path: '/tmp' }),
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
        () => mockApiClient.importData({ file_path: '/tmp/backup.json' }),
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
        () => mockApiClient.exportData({ output_path: '/tmp/x.json' }),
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
        () => mockApiClient.exportData({ output_path: '/tmp/x.json' }),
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
        () => mockApiClient.importData({ file_path: '/tmp/backup.json' }),
        (error) => {
          assert.strictEqual(error.code, 'ECONNABORTED');
          return true;
        }
      );
    });
  });
});
