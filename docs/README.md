# Gorev Documentation

**Version:** v0.19.0
**Last Updated:** December 29, 2026
**Primary Language:** English
**Secondary Language:** Turkish (see [Legacy Documentation](#secondary-language-turkish))

---

## 📖 Overview

Welcome to the Gorev documentation! Gorev is a modern task management system designed for AI assistants (Claude, VS
Code, Windsurf, Cursor) with MCP (Model Context Protocol) integration.

**Key Features:**

- 🌐 Embedded Web UI (React + TypeScript)
- 🗂️ Multi-Workspace Support (isolated databases per project)
- 🤖 27 MCP Tools for AI integration
- 📋 Template System with human-readable aliases
- 🔌 REST API (37 endpoints)
- 💻 VS Code Extension (optional)

---

## 🚀 Quick Navigation

### New to Gorev

Start here → **[Quick Start Guide](guides/getting-started/quick-start.md)** (10 minutes)

### Installing Gorev

See → **[Installation Guide](guides/getting-started/installation.md)** (platform-specific)

### Upgrading Gorev

Read → **[Changelog](../CHANGELOG.md)**: every version that needs a step before or after the upgrade
has an upgrade note in its section. The one from v0.15.x: **[Migration Guide](migration/v0.15-to-v0.16.md)**

### Having Issues

Check → **[Troubleshooting Guide](guides/getting-started/troubleshooting.md)** (comprehensive solutions)

---

## 📚 Documentation Index

### Getting Started

| Guide | Description | Est. Time | Audience |
|-------|-------------|-----------|----------|
| [Quick Start](guides/getting-started/quick-start.md) | Get up and running with Gorev | 10 min | All users |
| [Installation Guide](guides/getting-started/installation.md) | Platform-specific installation instructions | 5 min | All users |
| [Troubleshooting](guides/getting-started/troubleshooting.md) | Common issues and solutions | As needed | All users |

### Core Features

| Guide | Description | Est. Time | Audience |
|-------|-------------|-----------|----------|
| [Web UI Guide](guides/features/web-ui.md) | Embedded React interface documentation | 20 min | Web UI users |
| [Multi-Workspace Support](guides/features/multi-workspace.md) | Managing multiple isolated workspaces | 15 min | Advanced users |
| [Template System](guides/features/template-system.md) | Task templates and aliases | 15 min | All users |
| [AI Context Management](guides/features/ai-context-management.md) | AI assistant integration | 15 min | AI users |
| [Advanced Search](user-guide/advanced-search-guide.md) | Search, filter profiles and the search history (Turkish) | 15 min | All users |

### Configuration & Setup

| Guide | Description | Est. Time | Audience |
|-------|-------------|-----------|----------|
| [MCP Configuration Examples](guides/mcp-config-examples.md) | IDE setup guides (Claude, VS Code, Cursor, Windsurf) | 10 min | AI users |
| [VS Code Extension](../gorev-vscode/README.md) | Extension features and usage | 15 min | VS Code users |
| [VS Code Export/Import](guides/user/vscode-data-export-import.md) | Data migration guide | 10 min | VS Code users |
| [Usage Guide](guides/user/usage.md) | Detailed usage examples | 20 min | All users |

### Reference Documentation

| Reference | Description | Audience |
|-----------|-------------|----------|
| [MCP Tools Reference](api/MCP_TOOLS_REFERENCE.md) | The 27 tools with their parameters, answers and errors | Developers, AI users |
| [MCP Araçları Referansı](../gorev-mcpserver/docs/mcp-araclari.md) | The same reference in Turkish | Turkish users |
| [MCP Araçları Kılavuzu](guides/user/mcp-tools.md) | The tools explained with examples (Turkish) | Turkish users |
| [REST API Reference](api/rest-api-reference.md) | The 37 routes with their JSON | Developers |
| [API Reference](api/reference.md) | Data models, MCP transport, CLI commands, database schema | Developers |
| [API Referansı](api/api-referans.md) | The same reference in Turkish | Turkish developers |

A test in `internal/mcp` compares the three tool documents with the registry of the tools, so that
they cannot drift from the server.

### Examples

| Document | Description | Est. Time | Audience |
|----------|-------------|-----------|----------|
| [Interactive Demos](examples/interactive-demos.md) | Walkthroughs of the CLI, the tools and the REST API | 20 min | All users |

### Development

| Guide | Description | Audience |
|-------|-------------|----------|
| [Daemon Architecture](architecture/daemon-architecture.md) | What the binary does: the daemon, its clients and the REST API | Developers |
| [Architecture v2](architecture/architecture-v2.md) | A design, not a description of the binary | Developers |
| [Contributing Guide](development/contributing.md) | How to contribute to Gorev | Contributors |
| [Task Roadmap of June 2025](development/TASKS.md) | A record of the project at v0.7.0-beta.1 | Developers |
| [Roadmap of September 2025](../ROADMAP.md) | The plan of that time, a record | All |

### Migration & Upgrades

| Guide | Description | Est. Time | Audience |
|-------|-------------|-----------|----------|
| [v0.15 → v0.16 Migration](migration/v0.15-to-v0.16.md) | Upgrade from v0.15.x to v0.16.0 | 15-30 min | Existing users |

### Release Information

| Document | Description | Audience |
|----------|-------------|----------|
| [Changelog](../CHANGELOG.md) | Every version since the start, the newest first | All users |

Release notes written for v0.16.0:

| Document | Description | Audience |
|----------|-------------|----------|
| [Bug Fixes Summary](releases/v0.16.0_bug_fixes_summary.md) | Critical bug fixes and improvements | All users |
| [Testing Guide](guides/user/bug_fixes_testing_guide_v0.16.0.md) | Bug fix testing procedures | Testers |
| [Documentation Update Report](development/documentation_update_v0.16.0.md) | Documentation changes | Developers |
| [Release Notes](releases/RELEASE_NOTES_v0.16.0.md) | Full release documentation | All users |

---

## 🌍 Language Support

### Primary Language: English

All new documentation (v0.16.0+) is written in English as the primary language. This includes:

- Getting Started guides
- Feature documentation
- Reference documentation
- Migration guides

### Secondary Language: Turkish

Documents in Turkish that describe the server of today:

- [MCP Araçları Referansı](../gorev-mcpserver/docs/mcp-araclari.md): the reference of the 27 tools
- [MCP Araçları Kılavuzu](guides/user/mcp-tools.md): the tools with examples
- [API Referansı](api/api-referans.md): data models, protocol, commands, schema
- [Gelişmiş Arama Kılavuzu](user-guide/advanced-search-guide.md): search and filter profiles

Legacy Turkish documentation has been preserved in the `legacy/tr/` directory:

- [MCP Araçları Referansı](legacy/tr/mcp-araclari.md) - Comprehensive MCP tools reference in Turkish
- [Kullanım Örnekleri](legacy/tr/ornekler.md) - Usage examples in Turkish
- And other Turkish legacy docs

**Main README files:**

- [README.md](../README.md) - English
- [README.tr.md](../README.tr.md) - Turkish

**AI Assistant Instructions:**

- [CLAUDE.md](../CLAUDE.md) - English

---

## 📦 Documentation Structure

```text
docs/
├── README.md                          # This file - Documentation index
├── guides/                            # User guides (English)
│   ├── getting-started/              # Getting started guides
│   │   ├── quick-start.md           # 10-minute quick start
│   │   ├── installation.md          # Installation guide
│   │   └── troubleshooting.md       # Troubleshooting guide
│   ├── features/                     # Feature documentation
│   │   ├── web-ui.md                # Web UI guide
│   │   ├── multi-workspace.md       # Multi-workspace guide
│   │   ├── template-system.md       # Template system guide
│   │   └── ai-context-management.md # AI context guide
│   ├── user/                         # User guides
│   │   ├── usage.md                 # Usage guide
│   │   ├── vscode-extension.md      # The extension of v0.6.1, a record
│   │   └── vscode-data-export-import.md # Export/import
│   └── mcp-config-examples.md        # MCP configuration
├── legacy/                           # Legacy documentation
│   └── tr/                           # Turkish documentation (legacy)
│       ├── mcp-araclari.md          # MCP tools reference (TR)
│       ├── ornekler.md              # Usage examples (TR)
│       └── ... (other Turkish docs)
├── migration/                        # Migration guides
│   └── v0.15-to-v0.16.md            # v0.15 → v0.16 migration
├── architecture/                     # Architecture documentation
│   ├── daemon-architecture.md       # What the binary does: the daemon, its clients and the REST API
│   └── architecture-v2.md           # A design, not a description of the binary
├── development/                      # Development documentation
│   ├── TASKS.md                     # A record of the project at v0.7.0-beta.1
│   └── contributing.md              # Contributing guide
├── user-guide/                      # Guides kept from earlier versions
│   └── advanced-search-guide.md     # Search and filter profiles (TR)
├── examples/                        # Walkthroughs
│   └── interactive-demos.md         # CLI, tools and REST API
├── api/                             # API documentation
│   ├── MCP_TOOLS_REFERENCE.md       # The 27 MCP tools
│   ├── rest-api-reference.md        # The 37 REST routes
│   ├── reference.md                 # Data models, protocol, commands
│   └── api-referans.md              # The same in Turkish
└── releases/                        # Release documentation
    ├── v0.16.0_bug_fixes_summary.md
    └── RELEASE_NOTES_v0.16.0.md
```

---

## 🔍 Finding What You Need

### By Role

**End Users (Task Management)**

1. Start with [Quick Start Guide](guides/getting-started/quick-start.md)
2. Configure your AI assistant: [MCP Configuration](guides/mcp-config-examples.md)
3. Learn templates: [Template System](guides/features/template-system.md)
4. Explore Web UI: [Web UI Guide](guides/features/web-ui.md)

**VS Code Users**

1. Install extension: [VS Code Extension](../gorev-vscode/README.md)
2. Set up workspace: [Multi-Workspace Guide](guides/features/multi-workspace.md)
3. Export/import data: [VS Code Export/Import](guides/user/vscode-data-export-import.md)

**Developers (Contributing)**

1. Read architecture: [Daemon Architecture](architecture/daemon-architecture.md)
2. Review contributing guide: [Contributing Guide](development/contributing.md)
3. Understand MCP tools: [MCP Tools Reference](api/MCP_TOOLS_REFERENCE.md)
4. Read the history of the project: [Changelog](../CHANGELOG.md)

**AI Assistant Users (Claude, Copilot, etc.)**

1. Configure MCP: [MCP Configuration Examples](guides/mcp-config-examples.md)
2. Understand AI context: [AI Context Management](guides/features/ai-context-management.md)
3. Learn MCP tools: [MCP Tools Reference](api/MCP_TOOLS_REFERENCE.md)

### By Task

**Setting Up Gorev**
→ [Installation Guide](guides/getting-started/installation.md) → [Quick Start](guides/getting-started/quick-start.md)

**Managing Multiple Projects**
→ [Multi-Workspace Guide](guides/features/multi-workspace.md)

**Creating Structured Tasks**
→ [Template System Guide](guides/features/template-system.md)

**Integrating with AI**
→ [AI Context Management](guides/features/ai-context-management.md) → [MCP Configuration](guides/mcp-config-examples.md)

**Troubleshooting Issues**
→ [Troubleshooting Guide](guides/getting-started/troubleshooting.md)

**Upgrading Gorev**
→ [Migration Guide](migration/v0.15-to-v0.16.md)

---

## 🆘 Getting Help

### Documentation Issues

- **Broken links?** → [Open an issue](https://github.com/msenol/gorev/issues)
- **Unclear documentation?** → [Open an issue](https://github.com/msenol/gorev/issues)
- **Missing information?** → [Open an issue](https://github.com/msenol/gorev/issues)

### Technical Support

- **Bug reports** → [GitHub Issues](https://github.com/msenol/gorev/issues)
- **Feature requests** → [GitHub Discussions](https://github.com/msenol/gorev/discussions)
- **Questions** → [GitHub Discussions](https://github.com/msenol/gorev/discussions)

### Community

- **GitHub Repository**: https://github.com/msenol/gorev
- **VS Code Marketplace**: https://marketplace.visualstudio.com/items?itemName=mehmetsenol.gorev-vscode
- **Issue Tracker**: https://github.com/msenol/gorev/issues
- **Discussions**: https://github.com/msenol/gorev/discussions
- **Wiki**: https://github.com/msenol/gorev/wiki

---

## 🔄 Version History

### v0.19.0 (December 29, 2026) - Current

- A query in natural language changes no task through `gorev_search`
- `gorev daemon-status` keeps the lock file of a daemon which runs and answers nothing
- A daemon answers a request whose workspace is missing or not registered with `400` or `404`, in place of `500`
- The npm package takes its language from the environment, as the binary does
- `install.ps1` runs on Windows; the docker mode of the extension runs `gorev.dockerComposeFile`

### v0.18.1 (December 25, 2026)

- The REST API listens on `127.0.0.1` unless `GOREV_API_HOST` names another address
- The key of an AI provider is sealed before it is stored, with a key file outside the database
- `gorev_listele` shows a subtask which a filter keeps under its parent
- `gorev daemon-stop` signals a process only when it is known to be the daemon
- One `Dockerfile`, guides read against the binary, and checks on every pull request

### v0.18.0 (December 18, 2026)

- AI providers (OpenRouter, Anannas) through the `gorev_ai` tool
- Export and import of the tasks of a workspace
- One model for the links between tasks
- The tool documents and the REST reference describe the server as it is

### v0.17.0 (December 4, 2025)

- Field names of the database and of the API in English (migration 000011)
- Templates in more than one language
- Workspaces in the centralized mode (migration 000013)
- The parameters of the MCP tools in English

### v0.16.0 (October 4, 2025)

- Embedded Web UI (React + TypeScript)
- Multi-workspace support
- REST API (23 endpoints)
- Template aliases (bug, feature, research, etc.)
- VS Code extension REST API migration
- **Documentation overhaul**: 60,000+ words of new English documentation

### v0.15.x (September 2025)

- Advanced search & filtering (FTS5, fuzzy matching)
- Filter profiles
- Performance improvements

### v0.14.x (August 2025)

- Data export/import (JSON/CSV)
- Enhanced error handling

### v0.13.x (July 2025)

- IDE extension management
- Multi-IDE support

See [ROADMAP.md](../ROADMAP.md) for the plan of September 2025, a record.

---

## 📝 Contributing to Documentation

We welcome documentation contributions! Please see:

- [Contributing Guide](development/contributing.md) for general guidelines
- Documentation follows [Markdown best practices](https://www.markdownguide.org/basic-syntax/)
- Primary language: English
- All guides should include: version info, estimated reading time, last updated date

### Documentation Checklist

- [ ] Clear, concise writing
- [ ] Code examples tested
- [ ] Screenshots up-to-date
- [ ] Links verified
- [ ] Version info included
- [ ] Last updated date current

---

## 📄 License

All documentation is released under the same [MIT License](../LICENSE) as the Gorev project.

---

<div align="center">

**[⬆ Back to Top](#gorev-documentation)**

Made with ❤️ by the [Gorev contributors](https://github.com/msenol/gorev/graphs/contributors)

*Documentation enhanced by Claude (Anthropic) - Your AI pair programming assistant*

</div>
