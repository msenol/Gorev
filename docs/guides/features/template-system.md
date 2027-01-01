# Template System Guide

**Version**: v0.19.0
**Last Updated**: January 1, 2027
**Feature Status**: Production Ready ✅

---

## Overview

Gorev's **template system** provides structured, standardized task creation with predefined fields and validation rules.
Every task is created from a template; there is no direct task creation tool. Templates ensure consistency, reduce
errors, and speed up task creation for common workflows like bug reports, feature requests, and security fixes.

### Key Features

- ✅ **9 Default Templates**: Bug reports (two variants), feature requests, technical debt, research, spike,
  performance, security, and refactoring
- ✅ **Template Aliases**: Human-readable shortcuts (`bug`, `bug2`, `debt`, `feature`, `performance`, `refactor`,
  `research`, `security`, `spike`)
- ✅ **Field Validation**: Required vs. optional fields, select options, and `YYYY-MM-DD` dates
- ✅ **Dynamic Forms**: Auto-generated forms in the VS Code extension and the Web UI
- ✅ **Title Patterns**: Automatic title formatting with placeholders
- ✅ **Multi-Language**: Every template exists in Turkish and in English, with the same field names
- ✅ **Recreated as Needed**: `gorev template init` creates the default templates a workspace is missing

---

## Concepts

### Template

A **template** is a blueprint for creating tasks with:

- **Unique ID**: UUID identifier, generated per workspace
- **Alias**: Short, memorable name (`bug`, `feature`)
- **Category**: Grouping (Technical, Feature, Research, Security, Bug)
- **Title Pattern**: Format string for auto-generated titles (`default_title`)
- **Description Template**: Markdown body for the task description, with the same placeholders
- **Field Schema**: List of fields with types, required flags, defaults, and options
- **Language**: Each template is stored once per language (`tr`, `en`); `base_template_id` groups the pair

### Template Alias

**Template aliases** are human-readable shortcuts, the same in every workspace and in both languages:

| Alias | Template | Category |
|-------|----------|----------|
| `bug` | Bug Report | Technical |
| `bug2` | Bug Report v2 | Bug |
| `debt` | Technical Debt | Technical |
| `feature` | Feature Request | Feature |
| `performance` | Performance Issue | Technical |
| `refactor` | Refactoring | Technical |
| `research` | Research Task | Research |
| `security` | Security Fix | Security |
| `spike` | Spike Research | Research |

**Benefits**:

- No need to remember or look up UUIDs
- Consistent across all workspaces
- Easier to use in AI assistant prompts
- Portable between environments

The ID of a template varies per workspace; `gorev template show <alias>` prints it. Both the ID and the alias are
accepted where a template is named: `--template` on the command line, `template_id` over MCP, `template show` and
the REST route. A prompt names the alias (`use the bug template to create a task`), and the Web UI lists the
templates by name.

### Field Types

The built-in templates use three field types:

| Type | Description | Example |
|------|-------------|---------|
| `text` | Free-form text, shown as a text area in the UIs | Task title, description, steps |
| `select` | One of a fixed list of options | Priority (`dusuk`, `orta`, `yuksek`) |
| `date` | A date in `YYYY-MM-DD` form | Due date, decision deadline |

---

## Default Templates

The nine built-in templates are stored as a Turkish and an English pair. Both versions of a template have the same
alias and the same fields, with the same names, types and required marks; the tables below show the English version.
The name, the category, the description and the description template are translated, and so are a few defaults and
options:

| Template | Field | In Turkish |
|----------|-------|------------|
| `debt` | `sure` | the options `1 gün`, `2-3 gün`, `1 hafta`, `2+ hafta` |
| `debt` | `tags` | the default `teknik-borç,refaktöring` |
| `feature` | `tags` | the default `özellik` |
| `research` | `tags` | the default `araştırma` |
| `spike` | `time_box` | the options `4 saat`, `1 gün`, `2 gün`, `3 gün`, `1 hafta` |

The server lists the templates of the language of the process (`--lang en` or `GOREV_LANG=en`).

Every built-in template requires the `priority` field. It has a default, but a required field has to be given even
when it has a default; a field `gorev mcp create-task` was not given takes the default of the template (the
`--priority` flag supplies it when given). Every example
below runs with `--lang en`, so it uses the English template, and assumes an active project (set one with
`gorev --lang en mcp call aktif_proje action=set project_id=` and the ID that `gorev --lang en mcp projects`
prints).

