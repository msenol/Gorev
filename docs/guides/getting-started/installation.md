# Installation Guide

> **Version**: This documentation is valid for v0.18.0
> **Last Updated**: December 22, 2026

Complete installation instructions for Gorev on all platforms.

## 📋 Prerequisites

- **Operating System**: Linux, macOS, Windows
- **MCP Compatible Editor**: Claude Desktop, VS Code (with MCP extension), Windsurf, Cursor, Zed, or other MCP-supported
  editors
- **Node.js** (only for the npm package) or a release binary

## 🚀 Quick Installation

### 🚀 NPX Easy Installation (Recommended)

**For MCP clients, add this configuration:**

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

The npm package runs its downloaded binary with `serve` when no command is given, so this configuration starts the
MCP server over stdio and the REST API and Web UI on port 5082.

**Traditional Installation:**

**Linux/macOS:**

```bash
curl -fsSL https://raw.githubusercontent.com/msenol/Gorev/main/install.sh | VERSION=v0.18.0 bash
```

**Windows (PowerShell):**

```powershell
$env:VERSION="v0.18.0"; irm https://raw.githubusercontent.com/msenol/Gorev/main/install.ps1 | iex
```

The install scripts default to an older version (`v0.15.4`); the commands above name v0.18.0. The shell script
downloads the amd64 binary and refuses ARM machines; on Linux or macOS ARM64, download the release binary from
Platform-Specific Installation below.

### ✅ Verify Installation

```bash
gorev version
gorev help
```

`gorev version` prints the version and build information; `gorev help` lists the available commands.

## 🔧 MCP Editor Configuration

### 🤖 Claude Desktop

Add this configuration to your Claude Desktop config file:

**File Locations:**

- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`
- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Linux**: `~/.config/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "gorev": {
      "command": "/usr/local/bin/gorev",
      "args": ["serve"],
      "env": {
        "GOREV_LANG": "en"
      }
    }
  }
}
```

The `serve` argument is required: run without arguments, the binary prints its help and exits.

Run `gorev init --global` once to create the global database, or set `GOREV_DB_PATH` to the absolute path of the
database file (for example `/Users/you/.gorev/gorev.db`). `GOREV_DB_PATH` is not tilde-expanded, so a leading `~`
is not replaced by your home directory.

> **Windows Users**: Use the full path like `"C:\\Users\\YourName\\AppData\\Local\\Programs\\gorev\\gorev.exe"`

### 💻 VS Code

Install the Gorev VS Code extension from the Marketplace or with
`code --install-extension mehmetsenol.gorev-vscode`. The extension manages the server and provides task views,
templates and an AI panel; see the [VS Code Extension Guide](../../../gorev-vscode/README.md) for its connection
modes and settings.

## 🐳 Docker Installation

No workflow in this repository builds or publishes a Docker image to a registry, so there is no prebuilt image to
pull. The repository contains `docker/Dockerfile.release` and `docker/docker-compose.release.yml` as source files.
The compose file refers to an image tag that no workflow publishes.

The Dockerfile builds the binary from source, runs it as the `gorev` user with `GOREV_ROOT=/data`, exposes port
8080 and starts the server with `serve`. The server's default REST API and Web UI port is 5082, so an image built
from these files needs `GOREV_API_PORT` set or the port remapped in its configuration.

## 📁 Data Directory Locations

`GOREV_DB_PATH` selects the database file and must be an absolute path; the server creates the directory when it
does not exist. Without it, the server looks for the database in this order:

1. `.gorev/gorev.db` in the working directory, then in up to three parent directories
2. `~/.gorev/gorev.db` (the global database created by `gorev init --global`)
3. A database near the executable, including `gorev.db` under `GOREV_ROOT` when that variable is set

`gorev init` creates a workspace database at `.gorev/gorev.db` in the working directory. `gorev init --global`
creates the global database at `~/.gorev/gorev.db` (`%USERPROFILE%\.gorev\gorev.db` on Windows).

| Platform | Default Location | Environment Variable |
|----------|------------------|---------------------|
| macOS | `~/.gorev/gorev.db` | `GOREV_DB_PATH` |
| Linux | `~/.gorev/gorev.db` | `GOREV_DB_PATH` |
| Windows | `%USERPROFILE%\.gorev\gorev.db` | `GOREV_DB_PATH` |
| Workspace | `.gorev/gorev.db` | `GOREV_DB_PATH` |

## ⚙️ Advanced Configuration

### Custom Port

```json
{
  "mcpServers": {
    "gorev": {
      "command": "gorev",
      "args": ["serve"],
      "env": {
        "GOREV_API_PORT": "5083"
      }
    }
  }
}
```

`GOREV_API_PORT` changes the REST API and Web UI port for `serve`. The `--api-port` flag also sets it (for example
`gorev serve --api-port 5083`), and the `--no-api` flag turns the API off so that only the stdio MCP server runs.

### Debug Mode

```json
{
  "mcpServers": {
    "gorev": {
      "command": "gorev",
      "args": ["serve", "--debug"],
      "env": {
        "GOREV_LANG": "en"
      }
    }
  }
}
```

`serve --debug` logs debug messages to stderr. `GOREV_LOG_LEVEL` is not read by the server.

### Multiple Instances

```json
{
  "mcpServers": {
    "gorev-personal": {
      "command": "gorev",
      "args": ["serve"],
      "env": {
        "GOREV_DB_PATH": "/home/you/.gorev-personal/gorev.db",
        "GOREV_API_PORT": "5083"
      }
    },
    "gorev-work": {
      "command": "gorev",
      "args": ["serve"],
      "env": {
        "GOREV_DB_PATH": "/home/you/.gorev-work/gorev.db",
        "GOREV_API_PORT": "5084"
      }
    }
  }
}
```

Each instance needs its own absolute `GOREV_DB_PATH` and its own `GOREV_API_PORT`, because each `serve` starts the
REST API and the Web UI.

`GOREV_DATA_DIR` is not read by the server; use `GOREV_DB_PATH`. The environment variables the server reads are
`GOREV_DB_PATH`, `GOREV_ROOT`, `GOREV_API_PORT`, `GOREV_LANG`, `GOREV_API_HOST`, `GOREV_MODE`,
`GOREV_WORKSPACE_ID`, `GOREV_MCP_CONNECTION_MODE`, `GOREV_SERVER_PATH` and `GOREV_DOCKER_COMPOSE_FILE`.

## 🛠️ Platform-Specific Installation

### 🍎 macOS

**Manual Binary:**

```bash
curl -L https://github.com/msenol/gorev/releases/latest/download/gorev-darwin-amd64 -o gorev
chmod +x gorev
sudo mv gorev /usr/local/bin/
```

Use `gorev-darwin-arm64` on Apple Silicon.

**Security Note:** First run may require bypassing Gatekeeper:

- System Settings → Privacy & Security → "Allow Anyway"

### 🪟 Windows

**Manual Binary (PowerShell):**

```powershell
# Download and install
$url = "https://github.com/msenol/gorev/releases/latest/download/gorev-windows-amd64.exe"
$path = "$env:LOCALAPPDATA\Programs\gorev"
New-Item -ItemType Directory -Force -Path $path
Invoke-WebRequest -Uri $url -OutFile "$path\gorev.exe"

