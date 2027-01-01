# MCP Tools Reference - v0.19.0

Complete reference for the **27 MCP tools** the registry registers: 11 core, 7 unified, 4 file watcher and 5 special.

**Last Updated**: January 1, 2027

The registry (`gorev-mcpserver/internal/mcp/tool_registry.go`) defines the schema of every tool. This reference
names the parameters the way the schemas do, with the values of their enums. A test,
`TestToolDocumentsAgreeWithTheRegistry`, compares this document, the user guide `docs/guides/user/mcp-tools.md`
and the Turkish reference `gorev-mcpserver/docs/mcp-araclari.md` with the registry, so the four stay in line.

A parameter the handler reads but the schema does not declare is listed apart, under **Beyond the schema**: the
server does not check a call against the schema, so the parameter works when a client sends it.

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

1. `ozet_goster` - Show the summary of the workspace
2. `gorev_suggestions` - Get task suggestions from the workspace
3. `gorev_export` - Write the tasks of the workspace to a JSON or CSV file
4. `gorev_import` - Read an export file into the workspace
5. `gorev_ai` - AI operations (configure|chat|suggest|analyze|decompose|search|estimate|status)

> **Template Aliases**: the built-in templates answer to `bug`, `feature`, `debt`, `research`, `bug2`, `spike`,
> `performance`, `security` and `refactor` (see `templateden_gorev_olustur`)
>
> **Task IDs**: a tool that takes the ID of a task takes its full ID, the UUID that `gorev_listele` and
> `gorev_detay` show, or the first 8 or more characters of it when exactly one task has them. A start that names
> more than one task is refused, naming them; one that names none is a task that is not found. What a tool writes
> and answers names the task by its full ID

---

## 🔧 Detailed Tool Specifications

### CORE TOOLS

#### 1. gorev_listele

**Purpose**: List and filter tasks with hierarchical display

**Parameters**:

- `status` (optional): Filter by status (beklemede|devam_ediyor|tamamlandi|iptal)
- `sort` (optional): Sort order by due date (due_date_asc|due_date_desc), the earliest or the latest due date
  first. A task without a due date comes first with `due_date_asc` and last with `due_date_desc`. Without it the
  tasks come in the order of their creation, the newest first
- `filter` (optional): Quick filter (urgent|overdue): due within 7 days, or past its due date
- `tag` (optional): Filter by tag name
- `all_projects` (optional): boolean - if true, shows the tasks of every project; if false or omitted, shows only
  the tasks of the active project, when there is one
- `limit` (optional): Maximum root tasks to return (default: 50, at most 200)
- `offset` (optional): Number of root tasks to skip for pagination (default: 0)

A `status`, a `sort` or a `filter` outside its values is refused and nothing is listed.

**Output**: A tree per root task with its subtasks. Each task shows a status symbol, its title and its priority
(`yuksek`, `orta` or `dusuk`, shortened), then its description, its due date, its tags, how many tasks it waits
for and its full ID. The first line says how many root tasks there are. Pagination applies to the root tasks; the
subtasks are shown with their parent. A response stays under about 20,000 characters: when the next task would
go beyond, the answer says how many it left out.

A subtask which `status`, `filter` or `tag` keeps is shown under its parent, and that under its own, up to a root
task, even when those are not kept themselves. A root task which is listed only for its subtask comes after the
tasks which are kept.

**Example**:

```json
{
  "status": "devam_ediyor",
  "all_projects": false,
  "limit": 20
}
```

---

#### 2. gorev_detay

**Purpose**: Show detailed information about a specific task

**Parameters**:

- `id` (required): The ID of the task

**Output**:

- The title of the task
- ID, status, priority, creation and update time
- The name of its project and the title of its parent task, when it has one
- The due date and the tags
- How many tasks it waits for, how many of them are not completed, and how many tasks wait for it
- The description
- The links of the task: the tasks it waits for, each with a mark that says whether it is completed; the tasks
  that wait for it; the tasks related to it (see `gorev_bagimlilik_ekle`)
