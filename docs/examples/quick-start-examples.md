# Quick Start Examples

> **Version**: This documentation is valid for v0.18.1
> **Last Updated**: December 25, 2026

Practical examples for Gorev v0.18.1. The terminal commands below were run with the v0.18.0 binary
in fresh workspaces under `~` on Linux; the outputs are from that run. Paths are shortened to `~`,
and omitted or long output is marked with `...`. IDs, dates and timings come from that run, so
yours will differ; use the IDs in your own outputs where the commands below use an ID.

Gorev answers follow `GOREV_LANG` or `--lang`. The examples set `GOREV_LANG=en` so that the
answers are English; set it in your shell too (the MCP configuration in Example 2 sets it for the
server).

Run the terminal examples in a workspace directory. `gorev init` creates `.gorev/gorev.db` in the
current directory, and `gorev mcp` opens that database directly, so no daemon is needed for these
commands. `gorev mcp call <tool> key=value ...` calls any of the 27 tools; `gorev mcp list-tasks`,
`gorev mcp create-task`, `gorev mcp task-detail` and `gorev mcp projects` are shortcuts. Quote
values that contain spaces. A JSON array or object can be passed as a value (for example
`filters={"durum":"beklemede"}`).

A task created from a template needs an active project; set one with
`aktif_proje action=set project_id=<id>`. A tool that takes a task ID accepts the full UUID or the
first 8 or more characters of it when they identify exactly one task. `gorev init` and some other
commands also write log lines to stderr; the outputs below show the result lines.

## Example 1: Personal Task Management (5 min)

**Goal:** Create a project, add tasks from a template, complete one and view the summary.

```bash
mkdir -p ~/my-project
cd ~/my-project
gorev init
```

```text
Database initialized successfully: ~/my-project/.gorev/gorev.db
```

`gorev init --global` creates `~/.gorev/gorev.db` instead of a database in the current directory.
Continuing in `~/my-project`, create the project and make it the active project. The project ID
comes from the first output and is used in the second command:

```bash
gorev mcp call proje_olustur name="Personal Tasks" definition="Personal to-do list"
```

```text
✓ project created: Personal Tasks (ID: 1b1cf8d5-e5c4-41ae-aeb7-f03faf3d3377)
```

```bash
gorev mcp call aktif_proje action=set project_id=1b1cf8d5-e5c4-41ae-aeb7-f03faf3d3377
gorev mcp projects
```

```text
✓ Active project set: Personal Tasks

## Project List

### Personal Tasks
- **ID:** 1b1cf8d5-e5c4-41ae-aeb7-f03faf3d3377
- **Definition:** Personal to-do list
- **Created:** 23 Dec 2026, 06:19
- **Task Count:** 0
```

Inspect the built-in `feature` template before creating tasks:

```bash
gorev template show feature
```

```text
=== Feature Request ===
ID: 33b28c82-8aaf-4a1b-9b58-871ec8b51b93
Alias: feature
Category: Feature
...
Fields:
  - title (text) (required)
  - description (text) (required)
  - purpose (text) (required)
  - users (text) (required)
  - criteria (text) (required)
  - ui_ux (text)
  - related (text)
  - effort (select)
    Options: [küçük orta büyük]
  - due_date (date)
  - priority (select) (required) [default: orta]
    Options: [dusuk orta yuksek]
  - tags (text) [default: feature]
...
```

`title`, `description`, `purpose`, `users`, `criteria` and `priority` are required on the `feature`
template. A required field is given even when it has a default, so `--priority` is always passed
here (`create-task` defaults it to `orta`). Create three tasks:

```bash
gorev mcp create-task --template=feature --title="Learn Gorev" \
  --description="Read the quick start and try the tools" --priority=yuksek \
  --value purpose="Know how to manage tasks" --value users="Me" \
  --value criteria="Three tasks created and listed"

gorev mcp create-task --template=feature --title="Write blog post" \
  --description="Write about the task workflow" --priority=orta \
  --value purpose="Share what I learned" --value users="Readers" \
  --value criteria="Post published"

gorev mcp create-task --template=feature --title="Review pull requests" \
  --description="Review the open pull requests of the week" --priority=yuksek \
  --value purpose="Keep the review queue small" --value users="Team" \
  --value criteria="No pull request waits more than a day"
```

```text
✓ Task created from template!

Template: Feature Request
- **Title:** ✨ Learn Gorev
- **ID:** b7c6ef78-15a5-42a6-8c81-1911edb144bd
- **Priority:** yuksek

For details: gorev_detay id='b7c6ef78-15a5-42a6-8c81-1911edb144bd'

✓ Task created from template!

Template: Feature Request
- **Title:** ✨ Write blog post
- **ID:** 5bf56147-17a4-413d-bb8a-2fdbc1cd9430
- **Priority:** orta

For details: gorev_detay id='5bf56147-17a4-413d-bb8a-2fdbc1cd9430'

✓ Task created from template!

Template: Feature Request
- **Title:** ✨ Review pull requests
- **ID:** 54e2f317-a009-4009-9016-6001a3f1375f
- **Priority:** yuksek

For details: gorev_detay id='54e2f317-a009-4009-9016-6001a3f1375f'
```

Optional fields without a value or a default keep their placeholder text in the task description,
for example `{{ui_ux}}`, `{{related}}` and `{{effort}}`; fields with a default use it (such as
`tags`).

List the tasks, complete one and list the completed tasks:

```bash
gorev mcp list-tasks
```

```text
Tasks (3)

[⏳] ✨ Review pull requests (Y)
  ## ✨ Feature Description
Review the open pull requests of the week
  ...
## 🏷️ Tags: feature | Project: Personal Tasks | **Tag:** feature | ID:54e2f317-a009-4009-9016-6001a3f1375f

[⏳] ✨ Write blog post (O)
  ...
## 🏷️ Tags: feature | Project: Personal Tasks | **Tag:** feature | ID:5bf56147-17a4-413d-bb8a-2fdbc1cd9430

[⏳] ✨ Learn Gorev (Y)
  ...
## 🏷️ Tags: feature | Project: Personal Tasks | **Tag:** feature | ID:b7c6ef78-15a5-42a6-8c81-1911edb144bd
```

