# Interactive Demos and Examples

**Applies to:** v0.18.0 | **Last Updated:** December 18, 2026

Copy-paste-ready examples for common Gorev workflows, from the command line, through the MCP tools and
over the REST API. Every tool named here is one of the 27 the server registers; their parameters are in
the [MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md), and the routes in the
[REST API Reference](../api/rest-api-reference.md).

---

## Quick Start Demo

### 1. Install and Start

```bash
# Install the Gorev server (the npm package wraps the Go binary)
npm install -g @mehmetsenol/gorev-mcp-server

# Start the daemon in the background: the REST API and the Web UI on port 5082
npx @mehmetsenol/gorev-mcp-server daemon --detach
# Output: ✅ Daemon started in background

# Check that it runs
npx @mehmetsenol/gorev-mcp-server daemon-status
# Output: ✅ Daemon Status: RUNNING

# Initialize the workspace database (.gorev/gorev.db in the current directory)
npx @mehmetsenol/gorev-mcp-server init
# Output: Database initialized successfully: /home/user/project/.gorev/gorev.db
```

The command line below writes `gorev` for the binary; read `npx @mehmetsenol/gorev-mcp-server` when the
package is not installed globally.

### 2. Create a Project and a First Task

Tasks come from a template, and the template puts the task in the active project. So the first task
takes three calls:

```bash
# A project; the answer ends with its ID
gorev mcp call proje_olustur name="Mobile App v3.0" definition="Next generation mobile application"

# Make it the active project
gorev mcp call aktif_proje action=set project_id=6ba7b810-9dad-11d1-80b4-00c04fd430c8

# A task from the bug template; the fields are the ones the template asks for
gorev mcp call templateden_gorev_olustur template_id=bug 'values={
  "title": "Login button not responding",
  "description": "Users report that clicking the login button has no effect",
  "module": "auth",
  "environment": "production",
  "steps": "1. Open the login page 2. Enter email and password 3. Click the login button",
  "expected": "The user is taken to the home page",
  "actual": "Nothing happens",
  "priority": "yuksek",
  "tags": "bug,auth"
}'
```

`gorev template aliases` lists the aliases (`bug`, `feature`, `research` and the rest) and
`gorev template show bug` lists the fields of a template with the ones that are required.

### 3. List, Show, Update

```bash
# The tasks of the active project as a tree, the in-progress ones only
gorev mcp call gorev_listele status=devam_ediyor limit=10

# One task in full: its links, its subtasks, its tags
gorev mcp task-detail 550e8400-e29b-41d4-a716-446655440000

# Move it on, then fix a typo in its title
gorev mcp call gorev_guncelle id=550e8400-e29b-41d4-a716-446655440000 status=devam_ediyor
gorev mcp call gorev_duzenle id=550e8400-e29b-41d4-a716-446655440000 \
  title="Login button not responding on mobile Safari"

# Find it again later
gorev mcp call gorev_search mode=nlp 'query=high priority bugs'
gorev mcp call gorev_search mode=advanced 'filters={"durum":"devam_ediyor","oncelik":"yuksek"}'
```

A task is named by its full ID, or by its first eight characters when no other task shares them.

---

## MCP Tool Usage Examples

### Creating Tasks with Templates

**Scenario:** a bug report workflow.

```python
# Python MCP Client
async def report_bug(session, title, description, priority="yuksek"):
    result = await session.call_tool("templateden_gorev_olustur", {
        "template_id": "bug",
        "values": {
            "title": title,
            "description": description,
            "module": "auth",
            "environment": "production",
            "steps": "1. Open the login page 2. Enter credentials 3. Click login",
            "expected": "The user lands on the dashboard",
            "actual": "Nothing happens",
            "priority": priority,
            "tags": "bug,urgent,auth"
        }
    })
    return result
```

**Scenario:** a feature request workflow.

