# MCP Configuration Examples

How to connect an AI coding assistant to Gorev over MCP, with the configuration of the clients the project
is tested with.

**Applies to**: v0.18.0
**Last Updated**: December 18, 2026

---

## Prerequisites

Install the Gorev server through npm:

```bash
npm install -g @mehmetsenol/gorev-mcp-server
```

Or run it directly with `npx`, which downloads it on first use:

```bash
npx @mehmetsenol/gorev-mcp-server --version
```

The package wraps the Go binary; every argument is handed to it. Without an argument it runs `gorev serve`:
the MCP server on stdio, the REST API and the Web UI on port 5082. With `mcp-proxy` it runs the proxy
instead, which connects to the daemon and starts one when there is none, so that several assistants share
one server. The [Daemon Architecture](../architecture/daemon-architecture.md) explains the difference.

---

## Configuration by Client

Every client takes the same server entry; only the file it reads differs. The 27 tools the server offers
are listed under [Available MCP Tools](#available-mcp-tools).

### Claude Desktop

**Location**: `claude_desktop_config.json`:

- Windows: `%APPDATA%\Claude\claude_desktop_config.json`
- macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
- Linux: `~/.config/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest",
        "mcp-proxy"
      ],
      "env": {
        "GOREV_LANG": "en"
      }
    }
  }
}
```

### Claude Code

**Location**: `.mcp.json` in the project root, for the project; or add the server with
`claude mcp add gorev -- npx -y @mehmetsenol/gorev-mcp-server@latest mcp-proxy`.

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest",
        "mcp-proxy"
      ],
      "env": {
        "GOREV_LANG": "en"
      }
    }
  }
}
```

### Kilo Code (VS Code Extension)

**Location**: `.kilocode/mcp.json` in the workspace root.

Kilo Code asks before it calls a tool unless the tool is in `alwaysAllow`. The list has to name the tools
the way the server's registry does; a name the registry does not have is never called. This is the whole
set of 27:

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "en"
      },
      "alwaysAllow": [
        "gorev_listele",
        "gorev_detay",
        "gorev_guncelle",
        "gorev_duzenle",
        "gorev_sil",
        "template_listele",
        "templateden_gorev_olustur",
        "proje_listele",
        "proje_olustur",
        "proje_gorevleri",
        "gorev_bagimlilik_ekle",
        "aktif_proje",
        "gorev_bulk",
        "gorev_hierarchy",
        "gorev_filter_profile",
        "gorev_ide",
        "gorev_context",
        "gorev_search",
        "gorev_file_watch_add",
        "gorev_file_watch_remove",
        "gorev_file_watch_list",
        "gorev_file_watch_stats",
        "ozet_goster",
        "gorev_suggestions",
        "gorev_export",
        "gorev_import",
        "gorev_ai"
      ]
    }
  }
}
```

Leave out the tools you want to confirm by hand, such as `gorev_sil`, `gorev_import` and `gorev_ide`.

### Cursor

**Location**: `.cursor/mcp.json` in the workspace root.

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "en"
      }
    }
  }
}
```

### Windsurf

**Location**: `.windsurf/mcp.json` in the workspace root.

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "en"
      }
    }
  }
}
```

### VS Code

VS Code reads `.vscode/mcp.json` in the workspace root; the server goes under `servers`. The Gorev
extension is not needed for this: the extension talks to the REST API, the MCP server to the assistant.

```json
{
  "servers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "en"
      }
    }
  }
}
```

---

## Configuration Options

### Environment Variables

The `env` block of the configuration sets the environment of the server process.

| Variable       | Description                               | Default        | Values                           |
|----------------|-------------------------------------------|----------------|----------------------------------|
| `GOREV_LANG`   | Language of the answers and the templates | `tr`           | `en`, `tr`                       |
| `GOREV_DB_PATH`| Database file to use                      | auto-detected  | A full path to a `.gorev/gorev.db` |

### Language Options

**Turkish** (default):