The list marks status with `⏳` (pending), `🔄` (in progress) or `✓` (completed), and priority as
`Y` (`yuksek`), `O` (`orta`) or `D` (`dusuk`).

```bash
gorev mcp call gorev_guncelle id=b7c6ef78-15a5-42a6-8c81-1911edb144bd status=tamamlandi
```

```text
✅ Task updated (ID: b7c6ef78-15a5-42a6-8c81-1911edb144bd)
Status: tamamlandi
```

```bash
gorev mcp list-tasks --status tamamlandi
```

```text
Tasks (1)

[✓] ✨ Learn Gorev (Y)
  ## ✨ Feature Description
Read the quick start and try the tools
  ...
## 🏷️ Tags: feature | Project: Personal Tasks | **Tag:** feature | ID:b7c6ef78-15a5-42a6-8c81-1911edb144bd
```

```bash
gorev mcp call ozet_goster
```

```text
## Summary Report

**Total Projects:** 1
**Total Tasks:** 3

### Status Distribution
- Pending: 2
- In Progress: 0
- Completed: 1

### Priority Distribution
- High: 2
- Medium: 1
- Low: 0
```

**Result:** A project with three tasks, one completed, and a workspace summary.

## Example 2: Claude Desktop Integration (3 min)

**Goal:** Use the Gorev tools from Claude Desktop.

### 1. Configure Claude Desktop

Edit the Claude Desktop configuration file:

- macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
- Windows: `%APPDATA%\Claude\claude_desktop_config.json`
- Linux: `~/.config/Claude/claude_desktop_config.json`

Add this server entry, copied from the Installation Guide:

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

The npm package runs its downloaded binary with `serve` when no command is given, so this entry
starts the MCP server over stdio and the REST API and the Web UI on port 5082.

### 2. Restart Claude Desktop

Restart Claude Desktop so that it starts the server. The npm package downloads the binary; network
access is needed.

### 3. Start Using

Ask Claude:

```text
Create a project called "Personal Tasks" and set it as the active project. Then create a feature
task from the feature template with the title "Learn Gorev", priority yuksek, description "Read
the quick start and try the tools", purpose "Know how to manage tasks", users "Me" and criteria
"Three tasks created and listed". Mark it tamamlandi and show the workspace summary.
```

For the first prompt, Claude calls `proje_olustur`, `aktif_proje`, `templateden_gorev_olustur`,
`gorev_guncelle` and `ozet_goster`. Then ask:

```text
Search for tasks about login and show the results.
```

That prompt calls `gorev_search` with `mode=nlp`, which searches the task text locally. A task from
a template needs an active project, so set one first. `gorev_ai` is separate: it calls an AI
provider that you configure with `gorev_ai action=configure`; the other tools work without it.

**Result:** Task management from Claude Desktop through the Gorev MCP tools.

## Example 3: Team Project Setup (10 min)

**Goal:** Build a task hierarchy for a project and share the database with a small team.

### 1. Create the Project and Its Epics

```bash
mkdir -p ~/projects/team-project
cd ~/projects/team-project
gorev init
```

```text
Database initialized successfully: ~/projects/team-project/.gorev/gorev.db
```

```bash
gorev mcp call proje_olustur name="E-commerce Platform v2.0" \
  definition="Sprint 1 of the storefront rebuild"
```

```text
✓ project created: E-commerce Platform v2.0 (ID: 6a3cbca0-c23d-4387-aaa9-af384f45906c)
```

```bash
gorev mcp call aktif_proje action=set project_id=6a3cbca0-c23d-4387-aaa9-af384f45906c
```

```text
✓ Active project set: E-commerce Platform v2.0
```

Create three epic tasks:

```bash
gorev mcp create-task --template=feature --title="User Authentication System" \
  --description="Sign-up, sign-in and session management" --priority=yuksek \
  --value purpose="Let users have their own accounts" --value users="Every visitor" \
  --value criteria="A user can sign up, sign in and sign out"

gorev mcp create-task --template=feature --title="Payment Gateway Integration" \
  --description="Card payments through the gateway" --priority=yuksek \
  --value purpose="Take payments" --value users="Buyers" \
  --value criteria="A test card completes an order"

gorev mcp create-task --template=feature --title="Admin Dashboard" \
  --description="Orders and users at a glance" --priority=orta \
  --value purpose="Let the team run the store" --value users="Store staff" \
  --value criteria="Orders and users are visible"
```

```text
✓ Task created from template!

Template: Feature Request
- **Title:** ✨ User Authentication System
- **ID:** f2e7c159-03ac-416d-88df-6954ef6eb548
- **Priority:** yuksek

For details: gorev_detay id='f2e7c159-03ac-416d-88df-6954ef6eb548'

✓ Task created from template!

Template: Feature Request
- **Title:** ✨ Payment Gateway Integration
- **ID:** fac3f21f-a184-47f3-8682-4e06ae32acb0
- **Priority:** yuksek

For details: gorev_detay id='fac3f21f-a184-47f3-8682-4e06ae32acb0'

✓ Task created from template!

Template: Feature Request
- **Title:** ✨ Admin Dashboard
- **ID:** e6a98142-146f-4c97-b3f2-17d85feb05df
- **Priority:** orta

For details: gorev_detay id='e6a98142-146f-4c97-b3f2-17d85feb05df'
```

Add three subtasks under the authentication epic. For `gorev_hierarchy`, `tags` is one
comma-separated string and `due_date` is `YYYY-MM-DD`:

```bash
gorev mcp call gorev_hierarchy action=create_subtask \
  parent_id=f2e7c159-03ac-416d-88df-6954ef6eb548 title="Login API endpoint" \
  description="POST /api/login returns a session token" priority=yuksek \
  tags="backend,auth" due_date=2026-12-31

gorev mcp call gorev_hierarchy action=create_subtask \
  parent_id=f2e7c159-03ac-416d-88df-6954ef6eb548 title="JWT token management" \
  description="Issue, refresh and revoke access tokens" priority=yuksek \
  tags="backend,auth"

gorev mcp call gorev_hierarchy action=create_subtask \
  parent_id=f2e7c159-03ac-416d-88df-6954ef6eb548 title="Password reset flow" \
  description="Email link and new password form" priority=orta \
  tags="backend,auth"
```

```text
✓ Subtask created: Login API endpoint (ID: 2efabd52-ea52-47fc-8b9c-c9f322cf9687)
✓ Subtask created: JWT token management (ID: 92602f6f-c5c2-4f80-be61-312baa443389)
✓ Subtask created: Password reset flow (ID: 6dace68d-8519-406c-9dda-7d7221ecc82e)
```

Show the hierarchy of the authentication epic:

```bash
gorev mcp call gorev_hierarchy action=show \
  parent_id=f2e7c159-03ac-416d-88df-6954ef6eb548
```

```text
# 📊 Task Hierarchy: ✨ User Authentication System

## 📈 Subtask Statistics
- **Total Subtasks:** 3
- **Completed:** 0 ✓
- **In Progress:** 0 🔄
- **Pending:** 3 ⏳
- **Progress:** 0.0%

## 🌳 Direct Subtasks
- ⏳ Login API endpoint (ID: 2efabd52-ea52-47fc-8b9c-c9f322cf9687)
- ⏳ JWT token management (ID: 92602f6f-c5c2-4f80-be61-312baa443389)
- ⏳ Password reset flow (ID: 6dace68d-8519-406c-9dda-7d7221ecc82e)
```

A subtask is created in the project of its parent with the status `beklemede`. The other actions
of `gorev_hierarchy` are `change_parent` (move a task under another parent or to the root level)
and `show`.

### 2. Share the Database with the Team

`gorev init` creates one file, `.gorev/gorev.db`, in the workspace directory. Add the two
transient files to `.gitignore` and commit the database:

```gitignore
.gorev/gorev.db-wal
.gorev/gorev.db-shm
```

The database runs in SQLite write-ahead log mode. While a server or a command has it open, the
`-wal` and `-shm` files can exist, and recent changes can be only in `gorev.db-wal`. Before
committing, stop the server (`Ctrl+C` in its terminal) and run a command such as
`gorev mcp projects` in the workspace. That opens and closes the database, folds the log into
`gorev.db` and removes the two files. Commit when only `.gorev/gorev.db` is present; a commit
made while `-wal` holds changes misses them.

Git cannot merge two versions of the binary database. Let one person change it at a time, and
stop the server before pulling, switching branches or checking out another version. Teammates who
pull the repository run their own server on the committed database. Keep `.gorev/gorev.db` on
local disk; do not open one database file from several machines over a shared network drive.

For simultaneous work, run one server for the workspace and have clients connect to it: the VS
Code extension's `remote` connection mode uses `gorev.serverUrl` (or `gorev.apiHost` and
`gorev.apiPort`). For one-off transfers, use `gorev_export` and `gorev_import` (Example 7), which
reads and writes JSON files.

`GOREV_DB_PATH` selects another database file; give an absolute path, because `~` is not
expanded.

**Result:** A project hierarchy in one database file that a team can version and share, with the
limits of a single SQLite file stated.

## Example 4: Bug Tracking Workflow (5 min)

**Goal:** Report bugs from a template, edit a bug, and move it through its lifecycle.

The built-in `bug` template requires `title`, `description`, `module`, `environment`
(`development`, `staging` or `production`), `steps`, `expected`, `actual` and `priority`.
`attachments`, `solution` and `tags` are optional.

Create a workspace and three bugs:

```bash
mkdir -p ~/projects/bug-tracker
cd ~/projects/bug-tracker
gorev init
```

```text
Database initialized successfully: ~/projects/bug-tracker/.gorev/gorev.db
```

```bash
gorev mcp call proje_olustur name="Bug Tracker" \
  definition="Bugs found in production and staging"
```

```text
✓ project created: Bug Tracker (ID: 088b45e6-939f-4541-9ea4-7ad63c2576e2)
```

```bash
gorev mcp call aktif_proje action=set project_id=088b45e6-939f-4541-9ea4-7ad63c2576e2
```

```text
✓ Active project set: Bug Tracker
```

```bash
gorev mcp create-task --template=bug \
  --title="Payment processing fails for amounts over 1000 USD" \
  --description="Large payments time out at the processor" --priority=yuksek \
  --value module="payment" --value environment=production \
  --value steps="1. Open checkout 2. Enter an amount over 1000 USD 3. Submit the payment" \
  --value expected="The payment goes through" \
  --value actual="The request times out after 10 seconds" \
  --value tags="production,critical,payment"

gorev mcp create-task --template=bug \
  --title="Mobile menu does not close after navigation" \
  --description="The navigation drawer stays open on a small screen" --priority=orta \
  --value module="navigation" --value environment=staging \
  --value steps="1. Open the site on a phone 2. Open the menu 3. Tap a link" \
  --value expected="The menu closes" --value actual="The menu stays open" \
  --value tags="ui,mobile"

gorev mcp create-task --template=bug \
  --title="Dashboard loads slow with 1000+ users" \
  --description="The user dashboard takes several seconds to load" --priority=orta \
  --value module="dashboard" --value environment=production \
  --value steps="1. Sign in with a database of 1000 users 2. Open the dashboard" \
  --value expected="The dashboard loads in under a second" \
  --value actual="It takes about eight seconds" \
  --value tags="performance,backend"
```

