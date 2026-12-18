# MCP Tools Reference - v0.17.0

Complete reference for the **27 MCP tools** the registry registers: 11 core, 7 unified, 4 file watcher and 5 special.

**Last Updated**: December 24, 2025

## 📋 Tool Categories

### CORE TOOLS (11)

Essential operations for task management, templates, projects, and dependencies.

#### Task Management (5)

1. `gorev_listele` - List and filter tasks
2. `gorev_detay` - Show detailed task information
3. `gorev_guncelle` - Update task status/priority
4. `gorev_duzenle` - Edit task content and properties
5. `gorev_sil` - Delete task with safety checks

#### Templates (2)

1. `template_listele` - List available templates
2. `templateden_gorev_olustur` - Create task from template

#### Projects (3)

1. `proje_listele` - List all projects
2. `proje_olustur` - Create new project
3. `proje_gorevleri` - List tasks in project

#### Dependencies (1)

1. `gorev_bagimlilik_ekle` - Add task dependency relationship

### UNIFIED TOOLS (7)

Consolidated handlers that replace multiple specialized tools through action-based routing.

1. `aktif_proje` - Active project management (set|get|clear)
2. `gorev_bulk` - Bulk operations (transition|tag|update)
3. `gorev_hierarchy` - Task hierarchy operations (create_subtask|change_parent|show)
4. `gorev_filter_profile` - Filter profile management (save|load|list|delete)
5. `gorev_ide` - IDE extension management (detect|install|uninstall|status|update)
6. `gorev_context` - AI context management (set_active|get_active|recent|summary)
7. `gorev_search` - Task search (nlp|advanced|history)

### FILE WATCHER TOOLS (4)

Individual tools for file watching operations.

1. `gorev_file_watch_add` - Add file path to watch
2. `gorev_file_watch_remove` - Remove file path from watch
3. `gorev_file_watch_list` - List active file watches
4. `gorev_file_watch_stats` - Show file watch statistics

### SPECIAL TOOLS (5)

Advanced features for summaries, data management, and AI-powered operations.

1. `ozet_goster` - Show workspace summary with HTML dashboard
2. `gorev_suggestions` - Get AI-powered task suggestions
3. `gorev_export` - Write the tasks of the workspace to a JSON or CSV file
4. `gorev_import` - Read an export file into the workspace
5. `gorev_ai` - AI operations (configure|chat|suggest|analyze|decompose|search|estimate|status)

> **Template Aliases**: `bug`, `feature`, `research`, `refactor`, `test`, `doc`

---

## 🔧 Detailed Tool Specifications

### CORE TOOLS

#### 1. gorev_listele

**Purpose**: List and filter tasks with hierarchical display

**Parameters**:

- `durum` (optional): Filter by status (beklemede|devam_ediyor|tamamlandi|iptal)
- `tum_projeler` (optional): boolean - if true, shows all projects; if false/omitted, shows only active project
- `sirala` (optional): Sort order (son_tarih_asc|son_tarih_desc)
- `filtre` (optional): Quick filters (acil - due in 7 days, gecmis - overdue)
- `etiket` (optional): Filter by tag name
- `limit` (optional): Maximum tasks to return (default: 50)
- `offset` (optional): Number of tasks to skip for pagination (default: 0)

**Output**: Hierarchical tree structure showing tasks with status indicators, priorities, and dependencies

**Example**:

```json
{
  "durum": "devam_ediyor",
  "tum_projeler": false,
  "limit": 20
}
```

---

#### 2. gorev_detay

**Purpose**: Show detailed information about a specific task

**Parameters**:

- `id` (required): Task ID (8-character short ID or full UUID)

**Output**: Comprehensive task details including:

- Title, description, status, priority
- Due date with countdown/overdue indicators
- Tags and project association
- Subtasks and hierarchy information
- Links: the tasks this task waits for (with their status), the tasks waiting for it, the
  tasks related to it (see `gorev_bagimlilik_ekle`)
- Creation and update timestamps

**Example**:

```json
{
  "id": "abc12345"
}
```

---

#### 3. gorev_guncelle ⭐ **v0.16.3 UPDATED**

**Purpose**: Update task status and/or priority