```typescript
// TypeScript MCP Client
async function createFeature(client: Client, name: string, description: string) {
  const result = await client.callTool({
    name: "templateden_gorev_olustur",
    arguments: {
      template_id: "feature",
      values: {
        title: name,
        description: description,
        purpose: "Send email when task status changes",
        users: "Every project member",
        criteria: "The mail names the task and its new status",
        priority: "orta"
      }
    }
  });
  return result.content[0].text; // names the title and the ID of the new task
}
```

The field names of a template are the same in every language; `template_listele` shows them with the
ones that are required.

### Task Hierarchies and Dependencies

**Scenario:** break a large feature into subtasks.

```bash
# 1. The parent task, from the feature template
PARENT_ID=550e8400-e29b-41d4-a716-446655440000

# 2. Three subtasks under it; each gets the project of its parent and starts as beklemede
gorev mcp call gorev_hierarchy action=create_subtask parent_id=$PARENT_ID \
  title="Login API endpoint" priority=yuksek
gorev mcp call gorev_hierarchy action=create_subtask parent_id=$PARENT_ID \
  title="Password hashing" priority=orta tags="auth,security"
gorev mcp call gorev_hierarchy action=create_subtask parent_id=$PARENT_ID \
  title="JWT token generation" priority=orta due_date=2026-12-31

# 3. The JWT task waits for the password hashing task: the source is done first.
#    The two IDs come from the answers of step 2.
gorev mcp call gorev_bagimlilik_ekle source_id=7c9e6679-7425-40de-944b-e07fc1f90ae7 \
  target_id=f3212585-220b-4a26-82f7-402aa64d9db6 connection_type=blocker

# 4. The hierarchy: the tasks above, the counts of the subtasks, the progress, the direct subtasks
gorev mcp call gorev_hierarchy action=show parent_id=$PARENT_ID

# 5. Move a subtask under another parent; an empty parent_id moves the task to the root
gorev mcp call gorev_hierarchy action=change_parent \
  task_id=f3212585-220b-4a26-82f7-402aa64d9db6 parent_id=7c9e6679-7425-40de-944b-e07fc1f90ae7
```

**MCP equivalent:**

```python
import re

UUID = re.compile(r"[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}")

def id_of(result):
    # The answer of a creation names the new task's ID last: "(ID: ...)" for a subtask,
    # "For details: gorev_detay id='...'" for a task from a template
    return UUID.findall(result.content[0].text)[-1]

async def create_auth_system(session):
    # Subtasks under the parent task; each answer names the ID of the new subtask
    subtasks = []
    for name in ["Login API endpoint", "Password hashing", "JWT token generation"]:
        sub = await session.call_tool("gorev_hierarchy", {
            "action": "create_subtask",
            "parent_id": "550e8400-e29b-41d4-a716-446655440000",
            "title": name,
            "priority": "orta"
        })
        subtasks.append(id_of(sub))

    # JWT generation waits for password hashing: the source is done first
    await session.call_tool("gorev_bagimlilik_ekle", {
        "source_id": subtasks[1],
        "target_id": subtasks[2],
        "connection_type": "depends_on"
    })
    return subtasks
```

A link holds its target back: it cannot move to `devam_ediyor` until the source is `tamamlandi`. A link of
type `related` only says that the two tasks have to do with each other.

### Bulk Operations

**Scenario:** raise the priority of every task about the API.

```typescript
// 1. Find the tasks
const search = await client.callTool({
  name: "gorev_search",
  arguments: { mode: "advanced", query: "API", filters: { durum: "devam_ediyor" } }
});

// 2. Raise their priority in one call
const result = await client.callTool({
  name: "gorev_bulk",
  arguments: {
    operation: "update",
    ids: ["550e8400-e29b-41d4-a716-446655440000", "7c9e6679-7425-40de-944b-e07fc1f90ae7"],
    data: { priority: "yuksek" }
  }
});

// 3. Or move them all to the next status, with a report first
const report = await client.callTool({
  name: "gorev_bulk",
  arguments: {
    operation: "transition",
    ids: ["550e8400-e29b-41d4-a716-446655440000"],
    data: { status: "tamamlandi", dry_run: true, check_dependencies: true }
  }
});
```