```text
✓ Task created from template!

Template: Bug Report
- **Title:** 🐛 [payment] Payment processing fails for amounts over 1000 USD
- **ID:** 658e84dd-c582-4f09-82ff-fc391706a058
- **Priority:** yuksek

For details: gorev_detay id='658e84dd-c582-4f09-82ff-fc391706a058'

✓ Task created from template!

Template: Bug Report
- **Title:** 🐛 [navigation] Mobile menu does not close after navigation
- **ID:** c80be387-644c-4d6c-9e38-01a994cc08fd
- **Priority:** orta

For details: gorev_detay id='c80be387-644c-4d6c-9e38-01a994cc08fd'

✓ Task created from template!

Template: Bug Report
- **Title:** 🐛 [dashboard] Dashboard loads slow with 1000+ users
- **ID:** 28fe3977-f96e-46fe-9081-aad5986cc908
- **Priority:** orta

For details: gorev_detay id='28fe3977-f96e-46fe-9081-aad5986cc908'
```

The tasks are created in the active project. Move the first bug through its lifecycle, using the
short ID `658e84dd` (the first 8 characters identify it uniquely):

```bash
gorev mcp call gorev_guncelle id=658e84dd status=devam_ediyor
```

```text
✅ Task updated (ID: 658e84dd-c582-4f09-82ff-fc391706a058)
Status: devam_ediyor
```

Record the investigation notes with `gorev_duzenle` (`gorev_guncelle` changes status and priority;
`gorev_duzenle` edits title, description, priority, due date and project):

```bash
NOTE="Found issue in payment processor timeout setting. Default is 10s, needs to be 30s for large transactions."
gorev mcp call gorev_duzenle id=658e84dd description="$NOTE"
```

```text
✓ task edited: 🐛 [payment] Payment processing fails for amounts over 1000 USD
```

```bash
gorev mcp call gorev_guncelle id=658e84dd status=tamamlandi
gorev mcp call gorev_listele status=tamamlandi tag=production
```

```text
✅ Task updated (ID: 658e84dd-c582-4f09-82ff-fc391706a058)
Status: tamamlandi

Tasks (1)
Project: Bug Tracker

[✓] 🐛 [payment] Payment processing fails for amounts over 1000 USD (Y)
  Found issue ... | **Tag:** production, payment, critical | ID:658e84dd...
```

Show the full task detail:

```bash
gorev mcp task-detail 658e84dd
```

```text
# 🐛 [payment] Payment processing fails for amounts over 1000 USD

## 📋 General Information
- **ID:** 658e84dd-c582-4f09-82ff-fc391706a058
- **Status:** tamamlandi
- **Priority:** yuksek
- **Creation Date:** 2026-12-23 06:21:11
- **Update Date:** 2026-12-23 06:21:18
- **Project:** Bug Tracker
- **Tags:** production, payment, critical

## 📝 Description
Found issue in payment processor timeout setting. Default is 10s, needs to be 30s for large transactions.

## 🔗 Dependencies
*This task has no dependencies*


---

*Last update: 23 Dec 2026, 06:21*
```

**Result:** Three bugs created from the `bug` template. One bug edited, completed and filtered by
its status and tag.

## Example 5: VS Code Extension and Web UI (5 min)

**Goal:** View and change tasks in VS Code and in the browser.

### VS Code Extension

Install the extension from the Marketplace or with:

```bash
code --install-extension mehmetsenol.gorev-vscode
```

The extension activates when VS Code starts (`onStartupFinished`) and adds a **Gorev** icon to the
Activity Bar. Open your project folder first. The default `gorev.connectionMode` is `auto`: the
extension starts the server through the npm package (`@mehmetsenol/gorev-mcp-server`), registers
the folder as a workspace and connects. To use a local binary, set `gorev.connectionMode` to
`local` and give its path:

```json
{
  "gorev.connectionMode": "local",
  "gorev.serverPath": "/path/to/gorev"
}
```

The other connection modes are `remote`, which connects to a running server at `gorev.serverUrl`
(or `gorev.apiHost` and `gorev.apiPort`, defaults `localhost` and `5082`), and `docker`, which runs the
standalone command `docker-compose` on the compose file named by `gorev.serverPath`, or `./docker-compose.yml`.

The **Gorev** icon has three views:

- **Tasks**: title bar actions **Create Task**, **Refresh Tasks**, **Show Summary**,
  **Change Grouping**, **Change Sorting**, **Filter Tasks**, **Export Data** and **Import Data**.
  Right-click a task for **Show Task Details**, **Edit Task Title**, **Edit Task Details**,
  **Update Task Status**, **Quick Status Change**, **Create Subtask**, **Add Dependency**,
  **Change Parent Task**, **Remove Parent (Make Root Task)** on a subtask, **Quick Priority
  Change**, **Quick Date Change**, **Delete Task** and **Export Current View**. Selected tasks get
  **Bulk Update Status** and **Bulk Delete Tasks**; `Select Task`, `Select All Tasks` and
  `Deselect All Tasks` manage the selection.
- **Projects**: title bar actions **Create Project** and **Refresh Projects**; right-click a
  project for **Set Active Project**.
- **Templates**: title bar actions **Open Template Wizard**, **Refresh Templates** and
  **Initialize Default Templates**; right-click a template for **Create Task from Template**,
  **Show Template Details** and **Export Template**.

To create a task, click **Create Task** (the `+` icon) or press `Ctrl+Shift+G` (`Cmd+Shift+G` on
macOS) for **Quick Create Task**, choose a template and fill the wizard. A task needs an active
project: right-click the project in **Projects** and choose **Set Active Project**. Other
shortcuts are `F2` for **Edit Task Title**, `Ctrl+R` (`Cmd+R`) for **Refresh Tasks**,
`Ctrl+Alt+R` (`Cmd+Alt+R`) for `Tüm Filtreleri Temizle` (clear all filters), and `Ctrl+Alt+P`
(`Cmd+Alt+P`) for `Tüm Projeler / Aktif Proje Arasında Geçiş` (toggle all projects / active
project). Drag and drop is enabled by default for status, priority, project, parent and
dependency changes (`gorev.dragDrop.*` settings).

