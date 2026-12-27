# REST API Reference

**Last Updated:** 27 December 2026
**API Version:** v1
**Base URL:** `http://localhost:5082/api/v1`
**Framework:** Fiber (Go)

## 📋 Overview

The Gorev REST API is the HTTP interface of the Gorev server. The embedded Web UI and
the VS Code extension talk to it, and so can any other application. It serves tasks,
projects, templates, workspaces and the settings of the server.

The answers shown below were taken from a running server. IDs and timestamps were
shortened.

## 🔐 Authentication

The API needs no authentication: it is meant for local use.

**CORS Policy:**

- Allowed Origins: `http://localhost:5000`, `http://localhost:5001`, `http://localhost:5002`,
  `http://localhost:5003`
- Allowed Methods: `GET`, `POST`, `PUT`, `DELETE`, `OPTIONS`
- Allowed Headers: `Origin`, `Content-Type`, `Accept`, `X-Workspace-Id`, `X-Workspace-Path`,
  `X-Workspace-Name`
- Credentials: Not allowed

CORS headers are only sent to a request that names one of these origins in its `Origin`
header. The embedded Web UI is served from the same origin as the API and needs none.

## 🗂️ Workspaces and the X-Workspace-Id Header

Every request is answered for one workspace:

- Without an `X-Workspace-Id` header, or with the ID of a workspace that is not
  registered, the server answers for the workspace of the directory it was started in.
  The daemon is started in no such directory: there such a request is answered `400`
  without the header and `404` with the ID of a workspace that is not registered.
- With the ID of a registered workspace, the server answers for that workspace.

