/**
 * Test Workspace
 *
 * The suites that run against the real server must not depend on the workspaces
 * that a server happens to hold: each suite registers a workspace of its own,
 * fills it with the data it needs and removes it afterwards.
 */

import { expect, type APIRequestContext, type Page } from '@playwright/test';
import fs from 'fs';
import os from 'os';
import path from 'path';

// The server under test serves both the REST API and the Web UI
export const API_URL = process.env.API_URL || 'http://localhost:5082';

// The server answers in the language of the request, so the requests of a suite
// ask for the same language as the page does
export const LANGUAGE = 'en-US';

// A task as the REST API returns it
export interface ApiTask {
  id: string;
  title: string;
  status: string;
  priority: string;
  proje_id?: string;
}

// A template as the REST API returns it
export interface ApiTemplate {
  id: string;
  name: string;
  fields: Array<{ name: string; type: string; required: boolean; options?: string[] }>;
}

type Method = 'GET' | 'POST' | 'PUT' | 'DELETE';

// callApi calls the REST API of a workspace
function callApi(
  request: APIRequestContext,
  workspaceId: string,
  method: Method,
  resource: string,
  data?: object
) {
  return request.fetch(`${API_URL}/api/v1${resource}`, {
    method,
    headers: { 'X-Workspace-Id': workspaceId, 'Accept-Language': LANGUAGE },
    data,
  });
}

// requiredFieldValues answers a value for every required field of a template. A select
// field takes its first option, as the REST API requires; any other field gets what
// nameOf answers for it
export function requiredFieldValues(
  template: ApiTemplate,
  nameOf: (field: string) => string
): Record<string, string> {
  const values: Record<string, string> = {};
  for (const field of template.fields) {
    if (field.required) {
      values[field.name] = field.options?.[0] ?? nameOf(field.name);
    }
  }
  return values;
}

export class TestWorkspace {
  private constructor(
    // id is the identifier of the workspace on the server
    readonly id: string,
    private readonly directory: string,
    // template is the first template of the workspace
    readonly template: ApiTemplate
  ) {}

  // register stores a workspace with the given name on the server
  static async register(request: APIRequestContext, name: string): Promise<TestWorkspace> {
    const directory = fs.mkdtempSync(path.join(os.tmpdir(), 'gorev-e2e-'));
    const registration = await request.post(`${API_URL}/api/v1/workspaces/register`, {
      data: { path: directory, name },
    });
    expect(registration.ok(), await registration.text()).toBeTruthy();
    const { workspace_id: id } = await registration.json();

    const templates = (await (await callApi(request, id, 'GET', '/templates')).json())
      .data as ApiTemplate[];
    expect(templates.length).toBeGreaterThan(0);

    return new TestWorkspace(id, directory, templates[0]);
  }

  // api calls the REST API of the workspace
  api(request: APIRequestContext, method: Method, resource: string, data?: object) {
    return callApi(request, this.id, method, resource, data);
  }

  // openIn makes the page show this workspace, whichever workspaces the server has
  async openIn(page: Page): Promise<void> {
    await page.addInitScript((id) => localStorage.setItem('gorev:selected-workspace', id), this.id);
  }

  // createProject stores a project in the workspace and returns its ID
  async createProject(request: APIRequestContext, name: string): Promise<string> {
    const response = await this.api(request, 'POST', '/projects', {
      name,
      definition: `Tasks of ${name}`,
    });
    expect(response.status(), await response.text()).toBe(201);
    return (await response.json()).data.id;
  }

  // activateProject makes the tasks that templates create go to the project
  async activateProject(request: APIRequestContext, projectId: string): Promise<void> {
    const response = await this.api(request, 'PUT', `/projects/${projectId}/activate`);
    expect(response.ok()).toBeTruthy();
  }

  // createTask stores a task with the given title, status, priority and project,
  // built from the first template, and returns it
  async createTask(
    request: APIRequestContext,
    title: string,
    status: string,
    priority: string,
    projectId?: string
  ): Promise<ApiTask> {
    const values = requiredFieldValues(this.template, (field) => `${field} of ${title}`);

    // A template creates its task in the active project unless the request names one
    const response = await this.api(request, 'POST', '/tasks/from-template', {
      template_id: this.template.id,
      values,
      proje_id: projectId,
    });
    expect(response.status(), await response.text()).toBe(201);
    const task = (await response.json()).data as ApiTask;

    const update = await this.api(request, 'PUT', `/tasks/${task.id}`, { title, status, priority });
    expect(update.ok()).toBeTruthy();

    return task;
  }

  // createSubtask stores a subtask with the given title under a task
  async createSubtask(
    request: APIRequestContext,
    parentId: string,
    title: string
  ): Promise<ApiTask> {
    const response = await this.api(request, 'POST', `/tasks/${parentId}/subtasks`, {
      title,
      description: `Subtask ${title}`,
      status: 'beklemede',
      priority: 'orta',
    });
    expect(response.status(), await response.text()).toBe(201);
    return (await response.json()).data as ApiTask;
  }

  // remove unregisters the workspace and deletes its directory
  async remove(request: APIRequestContext): Promise<void> {
    await this.api(request, 'DELETE', `/workspaces/${this.id}`);
    fs.rmSync(this.directory, { recursive: true, force: true });
  }
}
