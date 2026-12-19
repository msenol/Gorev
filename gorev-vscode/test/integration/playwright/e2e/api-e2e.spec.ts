/**
 * API End-to-End Tests
 *
 * Comprehensive E2E tests for the Gorev REST API.
 * Uses the real Go server for integration testing.
 *
 * Run with: npm run test:e2e:api   (needs `gorev serve` on http://localhost:5082)
 *
 * Request bodies and queries use the English field names that the responses use.
 * The API also accepts the Turkish names that older clients send.
 */

import { test, expect, type APIRequestContext } from '@playwright/test';

// Test configuration
const API_URL = process.env.API_URL || 'http://localhost:5082';

// The tests share the active project of the server, so they run in order
test.describe.configure({ mode: 'default' });

// uniqueName makes the names of created items recognizable across runs
function uniqueName(prefix: string): string {
  return `${prefix} ${Date.now()}_${Math.random().toString(36).slice(2, 7)}`;
}

// createProject stores a project and returns it
async function createProject(request: APIRequestContext, name = uniqueName('E2E Project')) {
  const response = await request.post(`${API_URL}/api/v1/projects`, {
    data: { name, definition: 'Project created during E2E testing' },
  });
  expect(response.status()).toBe(201);
  return (await response.json()).data;
}

// createTaskFromTemplate stores a task from the first template, with its required
// fields filled in, and returns the task
async function createTaskFromTemplate(
  request: APIRequestContext,
  fields: Record<string, string> = {}
): Promise<{
  id: string;
  title: string;
  status: string;
  priority: string;
  proje_id?: string;
  due_date?: string;
  tags?: Array<{ id: string; name: string }>;
}> {
  const templates = (await (await request.get(`${API_URL}/api/v1/templates`)).json()).data;
  expect(templates.length).toBeGreaterThan(0);
  const template = templates[0];

  const values: Record<string, string> = {};
  for (const field of template.fields) {
    if (field.required) {
      // A select field takes one of its options, as the REST API requires
      values[field.name] = field.options?.[0] ?? uniqueName(field.name);
    }
  }

  const response = await request.post(`${API_URL}/api/v1/tasks/from-template`, {
    data: { template_id: template.id, values, ...fields },
  });
  expect(response.status(), await response.text()).toBe(201);
  return (await response.json()).data;
}

// updateTask changes a task and returns the task as the API reports it afterwards.
// The values are the fields of the request: strings, and lists for the tags.
async function updateTask(
  request: APIRequestContext,
  taskId: string,
  updates: Record<string, unknown>
) {
  const response = await request.put(`${API_URL}/api/v1/tasks/${taskId}`, { data: updates });
  expect(response.ok()).toBeTruthy();
  return (await response.json()).data;
}

// readTask returns the task as the API reports it
async function readTask(request: APIRequestContext, taskId: string) {
  const response = await request.get(`${API_URL}/api/v1/tasks/${taskId}`);
  expect(response.ok()).toBeTruthy();
  return (await response.json()).data;
}

// listTasks returns the tasks that the task list endpoint returns for a query
async function listTasks(
  request: APIRequestContext,
  query = ''
): Promise<Array<Record<string, string>>> {
  const response = await request.get(`${API_URL}/api/v1/tasks${query}`);
  expect(response.ok()).toBeTruthy();
  const data = await response.json();
  expect(data.success).toBe(true);
  expect(Array.isArray(data.data)).toBe(true);
  return data.data;
}

test.describe('API E2E - Health and Status', () => {
  test('should return healthy status', async ({ request }) => {
    const response = await request.get(`${API_URL}/api/v1/health`);
    expect(response.ok()).toBeTruthy();

    const data = await response.json();
    expect(data.status).toBe('ok');
  });

  test('should return summary statistics', async ({ request }) => {
    const response = await request.get(`${API_URL}/api/v1/summary`);
    expect(response.ok()).toBeTruthy();

    const data = await response.json();
    expect(data.success).toBe(true);
    expect(data.data).toHaveProperty('total_tasks');
    expect(data.data).toHaveProperty('total_projects');
    expect(data.data.status_counts).toEqual(
      expect.objectContaining({
        pending: expect.any(Number),
        in_progress: expect.any(Number),
        completed: expect.any(Number),
      })
    );
  });
});