**What's New in v0.16.3**:

- Now supports both `durum` and `oncelik` parameters (previously only status)
- Can update status, priority, or both simultaneously
- At least one parameter required

**Parameters**:

- `id` (required): Task ID
- `durum` (optional): New status (beklemede|devam_ediyor|tamamlandi|iptal)
- `oncelik` (optional): New priority (dusuk|orta|yuksek)

**Note**: At least one of `durum` or `oncelik` must be provided

**Validation**:

- Checks task dependencies before allowing status transitions
- Prevents moving to "devam_ediyor" if dependencies are incomplete

**Examples**:

```json
// Update status only
{
  "id": "abc12345",
  "durum": "devam_ediyor"
}

// Update priority only (NEW in v0.16.3)
{
  "id": "abc12345",
  "oncelik": "yuksek"
}

// Update both simultaneously (NEW in v0.16.3)
{
  "id": "abc12345",
  "durum": "devam_ediyor",
  "oncelik": "yuksek"
}
```

---

#### 4. gorev_duzenle

**Purpose**: Edit task content and properties

**Parameters**:

- `id` (required): Task ID
- `baslik` (optional): New title
- `aciklama` (optional): New description (markdown supported)
- `oncelik` (optional): New priority (dusuk|orta|yuksek)
- `proje_id` (optional): Move to different project
- `son_tarih` (optional): New due date (YYYY-MM-DD format)

**Example**:

```json
{
  "id": "abc12345",
  "baslik": "Updated task title",
  "oncelik": "yuksek",
  "son_tarih": "2025-12-31"
}
```

---

#### 5. gorev_sil

**Purpose**: Delete a task with safety checks

**Parameters**:

- `id` (required): Task ID
- `onay` (required): Confirmation (must be "evet" or "yes")

**Safety Features**:

- Prevents deletion if task has subtasks (must delete subtasks first)
- Removes all dependencies automatically
- Confirmation required to prevent accidental deletion

**Example**:

```json
{
  "id": "abc12345",
  "onay": "evet"
}
```

---

#### 6. template_listele

**Purpose**: List all available task templates

**Parameters**: None required

**Output**: List of templates with:

- Template name and alias (e.g., "bug", "feature", "research")
- Description
- Default priority
- Variable placeholders

**Example**:

```json
{}
```

---

#### 7. templateden_gorev_olustur

**Purpose**: Create a task from a template

**Parameters**:

- `template_id` (required): Template ID or alias (bug|feature|research|refactor|test|doc)
- `degerler` (required): Object with variable values
- `proje_id` (optional): Project ID (uses active project if omitted)

**Template Aliases**: Use human-readable aliases instead of UUIDs:

- `bug` - Bug fix template
- `feature` - Feature implementation
- `research` - Research task
- `refactor` - Code refactoring
- `test` - Testing task
- `doc` - Documentation

**Example**:

```json
{
  "template_id": "bug",
  "degerler": {
    "baslik": "Fix login button not responding",
    "aciklama": "Users report clicking login button has no effect",
    "oncelik": "yuksek"
  }
}
```

---

#### 8. proje_listele

**Purpose**: List all projects

**Parameters**: None required

**Output**: List of projects with:

- Project name and description
- Task counts (total, completed, in progress)
- Active project indicator

---

#### 9. proje_olustur

**Purpose**: Create a new project

**Parameters**:

- `isim` (required): Project name
- `tanim` (optional): Project description

**Example**:

```json
{
  "isim": "Mobile App Redesign",
  "tanim": "Complete redesign of mobile application UI/UX"
}
```

---

#### 10. proje_gorevleri

**Purpose**: List all tasks in a specific project

**Parameters**:

- `proje_id` (required): Project ID

**Output**: Hierarchical task list for the specified project

---

#### 11. gorev_bagimlilik_ekle

**Purpose**: Link two tasks: the task `bagli_gorev_id` is done first, the task `gorev_id`
waits for it

**Parameters**:

- `gorev_id` (required): the task that waits for another. The schema of the tool names it
  `target_id`
- `bagli_gorev_id` (required): the task that has to be completed first. The schema names it
  `source_id`