- A warning when the task is `beklemede` and has links that are not completed

The call records that the task was viewed, for the AI context (see `gorev_context`).
A task that is `beklemede` moves to `devam_ediyor` when it is viewed, unless it waits for a
task that is not `tamamlandi`.

**Example**:

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

#### 3. gorev_guncelle

**Purpose**: Update the status and/or the priority of a task

**Parameters**:

- `id` (required): The ID of the task
- `status` (optional): New status (beklemede|devam_ediyor|tamamlandi|iptal)
- `priority` (optional): New priority (dusuk|orta|yuksek)

**Note**: At least one of `status` or `priority` must be provided. A status that is given but empty is refused
with the message of a value outside the enum.

**Validation**:

- A move to `devam_ediyor` from `beklemede` is refused while a task it waits for is not `tamamlandi`
- A move to `tamamlandi` is refused while one of its subtasks is not `tamamlandi`

**Examples**:

```json
// Update status only
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "devam_ediyor"
}

// Update priority only
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "priority": "yuksek"
}

// Update both simultaneously
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "devam_ediyor",
  "priority": "yuksek"
}
```

---

#### 4. gorev_duzenle

**Purpose**: Edit the content of a task

**Parameters**:

- `id` (required): The ID of the task
- `title` (optional): New title. An empty title is ignored
- `description` (optional): New description (markdown supported). An empty text clears the description
- `priority` (optional): New priority (dusuk|orta|yuksek)
- `due_date` (optional): New due date (YYYY-MM-DD). An empty text clears the due date
- `project_id` (optional): The project to move the task to

**Note**: At least one of the fields must be provided. A `priority` outside the three values is refused and the
task is left as it is.

**Example**:

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Updated task title",
  "priority": "yuksek",
  "due_date": "2026-12-31"
}
```

---

#### 5. gorev_sil

**Purpose**: Delete a task with safety checks

**Parameters**:

- `id` (required): The ID of the task
- `confirm` (required): boolean - must be `true`; any other value is refused

**Safety Features**:

- Prevents deletion if the task has subtasks (delete the subtasks first)
- Removes every link of the task
- The confirmation prevents an accidental deletion

**Example**:

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "confirm": true
}
```

---

#### 6. template_listele

**Purpose**: List the available task templates

**Parameters**:

- `category` (optional): Only the templates of this category, named in the language of the process (`GOREV_LANG`,
  `--lang`), for example `Technical` or `Teknik`

**Output**: The templates grouped by category, each with:

- Its name, its ID and its alias, when it has one
- Its description and its title template
- Its fields: the name, the type (text, select or date), whether it is required, its default and its options

**Example**:

```json
{
  "category": "Technical"
}
```

---

#### 7. templateden_gorev_olustur

**Purpose**: Create a task from a template

**Parameters**:

- `template_id` (required): The ID of a template or its alias. The built-in templates answer to `bug`, `feature`,
  `debt`, `research`, `bug2`, `spike`, `performance`, `security` and `refactor`
- `values` (required): Object with a value for every required field of the template. The names are the field
  names `template_listele` shows, which are the same in every language; a `select` field takes one of its options.
  A required field is given even when it has a default, as `priority` has in every built-in template; a field
  that is not required takes its default when it is left out, and an empty value when it has none, so that the
  task holds no placeholder

Of the values, one named `priority`, `due_date`, `tags` or `project_id` gives the task its priority, due date,
tags or project, whether or not the template has a field of that name: the built-in templates have fields of the
first three names. A date field of another name stays in the text of the task.

The task goes to the project a `project_id` value names, else to the active project. Without either the call fails.

**Beyond the schema**: the handler also reads the values under the name `degerler`.

**Errors**: a template the workspace does not have; a required field that is missing or empty, with the list of
the required fields and an example; a `select` value that is not one of the options; a date
in another form than `YYYY-MM-DD`.

**Example**:

```json
{
  "template_id": "bug",
  "values": {
    "title": "Login button not responding",
    "description": "Users report that clicking the login button has no effect",
    "module": "auth",
    "environment": "production",
    "steps": "1. Open the login page 2. Enter email and password 3. Click the login button",
    "expected": "The user is taken to the home page",
    "actual": "Nothing happens",
    "priority": "yuksek",
    "tags": "bug,auth"
  }
}
```

---

#### 8. proje_listele

**Purpose**: List all projects

**Parameters**: None required

**Output**: Per project: its name, its ID, its description when it has one, its creation date and how many tasks
it holds.

---

#### 9. proje_olustur

**Purpose**: Create a new project

**Parameters**:

- `name` (required): Project name
- `definition` (optional): Project description

**Beyond the schema**: the handler also reads the two under the names `isim` and `tanim`.

**Example**:

```json
{
  "name": "Mobile App Redesign",
  "definition": "Complete redesign of the mobile application UI and UX"
}
```

---

#### 10. proje_gorevleri

**Purpose**: List the tasks of a project, grouped by status

**Parameters**:

- `project_id` (required): The ID of the project
- `limit` (optional): Maximum tasks to return (default: 50)
- `offset` (optional): Number of tasks to skip for pagination (default: 0)

**Beyond the schema**: the handler also reads the project ID under the name `proje_id`.

**Output**: The tasks of the project in the order `devam_ediyor`, `beklemede`, `tamamlandi`, `iptal`, each on one
line with its title, its priority, its description, its due date and the first 8 characters of its ID. The other
tools take these characters when no other task shares them (see Task IDs). A page beyond the last task answers
`No more tasks available`

**Example**:

```json
{
  "project_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
  "limit": 30
}
```

---

#### 11. gorev_bagimlilik_ekle

**Purpose**: Link two tasks: the task `source_id` is done first, the task `target_id` waits for it

**Parameters**:

- `source_id` (required): The task that has to be completed first. The handler also takes it as `bagli_gorev_id`,
  the name of the reference
- `target_id` (required): The task that waits for another. The handler also takes it as `gorev_id`
- `connection_type` (optional): The type of the link (depends_on|related|iliskili|blocker), the handler also takes
  it as `baglanti_tipi`. `depends_on` is the default. A new link can also be made with the three types written
  before this model, `onceki`, `bagimli` and `blocks`. Any other type is refused

**What a link means**: the source task is done first and the target task waits for it. A link of type `related`
or `iliskili` only says that the two tasks have to do with each other: it holds nothing back. A link of any other
type holds the target back, it cannot move to `devam_ediyor` until the source is `tamamlandi`. The rule is the
same for the types written before this version (`onceki`, `bagimli`, `blocks`): only an `onceki` link held its
target back then, now every link but a relation does. A link the workspace holds already keeps following this
rule whatever its type, even one the server does not know.

**Answers**: `✓ <target> now waits for <source> (<type>)`, or `✓ <source> and <target> are linked (<type>)` for
a relation

**Errors**: a type the server does not know, with the message of the server naming the type and the ones a link
can be made with; a task that would wait for itself; a link that would close a circle, in which no task could be
started (a relation is not followed when a circle is looked for); a task the workspace does not have. Each is
the mistake of the caller, the tool answers it as a tool result and nothing is stored. A link the workspace holds
already is left as it is and answers like the first time.

**Example**:

```json
{
  "source_id": "def67890",
  "target_id": "abc12345",
  "connection_type": "blocker"
}
```

---

### UNIFIED TOOLS

#### 12. aktif_proje

**Purpose**: Manage the active project (unified handler for 3 operations)

**Parameters**:

- `action` (required): (set|get|clear)
- `project_id` (required for set): The ID of the project to set as active. The handler also takes it as `proje_id`

**Actions**:

- **set**: Set the active project. The project has to exist
- **get**: Show the active project with its ID, its description and how many tasks it holds, or that there is none
- **clear**: Clear the active project

**Examples**:

```json
// Set active project
{
  "action": "set",
  "project_id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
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

**Purpose**: Manage the hierarchy of tasks (unified handler for 3 operations)

**Parameters**:

- `action` (required): (create_subtask|change_parent|show)
- `task_id` (required for change_parent): The ID of the task to move. `show` takes the task here too
- `parent_id` (required for create_subtask): The ID of the parent task. `change_parent` takes the new parent
  here, empty or omitted for the root level. `show` takes the task to show here
- `title` (required for create_subtask): Title of the subtask
- `description` (optional for create_subtask): Description of the subtask
- `priority` (optional for create_subtask): Priority of the subtask (dusuk|orta|yuksek), `orta` when omitted
- `due_date` (optional for create_subtask): Due date of the subtask (YYYY-MM-DD)
- `tags` (optional for create_subtask): Tags of the subtask, one text with the tags separated by commas

**Actions**:

- **create_subtask**: Create a subtask under the parent, in the project of the parent, with the status `beklemede`.
  A `priority` outside the three values is refused and no subtask is created
- **change_parent**: Move the task under `parent_id`, or to the root level when it is empty or omitted. The new
  parent has to exist, it cannot be the task itself or one of its subtasks, and it has to be in the project of the
  task. `gorev_id` for the task and `new_parent_id` for the new parent, the names of an earlier version of the
  tool, are read as aliases: a declared name is read when it has a value, else its alias
- **show**: Show the hierarchy of the task: the tasks above it, how many subtasks it has and how many of them are
  completed, in progress or pending, the percentage completed, and its direct subtasks

**Examples**:

```json
// Create subtask
{
  "action": "create_subtask",
  "parent_id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Implement login validation",
  "description": "Add client-side validation for the login form"
}

// Change parent
{
  "action": "change_parent",
  "task_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "parent_id": "550e8400-e29b-41d4-a716-446655440000"
}