The Web UI and the extension send `X-Workspace-Id` with every request. The endpoints
that list and register workspaces are described under [Workspaces](#workspaces).

## 🏷️ Field Names

Responses use English field names. Request bodies and queries accept the English names
and, for older clients, the Turkish names:

| Meaning                  | In responses and English requests | Turkish request |
|--------------------------|-----------------------------------|-----------------|
| Status                   | `status`                          | `durum`         |
| Title                    | `title`                           | `baslik`        |
| Description              | `description`                     | `aciklama`      |
| Priority                 | `priority`                        | `oncelik`       |
| Project                  | `proje_id` (`project_id` in updates) | `proje_id`   |
| Due date                 | `due_date`                        | `son_tarih`     |
| Tags                     | `tags`                            | `etiketler`     |
| Values of a template     | `values`                          | `degerler`      |
| Project name, definition | `name`, `definition`              | `isim`, `tanim` |

Three parts of responses keep Turkish names because the VS Code extension reads them:
`proje_id` and `proje_name` of a task, the `bagimliliklar` list of a task and the `gorev`
key of a hierarchy.

Values of a status are `beklemede`, `devam_ediyor` and `tamamlandi`. Values of a priority
are `dusuk`, `orta` and `yuksek`. Timestamps are RFC 3339.

## 📊 Response Format

### Success Response

```json
{
  "success": true,
  "data": {},
  "total": 42,
  "message": "Task updated successfully"
}
```

- `data` holds the resource, the list of resources, or `null` when there is none.
- `total` is sent by list endpoints. On `/tasks` it counts the tasks before paging.
- `message` is sent by requests that change something.
- An empty list is `[]`, not `null`.

### Error Response

Most handlers answer with the error and a message. The workspace and language endpoints
answer with `success: false` and the error:

```json
{ "error": true, "message": "task with ID no-such-task not found" }
```

```json
{ "success": false, "error": "workspace bulunamadı: no-such-workspace" }
```

## 🛠️ Endpoints

### Health Check

#### GET `/api/v1/health`

Check if the API server is running.

```json
{ "status": "ok", "time": 1797366101 }
```

---

### Tasks

#### The task object

| Field                           | Type   | Description                                              |
|---------------------------------|--------|----------------------------------------------------------|
| `id`                            | string | UUID of the task                                         |
| `title`                         | string |                                                          |
| `description`                   | string | Markdown                                                 |
| `status`                        | string | `beklemede`, `devam_ediyor`, `tamamlandi`                |
| `priority`                      | string | `dusuk`, `orta`, `yuksek`                                |
| `proje_id`                      | string | Project; left out without a project                     |
| `proje_name`                    | string | Name of the project, on reads that load it              |
| `parent_id`                     | string | Parent task; left out for a task at the root             |
| `workspace_id`                  | string | Workspace, in list responses                             |
| `due_date`                      | string | Left out without a due date                              |
| `tags`                          | list   | Tags as `{ "id", "name" }`; left out without tags        |
| `subtasks`                      | list   | Direct subtasks, on reads that load them                 |
| `dependency_count`              | number | Tasks this task depends on                               |
| `uncompleted_dependency_count`  | number | Of those, the ones that are not completed                |
| `dependent_on_this_count`       | number | Tasks that depend on this task                           |
| `bagimliliklar`                 | list   | Tasks that depend on this task, with their title, status |
| `created_at`, `updated_at`      | string |                                                          |

An entry of `bagimliliklar` is `{ "kaynak_id", "hedef_id", "baglanti_tip", "hedef_baslik",
"hedef_durum" }`: `hedef_id` is the task that depends on this one.

#### GET `/api/v1/tasks`

List the tasks of the workspace. The list is flat and newest first: it holds every task,
subtasks included, and a task with subtasks additionally carries them in `subtasks`.

**Query Parameters:** all optional, and combined with AND.

| Parameter                    | Type    | Description                                              |
|------------------------------|---------|----------------------------------------------------------|
| `status` (`durum`)           | string  | `beklemede`, `devam_ediyor`, `tamamlandi`                |
| `priority` (`oncelik`)       | string  | `dusuk`, `orta`, `yuksek`                                |
| `proje_id` (`project_id`)    | string  | Tasks of that project                                    |
| `tag` (`etiket`)             | string  | Tasks carrying that tag                                  |
| `search`                     | string  | Part of a title or a description, whatever the case      |
| `sirala`                     | string  | `son_tarih_asc`, `son_tarih_desc`; without it newest first |
| `filtre`                     | string  | `acil` (due within 7 days), `gecmis` (overdue)           |
| `limit`, `offset`            | number  | Page of the result; see [Pagination](#-pagination)       |
| `tum_projeler`               | boolean | Accepted for older clients; no effect                    |

**Example Request:**

```bash
curl "http://localhost:5082/api/v1/tasks?status=tamamlandi&limit=10"
```

**Example Response:**

```json
{
  "success": true,
  "total": 1,
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Login button not working",
      "description": "Users cannot click the login button",
      "status": "tamamlandi",
      "priority": "yuksek",
      "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
      "proje_name": "E-commerce Site",
      "workspace_id": "default",
      "created_at": "2026-12-16T18:59:31+01:00",
      "updated_at": "2026-12-16T18:59:32+01:00",
      "due_date": "2026-10-01T00:00:00Z",
      "tags": [
        { "id": "1c8adb92-231b-49fa-a737-b10b439b36ae", "name": "security" },
        { "id": "ff3806c8-a03a-4e53-afa0-3bd189d7ac1f", "name": "backend" }
      ],
      "subtasks": [
        { "id": "f3212585-220b-4a26-82f7-402aa64d9db6", "title": "Implement API endpoint" }
      ],
      "dependency_count": 0,
      "uncompleted_dependency_count": 0,
      "dependent_on_this_count": 1
    }
  ]
}
```

The subtask is a task object as well; it is shortened here. It appears once more as its
own entry of the list, with `parent_id` set to the task above.

#### GET `/api/v1/tasks/:id`

Get one task with its tags, its direct subtasks and the tasks that depend on it.

**Path Parameters:**

- `id` (string, required): Task UUID

**Example Response:**

```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Login button not working",
    "description": "Users cannot click the login button",
    "status": "tamamlandi",
    "priority": "yuksek",
    "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
    "proje_name": "E-commerce Site",
    "created_at": "2026-12-16T18:59:31+01:00",
    "updated_at": "2026-12-16T18:59:32+01:00",
    "due_date": "2026-10-01T00:00:00Z",
    "tags": [{ "id": "1c8adb92-231b-49fa-a737-b10b439b36ae", "name": "security" }],
    "subtasks": [
      {
        "id": "f3212585-220b-4a26-82f7-402aa64d9db6",
        "title": "Implement API endpoint",
        "status": "beklemede",
        "priority": "yuksek",
        "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
        "parent_id": "550e8400-e29b-41d4-a716-446655440000"
      }
    ],
    "dependency_count": 0,
    "uncompleted_dependency_count": 0,
    "dependent_on_this_count": 1,
    "bagimliliklar": [
      {
        "kaynak_id": "550e8400-e29b-41d4-a716-446655440000",
        "hedef_id": "d7f4e8b9-2a1c-4f5e-9d3b-8c1a2e3f4d5b",
        "baglanti_tip": "onceki",
        "hedef_baslik": "Session expires early",
        "hedef_durum": "beklemede"
      }
    ]
  }
}
```

#### POST `/api/v1/tasks`

**⚠️ DEPRECATED**: creating a task directly is not supported. Use
`/api/v1/tasks/from-template`.

**Response:** `501 Not Implemented`

```json
{
  "error": true,
  "message": "Direct task creation is deprecated. Use /tasks/from-template endpoint with a template."
}
```

#### POST `/api/v1/tasks/from-template`

Create a task from a template.

**Request Body:**

```json
{
  "template_id": "bug2",
  "values": {
    "title": "Login button not working",
    "description": "Users cannot click the login button",
    "modul": "auth",
    "steps_to_reproduce": "1. Open the login page\n2. Enter credentials\n3. Click login",
    "expected_behavior": "The user lands on the dashboard",
    "actual_behavior": "Nothing happens",
    "os_version": "Linux 6.8",
    "client_info": "Firefox 143",
    "server_version": "0.18.1",
    "severity": "high",
    "affected_users": "all",
    "priority": "yuksek",
    "tags": "bug,urgent,auth"
  },
  "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
}
```

- `template_id`: ID or alias of a template; `GET /api/v1/templates` lists them.
- `values` (`degerler`): a value for every required field of the template, and one that its
  type takes: a select field takes one of its options and a date field a date as
  `YYYY-MM-DD`. A field which is not required takes its default when it is left out, and an
  empty value when it has none, so that the task holds no placeholder. The
  fields `priority`, `due_date` and `tags` set the priority, the due date and the tags
  (comma separated) of the task.
- `proje_id` (`project_id`): optional. The task goes to this project. Without it the task
  goes to the active project, so one has to be active.

**Example Response:** `201 Created`

```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "🐛 [high] auth: Login button not working",
    "description": "## 🐛 Bug Summary\nUsers cannot click the login button\n...",
    "status": "beklemede",
    "priority": "yuksek",
    "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
    "tags": [
      { "id": "551ffef7-e44e-45b9-be47-d5fc67e47cba", "name": "bug" },
      { "id": "32164f5c-6125-4b86-9cec-c1ed6c4daa1c", "name": "urgent" },
      { "id": "3f5c85f0-29bf-425f-877a-8657c7d6948d", "name": "auth" }
    ],
    "dependency_count": 0,
    "uncompleted_dependency_count": 0,
    "dependent_on_this_count": 0
  },
  "message": "Task created from template successfully"
}
```

**Errors:**

| Status | When                                                                        |
|--------|-----------------------------------------------------------------------------|
| `404`  | There is no template with that ID or alias                                  |
| `400`  | A required field has no value or a blank one, a select field a value outside its options, or a date another form |
| `400`  | The project named with `proje_id` does not exist                            |
| `400`  | No project is named and no project is active                                |

#### PUT `/api/v1/tasks/:id`

Update a task. Only the fields of the request are changed.

**Path Parameters:**

- `id` (string, required): Task UUID

**Request Body:**

```json
{
  "status": "devam_ediyor",
  "due_date": "2026-10-01",
  "tags": ["security", "backend"]
}
```

**Supported Fields:**

| Field                    | English     | Turkish     | Notes                                    |
|--------------------------|-------------|-------------|------------------------------------------|
| Status                   | `status`    | `durum`     |                                          |
| Title                    | `title`     | `baslik`    |                                          |
| Description              | `description` | `aciklama` | Markdown                                 |
| Priority                 | `priority`  | `oncelik`   |                                          |
| Project                  | `project_id` | `proje_id`  |                                          |
| Due date                 | `due_date`  | `son_tarih` | A date as `YYYY-MM-DD`. A timestamp keeps its day. `""` removes the due date |
| Tags                     | `tags`      | `etiketler` | Replace the tags, see below. `[]` or `""` removes all tags |

Tags are given as a list of names (`["api", "backend"]`), as a list of objects with a
`name` or `isim`, or as a string of names separated by commas (`"api, backend"`).

A new project moves the whole tree: when the request names a project other than the one
the task is in, the task and every task below it, at any depth, change to that project
in one transaction.

A change of status follows the rules of the business layer, the same as a tool of the MCP
server: a task does not move to `devam_ediyor` while it waits for a task that is not
`tamamlandi`, and does not move to `tamamlandi` while one of its subtasks is not.

**Example Response:** the task as it is afterwards

```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "🐛 [high] auth: Login button not working",
    "description": "## 🐛 Bug Summary\nUsers cannot click the login button\n...",
    "status": "devam_ediyor",
    "priority": "yuksek",
    "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
    "proje_name": "E-commerce Site",
    "created_at": "2026-12-16T18:59:31+01:00",
    "updated_at": "2026-12-16T18:59:32+01:00",
    "due_date": "2026-10-01T00:00:00Z",
    "tags": [
      { "id": "4193b540-d393-45be-8974-12075695ea96", "name": "security" },
      { "id": "a85beed0-a216-417a-b804-af2266cc0dcb", "name": "backend" }
    ],
    "dependency_count": 0,
    "uncompleted_dependency_count": 0,
    "dependent_on_this_count": 0
  },
  "message": "Task updated successfully"
}
```

**Errors:** `404` when there is no task with that ID, `400` when the due date has another
form, when the status or the priority is not one a task can have, or when a rule above
refuses the change of status. Nothing is written in any of these cases.

#### DELETE `/api/v1/tasks/:id`

Delete a task permanently, with its links. A task is not deleted under its subtasks:
delete them first.

**Path Parameters:**

- `id` (string, required): Task UUID

**Example Response:**

```json
{ "success": true, "message": "Task deleted successfully" }
```

**Errors:** `404` when there is no task with that ID, `400` when the task has subtasks.

---

### Projects

#### GET `/api/v1/projects`

List the projects, newest first, with the number of their tasks.

**Example Response:**

```json
{
  "success": true,
  "total": 2,
  "data": [
    {
      "id": "6ba7b814-9dad-11d1-80b4-00c04fd430c8",
      "name": "Mobile App v3.0",
      "definition": "Next generation mobile application with AI features",
      "created_at": "2026-12-16T18:49:44+01:00",
      "updated_at": "2026-12-16T18:49:44+01:00",
      "task_count": 1
    },
    {
      "id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
      "name": "E-commerce Site",
      "definition": "Online shopping platform",
      "created_at": "2026-12-16T18:49:44+01:00",
      "updated_at": "2026-12-16T18:49:44+01:00",
      "task_count": 4
    }
  ]
}
```

#### GET `/api/v1/projects/:id`

Get one project.

**Path Parameters:**

- `id` (string, required): Project UUID

**Example Response:**

```json
{
  "success": true,
  "data": {
    "id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
    "name": "E-commerce Site",
    "definition": "Online shopping platform",
    "created_at": "2026-12-16T18:49:44+01:00",
    "updated_at": "2026-12-16T18:49:44+01:00",
    "task_count": 0
  }
}
```

`task_count` is only filled in the list of projects.

**Errors:** `404` when there is no project with that ID.

#### POST `/api/v1/projects`

Create a project.

**Request Body:**

```json
{
  "name": "Mobile App v3.0",
  "definition": "Next generation mobile application with AI features"
}
```

`isim` and `tanim` are accepted for `name` and `definition`.

**Example Response:** `201 Created`

```json
{
  "success": true,
  "data": {
    "id": "6ba7b814-9dad-11d1-80b4-00c04fd430c8",
    "name": "Mobile App v3.0",
    "definition": "Next generation mobile application with AI features",
    "created_at": "2026-12-16T18:49:44+01:00",
    "updated_at": "2026-12-16T18:49:44+01:00",
    "task_count": 0
  },
  "message": "Project created successfully"
}
```

**Errors:** `400` when the name is missing.

#### GET `/api/v1/projects/:id/tasks`

List the tasks of a project, subtasks included. They have the shape of the tasks of
`GET /api/v1/tasks`, and `limit` and `offset` page them.

A project that does not exist answers `200` with an empty list.

**Example Request:**

```bash
curl "http://localhost:5082/api/v1/projects/6ba7b810-9dad-11d1-80b4-00c04fd430c8/tasks?limit=10"
```

**Example Response:**

```json
{
  "success": true,
  "total": 3,
  "data": [
    { "id": "d7f4e8b9-2a1c-4f5e-9d3b-8c1a2e3f4d5b", "title": "Session expires early" },
    { "id": "f3212585-220b-4a26-82f7-402aa64d9db6", "title": "Implement API endpoint" },
    { "id": "550e8400-e29b-41d4-a716-446655440000", "title": "Login button not working" }
  ]
}
```

#### PUT `/api/v1/projects/:id/activate`

Make a project the active project. Tasks created from a template go to it when the
request names no project.

**Path Parameters:**

- `id` (string, required): Project UUID

**Example Response:**

```json
{
  "success": true,
  "data": {
    "id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
    "name": "E-commerce Site",
    "definition": "Online shopping platform",
    "created_at": "2026-12-16T18:49:44+01:00",
    "updated_at": "2026-12-16T18:49:44+01:00",
    "task_count": 0
  },
  "message": "Project activated successfully"
}
```

**Errors:** `404` when there is no project with that ID.

---

### Templates

#### GET `/api/v1/templates`

List the templates.

**Query Parameters:**

- `kategori` (string, optional): Only templates of that category

The templates come in the language of the request's `Accept-Language` header, `tr` by
default and `en` otherwise. Each template exists once per language.

**Example Request:**

```bash
curl -H "Accept-Language: en" "http://localhost:5082/api/v1/templates?kategori=Bug"
```

**Example Response:**

```json
{
  "success": true,
  "total": 1,
  "data": [
    {
      "id": "03f0cac8-b8e8-4d7e-bfd9-1da43a710043",
      "name": "Bug Report v2",
      "definition": "Enhanced bug report - detailed steps and environment info",
      "alias": "bug2",
      "default_title": "🐛 [{{severity}}] {{modul}}: {{title}}",
      "description_template": "## 🐛 Bug Summary\n{{description}}\n...",
      "fields": [
        { "name": "title", "type": "text", "required": true, "default": "" },
        {
          "name": "severity",
          "type": "select",
          "required": true,
          "default": "",
          "options": ["critical", "high", "medium", "low"]
        },
        { "name": "workaround", "type": "text", "required": false, "default": "" }
      ],
      "sample_values": {},
      "category": "Bug",
      "active": true,
      "language_code": "en",
      "base_template_id": "bug-report-v2"
    }
  ]
}
```

`title` and `description` of a task created from the template are built from
`default_title` and `description_template` by replacing `{{field}}` with its value. A
`select` field offers its `options`. `fields` and `sample_values` are never `null`: a
template without them has `[]` and `{}`.

#### POST `/api/v1/template/init`

Create the default templates that are missing.

**Example Response:**

```json
{ "success": true, "message": "Default templates initialized successfully" }
```

---

### System

#### GET `/api/v1/summary`

Get statistics of the workspace.

**Example Response:**

```json
{
  "success": true,
  "data": {
    "active_project": {
      "id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
      "name": "E-commerce Site",
      "definition": "Online shopping platform",
      "task_count": 0
    },
    "blocked_tasks": null,
    "completion_rate": 33.33,
    "due_date_summary": { "due_this_week": 0, "due_today": 0, "overdue": 1 },
    "high_priority_tasks": [ {} ],
    "overdue_tasks": [ {} ],
    "priority_counts": { "high": 2, "low": 0, "medium": 1 },
    "recent_tasks": [ {}, {}, {} ],
    "status_counts": { "completed": 1, "in_progress": 0, "pending": 2 },
    "total_projects": 2,
    "total_tasks": 3,
    "total_templates": 9
  }
}
```

`high_priority_tasks`, `overdue_tasks` and `recent_tasks` hold task objects; they are
`null` when there are none. `active_project` is `null` without an active project.

---

### Subtask Management

#### GET `/api/v1/tasks/:id/subtasks`

List the direct subtasks of a task as task objects.

**Path Parameters:**

- `id` (string, required): UUID of the parent task

**Example Response:**

```json
{
  "success": true,
  "total": 1,
  "data": [
    {
      "id": "f3212585-220b-4a26-82f7-402aa64d9db6",
      "title": "Implement API endpoint",
      "description": "Create REST endpoint for subtask creation",
      "status": "beklemede",
      "priority": "yuksek",
      "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
      "parent_id": "550e8400-e29b-41d4-a716-446655440000",
      "created_at": "2026-12-16T18:59:31+01:00",
      "updated_at": "2026-12-16T18:59:31+01:00",
      "due_date": "2026-10-15T00:00:00Z",
      "tags": [{ "id": "1a3d9bee-cc7e-4402-b551-9c39ef05a5cd", "name": "api" }],
      "dependency_count": 0,
      "uncompleted_dependency_count": 0,
      "dependent_on_this_count": 0
    }
  ]
}
```

#### POST `/api/v1/tasks/:id/subtasks`

Create a subtask under a task. It gets the project of its parent and starts as
`beklemede`.

**Path Parameters:**

- `id` (string, required): UUID of the parent task

**Request Body:**

```json
{
  "title": "Implement API endpoint",
  "description": "Create REST endpoint for subtask creation",
  "priority": "yuksek",
  "due_date": "2026-10-15",
  "etiketler": "api,backend"
}
```

`title` is required. `etiketler` names the tags as a string separated by commas.

**Example Response:** `201 Created`

```json
{
  "success": true,
  "data": {
    "id": "f3212585-220b-4a26-82f7-402aa64d9db6",
    "title": "Implement API endpoint",
    "description": "Create REST endpoint for subtask creation",
    "status": "beklemede",
    "priority": "yuksek",
    "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
    "parent_id": "550e8400-e29b-41d4-a716-446655440000",
    "created_at": "2026-12-16T18:59:31+01:00",
    "updated_at": "2026-12-16T18:59:31+01:00",
    "due_date": "2026-10-15T00:00:00Z",
    "tags": [{ "id": "1a3d9bee-cc7e-4402-b551-9c39ef05a5cd", "name": "api" }],
    "dependency_count": 0,
    "uncompleted_dependency_count": 0,
    "dependent_on_this_count": 0
  },
  "message": "Subtask created successfully"
}
```

**Errors:** `400` when the title is missing, `404` when there is no task with that ID.

#### PUT `/api/v1/tasks/:id/parent`

Move a task under another parent.

**Path Parameters:**

- `id` (string, required): UUID of the task to move

**Request Body:**

```json
{ "new_parent_id": "d7f4e8b9-2a1c-4f5e-9d3b-8c1a2e3f4d5b" }
```

**Note:** `new_parent_id` set to `""` moves the task to the root.

**Example Response:** the task as it is afterwards

```json
{
  "success": true,
  "data": {
    "id": "f3212585-220b-4a26-82f7-402aa64d9db6",
    "title": "Implement API endpoint",
    "description": "Create REST endpoint for subtask creation",
    "parent_id": "d7f4e8b9-2a1c-4f5e-9d3b-8c1a2e3f4d5b"
  },
  "message": "Parent changed successfully"
}
```

**Errors:** `404` when there is no task with that ID.

#### GET `/api/v1/tasks/:id/hierarchy`

Get a task with the progress of its subtasks.

**Path Parameters:**

- `id` (string, required): Task UUID

**Example Response:**

```json
{
  "success": true,
  "data": {
    "gorev": { "id": "550e8400-e29b-41d4-a716-446655440000", "title": "Login button not working" },
    "total_subtasks": 1,
    "completed_subtasks": 0,
    "in_progress_subtasks": 0,
    "pending_subtasks": 1,
    "progress_percentage": 0
  }
}
```

**Errors:** `404` when there is no task with that ID.

---

### Dependency Management

A link between two tasks says that the source task has to be done before the target task.
On these endpoints the task of the path is the target: it waits for the task of `kaynak_id`.

A link of type `related` or `iliskili` only says that the two tasks have to do with each
other, it holds nothing back. A link of any other type holds the target back: it cannot move
to `devam_ediyor` until the source is `tamamlandi`. `dependency_count`,
`uncompleted_dependency_count`, `dependent_on_this_count` and `bagimliliklar` are about these
links only.

A new link can be made with `depends_on`, `related`, `iliskili` or `blocker`, and with the
three types written before this model, `onceki`, `bagimli` and `blocks`. Any other type is
refused. A link the workspace holds already keeps following the rule above whatever its type,
even one the server does not know.

#### POST `/api/v1/tasks/:id/dependencies`

Make the task `:id` wait for the task `kaynak_id`.

**Path Parameters:**

- `id` (string, required): UUID of the task that waits

**Request Body:**

```json
{
  "kaynak_id": "550e8400-e29b-41d4-a716-446655440000",
  "baglanti_tipi": "depends_on"
}
```

`baglanti_tipi` is `depends_on` when left out.

**Example Response:** `201 Created`

```json
{ "success": true, "message": "Dependency added successfully" }
```

**Errors:** `400` when `kaynak_id` is missing, when `baglanti_tipi` is a type the server does
not know (the message names the type and the valid ones), when the task would wait for itself
or when the link would close a circle, in which no task could be started; `404` when one of
the tasks does not exist. A link the workspace holds already is left as it is.

#### GET `/api/v1/tasks/:id/dependencies`

List the dependencies of a task.

**Example Response:**

```json
{
  "success": true,
  "data": [
    {
      "source_id": "550e8400-e29b-41d4-a716-446655440000",
      "target_id": "d7f4e8b9-2a1c-4f5e-9d3b-8c1a2e3f4d5b",
      "connection_type": "onceki",
      "source_title": "Login button not working",
      "source_status": "tamamlandi",
      "target_title": "Session expires early",
      "target_status": "beklemede"
    }
  ]
}
```

#### DELETE `/api/v1/tasks/:id/dependencies/:dep_id`

Remove the dependency of the task `:id` on the task `:dep_id`.

**Path Parameters:**

- `id` (string, required): UUID of the dependent task
- `dep_id` (string, required): UUID of the task it depends on

**Example Response:**

```json
{ "success": true, "message": "Dependency removed successfully" }
```

**Errors:** `404` when a task does not exist or the dependency is not there.

---

### Active Project Management

#### GET `/api/v1/active-project`

Get the active project.

**Example Response (with active project):**

```json
{
  "success": true,
  "data": {
    "id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
    "name": "E-commerce Site",
    "definition": "Online shopping platform",
    "created_at": "2026-12-16T18:49:44+01:00",
    "updated_at": "2026-12-16T18:49:44+01:00",
    "task_count": 0
  }
}
```

**Example Response (no active project):**

```json
{ "success": true, "data": null, "message": "No active project set" }
```

#### DELETE `/api/v1/active-project`

Remove the active project setting.

**Example Response:**

```json
{ "success": true, "message": "Active project removed successfully" }
```

---

### Workspaces

#### POST `/api/v1/workspaces/register`

Register a workspace.

**Request Body:**

```json
{ "path": "/home/user/projects/shop", "name": "Shop" }
```

`path` is the directory of the workspace. It has to exist on this machine. `name` is
optional and defaults to the name of the directory.

**Example Response:**

```json
{
  "success": true,
  "workspace_id": "a381c414cbdb1a75",
  "workspace": {
    "id": "a381c414cbdb1a75",
    "name": "Shop",
    "path": "/home/user/projects/shop",
    "task_count": 0,
    "last_accessed": "2026-12-16T18:56:43+01:00",
    "created_at": "2026-12-16T18:56:43+01:00"
  }
}
```

**Errors:** `400` when the path is missing or is not a directory.

#### GET `/api/v1/workspaces`

List the registered workspaces in the order of their registration. The workspace the
server was started in is not among them until it is registered.

**Example Response:**

```json
{
  "success": true,
  "total": 1,
  "workspaces": [
    {
      "id": "a381c414cbdb1a75",
      "name": "Shop",
      "path": "/home/user/projects/shop",
      "task_count": 5,
      "last_accessed": "2026-12-16T18:56:43+01:00",
      "created_at": "2026-12-16T18:56:43+01:00"
    }
  ]
}
```

#### GET `/api/v1/workspaces/:id`

Get one workspace, as `workspace`.

**Errors:** `404` when there is no workspace with that ID.

#### DELETE `/api/v1/workspaces/:id`

Unregister a workspace. Its database stays on disk.

**Example Response:**

```json
{ "success": true, "message": "Workspace unregistered successfully" }
```

**Errors:** `404` when there is no workspace with that ID.

---

### Language Management

#### GET `/api/v1/language`

Get the language the MCP server answers in.

**Example Response:**

```json
{ "success": true, "language": "tr" }
```

#### POST `/api/v1/language`

Change that language.

**Request Body:**

```json
{ "language": "en" }
```

**Supported Languages:**

- `tr`: Turkish
- `en`: English

**Example Response:**

```json
{ "success": true, "language": "en", "message": "Language changed to en" }
```

**Errors:** `400` for any other language.

**Notes:**

- The language affects the responses of the MCP tools and the templates they offer.
- The Web UI syncs its language with this endpoint.
- The language is kept by the server process; a restart sets it back to `tr`.

---

### Export and Import

The defaults of both endpoints are those of the MCP tools `gorev_export` and
`gorev_import`. The paths belong to the machine of the server: `~` is the home directory
of its user, and a relative path is resolved against its working directory.

#### POST `/api/v1/export`

Write the data of the workspace to a file.

**Request Body:**

| Field                  | Type     | Default | Notes                                               |
|------------------------|----------|---------|-----------------------------------------------------|
| `output_path`          | string   |         | Required                                            |
| `format`               | string   | `json`  | `json` or `csv`                                     |
| `include_completed`    | boolean  | `true`  | Export the completed tasks too                      |
| `include_dependencies` | boolean  | `true`  | Export the dependencies between the exported tasks  |
| `include_templates`    | boolean  | `false` | Export the templates                                |
| `include_ai_context`   | boolean  | `false` | Export the AI context of the exported tasks         |
| `project_filter`       | string[] | all     | IDs of the projects to export                       |

**Example Response:**

```json
{
  "success": true,
  "message": "Export completed successfully",
  "data": {
    "path": "/home/user/gorev-backup.json",
    "format": "json",
    "tasks": 42,
    "projects": 3,
    "tags": 7,
    "templates": 0
  }
}
```

`tasks`, `projects`, `tags` and `templates` count what the file holds. The file has the
form that `gorev_export` writes, so `POST /api/v1/import` can read it back.

The file is written under a temporary name next to its path and put in place once it is
whole, so a failed export leaves the file that was there. The new file is readable by its
owner only. A CSV file has one row per task, with the columns `ID`, `Title`,
`Description`, `Status`, `Priority`, `Project`, `Created`, `Updated` and `Tags`: a text
with commas, quotes or line breaks is quoted as CSV asks, and the tags are separated by
`;`.

#### POST `/api/v1/import`

Read a file written by an export into the workspace.

**Request Body:**

| Field                 | Type    | Default | Notes                                                                  |
|-----------------------|---------|---------|------------------------------------------------------------------------|
| `file_path`           | string  |         | Required. The file must exist and hold JSON                           |
| `import_mode`         | string  | `merge` | `merge` is the only mode: an import never replaces the data            |
| `conflict_resolution` | string  | `skip`  | `skip`, `overwrite` or `prompt`, see below                             |
| `dry_run`             | boolean | `false` | Report what the file holds and what exists already, and change nothing |
| `preserve_ids`        | boolean | `false` | Keep the IDs of the file. Without it everything in the file gets new IDs |
| `project_mapping`     | object  |         | IDs of projects of the workspace, by the IDs the file uses for projects |

**Example Response:**

```json
{
  "success": true,
  "message": "Import completed successfully",
  "data": {
    "success": true,
    "total_tasks": 42,
    "total_projects": 3,
    "imported_tasks": 42,
    "imported_projects": 3,
    "imported_tags": 7,
    "imported_templates": 0,
    "conflicts": [],
    "errors": [],
    "warnings": []
  }
}
```

`total_tasks` and `total_projects` count what the file holds; the `imported_*` fields
count what was added to the workspace. A conflict is a project, a template or a task of
the file that exists in the workspace already:

```json
{ "type": "task", "existing": { "...": "..." }, "incoming": { "...": "..." }, "resolution": "skip" }
```

`skip` keeps what exists, and `overwrite` replaces it with the version of the file.
`prompt` does what `skip` does: nothing can answer a prompt while the request runs, so the
conflicts are left for the caller to resolve. `conflicts` lists every conflict with its
resolution, whatever the option.

A template is known by its alias and its language, so a file that holds the default
templates can be imported into a workspace that has them: they are not added twice.

The AI interactions of the file are added for the tasks the import creates, with their
timestamps. A task that exists already keeps its own, so that a file can be imported again.

The links of the file go through the checks of `POST /api/v1/tasks/:id/dependencies`: one
that would make a task wait for itself, or for a task that waits for it, is not imported
while the others are, and `warnings` names the ones that were not.

A dry run answers with the message `Dry run completed: nothing was imported`: the
`imported_*` counts are 0 and `conflicts` names what an import with the same options
would run into. An import that fails in part answers `500` with
`{ "error": true, "message": "...", "data": { "...": "..." } }`, where `data` is the
object above with `success` set to `false` and the errors listed.

Both endpoints answer `400` for what they cannot work with: a path that is missing, an
unknown format, mode or conflict resolution, a file that does not exist or is not JSON.

---

### MCP Bridge

#### POST `/api/v1/mcp/:tool`

Call an MCP tool over HTTP. The body holds the arguments of the tool. The tool runs on the workspace the
header names: each registered workspace has its own handlers, with its file watcher, from its registration to
the end of the server: they are closed when it is unregistered and when the server shuts down, with its
database. A request which names no registered workspace runs on the workspace of the server itself; the daemon
has none, and answers `404`.

```bash
curl -X POST http://localhost:5082/api/v1/mcp/gorev_listele \
  -H "Content-Type: application/json" \
  -H "X-Workspace-Id: a381c414cbdb1a75" \
  -d '{}'
```

**Example Response:** the result as the MCP server gives it

```json
{
  "content": [
    { "type": "text", "text": "## Özet Rapor\n\n**Toplam Proje:** 2\n**Toplam Görev:** 3\n..." }
  ]
}
```

**Errors:** `400` without the `X-Workspace-Id` header, `404` for a tool the server does
not know or, on the daemon, for a workspace that is not registered, `500` when the tool fails.

---

### Daemon Clients

An MCP client that connects to the daemon through its proxy registers itself, so that the
extension can tell whether the daemon may be stopped: with a client registered the daemon
stays. A registration lasts `ttl_seconds` (300 when left out) and a heartbeat makes it last
again. These four endpoints answer in English: they are what the proxy and the extension
say to each other.

#### GET `/api/v1/daemon/clients/count`

Say how many clients are registered.

```bash
curl http://localhost:5082/api/v1/daemon/clients/count
```

**Example Response:** `200 OK`

```json
{ "success": true, "client_count": 1 }
```

#### POST `/api/v1/daemon/clients/register`

Register a client.

```bash
curl -X POST http://localhost:5082/api/v1/daemon/clients/register \
  -H "Content-Type: application/json" \
  -d '{ "client_id": "claude-code-7f3a", "client_type": "claude-code",
        "workspace_id": "a381c414cbdb1a75", "ttl_seconds": 300 }'
```

- `client_id` (string, required): what tells the clients apart
- `client_type` (string, optional): `unknown` when left out
- `workspace_id` (string, optional)
- `ttl_seconds` (integer, optional): `300` when left out or not positive

**Example Response:** `200 OK`

```json
{ "success": true, "client_id": "claude-code-7f3a", "expires_at": 1795024800 }
```

**Errors:** `400` without `client_id`.

#### POST `/api/v1/daemon/clients/unregister`

Remove the registration of a client. The body holds its `client_id`.

**Example Response:** `200 OK`

```json
{ "success": true, "client_id": "claude-code-7f3a" }
```

**Errors:** `400` without `client_id`.

#### POST `/api/v1/daemon/heartbeat`

Make the registration of a client last `ttl_seconds` again, with the defaults of the
registration. The body holds `client_id` and `ttl_seconds`.

**Example Response:** `200 OK`

```json
{ "success": true, "client_id": "claude-code-7f3a" }
```

**Errors:** `400` without `client_id`.

---

## 🚨 Error Codes

| HTTP Status | Description                                                      |
|-------------|------------------------------------------------------------------|
| 200         | Success                                                          |
| 201         | Resource created                                                 |
| 204         | CORS preflight accepted                                          |
| 400         | The request cannot be served: a field is missing or has a wrong form |
| 404         | There is no resource with that ID, or no such route              |
| 405         | The route exists, but not for that method                        |
| 500         | The server failed                                                |
| 501         | Not implemented (`POST /api/v1/tasks`)                           |

### Common Error Responses

**400 Bad Request:**

```json
{ "error": true, "message": "due_date must be a date in the form 2006-01-02" }
```

What the client got wrong is answered this way too, with the message of the server in the
language of the request: a status or a priority a task cannot have, a date in another form, a
task that would start while it waits for one that is not completed, or a move that would close a
circle in the hierarchy:

```json
{ "error": true, "message": "failed to change parent for task abc123: circular dependency detected" }
```

**404 Not Found:**

```json
{ "error": true, "message": "task with ID abc123 not found" }
```

**404 Not Found (no such route):**

```json
{ "error": true, "message": "Cannot GET /api/v1/no-such-route" }
```

**500 Internal Server Error:**

```json
{ "error": true, "message": "failed to list tasks with filters map[]: database is locked" }
```

## 📊 Rate Limiting

There is no rate limiting: the API is meant for local use.

## 🔄 Pagination

`GET /api/v1/tasks` and `GET /api/v1/projects/:id/tasks` page their result when the
request asks for it:

```bash
# The first 10 tasks
curl "http://localhost:5082/api/v1/tasks?limit=10&offset=0"

# The next 10 tasks
curl "http://localhost:5082/api/v1/tasks?limit=10&offset=10"
```

- A request without `limit` and `offset` receives the whole list.
- `total` counts the tasks before paging, so it tells how many pages there are.
- A `limit` of 0 or less is ignored.

## 🧪 Testing the API

### Using cURL

```bash
# List tasks
curl http://localhost:5082/api/v1/tasks

# List the completed tasks
curl "http://localhost:5082/api/v1/tasks?status=tamamlandi"

# Get a task
curl http://localhost:5082/api/v1/tasks/550e8400-e29b-41d4-a716-446655440000

# Create a task from the research template, which asks for five values
curl -X POST http://localhost:5082/api/v1/tasks/from-template \
  -H "Content-Type: application/json" \
  -H "Accept-Language: en" \
  -d '{
    "template_id": "research",
    "values": {
      "topic": "Edge caching",
      "purpose": "Shorten the response time for reads",
      "questions": "Which CDN, what to invalidate, how long",
      "criteria": "A recommendation with numbers",
      "priority": "orta"
    },
    "proje_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
  }'

# Update a task
curl -X PUT http://localhost:5082/api/v1/tasks/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{"status": "tamamlandi"}'

# Delete a task
curl -X DELETE http://localhost:5082/api/v1/tasks/550e8400-e29b-41d4-a716-446655440000

# Change the language
curl -X POST http://localhost:5082/api/v1/language \
  -H "Content-Type: application/json" \
  -d '{"language": "en"}'
```

### Using HTTPie

```bash
# List tasks
http GET localhost:5082/api/v1/tasks

# Create a task from the research template
http POST localhost:5082/api/v1/tasks/from-template \
  template_id="research" \
  proje_id="6ba7b810-9dad-11d1-80b4-00c04fd430c8" \
  values:='{"topic":"Caching","purpose":"Faster reads","questions":"Which CDN","criteria":"Numbers","priority":"orta"}'

# Update a task
http PUT localhost:5082/api/v1/tasks/550e8400-e29b-41d4-a716-446655440000 \
  status="tamamlandi"
```

## 📚 SDK Support

### JavaScript/TypeScript

The Web UI includes an HTTP client, see `gorev-web/src/api/client.ts`. The VS Code
extension has its own, see `gorev-vscode/src/api/client.ts`; it sends the Turkish field
names.

### Go (Future)

Native Go client SDK planned for a later version.

## 🔮 Future Enhancements

- [ ] WebSocket support for real-time updates
- [ ] Bulk operations endpoint (`POST /api/v1/tasks/bulk`)
- [ ] Advanced filtering with query language
- [ ] File attachment support
- [ ] Audit log endpoint
- [ ] OpenAPI/Swagger specification
- [ ] GraphQL endpoint (alternative to REST)

## 🤝 Contributing

When adding or changing endpoints:

1. Follow RESTful conventions
2. Use the response format described above
3. Answer `404` for a resource that does not exist and `400` for a request that cannot
   be served
4. Document all parameters and responses here, with the answer of a running server
5. Extend `gorev-mcpserver/internal/api/server_contract_test.go`

---

**Questions?** Check the [main README](../../README.md) or open an issue on GitHub.