# Add to PATH
[Environment]::SetEnvironmentVariable("Path", "$env:Path;$path", "User")
```

### 🐧 Linux

**Manual Binary:**

```bash
curl -L https://github.com/msenol/gorev/releases/latest/download/gorev-linux-amd64 -o gorev
chmod +x gorev
sudo mv gorev /usr/local/bin/
```

Use `gorev-linux-arm64` on ARM64.

## 🧪 Testing Your Installation

### 1. CLI Test

```bash
gorev version
gorev mcp list
```

`gorev mcp list` prints the 27 MCP tools the server registers.

### 2. MCP Editor Test

Restart your MCP editor and test with your AI assistant:

```text
"Is Gorev working? Create a test task."
```

### 3. Check Logs

Gorev logs to stderr and does not write a log file under `~/.gorev`. Run the server in a terminal with debug
messages enabled to see them:

```bash
gorev serve --debug
```

## 🆘 Troubleshooting

### Common Issues

**"Command not found":**

- Restart your terminal/editor
- Check PATH environment variable
- Verify binary location

**MCP Connection Failed:**

1. Close your editor completely
2. Check JSON syntax in config file
3. Test `gorev serve` manually
4. Restart your editor

**Database Locked Error:**

Another Gorev server or editor may have the same database open. Close the other instances and try again. SQLite
creates `-wal` and `-shm` files next to the database while a server runs; do not delete them while a server has the
database open.

**VS Code Extension Issues:**

See the [VS Code Extension Guide](../../../gorev-vscode/README.md) for troubleshooting the extension.

### Platform-Specific Issues

**Windows - "Windows protected your PC":**

- Click "More info" → "Run anyway"
- Or add Windows Defender exclusion

**macOS - "Cannot be opened because developer cannot be verified":**

```bash
xattr -d com.apple.quarantine /usr/local/bin/gorev
```

**Linux - Permission denied:**

```bash
chmod +x /usr/local/bin/gorev
sudo restorecon -v /usr/local/bin/gorev  # SELinux systems
```

## 🔄 Updating

To update a global npm installation:

```bash
npm update -g @mehmetsenol/gorev-mcp-server
```

To always run the latest release without a global install, use `npx @mehmetsenol/gorev-mcp-server@latest`. For a
binary installed with the install script, run the script again with the new `VERSION`; for a manually installed
binary, download the new release as in Platform-Specific Installation above.

## ❌ Uninstalling

### Remove Gorev

```bash
# npm package
npm uninstall -g @mehmetsenol/gorev-mcp-server

# Manual binary
sudo rm /usr/local/bin/gorev

# Global database
rm -rf ~/.gorev  # WARNING: This deletes all your data
```

The install script also installs a wrapper at `/usr/local/bin/gorev` and the binary at `/usr/local/bin/gorev.bin`;
remove both if you used it. Workspace databases are in the `.gorev` directory of each workspace.

## 📚 Next Steps

After installation:

1. **[Quick Start Guide](../user/usage.md)** - Learn basic usage
2. **[MCP Tools Reference](../user/mcp-tools.md)** - Complete tool documentation
3. **[VS Code Extension Guide](../user/vscode-extension.md)** - Visual interface
4. **[Troubleshooting](../../debugging/)** - Common issues and solutions

## 💬 Support

Having trouble? Get help:

- [GitHub Issues](https://github.com/msenol/gorev/issues)
- [Documentation](https://github.com/msenol/gorev/tree/main/docs)

---

*This installation guide was created with assistance from Claude (Anthropic)*
