# Quick Start Guide

> **Version**: This documentation is valid for v0.19.0
> **Last Updated**: December 23, 2026
> **Est. Time**: 10 minutes

Get up and running with Gorev in minutes!

---

## What is Gorev

Gorev is a task management server for AI assistants over the Model Context Protocol (MCP). It combines:

- **MCP Server**: 27 tools in four categories: 11 core tools (tasks, templates, projects and dependencies),
  7 unified tools (active project, bulk operations, hierarchy, filter profiles, IDE, AI context and search),
  4 file watcher tools and 5 special tools (summary, suggestions, export, import and AI).
- **AI integration**: the `gorev_ai` tool works with OpenRouter or Anannas, configured per project, for chat,
  suggestions, project analysis, task decomposition, search, estimates and status.
- **Embedded Web UI**: served by the binary at http://localhost:5082.
- **REST API**: served under http://localhost:5082/api/v1.
- **VS Code Extension**: tree views for tasks, projects and templates, an AI panel and four connection modes
  (`auto`, `local`, `docker`, `remote`).
- **Templates**: nine built-in templates in Turkish and in English, with the aliases `bug`, `bug2`, `debt`,
  `feature`, `performance`, `refactor`, `research`, `security` and `spike`.
- **Workspaces**: each workspace keeps its tasks in `.gorev/gorev.db`, with projects, subtasks, dependencies,
  tags, search, filter profiles, file watching, and JSON and CSV export and import.

---

## Installation (2 minutes)

### Option 1: npm package (Recommended)

The npm package downloads the release binary for your platform. With no command it runs `serve`; any other word
after it is passed to the binary as a command.

```bash
# Run without installing it: the version, then the server
npx -y @mehmetsenol/gorev-mcp-server@latest version
npx -y @mehmetsenol/gorev-mcp-server@latest

# Or install it globally; the command is gorev-mcp
npm install -g @mehmetsenol/gorev-mcp-server
gorev-mcp version
gorev-mcp
```

Other commands of the binary work the same way:

```bash
npx -y @mehmetsenol/gorev-mcp-server init
npx -y @mehmetsenol/gorev-mcp-server template list
```

### Option 2: Release binary

**Linux/macOS**:

```bash
curl -fsSL https://raw.githubusercontent.com/msenol/Gorev/main/install.sh | bash
```

**Windows (PowerShell)**:

```powershell
irm https://raw.githubusercontent.com/msenol/Gorev/main/install.ps1 | iex
```

The scripts install the latest release, on Linux and macOS for amd64 and ARM64, on Windows for amd64. The
[Installation Guide](installation.md) has the other ways: a release binary by hand, Docker, VS Code.

Verify the installation with:

```bash
gorev version
gorev help
```

In the examples below, use `gorev` for a binary installation. With the npm package, write
`npx -y @mehmetsenol/gorev-mcp-server` in its place; a global npm installation provides `gorev-mcp`.

For platform-specific steps, Docker notes and the full environment variable list, see the
[Installation Guide](installation.md).

---

## First Steps (3 minutes)

### 1. Initialize the workspace

```bash
cd /path/to/your/project
gorev init
```

**Output** (stdout):

```text
Database initialized successfully: /path/to/your/project/.gorev/gorev.db
```

`gorev init --global` creates the global database at `~/.gorev/gorev.db` (`%USERPROFILE%\.gorev\gorev.db` on
Windows) instead. A second `gorev init` on the same workspace fails with `database already exists`.

### 2. Start the server

```bash
gorev serve
```

**Output** (trimmed; the server logs to stderr):

```text
🚀 Starting Gorev Server (mode: local)...
Using database: /path/to/your/project/.gorev/gorev.db
🚀 Unified Gorev Server started:
📱 Web UI: http://localhost:5082
🔧 API: http://localhost:5082/api/v1
🔗 MCP: stdio (for AI assistants)
```

