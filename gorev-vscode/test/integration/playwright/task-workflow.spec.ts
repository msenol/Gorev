/**
 * Task Management UI Workflows
 *
 * End-to-end tests of the Web UI against the real server: each workflow drives the
 * page and checks the result both on the page and through the REST API.
 *
 * Run with: npm run test:workflow   (needs `gorev serve` on http://localhost:5082)
 */

import { test, expect, type APIRequestContext, type Page } from '@playwright/test';
import { API_URL, LANGUAGE, TestWorkspace, type ApiTask } from './fixtures';

// The Web UI is served by the same server as the API
const BASE_URL = process.env.WEB_UI_URL || API_URL;

// The workflows share the tasks that the page shows, so they run in the order written
test.describe.configure({ mode: 'default' });
// The page asks for the same language as the requests of the suite
test.use({ locale: LANGUAGE });

let workspace: TestWorkspace;
let platformId: string;
let mobileId: string;
let setupTaskId: string;
let uiTaskId: string;
let docsTaskId: string;
let stagingTaskId: string;

// card is the task card of the given task
function card(page: Page, taskId: string) {
  return page.locator(`[data-task-id="${taskId}"]`);
}

// readTask returns the task as the REST API reports it
async function readTask(request: APIRequestContext, taskId: string): Promise<ApiTask> {
  const response = await workspace.api(request, 'GET', `/tasks/${taskId}`);
  expect(response.ok()).toBeTruthy();
  return (await response.json()).data;
}

// fillTemplateField enters a value for a field of the template form
async function fillTemplateField(page: Page, field: { name: string; type: string }, value: string) {
  const input = page.getByTestId(`field-${field.name}`);
  if (field.type === 'select') {
    // The first option is the empty placeholder
    await input.selectOption({ index: 1 });
  } else {
    await input.fill(value);
  }
}

test.beforeAll(async ({ request }) => {
  // The suite works in a workspace of its own
  workspace = await TestWorkspace.register(request, `E2E Workflow ${Date.now()}`);

  platformId = await workspace.createProject(request, 'Platform');
  mobileId = await workspace.createProject(request, 'Mobile');
  await workspace.activateProject(request, platformId);

  setupTaskId = (
    await workspace.createTask(request, 'Setup Test Environment', 'beklemede', 'yuksek')
  ).id;
  uiTaskId = (await workspace.createTask(request, 'Implement UI Tests', 'devam_ediyor', 'orta')).id;
  docsTaskId = (await workspace.createTask(request, 'Write Documentation', 'tamamlandi', 'dusuk'))
    .id;
  stagingTaskId = (
    await workspace.createTask(request, 'Deploy to Staging', 'beklemede', 'orta', mobileId)
  ).id;
  await workspace.createSubtask(request, uiTaskId, 'Create Playwright Tests');
});

test.afterAll(async ({ request }) => {
  if (workspace) {
    await workspace.remove(request);
  }
});

test.beforeEach(async ({ page }) => {
  // The page opens the workspace of the suite, whatever other workspaces the server has
  await workspace.openIn(page);
  await page.goto(BASE_URL);
  await expect(page.getByTestId('task-list')).toBeVisible();
});

