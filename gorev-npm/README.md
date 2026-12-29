# @mehmetsenol/gorev-mcp-server

[![npm version](https://badge.fury.io/js/%40mehmetsenol%2Fgorev-mcp-server.svg)](https://badge.fury.io/js/%40mehmetsenol%2Fgorev-mcp-server)
[![Downloads](https://img.shields.io/npm/dm/@mehmetsenol/gorev-mcp-server.svg)](https://www.npmjs.com/package/@mehmetsenol/gorev-mcp-server)
[![License](https://img.shields.io/npm/l/@mehmetsenol/gorev-mcp-server.svg)](https://github.com/msenol/Gorev/blob/main/LICENSE)

**Gorev MCP Server** - Modern task management system for AI assistants via Model Context Protocol (MCP)

🇹🇷 **Türkçe** and 🇺🇸 **English**: templates and messages in both languages, set with `GOREV_LANG`

## ✨ What's New

### v0.19.0

**A search only reads** - A query in natural language changes no task, and it is answered as its phrase asks, the
same way at every run: `yüksek öncelik` gives the tasks of high priority and `tamamlanmamış` those which are
pending or in progress.

**The language of the environment** - The package takes its language from `GOREV_LANG`, else from the prefix of
`LANG`, as the binary does.

**The lock of the daemon** - `gorev daemon-status` keeps the lock file of a daemon which runs and answers nothing,
where it took it before.

### v0.18.1

**The REST API on `127.0.0.1`** - From this version on a program on another machine reaches the REST API and the
Web UI only when `GOREV_API_HOST` names another address.

**A sealed key** - The key of an AI provider is sealed before it is stored, with a key file next to the lock file of
the daemon. A workspace database which is copied alone gives no usable key: the provider is configured again there.

### v0.18.0

**AI integration** - `gorev_ai` and `gorev_suggestions`; see [AI Integration](#-ai-integration).

**Turkish and English** - Nine templates in each language; `GOREV_LANG` sets the language of the tools, the
templates and the command line.

**27 MCP tools** - Seven tools which take an action took the place of 23 (v0.17.0, which ships with this version);
the [list below](#-mcp-tools-available) names them.

**Status changes and IDs** - A task which waits for a task that is not completed does not start; a task with an
open subtask does not complete. A task is named by its full ID or by the start of it.

**Upgrade is automatic** - The package keeps a binary only when it has the version of the package: a fresh
install uses the binaries it carries, an upgrade installs the new ones.

The details are in the [changelog](https://github.com/msenol/Gorev/blob/main/CHANGELOG.md).

## 🚀 Quick Start

### Using npx (Recommended)

No installation required! Daemon auto-starts on first MCP connection:

```bash
npx @mehmetsenol/gorev-mcp-server@latest
```

### MCP Configuration

Add to your `mcp.json` configuration file:

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "tr"
      }
    }
  }
}
```

> **Note**: Daemon automatically starts in background on first connection. No manual setup required!

### Supported MCP Clients

- ✅ **Claude Desktop** - AI assistant with MCP support
- ✅ **VS Code** - With MCP extension
- ✅ **Cursor** - AI-powered code editor
- ✅ **Windsurf** - AI development environment
- ✅ **Any MCP-compatible client**

## 🔧 Configuration Examples

### Claude Desktop

Add to `~/Library/Application Support/Claude/claude_desktop_config.json` (macOS) or
`%APPDATA%/Claude/claude_desktop_config.json` (Windows):

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "tr"
      }
    }
  }
}
```

### VS Code

**Recommended**: Install the official
 [Gorev VS Code Extension](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode) for best
 experience.

**Alternative** (MCP Extension): Add to `.vscode/mcp.json`:

```json
{
  "servers": {
    "gorev": {
      "command": "npx",
      "args": [
        "@mehmetsenol/gorev-mcp-server@latest"
      ],
      "env": {
        "GOREV_LANG": "en"
      }
    }
  }
}
```

### Cursor IDE

Add to your Cursor MCP configuration:

```json
{
  "mcpServers": {
    "gorev": {
      "command": "npx",
      "args": [
        "@mehmetsenol/gorev-mcp-server@latest"
      ]
    }
  }
}
```

## 🌍 Environment Variables

| Variable | Description | Default | Values |
|----------|-------------|---------|--------|
| `GOREV_LANG` | Language of the tools, the templates and the command line | `the prefix of LANG, else tr` | `tr`, `en` |
| `GOREV_DB_PATH` | Custom database path | Auto-detected | Any valid path |
| `GOREV_API_PORT` | Port of the REST API and the Web UI | `5082` | A free port |
| `GOREV_API_HOST` | Address the REST API and the Web UI listen on | `127.0.0.1` | An address of this machine; `0.0.0.0` or `::` for every interface |

## 📦 Installation Methods

### Method 1: npx (Recommended)

```bash
# No installation needed - runs directly
npx @mehmetsenol/gorev-mcp-server@latest --help
```

### Method 2: Global Installation

```bash
# Install globally
npm install -g @mehmetsenol/gorev-mcp-server

# Run directly
gorev-mcp --help
```

### Method 3: Local Installation

```bash
# Install in project
npm install @mehmetsenol/gorev-mcp-server

# Run with npx
npx @mehmetsenol/gorev-mcp-server serve
```

## 🛠️ Commands

```bash
# Start the server (the default command): MCP, the REST API and the Web UI on http://localhost:5082
npx @mehmetsenol/gorev-mcp-server serve

# Initialize database
npx @mehmetsenol/gorev-mcp-server init

# Initialize with global database
npx @mehmetsenol/gorev-mcp-server init --global

# Initialize default templates
npx @mehmetsenol/gorev-mcp-server template init

# List the templates in English
npx @mehmetsenol/gorev-mcp-server template list --lang en

# Create a task from a template; the active project takes it
npx @mehmetsenol/gorev-mcp-server mcp create-task --template=research \
  --value topic="Dark mode" --value purpose="Decide on a palette" \
  --value questions="Which colors change?" --value criteria="The decision is written down"

# Show help
npx @mehmetsenol/gorev-mcp-server --help

# Show version
npx @mehmetsenol/gorev-mcp-server --version
```

## ✨ Features

### 📝 Task Management

- **Natural language task creation** - Create tasks by talking to AI
- **Unlimited subtask hierarchy** - Organize tasks in unlimited depth
- **Smart status tracking** - Pending → In Progress → Completed
- **Priority levels** - Low, Medium, High priority management
- **Due date tracking** - Deadline management with overdue detection

### 📁 Project Organization

- **Hierarchical projects** - Group tasks under projects
- **Active project system** - Quick operations with default project
- **Multi-project support** - Unlimited project creation
- **Project-based reporting** - Detailed statistics per project

### 🔗 Advanced Features

- **Task dependencies** - Link related tasks with automation
- **Tagging system** - Multi-tag categorization
- **Template system** - Nine built-in templates in Turkish and in English (`bug`, `bug2`, `debt`, `feature`,
  `performance`, `refactor`, `research`, `security`, `spike`)
- **File system watching** - Auto-update tasks based on file changes
- **Advanced search** - Full-text search with filtering
- **Data export/import** - JSON/CSV export with conflict resolution

### 🤖 AI Integration

- **`gorev_ai`** - Chat, suggestions, project analysis, task decomposition and time estimates through OpenRouter or
  Anannas, configured per project
- **`gorev_suggestions`** - What to do next, from the tasks of the workspace
- **Natural language processing** - Smart command interpretation
- **Bilingual support** - Turkish and English, from the templates to the command line
- **Cross-platform** - Windows, macOS, Linux support

## 📊 MCP Tools Available

The server provides 27 MCP tools in four categories:

- **Core** (11 tools): `gorev_listele`, `gorev_detay`, `gorev_guncelle`, `gorev_duzenle`, `gorev_sil`,
  `template_listele`, `templateden_gorev_olustur`, `proje_listele`, `proje_olustur`, `proje_gorevleri`,
  `gorev_bagimlilik_ekle`
- **Unified** (7 tools): `aktif_proje`, `gorev_bulk`, `gorev_hierarchy`, `gorev_filter_profile`, `gorev_ide`,
  `gorev_context`, `gorev_search`
- **File Watching** (4 tools): `gorev_file_watch_add`, `gorev_file_watch_remove`, `gorev_file_watch_list`,
  `gorev_file_watch_stats`
- **Special** (5 tools): `ozet_goster`, `gorev_suggestions`, `gorev_export`, `gorev_import`, `gorev_ai`

## 🔧 Troubleshooting

### Binary Download Issues

```bash
# Clear npm cache and reinstall
npm cache clean --force
npm uninstall -g @mehmetsenol/gorev-mcp-server
npm install -g @mehmetsenol/gorev-mcp-server@latest
```

### Platform Not Supported

```bash
# Check supported platforms
npx @mehmetsenol/gorev-mcp-server --help

# Report issue with platform info
echo "Platform: $(uname -a)"
```

### MCP Connection Issues

```bash
# Test server startup
npx @mehmetsenol/gorev-mcp-server serve

# Check database initialization
npx @mehmetsenol/gorev-mcp-server init
```

## 📱 Supported Platforms

| Platform | Architecture | Status |
|----------|-------------|--------|
| Windows | x64 (amd64) | ✅ |
| macOS | x64 (amd64) | ✅ |
| macOS | ARM64 (Apple Silicon) | ✅ |
| Linux | x64 (amd64) | ✅ |
| Linux | ARM64 | ✅ |

## 🆚 Related Packages

- **[VS Code Extension](https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode)** -
  Tree views, an AI panel and drag and drop
- **[Main Repository](https://github.com/msenol/Gorev)** - Source code and documentation

## 📚 Documentation

- [Installation Guide](https://github.com/msenol/Gorev#-installation)
- [MCP Tools Reference](https://github.com/msenol/Gorev/blob/main/docs/api/MCP_TOOLS_REFERENCE.md) - The 27 tools,
  their parameters and the rules they follow
- [Contributing Guide](https://github.com/msenol/Gorev/blob/main/CONTRIBUTING.md)
- [API Documentation](https://github.com/msenol/Gorev/tree/main/docs)

## 🐛 Issues & Support

- **Report Issues**: [GitHub Issues](https://github.com/msenol/Gorev/issues)

## 📄 License

MIT License - see [LICENSE](https://github.com/msenol/Gorev/blob/main/LICENSE) file for details.

## 🔄 Updates

This package automatically downloads the latest Gorev binaries from GitHub releases. To update:

```bash
# Update to latest version
npm update -g @mehmetsenol/gorev-mcp-server

# Or use npx for always latest
npx @mehmetsenol/gorev-mcp-server@latest
```

---

**Built with ❤️ by [Mehmet Senol](https://github.com/msenol)** | **Powered by Go & Model Context Protocol**