The server keeps running in the foreground; press Ctrl+C to stop it. The Web UI and the REST API listen on port
5082 by default. Set `GOREV_API_PORT` or pass `--api-port 5083` to change the port; `--no-api` runs only the stdio
MCP server, and `--debug` adds debug logging to stderr.

### 3. Open the Web UI

Open **http://localhost:5082** in a browser.

The Web UI lists the workspaces registered with the server; a plain `gorev serve` starts with none registered.
The VS Code extension and `gorev mcp-proxy` register the workspace they open. To register a workspace by hand,
call the REST API once and reload the page:

```bash
curl -X POST http://localhost:5082/api/v1/workspaces/register \
  -H 'Content-Type: application/json' \
  -d '{"path":"/path/to/your/project","name":"my-project"}'
```

Then you will see:

- the workspace switcher in the top-right corner of the header
- the project sidebar on the left (`Projeler`, projects), with `Tüm Projeler` (all projects) and your projects
- the `Şablonlar` (templates) list with a + button to create a task
- the task list in the center, grouped by `Beklemede` (pending), `Devam Ediyor` (in progress) and `Tamamlandı`
  (completed)

If the page says `No workspaces registered. Please use VS Code extension or MCP client to register a workspace.`,
no workspace has been registered yet. The Web UI shows many labels in Turkish; the language selector in the
header switches the labels it translates.

---

## Create Your First Task (2 minutes)

A task is always created from a template and belongs to a project. `gorev mcp create-task` creates the task in the
active project; the Web UI adds it to the project selected in the sidebar.

### Via the Web UI