- `baglanti_tipi` (optional): the type of the link, named `connection_type` in the schema.
  The schema offers `depends_on` (the default), `related`, `iliskili` and `blocker`; a new
  link can also be made with the three types written before this model, `onceki`, `bagimli`
  and `blocks`. Any other type is refused

**What a link means**: the source task (`bagli_gorev_id`) is done first and the target task
(`gorev_id`) waits for it. A link of type `related` or `iliskili` only says that the two tasks
have to do with each other: it holds nothing back. A link of any other type holds the target
back, it cannot move to `devam_ediyor` until the source is `tamamlandi`. The rule is the same
for the types written before this version (`onceki`, `bagimli`, `blocks`): only an `onceki`
link held its target back then, now every link but a relation does. A link the workspace
holds already keeps following this rule whatever its type, even one the server does not know.

**Answers**: `✓ <target> now waits for <source> (<type>)`, or `✓ <source> and <target> are
linked (<type>)` for a relation

**Errors**: a type the server does not know, with the message of the server naming the type
and the ones a link can be made with; a task that would wait for itself; a link that would
close a circle, in which no task could be started (a relation is not followed when a circle is
looked for); a task the workspace does not have. Each is the mistake of the caller, the tool
answers it as a tool result and nothing is stored. A link the workspace holds already is left
as it is and answers like the first time.

**Example**:

```json
{
  "gorev_id": "abc12345",
  "bagli_gorev_id": "def67890",
  "baglanti_tipi": "blocker"
}
```

---

### UNIFIED TOOLS

#### 12. aktif_proje

**Purpose**: Manage active project (unified handler for 3 operations)

**Parameters**:

- `action` (required): "set" | "get" | "clear"
- `proje_id` (required for set): Project ID to set as active

**Actions**:

- **set**: Set active project
- **get**: Show current active project
- **clear**: Clear active project

**Examples**:

```json
// Set active project
{
  "action": "set",
  "proje_id": "proj123"
}

// Get active project
{
  "action": "get"
}

// Clear active project
{
  "action": "clear"
}
```

---

#### 13. gorev_hierarchy

**Purpose**: Manage task hierarchy (unified handler for 3 operations)

**Parameters**:

- `action` (required): "create_subtask" | "change_parent" | "show"
- `parent_id` (required for create_subtask/show): Parent task ID
- `baslik` (required for create_subtask): Subtask title
- `aciklama` (optional): Subtask description
- `gorev_id` (required for change_parent): Task ID to move
- `yeni_parent_id` (optional for change_parent): New parent (empty = root level)

**Actions**:

- **create_subtask**: Create a new subtask under parent
- **change_parent**: Move task to different parent
- **show**: Show task hierarchy tree

**Examples**:

```json
// Create subtask
{
  "action": "create_subtask",
  "parent_id": "abc12345",
  "baslik": "Implement login validation",
  "aciklama": "Add client-side validation for login form"
}

// Change parent
{
  "action": "change_parent",
  "gorev_id": "def67890",
  "yeni_parent_id": "abc12345"
}

// Show hierarchy
{
  "action": "show",
  "parent_id": "abc12345"
}
```

---

#### 14. gorev_bulk ⭐ **v0.16.3 FIXED**

**Purpose**: Perform bulk operations on multiple tasks

**What's New in v0.16.3**:

- Complete rewrite with proper parameter transformation
- All 3 operations now fully functional (update, transition, tag)
- Flexible parameter naming for backward compatibility
- 100% success rate confirmed by testing

**Parameters**:

- `operation` (required): "transition" | "tag" | "update"
- `ids` (required): Array of task IDs
- `data` (required): Operation-specific data object

**Operation: update** ⭐ **FIXED in v0.16.3**

Transforms `{ids, data}` → `{updates: [{id, ...fields}]}` automatically

```json
{
  "operation": "update",
  "ids": ["abc123", "def456"],
  "data": {
    "oncelik": "yuksek",
    "durum": "devam_ediyor"
  }
}
```

Internal transformation: Creates array of update objects, each with ID + data fields

**Operation: transition**

Accepts both `durum` and `yeni_durum` parameter names (flexible)