The extension also contributes a **Gorev AI** group (`Show AI Panel`, `Toggle AI Panel`,
`Configure AI`, `AI Chat`, `Analyze Project with AI`, `Estimate Task Time`); these use `gorev_ai`
and need an AI provider configured.

### Web UI

The server serves the Web UI at `http://localhost:5082/` by default. Start a server for the
project with `gorev serve`, or use the server that the extension or an MCP client started. Open
the address in a browser. If it says that no workspace is registered, register one:

```bash
curl -s -X POST http://localhost:5082/api/v1/workspaces/register \
  -H 'Content-Type: application/json' \
  -d '{"path": "'"$PWD"'", "name": "team-project"}'
```

```text
{"success":true,"workspace":{"id":"c4819f32c4e2478d","name":"team-project",...},"workspace_id":"c4819f32c4e2478d"}
```

The `path` is the absolute path of the project folder; in the example it is the directory you
run the command from. The page shows `No workspaces registered. Please use VS Code extension or
MCP client to register a workspace.` when no workspace exists.

The page starts in Turkish by default; the language selector in the header offers `🇹🇷 Türkçe`
and `🇬🇧 English` and stores the choice in the browser. Some labels are translated; the sidebar,
new-task dialog and task cards show Turkish text. What the page shows and lets you click:

- Header: `Gorev Web UI`, a task search box (`Görevlerde ara...`, or `Search tasks...` in
  English), status and priority filters (`Tüm Durumlar`, `Tüm Öncelikler`; English
  `All Statuses`, `All Priorities`), the workspace selector (`Select Workspace`, with a
  `Refresh workspaces` button), and the language selector. The workspace selector lists the
  registered workspaces with their paths and task counts.
- Sidebar: `Projeler` with `Tüm Projeler` and the projects with task counts (`N görev`); the
  active project has a green marker. Selecting a project filters the main area. `Şablonlar` lists
  up to eight templates; the `+` button (title `Yeni görev oluştur`) and a template entry open the
  `Yeni Görev Oluştur` dialog.
- Main area with no project selected: `Bir proje seçin` and project cards.
- `Yeni Görev Oluştur`: choose a template under `Bir şablon seçin:`, fill the fields (required
  fields have `*`; selects begin with `Seçiniz...`; dates use a date input), then click
  `Görev Oluştur` or `İptal`. The dialog needs a selected project; otherwise it alerts
  `Lütfen önce bir proje seçin`. Optional fields without a value or default keep the template
  placeholders, as in Example 1.
- Task list: grouped by status as `⏳ Beklemede`, `🔄 Devam Ediyor` and `✅ Tamamlandı` with
  counts. A card shows the title, description, creation and due dates, project, tags, dependency
  counts (`N bağımlılık`, `N bekliyor`) and `N alt görev` for subtasks. The status select changes
  the status; the priority badge is `Yüksek`, `Orta` or `Düşük`. The `⋮` menu (title `Menü`)
  contains `✏️ Düzenle` (dialog `Görevi Düzenle` with `Başlık` and `Durum`, `İptal` and `Kaydet`)
  and `🗑️ Sil` (confirm `Bu görevi silmek istediğinizden emin misiniz?`).
- The Web UI has no project creation form; create projects in the extension or with
  `gorev mcp call proje_olustur`. It reads tasks through the REST API; it does not use the
  WebSocket endpoint.

**Result:** Tasks, projects and templates in the editor, and the same workspace in the browser.

## Example 6: CI/CD Integration (10 min)

**Goal:** Create a bug task when tests fail in GitHub Actions or GitLab CI.

### GitHub Actions Example

```yaml
# .github/workflows/create-task-on-failure.yml
name: Create Task on Test Failure

on:
  push:
    branches: [main]
  pull_request:

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Run tests
        id: tests
        run: npm test
        continue-on-error: true

      - name: Install Gorev
        if: steps.tests.outcome == 'failure'
        run: |
          mkdir -p "$HOME/.local/bin"
          curl -fsSL -o "$HOME/.local/bin/gorev" \
            https://github.com/msenol/Gorev/releases/download/v0.18.1/gorev-linux-amd64
          chmod +x "$HOME/.local/bin/gorev"
          echo "$HOME/.local/bin" >> "$GITHUB_PATH"

      - name: Create bug task
        if: steps.tests.outcome == 'failure'
        env:
          GOREV_LANG: en
        run: |
          gorev init
          PROJECT_ID=$(gorev mcp call proje_olustur name="CI Failures" 2>/dev/null \
            | sed -n 's/.*ID: \([0-9a-f-]*\)).*/\1/p')
          gorev mcp call aktif_proje action=set project_id="$PROJECT_ID"
          gorev mcp create-task --template=bug \
            --title="Tests failed on refs/heads/main" \
            --description="The test suite failed in the CI run" --priority=yuksek \
            --value module="ci" --value environment="staging" \
            --value steps="1. Open the Actions run 2. Read the failed test output" \
            --value expected="The test suite passes" \
            --value actual="One or more tests failed in the run" \
            --value tags="ci-failure,automated"

      - name: Fail if tests failed
        if: steps.tests.outcome == 'failure'
        run: exit 1
```

The release assets are `gorev-linux-amd64`, `gorev-linux-arm64`, `gorev-darwin-amd64`,
`gorev-darwin-arm64` and `gorev-windows-amd64.exe`; choose the one for your runner. The `gorev`
commands run without a daemon because `gorev mcp` opens `.gorev/gorev.db` directly, and
`gorev init` creates it on the runner.

### GitLab CI Example