1. If there is no project yet, create and activate one from the terminal (see [Common Tasks](#common-tasks)) or
   ask the AI assistant.
2. Select the project (for example `Backend API`) in the sidebar or on the project cards.
3. Click the + button next to `Şablonlar` (templates) in the sidebar; clicking a template opens the same dialog.
4. In the `Yeni Görev Oluştur` (create new task) dialog, select the `Bug Report` template (alias `bug`; shown as
   `Bug Raporu` in Turkish).
5. Fill in the fields; required fields are marked with `*`:
   - `title`: `Fix login button`
   - `description`: `Users report that the login button does not respond`
   - `module`: `auth`
   - `environment`: `production` (select)
   - `steps`: `1. Open the login page 2. Enter email and password 3. Click the login button`
   - `expected`: `The user is taken to the home page`
   - `actual`: `Nothing happens`
   - `priority`: `yuksek` (select)
6. Click `Görev Oluştur` (create task).

The task appears in the list under `⏳ Beklemede` (pending).

### Via the terminal

Create a project, make it the active project (the ID is in the output of the first command), then create the task.
The `--title`, `--description` and `--priority` flags fill fields of those names; repeat `--value name=value` for the
other fields:

```bash
gorev mcp call proje_olustur name="Backend API"
gorev mcp call aktif_proje action=set project_id=<PROJECT_ID>
gorev mcp create-task --template=bug \
  --title="Fix login button" \
  --description="Users report that the login button does not respond" \
  --priority=yuksek \
  --value module=auth \
  --value environment=production \
  --value steps="1. Open the login page 2. Enter email and password 3. Click the login button" \
  --value expected="The user is taken to the home page" \
  --value actual="Nothing happens"
```

**Output**:

```text
✓ Task created from template!

Template: Bug Report
- **Title:** 🐛 [auth] Fix login button
- **ID:** eebeb733-8cd2-4c0d-aea5-b32b497aeead
- **Priority:** yuksek

For details: gorev_detay id='eebeb733-8cd2-4c0d-aea5-b32b497aeead'
```

Show the task with `gorev mcp task-detail <ID>` and list tasks with `gorev mcp list-tasks`. Viewing a `beklemede`
task moves it to `devam_ediyor` unless it waits for a task that is not `tamamlandi`.

If a required field is missing, `gorev mcp create-task` answers with the list of fields the template needs.

### By asking the assistant

With the MCP server configured in your assistant (see below), ask:

```text
Create a project called "Backend API", make it the active project, and create a bug task from the bug template
for the login button not responding.
```

The assistant calls `proje_olustur`, `aktif_proje` and `templateden_gorev_olustur`. Confirm the result from the
terminal in the same workspace:

```bash
gorev mcp list-tasks
```

---

## Configure AI Assistant (3 minutes)

An AI assistant talks to Gorev over MCP. With the npm package, leave out the `serve` command: the package adds it
when no command is given. With a binary, the `serve` argument is required (run without arguments, the binary
prints its help and exits).

Every client which takes a block of MCP servers takes this one:

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": ["-y", "@mehmetsenol/gorev-mcp-server@latest"],
      "env": {
        "GOREV_LANG": "en"
      }
    }
  }
}
```

For a binary, `command` is its path, `/usr/local/bin/gorev` or, on Windows,
`"C:\\Users\\YourName\\AppData\\Local\\Programs\\gorev\\gorev.exe"`, and `args` is `["serve"]`.

- **Claude Desktop**: the block goes into its configuration file; the
  [Installation Guide](installation.md) names the file for each platform. Run `gorev init --global` once to create
  the global database, or set `GOREV_DB_PATH` to the absolute path of the database file (for example
  `/home/you/.gorev/gorev.db`): `GOREV_DB_PATH` is not tilde-expanded. Restart Claude Desktop after saving the
  file.
- **Claude Code**: the block goes into `.mcp.json` in the root of the project, or into its own MCP configuration.
- **Cursor**: the block goes into `.cursor/mcp.json` in the root of the workspace.
- **VS Code**: no block. Install the Gorev extension with `code --install-extension mehmetsenol.gorev-vscode`: the
  extension manages the server and provides the Tasks, Projects and Templates views and the AI panel; see the
  [VS Code Extension Guide](../../../gorev-vscode/README.md).

### Test the connection

Check the server from a terminal:

```bash
curl http://localhost:5082/api/health
```

It answers with JSON such as `{"status":"healthy","time":...,"uptime":...,"version":"v0.19.0"}`.

Then ask the assistant in the configured client:

```text
Use the gorev_listele tool to show me all my tasks.
```

An answer that lists tasks (or says `No tasks found yet.`) means the connection works. Create a task from the
assistant (see [Create Your First Task](#create-your-first-task)), then confirm it from the terminal with
`gorev mcp list-tasks`. The VS Code extension connects on its own: its status bar shows the connection and the
Tasks, Projects and Templates views fill with the workspace data.

---

## Common Tasks

### Create Project

**CLI**:

```bash
gorev mcp call proje_olustur name="Backend API" definition="Backend services"
```

**Output**:

```text
✓ project created: Backend API (ID: 0f45c4cd-fdc8-4777-81f9-9c4b7386f6e6)
```

Make it the active project:

```bash
gorev mcp call aktif_proje action=set project_id=0f45c4cd-fdc8-4777-81f9-9c4b7386f6e6
```

**Output**:

```text
✓ Active project set: Backend API
```

**AI Assistant**: ask `Create a new project called "Backend API" and make it the active project.`

**VS Code Extension**: `Gorev: Create Project` and `Gorev: Set Active Project` in the Command Palette. The Web UI
lists projects but has no create-project dialog.

### List Tasks

**CLI**:

```bash
gorev mcp list-tasks
gorev mcp list-tasks --status beklemede --limit 20
gorev mcp call gorev_listele status=beklemede all_projects=true limit=20
```

`gorev mcp list-tasks` is the shortcut for `gorev_listele`; it lists tasks of all projects by default (up to 50).
`gorev mcp call` passes any tool its parameters as `name=value`, each with the type `gorev mcp list`
shows for its name.

**AI Assistant**: ask `Show me all my tasks` or `List the pending tasks`.

**Web UI**: the task list in the center shows the tasks of the selected project, or of all projects with
`Tüm Projeler`; the search box and the status and priority filters are in the header.

### Update Task Status

The statuses are `beklemede`, `devam_ediyor`, `tamamlandi` and `iptal`; the priorities are `dusuk`, `orta` and
`yuksek`. A task that waits for a task which is not `tamamlandi` cannot move to `devam_ediyor`, and a task with
a subtask which is not `tamamlandi` cannot move to `tamamlandi`.

**CLI**:

```bash
gorev mcp call gorev_guncelle id=550e8400-e29b-41d4-a716-446655440000 status=devam_ediyor
gorev mcp call gorev_guncelle id=550e8400-e29b-41d4-a716-446655440000 priority=yuksek
```

**Output**:

```text
✅ Task updated (ID: 550e8400-e29b-41d4-a716-446655440000)
Status: devam_ediyor
```

For many tasks at once, `gorev_bulk` has the operations `transition`, `tag` and `update`, for example:

```bash
gorev mcp call gorev_bulk operation=update 'ids=["<ID>"]' \
  'data={"priority":"yuksek","status":"devam_ediyor"}'