The answer says how many tasks were processed, how many succeeded, failed or got a warning, and the
reason of each failure.

### Keeping the Context

**Scenario:** an assistant that knows what it works on.

```python
# Start work
await session.call_tool("gorev_context", {
    "action": "set_active", "task_id": "550e8400-e29b-41d4-a716-446655440000"
})
# A beklemede task set active moves to devam_ediyor

# Later: what am I working on, and what else did I touch?
active = await session.call_tool("gorev_context", { "action": "get_active" })
recent = await session.call_tool("gorev_context", { "action": "recent", "limit": 5 })

# At the turn of a session: the active task, the next priorities, the blockers
summary = await session.call_tool("gorev_context", { "action": "summary" })
```

The [AI Context Management guide](../guides/features/ai-context-management.md) goes through the workflows.

---

## Real-World Workflows

### Workflow 1: Sprint Planning

```bash
#!/bin/bash
# sprint-planning.sh: a project for the sprint and its tasks

SPRINT_NAME="Sprint 23"
export GOREV_LANG=en

# 1. The project, and its ID from the answer
gorev mcp call proje_olustur name="$SPRINT_NAME" definition="Tasks of sprint 23"

# 2. Active project: the tasks that follow go there
gorev mcp call aktif_proje action=set project_id=6ba7b810-9dad-11d1-80b4-00c04fd430c8

# 3. A feature
gorev mcp call templateden_gorev_olustur template_id=feature 'values={
  "title": "Payment gateway integration",
  "description": "Accept cards and wallets at checkout",
  "purpose": "Let customers pay online",
  "users": "Every customer",
  "criteria": "A test payment goes through in the sandbox",
  "priority": "yuksek",
  "tags": "sprint-23,payments"
}'

# 4. A bug fix from the backlog
gorev mcp call templateden_gorev_olustur template_id=bug 'values={
  "title": "Memory leak in WebSocket connection",
  "description": "The connection keeps growing after every reconnect",
  "module": "realtime",
  "environment": "staging",
  "steps": "1. Connect 2. Reconnect ten times 3. Watch the memory",
  "expected": "The memory stays flat",
  "actual": "It grows by 1 MB per reconnect",
  "priority": "yuksek",
  "tags": "sprint-23"
}'

# 5. The sprint tasks
gorev mcp call gorev_listele tag=sprint-23
```

### Workflow 2: Daily Standup Report

```bash
#!/bin/bash
# standup-report.sh: what changed, what is in progress, what is blocked

echo "Daily Standup Report - $(date +%Y-%m-%d)"
echo ""
echo "Completed, newest first:"
gorev mcp call gorev_search mode=advanced \
  'filters={"durum":"tamamlandi"}' sort_by=updated sort_direction=desc max_results=5

echo ""
echo "In progress:"
gorev mcp call gorev_listele status=devam_ediyor

echo ""
echo "Blocked: beklemede tasks that wait for a task that is not done"
gorev mcp call gorev_context action=summary

echo ""
echo "Counts:"
gorev mcp call ozet_goster
```

### Workflow 3: Code Review Task from a Pull Request

