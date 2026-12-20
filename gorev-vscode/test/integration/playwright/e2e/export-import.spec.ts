/**
 * Export and Import
 *
 * Runs against the real Go server: `npm run test:e2e` (needs `gorev serve` on http://localhost:5082).
 * The tasks of one workspace travel to a file and from there into another workspace.
 * What the two endpoints answer in every case is the contract tests of the server
 * (`internal/api/export_import_test.go`); this suite shows the round trip through a
 * running daemon.
 *
 * The path of the file belongs to the machine of the server, which is this machine.
 */

import { test, expect } from '@playwright/test';
import fs from 'fs';
import os from 'os';
import path from 'path';
import { TestWorkspace } from '../fixtures/test-workspace';

test.describe('Export and import', () => {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), 'gorev-e2e-export-'));
  const file = path.join(directory, 'export.json');
  let source: TestWorkspace;
  let target: TestWorkspace;

  test.beforeAll(async ({ request }) => {
    source = await TestWorkspace.register(request, 'Export source');
    target = await TestWorkspace.register(request, 'Import target');
  });

  test.afterAll(async ({ request }) => {
    await source.remove(request);
    await target.remove(request);
    fs.rmSync(directory, { recursive: true, force: true });
  });

  test('carries the tasks of one workspace into another over a file', async ({ request }) => {
    const project = await source.createProject(request, 'Exported project');
    await source.createTask(request, 'Pending task', 'beklemede', 'orta', project);
    await source.createTask(request, 'Done task', 'tamamlandi', 'yuksek', project);

    const exported = await source.api(request, 'POST', '/export', { output_path: file });
    expect(exported.status(), await exported.text()).toBe(200);
    expect(JSON.parse(fs.readFileSync(file, 'utf8')).tasks).toHaveLength(2);

    const imported = await target.api(request, 'POST', '/import', { file_path: file });
    expect(imported.status(), await imported.text()).toBe(200);

    const tasks = await (await target.api(request, 'GET', '/tasks')).json();
    expect(tasks.data.map((task: { title: string }) => task.title).sort()).toEqual([
      'Done task',
      'Pending task',
    ]);
  });
});
