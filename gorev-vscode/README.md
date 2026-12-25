# Gorev - Task Management for AI Assistants

<div align="center">
  <img src="media/icon.png" alt="Gorev Logo" width="128" height="128">

[🇺🇸 English](README.md) | [🇹🇷 Türkçe](README.tr.md)

[![Version](https://img.shields.io/badge/Version-0.18.1-blue?style=for-the-badge)](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)
[![Downloads](https://img.shields.io/visual-studio-marketplace/d/mehmetsenol.gorev-vscode?style=for-the-badge)](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)
[![Rating](https://img.shields.io/visual-studio-marketplace/r/mehmetsenol.gorev-vscode?style=for-the-badge)](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](https://github.com/msenol/Gorev/blob/main/gorev-vscode/LICENSE)

**Tree views, templates and an AI panel for the [Gorev](https://github.com/msenol/Gorev) task server**

> 🎉 **New in 0.18.0**: an AI panel (OpenRouter, Anannas), nine templates in Turkish and in English, and one rule
> for every change of status. The server behind it brings 27 MCP tools, so VS Code, Claude, Cursor, Windsurf and
> Copilot work on the same tasks.

</div>

## 🌟 Why Gorev

- **One server, every assistant** - The extension and the MCP tools share one task database: what Claude changes,
  the next refresh of the tree view shows, and a task moved in the tree view is moved for Cursor
- **Unlimited hierarchy** - Subtasks at any depth, and the progress of each parent in its row
- **Links which hold tasks back** - A task which waits for a task that is not completed does not start
- **Nine templates in two languages** - `bug`, `bug2`, `debt`, `feature`, `performance`, `refactor`, `research`,
  `security` and `spike`, in Turkish and in English
- **AI where it helps** - A chat about the tasks of a project, an analysis of the project and a time estimate
- **Turkish and English** - Command titles, settings, messages and panels follow the language of VS Code
- **Nothing to configure** - The default connection mode starts the server from the npm package

## 🚀 Getting Started

### Install

1. Open Extensions (Ctrl+Shift+X), search for "Gorev" and install. Or from a terminal:

   ```bash
   code --install-extension mehmetsenol.gorev-vscode
   ```

2. Open the Gorev icon in the Activity Bar. The **Tasks** view offers **Create Project** and **Create Task** while it
   is empty.
3. Create a project, then a task from a template.

The server the extension starts also serves the Web UI at http://localhost:5082.

### Connection Modes

The setting `gorev.connectionMode` decides how the extension reaches the server:

| Mode | What the extension does | Needs |
|------|-------------------------|-------|
| `auto` (default) | Starts the server with `npx @mehmetsenol/gorev-mcp-server serve --debug` | Node.js and npm |
| `local` | Starts the binary of `gorev.serverPath` (or `gorev` on the PATH) with `serve --debug` | A Gorev binary |
| `docker` | Runs `docker-compose` with the file of `gorev.dockerComposeFile` | Docker |
| `remote` | Connects to a server which is already running | `gorev.serverUrl`, or host and port |

The REST API answers on `gorev.apiHost` and `gorev.apiPort` (port 5082 by default). Before the extension stops a
server it started, it checks whether other clients are still connected.

### The Three Views

- **Tasks** - Every task of the workspace, grouped and sorted as you choose
- **Projects** - The projects and which one is active
- **Templates** - The templates of the workspace, to create a task from one

## 🤖 AI

### The AI Panel

The panel sends its requests to an AI provider through the `gorev_ai` tool of the server.

| Command | What it does |
|---------|--------------|
| `Gorev AI: Configure AI` | Stores a provider (OpenRouter or Anannas), its key and a model for the active project |
| `Gorev AI: AI Chat` | A conversation about the tasks of the project |
| `Gorev AI: Analyze Project with AI` | The risks, the critical path and the bottlenecks of the project |
| `Gorev AI: Estimate Task Time` | An estimate of the hours a task takes |
| `Gorev AI: Show AI Panel`, `Gorev AI: Toggle AI Panel` | Opens and closes the panel |

The server keeps the key with the project, and no command of the extension shows it. An item of the status bar
opens the panel and tells whether the active project has a configuration.

### Your Assistant and the 27 Tools

Any MCP-compatible assistant can work on the same tasks, because the server registers 27 tools for it:

| Category | Tools | Count |
|----------|-------|-------|
| Core | Tasks, templates, projects and the links between tasks | 11 |
| Unified | Active project, bulk operations, hierarchy, filter profiles, IDE, AI context, search | 7 |
| File watching | The paths watched for a task | 4 |
| Special | Summary, suggestions, export, import, AI | 5 |

```text
"Create a bug report task for the login form validation issue"
"Show me all high-priority tasks that are overdue"
"Decompose the task 'Migrate the login form' into subtasks"
"Export all completed tasks of this sprint to CSV"
```

Every parameter is documented in the
[MCP Tools Reference](https://github.com/msenol/Gorev/blob/main/docs/api/MCP_TOOLS_REFERENCE.md).
`Gorev: Call a Tool of the Server` sends one call to a tool and shows the answer of the server.

## 🌳 Tasks

### The Tree View

- **Grouping** - By status, priority, project, tag or due date, or none
- **Sorting** - By title, priority, due date, creation date or status
- **What is shown** - Completed tasks or not, empty groups or not, every project or the active one
- **Visuals** - A progress bar for a parent task, priority badges, due dates, dependency badges and tag pills

### Drag and Drop

Move a task to another project or another parent, change its status or its priority, or drop it on another task to
link them. Each kind of drop can be switched off in the settings.

### Keyboard and Context Menu

| Keys | Where | Command |
|------|-------|---------|
| `Ctrl+Shift+G` (`Cmd+Shift+G`) | Anywhere | Quick Create Task |
| `Ctrl+R` (`Cmd+R`) | The Tasks view | Refresh Tasks |
| `F2` | A task | Edit Task Title |
| `Ctrl+Alt+R` (`Cmd+Alt+R`) | The Tasks view | Clear All Filters |
| `Ctrl+Alt+P` (`Cmd+Alt+P`) | The Tasks view | Toggle All Projects / Active Project |

The context menu of a task offers its details, its title, its status, priority and due date, a subtask, a new parent,
a dependency and its deletion. Select several tasks to change their status or delete them together.

### Rules the Tree View Obeys

- A task which waits for a task that is not completed does not start
- A task with an open subtask does not complete
- The source task of a link is done first; the target task waits for it

## 🔍 Search and Filters

- **Search Tasks** - The full-text search of the server, in titles, descriptions and tags
- **Quick filters** - Overdue, due today, due this week, high priority, the active project, a tag
- **Filter profiles** - A set of filters saved under a name, in the workspace; `Gorev: Show Filter Profiles` lists them

## 📋 Templates

The nine built-in templates exist in Turkish and in English, and the server lists them in its own language
(`GOREV_LANG`). **Open Template Wizard** fills the fields of a template one by one and checks the values; **Quick
Create from Template** takes the short way. Every template can be shown in detail and exported.

## 📊 Summary, Export and Import

- **Show Summary** - A dashboard with the progress of the projects and their due dates
- **Export Data**, **Export Current View**, **Quick Export** - The tasks in a JSON or a CSV file
- **Import Data** - Reads a JSON export into the workspace; the wizard shows what the file holds before anything
  changes

## 🛠️ Commands

The Command Palette groups the commands under `Gorev`, `Gorev AI`, `Gorev Filter` and `Gorev Debug`.

- **Tasks**: `Gorev: Create Task`, `Gorev: Quick Create Task`, `Gorev: Show Task Details`, `Gorev: Edit Task Details`,
  `Gorev: Edit Task Title`, `Gorev: Update Task Status`, `Gorev: Quick Status Change`, `Gorev: Quick Priority Change`,
  `Gorev: Quick Date Change`, `Gorev: Delete Task`, `Gorev: Create Subtask`, `Gorev: Change Parent Task`,
  `Gorev: Remove Parent (Make Root Task)`, `Gorev: Add Dependency`, `Gorev: Select Task`, `Gorev: Select All Tasks`,
  `Gorev: Deselect All Tasks`, `Gorev: Bulk Update Status`, `Gorev: Bulk Delete Tasks`
- **Projects**: `Gorev: Create Project`, `Gorev: Set Active Project`, `Gorev: Refresh Projects`
- **Views and filters**: `Gorev: Refresh Tasks`, `Gorev: Change Grouping`, `Gorev: Change Sorting`,
  `Gorev: Filter Tasks`, `Gorev: Clear Filter`, `Gorev: Clear All Filters`, `Gorev: Toggle Show Completed`,
  `Gorev: Toggle All Projects / Active Project`, `Gorev: Search Tasks`, `Gorev: Show Filter Menu`,
  `Gorev: Show Filter Profiles`, `Gorev Filter: Show Overdue Tasks`, `Gorev Filter: Show Tasks Due Today`,
  `Gorev Filter: Show Tasks Due This Week`, `Gorev Filter: Show High Priority Tasks`,
  `Gorev Filter: Show Active Project Tasks`, `Gorev Filter: Filter by Tag`
- **Templates**: `Gorev: Open Template Wizard`, `Gorev: Create Task from Template`,
  `Gorev: Quick Create from Template`, `Gorev: Refresh Templates`, `Gorev: Initialize Default Templates`,
  `Gorev: Show Template Details`, `Gorev: Export Template`
- **Summary and data**: `Gorev: Show Summary`, `Gorev: Export Data`, `Gorev: Export Current View`,
  `Gorev: Quick Export`, `Gorev: Import Data`
- **AI**: `Gorev AI: Show AI Panel`, `Gorev AI: Toggle AI Panel`, `Gorev AI: Configure AI`, `Gorev AI: AI Chat`,
  `Gorev AI: Analyze Project with AI`, `Gorev AI: Estimate Task Time`
- **Connection and debugging**: `Gorev: Connect to Server`, `Gorev: Disconnect from Server`,
  `Gorev Debug: Test MCP Connection`, `Gorev: Call a Tool of the Server`, `Gorev Debug: Toggle Debug Mode`,
  `Gorev Debug: Show Debug Logs`, `Gorev Debug: Clear Debug Logs`, `Gorev Debug: Seed Test Data`,
  `Gorev Debug: Clear Test Data`

## ⚙️ Settings

- **Server**
  `gorev.connectionMode` (`"auto"`) - How the extension reaches the server
  `gorev.serverPath` (`""`) - Path to gorev binary (for local mode)
  `gorev.dockerComposeFile` (`"./docker-compose.yml"`) - Path to docker-compose file (for docker mode)
  `gorev.serverUrl` (`""`) - Full server URL (e.g., http://localhost:5082). Overrides apiHost and apiPort when set.
  `gorev.apiHost` (`"localhost"`) - API server hostname (for web UI integration)
  `gorev.apiPort` (`5082`) - API server port (for web UI integration)
  `gorev.workspaceId` (`""`) - Workspace ID for task isolation. Auto-generated on first connection and saved here. Only
    set manually to share tasks across machines.
- **General**
  `gorev.showStatusBar` (on) - Show Gorev status in the status bar
  `gorev.refreshInterval` (`0`) - Refresh interval in seconds (0 to disable auto-refresh)
  `gorev.pagination.pageSize` (`100`) - Number of tasks to load per page (to prevent token limit errors)
  `gorev.filterProfiles` (`{}`) - Saved filter profiles
- **Tree view**
  `gorev.treeView.grouping` (`"status"`) - How to group tasks in the tree view
  `gorev.treeView.sorting` (`"priority"`) - How to sort tasks within groups
  `gorev.treeView.sortAscending` (off) - Sort tasks in ascending order
  `gorev.treeView.showCompleted` (on) - Show completed tasks in the tree view
  `gorev.treeView.showEmptyGroups` (off) - Show empty groups in the tree view
  `gorev.treeView.showAllProjects` (on) - Show tasks from all projects by default (true) or only from active project
    (false)
- **Visuals of a row**
  `gorev.treeView.visuals.showProgressBars` (on) - Show progress bars for parent tasks with subtasks
  `gorev.treeView.visuals.showPriorityBadges` (on) - Show priority badges (🔥⚡ℹ️) on tasks
  `gorev.treeView.visuals.showDueDateIndicators` (on) - Show due date indicators with smart formatting
  `gorev.treeView.visuals.showDependencyBadges` (on) - Show dependency badges (🔒🔓🔗) on tasks
  `gorev.treeView.visuals.showTagPills` (on) - Show tags as colored pill badges
  `gorev.treeView.visuals.progressBarStyle` (`"blocks"`) - Style for progress indicators
  `gorev.treeView.visuals.dueDateFormat` (`"smart"`) - How to format due dates in task descriptions
  `gorev.treeView.visuals.maxTagsToShow` (`3`) - Maximum number of tags to show in task description (0 = hide tags)
- **Drag and drop**
  `gorev.dragDrop.allowTaskMove` (on) - Allow moving tasks via drag and drop
  `gorev.dragDrop.allowStatusChange` (on) - Allow changing task status via drag and drop
  `gorev.dragDrop.allowPriorityChange` (on) - Allow changing task priority via drag and drop
  `gorev.dragDrop.allowProjectMove` (on) - Allow moving tasks between projects via drag and drop
  `gorev.dragDrop.allowDependencyCreate` (on) - Allow creating task dependencies via drag and drop
  `gorev.dragDrop.allowParentChange` (on) - Allow changing task parent via drag and drop
  `gorev.dragDrop.showDropIndicator` (on) - Show visual indicators when dragging over drop zones
  `gorev.dragDrop.animateOnDrop` (on) - Show success animation after dropping
- **Refresh and performance**
  `gorev.refreshManager.debounceDelayLow` (`2000`) - Debounce delay for low priority refreshes (ms)
  `gorev.refreshManager.debounceDelayNormal` (`500`) - Debounce delay for normal priority refreshes (ms)
  `gorev.refreshManager.debounceDelayHigh` (`100`) - Debounce delay for high priority refreshes (ms)
  `gorev.refreshManager.maxBatchSize` (`10`) - Maximum refresh requests to process in one batch
  `gorev.refreshManager.enableBatching` (on) - Enable batching of refresh requests for better performance
  `gorev.refreshManager.enableDeduplication` (on) - Enable deduplication of similar refresh requests
  `gorev.performance.enableMonitoring` (on) - Time the operations of the extension in the log and warn about the ones
    that take longer than a second
- **Debugging**
  `gorev.debug.useWrapper` (off) - Use debug wrapper to log MCP communication
  `gorev.debug.logPath` (`"/tmp/gorev-debug"`) - Path to debug log directory
  `gorev.debug.serverTimeout` (`30000`) - Server response timeout in milliseconds

## 🔧 Troubleshooting

**The server does not start** (the `auto` mode needs Node.js):

```bash
node --version
npx @mehmetsenol/gorev-mcp-server@latest --version
```

- Run `Gorev Debug: Test MCP Connection`, and read the **Gorev** channel of the Output panel
- `gorev.debug.logPath`, `gorev.debug.serverTimeout` and `gorev.debug.useWrapper` shape the log of the extension;
  `Gorev Debug: Toggle Debug Mode`, `Gorev Debug: Show Debug Logs` and `Gorev Debug: Clear Debug Logs` work on it
- In the `remote` mode the server has to run already; in the `local` mode `gorev.serverPath` has to name a binary

## 📚 Resources

- [Main repository](https://github.com/msenol/Gorev) - The server, its documentation and the changelog
- [MCP Tools Reference](https://github.com/msenol/Gorev/blob/main/docs/api/MCP_TOOLS_REFERENCE.md) - The 27 tools
- [REST API Reference](https://github.com/msenol/Gorev/blob/main/docs/api/rest-api-reference.md) - The 37 endpoints
- [Installation guide](https://github.com/msenol/Gorev#-installation) - The server without the extension
- [Issue tracker](https://github.com/msenol/Gorev/issues) - Bug reports and feature requests

## 📄 License

MIT - see [LICENSE](https://github.com/msenol/Gorev/blob/main/gorev-vscode/LICENSE).

## 🙏 Acknowledgments

- **MCP Protocol** - For the common language of the assistants
- **SQLite FTS5** - For the full-text search
- **VS Code API** - For the editor integration

---

<div align="center">

**Try it now:** [Install from VS Code Marketplace](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)

</div>