```yaml
# .gitlab-ci.yml
test:
  variables:
    GOREV_LANG: en
  before_script:
    - |
      mkdir -p "$HOME/.local/bin"
      curl -fsSL -o "$HOME/.local/bin/gorev" \
        https://github.com/msenol/Gorev/releases/download/v0.18.1/gorev-linux-amd64
      chmod +x "$HOME/.local/bin/gorev"
      export PATH="$HOME/.local/bin:$PATH"
  script:
    - |
      if ! npm test; then
        gorev init
        PROJECT_ID=$(gorev mcp call proje_olustur name="CI Failures" 2>/dev/null \
          | sed -n 's/.*ID: \([0-9a-f-]*\)).*/\1/p')
        gorev mcp call aktif_proje action=set project_id="$PROJECT_ID"
        gorev mcp create-task --template=bug \
          --title="Pipeline failure: $CI_PIPELINE_URL" \
          --description="The pipeline failed" --priority=yuksek \
          --value module="ci" --value environment="staging" \
          --value steps="1. Open the pipeline 2. Read the failed job log" \
          --value expected="The pipeline passes" \
          --value actual="A job failed in the pipeline" \
          --value tags="ci-failure,automated"
        exit 1
      fi
```

The `PROJECT_ID=$(gorev ...` command reads the new project's ID from the `proje_olustur` answer
so that the next command can set the active project, and the rest of the script creates the bug
task in the pipeline workspace. Adjust the title and steps for your job.

**Result:** A bug task for a failed test run, with the test job still failing.

## Example 7: Data Export/Import (5 min)

**Goal:** Export the workspace to JSON or CSV and import it into another workspace.

Export the team workspace from Example 3:

```bash
cd ~/projects/team-project
gorev mcp call gorev_export output_path=backup.json
```

```text
✅ Export successful!

📄 **json format**: backup.json
📊 **Statistics**:
- Tasks: 6
- Projects: 1
- Tags: 3
- Templates: 0
```

The JSON export contains the projects, tasks, tags and the links between tags and tasks, the
dependencies, and the templates and AI context when those options are requested. Export the same
tasks as CSV:

```bash
gorev mcp call gorev_export output_path=tasks.csv format=csv
head -1 tasks.csv
```

```text
✅ Export successful!

📄 **csv format**: tasks.csv
📊 **Statistics**:
- Tasks: 6
- Projects: 1
- Tags: 3
- Templates: 0

ID,Title,Description,Status,Priority,Project,Created,Updated,Tags
```

Each CSV row is one task and its tags are separated by `;`. A relative `output_path` is resolved
against the current directory; the file is written under a temporary name and moved into place
when complete, readable by its owner only.

Export with a project filter, a creation-time range and templates. Values that are JSON arrays or
objects are passed as one shell argument:

```bash
gorev mcp call gorev_export output_path=ecommerce-tasks.json \
  'project_filter=["6a3cbca0-c23d-4387-aaa9-af384f45906c"]' \
  'date_range={"from":"2026-01-01T00:00:00Z","to":"2027-01-01T00:00:00Z"}'

gorev mcp call gorev_export output_path=with-templates.json include_templates=true
```

```text
✅ Export successful!

📄 **json format**: ecommerce-tasks.json
📊 **Statistics**:
- Tasks: 6
- Projects: 1
- Tags: 3
- Templates: 0

✅ Export successful!

📄 **json format**: with-templates.json
📊 **Statistics**:
- Tasks: 6
- Projects: 1
- Tags: 3
- Templates: 9
```

`project_filter` is an array of project IDs, and `date_range` is `{ "from", "to" }` as RFC 3339
date-times applied to the creation time of the tasks. `include_completed` defaults to `true`,
`include_dependencies` defaults to `true`, and `include_templates` and `include_ai_context` default
to `false`; templates and AI context are written to JSON files only. There is no Markdown export
format; use CSV for a spreadsheet.

Import the backup into a new workspace. `dry_run=true` reports what the file holds and changes
nothing:

```bash
mkdir -p ~/new-project
cd ~/new-project
gorev init
gorev mcp call gorev_import file_path="$HOME/projects/team-project/backup.json" dry_run=true
```

```text
Database initialized successfully: ~/new-project/.gorev/gorev.db

🔍 **Dry run analysis results**

📊 **Statistics**
- Tasks in the file: 6
- Projects in the file: 1
```

```bash
gorev mcp call gorev_import file_path="$HOME/projects/team-project/backup.json"
gorev mcp projects
```

```text
✅ **Import completed successfully**

📊 **Statistics**
- Imported tasks: 6
- Imported projects: 1
- Imported tags: 3
- Imported templates: 0

## Project List

### E-commerce Platform v2.0
- **ID:** 9929f960-5d8f-4d0f-8bd1-183ba74aed34
- **Definition:** Sprint 1 of the storefront rebuild
- **Created:** 23 Dec 2026, 06:20
- **Task Count:** 6
```

```bash
gorev mcp list-tasks --limit 10
```

```text
Tasks (3)
...
[⏳] ✨ Admin Dashboard (O)
...
[⏳] ✨ Payment Gateway Integration (Y)
...
[⏳] ✨ User Authentication System (Y)
...
  └─ [⏳] JWT token management (Y)
  └─ [⏳] Login API endpoint (Y)
  └─ [⏳] Password reset flow (O)
```

The imported project gets a new ID and the task hierarchy is kept: the three subtasks are under
`User Authentication System`. `gorev_import` only has `import_mode=merge`; a conflict is a
project, template or task that already exists in the workspace. `conflict_resolution` defaults to
`skip` (keep the existing record; `overwrite` replaces it, `prompt` keeps the existing record
here). Without `preserve_ids=true`, records get new IDs; `project_mapping` maps project IDs of
the file to projects of the workspace. `file_path` must be the path of the export file on the
machine running the server.

**Result:** A JSON or CSV export of the whole workspace, a filtered export and an import into a
new workspace with the hierarchy intact.

## Example 8: Search and Filtering (3 min)

**Goal:** Search tasks with natural language, advanced filters and saved filter profiles.

Search with natural language (`mode=nlp` searches the task text locally; it does not call an AI
provider):

```bash
cd ~/projects/team-project
gorev mcp call gorev_search mode=nlp query="login"
```

```text
## 🔍 Query Results: 'login'

**1 tasks found**

⏳ 🔴 **Login API endpoint** (ID: 2efabd52)
   POST /api/login returns a session token
   **Project:** 6a3cbca0-c23d-4387-aaa9-af384f45906c | **Tags:** backend, auth | **Due Date:** 2026-12-31
```