test.describe('API E2E - Projects', () => {
  test('should list all projects', async ({ request }) => {
    const response = await request.get(`${API_URL}/api/v1/projects`);
    expect(response.ok()).toBeTruthy();

    const data = await response.json();
    expect(data.success).toBe(true);
    expect(Array.isArray(data.data)).toBe(true);
  });

  test('should create a new project', async ({ request }) => {
    const projectData = {
      name: uniqueName('E2E Test Project'),
      definition: 'Project created during E2E testing',
    };

    const response = await request.post(`${API_URL}/api/v1/projects`, {
      data: projectData,
    });

    expect(response.status()).toBe(201);

    const data = await response.json();
    expect(data.success).toBe(true);
    expect(data.data).toHaveProperty('id');
    expect(data.data.name).toBe(projectData.name);
    expect(data.data.definition).toBe(projectData.definition);
  });

  test('should get project by ID', async ({ request }) => {
    const created = await createProject(request, uniqueName('Test Project'));

    const response = await request.get(`${API_URL}/api/v1/projects/${created.id}`);
    expect(response.ok()).toBeTruthy();

    const data = await response.json();
    expect(data.success).toBe(true);
    expect(data.data.id).toBe(created.id);
  });

  test('should set active project', async ({ request }) => {
    const project = await createProject(request, uniqueName('Active Project'));

    const response = await request.put(`${API_URL}/api/v1/projects/${project.id}/activate`);
    expect(response.ok()).toBeTruthy();
  });

  test('should get tasks for a project', async ({ request }) => {
    // A template creates its task in the active project
    const project = await createProject(request, uniqueName('Project With Tasks'));
    const activation = await request.put(`${API_URL}/api/v1/projects/${project.id}/activate`);
    expect(activation.ok()).toBeTruthy();
    const task = await createTaskFromTemplate(request);

    const response = await request.get(`${API_URL}/api/v1/projects/${project.id}/tasks`);
    expect(response.ok()).toBeTruthy();

    const data = await response.json();
    expect(data.success).toBe(true);
    expect(Array.isArray(data.data)).toBe(true);
    expect(data.data.map((item: { id: string }) => item.id)).toContain(task.id);
    for (const item of data.data) {
      expect(item.proje_id).toBe(project.id);
    }
  });
});