### 1. Bug Report (`bug`)

**Purpose**: Document software bugs with reproduction steps

**Category**: Technical

**Title Pattern**: `🐛 [{{module}}] {{title}}`

**Fields**:

| Field | Type | Required | Default | Options |
|-------|------|----------|---------|---------|
| `title` | text | yes | - | - |
| `description` | text | yes | - | - |
| `module` | text | yes | - | - |
| `environment` | select | yes | - | development, staging, production |
| `steps` | text | yes | - | - |
| `expected` | text | yes | - | - |
| `actual` | text | yes | - | - |
| `attachments` | text | no | - | - |
| `solution` | text | no | - | - |
| `priority` | select | yes | orta | dusuk, orta, yuksek |
| `tags` | text | no | bug | - |

**Example**:

```bash
gorev --lang en mcp create-task --template=bug \
  --title="Login button not responding" \
  --description="Clicking the login button has no effect" \
  --priority=yuksek \
  --value module=auth \
  --value environment=production \
  --value steps="1. Open login page 2. Enter email and password 3. Click login" \
  --value expected="User is taken to the home page" \
  --value actual="Nothing happens"
```

### 2. Bug Report v2 (`bug2`)

**Purpose**: Enhanced bug report - detailed steps and environment info

**Category**: Bug

**Title Pattern**: `🐛 [{{severity}}] {{modul}}: {{title}}`

**Fields**:

| Field | Type | Required | Default | Options |
|-------|------|----------|---------|---------|
| `title` | text | yes | - | - |
| `description` | text | yes | - | - |
| `modul` | text | yes | - | - |
| `steps_to_reproduce` | text | yes | - | - |
| `expected_behavior` | text | yes | - | - |
| `actual_behavior` | text | yes | - | - |
| `os_version` | text | yes | - | - |
| `client_info` | text | yes | - | - |
| `server_version` | text | yes | - | - |
| `db_info` | text | no | - | - |
| `severity` | select | yes | - | critical, high, medium, low |
| `affected_users` | text | yes | - | - |
| `attachments` | text | no | - | - |
| `workaround` | text | no | - | - |
| `priority` | select | yes | yuksek | dusuk, orta, yuksek |
| `tags` | text | no | bug,production | - |

**Example**:

```bash
gorev --lang en mcp create-task --template=bug2 \
  --title="Checkout fails on retry" \
  --description="Second payment attempt returns 500" \
  --priority=yuksek \
  --value modul=payments \
  --value steps_to_reproduce="Submit payment twice" \
  --value expected_behavior="Second attempt succeeds" \
  --value actual_behavior="Server error 500" \
  --value os_version=Linux \
  --value client_info="Chrome 120" \
  --value server_version=v0.18.0 \
  --value severity=critical \
  --value affected_users="All buyers"
```

### 3. Technical Debt (`debt`)

**Purpose**: Template for refactoring or technical improvements

**Category**: Technical

**Title Pattern**: `🔧 [{{alan}}] {{title}}`

**Fields**:

| Field | Type | Required | Default | Options |
|-------|------|----------|---------|---------|
| `title` | text | yes | - | - |
| `description` | text | yes | - | - |
| `alan` | text | yes | - | - |
| `dosyalar` | text | no | - | - |
| `neden` | text | yes | - | - |
| `analiz` | text | yes | - | - |
| `cozum` | text | yes | - | - |
| `riskler` | text | no | - | - |
| `iyilestirmeler` | text | yes | - | - |
| `sure` | select | no | - | 1 day, 2-3 days, 1 week, 2+ weeks |
| `priority` | select | yes | orta | dusuk, orta, yuksek |
| `tags` | text | no | tech-debt,refactoring | - |

**Example**:

```bash
gorev --lang en mcp create-task --template=debt \
  --title="Extract auth middleware" \
  --description="Auth checks scattered across handlers" \
  --priority=orta \
  --value alan=backend \
  --value neden="Duplication and drift" \
  --value analiz="Checks in 15 handlers" \
  --value cozum="Central middleware" \
  --value iyilestirmeler="Less duplication and clearer tests"
```

