# 🚀 Gorev

<div align="center">

> ⚠️ **WARNING: HEAVY DEVELOPMENT** ⚠️
>
> This project is currently under **active development**. Breaking changes, API modifications, and feature updates may
> occur frequently. Use with caution in production environments.
>
> **Last Updated:** December 29, 2026 | **Version:** v0.19.0

[🇺🇸 English](README.md) | [🇹🇷 Türkçe](README.tr.md)

> 🛡️ **v0.19.0**: a query in natural language changes no task through `gorev_search`; `gorev daemon-status`
> keeps the lock file of a daemon which runs and answers nothing. [The changelog has the details](CHANGELOG.md)
>
> 🔒 **v0.18.1**: the REST API listens on `127.0.0.1` unless `GOREV_API_HOST` names another address, and
> the key of an AI provider is sealed before it is stored. [The changelog has the details](CHANGELOG.md)
>
> 🎉 **v0.18.0**: AI integration (`gorev_ai`), templates and messages in Turkish and in English, one rule for
> every change of status. [See What's New](#-whats-new-in-v0180)

![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat-square&logo=go)
![MCP](https://img.shields.io/badge/MCP-Compatible-4A154B?style=flat-square&logo=anthropic)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![Test Coverage](https://img.shields.io/badge/Coverage-76.7%25-yellow?style=flat-square)
![Platform](https://img.shields.io/badge/Platform-Linux%20|%20macOS%20|%20Windows-blue?style=flat-square)

**Task management in Turkish and in English, designed for MCP-compatible AI assistants (Claude, VS Code, Windsurf,
 Cursor)**

[Features](#-features) • [Installation](#-installation) • [Usage](#-usage) • [Documentation](#-documentation) • [Contributing](CONTRIBUTING.md)

</div>

## 🎯 What is Gorev

Gorev is a powerful **Model Context Protocol (MCP)** server written in Go that provides task management capabilities to
all MCP-compatible AI editors (Claude Desktop, VS Code, Windsurf, Cursor, Zed, etc.). It combines project management,
task tracking, and organization needs with the power of AI assistants to boost your productivity.

### 🏗️ Three-Module Architecture

1. **gorev-mcpserver** - MCP server written in Go (core component)
   - Embedded Web UI 🌐 - React interface embedded in the binary
   - REST API server (Fiber framework)
   - MCP protocol support
2. **gorev-vscode** - VS Code extension (optional visual interface)
3. **gorev-web** - React + TypeScript source code (development)

Thanks to the MCP protocol, you can connect to the server from any MCP-compatible editor. The **daemon automatically
starts** on first MCP connection, and the Web UI becomes available at http://localhost:5082. The VS Code extension
provides a rich IDE-integrated experience with automatic daemon management.

### 🔌 Daemon Architecture

Gorev runs as a **background daemon process**, providing these key benefits:

**Core Features:**

- **Single Instance Management**: Lock file (`~/.gorev-daemon/.lock`) prevents port conflicts
- **Multi-Client Support**: Multiple MCP clients (Claude, VS Code, Windsurf, Cursor) can connect simultaneously
- **Auto-Start**: VS Code extension automatically detects and starts daemon
- **Health Monitoring**: Real-time status via `/api/health` endpoint
- **WebSocket Support**: Real-time task update events (experimental)

**Quick Start:**

```bash
# Start daemon in background
gorev daemon --detach

# Check daemon status
curl http://localhost:5082/api/health

# Web UI automatically available
open http://localhost:5082
```

#### Architecture Diagram

```mermaid
graph TB
    subgraph "External Clients"
        Claude[Claude Desktop/Code]
        VSCode[VS Code Extension]
        Cursor[Cursor IDE]
        Windsurf[Windsurf]
    end

    subgraph "Gorev Daemon (Port 5082)"
        Lock[Lock File<br/>~/.gorev-daemon/.lock]

        subgraph "Protocol Layers"
            MCP[MCP Proxy<br/>stdio]
            REST[REST API<br/>Fiber - 37 endpoints]
            WS[WebSocket<br/>Real-time events]
        end

        Handler[MCP Handlers<br/>27 Tools]

        subgraph "Storage"
            DB[(SQLite DB<br/>.gorev/gorev.db)]
        end

        WebUI[Embedded Web UI<br/>React + TypeScript]
    end

    Claude -->|MCP/stdio| MCP
    VSCode -->|REST/HTTP| REST
    Cursor -->|MCP/stdio| MCP
    Windsurf -->|MCP/stdio| MCP

    MCP --> Handler
    REST --> Handler
    WS -.->|broadcasts| VSCode

    Handler --> DB

    REST --> WebUI

    Lock -.->|manages| MCP
    Lock -.->|manages| REST

    style Claude fill:#f9f,stroke:#333
    style VSCode fill:#9cf,stroke:#333
    style Cursor fill:#fc9,stroke:#333
    style Windsurf fill:#9fc,stroke:#333
    style Handler fill:#ff9,stroke:#333
    style DB fill:#9f9,stroke:#333
```

**Architecture Components:**

- **Lock File**: `~/.gorev-daemon/.lock` contains PID, port, version, and daemon URL
- **REST API Server**: 37 endpoints for the VS Code extension and the Web UI (Fiber framework)
- **MCP Proxy**: Forwards stdio MCP protocol requests to internal handlers
- **WebSocket Server**: Real-time event broadcasting for task updates
- **Workspace Manager**: Multi-workspace support with SHA256-based IDs

**VS Code Integration:**
The extension automatically manages the daemon lifecycle:

1. On activation, checks if daemon is running (reads lock file)
2. Starts daemon if not running
3. Connects to REST API for all operations
4. Optionally shuts down daemon on deactivation (if extension started it)

See [Daemon Architecture Documentation](docs/architecture/daemon-architecture.md) for detailed technical specifications.

## 🎉 What's New in v0.18.0

Released on December 22, 2026. v0.17.0 had no release of its own, so this version carries both: a client which
upgrades from v0.16.3 gets everything below.

### 🤖 AI Integration

- **`gorev_ai`** - Eight actions in one tool, from a chat about the tasks of a project to the estimate of a task,
  through OpenRouter or Anannas
- **AI panel in the VS Code extension** - Chat about the tasks of a project, analyze the project and estimate a task;
  an item of the status bar tells whether the active project has a configuration
- **`gorev_suggestions`** - A task at risk of missing its due date, the next action to take and a template which fits,
  from the tasks of the workspace alone

### 🌍 Turkish and English

- **Nine templates in each language** - With the same field names in both; the
  [Templates](#-breaking-change-template-requirement) section lists them
- **One language for the whole server** - `--lang en` or `GOREV_LANG=en` sets the language of the tools, the templates
  and the command line; the extension follows the language of the editor and the Web UI has a switcher

### 🧰 27 MCP Tools

- **Seven tools which take an action** took the place of 23 tools: `aktif_proje`, `gorev_bulk`, `gorev_hierarchy`,
  `gorev_filter_profile`, `gorev_ide`, `gorev_context` and `gorev_search`
- **A task is named by the start of its ID** - The first 8 or more characters of the ID are enough when exactly one
  task has them
- **One rule for every change of status** - A task which waits for a task that is not completed does not start, and a
  task with an open subtask does not complete. The tools, the REST API, the file watcher and the extension obey it
- **One model for the links between tasks** - The source task of a link is done first and the target task waits for it

### 🌐 REST API, Web UI and Tests

- **The filters of the REST API work** - The status filter, the full-text search and the export and import over the
  API never did; every route is documented from the answers of a running server
  ([REST API Reference](docs/api/rest-api-reference.md))
- **The Playwright suites run against the real server** - `gorev serve`, which serves the Web UI too
- **CI builds what the tests need** - The Web UI is built before the Go tests run

### 📦 Release Pipeline

- **A tag publishes everything** - Five binaries with their checksums, the npm package and the MCP Registry entry; the
  notes of the release come from the [changelog](CHANGELOG.md)

### ⬆️ Upgrading from v0.16.3

- **23 tools are gone.** A prompt or a skill which calls one of them needs the tool which took its place: the version
  history of the [MCP Tools Reference](docs/api/MCP_TOOLS_REFERENCE.md#-version-history) names it
- **A link made through `gorev_bagimlilik_ekle` holds the other task back now.** One which holds the wrong task back
  has to be removed and made again; the changelog of v0.18.0 has the details

### Earlier releases

v0.17.0, v0.16.x and the versions before them are in the [changelog](CHANGELOG.md).

## ✨ Features

### 📝 Task Management

- **Smart task creation** - Using natural language commands
- **Markdown support** - Rich description formatting
- **Status management** - Pending → In Progress → Completed
- **Priority levels** - Low, Medium, High
- **Flexible editing** - Update all task properties

### 📁 Project Organization

- **Hierarchical structure** - Task grouping under projects
- **Active project system** - Quick operations with default project
- **Project-based reporting** - Detailed statistics
- **Multi-project support** - Unlimited project creation

### 🔗 Advanced Features

- **📅 Due date tracking** - Deadline management and urgent task filtering
- **🏷️ Tagging system** - Multi-tag categorization
- **🔄 Task dependencies** - Inter-task automation
- **📋 Nine templates in two languages** - The same field names in Turkish and in English; see
  [Templates](#-breaking-change-template-requirement)
- **🔍 Advanced filtering** - Status, tag, date-based queries
- **🌳 Subtask hierarchy** - Unlimited depth task tree structure
- **📊 Progress tracking** - Subtask completion percentage in parent tasks
- **📁 File System Watcher** - Monitor file changes and automatic task status transitions
- **🔔 Automatic Status Updates** - "pending" → "in_progress" automation on file changes
- **⚙️ Configuration Management** - Customizable ignore patterns and watch rules

### 🤖 AI Integration

- **`gorev_ai`** - Chat, suggestions, project analysis, task decomposition and time estimates through
  OpenRouter or Anannas, configured per project
- **Natural language processing** - Task management by talking to AI assistants
- **Multi-editor support** - Claude, VS Code, Windsurf, Cursor, Zed
- **Contextual understanding** - Smart command interpretation
- **MCP standard** - Compatible with all MCP-compatible tools

### 🎨 VS Code Extension Features (Optional)

- **Bilingual Support** - Turkish and English interface 🌍
- **TreeView Panels** - Task, project, and template lists
- **Visual Interface** - Click-and-use experience
- **Status Bar** - Real-time status information
- **Command Palette** - Quick access (Ctrl+Shift+G)
- **Color Coding** - Priority-based visual distinction
- **Context Menus** - Right-click operations
- **Automatic Language Detection** - UI language based on VS Code language setting
- **[Download from Marketplace](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)** 🚀

### 🌐 Web UI Features

- **Modern Browser Interface** - No IDE required, works in any browser
- **Task Cards** - Rich task visualization with metadata
- **Subtask Hierarchy** - Expandable/collapsible nested tasks
- **Dependency Badges** - Visual indicators for task dependencies
- **Project Organization** - Sidebar navigation with task counts
- **Template-Based Creation** - Wizard for creating structured tasks
- **Real-time Updates** - React Query for automatic synchronization
- **Responsive Design** - Works on desktop and mobile devices
- **🌍 Language Switcher** - Toggle between Turkish/English, synchronized with MCP server
- **Quick Actions** - Edit, delete, and status updates
- **REST API Backend** - Fiber-based high-performance API server
- **🚀 No Installation Required**: Automatically active with `npx @mehmetsenol/gorev-mcp-server serve`!
- **Embedded UI**: Bundled in Go binary, no separate setup needed
- **Access**: http://localhost:5082 (default port)

## 📦 Installation

### 🚀 NPM Quick Setup (Recommended!)

> ⚠️ **Windows Users**: NPM requires Node.js installation. [Download Node.js](https://nodejs.org/) and restart your
> system after installation.

#### Global Installation

```bash
npm install -g @mehmetsenol/gorev-mcp-server
```

Or use directly with NPX (no installation required):

```bash
npx @mehmetsenol/gorev-mcp-server serve
```

#### MCP Client Configuration

**For Claude Desktop:**

```json
// Windows: %APPDATA%/Claude/claude_desktop_config.json
// macOS: ~/Library/Application Support/Claude/claude_desktop_config.json
// Linux: ~/.config/Claude/claude_desktop_config.json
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
// Note: Daemon auto-starts on first connection. No manual setup required!
```

**For Kilo Code (VS Code Extension):**

```json
// .kilocode/mcp.json (workspace root)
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

**For Cursor:**

```json
// .cursor/mcp.json (workspace root)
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

> 📚 **More Examples**: [MCP Configuration Guide](docs/guides/mcp-config-examples.md)

#### 🔧 Windows NPX Troubleshooting

If you get `ENOENT: spawn npx` error:

1. **Check if Node.js is installed:**

   ```cmd
   node --version
   npm --version
   npx --version
   ```

2. **Install Node.js:**
   - Download LTS version from [Node.js website](https://nodejs.org/)
   - Check "Add to PATH" option during installation
   - Restart your computer after installation

3. **Install NPX separately (if needed):**

   ```cmd
   npm install -g npx
   ```

4. **Check PATH:**

   ```cmd
   echo %PATH%
   ```

   Should include Node.js paths (`C:\Program Files\nodejs\`).

### 🔧 Traditional Installation (Automatic)

```bash
# Linux/macOS
curl -fsSL https://raw.githubusercontent.com/msenol/Gorev/main/install.sh | bash

# Specific version
curl -fsSL https://raw.githubusercontent.com/msenol/Gorev/main/install.sh | VERSION=v0.19.0 bash
```

### 🪟 Windows

```powershell
# PowerShell (no admin rights required)
irm https://raw.githubusercontent.com/msenol/Gorev/main/install.ps1 | iex

# Or for specific version:
$env:VERSION="v0.19.0"; irm https://raw.githubusercontent.com/msenol/Gorev/main/install.ps1 | iex
```

### 💻 VS Code Extension (Optional)

**Option 1: Gorev VS Code Extension (Recommended)**

Install from [VS Code Marketplace](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)

```bash
code --install-extension mehmetsenol.gorev-vscode
```

## 🎮 Usage

### AI Assistant Example Commands

```text
"Create a new task: Write API documentation"
"List urgent tasks"
"Show tasks tagged with bug"
"Set Mobile App v2 project as active"
"Create new project for sprint planning"
"Mark the task 'Write API documentation' as completed"
"Decompose the task 'Write API documentation' into subtasks with AI"
"Create new task from feature request template"
"Start watching project files"
"Enable automatic status transitions on file changes"
"Show watch list"
"Add git ignore rules to file watcher"
```

> 💡 **Tip**: These commands work with Claude, VS Code Copilot, Windsurf AI, Cursor, and other MCP-compatible AI assistants.

### CLI Commands

```bash
# Daemon management (recommended)
gorev daemon --detach        # Start daemon in background
gorev daemon-status          # Check daemon status
gorev daemon-stop            # Stop running daemon

# Development/testing (foreground mode)
gorev serve                  # Normal mode
gorev serve --debug          # Debug mode
gorev serve --api-port 8080  # Different port

# Templates (Turkish by default, English with --lang en)
gorev template list          # List the templates of the workspace
gorev template aliases       # List the aliases of the templates
gorev template show <id>     # Show the fields of a template

# Tasks and projects, through the tools of the server
gorev mcp list               # List the 27 tools
gorev mcp list-tasks         # List tasks
gorev mcp create-task --template=<alias> --title "..." # Create a task from a template
gorev mcp task-detail <id>   # Task details
gorev mcp projects           # List projects

# Other
gorev ide status             # Which installed IDEs have the extension
gorev version                # Version info
gorev help                   # Help
```

## 📚 Documentation

For detailed documentation, see the [docs/](docs/) folder:

### Getting Started

- 🚀 [Quick Start Guide](docs/guides/getting-started/quick-start.md) - Get up and running in 10 minutes
- 📦 [Installation Guide](docs/guides/getting-started/installation.md) - Platform-specific installation instructions
- 🆘 [Troubleshooting Guide](docs/guides/getting-started/troubleshooting.md) - Common issues and solutions
- 🔄 [Migration Guide (v0.15→v0.16)](docs/migration/v0.15-to-v0.16.md) - Upgrade from v0.15

### Features

- 🌐 [Web UI Guide](docs/guides/features/web-ui.md) - Embedded React interface documentation
- 🗂️ [Multi-Workspace Support](docs/guides/features/multi-workspace.md) - Managing multiple projects
- 📋 [Template System](docs/guides/features/template-system.md) - Structured task creation
- 🤖 [AI Context Management](docs/guides/features/ai-context-management.md) - AI assistant integration

### Reference

- 🛠️ [MCP Tools Reference](docs/api/MCP_TOOLS_REFERENCE.md) - Complete reference for the 27 MCP tools
  (11 core, 7 unified, 4 file watcher and 5 special)
- 🔧 [MCP Configuration Examples](docs/guides/mcp-config-examples.md) - IDE setup guides
- 📖 [Usage Guide](docs/guides/user/usage.md) - Detailed usage examples
- 🎨 [VS Code Extension](gorev-vscode/README.md) - Extension documentation

### Development

- 🏗️ [System Architecture](docs/architecture/architecture-v2.md) - a design; the
  [Daemon Architecture](docs/architecture/daemon-architecture.md) describes what the binary does
- 💻 [Contributing Guide](CONTRIBUTING.md) - How to contribute
- 🗺️ [Roadmap of September 2025](ROADMAP.md) - the plan of that time, a record; what was built is in the
  [changelog](CHANGELOG.md)
- 📚 [Task Roadmap of June 2025](docs/development/TASKS.md) - a record of the project at v0.7.0-beta.1; every
  version is in the [changelog](CHANGELOG.md)

### AI Assistant Documentation

- 🌍 [AGENTS.md](AGENTS.md) - Guidance for AI coding agents
- 🤖 [CLAUDE.md](CLAUDE.md) - Guidance for Claude Code and other MCP-enabled editors

## 🏗 Architecture

### Project Structure

```text
gorev/
├── gorev-mcpserver/        # MCP Server (Go)
│   ├── cmd/gorev/         # CLI and server entry point
│   ├── internal/
│   │   ├── mcp/           # MCP protocol layer
│   │   └── gorev/        # Business logic
│   └── test/              # Integration tests
├── gorev-vscode/           # VS Code Extension (TypeScript)
│   ├── src/
│   │   ├── commands/      # VS Code commands
│   │   ├── providers/     # TreeView providers
│   │   └── mcp/           # MCP client
│   └── package.json       # Extension manifest
└── docs/                   # Project documentation
```

## 🧪 Development

### Requirements

- Go 1.23+
- Make (optional)
- `golangci-lint` (for code quality)

### Commands

```bash
# Download dependencies
make deps

# Run the tests of the server and the extension
make test

# Coverage report of the server
make server-coverage

# Lint check
make lint

# Build the server for every platform
make release-build

# Docker image
make docker-build
```

## 📊 Project Status

- **Version**: v0.19.0 🚀
- **Test Coverage**: 76.7% of the statements of the server (`make test-coverage`)
- **Go Version**: 1.23+
- **MCP SDK**: mark3labs/mcp-go v0.6.0
- **Database**: SQLite (embedded)
- **Security**: Production-ready audit compliant
- **Thread Safety**: The whole server runs under the race detector in CI

## 🤝 Community

- 📦 [GitHub Releases](https://github.com/msenol/gorev/releases)
- 🐛 [Issue Tracker](https://github.com/msenol/gorev/issues)
- 📖 [Wiki](https://github.com/msenol/gorev/wiki)

## 📄 License

This project is licensed under the [MIT License](LICENSE).

## 🚨 Breaking Change: Template Requirement

**Starting from v0.10.0**, the `gorev_olustur` tool has been removed. All task creation must now use the template system
 for better structure and consistency.

### Migration Guide

**Before (v0.9.x and earlier):**

```text
Create a new task: Fix login bug
```

**After (v0.10.0+):**

```text
Use bug-report template to create: Fix login bug
```

The built-in templates answer to nine aliases, `bug`, `bug2`, `debt`, `feature`, `performance`, `refactor`,
`research`, `security` and `spike`, and each exists in Turkish and in English: `template_listele` lists them in the
language of the server.

For more details, see [MCP Tools Documentation](docs/guides/user/mcp-tools.md).

---

<div align="center">

Made with ❤️ by [msenol](https://github.com/msenol/gorev/graphs/contributors)

📚 *Documentation enhanced by Claude (Anthropic) - Your AI pair programming assistant*

**[⬆ Back to Top](#-gorev)**

</div>
