# Troubleshooting Guide

> **Version**: This documentation is valid for v0.19.0
> **Last Updated**: January 1, 2027

Common issues and solutions for the Gorev MCP server, REST API, Web UI and VS Code extension.

The examples use `gorev` for the release binary. With the npm package, prefix a command with
`npx @mehmetsenol/gorev-mcp-server@latest` (for example `npx ... mcp list`); with no command it runs `serve`.
Turkish domain terms (`gorev`, `proje`, `durum`, `beklemede` and so on) are part of the tool parameters and the
output.

---

## 📋 Quick Diagnostics

Run these commands first. Replace `5082` with the port your server uses (`--api-port`, `--port` or
`GOREV_API_PORT`).

```bash
gorev version
gorev mcp list | head
gorev daemon-status
ls -la .gorev/gorev.db
curl -s http://localhost:5082/api/health
```

`gorev version` prints:

```text
Gorev v0.19.0
Build Time: unknown
Git Commit: unknown
```

`gorev mcp list` prints the 27 MCP tools. `curl .../api/health` prints JSON like:

```json
{"pid":4242,"status":"healthy","time":1798002927,"uptime":2.968464503,"version":"v0.19.0"}
```

The binary has no `--version` flag (`gorev --version` is refused); use `gorev version`. The npm wrapper's `--version`
prints the package version (`0.19.0`) instead. The top-level commands are `completion`, `daemon`, `daemon-status`,
`daemon-stop`, `help`, `ide`, `init`, `mcp`, `mcp-proxy`, `seed-test-data`, `serve`, `template` and `version`; run
`gorev <command> --help` for their flags.

`gorev daemon-status` reads the lock file `~/.gorev-daemon/.lock` (under the `HOME` of the process). Only
`gorev daemon` writes that lock file; a `gorev serve` process does not, so `daemon-status` reports `NOT RUNNING`
while `serve` runs. Check `curl .../api/health` for a `serve` process.

**Two facts about the server:**

- The REST API and Web UI listen on the loopback interface (`127.0.0.1`) on the selected port, so they are reached
  from the machine of the server only. The API has no login: when `GOREV_API_HOST` opens it to other machines
  (`0.0.0.0` listens on every interface), keep the port off untrusted networks with a firewall.
- `GOREV_API_HOST` names the address of the REST API: the one the server listens on, and the one `gorev mcp-proxy`
  looks for a daemon at.

**Do not kill processes by name** (`pkill gorev`, `killall gorev` and so on): other sessions and projects may run
their own servers. Stop a process by its PID, or stop the daemon recorded in your `HOME` with `gorev daemon-stop`
(its lock file names the PID; do not run it with the `HOME` of another user or another instance).

---

## 🧰 Environment Variables and Database Location