test.describe('Task Management UI Workflows', () => {
  test('should load tasks from API and display in tree view', async ({ page }) => {
    // Tasks are grouped by status
    await expect(page.getByTestId('status-section-beklemede')).toContainText(
      'Setup Test Environment'
    );
    await expect(page.getByTestId('status-section-devam_ediyor')).toContainText(
      'Implement UI Tests'
    );
    await expect(page.getByTestId('status-section-tamamlandi')).toContainText(
      'Write Documentation'
    );

    // The tasks of every project are listed
    await expect(page.getByTestId('task-list')).toContainText('Deploy to Staging');
  });

  test('should filter tasks by project', async ({ page }) => {
    await page.getByTestId('project-option').filter({ hasText: 'Mobile' }).click();

    await expect(card(page, stagingTaskId)).toBeVisible();
    await expect(card(page, setupTaskId)).toHaveCount(0);
    await expect(page.getByTestId('status-section-tamamlandi')).toHaveCount(0);

    await page.getByTestId('all-projects-button').click();
    await expect(card(page, setupTaskId)).toBeVisible();
  });

  test('should display subtasks hierarchy', async ({ page }) => {
    const parent = card(page, uiTaskId);
    await expect(parent.getByTestId('subtask-count')).toHaveText('1 alt görev');

    // Subtasks are shown once the task is expanded
    await parent.getByTestId('expand-button').click();
    await expect(parent.getByTestId('subtasks-list')).toBeVisible();
    await expect(parent.getByTestId('subtask-item')).toContainText('Create Playwright Tests');
  });

  test('should search tasks by title', async ({ page }) => {
    await page.getByTestId('search-input').fill('Staging');
    await expect(card(page, stagingTaskId)).toBeVisible();
    await expect(card(page, setupTaskId)).toHaveCount(0);

    await page.getByTestId('search-input').fill('');
    await expect(card(page, setupTaskId)).toBeVisible();
  });

  test('should handle task priority display', async ({ page }) => {
    const high = card(page, setupTaskId).getByTestId('priority-badge');
    await expect(high).toHaveText('Yüksek');
    await expect(high).toHaveClass(/bg-red-100/);

    const low = card(page, docsTaskId).getByTestId('priority-badge');
    await expect(low).toHaveText('Düşük');
    await expect(low).toHaveClass(/bg-gray-100/);
  });

  test('should display task statistics in sidebar', async ({ page }) => {
    // Four tasks and their subtask in total, four of them in the Platform project
    await expect(page.getByTestId('all-projects-button')).toContainText('5 görev');
    await expect(page.getByTestId('project-option').filter({ hasText: 'Platform' })).toContainText(
      '4 görev'
    );
  });

  test('should create new task from template', async ({ page, request }) => {
    const marker = `Workflow task ${Date.now()}`;
    const markerField =
      workspace.template.fields.find((field) => field.required) ?? workspace.template.fields[0];

    // The task is created for the project that is selected in the sidebar
    await page.getByTestId('project-option').filter({ hasText: 'Platform' }).click();
    await page.getByTestId('create-task-button').click();
    await expect(page.getByTestId('create-task-modal')).toBeVisible();

    // The page offers the templates in its own order, so the template is picked by name
    const templateName = page.getByRole('heading', { name: workspace.template.name, exact: true });
    await page.getByTestId('template-option').filter({ has: templateName }).click();
    await expect(templateName).toBeVisible();

    for (const field of workspace.template.fields) {
      if (field.required) {
        await fillTemplateField(
          page,
          field,
          field === markerField ? marker : `${field.name} value`
        );
      }
    }
    await page.getByTestId('submit-task-button').click();
    await expect(page.getByTestId('create-task-modal')).toHaveCount(0);

    // The task is stored for the selected project with the values that were entered
    const tasks = (
      await (
        await workspace.api(request, 'GET', `/tasks?search=${encodeURIComponent(marker)}`)
      ).json()
    ).data as ApiTask[];
    expect(tasks).toHaveLength(1);
    expect(tasks[0].proje_id).toBe(platformId);
    expect(tasks[0].status).toBe('beklemede');

    // And the page lists it
    await expect(card(page, tasks[0].id)).toBeVisible();
  });

  test('should load tasks created outside the page on reload', async ({ page, request }) => {
    const title = `External task ${Date.now()}`;
    const external = await workspace.createTask(request, title, 'beklemede', 'orta');

    await expect(card(page, external.id)).toHaveCount(0);
    await page.reload();
    await expect(card(page, external.id)).toBeVisible();
    await expect(card(page, external.id).getByTestId('task-title')).toHaveText(title);
  });

  test('should edit task via context menu', async ({ page, request }) => {
    const newTitle = `Updated Task Title ${Date.now()}`;

    await card(page, uiTaskId).getByTestId('task-menu-button').click();
    await page.getByTestId('menu-item-edit').click();
    await expect(page.getByTestId('edit-task-dialog')).toBeVisible();

    // The title can be typed freely: nothing is saved while the edit is under way
    const input = page.getByTestId('input-title');
    await input.fill('');
    await input.pressSequentially(newTitle);
    await expect(page.getByTestId('edit-task-dialog')).toBeVisible();
    expect((await readTask(request, uiTaskId)).title).toBe('Implement UI Tests');

    // It is saved once the edit is confirmed
    await page.getByTestId('save-button').click();
    await expect(page.getByTestId('edit-task-dialog')).toHaveCount(0);
    await expect(card(page, uiTaskId).getByTestId('task-title')).toHaveText(newTitle);
    expect((await readTask(request, uiTaskId)).title).toBe(newTitle);
  });

  test('should update task status', async ({ page, request }) => {
    await card(page, setupTaskId).getByTestId('status-select').selectOption('devam_ediyor');

    // The task moves to the section of its new status
    await expect(
      page.getByTestId('status-section-devam_ediyor').locator(`[data-task-id="${setupTaskId}"]`)
    ).toBeVisible();
    await expect(
      page.getByTestId('status-section-beklemede').locator(`[data-task-id="${setupTaskId}"]`)
    ).toHaveCount(0);

    expect((await readTask(request, setupTaskId)).status).toBe('devam_ediyor');
  });

  test('should delete task', async ({ page, request }) => {
    // The page asks to confirm the deletion
    page.once('dialog', (dialog) => dialog.accept());

    await card(page, docsTaskId).getByTestId('task-menu-button').click();
    await page.getByTestId('menu-item-delete').click();

    await expect(card(page, docsTaskId)).toHaveCount(0);
    expect((await workspace.api(request, 'GET', `/tasks/${docsTaskId}`)).status()).toBe(404);
  });
});