```bash
#!/bin/bash
# create-review-task.sh: a review task for a GitHub PR

PR_NUMBER=$1
PR_TITLE=$(gh pr view "$PR_NUMBER" --json title -q .title)
PR_URL=$(gh pr view "$PR_NUMBER" --json url -q .url)
PR_AUTHOR=$(gh pr view "$PR_NUMBER" --json author -q .author.login)

# The values as a JSON object, built with jq so that the text of the PR is escaped right
VALUES=$(jq -n \
  --arg title "Review: $PR_TITLE" \
  --arg description "PR #$PR_NUMBER by @$PR_AUTHOR
$PR_URL

Review checklist:
- [ ] Code quality and style
- [ ] Test coverage
- [ ] Documentation updated
- [ ] Breaking changes documented
- [ ] Security considerations" \
  --arg users "The author and the reviewers" \
  '{title: $title, description: $description, purpose: "Merge the PR with confidence",
    users: $users, criteria: "Every item of the checklist is checked", priority: "orta"}')

gorev mcp call templateden_gorev_olustur template_id=feature "values=$VALUES"

echo "Review task created for PR #$PR_NUMBER"
```

---

## Claude Desktop Integration Examples

### Example 1: AI-Assisted Task Breakdown

**User prompt to Claude:**

> "I need to implement OAuth2 authentication. Break this down into subtasks."

**Claude's workflow:**

```python
# 1. The parent task
parent = await call_tool("templateden_gorev_olustur", {
    "template_id": "feature",
    "values": {
        "title": "OAuth2 Authentication",
        "description": "Implement the complete OAuth2 flow",
        "purpose": "Let users sign in with Google and GitHub",
        "users": "Every user of the app",
        "criteria": "The flow works for both providers",
        "priority": "yuksek"
    }
})

# 2. The subtasks, one call each
subtasks = [
    "OAuth2 provider configuration (Google, GitHub)",
    "Authorization endpoint implementation",
    "Token exchange endpoint",
    "User session management",
    "Token refresh mechanism",
    "Logout and token revocation"
]

parent_id = id_of(parent)  # the ID at the end of the answer, as above

for task in subtasks:
    await call_tool("gorev_hierarchy", {
        "action": "create_subtask",
        "parent_id": parent_id,
        "title": task,
        "priority": "orta"
    })

# 3. Show the tree to the user
hierarchy = await call_tool("gorev_hierarchy", {
    "action": "show", "parent_id": parent_id
})
```

### Example 2: Context-Aware Task Creation

**User prompt to Claude:**

> "I'm working on the login page. Create a task for adding 'forgot password' functionality."

**Claude's workflow:**

```python
# 1. The active project: the task goes there
active = await call_tool("aktif_proje", {"action": "get"})

# 2. Related tasks, to mention and maybe link
related = await call_tool("gorev_search", {
    "mode": "advanced", "query": "login", "filters": {"durum": "devam_ediyor"}
})

# 3. The task
task = await call_tool("templateden_gorev_olustur", {
    "template_id": "feature",
    "values": {
        "title": "Forgot password functionality",
        "description": (
            "Add a password reset flow:\n"
            "1. Email input form on login page\n"
            "2. Send reset token via email\n"
            "3. Token validation endpoint\n"
            "4. Password update form\n"
            "5. Success confirmation"
        ),
        "purpose": "Let users reset a forgotten password on their own",
        "users": "Every user who forgot the password",
        "criteria": "A user gets a mail and can set a new password",
        "priority": "orta"
    }
})
```

When a related task was found, Claude can link the two with `gorev_bagimlilik_ekle`, `connection_type`
`related`, which holds nothing back.

---

## VS Code Extension Examples

The extension talks to the REST API, not to the MCP tools, and offers the same data in a tree: tasks by
project and status, templates, a wizard that creates a task from a template, drag and drop between
statuses, bulk updates, export and import, and an AI panel for `gorev_ai`. It starts the server when
none runs, in the connection mode `gorev.connectionMode` names (`auto`, `local`, `docker` or `remote`).

An assistant that works inside VS Code uses the MCP server configured in `.vscode/mcp.json` the same way
as any other client; see the [MCP Configuration Examples](../guides/mcp-config-examples.md). The
[VS Code Extension Guide](../guides/user/vscode-extension.md) documents the extension itself.

---

## REST API Integration Examples

### cURL Examples