```json
{
  "operation": "transition",
  "ids": ["abc123", "def456"],
  "data": {
    "durum": "devam_ediyor",  // or "yeni_durum"
    "force": false,
    "check_dependencies": true,
    "dry_run": false
  }
}
```

**Operation: tag**

Accepts both `operation` and `tag_operation` parameter names (flexible)

```json
{
  "operation": "tag",
  "ids": ["abc123", "def456"],
  "data": {
    "tags": ["frontend", "urgent"],
    "operation": "add",  // or "tag_operation", values: add|remove|replace
    "dry_run": false
  }
}
```

**Performance**: 11-33ms processing time for bulk operations

---

#### 15. gorev_filter_profile

**Purpose**: Save, load, list or delete the filter profiles of the workspace. A profile is a set of search filters
stored under a name in the `filter_profiles` table, scoped to the workspace the way tasks are: a profile saved in
one workspace is not listed in another.

**Parameters**:

- `action` (required): "save" | "load" | "list" | "delete"
- `name` (required for save): the name of the profile. A profile of that name in the workspace is updated in
  place; otherwise a profile is created
- `filters` (required for save): the filters the profile holds. These are the filters `gorev_search` applies, each
  a text: `durum` (beklemede, devam_ediyor, tamamlandi, iptal), `oncelik` (dusuk, orta, yuksek), `proje_id`,
  `etiket`, `son_tarih` (today, tomorrow, this_week, overdue, upcoming, no_date). At least one filter is required
- `description` (optional for save): a description of the profile
- `profile_id` (load, delete): the ID of the profile
- `profile_name` (load, delete): the name of the profile, instead of `profile_id`. A text that is a number names the ID

**Answers**:

- `save` and `load`: the profile with its ID, its name, its description, its filters as a JSON object that
  `gorev_search` takes as `filters` with `mode=advanced`, and how often it was loaded. `load` counts the use
- `list`: the profiles of the workspace by name, each with the same details
- `delete`: the name and the ID of the profile that was deleted

**Errors**: a profile the workspace does not have is not found; filters that `gorev_search` does not accept (an
unknown key, a value that is not a text, a status, a priority or a due date filter that does not exist) are the
caller's mistake and nothing is stored.

**Example**:

```json
// Save filter profile
{
  "action": "save",
  "name": "my-urgent-tasks",
  "description": "What has to be done first",
  "filters": {
    "durum": "beklemede",
    "oncelik": "yuksek"
  }
}

// Load filter profile by ID, or by name
{
  "action": "load",
  "profile_id": "5"
}
{
  "action": "load",
  "profile_name": "my-urgent-tasks"
}

// Delete filter profile
{
  "action": "delete",
  "profile_name": "my-urgent-tasks"
}
```

**Answer of a load**:

```text
✅ Filtre profili yüklendi: my-urgent-tasks (ID: 5)

- **ID:** 5
- **Ad:** my-urgent-tasks
- **Açıklama:** What has to be done first
- **Filtreler:** {"durum":"beklemede","oncelik":"yuksek"}
- **Kullanım sayısı:** 1
💡 **Kullanım:** `gorev_search` ile `mode=advanced` ve `filters={"durum":"beklemede","oncelik":"yuksek"}`
```

The answer follows the language of the process (`GOREV_LANG`, `--lang`).

---

#### 16. gorev_ide

**Purpose**: Manage IDE extensions (VS Code extension management)

**Parameters**:

- `action` (required): "detect" | "install" | "uninstall" | "status" | "update"
- `ide` (optional): IDE name (vscode|cursor|windsurf)

**Example**:

```json
{
  "action": "status",
  "ide": "vscode"
}
```

---

#### 17. gorev_context

**Purpose**: AI context management for active task tracking

**Parameters**:

- `action` (required): "set_active" | "get_active" | "recent" | "summary"
- `gorev_id` (required for set_active): Task ID to set as active

**Example**:

```json
{
  "action": "set_active",
  "gorev_id": "abc12345"
}
```

---

#### 18. gorev_search

**Purpose**: Search tasks using NLP, advanced filters, or history

**Parameters**:

- `mode` (required): "nlp" | "advanced" | "history"
- `query`: the search query (nlp and advanced modes)
- `filters`: the filters of the advanced mode, each a text: `durum`, `oncelik`, `proje_id`, `etiket`, `son_tarih`
  (the values of `gorev_filter_profile` hold exactly these)
- `limit`: how many searches the history mode shows (default: 20, max: 100)

**Mode: nlp** (Natural Language Processing)

Understands natural language queries:

```json
{
  "mode": "nlp",
  "query": "kullanıcı kayıt formu"
}
```

**Mode: advanced**

Supports query string parsing with key:value patterns:

```json
{
  "mode": "advanced",
  "query": "durum:devam_ediyor oncelik:yuksek etiket:frontend"
}
```

Automatically parsed to:

```json
{
  "filters": {
    "durum": "devam_ediyor",
    "oncelik": "yuksek",
    "etiket": "frontend"
  }
}
```

Additional parameters for advanced mode:

- `filters` (optional): Filter object (if not using query parsing)
- `use_fuzzy_search` (optional): boolean - enable fuzzy matching (default: true)
- `fuzzy_threshold` (optional): number - 0.0 to 1.0 (default: 0.6)
- `max_results` (optional): number - max results (default: 50)
- `sort_by` (optional): "relevance" | "due_date" | "priority"
- `include_completed` (optional): boolean (default: false)

**Mode: history**

Answers with the searches that were made in the workspace through this tool, in any mode, the most recent
first: the query, how many results it had, how long it took, when it was made and, when it had filters, the
filters. The searches are stored in the `search_history` table under the workspace the way tasks are: a search
made in one workspace is not in the history of another. Nothing is made up: with no search made, the answer says
so.

```json
{
  "mode": "history",
  "limit": 5
}
```

**Answer**:

```text
## 🕘 Arama Geçmişi (2)

1. 'release notes' — 1 sonuç, 5 ms, 2026-12-17 18:29
2. 'login' — 3 sonuç, 12 ms, 2026-12-17 18:28, filtreler: {"durum":"beklemede"}
```

**Performance**: 6-67ms with FTS5 full-text search and relevance scoring

---

### FILE WATCHER TOOLS

#### 19. gorev_file_watch_add

**Purpose**: Add a file path to watch for automatic task creation

**Parameters**:

- `file_path` (required): Path to file to watch
- `gorev_id` (optional): Task ID to link to this file

**Example**:

```json
{
  "file_path": "/path/to/project/tasks.md",
  "gorev_id": "abc12345"
}
```

---

#### 20. gorev_file_watch_remove

**Purpose**: Remove a file path from watching

**Parameters**:

- `file_path` (required): Path to file to remove from watch

**Example**:

```json
{
  "file_path": "/path/to/project/tasks.md"
}
```

---

#### 21. gorev_file_watch_list

**Purpose**: List all active file watches

**Parameters**: None required

**Example**:

```json
{}
```

---

#### 22. gorev_file_watch_stats

**Purpose**: Show file watch statistics and activity

**Parameters**: None required

**Example**:

```json
{}
```

---

### SPECIAL TOOLS

#### 23. ozet_goster

**Purpose**: Show workspace summary with HTML dashboard

**Parameters**: None required

**Output** (Enhanced in v0.17.0):

- Progress bars for task status
- Due date summary (overdue, due today, due this week)
- High priority tasks widget
- Recent tasks
- Active project display

---

#### 24. gorev_suggestions

**Purpose**: Get AI-powered task suggestions

**Parameters**:

- `context` (optional): Context string for suggestions

**Output**: AI-generated task suggestions based on:

- Current project context
- Incomplete tasks
- Dependencies
- Project patterns

---

#### 25. gorev_export

**Purpose**: Write the tasks of the workspace to a file on the machine the server runs on.
A JSON file is what `gorev_import` reads. A CSV file holds one row per task, for a
spreadsheet.

**Parameters**:

- `output_path` (required): Path of the file to write. A missing directory is created
- `format` (optional): "json" (default) | "csv"
- `include_completed` (optional): boolean (default: `true`)
- `include_dependencies` (optional): boolean (default: `true`). The links between the exported
  tasks
- `include_templates` (optional): boolean (default: `false`). The templates of the workspace,
  in a JSON file only