// Show hierarchy
{
  "action": "show",
  "parent_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

#### 14. gorev_bulk

**Purpose**: Perform an operation on many tasks at once

**Parameters**:

- `operation` (required): (transition|tag|update)
- `ids` (required): Array of the IDs of the tasks
- `data` (required): The fields of the operation. Every operation needs it, an operation without it is refused

The fields of `data` depend on the operation.

**Operation: update** changes every task with the same fields. `data` takes `status` (one of the four statuses),
`priority` (dusuk|orta|yuksek), `title` (not empty), `description` and `due_date` (YYYY-MM-DD). A field of
another name changes nothing; a value that is not valid fails for every task.

A `status` among the fields takes every task through the rules of a change of status, the ones of
`gorev_guncelle`: a task which waits for a task that is not completed is not started, and a task with a
subtask that is not completed does not complete. Such a task is among the failed ones, with the reason;
the other tasks are changed.

```json
{
  "operation": "update",
  "ids": ["550e8400-e29b-41d4-a716-446655440000", "7c9e6679-7425-40de-944b-e07fc1f90ae7"],
  "data": {
    "priority": "yuksek",
    "status": "devam_ediyor"
  }
}
```

**Operation: transition** moves every task to a new status. `data` takes `status` (required, one of the four
statuses; the handler also takes it as `new_status`), and the booleans `force` (skip the dependency check),
`check_dependencies` and `dry_run` (report, change nothing), all `false` when omitted.

```json
{
  "operation": "transition",
  "ids": ["550e8400-e29b-41d4-a716-446655440000", "7c9e6679-7425-40de-944b-e07fc1f90ae7"],
  "data": {
    "status": "devam_ediyor",
    "force": false,
    "check_dependencies": true,
    "dry_run": false
  }
}
```

**Operation: tag** adds, removes or replaces tags. `data` takes `tags` (required, an array of tag names) and the
tag operation under `operation` (add|remove|replace), which the handler also takes as `tag_operation` and which
is `add` when omitted, plus the boolean `dry_run`.

```json
{
  "operation": "tag",
  "ids": ["550e8400-e29b-41d4-a716-446655440000", "7c9e6679-7425-40de-944b-e07fc1f90ae7"],
  "data": {
    "tags": ["frontend", "urgent"],
    "operation": "add",
    "dry_run": false
  }
}
```

**Answers**: how many tasks were processed, how many succeeded, failed or got a warning, how long it took, and
the tasks that succeeded and failed with the reason of each failure.

---

#### 15. gorev_filter_profile

**Purpose**: Save, load, list or delete the filter profiles of the workspace. A profile is a set of search filters
stored under a name in the `filter_profiles` table, scoped to the workspace the way tasks are: a profile saved in
one workspace is not listed in another.

**Parameters**:

- `action` (required): (save|load|list|delete)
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

**Purpose**: Manage the Gorev extension in the IDEs installed on the machine the server runs on

**Parameters**:

- `action` (required): (detect|install|uninstall|status|update)
- `ide_type` (optional in the schema): (vscode|cursor|windsurf|all). `install` and `update` need it, `all` stands
  for every detected IDE; `uninstall` needs one of `vscode`, `cursor` or `windsurf` and refuses `all`; `detect`
  and `status` ignore it
- `extension_id` (optional for uninstall): The extension to remove; the Gorev extension when omitted

**Actions**:

- **detect**: The IDEs detected on the machine, each with its type, its executable and the paths of its
  configuration and its extensions, or that none was detected
- **install**: The latest release of the extension, asked of GitHub, installed into the IDE or into every detected
  IDE: the version and, per IDE, whether it succeeded
- **uninstall**: The extension removed from the IDE
- **status**: Per detected IDE, whether it has the extension and at which version, and whether the latest release
  is newer. The latest release is asked of GitHub; without the network the report goes on without it
- **update**: The latest release installed over the version the IDE has, the same answer as `install`

**Example**:

```json
{
  "action": "install",
  "ide_type": "all"
}
```

---

#### 17. gorev_context

**Purpose**: Manage the task the AI session works on

**Parameters**:

- `action` (required): (set_active|get_active|recent|summary)
- `task_id` (required for set_active): The ID of the task to set as active
- `limit` (optional for recent): How many tasks to show (default: 5)

**Actions**:

- **set_active**: Set the active task of the session and record that it was viewed. A task that is
  `beklemede` moves to `devam_ediyor` when it becomes the active one, unless it waits for a task
  that is not `tamamlandi`
- **get_active**: The active task with its status, its priority and its project, and its description, or that
  there is none
- **recent**: The tasks the session dealt with most recently
- **summary**: The active task, the project worked in, what the session created, updated and completed, the
  tasks to do next and the tasks that block

**Example**:

```json
{
  "action": "set_active",
  "task_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

#### 18. gorev_search

**Purpose**: Search tasks using NLP, advanced filters, or history

**Parameters**:

- `mode` (required): (nlp|advanced|history)
- `query` (optional): The search query; required in the nlp mode, optional in the advanced mode
- `filters` (optional): The filters of the advanced mode, each a text: `durum`, `oncelik`, `proje_id`, `etiket`,
  `son_tarih` (the values of `gorev_filter_profile` hold exactly these)
- `limit` (optional): How many searches the history mode shows (default: 20, at most 100)
- `max_results` (optional in the advanced mode): How many results the search returns at most (default: 50)
- `sort_by` (optional in the advanced mode): What the results are sorted by
  (relevance|created|updated|due_date|priority), `relevance` when omitted
- `sort_direction` (optional in the advanced mode): The direction of the sort (asc|desc), `desc` when omitted
- `use_fuzzy_search` (optional in the advanced mode): Whether the fuzzy search runs when the full-text search finds
  fewer than half of `max_results` (default: `true`)
- `fuzzy_threshold` (optional in the advanced mode): The similarity a fuzzy match needs, a number from 0.0 to 1.0
  (default: 0.6)

A `sort_by` or a `sort_direction` outside its values is refused. Completed tasks are in the results.

**Beyond the schema**: the handler reads the query under the name `arama_metni` too.

**Mode: nlp** (Natural Language Processing)

Understands natural language queries:

```json
{
  "mode": "nlp",
  "query": "kullanıcı kayıt formu"
}
```

A query only reads: it changes no task. It is answered with the tasks of the workspace which the query names.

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

The query is parsed this way when `filters` is not given. The answer shows the query, how many results there were,
how long it took, whether the fuzzy search was used, and the five best results.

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

---

### FILE WATCHER TOOLS

The four tools answer that the file watcher is unavailable when it could not be started.

When a change updates the status of a task (see `gorev_file_watch_stats`), a task which is `beklemede`
moves to `devam_ediyor`, unless it waits for a task that is not `tamamlandi`: the rule of a change of
status holds (see `gorev_guncelle`).

#### 19. gorev_file_watch_add

**Purpose**: Add a file path to the paths watched for a task

**Parameters**:

- `task_id` (required): The ID of an existing task
- `file_path` (required): Path of the file to watch

**Example**:

```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
  "file_path": "/path/to/project/tasks.md"
}
```

---

#### 20. gorev_file_watch_remove

**Purpose**: Remove a file path from the paths watched for a task

**Parameters**:

- `task_id` (required): The ID of the task
- `file_path` (required): Path of the file to remove from the watch

**Example**:

```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
  "file_path": "/path/to/project/tasks.md"
}
```

---

#### 21. gorev_file_watch_list

**Purpose**: List the watched file paths

**Parameters**:

- `task_id` (optional): The ID of the task whose paths to list; without it every watched path is listed with
  its tasks

**Output**: The paths watched for the task, with the title of the task, or that it has none. Without `task_id`,
every watched path with the tasks it belongs to, or that none is watched.

**Example**:

```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