The base URL is `http://localhost:5082/api/v1`. Without an `X-Workspace-Id` header the server answers for
the workspace it was started in.

**List tasks with filters:**

```bash
curl "http://localhost:5082/api/v1/tasks?status=devam_ediyor&priority=yuksek&limit=10"
```

**Get one task:**

```bash
curl http://localhost:5082/api/v1/tasks/550e8400-e29b-41d4-a716-446655440000
```

**Create a task from a template** (`POST /api/v1/tasks` is not implemented and answers `501`):

```bash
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
    }
  }'
```

**Update a task** (only the fields of the request are changed):

```bash
curl -X PUT http://localhost:5082/api/v1/tasks/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{"status": "tamamlandi"}'
```

**Delete a task:**

```bash
curl -X DELETE http://localhost:5082/api/v1/tasks/550e8400-e29b-41d4-a716-446655440000
```

**Call an MCP tool over HTTP:**

```bash
curl -X POST http://localhost:5082/api/v1/mcp/gorev_listele \
  -H "Content-Type: application/json" \
  -H "X-Workspace-Id: a381c414cbdb1a75" \
  -d '{"status": "devam_ediyor"}'
```

### Postman Collection

Import this JSON into Postman for the main routes:

```json
{
  "info": {
    "name": "Gorev API Collection",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Health Check",
      "request": { "method": "GET", "header": [], "url": "{{base_url}}/api/v1/health" }
    },
    {
      "name": "List Tasks",
      "request": {
        "method": "GET",
        "header": [],
        "url": {
          "raw": "{{base_url}}/api/v1/tasks?limit=10",
          "host": ["{{base_url}}"],
          "path": ["api", "v1", "tasks"],
          "query": [
            { "key": "limit", "value": "10" },
            { "key": "status", "value": "devam_ediyor", "disabled": true },
            { "key": "priority", "value": "yuksek", "disabled": true }
          ]
        }
      }
    },
    {
      "name": "List Projects",
      "request": { "method": "GET", "header": [], "url": "{{base_url}}/api/v1/projects" }
    },
    {
      "name": "Create Project",
      "request": {
        "method": "POST",
        "header": [{ "key": "Content-Type", "value": "application/json" }],
        "body": { "mode": "raw", "raw": "{\"name\": \"Mobile App v3.0\"}" },
        "url": "{{base_url}}/api/v1/projects"
      }
    },
    {
      "name": "Workspace Summary",
      "request": { "method": "GET", "header": [], "url": "{{base_url}}/api/v1/summary" }
    }
  ],
  "variable": [
    { "key": "base_url", "value": "http://localhost:5082" }
  ]
}
```

---

## WebSocket Real-Time Updates Example

The server broadcasts every change to the clients connected to `/ws`, as one JSON object per event.

```javascript
// Connect to the WebSocket for real-time task updates
const ws = new WebSocket('ws://localhost:5082/ws');

ws.onopen = () => {
  console.log('Connected to the Gorev WebSocket');
};

ws.onmessage = (event) => {
  const update = JSON.parse(event.data);

  switch (update.type) {
    case 'task_created':
      console.log('New task:', update.data.title, update.data.status);
      refreshTaskList();
      break;

    case 'task_updated':
      console.log('Task updated:', update.entity_id);
      updateTaskInUI(update.entity_id);
      break;

    case 'task_deleted':
      console.log('Task deleted:', update.entity_id);
      removeTaskFromUI(update.entity_id);
      break;

    default:
      console.log('Event:', update.type, update.workspace_id);
  }
};

ws.onclose = () => {
  // Try again in five seconds
  setTimeout(connectWebSocket, 5000);
};
```

Every event carries `type`, `workspace_id` and `timestamp`; most carry `entity_id`, `entity_type` and
`action`, and a creation carries the task's `title`, `status` and `priority` in `data`. The types are
`task_created`, `task_updated`, `task_deleted`, `project_created`, `project_updated`,
`project_deleted`, `template_changed` and `workspace_sync`.