Advanced search accepts `key:value` pairs in `query`, or a `filters` object with the keys
`durum` (`beklemede`, `devam_ediyor`, `tamamlandi`, `iptal`), `oncelik` (`dusuk`, `orta`,
`yuksek`), `proje_id`, `etiket` and `son_tarih` (`today`, `tomorrow`, `this_week`, `overdue`,
`upcoming`, `no_date`):

```bash
gorev mcp call gorev_search mode=advanced \
  query="durum:beklemede oncelik:yuksek etiket:backend"
```

```text
Advanced Search Results:
Query: 'durum:beklemede oncelik:yuksek etiket:backend'
Found 2 results in 1 ms
Fuzzy search: false

Top results:
- Login API endpoint (Score: 1.00)
- JWT token management (Score: 1.00)
```

```bash
gorev mcp call gorev_search mode=advanced \
  'filters={"durum":"beklemede","oncelik":"yuksek"}'
```

```text
Advanced Search Results:
Query: ''
Found 4 results in 0 ms
Fuzzy search: false

Top results:
- ✨ User Authentication System (Score: 1.00)
- ✨ Payment Gateway Integration (Score: 1.00)
- Login API endpoint (Score: 1.00)
- JWT token management (Score: 1.00)
```

A plain `query` in advanced mode runs the full-text search and falls back to fuzzy matching when
needed:

```bash
gorev mcp call gorev_search mode=advanced query="payment gateway"
```

```text
Advanced Search Results:
Query: 'payment gateway'
Found 1 results in 10 ms
Fuzzy search: true

Top results:
- ✨ Payment Gateway Integration (Score: 0.40)
```

Search history records the searches made with `gorev_search` in this workspace, newest first:

```bash
gorev mcp call gorev_search mode=history limit=2
```

```text
## 🕘 Search History (2)

1. 'payment gateway' — 1 results, 10 ms, 2026-12-23 06:22
2. '' — 4 results, 0 ms, 2026-12-23 06:22, filters: {"durum":"beklemede","oncelik":"yuksek"}
```

Save, load, list and delete a filter profile:

```bash
gorev mcp call gorev_filter_profile action=save name="High Priority Pending" \
  description="High-priority tasks still waiting" \
  'filters={"durum":"beklemede","oncelik":"yuksek"}'
```

```text
✅ Filter profile saved: High Priority Pending (ID: 5)

**ID:** 5
**Name:** High Priority Pending
**Description:** High-priority tasks still waiting
**Filters:** {"durum":"beklemede","oncelik":"yuksek"}
**Use count:** 0
💡 **Usage:** `gorev_search` with `mode=advanced` and `filters={"durum":"beklemede","oncelik":"yuksek"}`
```

```bash
gorev mcp call gorev_filter_profile action=load profile_name="High Priority Pending"
```

```text
✅ Filter profile loaded: High Priority Pending (ID: 5)

**ID:** 5
**Name:** High Priority Pending
**Description:** High-priority tasks still waiting
**Filters:** {"durum":"beklemede","oncelik":"yuksek"}
**Use count:** 1
💡 **Usage:** `gorev_search` with `mode=advanced` and `filters={"durum":"beklemede","oncelik":"yuksek"}`
```

```bash
gorev mcp call gorev_filter_profile action=list
gorev mcp call gorev_filter_profile action=delete profile_name="High Priority Pending"
```

```text
✅ Filter profile deleted: High Priority Pending (ID: 5)
```

`action=list` showed the four seeded profiles (`Acil Görevler`, `Bekleyen`, `Devam Ediyor`,
`Yüksek Öncelik`) and `High Priority Pending` before the delete. Profiles belong to the
workspace, `load` counts a use, and loading a profile does not run the search; use its `Filters`
with `gorev_search mode=advanced`. `profile_id` selects a profile by ID instead of
`profile_name`. The `gorev_listele` filters are separate from `gorev_search` and are not recorded
in the search history.

**Result:** Search by text or filters, inspect search history, and save and reuse filter profiles.

## Example 9: Python Scripting (5 min)

**Goal:** Call the REST API from a Python script without third-party packages.

Start from the `my-project` workspace of Example 1 and mark the blog post as in progress:

```bash
cd ~/my-project
gorev mcp call gorev_guncelle id=5bf56147 status=devam_ediyor
```

```text
✅ Task updated (ID: 5bf56147-17a4-413d-bb8a-2fdbc1cd9430)
Status: devam_ediyor
```

Create `daily-report.py` with only the Python standard library:

```python
#!/usr/bin/env python3
# daily-report.py - list in-progress tasks and the tasks completed today
import json
import os
import urllib.request
from datetime import date

BASE = os.environ.get("GOREV_API_URL", "http://localhost:5082/api/v1")


def get_tasks(status):
    with urllib.request.urlopen(f"{BASE}/tasks?status={status}") as response:
        return json.load(response)["data"]


def main():
    in_progress = get_tasks("devam_ediyor")
    completed = [t for t in get_tasks("tamamlandi")
                 if t["updated_at"][:10] == date.today().isoformat()]

    print(f"Daily report for {date.today().isoformat()}")
    print(f"\nIn progress ({len(in_progress)}):")
    for task in in_progress:
        print(f"  - {task['title']} [{task['priority']}]")
    print(f"\nCompleted today ({len(completed)}):")
    for task in completed:
        print(f"  - {task['title']}")


if __name__ == "__main__":
    main()
```

Start the server in a second terminal from `~/my-project` and leave it running:

```bash
gorev serve --api-port 5082
```

The server prints log lines and serves the REST API and Web UI on port 5082 for the workspace in
the current directory. The script reads `GOREV_API_URL` (default
`http://localhost:5082/api/v1`); set it if the server is on another port or host. Run the script
in the first terminal:

```bash
python3 daily-report.py
```

