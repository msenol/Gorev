/**
 * Web UI End-to-End Tests
 *
 * Comprehensive E2E tests for the Gorev Web UI.
 * Uses the real Go server for integration testing.
 *
 * Run with: npm run test:e2e:ui   (needs `gorev serve` on http://localhost:5082)
 */

import { test, expect, type Page } from '@playwright/test';
import { TaskListPage } from '../page-objects';
import { API_URL, LANGUAGE, TestWorkspace } from '../fixtures';

// Test configuration
// The Web UI is served by the same server as the API
const BASE_URL = process.env.WEB_UI_URL || API_URL;

// The page asks for the same language as the requests of the suite
test.use({ locale: LANGUAGE });

let workspace: TestWorkspace;
// The tasks of the workspace that the filter tests refer to
let highPriorityTaskId: string;
let completedTaskId: string;
let searchableTaskId: string;

// card is the task card of the given task
function card(page: Page, taskId: string) {
  return page.locator(`[data-task-id="${taskId}"]`);
}

test.beforeAll(async ({ request }) => {
  // The suite works in a workspace of its own, holding tasks of every status and a subtask
  workspace = await TestWorkspace.register(request, `E2E Web UI ${Date.now()}`);
  const projectId = await workspace.createProject(request, 'Web UI Project');
  await workspace.activateProject(request, projectId);

  highPriorityTaskId = (
    await workspace.createTask(request, 'Pending task with a subtask', 'beklemede', 'yuksek')
  ).id;
  await workspace.createSubtask(request, highPriorityTaskId, 'Subtask of the pending task');
  await workspace.createTask(request, 'Task in progress', 'devam_ediyor', 'orta');
  completedTaskId = (await workspace.createTask(request, 'Completed task', 'tamamlandi', 'dusuk'))
    .id;
  searchableTaskId = (
    await workspace.createTask(request, 'Needle in the haystack', 'beklemede', 'orta')
  ).id;
});

test.afterAll(async ({ request }) => {
  if (workspace) {
    await workspace.remove(request);
  }
});

// Every test opens the workspace of the suite, whatever other workspaces the server has
test.beforeEach(async ({ page }) => {
  await workspace.openIn(page);
});

test.describe('Web UI - Task List', () => {
  let taskListPage: TaskListPage;

  test.beforeEach(async ({ page }) => {
    taskListPage = new TaskListPage(page, BASE_URL);
  });

  test('should load the task list page', async ({ page }) => {
    await taskListPage.navigate();
    await expect(page).toHaveTitle(/Gorev/i);
    await expect(taskListPage.taskList).toBeVisible();
  });

  test('should display tasks grouped by status', async ({ page }) => {
    await taskListPage.navigate();

    // Check for status sections
    const beklemedeSections = page.locator('[data-testid="status-section-beklemede"]');
    const devamEdiyorSections = page.locator('[data-testid="status-section-devam_ediyor"]');
    const tamamlandiSections = page.locator('[data-testid="status-section-tamamlandi"]');

    // At least one section should be visible (depends on data)
    const hasSections =
      (await beklemedeSections.count()) > 0 ||
      (await devamEdiyorSections.count()) > 0 ||
      (await tamamlandiSections.count()) > 0;

    expect(hasSections).toBeTruthy();
  });

  test('should show loading indicator while fetching tasks', async ({ page }) => {
    // Intercept API call to delay response
    await page.route(`${API_URL}/api/v1/tasks*`, async (route) => {
      await new Promise((resolve) => setTimeout(resolve, 500));
      await route.continue();
    });

    await taskListPage.goto('/');

    // Loading indicator should appear
    const loadingIndicator = taskListPage.getByTestId('loading-indicator');
    // Note: This might be too fast to catch, depending on network speed
    await expect(loadingIndicator.or(taskListPage.taskList)).toBeVisible();
  });

  test('should display task details correctly', async ({ page }) => {
    await taskListPage.navigate();

    const taskItem = taskListPage.taskItems.first();
    if ((await taskItem.count()) > 0) {
      // Check task structure
      const taskTitle = taskItem.locator('[data-testid="task-title"]');
      await expect(taskTitle).toBeVisible();

      const statusSelect = taskItem.locator('[data-testid="status-select"]');
      await expect(statusSelect).toBeVisible();

      const priorityBadge = taskItem.locator('[data-testid="priority-badge"]');
      await expect(priorityBadge).toBeVisible();
    }
  });
});