test.describe('API E2E - Tasks', () => {
  let task: Awaited<ReturnType<typeof createTaskFromTemplate>>;

  test.beforeAll(async ({ request }) => {
    task = await createTaskFromTemplate(request);
    expect(task.status).toBe('beklemede');
  });

  test('should list all tasks', async ({ request }) => {
    const tasks = await listTasks(request);
    expect(tasks.map((item) => item.id)).toContain(task.id);
  });

  test('should list tasks with pagination', async ({ request }) => {
    const response = await request.get(`${API_URL}/api/v1/tasks?limit=5&offset=0`);
    expect(response.ok()).toBeTruthy();

    const data = await response.json();
    expect(data.success).toBe(true);
    expect(data.data.length).toBeLessThanOrEqual(5);
    expect(data.total).toBeGreaterThanOrEqual(data.data.length);
  });

  test('should filter tasks by status', async ({ request }) => {
    const pending = await listTasks(request, '?status=beklemede');
    expect(pending.map((item) => item.id)).toContain(task.id);
    for (const item of pending) {
      expect(item.status).toBe('beklemede');
    }

    const inProgress = await listTasks(request, '?status=devam_ediyor');
    expect(inProgress.map((item) => item.id)).not.toContain(task.id);
  });

  test('should filter tasks by priority', async ({ request }) => {
    await updateTask(request, task.id, { priority: 'yuksek' });

    const high = await listTasks(request, '?priority=yuksek');
    expect(high.map((item) => item.id)).toContain(task.id);
    for (const item of high) {
      expect(item.priority).toBe('yuksek');
    }

    const low = await listTasks(request, '?priority=dusuk');
    expect(low.map((item) => item.id)).not.toContain(task.id);
  });

  test('should create task from template', async ({ request }) => {
    const created = await createTaskFromTemplate(request);

    expect(created).toHaveProperty('id');
    expect((await readTask(request, created.id)).id).toBe(created.id);
  });

  test('should get task by ID', async ({ request }) => {
    const response = await request.get(`${API_URL}/api/v1/tasks/${task.id}`);
    expect(response.ok()).toBeTruthy();

    const data = await response.json();
    expect(data.success).toBe(true);
    expect(data.data.id).toBe(task.id);
  });

  test('should update task status', async ({ request }) => {
    const newStatus = task.status === 'beklemede' ? 'devam_ediyor' : 'beklemede';

    const updated = await updateTask(request, task.id, { status: newStatus });
    expect(updated.status).toBe(newStatus);
    expect((await readTask(request, task.id)).status).toBe(newStatus);
  });

  test('should update task priority', async ({ request }) => {
    const current = await readTask(request, task.id);
    const newPriority = current.priority === 'yuksek' ? 'orta' : 'yuksek';

    const updated = await updateTask(request, task.id, { priority: newPriority });
    expect(updated.priority).toBe(newPriority);
    expect((await readTask(request, task.id)).priority).toBe(newPriority);
  });

  test('should update task due date and tags', async ({ request }) => {
    const updated = await updateTask(request, task.id, {
      due_date: '2026-12-31',
      tags: ['e2e', 'api'],
    });
    expect(updated.due_date).toContain('2026-12-31');
    expect(updated.tags?.map((tag: { name: string }) => tag.name).sort()).toEqual(['api', 'e2e']);

    const read = await readTask(request, task.id);
    expect(read.due_date).toContain('2026-12-31');
    expect(read.tags?.map((tag: { name: string }) => tag.name).sort()).toEqual(['api', 'e2e']);
  });

  test('should clear the due date and the tags of a task', async ({ request }) => {
    await updateTask(request, task.id, { due_date: '2026-12-31', tags: ['e2e'] });

    await updateTask(request, task.id, { due_date: '', tags: [] });
    const read = await readTask(request, task.id);
    expect(read.due_date).toBeUndefined();
    expect(read.tags ?? []).toEqual([]);
  });

  test('should reject a due date in another form and leave the task alone', async ({ request }) => {
    const before = await readTask(request, task.id);

    const response = await request.put(`${API_URL}/api/v1/tasks/${task.id}`, {
      data: { due_date: '31.12.2026' },
    });
    expect(response.status()).toBe(400);

    expect((await readTask(request, task.id)).due_date).toBe(before.due_date);
  });

  test('should return 404 for non-existent task', async ({ request }) => {
    const response = await request.get(`${API_URL}/api/v1/tasks/non-existent-id-12345`);
    expect(response.status()).toBe(404);
  });
});

// Test requests against resources that do not exist: every endpoint answers 404
const MISSING = 'non-existent-id-12345';
type Method = 'get' | 'post' | 'put' | 'delete';
test.describe('API E2E - Missing Resources', () => {
  const requests: Array<[Method, string, object | undefined]> = [
    ['get', `/api/v1/tasks/${MISSING}`, undefined],
    ['put', `/api/v1/tasks/${MISSING}`, { status: 'beklemede' }],
    ['delete', `/api/v1/tasks/${MISSING}`, undefined],
    ['get', `/api/v1/tasks/${MISSING}/hierarchy`, undefined],
    ['post', `/api/v1/tasks/${MISSING}/subtasks`, { title: 'Child' }],
    ['put', `/api/v1/tasks/${MISSING}/parent`, { new_parent_id: '' }],
  ];

  for (const [method, path, data] of requests) {
    test(`should answer 404 for ${method.toUpperCase()} ${path}`, async ({ request }) => {
      const response = data
        ? await request[method](`${API_URL}${path}`, { data })
        : await request[method](`${API_URL}${path}`);
      expect(response.status()).toBe(404);
    });
  }

  test('should answer 404 for activating a project that does not exist', async ({ request }) => {
    const response = await request.put(`${API_URL}/api/v1/projects/${MISSING}/activate`);
    expect(response.status()).toBe(404);
  });

  test('should answer 404 for a template that does not exist', async ({ request }) => {
    const response = await request.post(`${API_URL}/api/v1/tasks/from-template`, {
      data: { template_id: 'no-such-template', values: {} },
    });
    expect(response.status()).toBe(404);
  });
});