- `include_ai_context` (optional): boolean (default: `false`). The AI interactions about the
  exported tasks, in a JSON file only
- `project_filter` (optional): Array of project IDs. Only the tasks of these projects
- `date_range` (optional): `{ "from", "to" }` as RFC 3339 date-times. Only the tasks created
  in the range

A JSON file holds the projects, the tasks, their tags and tag links, the dependencies between
the tasks, and the templates and the AI context that were asked for. A CSV file has the
columns `ID`, `Title`, `Description`, `Status`, `Priority`, `Project`, `Created`, `Updated`
and `Tags`, with the tags separated by `;`.

The file is written under a temporary name next to its path and put in place once it is
whole, so a failed export leaves the file that was there. The new file is readable by its
owner only.

**Output**: The path of the file and how many tasks, projects, tags and templates it holds

**Example**:

```json
{
  "output_path": "/home/user/gorev-backup.json",
  "include_templates": true
}
```

---

#### 26. gorev_import

**Purpose**: Read a file written by `gorev_export` into the workspace

**Parameters**:

- `file_path` (required): Path of a JSON export file on the machine the server runs on
- `import_mode` (optional): "merge" (default), the only mode. An import never replaces the
  data of the workspace
- `conflict_resolution` (optional): "skip" (default) | "overwrite" | "prompt", see below
- `preserve_ids` (optional): boolean (default: `false`). Keep the IDs of the file. Without it
  everything in the file gets new IDs, and the references between the records follow
- `dry_run` (optional): boolean (default: `false`). Report what the file holds and what
  exists already, and change nothing
- `project_mapping` (optional): Object. For a project ID of the file, the ID of a project of
  the workspace that its tasks go to

A conflict is a project, a template or a task of the file that exists in the workspace
already. `skip` and `prompt` keep what exists, `overwrite` replaces it with the version of
the file. The answer lists every conflict with its resolution. A template is known by its
alias and its language, so the default templates can be imported into a workspace that has
them.

A dry run reports the conflicts the import would run into, with the IDs the import would
give.

The AI interactions of the file (see `include_ai_context` of `gorev_export`) are added for
the tasks the import creates, with their timestamps. A task that exists already keeps its
own, whatever the resolution of its conflict, so that a file can be imported again.

The links of the file go through the checks of `gorev_bagimlilik_ekle`: one of a type the
server does not know, or that would make a task wait for itself or for a task that waits for
it, is not imported while the others are, and `warnings` names the ones that were not.

**Example**:

```json
{
  "file_path": "/home/user/gorev-backup.json",
  "conflict_resolution": "overwrite",
  "dry_run": true
}
```

---

#### 27. gorev_ai

**Purpose**: Call an AI provider configured for a project. One tool with eight actions:
`configure`, `chat`, `suggest`, `analyze`, `decompose`, `search`, `estimate` and `status`.

**Parameters**:

- `action` (required): one of the eight actions
- `project_id` (optional): the project the action works on; the active project when omitted
- `provider` (configure): `openrouter` or `anannas`
- `api_key` (configure): the key of the provider
- `model` (configure, optional): the model identifier, `openai/gpt-4o-mini` by default
- `temperature` (configure, optional): 0.7 by default
- `max_tokens` (configure, optional): 2000 by default
- `message` (chat): the message to send
- `max_results` (suggest, optional): 10 by default
- `context` (suggest, optional): text the suggestions take into account
- `task_id` (decompose): the task to split
- `max_depth` (decompose, optional): 3 by default
- `title` (estimate): the title of the task to estimate
- `description`, `tags` (estimate, optional): what the estimate is based on
- `query` (search): the search text
- `limit` (search, optional): 10 by default

**Actions**:

- `configure` registers the provider in the running process, which checks the provider, the
  key and the network, then stores the provider, the key and the model for the project in
  the database. The answer names the project, the provider and the model. A provider the
  process cannot register answers with the error of the provider, and nothing is stored.
- `chat` sends the message to the provider and answers with the reply of the model.
- `suggest` answers with the suggestions of the model for the project: a numbered list
  of titles with their descriptions, or that there are none.