```

**AI Assistant**: ask `Mark the login button task as completed.`

**Web UI**: use the status dropdown on the task card, or the task menu (⋮) → `Düzenle` (edit).

### Switch Workspace

**CLI**: change to the project directory; Gorev finds its `.gorev/gorev.db` (the
[Multi-Workspace Guide](../features/multi-workspace.md#resolution-order) has the order of the lookup). Set
`GOREV_DB_PATH` to an absolute path to choose a database explicitly:

```bash
cd /path/to/project-b
gorev mcp list-tasks

GOREV_DB_PATH=/path/to/other/gorev.db gorev mcp list-tasks
```

**Web UI**: the workspace dropdown in the header lists the registered workspaces; selecting one reloads the
tasks and projects for that workspace.

**VS Code Extension**: the extension registers the first workspace folder it opens with the server.

---

## Next Steps

- 📖 [Installation Guide](installation.md) - platform-specific installation, Docker notes and environment
  variables
- 🔧 [MCP Tools Reference](../../api/MCP_TOOLS_REFERENCE.md) - all 27 tools, their parameters and behavior
- 🧩 [Template System](../features/template-system.md) - the nine templates, their fields and validation
- 💻 [VS Code Extension Guide](../../../gorev-vscode/README.md) - connection modes, tree views, commands and AI
  panel
- 📝 [Changelog](../../../CHANGELOG.md) - what changed in v0.19.0

---

## Quick Reference

### Template Aliases

The nine built-in templates exist in Turkish and in English; `gorev template list` lists them by category,
`gorev template show <alias>` shows the fields of one, and `gorev template aliases` lists the aliases.

| Alias | Template | Use for |
|-------|----------|---------|
| `bug` | Bug Report | Software bug reports |
| `bug2` | Bug Report v2 | Detailed bug reports with steps and environment info |
| `debt` | Technical Debt | Refactoring and technical improvements |
| `feature` | Feature Request | New features and enhancements |
| `performance` | Performance Issue | Performance problems and optimization |
| `refactor` | Refactoring | Code quality and architectural improvements |
| `research` | Research Task | Technology or solution research |
| `security` | Security Fix | Security vulnerabilities and fixes |
| `spike` | Spike Research | Time-boxed research and proof of concept |

### CLI Commands

The binary has these thirteen commands:

| Command | What it does |
|---------|--------------|
| `completion` | Generate the shell autocompletion script (`bash`, `fish`, `powershell`, `zsh`) |
| `daemon` | Run Gorev as a background daemon process (`--detach`, `--port`, `--mode`, `--db-path`) |
| `daemon-status` | Show the status of the running daemon |
| `daemon-stop` | Gracefully stop the running daemon |
| `help` | Help about any command (`gorev help [command]`) |
| `ide` | Manage the IDE extension: `detect`, `install`, `uninstall`, `status`, `update`, `config` |
| `init` | Initialize the database (`.gorev/gorev.db`; `--global` for `~/.gorev/gorev.db`) |
| `mcp` | Test MCP tools from the command line (see the subcommands below) |
| `mcp-proxy` | MCP proxy to the daemon: detects or starts it, registers the workspace, forwards stdio calls |
| `seed-test-data` | Seed the database with sample data (`--minimal`, `--force`, `--lang`) |
| `serve` | Start the MCP server over stdio and the REST API and Web UI |
| `template` | Task templates: `aliases`, `init`, `list [category]`, `show <template-id-or-alias>` |
| `version` | Show version and build information |

Every command takes `--lang tr` or `--lang en`, and `-h` or `--help`. `serve` takes `--api-port`, `--no-api`,
`--mode`, `--db-path` and `--debug`.

`gorev mcp` has these subcommands:

| Subcommand | What it does |
|------------|--------------|
| `mcp call <tool> [param=value...]` | Call any of the 27 MCP tools (`--json` prints the raw result) |
| `mcp create-task --template=<template-id-or-alias>` | Create a task from a template in the active project |
| `mcp list` | List the 27 tools with their parameters |
| `mcp list-tasks` | Shortcut for `gorev_listele` (`--all-projects`, `--status`, `--limit`, `--offset`) |
| `mcp projects` | Shortcut for `proje_listele` |
| `mcp task-detail <task-id>` | Shortcut for `gorev_detay` |

`mcp create-task` takes `--title`, `--description`, `--priority` and repeatable `--value name=value` for the
other fields of the template.

The 27 tools are 11 core, 7 unified, 4 file watcher and 5 special tools. `gorev mcp list` lists every name and
parameter; the [MCP Tools Reference](../../api/MCP_TOOLS_REFERENCE.md) documents them in full.

### Default Ports

- **Web UI**: http://localhost:5082
- **REST API**: http://localhost:5082/api/v1 (health check at `/api/health`)
- **MCP Protocol**: stdio (no network port)

`GOREV_API_PORT` or `--api-port` changes the Web UI and REST API port for `serve`; `gorev daemon --port` does the
same for the daemon. `--no-api` disables the REST API and Web UI.

### Environment Variables

`GOREV_LANG`, `GOREV_DB_PATH` and `GOREV_API_PORT` are the ones a configuration names most often; `mcp-proxy` takes
its mode and its target from `GOREV_MCP_CONNECTION_MODE`, `GOREV_API_HOST`, `GOREV_SERVER_PATH` and
`GOREV_DOCKER_COMPOSE_FILE`. The [REST API Reference](../../api/reference.md#environment-variables) has every
variable the server reads, with its default and its values, and the names which are not read.

---

## Tips & Tricks

### 1. AI Assistant Prompts

Use natural language with any configured assistant:

```text
"Create a bug task for login issue"
"Show me high priority tasks"
"Mark the authentication task as in progress"
"Decompose the login task into subtasks"
"What should I work on next?"
```

The `gorev_ai` tool configures an OpenRouter or Anannas provider per project; check the configuration of the
active project with:

```bash
gorev mcp call gorev_ai action=status
```

### 2. Required Template Fields

A required field of a template is given even when it has a default; for example `priority` has a default in every
built-in template but is still required. `gorev template show <alias>` lists the fields, their types, defaults
and options. The `select` fields take only the options shown; a date field takes `YYYY-MM-DD`.

---

## Getting Help

### Documentation

The pages under [Next Steps](#next-steps); [docs/README.md](../../README.md) lists every page of the
repository.

### Community

- **GitHub Issues**: https://github.com/msenol/Gorev/issues

### Report Bugs

Open an issue with:

- Gorev version (`gorev version`, or `npx -y @mehmetsenol/gorev-mcp-server version`)
- Error messages
- Steps to reproduce
- Expected vs. actual behavior

---

**Congratulations! 🎉** You're ready to use Gorev for AI-powered task management!