#### 22. gorev_file_watch_stats

**Purpose**: Show the statistics and the configuration of the file watcher

**Parameters**: None required

**Output**: How many paths are watched and for how many tasks; then the configuration: whether a change updates
the status of the task, the debounce duration, the maximum file size, the watched extensions and the ignored
patterns.

**Example**:

```json
{}
```

---

### SPECIAL TOOLS

#### 23. ozet_goster

**Purpose**: Show the summary of the workspace

**Parameters**: None required

**Output**: The number of projects and of tasks, the tasks per status (`beklemede`, `devam_ediyor`,
`tamamlandi`) and the tasks per priority (`yuksek`, `orta`, `dusuk`).

**Example**:

```json
{}
```

---

#### 24. gorev_suggestions

**Purpose**: Get suggestions for what to do next, from the tasks of the workspace

**Parameters**:

- `limit` (optional): How many suggestions to return at most (default: 10)
- `types` (optional): The types of suggestions to return, an array of `deadline_risk`, `next_action`,
  `similar_task` and `template`; every type when omitted

**Output**: How many suggestions there are and how long they took, grouped by type: a task at risk of missing its
due date, the next action to take, a task similar to the active one and a template that fits. Each shows its
priority, its title, its description, the action to take, a confidence and the task it is about.

**Example**:

```json
{}
```

---

#### 25. gorev_export

**Purpose**: Write the tasks of the workspace to a file on the machine the server runs on.
A JSON file is what `gorev_import` reads. A CSV file holds one row per task, for a
spreadsheet.

**Parameters**:

- `output_path` (required): Path of the file to write. A missing directory is created
- `format` (optional): (json|csv), `json` by default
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
- `import_mode` (optional): (merge), the only mode. An import never replaces the
  data of the workspace, and it is atomic: it runs in one transaction, so a step
  which fails rolls every step back and leaves nothing behind
- `conflict_resolution` (optional): (skip|overwrite|prompt), `skip` by default, see below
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

- `action` (required): (configure|chat|suggest|analyze|decompose|search|estimate|status)
- `project_id` (optional): the project the action works on; the active project when omitted
- `provider` (configure): (openrouter|anannas)
- `api_key` (configure): the key of the provider
- `model` (configure, optional): the model identifier, `openai/gpt-4o-mini` by default
- `temperature` (configure, optional): 0.7 by default
- `max_tokens` (configure, optional): 2000 by default
- `message` (chat): the message to send
- `max_results` (suggest, optional): 10 by default
- `context` (suggest, optional): text the suggestions take into account
- `task_id` (decompose): the ID of the task to split
- `max_depth` (decompose, optional): 3 by default
- `title` (estimate): the title of the task to estimate
- `description` (estimate, optional): what the estimate is based on
- `tags` (estimate, optional): what the estimate is based on, an array of tag names
- `query` (search): the search text
- `limit` (search, optional): 10 by default

