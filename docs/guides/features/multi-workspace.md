# Multi-Workspace Support

> **Version**: This documentation is valid for v0.18.0
> **Last Updated**: December 23, 2026

Gorev keeps its tasks in SQLite. One installation can serve several projects as **workspaces**: in local mode each
project has its own `.gorev/gorev.db`, while in centralized mode all workspaces share one database and rows carry a
`workspace_id`. There is no global registry file for workspaces: a running daemon keeps the workspaces its clients
register in memory until it stops.

## How a workspace database is found

A workspace is a project directory whose tasks live in `.gorev/gorev.db` (SQLite also creates `gorev.db-wal` and
`gorev.db-shm` while the file is open). Initialize the project first:

```bash
cd /path/to/app-a
gorev init
```

The command writes its result to standard output (the v0.18.0 build also writes migration `DEBUG` lines to standard
error):

```text
Database initialized successfully: /path/to/app-a/.gorev/gorev.db
```

The database is created with the schema and the built-in templates. A second `gorev init` fails:

```text
Error: database already exists: /path/to/app-a/.gorev/gorev.db
```

`gorev init --global` creates `~/.gorev/gorev.db` instead:

```text
Database initialized successfully: /home/user/.gorev/gorev.db
```

With `GOREV_DB_PATH` set, both `gorev init` and `gorev init --global` initialize that path instead of `.gorev/` or
the home directory; a relative path is resolved against the current directory. `gorev init` also refuses a path
whose database already exists.

### Resolution order

The commands that open a database themselves (`gorev serve`, `gorev mcp ...`, `gorev template ...`) resolve the
path in this order (`gorev-mcpserver/cmd/gorev/main.go`, `getDatabasePath`):

1. `GOREV_DB_PATH`, if set. A relative path is joined to the current working directory, and the parent directory is
   created if it does not exist.
2. `.gorev/gorev.db` in the current working directory, then in its first, second and third parent directory (the
   first existing file wins). A directory four or more levels below the project root does not find it.
3. `~/.gorev/gorev.db`, if it exists.
4. An existing `gorev.db` next to the executable (or its parent directories, or a nearby `gorev-mcpserver`
   directory) or under `GOREV_ROOT`. If none exists, a new database is created under `GOREV_ROOT`, in a
   source-tree root that contains `internal/veri/migrations`, or finally as `gorev.db` in the current working
   directory.

`gorev mcp --debug list-tasks` prints the file chosen to standard error:

```text
Debug: Using database: /path/to/app-a/.gorev/gorev.db
```

The parent search stops after three levels. Run from `app-a/a/b/c`, the workspace database is found; run from
`app-a/a/b/c/d`, the command opens `~/.gorev/gorev.db` instead:

```text
$ cd /path/to/app-a/a/b/c && gorev mcp --debug list-tasks 2>&1 | grep "Using database"
Debug: Using database: /path/to/app-a/.gorev/gorev.db
$ cd /path/to/app-a/a/b/c/d && gorev mcp --debug list-tasks 2>&1 | grep "Using database"
Debug: Using database: /home/user/.gorev/gorev.db
```

`--db-path` selects the centralized database for `gorev daemon`. In v0.18.0 `gorev serve --db-path ...` has no
effect: `serve` still resolves the file by the order above and logs it. From a start-up log:

```text
$ gorev serve --mode centralized --db-path /tmp/central.db
🚀 Starting Gorev Server (mode: centralized)...
Using database: /path/to/app-a/.gorev/gorev.db
```

The `/tmp/central.db` file is not created.

## Local and centralized modes

`gorev daemon` and `gorev serve` take `--mode local|centralized`; `GOREV_MODE` sets the default when the flag is
omitted. Local is the default.

### Local mode

Each workspace keeps its own database, `<project>/.gorev/gorev.db`. The daemon opens or creates that file when a
client registers a workspace path; `gorev serve` opens the file found by the resolution order above. No row is
filtered by workspace ID: the database file itself separates projects.

In the daemon a workspace ID is the SHA-256 of the absolute workspace path; the first 8 bytes (16 hexadecimal
characters) are used. The workspace name is the last path element unless the client sends a name.

### Centralized mode

All workspaces share one database file. For `gorev daemon` that is `--db-path`, else `GOREV_DB_PATH`, else
`/data/gorev.db`. For `gorev serve --mode centralized` it is the file resolved by the rules above (`--db-path` is
ignored there), and `GOREV_WORKSPACE_ID` names the workspace the server reads and writes, defaulting to `default`:

```text
$ GOREV_WORKSPACE_ID=alpha gorev serve --mode centralized
🚀 Starting Gorev Server (mode: centralized)...
Using database: /path/to/app-a/.gorev/gorev.db
📦 Centralized mode: using workspace_id=alpha
```

`GOREV_WORKSPACE_ID` is not read by the daemon. A registration in centralized mode uses the `workspace_id` sent by
the client when it is not empty; otherwise it hashes the `path` as in local mode; if only a `name` is given, the
name itself becomes the workspace ID.

The daemon in v0.18.0 only runs migrations when it finds the migration files. Started outside a Gorev source tree
it logs `Found 0 migration files` and creates a database with no tables. Initialize the shared file before the
daemon opens it (the same applies to a new project in local mode):

```bash
GOREV_DB_PATH=/path/to/central.db gorev init
gorev daemon --mode centralized --db-path /path/to/central.db
```

#### Which records are scoped by `workspace_id`

Migration `000013` adds `workspace_id` to `gorevler`, `projeler`, `baglantilar`, `etiketler`,
`gorev_templateleri`, `ai_interactions`, `ai_context`, `aktif_proje`, `filter_profiles` and `search_history`;
migration `000014` adds it to `ai_providers` and `ai_operations`. In v0.18.0:

- Tasks and projects created through a workspace manager store its workspace ID.
- Reads filtered by workspace ID are the task list (`gorev_listele`, `GET /api/v1/tasks`), filter profiles and
  search history.
- Other reads are not filtered: `proje_listele` lists every project in the shared database, `gorev_detay` finds a
  task by ID from any workspace, and project task lists, subtasks, dependencies, templates and the active project
  use the shared database as well.

For example, `gorev serve --mode centralized` with `GOREV_WORKSPACE_ID=alpha` on `app-a`'s database (its tasks and
project are stored under `default`) answered the task list with no tasks, but returned a task fetched by ID and the
project from another workspace:

```text
GET /api/v1/tasks                      -> {"data":[],"success":true,"total":0}
GET /api/v1/tasks/8cfcbb55-...         -> the task "Login page" from app-a
GET /api/v1/projects                   -> Website returned (task_count: 2)
```

With a centralized daemon and two registered workspaces (from a pre-initialized shared database), a task created
from the first workspace's proxy was listed by that workspace, while the second workspace's task list said
`No tasks found in Central Project project yet.` Its `proje_listele` still showed `Central Project`, and
`gorev_detay` returned the task created by the first workspace.

## One daemon for several clients

Start the daemon in the foreground, or detach it:

```bash
gorev daemon
gorev daemon --detach --port 5082
```

A detached daemon prints:

```text
✅ Daemon started in background
📋 PID: 1988894
🔗 URL: http://localhost:5082
📦 Mode: local
💾 Lock file: /home/user/.gorev-daemon/.lock
Use 'curl http://localhost:5082/api/health' to check status
```

The daemon writes its lock file to `~/.gorev-daemon/.lock` (`/tmp/.gorev-daemon/.lock` when no home directory is
available). It holds the PID, port, start time, URL and version:

```json
{
  "pid": 1984042,
  "port": "5082",
  "start_time": "2026-12-23T06:05:51.778789458+01:00",
  "daemon_url": "http://localhost:5082",
  "version": "v0.18.0"
}
```

`gorev daemon-status` reads the lock file and checks the process and `/api/health`:

```text
✅ Daemon Status: RUNNING
   PID: 1984042
   URL: http://localhost:5082
   Port: 5082
   Version: v0.18.0
   Started: 2026-12-23T06:05:51+01:00
   Uptime: 2s
   Lock file: /home/user/.gorev-daemon/.lock
```

When no daemon runs it prints:

```text
❌ Daemon Status: NOT RUNNING
   Reason: failed to read the lock file: lock file not found
```

`gorev daemon-stop` reads the PID from the lock file, sends SIGTERM and waits for the process to end (killing it
after 30 seconds). A lock file left by a daemon which is gone is removed by `gorev daemon-status`.

The registered workspace list lives in the daemon's memory only: after the daemon stops and starts again,
`GET /api/v1/workspaces` returns `{"success":true,"total":0,"workspaces":[]}` until clients register again. Each
`gorev mcp-proxy` instance registers its own workspace when it starts, so several MCP clients can share one daemon
while working on different workspaces.

### MCP client configuration