test.describe('Web UI - Task Search and Filter', () => {
  let taskListPage: TaskListPage;

  test.beforeEach(async ({ page }) => {
    taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();
  });

  test('should have search input visible', async ({ page }) => {
    const searchInput = page.locator('[data-testid="search-input"]');
    await expect(searchInput).toBeVisible();
  });

  test('should filter tasks by search term', async ({ page }) => {
    await page.locator('[data-testid="search-input"]').fill('needle');

    // Only the task whose title matches stays in the list
    await expect(page.locator('[data-testid="task-item"]')).toHaveCount(1);
    await expect(card(page, searchableTaskId)).toBeVisible();
  });

  test('should have status filter dropdown', async ({ page }) => {
    const statusFilter = page.locator('[data-testid="status-filter"]');
    await expect(statusFilter).toBeVisible();

    // Check options
    const options = await statusFilter.locator('option').allTextContents();
    expect(options.length).toBeGreaterThan(1);
  });

  test('should have priority filter dropdown', async ({ page }) => {
    const priorityFilter = page.locator('[data-testid="priority-filter"]');
    await expect(priorityFilter).toBeVisible();

    // Check options
    const options = await priorityFilter.locator('option').allTextContents();
    expect(options.length).toBeGreaterThan(1);
  });

  test('should filter by status', async ({ page }) => {
    await page.locator('[data-testid="status-filter"]').selectOption('tamamlandi');

    // Only the completed task stays in the list
    await expect(page.locator('[data-testid="task-item"]')).toHaveCount(1);
    await expect(card(page, completedTaskId)).toBeVisible();
  });

  test('should filter by priority', async ({ page }) => {
    await page.locator('[data-testid="priority-filter"]').selectOption('yuksek');

    // Only the task with the high priority stays in the list
    await expect(page.locator('[data-testid="task-item"]')).toHaveCount(1);
    await expect(card(page, highPriorityTaskId)).toBeVisible();
  });

  test('should clear search when input is emptied', async ({ page }) => {
    const searchInput = page.locator('[data-testid="search-input"]');

    // Search for something
    await searchInput.fill('needle');
    await expect(page.locator('[data-testid="task-item"]')).toHaveCount(1);

    // Clear search
    await searchInput.clear();

    // The other tasks are listed again
    await expect(card(page, completedTaskId)).toBeVisible();
    await expect(card(page, searchableTaskId)).toBeVisible();
  });
});

test.describe('Web UI - Task Status Management', () => {
  let taskListPage: TaskListPage;

  test.beforeEach(async ({ page }) => {
    taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();
  });

  test('should be able to change task status', async ({ page }) => {
    const taskItem = taskListPage.taskItems.first();
    if ((await taskItem.count()) === 0) {
      test.skip();
      return;
    }

    const statusSelect = taskItem.locator('[data-testid="status-select"]');
    const currentStatus = await statusSelect.inputValue();

    // Change to different status
    const newStatus = currentStatus === 'beklemede' ? 'devam_ediyor' : 'beklemede';
    await statusSelect.selectOption(newStatus);

    // Wait for API call
    await page.waitForTimeout(500);

    // Verify change (status might have changed or page might have reloaded)
    await expect(taskListPage.taskList).toBeVisible();
  });
});

test.describe('Web UI - Task Context Menu', () => {
  let taskListPage: TaskListPage;

  test.beforeEach(async ({ page }) => {
    taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();
  });

  test('should show menu button on task', async ({ page }) => {
    const taskItem = taskListPage.taskItems.first();
    if ((await taskItem.count()) === 0) {
      test.skip();
      return;
    }

    const menuButton = taskItem.locator('[data-testid="task-menu-button"]');
    await expect(menuButton).toBeVisible();
  });

  test('should open context menu when clicking menu button', async ({ page }) => {
    const taskItem = taskListPage.taskItems.first();
    if ((await taskItem.count()) === 0) {
      test.skip();
      return;
    }

    const menuButton = taskItem.locator('[data-testid="task-menu-button"]');
    await menuButton.click();

    const contextMenu = page.locator('[data-testid="context-menu"]');
    await expect(contextMenu).toBeVisible();
  });

  test('should have edit option in context menu', async ({ page }) => {
    const taskItem = taskListPage.taskItems.first();
    if ((await taskItem.count()) === 0) {
      test.skip();
      return;
    }

    const menuButton = taskItem.locator('[data-testid="task-menu-button"]');
    await menuButton.click();

    const editOption = page.locator('[data-testid="menu-item-edit"]');
    await expect(editOption).toBeVisible();
  });

  test('should have delete option in context menu', async ({ page }) => {
    const taskItem = taskListPage.taskItems.first();
    if ((await taskItem.count()) === 0) {
      test.skip();
      return;
    }

    const menuButton = taskItem.locator('[data-testid="task-menu-button"]');
    await menuButton.click();

    const deleteOption = page.locator('[data-testid="menu-item-delete"]');
    await expect(deleteOption).toBeVisible();
  });

  test('does not delete a task under its subtasks, and says why', async ({ page }) => {
    const dialogs: string[] = [];
    page.on('dialog', (dialog) => {
      dialogs.push(dialog.message());
      void dialog.accept();
    });

    const item = card(page, highPriorityTaskId);
    await item.locator('[data-testid="task-menu-button"]').click();
    // The server refuses to delete the task: it has a subtask
    const refused = page.waitForResponse(
      (response) =>
        response.request().method() === 'DELETE' &&
        response.url().includes(`/tasks/${highPriorityTaskId}`)
    );
    await page.locator('[data-testid="menu-item-delete"]').click();
    const response = await refused;
    expect(response.status()).toBe(400);
    const { message } = await response.json();

    // The page asked for a confirmation and then said what the server did; the task is
    // still there
    await expect.poll(() => dialogs.length).toBe(2);
    expect(dialogs[1]).toBe(message);
    await expect(card(page, highPriorityTaskId)).toBeVisible();
  });
});