**Actions**:

- `configure` registers the provider in the running process, which checks the provider, the
  key and the network, then stores the provider, the key and the model for the project in
  the database. The key is sealed before it is stored, with a key kept in
  `~/.gorev-daemon/ai.key`, a file which only its owner reads: a database which is copied
  alone gives no key away. The answer names the project, the provider and the model. A
  provider the process cannot register answers with the error of the provider, and nothing is
  stored; so does a key which cannot be sealed, with the cause.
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
  configuration is not an error: the answer says so. A key which cannot be opened, as on a
  machine the database was copied to, adds a line which says so.

**Configuration**: `chat`, `suggest`, `analyze`, `decompose` and `estimate` need a
configuration for the project. A process holds the configurations it registered itself,
so each action loads the one of the database first, and opens its key with the key file of
the user (`GOREV_SECRET_KEY_FILE` names another file). A project without one answers
`AI is not configured for this project. Call gorev_ai with action=configure first.`
A saved configuration the process cannot register answers with the error of the provider,
and `search` goes on without it. A key which cannot be opened, without that file, is
answered with the file and with the advice to configure the provider again, and `search`
goes on without it too. A parameter an action needs and the request does not give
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

A key which cannot be opened adds one line after `Model`:

```text
Project: 3f2a9c1e-5b7d-4e6f-8a9b-0c1d2e3f4a5b
Configured: yes
Provider: openrouter
Model: openai/gpt-4o-mini
Key: cannot be opened on this machine, configure the provider again with gorev_ai action=configure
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
  "task_id": "550e8400-e29b-41d4-a716-446655440000",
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

### v0.19.0 (December 29, 2026) - A Search in Natural Language Only Reads

- **gorev_search** (`nlp`): a query changes no task, and a phrase is answered as it asks, the same way at every
  run: `yüksek öncelik` gives the tasks of high priority and `tamamlanmamış` those which are pending or in
  progress. The action of a query is the phrase it names first, as a word of its own
- **Every tool**: a whole answer is built in the language of the call, and `initialize` names the version of the
  build
- **gorev_file_watch_list**: a path which the file system cannot watch any more is not listed
- **gorev_export**, **gorev_import**: `~` in a path is the home directory of the process

### v0.18.1 (December 25, 2026) - A Kept Subtask Is Shown Under Its Parent, and the Key of a Provider Is Sealed

- **gorev_listele**: a subtask which `status`, `filter` or `tag` keeps is shown under its parent, and that one
  under its own, up to a root task; the parent tells of the tasks it waits for as a task which is kept does
- **gorev_guncelle**, **gorev_bagimlilik_ekle**: a description which names one value of an enum names them
  all; a test reads the description of every tool against the enums of its schema
- **templateden_gorev_olustur**: a field which is not required and has no default takes an empty value, so
  the task holds no placeholder
- **gorev_ai**: the key of a provider is sealed before it is stored, with a key file outside the database;
  `status` names a key which cannot be opened, and the provider is configured again

### v0.18.0 (December 20, 2026) - A Task Is Named by the Start of Its ID, and the Documents Follow the Registry

- **Task IDs**: a tool which takes the ID of a task takes its full ID or the first 8 or more
  characters of it when exactly one task has them; a start which names more than one task is
  refused, naming them, and a task which is not there is answered by the ID as it was given
- **proje_gorevleri**: lists the cancelled tasks of the project too, and a page beyond the last
  task answers "No more tasks available"
- **gorev_sil**: the message of a missing confirmation names `confirm`
- **templateden_gorev_olustur**: a required field is given even when it has a default
- **gorev_guncelle**: a status and a priority are checked by the validators of the schema, and the
  call reads the ID of the task alone before it updates
- **A mistake of the caller**: what the caller gets wrong, a start over a task that is not
  completed, a completion over subtasks, a move that would close a circle or a priority outside
  the three, is answered with its message alone, in place of a failure of the operation around it
- **gorev_detay**: the counts of the links come from the links it reads once; **proje_gorevleri**:
  a page is written in one pass over the tasks, ordered by the groups of their status
- **gorev_detay**: a task which the task waits for is one line, `- ⏳ Title (`status`)`, with the
  mark of its completion. It was written as a list item inside a list item
- **gorev_detay**, **gorev_context**: a task which waits for a task that is not completed is not
  started by a view or by becoming the active task. It was started; a task with nothing holding
  it back still is
- **templateden_gorev_olustur**: the rules of the fields of a template are the rules of the
  data layer, which a route of the REST API goes through too. A date field in another form
  than `YYYY-MM-DD` is refused; it was left out of the task
- **gorev_context**: the summary counts the tasks which the tools created, updated and
  completed. No tool recorded what it did, so the counts stayed at zero. An operation of
  `gorev_bulk` counts too
- **gorev_bulk** (`update`) and the file watcher: a status is written through the rules of a change of
  status, as `gorev_guncelle` writes it. A task which waits for a task that is not completed is not
  started by a change of a watched file, by the update of many tasks or by a query of natural
  language, and the update and a query do not complete a task with a subtask that is not completed;
  all three wrote the status without the rules
- **gorev_ai**: one tool with eight actions, the 27th tool
- **Parameter names**: this reference, the user guide and the Turkish reference name the parameters and the values
  the schemas do; a test in package `mcp` keeps the three documents in line with the registry
- **Beyond the schema**: where a handler reads a parameter the schema does not declare, the documents say so
  apart from the parameter list

### v0.17.0 (December 24, 2025) - The Tools Are Unified, and the Daemon Knows Its Clients

The version has no release of its own: it ships with v0.18.0.

- **Tool unification**: 23 tools give way to seven which take an `action`, or a `mode` for
  `gorev_search`, and `gorev_suggestions` is new: the server registers 26 tools in place of
  the 41 of v0.16.3. The changelog names the tool each one replaces
- **Parameter names**: the parameters of the tools are named in English; Beyond the schema
  names, per tool, the ones a handler still reads
- **Client Tracking System**: New `/api/v1/daemon/clients/*` endpoints and
  `/api/v1/daemon/heartbeat` for multi-client support
- **MCP Proxy Registration**: MCP clients register with daemon, send heartbeat every 60s
- **Smart Shutdown**: VS Code extension now checks active clients before stopping daemon
- **Enhanced Summary Dashboard**: New HTML dashboard with progress bars and due date summary
- **gorev_guncelle**: takes a priority next to a status

### v0.16.3 (October 7, 2025) - Daemon Architecture & Multi-Client Support

- The server runs as a daemon which many MCP clients share, and the extension starts it
- The npm package keeps a binary only when it has the version of the package, so that an
  upgrade installs the new binary
- The tools are those of v0.15.24: 41

### v0.16.0 (September 30, 2025) - Embedded Web UI, Multi-Workspace Support, REST API

- The Web UI, embedded in the binary, and the REST API it uses; the extension talks to
  the server through the REST API
- The tools are those of v0.15.24: 41

---

## 🔗 Related Documentation

- [Daemon Architecture](../architecture/daemon-architecture.md)
- [MCP Configuration Examples](../guides/mcp-config-examples.md)
- [VS Code extension](../../gorev-vscode/README.md)
- [MCP Tools, the user guide](../guides/user/mcp-tools.md) (Turkish)
- [MCP Araçları, the reference in Turkish](../../gorev-mcpserver/docs/mcp-araclari.md)
- [CHANGELOG](../../CHANGELOG.md)

---

**Note**: This documentation reflects v0.19.0, checked against the registry and the handlers.