Point an MCP client at `gorev mcp-proxy` instead of `gorev serve` to share the daemon. A configuration for the
local binary is:

```json
{
  "mcpServers": {
    "gorev": {
      "command": "/usr/local/bin/gorev",
      "args": ["mcp-proxy"],
      "env": {"GOREV_LANG": "en"}
    }
  }
}
```

The npx form from `gorev mcp-proxy --help` is:

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": ["-y", "@mehmetsenol/gorev-mcp-server", "mcp-proxy"],
      "env": {"GOREV_LANG": "en"}
    }
  }
}
```

What the proxy does (`gorev-mcpserver/cmd/gorev/mcp_proxy.go`):

1. It finds or starts the daemon. If the lock file points to a healthy daemon it uses it. Otherwise
   `GOREV_MCP_CONNECTION_MODE` selects `auto` (default), `local`, `docker` or `remote`. `auto` uses remote when
   `GOREV_API_HOST` is set to something other than `localhost`, tries Docker when `docker-compose` and
   `./docker-compose.yml` exist, and otherwise falls back to local. Local mode starts
   `gorev daemon --detach --port $GOREV_API_PORT` using `gorev` from `PATH` or `GOREV_SERVER_PATH`. Remote mode
   uses `GOREV_API_HOST` and `GOREV_API_PORT`.
2. From its working directory it walks up until it finds a `.gorev` directory (at any depth); if none is found, it
   uses the home directory. It does not read `GOREV_DB_PATH`.
3. It registers `{path, name}` with `POST /api/v1/workspaces/register` and receives the workspace ID.
4. It forwards stdio JSON-RPC messages (`initialize`, `tools/list`, `tools/call`, ...) to the daemon's
   `/api/v1/mcp/*` endpoints with the headers `X-Workspace-Id`, `X-Workspace-Path` and `X-Workspace-Name`.

A proxy session started from `app-a` with `--debug` logged:

```text
[MCP Proxy] Workspace path: /path/to/app-a
[MCP Proxy] Workspace registered:
[MCP Proxy] Starting proxy for workspace: app-a (95af39afc6e67686)
[MCP Proxy] Client registered: client-...
[MCP Proxy] Forwarding initialize to /api/v1/mcp/initialize (id=1)
[MCP Proxy] Forwarding tools/list to /api/v1/mcp/tools/list (id=2)
[MCP Proxy] Forwarding tools/call to /api/v1/mcp/tools/call (id=3)
```

It returned 27 tools for `tools/list` and, for `tools/call` of `gorev_listele`, the two tasks of `app-a` (trimmed):

```text
Tasks (2)
Project: Website

[⏳] 🐛 [web] Broken link (O)
...
```

Started outside any workspace (no `.gorev` above the current directory), the same proxy logged
`[MCP Proxy] Workspace path: /home/user` and registered the home directory as workspace `home`, which opened
`~/.gorev/gorev.db`.

## REST API and Web UI

The API listens under `http://localhost:<port>/api/v1` (health at `/api/health`). The workspace routes are:

- `POST /api/v1/workspaces/register` registers a workspace. Body: `path` (required in local mode; must be an
  existing directory), optional `name`, optional `workspace_id` (centralized mode). In local mode the ID is derived
  from the path. A response (trimmed):

```json
{
  "success": true,
  "workspace_id": "95af39afc6e67686",
  "workspace": {
    "id": "95af39afc6e67686",
    "name": "app-a",
    "path": "/path/to/app-a",
    "task_count": 2,
    "last_accessed": "2026-12-23T06:06:02.859748897+01:00",
    "created_at": "2026-12-23T06:06:02.859748817+01:00"
  }
}
```

- `GET /api/v1/workspaces` lists the registered workspaces:
  `{"success":true,"total":2,"workspaces":[...]}`.
- `GET /api/v1/workspaces/:id` returns one workspace.
- `DELETE /api/v1/workspaces/:id` removes it from the running daemon and closes its connection:
  `{"message":"Workspace unregistered successfully","success":true}`. The `.gorev/gorev.db` file is not deleted.

There is no route that returns an "active workspace". A request chooses its workspace with the headers
`X-Workspace-Id`, `X-Workspace-Path` and `X-Workspace-Name`; the middleware looks the ID up in the manager and
attaches the workspace's manager to that request. (`/api/v1/active-project` is the active *project* inside the
selected workspace, not the workspace.) `GET /api/health` returns the daemon status and version.

The Web UI is served at `/` by the same process. Its header has a workspace switcher next to the language
switcher. It loads `GET /api/v1/workspaces` and shows each workspace's name, path and task count. Selecting one:

- sets the `X-Workspace-Id`, `X-Workspace-Path` and `X-Workspace-Name` headers on every API request;
- reloads tasks, projects and templates for that workspace;
- stores the choice in browser `localStorage` under `gorev:selected-workspace` (the first workspace is selected
  when nothing is stored; the switcher has a refresh button).

The Web UI does not register workspaces. Until a client (`mcp-proxy`, the VS Code extension or a direct
`POST /api/v1/workspaces/register`) registers one, `/api/v1/workspaces` is empty and the UI shows this error:

```text
No workspaces registered. Please use VS Code extension or MCP client to register a workspace.
```

There is no `?workspace=` URL parameter.

## VS Code extension

The extension uses one workspace per window: on activation `UnifiedServerManager` takes
`vscode.workspace.workspaceFolders[0]` and registers that first folder with the daemon. In a multi-root window the
other folders are ignored.

The settings involved (from `gorev-vscode/package.json`):

- `gorev.connectionMode` (default `auto`): `auto`, `local` (the binary named by `gorev.serverPath`), `docker`
  (the command `docker-compose` with the compose file named by `gorev.serverPath`, else `./docker-compose.yml`)
  or `remote` (using `gorev.serverUrl`, `gorev.apiHost`, `gorev.apiPort`).
- `gorev.workspaceId` (default empty): the ID of the workspace. On the first connection the extension registers the
  folder (`path`, `name`, `workspace_id: ""`), receives the server-generated ID and stores it in the workspace
  settings (`.vscode/settings.json`). On later connections it sends that saved ID.
- `gorev.apiHost` (`localhost`), `gorev.apiPort` (`5082`) and `gorev.serverUrl` (overrides host and port when set)
  choose the API server.

After registration the extension sends the workspace headers on its API requests and opens a WebSocket for the
workspace. It does not run `gorev init`: initialize the project first, as in the first section.

In centralized mode, setting the same `gorev.workspaceId` manually in several windows or machines makes them
share the same `workspace_id` in the shared database. In local mode the server derives the ID from the folder path;
the ID generated on the first connection is already that value.

## Moving data between workspaces

The MCP server registers `gorev_export` and `gorev_import`. From a shell, call them through `gorev mcp call`, which
opens the workspace database by the rules of the first section.

### Export

```bash
cd /path/to/app-a
gorev mcp call gorev_export output_path=/path/to/app-a-export.json
```

The tool writes the tasks, projects, tags, tag links and dependencies to the file and answers:

```text
✅ Export successful!

📄 **json format**: /path/to/app-a-export.json
📊 **Statistics**:
- Tasks: 2
- Projects: 1
- Tags: 3
- Templates: 0
```

Options, described under `gorev_export` in the [MCP Tools Reference](../../api/MCP_TOOLS_REFERENCE.md):
`format` (`json` or `csv`, default `json`; only JSON is read by `gorev_import`), `include_completed` (default true),
`include_dependencies` (default true), `include_templates` and `include_ai_context` (default false; JSON only),
`project_filter` (an array of project IDs) and `date_range` (`{"from","to"}` RFC 3339). The file is written under a
temporary name next to the target and renamed into place; a failed export leaves an existing file intact.

To export one project, get its ID with `gorev mcp projects` and pass the array as JSON:

```bash
gorev mcp call gorev_export output_path=/path/to/legacy-project.json \
  project_filter='["77cca638-..."]'
```

That answered with `Tasks: 1`, `Projects: 1`, `Tags: 1`, `Templates: 0`.

### Import

Initialize the destination workspace (if it does not exist), then import:

```bash
cd /path/to/app-b
gorev init
gorev mcp call gorev_import file_path=/path/to/app-a-export.json dry_run=true
gorev mcp call gorev_import file_path=/path/to/app-a-export.json
```

The dry run reports the file without changing the workspace:

```text
🔍 **Dry run analysis results**

📊 **Statistics**
- Tasks in the file: 2
- Projects in the file: 1
```

The import answers:

```text
✅ **Import completed successfully**

📊 **Statistics**
- Imported tasks: 2
- Imported projects: 1
- Imported tags: 3
- Imported templates: 0
```

`import_mode` accepts only `merge`. `preserve_ids` defaults to `false`: records get new IDs on each import, so
importing the same file twice creates a second copy of every task and project. With `preserve_ids=true` the IDs of
the file are kept, and records whose ID (or template alias and language) exists in the workspace are conflicts;
`conflict_resolution` is `skip` by default (`prompt` behaves the same: keep what exists) or `overwrite`:

```text
$ gorev mcp call gorev_import file_path=/path/to/app-a-export.json preserve_ids=true
✅ **Import completed successfully**

📊 **Statistics**
- Imported tasks: 0
- Imported projects: 0
- Imported tags: 3
- Imported templates: 0

⚠️ **Conflicts (3)**
- Project resolution: skip
- Task resolution: skip
- Task resolution: skip
```

`project_mapping` maps project IDs in the file to project IDs of the destination workspace; tasks of a mapped
project go to the mapped project. `dry_run=true` with conflicts lists each conflict and its resolution without
importing.

### Moving from one global database

Older setups kept all tasks in `~/.gorev/gorev.db`. v0.18.0 does not split or migrate that file automatically; it
only finds it as a fallback (see the resolution order). To give each project its own workspace, back up the old
database (`cp ~/.gorev/gorev.db ~/gorev.db.backup`) and initialize each project with `gorev init`. Then export from
the old database, pointing `GOREV_DB_PATH` at it so the command does not pick a project database:

```bash
GOREV_DB_PATH=~/.gorev/gorev.db gorev mcp call gorev_export \
  output_path=$HOME/legacy-export.json
```

The answer is the one of [Export](#export). Import the file in a project:

```bash
cd /path/to/app-a
gorev mcp call gorev_import file_path=$HOME/legacy-export.json
```

It printed `Imported tasks: 1`, `Imported projects: 1`, `Imported tags: 1` and `Imported templates: 0` in the new
workspace.

To keep the tasks of one project only, export with `project_filter`: the IDs of the projects come from
`GOREV_DB_PATH=~/.gorev/gorev.db gorev mcp projects`. Then import that file.

The old `~/.gorev/gorev.db` is left untouched. Without any `.gorev` above its working directory an MCP proxy
registers the home directory as workspace `home`, which opens that old file; deleting it is optional once the
tasks live in project workspaces.

## Troubleshooting

### A task is missing from the list

Run the command with `--debug` to see which database was opened. From a directory outside any workspace, the
command falls back to `~/.gorev/gorev.db` and shows its tasks; with `GOREV_DB_PATH` exported, it opens that file:

```text
$ cd /path/to/empty
$ gorev mcp --debug list-tasks 2>&1 | grep "Using database"
Debug: Using database: /home/user/.gorev/gorev.db
$ GOREV_DB_PATH=/path/to/app-b/.gorev/gorev.db gorev mcp --debug list-tasks
Debug: Using database: /path/to/app-b/.gorev/gorev.db
```

[Resolution order](#resolution-order) says when. Run the command in the project directory, and check that the
variable is not set for the process of the MCP client.

### A task ID is not found

In local mode each workspace is a separate database. Asking for a task that exists only in `app-a` from `app-b`
fails:

```text
$ cd /path/to/app-b
$ gorev mcp task-detail 9bc8f54f-9b8d-4125-afd6-9bb1b518bf09
Error: task not found: 9bc8f54f-9b8d-4125-afd6-9bb1b518bf09
```

The same happens through an MCP client connected to another workspace. Check the `mcp-proxy --debug` line
`[MCP Proxy] Workspace path:`: when it shows `/home/user`, the client was started outside a directory with `.gorev`
above it.

### The Web UI says no workspaces are registered

The Web UI reads `GET /api/v1/workspaces` and does not register workspaces itself. If no client has registered one
with the daemon, the endpoint returns:

```json
{"success":true,"total":0,"workspaces":[]}
```

Start a `gorev mcp-proxy` client in a project or connect the VS Code extension, then use the refresh button in the
switcher. A `gorev serve` process does not register a workspace either, so the same message appears there until a
call to `POST /api/v1/workspaces/register` registers one.

### `no such table: gorevler` (or missing templates) in a daemon workspace

A workspace registered with the daemon must already have a database created by `gorev init`. In v0.18.0 a daemon
started outside a directory with `internal/veri/migrations` cannot run migrations and creates an empty
`.gorev/gorev.db` for a new workspace; tools then answer with the error:

```text
failed to list task: SQL logic error: no such table: gorevler (1)
```

Initialize the project before connecting. If an empty `.gorev/gorev.db` already exists, `gorev init` refuses it
("database already exists"); remove the empty `.gorev/gorev.db*` files (only when they hold no data) and run
`gorev init`.