```json
"env": {
  "GOREV_LANG": "tr"
}
```

**English**:

```json
"env": {
  "GOREV_LANG": "en"
}
```

The language decides the wording of every answer and the names of the templates. The parameters keep
their names in both languages.

### Workspace-Specific Database

**Auto-detection** (recommended):

- No `GOREV_DB_PATH` specified
- Gorev looks for `.gorev/gorev.db` in the current workspace, then in its parents up to three levels up
- Falls back to `~/.gorev/gorev.db` when that file exists

**Custom path**:

```json
"env": {
  "GOREV_DB_PATH": "/path/to/project/.gorev/gorev.db"
}
```

---

## Initialization

### First-time Setup

1. **Initialize the workspace**:

   ```bash
   cd /path/to/your/project
   npx @mehmetsenol/gorev-mcp-server init
   ```

2. **Create the MCP configuration** of your client (see above).

3. **Restart your IDE or extension**.

4. **Verify the connection**:
   - Check the MCP server status in your IDE
   - It should show `gorev` as connected

`init` refuses to run when the database exists. The server also creates a database on its own when it
finds none, so the step can be skipped.

### Testing the Connection

Ask your assistant:

```text
List all my projects
```

```text
Show me the available task templates
```

```text
Create a new project called "Test Project"
```

The assistant should call `proje_listele`, `template_listele` and `proje_olustur`. When it reports that a
tool is unknown, the client did not load the server: check its log.

---

## Available MCP Tools

Gorev registers **27 MCP tools** in four groups. The schemas are in the
[MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md).

### Core (11)

- **Task management** (5): `gorev_listele`, `gorev_detay`, `gorev_guncelle`, `gorev_duzenle`, `gorev_sil`
- **Templates** (2): `template_listele`, `templateden_gorev_olustur`
- **Projects** (3): `proje_listele`, `proje_olustur`, `proje_gorevleri`
- **Links** (1): `gorev_bagimlilik_ekle`

### Unified (7)

One tool per group of actions, told apart by `action` or `operation`: `aktif_proje`, `gorev_bulk`,
`gorev_hierarchy`, `gorev_filter_profile`, `gorev_ide`, `gorev_context`, `gorev_search`.

### File Watcher (4)

`gorev_file_watch_add`, `gorev_file_watch_remove`, `gorev_file_watch_list`, `gorev_file_watch_stats`.

### Special (5)

`ozet_goster`, `gorev_suggestions`, `gorev_export`, `gorev_import`, `gorev_ai`.

The tools named in older documents, such as `gorev_altgorev_olustur`, `gorev_ara`, `gorev_set_active`,
`gorev_batch_update` or `gorev_search_advanced`, were replaced by the unified tools in v0.16.0:
`gorev_hierarchy` took the hierarchy tools, `gorev_context` the context tools, `gorev_bulk` the batch
update, and `gorev_search` the three search tools.

---

## Template Aliases

Tasks are created from a template, and the built-in templates answer to an alias:

| Alias         | Template          | Description                                         |
|---------------|-------------------|-----------------------------------------------------|
| `bug`         | Bug Report        | A bug with steps, environment and expected behavior |
| `feature`     | Feature Request   | A feature with purpose, users and criteria          |
| `debt`        | Technical Debt    | A debt with analysis and fix                        |
| `research`    | Research Task     | A research with questions and criteria              |
| `bug2`        | Bug Report v2     | A bug with versions, severity and affected users    |
| `spike`       | Spike Research    | Time-boxed research with a decision deadline        |
| `performance` | Performance Issue | A performance problem with current and target values|
| `security`    | Security Fix      | A vulnerability with severity and mitigation        |
| `refactor`    | Refactoring       | A refactoring with strategy and rollback plan       |

Each exists in Turkish and in English; `template_listele` shows the ones of the language of the server.
The fields of a template have the same names in both languages, so a call works the same way too:

```json
{
  "name": "templateden_gorev_olustur",
  "arguments": {
    "template_id": "feature",
    "values": {
      "title": "Dark mode toggle",
      "description": "Add a dark and light theme switcher to the settings page",
      "purpose": "Let users pick a theme",
      "users": "Every signed-in user",
      "criteria": "The choice persists and follows the system setting",
      "priority": "orta"
    }
  }
}
```

In conversation: "Create a bug task using the bug template for a login issue."

---

## Troubleshooting

### MCP Server Not Connecting

1. **Check the npm installation**:

   ```bash
   npx @mehmetsenol/gorev-mcp-server --version
   ```

2. **Verify the configuration syntax** (the JSON has to be valid).

3. **Check the IDE log** for the error of the server.

4. **Restart the IDE** after a change to the configuration.

### The Assistant Does Not Know a Tool

- A tool named in a document written before v0.16.0 may have been replaced; see
  [Available MCP Tools](#available-mcp-tools).
- With an `alwaysAllow` list, a name the registry does not have is never called. Check the list against the
  registry: `npx @mehmetsenol/gorev-mcp-server mcp list` prints the tools with their parameters.

### Database Not Found

1. **Initialize the workspace**:

   ```bash
   npx @mehmetsenol/gorev-mcp-server init
   ```

2. **Check `GOREV_DB_PATH`** when a custom path is used.

3. **Verify the permissions** of the `.gorev/` directory.

### Permission Errors

**macOS/Linux**:

```bash
chmod 755 ~/.gorev
chmod 644 ~/.gorev/gorev.db
```

**Windows**: run the terminal as Administrator.

---

## Multi-Workspace Setup

### Option 1: Auto-Detection (Recommended)

Leave `GOREV_DB_PATH` out. Gorev then:

1. Looks for `.gorev/gorev.db` in the current workspace and its parents.
2. Creates a new database when none is found.
3. Registers the workspace with the daemon, so the Web UI can switch between workspaces.

### Option 2: Explicit Path Per Workspace

Give each workspace its own configuration.

**Project A** (`.kilocode/mcp.json`):

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_DB_PATH": "/projects/project-a/.gorev/gorev.db"
      }
    }
  }
}
```

**Project B** (`.kilocode/mcp.json`):

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "-y",
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_DB_PATH": "/projects/project-b/.gorev/gorev.db"
      }
    }
  }
}
```

A profile saved in one workspace, a search made there or a filter profile is not in another: everything
is scoped to the workspace, the way tasks are.

---

## Web UI Access

While the server runs, the Web UI is at:

```text
http://localhost:5082
```

Features:

- Multi-workspace switcher
- Project and task management
- Task creation from a template
- Export and import of data
- Bilingual interface (TR/EN)

---

## Security Notes

1. **Local only**: the server runs locally; only `gorev_ide` and `gorev_ai` talk to the network.
2. **File permissions**: keep the `.gorev/` directory to your user.
3. **Database backup**: export regularly with `gorev_export`.
4. **Sensitive data**: the database is not encrypted; do not store secrets in tasks. The key that
   `gorev_ai` stores for a provider is kept in the `ai_providers` table of the same database.

---

## Additional Resources

- **MCP Tools Reference**: [docs/api/MCP_TOOLS_REFERENCE.md](../api/MCP_TOOLS_REFERENCE.md)
- **API Reference**: [docs/api/reference.md](../api/reference.md): data models, command line, configuration
- **NPM Package**:
  [npmjs.com/package/@mehmetsenol/gorev-mcp-server](https://www.npmjs.com/package/@mehmetsenol/gorev-mcp-server)
- **GitHub Repository**: [github.com/msenol/gorev](https://github.com/msenol/gorev)
- **VS Code Extension Guide**: [docs/guides/user/vscode-extension.md](user/vscode-extension.md)
- **VS Code Export/Import**: [docs/guides/user/vscode-data-export-import.md](user/vscode-data-export-import.md)

---

**Need help?** Open an issue at [GitHub Issues](https://github.com/msenol/gorev/issues).