---

## Load Testing Examples

### Load Testing with k6

A read-only test against the list and the detail routes:

```javascript
// load-test.js: test the Gorev REST API
import http from 'k6/http';
import { check, sleep } from 'k6';

export let options = {
  stages: [
    { duration: '30s', target: 10 },   // Ramp up to 10 users
    { duration: '1m', target: 50 },    // Ramp up to 50 users
    { duration: '30s', target: 0 },    // Ramp down
  ],
};

const BASE = 'http://localhost:5082/api/v1';
const TASK_ID = '550e8400-e29b-41d4-a716-446655440000'; // a task of the workspace

export default function () {
  // List tasks
  let listRes = http.get(`${BASE}/tasks?limit=50`);
  check(listRes, {
    'list tasks status 200': (r) => r.status === 200,
    'list tasks has data': (r) => r.json('data') !== null,
  });

  // Get one task
  let getRes = http.get(`${BASE}/tasks/${TASK_ID}`);
  check(getRes, {
    'get task status 200': (r) => r.status === 200,
  });

  // The summary
  let summaryRes = http.get(`${BASE}/summary`);
  check(summaryRes, {
    'summary status 200': (r) => r.status === 200,
  });

  sleep(1);
}
```

**Run the load test:**

```bash
k6 run load-test.js
```

---

## Troubleshooting Examples

### Example 1: Daemon Not Starting

```bash
# Is a daemon running?
gorev daemon-status

# A lock file left by a crashed daemon gives way by itself: the next start replaces it.
# A daemon which runs keeps its lock file, and `gorev daemon --detach` names it instead of
# starting a second one
gorev daemon-status

# Run the daemon in the foreground to see its log (a detached daemon writes nothing)
gorev daemon --port 5082
```

### Example 2: Database Recovery

```bash
# Keep a copy of the database
cp .gorev/gorev.db .gorev/gorev.db.backup

# Check its integrity
sqlite3 .gorev/gorev.db "PRAGMA integrity_check;"

# When it is damaged: export what can be read, start a fresh database, import the file
gorev mcp call gorev_export output_path=tasks-backup.json include_templates=true
mv .gorev/gorev.db .gorev/gorev.db.broken
gorev init
gorev mcp call gorev_import file_path=tasks-backup.json dry_run=true   # look first
gorev mcp call gorev_import file_path=tasks-backup.json
```

`gorev_export` reads the database the command finds through `GOREV_DB_PATH` or the lookup from the
current directory; run it from the workspace.

### Example 3: MCP Connection Issues

```python
# Debug an MCP connection with verbose logging
import asyncio
import logging
from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client

logging.basicConfig(level=logging.DEBUG)

async def main():
    server_params = StdioServerParameters(
        command="npx",
        args=["-y", "@mehmetsenol/gorev-mcp-server@latest", "mcp-proxy"],
    )
    async with stdio_client(server_params) as (read, write):
        async with ClientSession(read, write) as session:
            await asyncio.wait_for(session.initialize(), timeout=10.0)
            print("MCP session initialized")

            tools = await session.list_tools()
            print(f"Available tools: {len(tools.tools)}")  # 27
            for tool in tools.tools:
                print(f"  {tool.name}")

asyncio.run(main())
```

The count should be 27. When it is lower, the client's configuration limits the tools; when the session
does not initialize, the daemon is not reachable: check `gorev daemon-status`.

---

## See Also

- [MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md): the 27 tools with their parameters
- [REST API Reference](../api/rest-api-reference.md): the 37 routes with their JSON
- [API Reference](../api/reference.md): data models, command line, configuration, database
- [MCP Configuration Examples](../guides/mcp-config-examples.md): connecting a client
- [Daemon Architecture](../architecture/daemon-architecture.md): lock file, proxy, clients
- [AI Context Management Guide](../guides/features/ai-context-management.md): the context tool
