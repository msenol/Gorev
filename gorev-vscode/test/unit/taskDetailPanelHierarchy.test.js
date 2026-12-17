const assert = require('assert');
const path = require('path');
const vscode = require('vscode');
const TestHelper = require('../utils/testHelper');
const { createFakeWebviewPanel } = require('../utils/fakeWebviewPanel');
const { initializeL10n } = require('../../dist/utils/l10n');
const { TaskDetailPanel } = require('../../dist/ui/taskDetailPanel');

const ENGLISH = require('../../l10n/bundle.l10n.json');
const EXTENSION_ROOT = path.resolve(__dirname, '../..');

// The shapes the server answers with (English field names)
function apiTask(id, overrides = {}) {
  return {
    id,
    title: `Task ${id}`,
    description: '',
    status: 'beklemede',
    priority: 'orta',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...overrides,
  };
}

const ROOT = apiTask('root');
const TASK = apiTask('t1', {
  title: 'Write the release notes',
  parent_id: 'root',
  subtasks: [
    apiTask('done', { title: 'Draft', status: 'tamamlandi', parent_id: 't1' }),
    apiTask('doing', { title: 'Review', status: 'devam_ediyor', parent_id: 't1' }),
    apiTask('nested', {
      title: 'Publish',
      parent_id: 't1',
      subtasks: [apiTask('deep', { parent_id: 'nested' })],
    }),
  ],
});

const HIERARCHY = {
  gorev: TASK,
  parent_tasks: [apiTask('top', { title: 'Program' }), ROOT],
  total_subtasks: 3,
  completed_subtasks: 1,
  in_progress_subtasks: 1,
  pending_subtasks: 1,
  progress_percentage: 33,
};

const DEPENDENCIES = [
  { source_id: 't1', target_id: 'other', connection_type: 'depends_on', target_title: 'ignored' },
  {
    source_id: 'dep',
    target_id: 't1',
    connection_type: 'depends_on',
    source_title: 'Design the icon',
    source_status: 'devam_ediyor',
  },
];

suite('TaskDetailPanelHierarchy Test Suite', () => {
  let helper;
  let sandbox;
  let client;
  let mockAxios;
  let panel;

  setup(async () => {
    helper = new TestHelper();
    sandbox = helper.sandbox;
    ({ client, mockAxios } = helper.createMockAPIClient());
    helper.setupCommonStubs();
    panel = createFakeWebviewPanel(sandbox);
    await initializeL10n({ extensionPath: EXTENSION_ROOT });
    mockAxios.onGet('/tasks/t1').reply(200, { success: true, data: TASK });
    mockAxios.onGet('/tasks/t1/hierarchy').reply(200, { success: true, data: HIERARCHY });
    mockAxios.onGet('/tasks/t1/dependencies').reply(200, { success: true, data: DEPENDENCIES });
    await TaskDetailPanel.createOrShow(client, TASK, vscode.Uri.file(EXTENSION_ROOT));
    await TaskDetailPanel.refreshIfOpen('t1');
  });

  teardown(() => {
    panel.didDispose?.();
    helper.cleanup();
  });

  test('loads the task, its hierarchy and its dependencies from the API', () => {
    assert.deepStrictEqual(
      [...new Set(mockAxios.history.get.map((request) => request.url))],
      ['/tasks/t1', '/tasks/t1/hierarchy', '/tasks/t1/dependencies']
    );
  });

  test('shows the breadcrumb from the parents down to the task', () => {
    const html = panel.webview.html;
    const start = html.indexOf('breadcrumb-navigation');
    const breadcrumb = html.slice(start, html.indexOf('</div>', start));

    assert(breadcrumb.includes('Projeler'));
    assert(breadcrumb.indexOf('Program') < breadcrumb.indexOf('Task root'));
    assert(breadcrumb.includes('<span class="breadcrumb-current">Write the release notes</span>'));
  });

  test('shows the hierarchy progress reported by the API', () => {
    assert(panel.webview.html.includes('stroke-dasharray="33, 100"'));
    assert(panel.webview.html.includes('<div class="percentage-overlay">33%</div>'));
    assert(
      panel.webview.html.includes(`<span class="stat-value">${HIERARCHY.completed_subtasks}</span>`)
    );
  });

  test('shows the subtasks as a tree, nested by parent', () => {
    const html = panel.webview.html;
    const positions = ['Draft', 'Review', 'Publish', 'Task deep'].map((title) =>
      html.indexOf(title)
    );

    positions.forEach((position) => assert(position > 0, 'subtask title missing'));
    assert(positions[3] > positions[2], 'the nested subtask follows its parent');
    const indentations = [...html.matchAll(/padding-left: (\d+)px;/g)].map((match) =>
      Number(match[1])
    );
    // Two parents in the breadcrumb put the subtasks at level 3
    assert.deepStrictEqual(indentations, [60, 60, 60, 80], 'each level is indented 20px further');
  });

  test('lists the tasks this task depends on, not the ones that depend on it', () => {
    const html = panel.webview.html;

    assert(html.includes(ENGLISH['taskDetail.dependencies']));
    assert(html.includes(`<span class="dep-title">Design the icon</span>`));
    assert(!html.includes(`<span class="dep-title">ignored</span>`));
    assert(html.includes(`taskId: 'dep'`));
  });

  test('renders the hierarchy from the subtasks when the API has no hierarchy', async () => {
    mockAxios.onGet('/tasks/t1/hierarchy').reply(404, { error: true, message: 'none' });
    mockAxios.onGet('/tasks/t1/dependencies').reply(200, { success: true, data: [] });
    await TaskDetailPanel.refreshIfOpen('t1');

    assert(panel.webview.html.includes('<div class="percentage-overlay">25%</div>'));
    assert(!panel.webview.html.includes(`<span class="dep-title">`));
    assert(panel.webview.html.includes(ENGLISH['taskDetail.noDependenciesYet']));
  });
});