- `analyze` sends the task counts of the project to the model and answers with its
  analysis: the risk level, the critical path, the risk factors, the bottlenecks and the
  recommendations.
- `decompose` sends the task to the model and answers with the subtasks it proposes:
  a numbered list with the description, the estimated hours and the dependencies of each,
  or that the task could not be decomposed.
- `search` runs the full-text search of `gorev_search` on the query. Without a
  configuration the answer says so in its header; with one it adds the description of
  every result. The search is recorded in the history of `gorev_search`.
- `estimate` answers with the estimated hours of a task described by its title,
  description and tags, with the confidence and the reasoning of the model.
- `status` answers whether the project has an AI configuration, and names its provider and
  its model. It reads the configuration from the database: it never shows the key, it calls
  no provider and it needs none registered in the process. A project without a
  configuration is not an error: the answer says so.

**Configuration**: `chat`, `suggest`, `analyze`, `decompose` and `estimate` need a
configuration for the project. A process holds the configurations it registered itself,
so each action loads the one of the database first. A project without one answers
`AI is not configured for this project. Call gorev_ai with action=configure first.`
A saved configuration the process cannot register answers with the error of the provider,
and `search` goes on without it. A parameter an action needs and the request does not give
is named in the answer. The answers follow the language of the process (`GOREV_LANG`,
`--lang`).

**Answer of a status**: a few lines whose labels are the same in every language, so that
the VS Code extension can read them. `Project` names the project, `Configured` is `yes`
or `no`, and a configured project adds its `Provider` and its `Model`:

```text
Project: 3f2a9c1e-5b7d-4e6f-8a9b-0c1d2e3f4a5b
Configured: yes
Provider: openrouter
Model: openai/gpt-4o-mini
```

```text
Project: 3f2a9c1e-5b7d-4e6f-8a9b-0c1d2e3f4a5b
Configured: no
```

**Example**:

```json
// Configure the active project
{
  "action": "configure",
  "provider": "openrouter",
  "api_key": "sk-or-..."
}

// Decompose a task
{
  "action": "decompose",
  "task_id": "abc12345",
  "max_depth": 2
}

// Estimate a task that does not exist yet
{
  "action": "estimate",
  "title": "Migrate the login form to the new API",
  "tags": ["backend", "auth"]
}

// Ask whether the active project has an AI configuration
{
  "action": "status"
}
```

**Answer of an estimate**:

```text
Time estimation for 'Migrate the login form to the new API':
Estimated: 3.5 hours
Confidence: 72%
Reasoning: The form has three endpoints to adapt and a test suite to update.
```

---

## 📊 Version History

### v0.17.0 (December 24, 2025) - Smart Shutdown & Client Tracking

- **Smart Shutdown**: VS Code extension now checks active clients before stopping daemon
- **Client Tracking System**: New `/api/v1/daemon/clients/*` endpoints for multi-client support
- **MCP Proxy Registration**: MCP clients register with daemon, send heartbeat every 60s
- **gorev_ide**: Renamed from `ide_manage` to `gorev_ide` for consistency
- **File Watcher Tools**: Split from unified `gorev_file_watch` into 4 individual tools
- **Enhanced Summary Dashboard**: New HTML dashboard with progress bars and due date summary

### v0.16.3 (October 6, 2025) - Critical Fixes

- ⭐ **gorev_bulk**: All 3 operations fixed with proper parameter transformation
- ⭐ **gorev_guncelle**: Extended to support both status and priority updates
- ⭐ **gorev_search**: Advanced mode enhanced with query string parsing

### v0.16.0 (October 3, 2025) - Tool Unification

- Reduced from 45 tools to 26 tools; the 27th, `gorev_ai`, followed in v0.18.0
- 8 unified handlers with action-based routing
- Improved maintainability and consistency

---

## 🔗 Related Documentation

- [Daemon Architecture](../architecture/daemon-architecture.md)
- [MCP Configuration Examples](../guides/mcp-config-examples.md)
- [VS Code Extension Guide](../guides/user/vscode-extension.md)
- [CHANGELOG](../../gorev-mcpserver/CHANGELOG.md)

---

**Note**: This documentation reflects the current v0.17.0 implementation. All tools are production-ready with 100% test
success rate.