test.describe('API E2E - Subtasks', () => {
  let parent: Awaited<ReturnType<typeof createTaskFromTemplate>>;

  test.beforeAll(async ({ request }) => {
    parent = await createTaskFromTemplate(request);
  });

  test('should get subtasks for a task', async ({ request }) => {
    const response = await request.get(`${API_URL}/api/v1/tasks/${parent.id}/subtasks`);
    expect(response.ok()).toBeTruthy();

    const data = await response.json();
    expect(data.success).toBe(true);
    expect(Array.isArray(data.data)).toBe(true);
  });

  test('should create a subtask', async ({ request }) => {
    const subtaskData = {
      title: uniqueName('E2E Subtask'),
      description: 'Subtask created during E2E testing',
      status: 'beklemede',
      priority: 'orta',
    };

    const response = await request.post(`${API_URL}/api/v1/tasks/${parent.id}/subtasks`, {
      data: subtaskData,
    });
    expect(response.status()).toBe(201);

    const data = await response.json();
    expect(data.success).toBe(true);
    expect(data.data).toHaveProperty('id');
    expect(data.data.parent_id).toBe(parent.id);
    expect(data.data.title).toBe(subtaskData.title);

    const subtasks = (
      await (await request.get(`${API_URL}/api/v1/tasks/${parent.id}/subtasks`)).json()
    ).data;
    expect(subtasks.map((item: { id: string }) => item.id)).toContain(data.data.id);
  });
});

test.describe('API E2E - Templates', () => {
  test('should list all templates', async ({ request }) => {
    const response = await request.get(`${API_URL}/api/v1/templates`);
    expect(response.ok()).toBeTruthy();

    const data = await response.json();
    expect(data.success).toBe(true);
    expect(Array.isArray(data.data)).toBe(true);
    expect(data.data.length).toBeGreaterThan(0);
  });

  test('should have expected template structure', async ({ request }) => {
    const response = await request.get(`${API_URL}/api/v1/templates`);
    const data = await response.json();

    const template = data.data[0];
    expect(template).toHaveProperty('id');
    expect(template).toHaveProperty('name');
    expect(template).toHaveProperty('fields');
  });
});

test.describe('API E2E - Dependencies', () => {
  test('should get task dependencies', async ({ request }) => {
    const task = await createTaskFromTemplate(request);

    const response = await request.get(`${API_URL}/api/v1/tasks/${task.id}/dependencies`);

    // May return 200 or 404 depending on implementation
    expect([200, 404]).toContain(response.status());
  });
});

test.describe('API E2E - CORS', () => {
  test('should include CORS headers', async ({ request }) => {
    // CORS headers are only sent to a request that names an origin the server allows
    const response = await request.get(`${API_URL}/api/v1/health`, {
      headers: { Origin: 'http://localhost:5001' },
    });

    const headers = response.headers();
    expect(headers['access-control-allow-origin']).toBeDefined();
  });
});

test.describe('API E2E - Concurrent Requests', () => {
  test('should handle concurrent task list requests', async ({ request }) => {
    const promises = Array(5)
      .fill(null)
      .map(() => request.get(`${API_URL}/api/v1/tasks`));

    const responses = await Promise.all(promises);

    for (const response of responses) {
      expect(response.ok()).toBeTruthy();
    }
  });

  test('should handle concurrent different endpoint requests', async ({ request }) => {
    const promises = [
      request.get(`${API_URL}/api/v1/health`),
      request.get(`${API_URL}/api/v1/tasks`),
      request.get(`${API_URL}/api/v1/projects`),
      request.get(`${API_URL}/api/v1/templates`),
      request.get(`${API_URL}/api/v1/summary`),
    ];

    const responses = await Promise.all(promises);

    for (const response of responses) {
      expect(response.ok()).toBeTruthy();
    }
  });
});

test.describe('API E2E - Data Consistency', () => {
  test('should maintain data consistency after create and read', async ({ request }) => {
    // Create a project
    const projectData = {
      name: uniqueName('Consistency Test'),
      definition: 'Testing data consistency',
    };
    const created = (
      await (await request.post(`${API_URL}/api/v1/projects`, { data: projectData })).json()
    ).data;

    // Read it back
    const read = (await (await request.get(`${API_URL}/api/v1/projects/${created.id}`)).json())
      .data;

    expect(read.id).toBe(created.id);
    expect(read.name).toBe(projectData.name);
    expect(read.definition).toBe(projectData.definition);
  });

  test('should maintain data consistency after update and read', async ({ request }) => {
    const task = await createTaskFromTemplate(request);
    const newTitle = uniqueName('Updated Title');

    // Update it
    await updateTask(request, task.id, { title: newTitle });

    // Read it back
    expect((await readTask(request, task.id)).title).toBe(newTitle);
  });
});