### 4. Feature Request (`feature`)

**Purpose**: Template for new feature or enhancement requests

**Category**: Feature

**Title Pattern**: `✨ {{title}}`

**Fields**:

| Field | Type | Required | Default | Options |
|-------|------|----------|---------|---------|
| `title` | text | yes | - | - |
| `description` | text | yes | - | - |
| `purpose` | text | yes | - | - |
| `users` | text | yes | - | - |
| `criteria` | text | yes | - | - |
| `ui_ux` | text | no | - | - |
| `related` | text | no | - | - |
| `effort` | select | no | - | küçük, orta, büyük |
| `due_date` | date | no | - | - |
| `priority` | select | yes | orta | dusuk, orta, yuksek |
| `tags` | text | no | feature | - |

**Example**:

```bash
gorev --lang en mcp create-task --template=feature \
  --title="Dark mode theme support" \
  --description="Switch between light and dark themes" \
  --priority=orta \
  --value purpose="Reduce eye strain in low-light environments" \
  --value users="All users" \
  --value criteria="Toggle in settings; preference persists; all components follow theme" \
  --value due_date=2026-12-31
```

### 5. Performance Issue (`performance`)

**Purpose**: Performance problems and optimization tasks

**Category**: Technical

**Title Pattern**: `⚡ [PERF] {{metric_affected}}: {{title}}`

**Fields**:

| Field | Type | Required | Default | Options |
|-------|------|----------|---------|---------|
| `title` | text | yes | - | - |
| `description` | text | yes | - | - |
| `metric_affected` | select | yes | - | response_time, throughput, cpu_usage, memory_usage, database_query, page_load, api_latency |
| `current_value` | text | yes | - | - |
| `target_value` | text | yes | - | - |
| `acceptable_value` | text | no | - | - |
| `measurement_method` | text | yes | - | - |
| `user_impact` | text | yes | - | - |
| `root_cause` | text | no | - | - |
| `proposed_solutions` | text | yes | - | - |
| `tradeoffs` | text | no | - | - |
| `priority` | select | yes | yuksek | dusuk, orta, yuksek |
| `tags` | text | no | performance,optimization | - |

**Example**:

```bash
gorev --lang en mcp create-task --template=performance \
  --title="Task list is slow" \
  --description="Listing 5000 tasks takes 3 seconds" \
  --priority=yuksek \
  --value metric_affected=api_latency \
  --value current_value=3000ms \
  --value target_value=300ms \
  --value measurement_method="Load test of gorev_listele" \
  --value user_impact="Slow page loads" \
  --value proposed_solutions="Add indexes and pagination"
```

### 6. Refactoring (`refactor`)

**Purpose**: Code quality and architectural improvements

**Category**: Technical

**Title Pattern**: `♻️ [REFACTOR] {{code_smell}}: {{title}}`

**Fields**:

| Field | Type | Required | Default | Options |
|-------|------|----------|---------|---------|
| `title` | text | yes | - | - |
| `description` | text | yes | - | - |
| `code_smell` | select | yes | - | Long Method, Large Class, Duplicate Code, Dead Code, Complex Conditionals, Feature Envy, Data Clumps, Primitive Obsession, Switch Statements, Parallel Inheritance, Lazy Class, Speculative Generality, Message Chains, Middle Man, Other |
| `code_smell_type` | text | yes | - | - |
| `affected_files` | text | yes | - | - |
| `refactoring_strategy` | text | yes | - | - |
| `risk_level` | select | yes | - | low, medium, high |
| `impact_scope` | text | yes | - | - |
| `rollback_plan` | text | yes | - | - |
| `current_complexity` | text | no | - | - |
| `target_complexity` | text | no | - | - |
| `current_coverage` | text | no | - | - |
| `priority` | select | yes | orta | dusuk, orta, yuksek |
| `tags` | text | no | refactoring,code-quality | - |

**Example**:

```bash
gorev --lang en mcp create-task --template=refactor \
  --title="Extract report builder" \
  --description="Long method builds report and writes file" \
  --priority=orta \
  --value code_smell="Long Method" \
  --value code_smell_type="Function over 200 lines" \
  --value affected_files="internal/api/report.go" \
  --value refactoring_strategy="Split builder and writer" \
  --value risk_level=low \
  --value impact_scope="Report generation" \
  --value rollback_plan="Revert single commit"
```