test.describe('Web UI - Task Edit Modal', () => {
  let taskListPage: TaskListPage;

  test.beforeEach(async ({ page }) => {
    taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();
  });

  test('should open edit modal when clicking edit', async ({ page }) => {
    const taskItem = taskListPage.taskItems.first();
    if ((await taskItem.count()) === 0) {
      test.skip();
      return;
    }

    const menuButton = taskItem.locator('[data-testid="task-menu-button"]');
    await menuButton.click();

    const editOption = page.locator('[data-testid="menu-item-edit"]');
    await editOption.click();

    const editModal = page.locator('[data-testid="edit-task-modal"]');
    await expect(editModal).toBeVisible();
  });

  test('should have title input in edit modal', async ({ page }) => {
    const taskItem = taskListPage.taskItems.first();
    if ((await taskItem.count()) === 0) {
      test.skip();
      return;
    }

    const menuButton = taskItem.locator('[data-testid="task-menu-button"]');
    await menuButton.click();

    const editOption = page.locator('[data-testid="menu-item-edit"]');
    await editOption.click();

    const titleInput = page.locator('[data-testid="input-title"]');
    await expect(titleInput).toBeVisible();
  });

  test('should close modal when clicking cancel', async ({ page }) => {
    const taskItem = taskListPage.taskItems.first();
    if ((await taskItem.count()) === 0) {
      test.skip();
      return;
    }

    const menuButton = taskItem.locator('[data-testid="task-menu-button"]');
    await menuButton.click();

    const editOption = page.locator('[data-testid="menu-item-edit"]');
    await editOption.click();

    const cancelButton = page.locator('[data-testid="cancel-button"]');
    await cancelButton.click();

    const editModal = page.locator('[data-testid="edit-task-modal"]');
    await expect(editModal).toBeHidden();
  });
});

test.describe('Web UI - Subtasks', () => {
  let taskListPage: TaskListPage;

  test.beforeEach(async ({ page }) => {
    taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();
  });

  test('should show expand button for tasks with subtasks', async ({ page }) => {
    // Find a task with subtasks section
    const subtasksSection = page.locator('[data-testid="subtasks-section"]').first();
    if ((await subtasksSection.count()) === 0) {
      test.skip();
      return;
    }

    const expandButton = subtasksSection.locator('[data-testid="expand-button"]');
    await expect(expandButton).toBeVisible();
  });

  test('should toggle subtasks visibility when clicking expand', async ({ page }) => {
    const subtasksSection = page.locator('[data-testid="subtasks-section"]').first();
    if ((await subtasksSection.count()) === 0) {
      test.skip();
      return;
    }

    const expandButton = subtasksSection.locator('[data-testid="expand-button"]');
    await expandButton.click();

    const subtasksList = subtasksSection.locator('[data-testid="subtasks-list"]');
    await expect(subtasksList).toBeVisible();

    // Click again to collapse
    await expandButton.click();
    await expect(subtasksList).toBeHidden();
  });

  test('should display subtask count', async ({ page }) => {
    const subtaskCount = page.locator('[data-testid="subtask-count"]').first();
    if ((await subtaskCount.count()) === 0) {
      test.skip();
      return;
    }

    const text = await subtaskCount.textContent();
    expect(text).toMatch(/\d+\s+alt\s+görev/i);
  });
});

test.describe('Web UI - Responsive Design', () => {
  test('should be responsive on mobile viewport', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 667 });

    const taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();

    await expect(taskListPage.taskList).toBeVisible();
  });

  test('should be responsive on tablet viewport', async ({ page }) => {
    await page.setViewportSize({ width: 768, height: 1024 });

    const taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();

    await expect(taskListPage.taskList).toBeVisible();
  });

  test('should be responsive on desktop viewport', async ({ page }) => {
    await page.setViewportSize({ width: 1920, height: 1080 });

    const taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();

    await expect(taskListPage.taskList).toBeVisible();
  });
});

