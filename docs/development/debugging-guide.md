# Debugging Guide

This guide helps you debug issues with the Gorev VS Code extension and MCP server.

## Common Issues and Solutions

### Issue: Task and Project Lists Not Showing

#### Step 1: Clean Database

Stop the server or daemon first (`gorev daemon-stop` when a daemon runs). A command reads the file `GOREV_DB_PATH`
names when that variable is set; otherwise it looks for the workspace database `.gorev/gorev.db` and then the global
one, in the [resolution order](../guides/features/multi-workspace.md#resolution-order) of the multi-workspace guide.
The extension starts its server with `GOREV_DB_PATH` set to the workspace database.

```bash
rm -f <workspace>/.gorev/gorev.db
```

This deletes every task and project of that workspace. The next connection recreates the file (or run `gorev init`
in the workspace).

#### Step 2: Start the Server

```bash
cd gorev-mcpserver
make build
./gorev daemon --detach
```

The daemon runs in the background and serves the REST API on port 5082; its lock file is
`~/.gorev-daemon/.lock`. Check it with `./gorev daemon-status` and stop it with `./gorev daemon-stop`.

After the first `make build`, `go build -o gorev ./cmd/gorev` rebuilds the binary alone.

To debug your local build instead, stop the daemon and set `gorev.connectionMode` to `local` and `gorev.serverPath`
to the binary in VS Code settings; when no server answers, the extension starts `<serverPath> serve --debug` itself.
In the default `auto` mode it starts the `@mehmetsenol/gorev-mcp-server` npm package instead, and `gorev.serverPath`
is ignored.

#### Step 3: Debug VS Code Extension

1. Open the `gorev-vscode` folder in VS Code
2. Add a `.vscode/launch.json` with the configuration under "Enable Verbose Logging" below, then press F5 to launch
   Extension Development Host
3. The extension connects to the REST API at `http://localhost:5082` and registers the open folder as a workspace.
   If no server answers, it starts one itself (see Step 2)

#### Step 4: Create Test Data

In the extension:

1. Open Command Palette (Ctrl+Shift+P)
2. Run "Gorev Debug: Seed Test Data" command
3. Test data will be created

#### Step 5: Verify

1. Click on the Gorev icon in the left activity bar
2. Check Tasks and Projects panels
3. If lists are empty, click the refresh button

## Examining Debug Logs

### 1. Gorev Output Channel

- View > Output
- Select "Gorev" from dropdown (the extension's output channel; "Extension Host" shows only VS Code's host log)
- Debug commands write to the "Gorev Debug" channel

### 2. Developer Tools

- Help > Toggle Developer Tools
- Check Console tab for error messages

### 3. MCP Server Logs

- A server started by the extension writes its output to the "Gorev" output channel (`[Gorev Server]` lines)
- A detached daemon has no terminal and writes no log file: run `gorev daemon` in the foreground to see its log

## Troubleshooting

### "Not connected to MCP server" Message

- Check that a server answers at `http://localhost:5082/api/health` (`gorev daemon-status` checks a daemon)
- To debug your local binary, use the local mode described in Step 2
- Check the "Gorev" output channel for connection and server logs
- On Windows, there might be WSL path conversion issues

### API Response Errors

- The extension reads JSON from the REST API, not markdown: look for the failing call in `src/api/client.ts` and
  the type of the response in `src/models/`
- Check errors in the Output panel ("Gorev" channel)

### Empty TreeView

- Check the status bar ("Gorev: Connected") and the "Gorev" output channel for connection errors
- Verify `/api/v1/tasks` and `/api/v1/projects` answer for the registered workspace (`GET /api/v1/workspaces` lists
  the registered workspaces)
- On the CLI, `gorev mcp list-tasks` and `gorev mcp projects` run the same tools against the workspace database;
  they read the database found for the current directory and do not create one

## VS Code Extension Debugging Tips

### 1. Enable Verbose Logging

Add to your launch.json:

```json
{
  "type": "extensionHost",
  "request": "launch",
  "name": "Run Extension",
  "args": ["--extensionDevelopmentPath=${workspaceFolder}", "--log=verbose"]
}
```

### 2. Use Breakpoints

- Set breakpoints in TypeScript files
- Use conditional breakpoints for specific scenarios
- Use logpoints for non-intrusive debugging

### 3. Test Specific Commands

```typescript
// In debug console
await vscode.commands.executeCommand('gorev.createTask');
```

### 4. Check Extension Context

```typescript
// In debug console
vscode.extensions.getExtension('mehmetsenol.gorev-vscode')
```

## MCP Server Debugging

### 1. Enable Debug Mode

```bash
./gorev serve --debug
```

The `daemon` command has no `--debug` flag; run `serve --debug` in the foreground for a debug session.

### 2. Check Database

The database path is described in Step 1. Each row of `gorevler` carries the `workspace_id` of its workspace.

```bash
sqlite3 <workspace>/.gorev/gorev.db
.tables
SELECT * FROM gorevler;
```

### 3. Test MCP Tools Directly

Use the MCP protocol to test tools directly:

```json
{
  "jsonrpc": "2.0",
  "method": "tools/call",
  "params": {
    "name": "gorev_listele",
    "arguments": {}
  },
  "id": 1
}
```

## Performance Debugging

### 1. Profile Extension Startup

- Use VS Code's built-in profiler
- Check for slow activation events
- Optimize heavy operations

### 2. Memory Usage

- Monitor extension host memory
- Check for memory leaks
- Use Chrome DevTools for heap snapshots

### 3. TreeView Performance

- Test with large datasets
- Check rendering performance
- Optimize data providers

## Reporting Issues

When reporting issues, please include:

1. VS Code version
2. Extension version
3. MCP server version
4. Operating system
5. Error messages from Output panel
6. Steps to reproduce

## Additional Resources

- [VS Code Extension API](https://code.visualstudio.com/api)
- [VS Code Extension Testing](https://code.visualstudio.com/api/working-with-extensions/testing-extension)
- [MCP Protocol Documentation](https://modelcontextprotocol.io/docs)