```text
Daily report for 2026-12-23

In progress (1):
  - ✨ Write blog post [orta]

Completed today (1):
  - ✨ Learn Gorev
```

`GET /api/v1/tasks?status=...` answers with `data`, an array of tasks with `title`, `priority`,
`status` and `updated_at`. The script finds the tasks completed today by comparing the date part
of `updated_at` with the local date. In this single-workspace `gorev serve` setup the task routes
need no workspace header; a registered workspace's client sends `X-Workspace-Id` (Example 10).
Stop the server with `Ctrl+C` after the script.

**Result:** A dated report of in-progress and completed tasks from the local REST API.

## Example 10: TypeScript Dashboard (10 min)

**Goal:** Show the tasks of the team workspace and update them live over a WebSocket.

Run this example in `~/projects/team-project` from Example 3. Create `dashboard.ts`; it uses the
built-in `fetch` and `WebSocket` of Node.js and needs no npm packages. `GOREV_API_URL` here is
the server root (`http://localhost:5082`), not the `/api/v1` base the Python script uses:

```typescript
// dashboard.ts - live task dashboard over the REST API and WebSocket
const BASE = process.env.GOREV_API_URL ?? "http://localhost:5082";
const WS_BASE = BASE.replace(/^http/, "ws");
const WORKSPACE_PATH = process.cwd();
const WORKSPACE_NAME = WORKSPACE_PATH.split("/").pop() ?? "workspace";

interface Task {
  id: string;
  title: string;
  priority: string;
  status: string;
}

interface ChangeEvent {
  type: string;
  entity_id?: string;
}

async function registerWorkspace(): Promise<string> {
  const response = await fetch(`${BASE}/api/v1/workspaces/register`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ path: WORKSPACE_PATH, name: WORKSPACE_NAME }),
  });
  const body = (await response.json()) as { workspace_id: string };
  return body.workspace_id;
}

async function loadTasks(workspaceId: string): Promise<Task[]> {
  const response = await fetch(`${BASE}/api/v1/tasks`, {
    headers: { "X-Workspace-Id": workspaceId },
  });
  const body = (await response.json()) as { data: Task[] };
  return body.data;
}

function display(tasks: Task[], title: string): void {
  console.log(`\n${title} (${tasks.length} tasks)`);
  for (const priority of ["yuksek", "orta", "dusuk"]) {
    const list = tasks.filter((task) => task.priority === priority);
    console.log(`\n${priority} (${list.length}):`);
    for (const task of list) {
      console.log(`  - ${task.title} [${task.status}]`);
    }
  }
}

async function main(): Promise<void> {
  const workspaceId = await registerWorkspace();
  console.log(`Workspace: ${WORKSPACE_NAME} (${workspaceId})`);
  display(await loadTasks(workspaceId), "Current tasks");

  const ws = new WebSocket(`${WS_BASE}/ws?workspace_id=${workspaceId}`);
  ws.addEventListener("message", async (message: MessageEvent) => {
    const event = JSON.parse(String(message.data)) as ChangeEvent;
    if (!event.type.startsWith("task_")) {
      return;
    }
    console.log(`\n[event] ${event.type} ${event.entity_id ?? ""}`);
    display(await loadTasks(workspaceId), "Updated tasks");
  });
}

main().catch((error) => {
  console.error(error);
  process.exit(1);
});
```

Start the server in one terminal from `~/projects/team-project`:

```bash
gorev serve --api-port 5082
```

In a second terminal in the same directory, run the dashboard with Node.js 24 (`node` strips
the TypeScript types):

```bash
node dashboard.ts
```

Leave it running. It registers the workspace, prints the tasks and listens on
`/ws?workspace_id=<id>`. The first output is:

```text
Workspace: team-project (c4819f32c4e2478d)

Current tasks (6 tasks)

yuksek (4):
  - JWT token management [beklemede]
  - Login API endpoint [beklemede]
  - ✨ Payment Gateway Integration [beklemede]
  - ✨ User Authentication System [beklemede]

orta (2):
  - Password reset flow [beklemede]
  - ✨ Admin Dashboard [beklemede]

dusuk (0):
```

In a third terminal, update a task through the REST API, using the workspace ID the dashboard
printed:

```bash
curl -s -X PUT http://localhost:5082/api/v1/tasks/e6a98142-146f-4c97-b3f2-17d85feb05df \
  -H 'Content-Type: application/json' \
  -H 'X-Workspace-Id: c4819f32c4e2478d' \
  -d '{"status":"devam_ediyor"}'
```

The response is a task object with `"message":"Task updated successfully"` and
`"success":true`. The dashboard receives the event and prints the updated list:

```text
[event] task_updated e6a98142-146f-4c97-b3f2-17d85feb05df

Updated tasks (6 tasks)

yuksek (4):
  - JWT token management [beklemede]
  - Login API endpoint [beklemede]
  - ✨ Payment Gateway Integration [beklemede]
  - ✨ User Authentication System [beklemede]

orta (2):
  - Password reset flow [beklemede]
  - ✨ Admin Dashboard [devam_ediyor]

dusuk (0):
```

The event is a JSON object with `type`, `workspace_id`, `entity_id`, `entity_type`, `action`,
`data` and `timestamp`; the dashboard filters for the `task_` types. Changes made through the
REST API for the registered workspace (the `PUT` above) and through the server's MCP bridge emit
these events. A `gorev mcp` call in another terminal writes to the database directly and does
not pass through this server's WebSocket hub. Stop the dashboard and the server with `Ctrl+C`.

**Result:** A live task dashboard that reloads on server-side task updates.

## Next Steps

- [Installation Guide](../guides/getting-started/installation.md) - Installation and MCP client configuration
- [MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md) - All 27 tools and their parameters
- [Gorev README](../../README.md) - Project overview and architecture
- Run `gorev help` and `gorev <command> --help` for CLI flags, and `gorev template list` for the
  built-in templates.

---

**Last Updated:** December 25, 2026 | **Version:** v0.18.1