test.describe('Web UI - Accessibility', () => {
  test('should have proper heading structure', async ({ page }) => {
    const taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();

    // Check for h1
    const h1 = page.locator('h1');
    await expect(h1).toBeVisible();
  });

  test('should have keyboard accessible elements', async ({ page }) => {
    const taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();

    // Tab through interactive elements
    await page.keyboard.press('Tab');
    await page.keyboard.press('Tab');
    await page.keyboard.press('Tab');

    // Something should be focused
    const focusedElement = page.locator(':focus');
    await expect(focusedElement).toBeVisible();
  });

  test('should have proper form labels', async ({ page }) => {
    const taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.navigate();

    // Search input should have placeholder as accessible name
    const searchInput = page.locator('[data-testid="search-input"]');
    await expect(searchInput).toHaveAttribute('placeholder');
  });
});

test.describe('Web UI - Error Handling', () => {
  test('should handle API errors gracefully', async ({ page }) => {
    // Intercept API call to return error
    await page.route(`${API_URL}/api/v1/tasks*`, (route) => {
      route.fulfill({
        status: 500,
        body: JSON.stringify({ error: 'Internal server error' }),
      });
    });

    const taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.goto('/');

    // Page should still be functional
    await expect(page.locator('body')).toBeVisible();
  });

  test('should handle network errors', async ({ page }) => {
    // Abort API call to simulate network error
    await page.route(`${API_URL}/api/v1/tasks*`, (route) => {
      route.abort('failed');
    });

    const taskListPage = new TaskListPage(page, BASE_URL);
    await taskListPage.goto('/');

    // Page should still be functional
    await expect(page.locator('body')).toBeVisible();
  });
});

test.describe('Web UI - Language', () => {
  test('tells the server which serves the page about a change of language', async ({ page }) => {
    // The server of the suite, under the other name of the loopback interface. The page
    // asked "localhost" for the server, at the port 5082: opened on another address, it
    // asked the machine of the browser, and the server never heard of the change
    const origin = API_URL.replace('://localhost', '://127.0.0.1');
    const asked: string[] = [];
    // The request is answered here and not by the server: its language is the one the
    // other tests of the suite work with, and they run at the same time
    await page.route('**/api/v1/language', async (route) => {
      asked.push(route.request().url());
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ language: 'en', success: true }),
      });
    });

    await page.goto(origin);
    await page.locator('select[title="Select language"]').selectOption('en');

    await expect.poll(() => asked.length).toBe(1);
    expect(asked[0]).toBe(`${origin}/api/v1/language`);
  });
});

test.describe('Web UI - Task form', () => {
  // The description of a template has a field of four rows, where every other text
  // field has two. The fields of the templates are named in English, and the form
  // gave the four rows to the Turkish name of the description alone
  test('gives the description of a template a field of four rows', async ({ page }) => {
    await page.goto(BASE_URL);
    await page.getByTestId('create-task-button').click();

    const modal = page.getByTestId('create-task-modal');
    await modal.getByTestId('template-option').filter({ hasText: 'Bug' }).first().click();

    await expect(modal.getByTestId('field-description')).toHaveAttribute('rows', '4');
    await expect(modal.getByTestId('field-title')).toHaveAttribute('rows', '2');
  });

  // The form shows the default of a field it holds, priority included, so the
  // submit sends what is shown: leaving the select untouched created nothing
  // and answered that the required priority was missing
  test('sends the default a field shows when it is left untouched', async ({ page }) => {
    await page.goto(BASE_URL);
    await page.getByRole('button', { name: /Web UI Project/ }).first().click();
    await page.getByTestId('create-task-button').click();

    const modal = page.getByTestId('create-task-modal');
    await modal.getByTestId('template-option').filter({ hasText: 'Bug Report' }).filter({ hasNotText: 'v2' }).click();

    await modal.getByTestId('field-title').fill('Login fails');
    await modal.getByTestId('field-description').fill('The login page answers 404');
    await modal.getByTestId('field-module').fill('auth');
    await modal.getByTestId('field-environment').selectOption('production');
    await modal.getByTestId('field-steps').fill('Open the login page');
    await modal.getByTestId('field-expected').fill('A form');
    await modal.getByTestId('field-actual').fill('An error');
    // The priority select is left untouched, on the default it shows.

    await modal.getByTestId('submit-task-button').click();

    await expect(modal).toBeHidden({ timeout: 10000 });
    await expect(page.getByText('Login fails').first()).toBeVisible();
  });
});