### 7. Research Task (`research`)

**Purpose**: Template for technology or solution research

**Category**: Research

**Title Pattern**: `🔍 {{topic}} Research`

**Fields**:

| Field | Type | Required | Default | Options |
|-------|------|----------|---------|---------|
| `topic` | text | yes | - | - |
| `purpose` | text | yes | - | - |
| `questions` | text | yes | - | - |
| `sources` | text | no | - | - |
| `alternatives` | text | no | - | - |
| `criteria` | text | yes | - | - |
| `due_date` | date | no | - | - |
| `priority` | select | yes | orta | dusuk, orta, yuksek |
| `tags` | text | no | research | - |

**Example**:

```bash
gorev --lang en mcp create-task --template=research \
  --priority=orta \
  --value topic="GraphQL migration" \
  --value purpose="Decide whether to replace REST" \
  --value questions="What is the query cost?" \
  --value criteria="Migration effort and performance measured" \
  --value due_date=2026-12-31 \
  --value sources="REST benchmarks, GraphQL POC"
```

### 8. Security Fix (`security`)

**Purpose**: Special template for security vulnerabilities and fixes

**Category**: Security

**Title Pattern**: `🔒 [SEC-{{severity}}] {{vulnerability_type}}: {{title}}`

**Fields**:

| Field | Type | Required | Default | Options |
|-------|------|----------|---------|---------|
| `title` | text | yes | - | - |
| `description` | text | yes | - | - |
| `vulnerability_type` | select | yes | - | SQL Injection, XSS, CSRF, Authentication, Authorization, Data Exposure, Misconfiguration, Dependency, Other |
| `cvss_score` | text | no | - | - |
| `severity` | select | yes | - | critical, high, medium, low |
| `affected_components` | text | yes | - | - |
| `potential_impact` | text | yes | - | - |
| `mitigation_steps` | text | yes | - | - |
| `testing_requirements` | text | yes | - | - |
| `disclosure_timeline` | text | no | - | - |
| `priority` | select | yes | yuksek | yuksek |
| `tags` | text | no | security,vulnerability | - |

**Example**:

```bash
gorev --lang en mcp create-task --template=security \
  --title="Token leaked in logs" \
  --description="API tokens written to debug log" \
  --priority=yuksek \
  --value vulnerability_type="Data Exposure" \
  --value severity=high \
  --value affected_components="API server logs" \
  --value potential_impact="Session hijacking" \
  --value mitigation_steps="Redact tokens and rotate keys" \
  --value testing_requirements="Check logs contain no tokens"
```

### 9. Spike Research (`spike`)

**Purpose**: Time-boxed technical research and proof-of-concept work

**Category**: Research

**Title Pattern**: `🔬 [SPIKE] {{research_question}}`

**Fields**:

| Field | Type | Required | Default | Options |
|-------|------|----------|---------|---------|
| `research_question` | text | yes | - | - |
| `success_criteria` | text | yes | - | - |
| `time_box` | select | yes | - | 4 hours, 1 day, 2 days, 3 days, 1 week |
| `decision_deadline` | date | yes | - | - |
| `research_plan` | text | yes | - | - |
| `expected_outputs` | text | yes | - | - |
| `risks_assumptions` | text | no | - | - |
| `priority` | select | yes | yuksek | dusuk, orta, yuksek |
| `tags` | text | no | spike,research,poc | - |

**Example**:

```bash
gorev --lang en mcp create-task --template=spike \
  --priority=yuksek \
  --value research_question="Can we embed the Web UI in the binary?" \
  --value success_criteria="A single binary serves the UI" \
  --value time_box="1 day" \
  --value decision_deadline=2026-12-31 \
  --value research_plan="Try go:embed with a Vite build" \
  --value expected_outputs="Build script and size report"
```

---

## Usage

### CLI

#### List Templates

```bash
gorev --lang en template list
```

An optional category argument restricts the list, for example `gorev --lang en template list Technical`.

**Output** (excerpt):

```text
=== Technical ===

Bug Report [alias: bug]
  Detailed template for software bug reporting
  Title: 🐛 [{{module}}] {{title}}
```

The other template commands:

```bash
gorev --lang en template aliases        # List aliases with their template names
gorev --lang en template show bug       # Show one template by alias or ID
gorev --lang en template init           # Create the default templates that are missing
```

`gorev template show` accepts an alias or a template ID, and prints the ID, alias, category, description, title
pattern, fields with their options and defaults, and the description template.

#### Create Task from Template

The command at the end of [1. Bug Report](#1-bug-report-bug) shows the form:

- `--title`, `--description` and `--priority` fill the fields of those names; `--value name=value` supplies every
  other field and can be repeated.
- The task goes to the active project; the call fails when no project is active.

`--priority` defaults to `orta`, so the required `priority` field is always supplied. Templates without `title`,
`description` or `priority` fields (such as `research` or `spike`) take their values through `--value`.

**Output of the command**:

```text
✓ Task created from template!

Template: Bug Report
- **Title:** 🐛 [auth] Login button not responding
- **ID:** 54447ae0-8817-47c1-842e-d67703233992
- **Priority:** yuksek

For details: gorev_detay id='54447ae0-8817-47c1-842e-d67703233992'
```

The activity is recorded for the AI context, and `gorev mcp list-tasks`, `gorev mcp task-detail <task-id>`, and
`gorev mcp projects` show the result. The general form is `gorev mcp call <tool> [param=value...]`, for example
(use the project ID that `gorev --lang en mcp projects` prints in the `active` call):

```bash
gorev --lang en mcp call proje_olustur name=Demo definition=demo
gorev --lang en mcp projects
gorev --lang en mcp call aktif_proje action=set project_id=612c5aa9-6003-44c9-b986-ca9a5ae3185c
gorev --lang en mcp call template_listele
gorev --lang en mcp list-tasks
```

The language is set with `--lang en` or the `GOREV_LANG=en` environment variable (the default is Turkish).

### MCP Protocol

#### List Templates

```json
{
  "name": "template_listele",
  "arguments": {
    "category": "Technical"
  }
}
```

`category` is optional; its value is the category name in the language of the process.

**Response** (excerpt):

```markdown
## 📋 Task Templates

### Technical

#### Bug Report
- **ID:** `7b100b42-c5ca-42be-8611-7927304084b3`
- **Description:** Detailed template for software bug reporting
- **Title Template:** `🐛 [{{module}}] {{title}}`
- **Fields:**
  - `title` (text) *(required)*
  - `description` (text) *(required)*
...
```

The response lists each template with its ID, description, title pattern, and every field with its type, required
mark and default or options. The ID differs in every workspace.

#### Create Task from Template

```json
{
  "name": "templateden_gorev_olustur",
  "arguments": {
    "template_id": "bug",
    "values": {
      "title": "Login button not responding",
      "description": "Clicking the login button has no effect",
      "module": "auth",
      "environment": "production",
      "steps": "1. Open login page 2. Enter email and password 3. Click login",
      "expected": "User is taken to the home page",
      "actual": "Nothing happens",
      "priority": "yuksek"
    }
  }
}
```

`template_id` takes the ID or the alias. `values` takes a value for each field by its name; the handler also reads
the values under the name `degerler`. The task goes to the active project; the call fails when no project is active.

The tool answers with the text the command line prints, in `content[0].text` with `type` `text`.

### AI Assistant

#### Natural Language Prompts

```text
Create a bug task for the login button issue in production
```

The AI assistant selects the `bug` template, asks for the required fields, and calls `templateden_gorev_olustur`
with the values.

**More Examples**:

```text
Create a bug2 task for a critical checkout failure with environment details
```

```text
Create a feature task for dark mode support
```

```text
Create a research task to investigate GraphQL migration
```

```text
Create a spike task to time-box a proof of concept for embedded Web UI assets
```

```text
Create a technical debt task to extract the auth middleware
```

```text
Create a refactoring task to clean up the authentication code
```

```text
Create a performance task for a slow task list API
```

```text
Create a security task for a token leaked in logs
```

### VS Code Extension

#### Template Wizard

1. **Open Command Palette**: `Ctrl+Shift+P` (Windows/Linux) or `Cmd+Shift+P` (macOS)
2. **Run**: `Gorev: Open Template Wizard` or `Gorev: Create Task`
3. **Select Template**: Choose from the template list or search by name
4. **Fill Fields**: Dynamic form with the template's fields
5. **Preview**: Review the task before creation
6. **Create**: Task is created and added to the Tasks view

#### Templates View

The **Templates** view lists the workspace templates. Right-click a template to run **Create Task from Template**,
**Show Template Details**, or **Export Template**; menu commands also refresh the list and initialize the default
templates.

### Web UI

#### Template-Based Creation

1. **Click**: the **+** button next to the templates list in the sidebar
2. **Select Template**: Choose from the list, which shows each template's name, category, and description
3. **Fill Form**: The form is generated from the template schema
4. **Create**: Task appears in the task list immediately

**Features**:

- Text fields are text areas, `select` fields become dropdowns, and `date` fields become date inputs
- Required fields are marked and checked
- Default values are pre-filled
- The task goes to the selected project

---

## Template Schema

### JSON Structure

A template response (excerpt of the `fields` array):

```json
{
  "id": "7b100b42-c5ca-42be-8611-7927304084b3",
  "name": "Bug Report",
  "definition": "Detailed template for software bug reporting",
  "alias": "bug",
  "default_title": "🐛 [{{module}}] {{title}}",
  "fields": [
    {
      "name": "title",
      "type": "text",
      "required": true,
      "default": ""
    },
    {
      "name": "priority",
      "type": "select",
      "required": true,
      "default": "orta",
      "options": ["dusuk", "orta", "yuksek"]
    }
  ],
  "sample_values": {},
  "category": "Technical",
  "active": true,
  "language_code": "en",
  "base_template_id": "bug-report"
}
```

The response also carries `description_template`, the Markdown body of the task description with the same
`{{field}}` placeholders. `options` is left out for fields that have no options, and `fields` and `sample_values`
are `[]` and `{}` rather than `null` for a template without them.

### Database Schema

```sql
CREATE TABLE gorev_templateleri (
  id TEXT PRIMARY KEY,                   -- UUID
  name TEXT NOT NULL UNIQUE,             -- Display name in the template's language
  definition TEXT NOT NULL,              -- Short description
  alias TEXT,                            -- Short name (bug, feature)
  default_title TEXT NOT NULL,           -- Title pattern with {{placeholders}}
  description_template TEXT NOT NULL,    -- Task description template
  fields TEXT NOT NULL,                  -- JSON array of field schemas
  sample_values TEXT NOT NULL,           -- JSON object
  category TEXT NOT NULL,                -- Category (Technical, Feature, Bug)
  active BOOLEAN NOT NULL DEFAULT 1,
  language_code VARCHAR(2) NOT NULL DEFAULT 'tr',
  base_template_id TEXT,                 -- Groups the Turkish and English versions
  workspace_id TEXT NOT NULL DEFAULT 'default'
);
CREATE UNIQUE INDEX idx_template_alias_lang ON gorev_templateleri(alias, language_code);
```

The table also has creation and update timestamp columns with defaults.

---

## Advanced Features

### Title Pattern Substitution

Templates support **placeholder substitution** in title patterns and description templates:

**Pattern**: `🐛 [{{module}}] {{title}}`

**Field Values**:

```json
{
  "title": "Login button not responding",
  "module": "auth"
}
```

**Generated Title**: `🐛 [auth] Login button not responding`

**Supported Placeholders**:

- `{{fieldname}}`: Replaced with the value of the field of that name

All placeholders are replaced in one pass, so a value that contains the placeholder of another field is written as
it is. A placeholder with no matching field (for example an optional field that was not given) stays as written in
the description.

### Field Validation

**Required Fields**:

```json
{
  "name": "title",
  "type": "text",
  "required": true
}
```

A required field must be given and not blank, even when it has a default. Missing required fields are reported
together:

```text
Error: ❌ Required fields missing!

Template: Bug Report
Missing fields: description, module, environment, steps, expected, actual
```

The answer also lists every required field of the template and an example call.

**Select Field Options**:

```json
{
  "name": "environment",
  "type": "select",
  "options": ["development", "staging", "production"]
}
```

An invalid value is refused:

```text
Error: invalid value for field 'environment': 'prod'. Valid values: development, staging, production
```

**Date Fields**:

A `date` field takes a date in `YYYY-MM-DD` form; another form is refused with `invalid due date format (must be
YYYY-MM-DD)`, followed by the parse error for the given text.

**Default Values**:

```json
{
  "name": "priority",
  "type": "select",
  "required": true,
  "default": "orta",
  "options": ["dusuk", "orta", "yuksek"]
}
```

An optional field left out takes its default before the placeholders are replaced, and an empty value when it has
none: the task holds no placeholder. A required field is not filled
from its default: it has to be supplied, and the `--priority` flag of `gorev mcp create-task` supplies `priority`.

**Fields of the Task**:

A value named `priority`, `due_date`, `tags` or `project_id` gives the task its priority, due date, tags or project,
whether or not the template has a field of that name. The built-in templates have fields of the first three names,
so their `due_date` becomes the due date of the task. A date field of another name, `deadline` for one, stays in the
text of the task. Without a `project_id` value the task goes to the active project.

### Multi-Language Support

Each built-in template exists once in Turkish and once in English. The two versions share the alias, field names,
field types, defaults, and options; the name, category, definition, and description template are in the template's
language. Field names are the same in both languages, so values are always given by the template's field names (the
tables in [Default Templates](#default-templates) show them).

**English**:

```json
{
  "name": "Bug Report",
  "category": "Technical",
  "fields": [{ "name": "title", "type": "text", "required": true }]
}
```

**Turkish**:

```json
{
  "name": "Bug Raporu",
  "category": "Teknik",
  "fields": [{ "name": "title", "type": "text", "required": true }]
}
```

The server lists the templates of the language of the process: `GOREV_LANG=en` or `--lang en` selects English.
The REST route reads `Accept-Language`.

---

## Custom Templates

There is no CLI command, JSON import command, or Web UI template builder for creating, importing, exporting, or
sharing custom templates. The `gorev template` commands only list, show, initialize the defaults, and list aliases;
the VS Code extension and the Web UI select from the templates the workspace holds. A workspace export made with
`gorev_export` (`include_templates: true`) carries its templates, and `gorev_import` reads them.

---

## Best Practices

### 1. Choose the Right Template

| Scenario | Recommended Template |
|----------|---------------------|
| Software bug found | `bug` |
| Bug needing severity, environment details, and affected users | `bug2` |
| New feature request | `feature` |
| Need to investigate a technology or solution | `research` |
| Time-boxed proof of concept with a decision deadline | `spike` |
| Technical debt or refactoring/improvement plan | `debt` |
| Code quality or architectural refactor with risk and rollback | `refactor` |
| Performance problem with current and target metrics | `performance` |
| Security vulnerability and fix | `security` |

### 2. Fill Required Fields Completely

**Bad**:

```json
{
  "title": "Fix bug"
}
```

**Good**:

```json
{
  "title": "Login button not responding",
  "description": "Clicking the login button has no effect",
  "module": "authentication",
  "environment": "production",
  "steps": "1. Navigate to login\n2. Enter credentials\n3. Click submit",
  "expected": "User redirected to dashboard",
  "actual": "Button click has no effect",
  "priority": "yuksek"
}
```

### 3. Use Consistent Naming

**Module Names**:

- ✅ `auth`, `api`, `frontend`, `backend`
- ❌ `Authentication Module`, `The API`, `Front-End`

**Tags**:

- ✅ `bug`, `security`, `performance`
- ❌ `Bug Report`, `Sec Issue`, `perf`

### 4. Leverage Defaults

Optional fields with defaults can be omitted:

```json
{
  "name": "tags",
  "type": "text",
  "required": false,
  "default": "bug"
}
```

The default reduces input for common cases. Remember that a required field with a default (`priority` in every
built-in template) is still required; pass `--priority` or `--value priority=...`.

### 5. Template Selection Guidelines

- `bug`: something is broken, unexpected behavior occurs, or error messages appear
- `bug2`: the report needs severity, affected user count, and environment details
- `feature`: adding or enhancing functionality with user needs and acceptance criteria
- `research`: evaluating technologies or solutions with questions and criteria
- `spike`: a time-boxed proof of concept with a decision deadline
- `debt`: technical debt or an improvement with analysis, solution, and expected improvements
- `refactor`: a code smell and refactoring strategy with risk, impact, and rollback plan
- `performance`: a metric out of target with current, target, and acceptable values
- `security`: a vulnerability with remediation steps, testing requirements, and disclosure timeline

---

## Troubleshooting

### Issue: Template Not Found

**Symptoms**:

- `template not found (alias): nope`
- `template not found: template not found (alias): nope`
- `failed to get the template: template not found (alias): nope`

**Solutions**:

```bash
# List available templates of the language
gorev --lang en template list

# List aliases
gorev --lang en template aliases

# Show a template by alias or by its UUID
gorev --lang en template show bug
```

### Issue: Required Field Missing

**Symptoms**:

- `❌ Required fields missing!`
- `Missing fields: description, module, environment, steps, expected, actual`

**Solutions**:

```bash
# Check the fields of the template
gorev --lang en template show bug
```

Then provide all required fields; the complete `bug` command in [Default Templates](#default-templates) is an
example.

### Issue: Invalid Select Value

**Symptoms**:

- `invalid value for field 'environment': 'prod'. Valid values: development, staging, production`

**Solutions**:

```bash
# Check valid options for the template
gorev --lang en template show bug
```

Use one of the options in the create call, for example `--value environment=production` instead of `prod`.

---


## Performance

Template operations are not benchmarked. Listing reads the active templates of the language with one query,
`template show` reads one template by its ID or alias, and creating a task validates the values in memory and saves
the task with its tags.

---

## Migration from v0.9.x

### Breaking Change (v0.10.0)

**Removed**: Direct task creation through `gorev_olustur`

**Required**: All task creation must use templates

**Before (v0.9.x)**:

```json
{
  "name": "gorev_olustur",
  "arguments": {
    "baslik": "Fix bug",
    "aciklama": "Some bug",
    "oncelik": "yuksek"
  }
}
```

**After (v0.10.0+)**:

```json
{
  "name": "templateden_gorev_olustur",
  "arguments": {
    "template_id": "bug",
    "values": {
      "title": "Fix bug",
      "description": "Some bug",
      "module": "backend",
      "environment": "production",
      "steps": "1. Open the page 2. Click the button",
      "expected": "The page loads",
      "actual": "The page hangs",
      "priority": "yuksek"
    }
  }
}
```

**Migration**: Back up the workspace with `gorev mcp call gorev_export output_path=tasks-backup.json`, then
re-create the tasks that need to exist through `templateden_gorev_olustur` with the template that fits each task.
There is no automatic conversion from the old tool.

---

## API Reference

### Template Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/templates` | GET | List the active templates of the request language; optional `kategori` query |
| `/api/v1/template/init` | POST | Create the default templates (Turkish and English pairs) that are missing |
| `/api/v1/tasks/from-template` | POST | Create a task from a template |

The `GET /api/v1/templates` response has `success`, `data` (the templates, with the fields described in
[Template Schema](#template-schema)), and `total`. `Accept-Language` selects the language of the list.

`POST /api/v1/tasks/from-template` takes a JSON body:

```json
{
  "template_id": "bug",
  "project_id": "612c5aa9-6003-44c9-b986-ca9a5ae3185c",
  "values": {
    "title": "Login button not responding",
    "description": "Clicking the login button has no effect",
    "module": "auth",
    "environment": "production",
    "steps": "1. Open login page 2. Enter email and password 3. Click login",
    "expected": "User is taken to the home page",
    "actual": "Nothing happens",
    "priority": "yuksek"
  }
}
```

`template_id` takes the template ID or alias. `values` (also read as `degerler`) holds the field values; `project_id`
(also read as `proje_id`) is optional, and without it the active project is used. The route answers `201` with
`success`, `data` (the created task), and `message`.

---

## Additional Resources

- **MCP Tools Reference**: [MCP Tools Reference](../../api/MCP_TOOLS_REFERENCE.md)
- **MCP Tools Guide**: [MCP Tools Guide](../user/mcp-tools.md)
- **API Reference**: [API Reference](../../api/reference.md)
- **Web UI Guide**: [Web UI Documentation](web-ui.md)
- **AI Context Management**: [AI Context Guide](ai-context-management.md)
- **GitHub Issues**: https://github.com/msenol/gorev/issues

---

**Need Help?** Open an issue at [GitHub Issues](https://github.com/msenol/gorev/issues) with the `template-system` label.
