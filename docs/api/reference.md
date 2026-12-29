# Gorev API Reference

**Last Updated**: December 18, 2026
**Applies to**: v0.19.0

The data models of the Gorev server, its command line, its configuration, its internationalization and
its database. The two interfaces that hand out the data models are documented apart, and this page does
not repeat them:

- the 27 MCP tools, with the parameters of every tool, in the [MCP Tools Reference](MCP_TOOLS_REFERENCE.md)
- the 37 REST routes, with the JSON of every answer, in the [REST API Reference](rest-api-reference.md)

## Table of Contents

- [Data Models](#data-models)
- [MCP Protocol](#mcp-protocol)
- [CLI Commands](#cli-commands)
- [Configuration](#configuration)
- [Internationalization](#internationalization)
- [Database Schema](#database-schema)
- [WebSocket Events](#websocket-events)
- [Error Handling](#error-handling)

## Data Models

The structs of package `gorev` (`gorev-mcpserver/internal/gorev/modeller.go` and
`ai_context_yonetici.go`) with the names their JSON uses. The REST API answers with these names;
the MCP tools render the same data as text.

- Values of a status are `beklemede`, `devam_ediyor`, `tamamlandi` and `iptal`.
- Values of a priority are `dusuk`, `orta` and `yuksek`.
- Timestamps are RFC 3339, dates `YYYY-MM-DD`.
- IDs are UUID strings. A task is named by its full ID, or by its first eight or more characters when no
  other task shares them; a start that names more than one task is answered with 400 and the tasks it
  names, a start that names none with 404.
- Three parts of the JSON keep Turkish names because the VS Code extension reads them: `proje_id` and
  `proje_name` of a task, the `bagimliliklar` list of a task and the `gorev` key of a hierarchy.

### Task (Gorev)

```go
type Gorev struct {
    ID          string     `json:"id"`
    Title       string     `json:"title"`
    Description string     `json:"description"`
    Status      string     `json:"status"`
    Priority    string     `json:"priority"`
    ProjeID     string     `json:"proje_id,omitempty"`
    ProjeName   string     `json:"proje_name,omitempty"`
    ParentID    string     `json:"parent_id,omitempty"`
    WorkspaceID string     `json:"workspace_id,omitempty"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
    DueDate     *time.Time `json:"due_date,omitempty"`
    Tags        []*Etiket  `json:"tags,omitempty"`
    Subtasks    []*Gorev   `json:"subtasks,omitempty"`
    Level       int        `json:"level,omitempty"`
    DependencyCount            int            `json:"dependency_count"`
    UncompletedDependencyCount int            `json:"uncompleted_dependency_count"`
    DependentOnThisCount       int            `json:"dependent_on_this_count"`
    Bagimliliklar              []Bagimlilik   `json:"bagimliliklar,omitempty"`
}
```

| JSON field                     | Type   | Description                                                       |
|--------------------------------|--------|-------------------------------------------------------------------|
| `id`                           | string | UUID of the task                                                 |
| `title`                        | string | Title of the task                                                 |
| `description`                  | string | Markdown                                                          |
| `status`                       | string | One of the four statuses                                         |
| `priority`                     | string | `dusuk`, `orta` or `yuksek`                                      |
| `proje_id`                     | string | Project; left out without a project                              |
| `proje_name`                   | string | Name of the project, on reads that load it                       |
| `parent_id`                    | string | Parent task; left out for a task at the root                     |
| `workspace_id`                 | string | Workspace, in list responses                                     |
| `created_at`, `updated_at`     | string | RFC 3339                                                          |
| `due_date`                     | string | Left out without a due date                                      |
| `tags`                         | list   | Tags as `{ "id", "name" }`; left out without tags                |
| `subtasks`                     | list   | Direct subtasks, on reads that load them                         |
| `level`                        | number | Depth in a tree, on reads that build one                         |
| `dependency_count`             | number | Tasks this task waits for                                        |
| `uncompleted_dependency_count` | number | Of those, the ones that are not completed                        |
| `dependent_on_this_count`      | number | Tasks that wait for this task                                    |
| `bagimliliklar`                | list   | The tasks that wait for this one, as `Bagimlilik`                |

### Bagimlilik

One entry of `bagimliliklar`.

```go
type Bagimlilik struct {
    KaynakID    string `json:"kaynak_id"`
    HedefID     string `json:"hedef_id"`
    BaglantiTip string `json:"baglanti_tip"`
    HedefBaslik string `json:"hedef_baslik,omitempty"`
    HedefDurum  string `json:"hedef_durum,omitempty"`
}
```

`hedef_id` is the task that waits for the task whose detail holds the entry; `kaynak_id` is that task.

### Link (Baglanti)

A link between two tasks: the source task is done first and the target task waits for it, unless the
type is a relation (`related`, `iliskili`), which only says that the two tasks have to do with each other.

```go
type Baglanti struct {
    ID             string `json:"id"`
    SourceID       string `json:"source_id"`
    TargetID       string `json:"target_id"`
    ConnectionType string `json:"connection_type"`
}
```

The REST route `GET /api/v1/tasks/:id/dependencies` answers with the same link under other names:
`source_id`, `target_id`, `connection_type`, `source_title`, `source_status`, `target_title` and
`target_status`.

### Tag (Etiket)

```go
type Etiket struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}
```

### Project (Proje)

```go
type Proje struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Definition  string    `json:"definition"`
    WorkspaceID string    `json:"workspace_id,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    TaskCount   int       `json:"task_count"`
}
```

`task_count` is only filled in the list of projects.

### Summary (Ozet)

The counts of `ozet_goster` and of `GET /api/v1/summary`.

```go
type Ozet struct {
    TotalProjects       int `json:"total_projects"`
    TotalTasks          int `json:"total_tasks"`
    PendingTasks        int `json:"pending_tasks"`
    InProgressTasks     int `json:"in_progress_tasks"`
    CompletedTasks      int `json:"completed_tasks"`
    HighPriorityTasks   int `json:"high_priority_tasks"`
    MediumPriorityTasks int `json:"medium_priority_tasks"`
    LowPriorityTasks    int `json:"low_priority_tasks"`
}
```

### Task Template (GorevTemplate)

```go
type GorevTemplate struct {
    ID                  string            `json:"id"`
    Name                string            `json:"name"`
    Definition          string            `json:"definition"`
    Alias               string            `json:"alias"`
    DefaultTitle        string            `json:"default_title"`
    DescriptionTemplate string            `json:"description_template"`
    Fields              []TemplateAlan    `json:"fields"`
    SampleValues        map[string]string `json:"sample_values"`
    Category            string            `json:"category"`
    Active              bool              `json:"active"`
    LanguageCode        string            `json:"language_code"`
    BaseTemplateID      *string           `json:"base_template_id"`
}
```

`fields` and `sample_values` are never `null`: a template without them has `[]` and `{}`. Each built-in
template exists once per language (`language_code` `tr` or `en`); `base_template_id` groups the versions.
The title and the description of a task created from the template are built from `default_title` and
`description_template` by replacing `{{field}}` with its value. The built-in templates answer to the
aliases `bug`, `feature`, `debt`, `research`, `bug2`, `spike`, `performance`, `security` and `refactor`.

### Template Field (TemplateAlan)

```go
type TemplateAlan struct {
    Name     string   `json:"name"`
    Type     string   `json:"type"`
    Required bool     `json:"required"`
    Default  string   `json:"default"`
    Options  []string `json:"options,omitempty"`
}
```

The field names are the same in every language, so `templateden_gorev_olustur` takes the values under
them. A `select` field takes one of `options`; a field with a `default` may be left out.

### Hierarchy (GorevHiyerarsi)

```go
type GorevHiyerarsi struct {
    Gorev              *Gorev   `json:"gorev"`
    ParentTasks        []*Gorev `json:"parent_tasks,omitempty"`
    TotalSubtasks      int      `json:"total_subtasks"`
    CompletedSubtasks  int      `json:"completed_subtasks"`
    InProgressSubtasks int      `json:"in_progress_subtasks"`
    PendingSubtasks    int      `json:"pending_subtasks"`
    ProgressPercentage float64  `json:"progress_percentage"`
}
```

`GET /api/v1/tasks/:id/hierarchy` answers with the counters and the percentage; `parent_tasks` is left
out there.

### File Watch (FileWatch) and File Change (FileChange)

```go
type FileWatch struct {
    ID        string    `json:"id"`
    FilePath  string    `json:"file_path"`
    TaskID    string    `json:"task_id"`
    Active    bool      `json:"active"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type FileChange struct {
    ID         string    `json:"id"`
    WatchID    string    `json:"watch_id"`
    ChangeType string    `json:"change_type"`
    Timestamp  time.Time `json:"timestamp"`
}
```

`change_type` is `created`, `modified` or `deleted`.

### AI Context

What `gorev_context` reads and writes. The [AI Context Management guide](../guides/features/ai-context-management.md)
shows how to use it.

```go
type AIInteraction struct {
    ID         string    `json:"id"`
    GorevID    string    `json:"gorev_id"`
    ActionType string    `json:"action_type"`
    Context    string    `json:"context,omitempty"`
    Timestamp  time.Time `json:"timestamp"`
}

type AIContext struct {
    ActiveTaskID string                 `json:"active_task_id,omitempty"`
    RecentTasks  []string               `json:"recent_tasks"`
    SessionData  map[string]interface{} `json:"session_data"`
    LastUpdated  time.Time              `json:"last_updated"`
}
```

- `AIInteraction` is one thing an assistant did to a task: `viewed`, `created`, `updated`, `completed`,
  `set_active` or `bulk_operation`, with the context as JSON text.
- `AIContext` holds the active task and the ten most recent task IDs of a workspace. The workspace holds
  one row.

The summary of the `summary` action is built from them:

```go
type AIContextSummary struct {
    ActiveTask     *Gorev   `json:"active_task,omitempty"`
    RecentTasks    []*Gorev `json:"recent_tasks"`
    WorkingProject *Proje   `json:"working_project,omitempty"`
    SessionSummary struct {
        Created   int `json:"created"`
        Updated   int `json:"updated"`
        Completed int `json:"completed"`
    } `json:"session_summary"`
    NextPriorities []*Gorev `json:"next_priorities"`
    Blockers       []*Gorev `json:"blockers"`
}
```

`session_summary` counts the interactions of the last 50; `next_priorities` holds at most five
`beklemede` tasks of `yuksek` priority and `blockers` at most five `beklemede` tasks that wait for a task
that is not completed.

## MCP Protocol

### Transport

The MCP server speaks on stdio. `gorev serve` starts it together with the REST API and the Web UI. With
the daemon, a client starts `gorev mcp-proxy` instead: the proxy finds the daemon or starts it, registers
the workspace of the current directory, and forwards the MCP messages to the daemon over HTTP
(`POST /api/v1/mcp/:tool`). Several clients can connect to one daemon this way. The
[Daemon Architecture](../architecture/daemon-architecture.md) describes the mechanism.

### Response Format

Every tool answers with text in the `content` of the result. `gorev_guncelle` with a priority, for example:

```json
{
  "content": [
    {
      "type": "text",
      "text": "✅ Task updated (ID: 550e8400-e29b-41d4-a716-446655440000)\nPriority: yuksek"
    }
  ]
}
```

No tool returns structured content. An assistant reads the text.

### The 27 Tools

The registry (`gorev-mcpserver/internal/mcp/tool_registry.go`) defines these tools, and only these:

- Core: `gorev_listele`, `gorev_detay`, `gorev_guncelle`, `gorev_duzenle`, `gorev_sil`, `template_listele`,
  `templateden_gorev_olustur`, `proje_listele`, `proje_olustur`, `proje_gorevleri`,
  `gorev_bagimlilik_ekle`
- Unified, one tool per group of actions: `aktif_proje`, `gorev_bulk`, `gorev_hierarchy`,
  `gorev_filter_profile`, `gorev_ide`, `gorev_context`, `gorev_search`
- File watcher: `gorev_file_watch_add`, `gorev_file_watch_remove`, `gorev_file_watch_list`,
  `gorev_file_watch_stats`
- Special: `ozet_goster`, `gorev_suggestions`, `gorev_export`, `gorev_import`, `gorev_ai`

The parameters, the values, the answers and the errors of each tool are in the
[MCP Tools Reference](MCP_TOOLS_REFERENCE.md). A client whose configuration names the tools it may call
without asking, as Kilo Code does with `alwaysAllow`, has to name them the way this list does: a name
the registry does not have lets the client call nothing. The
[MCP Configuration Examples](../guides/mcp-config-examples.md) show such a list.

## CLI Commands

`gorev` is a Cobra command line; `npx @mehmetsenol/gorev-mcp-server` runs the same binary. Every command
takes `--lang tr|en`, see [Internationalization](#internationalization).

### Server and Daemon

```bash
# The MCP server on stdio, with the REST API and the Web UI on port 5082
gorev serve [--debug] [--api-port 5082] [--no-api] [--mode local|centralized] [--db-path PATH]

# The daemon alone: the REST API and the Web UI, no stdio
gorev daemon [--port 5082] [--detach] [--mode local|centralized] [--db-path PATH]
gorev daemon-status
gorev daemon-stop

# The MCP proxy: stdio for a client, forwarded to the daemon
gorev mcp-proxy [--debug]
```

- `--debug` of `serve` logs what the server does; the daemon writes its log to the terminal it runs in,
  or nowhere when it is detached with `--detach`.
- `--mode local` keeps a database per workspace (`.gorev/gorev.db`); `--mode centralized` keeps one
  database for every workspace, at `--db-path` or `/data/gorev.db`. The environment variables
  `GOREV_MODE` and `GOREV_DB_PATH` say the same.
- `daemon` takes the same `--port` as `serve` does with `--api-port`.
- `daemon-stop` asks the daemon to end and waits up to 30 seconds before killing it. Windows sends no signal to
  a process: there the daemon is killed at once.

### Database and Templates

```bash
gorev init [--global]          # Create .gorev/gorev.db in the current directory, or ~/.gorev/gorev.db
gorev template list [category]
gorev template show <template-id-or-alias>
gorev template init            # Create the default templates that are missing
gorev template aliases
gorev seed-test-data [--lang tr|en] [--minimal] [--force]
```

### Calling Tools from the Command Line

```bash
# The tools the registry defines, with their parameters
gorev mcp list

# Call a tool: name=value for each parameter, or one JSON object for all of them
gorev mcp call <tool> [param=value...] [--json] [--debug]
gorev mcp call gorev_search mode=advanced 'filters={"durum":"beklemede","oncelik":"yuksek"}'
gorev mcp call templateden_gorev_olustur template_id=bug 'values={"title":"Login button","module":"auth"}'

# Shortcuts
gorev mcp list-tasks [--all-projects] [--status STATUS] [--limit 50] [--offset 0]
gorev mcp create-task --template=<template-id-or-alias> [--title T] [--description D] [--priority P] [--value NAME=VALUE...]
gorev mcp task-detail <task-id>
gorev mcp projects
```

Each parameter of `call` is `name=value` and takes the type which the schema of the tool declares for its
name, the type `gorev mcp list` shows: an object or an array is JSON, a boolean is `true` or `false`, a
number is written as JSON writes it, and a text stays as it is written, whatever it looks like. One
argument which is a JSON object holds every parameter. A tool the server does not register, an argument
which is not `name=value` and a value of another type are refused by name, before anything is opened.

The shortcuts call the same tools with the names of their schema. `list-tasks` passes its flags to
`gorev_listele` as `status`, `all_projects`, `limit` and `offset`. `create-task` passes its flags to
`templateden_gorev_olustur` as the values of the fields of the template: `--title`, `--description` and
`--priority` for the fields of these names, and `--value name=value` for every other field. The task
goes to the active project. When a field the template needs is missing, the tool names the fields; the
`call` form above takes every field in one JSON object.

### IDE Extensions

```bash
gorev ide detect
gorev ide install [vscode|cursor|windsurf|all]
gorev ide uninstall <vscode|cursor|windsurf>
gorev ide status
gorev ide update [vscode|cursor|windsurf|all]
gorev ide config
gorev ide config set <key> <value>
```

`config set` takes `auto_install`, `auto_update` and `disable_prompts` with `true` or `false`, and
`check_interval` with a duration such as `24h`. The commands do what the actions of `gorev_ide` do; the
latest release is asked of GitHub.

### Version

```bash
gorev version
```

## Configuration

### Environment Variables

| Variable                   | Read by                                 | Default   | Values                            |
|----------------------------|-----------------------------------------|-----------|-----------------------------------|
| `GOREV_LANG`               | the server, every command               | `tr`      | `en`, `tr`                        |
| `GOREV_DB_PATH`            | `serve`, `daemon`, the commands that open the database |     | a path to a database file         |
| `GOREV_ROOT`               | the database lookup                     |           | a directory holding `gorev.db`    |
| `GOREV_MODE`               | `serve`, `daemon`                       | `local`   | `local`, `centralized`            |
| `GOREV_WORKSPACE_ID`       | `serve` in centralized mode             | `default` | a workspace ID                    |
| `GOREV_MCP_CONNECTION_MODE`| `mcp-proxy`                             | `auto`    | `auto`, `local`, `docker`, `remote` |
| `GOREV_API_HOST`           | `serve`, `daemon`, `mcp-proxy`          | `127.0.0.1` | an address of this machine, of a network, or a name |
| `GOREV_API_PORT`           | `serve`, `daemon`, `mcp-proxy`          | `5082`    | a port                            |
| `GOREV_SECRET_KEY_FILE`    | the server, when it stores or opens an AI key | `~/.gorev-daemon/ai.key` | a path to a key file    |
| `GOREV_DOCKER_COMPOSE_FILE`| `mcp-proxy` in docker mode              | `./docker-compose.yml` | a path to a compose file |
| `GOREV_SERVER_PATH`         | `mcp-proxy` in local mode               | `gorev`   | the path to the `gorev` binary    |

No variable names a log level or a data directory: `GOREV_DEBUG`, `GOREV_LOG_LEVEL` and `GOREV_DATA_DIR` are not
read. Debug messages come from the `--debug` flag of `serve`, `mcp` and `mcp-proxy`, and the database from
`GOREV_DB_PATH` or the lookup below.

`GOREV_API_HOST` names the address of the REST API. `serve` and `daemon` listen on it, or on the loopback
interface `127.0.0.1` when it is not set; `0.0.0.0` and `::` listen on every interface, IPv4 and IPv6. The API
has no login. The lock file, `mcp-proxy` and `daemon-status` reach a daemon on this machine through the address
the variable names, or through `localhost` when it is not set or names every interface.

`GOREV_SECRET_KEY_FILE` names the file which holds the key that seals the keys of the AI
providers before they are stored. The file is made when the first key is stored, and only
its owner reads it. A stored key cannot be opened without it, on another machine or for
another user: configure the provider again there.

The database is looked for in this order, and the first one found is used: the file `GOREV_DB_PATH`
names; `.gorev/gorev.db` in the current directory and in its parents up to three levels up;
`~/.gorev/gorev.db`; `gorev.db` under `GOREV_ROOT` when it is set, then next to the binary and in a few
directories above it. When none exists, a new database is made under `GOREV_ROOT`, in the project
root the binary sits in, or in the current directory, by the commands which make one, as `init` and
`serve`. The commands of `gorev mcp` read a database and make none: where there is none they say so,
and that `gorev init` makes it.

`mcp-proxy` finds the daemon through its lock file (`~/.gorev-daemon/.lock`). Without a daemon it
starts one the way `GOREV_MCP_CONNECTION_MODE` says: `remote` connects to `GOREV_API_HOST` and
`GOREV_API_PORT`, `docker` runs `docker-compose` on `GOREV_DOCKER_COMPOSE_FILE`, `local` starts
`GOREV_SERVER_PATH daemon --detach` on `GOREV_API_PORT`, and `auto` goes to remote when `GOREV_API_HOST` names
another machine, then tries docker when `docker-compose` and a compose file are there, then local.

### Flags and Environment

A flag wins over the environment: `--mode` over `GOREV_MODE`, `--db-path` over `GOREV_DB_PATH` in
centralized mode, `--api-port` and `--port` over `GOREV_API_PORT`, `--lang` over `GOREV_LANG`.

## Internationalization

Every message of the tools, the command line and the templates comes in Turkish and in English. The
language of the process is resolved once, at start, in this order:

1. the `--lang` flag of the command
2. the `GOREV_LANG` environment variable
3. the first two characters of the `LANG` environment variable, when they name a supported language
4. Turkish

The REST API can change the language of the MCP answers at run time with `POST /api/v1/language`; the
Web UI does so. A restart sets it back to what the environment says. The templates follow the
`Accept-Language` header of a REST request and the language of the process for the MCP tools.

```bash
GOREV_LANG=en gorev serve
gorev --lang en serve
```

## Database Schema

SQLite. The migrations in `gorev-mcpserver/internal/veri/migrations/` create the tables and are embedded
in the binary; `gorev init` and the first start of the server run them. The names of the tables stay
Turkish; the names of the columns are English since v0.17.0.

### Tasks, Projects and Tags

| Table               | Columns                                                                                                    |
|---------------------|------------------------------------------------------------------------------------------------------------|
| `gorevler`          | `id`, `title`, `description`, `status`, `priority`, `project_id`, `parent_id`, `created_at`, `updated_at`, `due_date`, `last_ai_interaction`, `estimated_hours`, `actual_hours`, `workspace_id` |
| `projeler`          | `id`, `name`, `definition`, `created_at`, `updated_at`, `workspace_id`                                    |
| `etiketler`         | `id`, `name`, `workspace_id`                                                                              |
| `gorev_etiketleri`  | `task_id`, `tag_id` (primary key together)                                                                 |
| `aktif_proje`       | `id` (always 1), `project_id`, `workspace_id`                                                              |
| `baglantilar`       | `id`, `source_id`, `target_id`, `connection_type`, `workspace_id`                                         |

The view `gorev_hiyerarsi` lists every task with its `level` below its root, through a recursive query.

### Templates

| Table               | Columns                                                                                                    |
|---------------------|------------------------------------------------------------------------------------------------------------|
| `gorev_templateleri`| `id`, `name`, `definition`, `default_title`, `description_template`, `fields` (JSON), `sample_values` (JSON), `category`, `active`, `created_at`, `updated_at`, `alias`, `language_code`, `base_template_id`, `workspace_id` |

### Search

| Table             | Columns                                                                                                      |
|-------------------|--------------------------------------------------------------------------------------------------------------|
| `gorevler_fts`    | FTS5 virtual table: `task_id`, `title`, `description`, `tags`; triggers keep it in step with `gorevler` and `gorev_etiketleri` |
| `filter_profiles` | `id` (integer), `name`, `description`, `filters` (JSON), `search_query`, `is_default`, `use_count`, `last_used_at`, `created_at`, `updated_at`, `workspace_id` |
| `search_history`  | `id` (integer), `query`, `filters` (JSON), `result_count`, `execution_time_ms`, `created_at`, `workspace_id` |

`gorev_search` in the advanced mode and the nlp mode query `gorevler_fts`. `gorev_filter_profile` stores
its profiles in `filter_profiles` and `gorev_search` in the history mode reads `search_history`.
Migration 000018 drops `gorevler_search`, the table migration 000010 made for a search that
never ran on it.

### AI Context and AI Providers

| Table                 | Columns                                                                                                      |
|-----------------------|--------------------------------------------------------------------------------------------------------------|
| `ai_interactions`     | `id` (integer), `task_id`, `action_type`, `context`, `timestamp`, `workspace_id`                             |
| `ai_context`          | `id` (always 1), `active_task_id`, `recent_tasks` (JSON), `session_data` (JSON), `last_updated`, `workspace_id` |
| `ai_providers`        | `id`, `project_id`, `provider`, `api_key_encrypted`, `model`, `temperature`, `max_tokens`, `created_at`, `updated_at`, `workspace_id` |
| `ai_models`           | `id`, `provider`, `model_id`, `model_name`, `context_window`, `input_price`, `output_price`, `cached_at` |
| `ai_operations`       | `id`, `project_id`, `operation`, `provider`, `model`, `input_tokens`, `output_tokens`, `total_cost`, `duration_ms`, `success`, `error_message`, `created_at`, `workspace_id` |
| `ai_prompt_templates` | `id`, `operation`, `language_code`, `template_name`, `system_prompt`, `user_prompt_template`, `variables`, `active`, `created_at`, `updated_at` |

`ai_context` holds one row per workspace; `action_type` is one of `viewed`, `created`, `updated`,
`completed`, `set_active` and `bulk_operation`. `ai_providers` is what `gorev_ai` configures.

### File Watcher

| Table                | Columns                                                                                                      |
|----------------------|--------------------------------------------------------------------------------------------------------------|
| `task_file_paths`    | `id` (integer), `task_id`, `file_path`, `created_at`, `updated_at`; `task_id` and `file_path` are unique together |
| `file_watcher_config`| `id` (always 1), `enabled`, `watched_extensions` (JSON), `ignore_patterns` (JSON), `auto_update_status`, `debounce_duration_ms`, `max_file_size_bytes`, `created_at`, `updated_at` |

## WebSocket Events

The daemon and `gorev serve` accept WebSocket connections on `/ws`. Every change to a task, a project
or a template is broadcast to the clients of its workspace as one JSON object:

```go
type ChangeEvent struct {
    Type        string                 `json:"type"`
    WorkspaceID string                 `json:"workspace_id"`
    EntityID    string                 `json:"entity_id,omitempty"`
    EntityType  string                 `json:"entity_type,omitempty"`
    Action      string                 `json:"action,omitempty"`
    Data        map[string]interface{} `json:"data,omitempty"`
    Timestamp   int64                  `json:"timestamp"`
}
```

The types are `task_created`, `task_updated`, `task_deleted`, `project_created`, `project_updated`,
`project_deleted`, `template_changed` and `workspace_sync`. `timestamp` is Unix seconds. The feature is
experimental; `GET /api/v1/ws/stats` says how many clients are connected.

## Error Handling

### MCP Tools

A tool that cannot do what was asked answers with a result whose `isError` is `true` and whose text says
what went wrong, in the language of the process. Nothing is stored for a refused call.

```json
{
  "content": [
    {
      "type": "text",
      "text": "❌ Error: task with ID no-such-task not found"
    }
  ],
  "isError": true
}
```

The mistakes a caller makes are the same everywhere: a parameter that is missing or empty, a value that
is not one of the allowed ones, a task, a project, a template or a profile the workspace does not have,
a link that would make a task wait for itself or close a circle. The reference of each tool names its
errors.

### REST API

The handlers answer `400` for a request that cannot be served, `404` when there is no resource with
that ID or no such route, `405` when the route exists but not for that method, `500` when the server
failed and `501` for `POST /api/v1/tasks`, which is not implemented. The body is
`{ "error": true, "message": "..." }`. The [REST API Reference](rest-api-reference.md) lists the error of
every route.

---

**See Also:**

- [MCP Tools Reference](MCP_TOOLS_REFERENCE.md): the 27 tools with their parameters
- [REST API Reference](rest-api-reference.md): the 37 routes with their JSON
- [MCP Configuration Examples](../guides/mcp-config-examples.md): connecting an assistant
- [Daemon Architecture](../architecture/daemon-architecture.md): lock file, proxy, clients