The [REST API Reference](../../api/reference.md#environment-variables) has every variable the binary reads, with
its default and its values. `GOREV_DEBUG`, `GOREV_LOG_LEVEL` and `GOREV_DATA_DIR` are **not** read by the binary:
debug logging goes to stderr with `--debug`, and `GOREV_DB_PATH` selects the database file. Two details the table
does not hold:

- `GOREV_DB_PATH`: use an absolute path; it is not tilde-expanded.
- `GOREV_LANG`: the npm wrapper sets `GOREV_LANG=tr` when it is unset, so `LANG` alone does not change an npx
  launch.

Without `GOREV_DB_PATH`, the commands look for the database in the order the
[Multi-Workspace Guide](../features/multi-workspace.md#resolution-order) gives: `.gorev/gorev.db` in the working
directory and in up to three parent directories, then `~/.gorev/gorev.db`, then a database near the executable,
`gorev.db` under `GOREV_ROOT` among them. When none exists, a new database is created: under `GOREV_ROOT` when it is
set, in a source tree holding `internal/veri/migrations`, or as `gorev.db` in the working directory. If a command
created `./gorev.db` in a workspace, it is a different database from `.gorev/gorev.db`.

`serve` logs the chosen file on startup:

```text
Using database: /path/to/workspace/.gorev/gorev.db
```

`GOREV_DB_PATH` wins over all of the above. In local mode the `--db-path` flag of `serve` does **not** move the
database that `serve` opens (verified: `serve --db-path=...` still logged the workspace `.gorev/gorev.db`); set
`GOREV_DB_PATH` instead. In `daemon` local mode each registered workspace uses its own
`<workspace>/.gorev/gorev.db`; `gorev daemon --help` describes centralized mode and its `--db-path`.

---

## 🖥️ Server and Port Issues

### Server Won't Start: Port Already in Use

**Symptoms** (`serve`):

```text
❌ API Server error: failed to listen: listen tcp4 :5082: bind: address already in use
```

`serve` already printed its `Web UI` and `API` lines before this error. It keeps its stdio MCP loop running, but the
REST API and Web UI are not listening. Stop that process (Ctrl+C in its terminal, or the MCP client that runs it) and
choose another port. Several MCP clients that each start `serve` on 5082 hit the same error: the first one owns the
API, the others still answer MCP on stdio.

**Symptoms** (`daemon`):

```text
Error: the daemon server failed: failed to listen: listen tcp4 :5082: bind: address already in use
```

The daemon exits with code 1 (it prints its `🚀 Starting`/`✅ started` lines before the listen fails). Its lock file is
removed on the way out.

**Cause**: Another process listens on the port.

**Solutions**:

1. Find the listener with `lsof -i :5082` (Linux/macOS) or `ss -ltnp | grep :5082`, and stop only your own process.
2. Use a free port:
   - `gorev serve --api-port 5083`
   - `GOREV_API_PORT=5083 gorev serve`
   - `gorev daemon --port 5083`, or `GOREV_API_PORT=5083 gorev daemon --detach`
3. If you only need the stdio MCP server, turn the API off: `gorev serve --no-api`. It logs
   `🔗 Gorev MCP Server started (API disabled)` and binds no port.

With the VS Code extension, `gorev.apiPort` must match the port the server actually listens on. When the extension
starts the server itself it runs `serve --debug` without a port argument, so start the server yourself on the other
port and set `gorev.apiPort` or `gorev.serverUrl` to it.

### `gorev serve` Prints a Lot of `DEBUG:` Lines

Every command that opens a database logs a large block of `DEBUG:` migration lines to stderr even without `--debug`
(132 lines in one `serve` start; for example `DEBUG: migrateDBWithFS called for platform: linux`). This is the
migration runner's own logging, not an error. With `--debug`, the server additionally logs `Debug mode enabled` and
`Language: en`.

---

## 🗄️ Database Issues

### Database Locked

**Symptoms**:

```text
Error: failed to create project: failed to save project: database is locked (5) (SQLITE_BUSY)
```

The step prefix differs per operation; the ending `database is locked (5) (SQLITE_BUSY)` is SQLite's error. The
command waits about 10 seconds before it fails (the connection sets `PRAGMA busy_timeout=10000` and WAL mode).

**Cause**: Another process holds a write transaction. Typical sources are a second Gorev server or daemon on the
same database file, a script or `sqlite3` session with an open transaction, or a database on a network/shared
filesystem that does not support SQLite's shared-memory locks.

**Solutions**:

1. Wait and retry; the other writer may be finishing.
2. Close the other program that uses the database. Stop your own Gorev instances by PID or `gorev daemon-stop`; do not
   kill processes by name.
3. Keep the workspace on a local disk if it is on a network share.
4. **Do not delete `.gorev/gorev.db-wal` or `.gorev/gorev.db-shm`** while the database is in use, and do not switch
   the journal mode with `PRAGMA journal_mode=DELETE`. In WAL mode those files hold committed data that is not yet in
   the main file; deleting them loses data.

### Corrupted or Unreadable Database

**Symptoms** (a file that is not a SQLite database):

```text
failed to create the data manager: failed to configure database:
failed to enable WAL mode: file is not a database (26)
```

**Symptoms** (a truncated or damaged SQLite file):

```text
failed to configure database: failed to enable WAL mode: database disk image is malformed (11)
```

**Symptoms** (a path that cannot be opened or is a directory):

```text
failed to configure database: failed to enable WAL mode: unable to open database file: out of memory (14)
```

**Causes**: `GOREV_DB_PATH` or the workspace database path does not point to a SQLite database you can open: the file
is damaged or empty, the path is a directory, or its directory is not writable.

**Solutions**:

1. Check which file is used: run the command with `gorev mcp --debug call proje_listele` and read
   `Debug: Using database: ...` on stderr, or check `Using database:` in the `serve` log.
2. Stop every process that has the database open, and copy the damaged file (and any `-wal`/`-shm` files next to it)
   aside for inspection. Do not edit the database by hand.
3. Restore from a backup if you have one: move the damaged file and any `-wal`/`-shm` files beside it aside, create a
   fresh database with `gorev init`, and import the JSON backup (`gorev_export`; see Export and Import Issues below):

   ```bash
   gorev init
   gorev mcp call gorev_import file_path=/path/to/backup.json preserve_ids=true
   ```

   Default templates are recreated when a database is opened. A custom template is restored only if the backup was
   made with `include_templates=true`.
4. If there is no backup, the data in the damaged file may not be recoverable. Keep a copy before trying anything else.

### Database Migration Failed

**Symptoms**:

```text
Error: failed to create the data manager: Database migration failed:
failed to execute migration 1: SQL logic error: table projeler already exists (1)
```

The version number and SQLite error vary. The binary embeds migrations `000001` through `000019`; when it opens a
database it applies the missing ones, each in one transaction with its row in `schema_migrations` (`version`,
`dirty`), and creates the default templates. A migration that fails leaves nothing of itself behind, but an existing
conflicting schema still makes it fail.

**Solutions**:

1. Do not run migration files or edit `schema_migrations` by hand. That bypasses the transaction and the checks.
2. Stop the processes that have the database open; copy the database aside.
3. Restore from a backup into a fresh workspace as described above, and report the exact error with your
   `gorev version` and a copy of the database if the problem repeats.

### Backup and Restore

Use `gorev_export` and `gorev_import` (the tools, not a CLI `export`/`import` command; those commands do not exist):

```bash
# Logical backup of tasks, projects, tags and dependencies, plus the templates
gorev mcp call gorev_export output_path=/home/you/backup.json include_templates=true

# Restore into a new, empty workspace: keep the IDs so repeated records match
cd /path/to/new-workspace
gorev init
gorev mcp call gorev_import file_path=/home/you/backup.json preserve_ids=true
```

The export is self-contained and safe while a server runs. For a raw file backup, stop every server, daemon and CLI
process that uses the database, then copy the whole `.gorev/` directory (including `gorev.db-wal` and
`gorev.db-shm` if they exist). Do not copy only `gorev.db` while a server has it open: recent commits may be in the
`-wal` file.

The export holds no AI configuration. The keys of the AI providers are sealed in the database with the key file
`~/.gorev-daemon/ai.key`: a raw copy of the database opens them only where that file is. Back it up with the
database, or configure the providers again after a restore.

---

## 🌐 Web UI Issues

### Web UI Not Loading

**Symptoms**: the browser shows a blank page, a connection error, or 404 for a path.

**Checks**:

1. Is the API enabled? `serve --no-api` logs `🔗 Gorev MCP Server started (API disabled)` and serves no HTTP. Start
   without `--no-api`.
2. Did the API bind? Look at the startup log:

   ```text
   🚀 Unified Gorev Server started:
   📱 Web UI: http://localhost:5082
   🔧 API: http://localhost:5082/api/v1
   🔗 MCP: stdio (for AI assistants)
   ```

   If the API port was in use, `serve` logs `❌ API Server error: ... address already in use` (see the port section).
3. Request the root and health endpoints: `curl -s -o /dev/null -w '%{http_code}\n' http://localhost:5082/` returns
   `200` and the HTML page when the server is up; `curl -s http://localhost:5082/api/health` returns the health JSON.
   Unknown paths return 404. `/api/v1/health` returns `{"status":"ok","time":...}`.
4. Clear the browser cache or try another browser; the Web UI is embedded in the binary (v0.19.0), so there is no
   separate UI file to install. Check the version with `gorev version`.

The Web UI is served on the same port as the API and WebSocket. The server listens on the loopback interface,
unless `GOREV_API_HOST` names another address.

### Web UI Not Reachable From Another Machine

**Symptoms**: `http://localhost:5082` works on the machine of the server, but `http://192.168.1.20:5082` (its address
on the network) does not load from a phone or another computer; `curl` reports `Connection refused`.

**Cause**: the server listens on `127.0.0.1` by default. The REST API has no login, so it is reached from its own
machine only until it is told otherwise.

**Solutions**:

1. To reach it from other machines, name every interface: `GOREV_API_HOST=0.0.0.0 gorev serve`, or
   `GOREV_API_HOST=0.0.0.0 gorev daemon` for the daemon. Anyone who reaches the port can read and change the tasks:
   keep it on a network you trust, or forward the port over SSH.
2. In Docker the container listens on every interface already, and `docker-compose.yml` publishes the port on
   `127.0.0.1` of the host only. To publish it elsewhere, change the `ports` entry of the file.
3. The tools on the machine of the server need nothing: the lock file, `gorev mcp-proxy` and `gorev daemon-status`
   go on using `localhost` when `GOREV_API_HOST` is `0.0.0.0`.

### API Connection Errors

**Symptoms**: browser console shows `ERR_CONNECTION_REFUSED` or a failed `fetch`; the Web UI shows:

```text
Workspace Error
Failed to connect to server. Please make sure the server is running.
```

**Cause**: The page cannot reach the API on the same origin; the server is stopped, on another port, or was started
with `--no-api`.

**Solutions**:

1. Check `curl http://localhost:5082/api/health`; start the server, or open the Web UI on its real port.
2. When developing the Web UI with `npm run dev`, Vite listens on port `5001` and proxies `/api` to
   `http://localhost:5082`. The server's CORS allows the origins `http://localhost:5000` through
   `http://localhost:5003`. If your API port is not 5082, the dev proxy and the language sync (below) still point at
   5082.
3. Check the browser DevTools Network tab for the request. After a workspace is selected, the Web UI adds the headers
   `X-Workspace-Id`, `X-Workspace-Path` and `X-Workspace-Name`.
4. Go's bind error is the `failed to listen: ... bind: address already in use` line from the port section; the
   Node-style `listen EADDRINUSE` text comes from a Node program, not from this binary.

### Workspace Not Loading

**Symptoms**: the Web UI shows:

```text
Workspace Error
No workspaces registered. Please use VS Code extension or MCP client to register a workspace.
```

**Cause**: Workspaces are registered with the running server in memory (`WorkspaceManager.workspaces`); there is no
workspace registry database and no `workspace register` CLI command. A new `serve` or `daemon` process starts with an
empty list; a daemon restart forgets the workspaces registered before it (the clients register again when they
connect).

**Solutions**:

1. Open the workspace in the VS Code extension (it registers on activation), connect an AI client through
   `gorev mcp-proxy` (it registers the workspace it finds), or register it with the API:

   ```bash
   curl -s -X POST http://localhost:5082/api/v1/workspaces/register \
     -H 'Content-Type: application/json' \
     -d '{"path":"/path/to/project","name":"My Project"}'
   ```

   A successful answer names `workspace_id` and the workspace; the path must be a directory that exists:
   `workspace path is not a directory: /path` (400) or `Workspace path is required` (400) otherwise. In the default
   local mode, registration creates `<path>/.gorev/gorev.db` when needed.
2. The Web UI stores the selected workspace under the localStorage key `gorev:selected-workspace`. If an old ID stays
   selected, clear that key in DevTools (Application → Local Storage) or press the refresh button in the workspace
   switcher; the page selects the first workspace when none is saved.
3. In daemon mode, a request that needs a workspace (for example `GET /api/v1/tasks`) with a missing or unknown
   `X-Workspace-Id` gets the error
   `{"error":true,"message":"runtime error: invalid memory address or nil pointer dereference"}` (a 500 from the API's
   recover middleware). Register a workspace and send its ID in the header (the Web UI, extension and MCP proxy do
   this). In `serve` mode a missing or unknown header falls back to the database `serve` opened for itself.
4. A daemon keeps a database handle open for every registered workspace until it is unregistered with
   `DELETE /api/v1/workspaces/WORKSPACE_ID`.

### Language Not Switching

**Symptoms**: the Web UI or the server answers stay Turkish after choosing English (or the other way round).

**Causes and solutions**:

1. The language of the process is `--lang` > `GOREV_LANG` > `LANG` > Turkish. For an MCP server, set the environment
   in the client configuration:

   ```json
   "env": {
     "GOREV_LANG": "en"
   }
   ```

   For a shell: `GOREV_LANG=en gorev serve` or `gorev serve --lang=en`. The npm wrapper forces `GOREV_LANG=tr` when
   it is unset, so pass `GOREV_LANG`, not just `LANG`.
2. The Web UI switcher keeps the UI language in the localStorage key `gorev_language`. Delete that key in DevTools to
   reset the UI to Turkish; the built-in UI strings then follow the switcher.
3. The switcher also sends `POST /api/v1/language` to the server which serves the page, to change the language of
   the server, whatever the address and the port of that server. To do the same by hand, on the port of the server:

   ```bash
   curl -s -X POST http://localhost:5082/api/v1/language \
     -H 'Content-Type: application/json' -d '{"language":"en"}'
   ```

   The API answers `{"language":"en","message":"Language changed to en","success":true}`; an unsupported value
   answers `{"error":"Language must be one of 'tr', 'en'","success":false}`. `GET /api/v1/language` returns the
   current process language.
4. Some Web UI strings are hardcoded in Turkish in either language; for example the New Task dialog
   (`Yeni Görev Oluştur`, `Bir şablon seçin:`). That is a known limitation of the current UI, not a setting.

---

## 💻 VS Code Extension Issues

The extension talks to the server over the REST API (it does not read MCP client configuration files). The Kilo Code
extension is **not** required, and `.kilocode/mcp.json` is not used by the Gorev extension.

### Extension Not Detecting Workspace

**Symptoms**: the task view shows `No tasks yet`; the status bar shows `$(folder) No Workspace` with the tooltip
`No workspace registered`.

**Solutions**:

1. Open a folder in VS Code. The extension registers the first workspace folder on activation; with no folder it logs
   `[UnifiedServerManager] No workspace folder found, skipping registration` and leaves the status bar without a
   workspace.
2. Check that the API is reachable on `gorev.apiHost` / `gorev.apiPort`, or `gorev.serverUrl` when set. The default
   host is `localhost` and the default port is `5082`.
3. Read the Output panel → **Gorev**. The connection lines begin with `[UnifiedServerManager]` and name the connection
   mode, the command started and the registered workspace ID.
4. The extension saves the generated workspace ID in `gorev.workspaceId` in `.vscode/settings.json`. When the tree is
   empty although tasks exist, check that tasks are in the same database: the extension passes
   `GOREV_DB_PATH=<folder>/.gorev/gorev.db` to the server it starts, and the server
   registration uses `<folder>/.gorev/gorev.db`. A CLI run in a folder without `.gorev/gorev.db` creates
   `./gorev.db` instead (see database location); run `gorev init` in the workspace before using the CLI so both use
   `.gorev/gorev.db`, or set `GOREV_DB_PATH` to the same file.
5. Run the `gorev.refreshTasks` command (Gorev: Refresh Tasks) or reload the window (Developer: Reload Window).
   Auto-refresh is off by default (`gorev.refreshInterval` defaults to 0).

### Extension Shows Disconnected / Could Not Connect

**Symptoms**: the status bar shows `$(x) Gorev: Disconnected`; notifications say:

```text
Gorev: Could not connect to API server. Please make sure the server is running.
Gorev API server is not running. Please start the server with: ./gorev serve --api-port 5082
```

**Causes and solutions**:

1. No server answers on the configured host/port. Start one: `gorev serve --api-port 5082` (or let the extension
   start it). Set `gorev.connectionMode` (default `auto`), or for a local binary set `gorev.connectionMode` to `local`
   and `gorev.serverPath` to the binary (`/usr/local/bin/gorev`). In `local` mode the extension runs `serverPath` when
   it exists, otherwise `gorev` from `PATH`; the extension logs a warning about falling back to the npm package
   although the code uses `gorev` from `PATH`. In `auto` mode the extension runs
   `npx @mehmetsenol/gorev-mcp-server serve --debug`; if that fails it shows `Gorev: Failed to start server. ... Please
   ensure @mehmetsenol/gorev-mcp-server is installed.` Open the **Gorev** Output channel for the spawn log.
2. The server the extension starts listens on port 5082 unless `GOREV_API_PORT` was set in the environment VS Code
   inherited; the extension sets only `GOREV_DB_PATH` (it inherits the rest of the environment). For another port,
   start the server yourself with `--api-port` and point `gorev.apiPort` or `gorev.serverUrl` at it.
3. Start a server manually after VS Code started, then reload the window (Developer: Reload Window) so activation runs
   again and registers the workspace. The command `gorev.connect` (Gorev: Connect to Server) only reconnects the API
   client and refreshes the views; it does not register the workspace.
4. In `remote` mode the extension does not start a server; start one where `gorev.apiHost`/`gorev.apiPort` (or
   `gorev.serverUrl`) points. Read the Output channel **Gorev** for the failed request or spawn error; the
   WebSocket channel is **Gorev WebSocket** and the MCP test command writes to **Gorev Debug**.
5. If the AI assistant in VS Code does not show the MCP tools, that is the MCP client's configuration, not the
   extension's connection; see the MCP Configuration Issues section below.

### Extension Commands Not Working

**Symptoms**: `Command 'gorev.createTask' not found` or another `gorev.*` command is missing from the palette.

**Cause**: the extension is not installed, disabled, or did not activate.

**Solutions**:

1. Check the installation: `code --list-extensions | grep gorev` should list `mehmetsenol.gorev-vscode`.
2. Reinstall if needed:

   ```bash
   code --uninstall-extension mehmetsenol.gorev-vscode
   code --install-extension mehmetsenol.gorev-vscode
   ```

3. In the Extensions view search for `gorev`, make sure the extension is enabled and not in an error state. The
   extension activates on startup (`onStartupFinished` in `package.json`); check Output → **Gorev** for activation
   errors and reload the window.

---

## 🔧 MCP Configuration Issues

The MCP client runs its own server process over stdio (`serve`) or connects through the proxy (`mcp-proxy`). The
configuration file is read by the MCP client, not by Gorev.

### Claude Desktop: Server Not Connecting

**Config file locations**:

- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`
- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Linux**: `~/.config/Claude/claude_desktop_config.json`

**Working configurations**:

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

The npm wrapper runs `serve` when no command is given, so this starts the stdio MCP server plus the REST API/Web UI
on port 5082. With the binary, give the command yourself:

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

The `serve` argument is required for the binary: without arguments it prints help and exits. `mcp-proxy` is another
command with the same config shape (`"args": ["...", "mcp-proxy"]`); it connects to a shared daemon and starts one when
needed.

**Checks**:

1. Validate the JSON with `jq . <path to the config file>` (the path is in the list above).
2. Test the binary outside the client: `gorev version` and `gorev mcp list`. To test the stdio handshake:

   ```bash
   printf '%s\n' \
     '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{}}}' \
     '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
     | timeout 10 gorev serve --no-api
   ```

   The first line of stdout is the `initialize` result (server name `gorev`), the second is the tool list of 27
   tools; stop with the timeout (the server waits for more input). Diagnostics go to stderr.
3. Quit and reopen Claude Desktop after changing the configuration. Do not kill processes by name; close the app
   normally.
4. If the client reports nothing, a bridge or proxy error appears in its own MCP logs. With the npm package, the
   wrapper prints `Error: Binary not found for platform ...` when the downloaded binary is missing; reinstall the
   package (`npm install -g @mehmetsenol/gorev-mcp-server@latest`).
5. `GOREV_DATA_DIR` in old configs is ignored; use `GOREV_DB_PATH` (absolute path) if you need a specific database,
   or run `gorev init --global` once for `~/.gorev/gorev.db`.

### Cursor and Other MCP Clients: Tools Not Available

**Symptoms**: the assistant does not list the Gorev tools (for Cursor, the tools do not appear in the server list or
chat).

**Solutions**:

1. Use the same `mcpServers` entry as above in the client's configuration; Cursor reads `.cursor/mcp.json` in the
   workspace root. The server command and argument rules are the same: npx package with no command defaults to
   `serve`; the binary needs `"args": ["serve"]`.
2. Check the JSON with `jq .` and reload/reopen the client. An MCP client only starts the server after its config is
   valid.
3. Run the non-interactive test from the previous section (`gorev mcp list`, then the `printf ... | timeout 10 gorev
   serve --no-api` handshake). If that works but the client does not, the problem is in the client's configuration or
   logs.
4. The VS Code extension's REST connection is separate from MCP configuration; installing the extension does not add
   MCP tools to an assistant.

### `mcp-proxy` Cannot Start or Reach the Daemon

**Symptoms**:

```text
Error: failed to get the daemon: failed to start the local daemon:
exec: "gorev": executable file not found in $PATH
```

The message then continues: `Make sure the binary is on PATH, or name its path in GOREV_SERVER_PATH`.

or `failed to start the local daemon: fork/exec /nonexistent/gorev: no such file or directory`, or:

```text
Error: failed to get the daemon: remote daemon at http://127.0.0.1:59999 is not accessible
```

**Cause**: `mcp-proxy` first uses a healthy existing daemon from the lock file `~/.gorev-daemon/.lock` in every mode.
Otherwise it picks how to find the daemon from `GOREV_MCP_CONNECTION_MODE` (`auto` by default):

- In `auto`, it goes to remote mode when `GOREV_API_HOST` names a daemon on another machine, an address of a network
  or a name. Otherwise, when the variable is not set or names `localhost`, the loopback interface or every interface,
  it tries docker when `docker-compose` and `./docker-compose.yml` exist, then local mode.
- local mode runs `gorev` from `PATH` or `GOREV_SERVER_PATH` with `daemon --detach --port <port>`, on the address
  `GOREV_API_HOST` names.
- remote mode asks `http://$GOREV_API_HOST:$GOREV_API_PORT/api/health`; it starts nothing.
- docker mode runs `docker-compose -f $GOREV_DOCKER_COMPOSE_FILE up -d` (default `./docker-compose.yml`).

**Solutions**:

1. Local mode: put `gorev` on `PATH` or set `GOREV_SERVER_PATH=/absolute/path/to/gorev` (or use the npm package,
   which runs its bundled binary). A local daemon is named by every value of `GOREV_API_HOST` which is not an address
   of a network or a name: leaving it unset, `localhost`, `127.0.0.1` and `0.0.0.0` all keep the automatic mode local.
2. Remote mode: start the daemon on that host and port (`gorev daemon --port <port>`), or correct `GOREV_API_HOST` and
   `GOREV_API_PORT`. The variable also names where a daemon listens: one started with `GOREV_API_HOST=192.168.1.20`
   listens on that address only.
3. Check the lock file state with `gorev daemon-status`. A crashed daemon leaves its lock file; status reports:

   ```text
   ❌ Daemon Status: NOT RUNNING
      Reason: stale lock file found (PID 999999 not running)
   ```

   and removes the stale lock. The next `gorev daemon --detach` or `mcp-proxy` starts without anyone removing the file
   by hand. With no lock file the reason is `failed to read the lock file: lock file not found`. When another
   daemon answers at the address of the lock, the reason names both processes and the file is removed as well.

   A lock whose process runs and answers nothing is kept: nothing proves that the process is not the daemon.
   Where nothing listens at the address, the reason ends with `nothing listens at its address. The lock file is
   kept, and the next start replaces it`. That is the lock of a daemon which crashed after an unclean shutdown,
   whose PID another process has since: the next `gorev daemon --detach` or `mcp-proxy` takes the file. Where
   something takes connections at the address without answering, the daemon may be hung:

   ```text
   ❌ Daemon Status: NOT RUNNING
      Reason: nothing answers at http://localhost:5082, and the process 12345 the lock file names runs: the daemon
   may be hung, and its lock file is kept. Look at it with `ps -p 12345` and end it yourself if it is the daemon
   ```

   A start is then refused with the same reason: look at the process, end it yourself if it is the daemon, then
   start again.

   A daemon which was started less than ten seconds ago counts as running until it answers: `gorev daemon-status`
   answers `RUNNING` for it and its lock file stays. `gorev daemon --detach` goes by the same look at the lock
   file: with a daemon which runs it answers `A daemon runs already` with the PID and the URL of that daemon,
   and starts nothing.
4. `mcp-proxy` registers the workspace whose `.gorev` directory it finds walking up from the current directory;
   when it finds none, it registers your home directory. Start the MCP client inside a workspace initialized with
   `gorev init` so tasks go to the intended `.gorev/gorev.db`.
5. For a `daemon`, a workspace request needs its `X-Workspace-Id`, which the proxy obtains from the registration
   answer; see Workspace Not Loading below.

---

## 📝 Template and Task Issues

### Template Not Found

**Symptoms**:

```text
Error: failed to get the template: template not found (alias): nope
```

from `gorev template show nope`; the tool call `gorev mcp create-task --template=nope ...` answers:

```text
Error: template not found: template not found (alias): nope
```

**Solutions**:

1. List the nine built-in templates and their aliases:

   ```bash
   gorev template list
   gorev template aliases
   ```

   The aliases are `bug`, `bug2`, `debt`, `feature`, `performance`, `refactor`, `research`, `security` and `spike`.
2. Show one template and its ID and fields: `gorev template show bug`. The ID printed there is accepted anywhere an
   alias is accepted.
3. Recreate the default templates if they are missing: `gorev template init`. Default templates are also created
   automatically whenever a database is opened. There is no SQL file to import by hand for this; it is not a
   migration.
4. Use the tool directly with `gorev mcp call templateden_gorev_olustur 'template_id=bug' \
   'values={...}'`, or the shortcut `gorev mcp create-task --template=bug ...`; there is no `task create` CLI command.

### Required Field Missing or Invalid Value

**Symptoms** (when `title` was supplied to the `create-task` shortcut):

```text
Error: ❌ Required fields missing!

Template: Bug Report
Missing fields: description, module, environment, steps, expected, actual

Required fields for this template:
- title (text)
- description (text)
- module (text)
- environment (select [development, staging, production])
- steps (text)
- expected (text)
- actual (text)
- priority (select [dusuk, orta, yuksek])
```

The output ends with an example `templateden_gorev_olustur template_id='bug' values={...}`. A `select` value outside
its options fails on its own:

```text
Error: invalid value for field 'environment': 'prod'. Valid values: development, staging, production
```

**Cause**: The template names its fields; they are English names in every language (`title`, `module`, ...). A field
marked `(required)` is required even when it has a default: `priority` has default `orta` but must be sent when
calling the tool directly. The `create-task` shortcut sends the default of the template when `--priority` is
not given.

**Solutions**:

1. Read the fields of the template with `gorev template show bug`. For the Bug Report template, `priority` options
   are `dusuk`, `orta`, `yuksek`; `environment` options are `development`, `staging`, `production`.
2. Provide every field, for example:

   ```bash
   gorev mcp call proje_olustur name="Demo" definition="Demo project"
   gorev mcp call aktif_proje action=set project_id=PROJECT_ID
   gorev mcp create-task --template=research \
     --value topic="Dark mode" --value purpose="Decide on a palette" \
     --value questions="Which colors change?" --value criteria="The decision is written down"
   ```

   A task is created in the active project. Without one it fails:

   ```text
   Error: failed to create task: No active project has been set yet.
   ```

   Use `gorev mcp projects` to find a project ID and
   `gorev mcp call aktif_proje action=set project_id=PROJECT_ID` to set it.
3. The Web UI's New Task dialog also lists templates and fields; the fields in the tool call must still satisfy the
   template's rules.

### Task List Is Empty or Cut Short

**Symptoms**: `No tasks found yet.`, only some tasks are shown, or a page beyond the end says
`No more tasks available`.

**Causes and solutions**:

1. `all_projects` defaults to true in the `gorev mcp list-tasks` shortcut; when false, only tasks of the active project
   are shown. Set the active project or pass `all_projects=true`.
2. `gorev_listele` returns pages: `limit` defaults to 50 (at most 200) and `offset` skips tasks. The header says how
   many root tasks are shown in total:

   ```text
   Tasks (1-1 / 5)
   ```

   Increase `--limit` or use `--offset` to reach later tasks; `No more tasks available` means the offset is past the
   last task.
3. An invalid `status` is refused:

   ```text
   Error: invalid value for field 'status': 'bogus'. Valid values: beklemede, devam_ediyor, tamamlandi, iptal
   ```

4. The wrong database file may be open: check `Using database:` or `gorev mcp --debug ...`; a workspace served by the
   extension or daemon uses `<workspace>/.gorev/gorev.db`. The VS Code extension also filters by search, status and
   other toolbar filters; clear them and its default page size is `gorev.pagination.pageSize` (100, range 10–500).

---

## 📦 Export and Import Issues

### Export Fails or Writes Nothing

**Symptoms**:

```text
Error: failed to save export file: Output path is required
Error: failed to save export file: Invalid format: xml
```

or for `output_path` pointing to an existing directory:
`Error: failed to save export file: ... rename ...: file exists`. The command line has no command for an export;
use the tool:

```bash
gorev mcp call gorev_export output_path=/home/you/backup.json
gorev mcp call gorev_export output_path=/home/you/backup.json include_templates=true format=json
gorev mcp call gorev_export output_path=/home/you/tasks.csv format=csv include_completed=false
```

The successful answer reports the format and path and the counts:

```text
✅ Export successful!

📄 **json format**: /home/you/backup.json
📊 **Statistics**:
- Tasks: 1
- Projects: 1
- Tags: 1
- Templates: 0
```

**Facts and fixes**:

- `output_path` is required and names a file, not a directory; `format` is `json` (default) or `csv`. Missing parent
  directories are created.
- Defaults: `include_completed=true`, `include_dependencies=true`, `include_templates=false`,
  `include_ai_context=false`. Templates and AI context are included in JSON only; a CSV has one row per task with the
  columns `ID`, `Title`, `Description`, `Status`, `Priority`, `Project`, `Created`, `Updated`, `Tags`.
- The file is written under a temporary name next to its destination and renamed into place, so a failed export
  leaves an existing file untouched. A new file is readable by its owner only (`-rw-------`). There is no timeout
  option and no chunked export; filter with `project_filter` or `date_range` when needed.
- `gorev_import` reads JSON exports only. Feeding it a CSV file fails:
  `Import failed: failed to decode JSON: invalid character 'I' looking for beginning of value`.

### Import Conflicts

**Symptoms**: the import reports conflicts (the count and type) and skips records:

```text
✅ **Import completed successfully**

📊 **Statistics**
- Imported tasks: 0
- Imported projects: 0
- Imported tags: 1
- Imported templates: 0

⚠️ **Conflicts (2)**
- Project resolution: skip
- Task resolution: skip
```

**Cause**: with `preserve_ids=true`, a project, template or task in the file exists in the workspace. The default
`conflict_resolution` is `skip`; `prompt` is reported as a resolution and also keeps the existing record (it does not
open a prompt); `overwrite` replaces it. Without `preserve_ids`, the import assigns new IDs to everything and does not
find conflicts, so importing the same file twice creates duplicate projects/tasks (observed: repeated imports kept
adding tasks in a test workspace).

**Solutions**:

```bash
# Report what is in the file and which conflicts an import would hit; change nothing
gorev mcp call gorev_import file_path=/home/you/backup.json preserve_ids=true dry_run=true

# Keep existing records; import only new ones
gorev mcp call gorev_import file_path=/home/you/backup.json preserve_ids=true

# Replace existing records with the file
gorev mcp call gorev_import file_path=/home/you/backup.json preserve_ids=true conflict_resolution=overwrite
```

Other options: `import_mode` only accepts `merge` (`Import failed: Invalid import mode: replace` for anything else);
a missing file answers `Import failed: File not found: /path`; `project_mapping` maps a file project ID to an existing
workspace project ID. The answer ends with `Errors` or `Warnings` lists when some records could not be imported (for
example a dependency that would make a circle). An import never replaces the whole workspace.

---

## ⚡ Performance and Large Workspaces

- List tasks through `gorev_listele` with filters (`status`, `tag`, `all_projects`) and pagination (`limit`, `offset`)
  instead of loading everything; `limit` is capped at 200 and the response stays under about 20,000 characters,
  saying how many tasks were left out. The extension loads tasks in pages set by `gorev.pagination.pageSize`
  (default 100, range 10-500).
- Search with `gorev_search` (advanced filters or full-text search on the FTS5 index `gorevler_fts`) instead of
  filtering long lists client-side.
- The extension refreshes on a timer only when `gorev.refreshInterval` is greater than 0 (default 0, disabled); a
  value in seconds enables periodic refresh.
- A daemon keeps one database connection handle per registered workspace until the workspace is unregistered
  (`DELETE /api/v1/workspaces/WORKSPACE_ID`) or the daemon stops. Unregister workspaces you are finished with.
- There is no cache-size setting to tune; if memory or latency grows without explanation, include `gorev version`, the
  task counts (`gorev mcp call ozet_goster`) and the database size in an issue report.

---

## 🧪 Diagnostic Tools

### Enable Debug Mode

- `gorev serve --debug`: logs `Debug mode enabled` and `Language: <lang>`, plus ordinary server logs, to stderr.
- `gorev mcp --debug call <tool> ...`: writes `Debug: Using database: ...` and the tool parameters to stderr.
- `gorev mcp-proxy --debug`: logs the daemon URL, workspace, registration and forwarded messages to stderr; stdout
  stays clean for the MCP protocol.
- `gorev daemon` has no `--debug` flag. Run it in the foreground to see its logs. `gorev daemon --detach` discards
  the daemon's output (no log file is created); the parent prints only the confirmation with PID, URL, mode and lock
  file path to stderr:

  ```text
  ✅ Daemon started in background
  📋 PID: 12345
  🔗 URL: http://localhost:5082
  📦 Mode: local
  💾 Lock file: /home/user/.gorev-daemon/.lock
  Use 'curl http://localhost:5082/api/health' to check status
  ```

- `GOREV_DEBUG` and `GOREV_LOG_LEVEL` do nothing, and the server writes no log file (also none under `~/.gorev`).
  Redirect stderr if you want to keep logs: `gorev serve --debug 2>&1 | tee gorev.log`.

### Database Inspection

The SQLite database is `.gorev/gorev.db` (or the file named by `GOREV_DB_PATH`). If `sqlite3` is installed, these
queries work; they are read-only. Table names keep Turkish domain terms, while columns were renamed to English in
migration `000011`:

```bash
# Applied migrations: 19 on a v0.18.0 database
sqlite3 .gorev/gorev.db "SELECT MAX(version) FROM schema_migrations;"

# Row counts
sqlite3 .gorev/gorev.db "SELECT 'projeler', COUNT(*) FROM projeler
  UNION ALL SELECT 'gorevler', COUNT(*) FROM gorevler
  UNION ALL SELECT 'baglantilar', COUNT(*) FROM baglantilar;"

# Five newest tasks
sqlite3 .gorev/gorev.db "SELECT title, status, created_at FROM gorevler
  ORDER BY created_at DESC LIMIT 5;"
```

The migration table is `schema_migrations(version, dirty)`, not `schema_version`. The full-text table is
`gorevler_fts`; it is maintained by triggers, so do not rebuild or edit it by hand. Without `sqlite3`, use the tools:
`gorev mcp call ozet_goster`, `gorev mcp list-tasks` and `gorev mcp call gorev_search mode=nlp query=...`.

### Health Check Script

Run this from the workspace directory. It needs `gorev` on `PATH` (or set `GOREV_BIN`) and a server; pass the port as
the first argument (default `GOREV_API_PORT`, else 5082). It works with `serve`, whose health endpoint answers, but
`daemon-status` only reports on a `daemon` lock file.

```bash
#!/bin/bash
# health-check.sh
GOREV_BIN="${GOREV_BIN:-gorev}"
PORT="${1:-${GOREV_API_PORT:-5082}}"

echo "=== Gorev Health Check ==="
echo "Version:"
"$GOREV_BIN" version
echo "Daemon:"
"$GOREV_BIN" daemon-status
echo "Database:"
ls -lh "${GOREV_DB_PATH:-.gorev/gorev.db}"
echo "Server Health:"
curl -s "http://localhost:$PORT/api/health"
echo
echo "=== Health Check Complete ==="
```

---

## 💬 Getting Help

### Before Opening an Issue

Collect this information:

```bash
uname -a
gorev version
gorev mcp list | head
gorev daemon-status
ls -lh .gorev/gorev.db
```

Also include the server output around the failure. Start a terminal in the workspace and run `gorev serve --debug`
(or `gorev serve --no-api --debug` if port 5082 is busy), copy the first lines, and stop it with Ctrl+C. With
`sqlite3` installed, add the highest applied migration:
`sqlite3 .gorev/gorev.db "SELECT MAX(version) FROM schema_migrations;"`. If you use the npm package, include
`node --version` and `npm --version`.

### Useful Log Locations

- **Server**: stdout/stderr of `gorev serve` or `gorev daemon`; there is no log file by default. Capture with
  `2>&1 | tee gorev.log` if needed. `daemon --detach` writes nothing to a file.
- **VS Code extension**: Output panel → **Gorev** (connection, registration and API errors); special channels are
  **Gorev WebSocket** and **Gorev Debug** (the Test MCP Connection command).
- **MCP client (Claude Desktop, Cursor, ...)**: the client's own MCP logs; Gorev does not write them.
- **Web UI**: browser DevTools → Console and Network; the workspace headers appear in Network after a workspace is
  selected.
- **Database**: `.gorev/gorev.db` (or `GOREV_DB_PATH`) and its `-wal`/`-shm` companions while servers run.

### Reporting Bugs

Open an issue at https://github.com/msenol/gorev/issues with:

- Gorev version (`gorev version`) and operating system
- The command or MCP tool call that failed and the full error text (the server repeats some CLI errors; copy both)
- Whether you used the binary, the npm package, the VS Code extension or the Web UI
- Server output from `gorev serve --debug` around the failure
- Steps to reproduce and expected vs. actual behavior
- The database schema version (`SELECT MAX(version) FROM schema_migrations;`) if `sqlite3` is available
- Relevant logs from the client or extension output channels; **never** paste an API key (`gorev_ai` configure) or
  personal data

---

## 🧯 Common Error Messages

| Error | Cause | Solution |
|-------|-------|----------|
| `unknown command "import" for "gorev"` | CLI has no import/export/task/workspace/update commands | Use `gorev mcp call gorev_export` / `gorev_import`, `gorev mcp create-task`, or the API/extension |
| `failed to listen: ... bind: address already in use` | Port is taken | Stop your own process or use `--api-port`/`--port`/`GOREV_API_PORT` |
| `database is locked (5) (SQLITE_BUSY)` | Another writer holds the database past the 10s timeout | Wait or stop the other writer; do not delete `-wal`/`-shm` |
| `file is not a database (26)` / `database disk image is malformed (11)` | Wrong path or damaged file | Check `Using database:`, restore from export/backup |
| `Database migration failed: ...` | Conflicting schema or failed migration | Stop writers, restore from a backup; do not edit schema by hand |
| `template not found (alias): ...` | Unknown template ID or alias | `gorev template aliases` / `gorev template show <alias>` |
| `❌ Required fields missing!` | Template fields not all supplied | Read `gorev template show <alias>`; send every required field (even with a default) |
| `invalid value for field 'environment': ...` | Value outside the select options | Use the listed options (`development`, `staging`, `production`) |
| `No active project has been set yet.` | Task creation without an active project | `gorev mcp call aktif_proje action=set project_id=PROJECT_ID` |
| `runtime error: invalid memory address or nil pointer dereference` | Daemon API request without/unknown `X-Workspace-Id` | Register the workspace; use the Web UI, extension or `mcp-proxy` |
| `No workspaces registered. ...` | Server has no registered workspace (memory list empty) | Open in the extension, use `mcp-proxy`, or POST `/api/v1/workspaces/register` |
| `the key of the AI provider cannot be opened on this machine: ...` | The key file of the user is not there: the database came from another machine or user, or `~/.gorev-daemon/ai.key` was removed | Call `gorev_ai` with `action=configure` again; keep `~/.gorev-daemon/ai.key` with the backups of the database |
| `failed to get the daemon: ...` | `mcp-proxy` cannot start/reach daemon | Fix `GOREV_MCP_CONNECTION_MODE`, `GOREV_SERVER_PATH`, host/port; check `daemon-status` |
| `database already exists: ...` | `gorev init` on a directory that has a database | Use the existing database or another `GOREV_DB_PATH`; do not delete a live file |
| `failed to save export file: ...` / `Import failed: ...` | Bad path, format, mode, missing file | Pass a file `output_path`, `format` json/csv, `import_mode` merge; check the file exists |
| `stale lock file found (PID ... not running)` | A crashed daemon left `.lock` | `gorev daemon-status` removes it, or start a new daemon/proxy; do not delete other users' locks |
| `nothing answers at http://..., and the process ... is not known to be the daemon: nothing was signalled` | `gorev daemon-stop` found a lock written more than ten seconds ago whose process is there and answers nothing | Look at the process with `ps -p <PID>`; end it yourself if it is the daemon |
| `the daemon at http://... is the process ..., not the process ... the lock file names: nothing was signalled` | Another daemon answers at the address of the lock: started under another home directory, or in a container | Stop that one where it was started; `gorev daemon-status` removes the lock file of the daemon which is gone |
| `the daemon at http://... is the process ..., not the process ... the lock file names: the lock file was removed` | Another daemon answers at the address of the lock, which named a daemon which is gone | Nothing to remove: the next start takes the port only once that daemon is stopped |
| `nothing answers at http://..., and the process ... the lock file names runs: nothing listens at its address. The lock file is kept, and the next start replaces it` | The lock names a process which serves nothing there: a daemon which crashed and whose PID another process has since | Nothing to remove: the next `gorev daemon --detach` or `mcp-proxy` takes the lock file |
| `nothing answers at http://..., and the process ... the lock file names runs: the daemon may be hung, and its lock file is kept` | The lock names a process which runs and answers nothing while something takes connections at its address | Look at the process with `ps -p <PID>`; end it yourself if it is the daemon, then start again |

---

## 📚 Related Documentation

- [Installation Guide](installation.md)
- [MCP Tools Reference](../../api/MCP_TOOLS_REFERENCE.md)
- [VS Code Extension README](../../../gorev-vscode/README.md)
- [GitHub Issues](https://github.com/msenol/gorev/issues)
- [GitHub Discussions](https://github.com/msenol/gorev/discussions)
