# Daemon Architecture - Gorev MCP Server

**Version:** v0.19.0 | **Last Updated:** December 27, 2026 | **Status:** Production

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture Components](#architecture-components)
3. [Lock File Mechanism](#lock-file-mechanism)
4. [Process Lifecycle](#process-lifecycle)
5. [Multi-Client MCP Proxy](#multi-client-mcp-proxy)
6. [REST API Server](#rest-api-server)
7. [WebSocket Real-Time Updates](#websocket-real-time-updates)
8. [VS Code Integration](#vs-code-integration)
9. [Security & Isolation](#security--isolation)
10. [Performance Considerations](#performance-considerations)
11. [Troubleshooting](#troubleshooting)

---

## Overview

Since v0.16.3, Gorev MCP Server can run as a **background daemon process**, providing persistent task management
infrastructure with multi-client support. This architecture enables multiple AI assistants (Claude, VS Code, Windsurf,
Cursor) to connect simultaneously while maintaining data consistency and real-time synchronization.

### Key Benefits

- **Single Instance Management**: one daemon per home directory (lock file), which prevents port conflicts
- **Persistent State**: the daemon survives client disconnections and IDE restarts
- **Multi-Client Support**: multiple MCP clients can connect simultaneously
- **Real-Time Updates**: WebSocket broadcasts keep subscribed clients synchronized
- **Auto-Start**: the VS Code extension starts the server it needs when none answers
- **Resource Efficiency**: one database connection pool and MCP handlers per workspace, shared by clients

### Design Philosophy

The daemon architecture follows these principles:

1. **Separation of Concerns**: MCP protocol, REST API, and WebSocket are independent layers
2. **Graceful Degradation**: Clients can still function if WebSocket fails
3. **Zero Configuration**: Works out-of-the-box with sensible defaults
4. **Developer Friendly**: Clear logging, health checks, and status endpoints

---

## Architecture Components

### Component Diagram

```mermaid
graph TB
    subgraph "Client Side"
        MCPProxy["cmd/gorev/mcp_proxy.go<br/>stdio to HTTP proxy"]
        ExtClients["VS Code extension / Web UI<br/>REST API and WebSocket clients"]
    end

    subgraph "Gorev Daemon Process"
        subgraph "Entry Point"
            Main[cmd/gorev/daemon.go<br/>Process Manager]
            Lock[internal/daemon/lockfile.go<br/>Lock File Manager]
        end

        subgraph "Protocol Layers"
            RestAPI[internal/api/server.go<br/>Fiber HTTP Server]
            WSHub[internal/websocket/server.go<br/>WebSocket Hub]
        end

        subgraph "Business Logic"
            Bridge[internal/api/mcp_bridge.go<br/>MCP to REST Bridge]
            Handlers[internal/mcp/handlers.go<br/>27 MCP Tools]
            Business[internal/gorev/<br/>Core Business Logic]
        end

        subgraph "Data Layer"
            DB[(SQLite<br/>.gorev/gorev.db)]
            FTS[(FTS5 Index<br/>Full-text Search)]
        end
    end

    Main --> Lock
    Main --> RestAPI
    RestAPI --> WSHub
    MCPProxy -->|POST /api/v1/mcp/*| RestAPI
    ExtClients -->|REST and WS| RestAPI
    RestAPI --> Bridge
    RestAPI --> Handlers
    Bridge --> Handlers
    Handlers --> Business
    Business --> DB
    Business --> FTS
    Business -.->|change events| WSHub
    WSHub -.->|broadcast| ExtClients

    style Main fill:#ff9,stroke:#333
    style Lock fill:#f9f,stroke:#333
    style Handlers fill:#9f9,stroke:#333
    style DB fill:#9cf,stroke:#333
```

### Process Flow Diagram

```text
┌────────────────────────────────────────────────────────────────────────┐
│                         Gorev Daemon Process                           │
│                     (http://localhost:5082 by default)                 │
├────────────────────────────────────────────────────────────────────────┤
│                                                                        │
│  ┌─────────────────────────────┐      ┌─────────────────────────────┐  │
│  │ REST API Server (Fiber)     │      │ WebSocket Hub               │  │
│  │ /api/health, /api/v1/*      │      │ /ws, /api/v1/ws/stats       │  │
│  │ + MCP bridge /api/v1/mcp/*  │      │ (clients per workspace)     │  │
│  └──────────────┬──────────────┘      └──────────────▲──────────────┘  │
│                 │ REST handlers and                  │ change events   │
│                 │ dispatchMCPTool                     │                 │
│                 ▼                                     │                 │
│  ┌─────────────────────────────┐                      │                 │
│  │ MCP Handlers and            │──────────────────────┘                 │
│  │ Business Logic (internal/   │                                        │
│  │ gorev)                      │                                        │
│  └──────────────┬──────────────┘                                        │
│                 │                                                       │
│                 ▼                                                       │
│  ┌─────────────────────────────┐                                        │
│  │ SQLite Database             │                                        │
│  │ (.gorev/gorev.db)           │                                        │
│  └─────────────────────────────┘                                        │
│                                                                        │
└────────────────────────────────────────────────────────────────────────┘

External Clients:
┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────┐
│ Claude Code  │  │ VS Code Ext  │  │   Windsurf   │  │  Cursor  │
│ (MCP/stdio)  │  │(REST + WS)   │  │ (MCP/stdio)  │  │(MCP/stdio│
└──────┬───────┘  └──────┬───────┘  └──────┬───────┘  └────┬─────┘
       │                 │                 │                │
       │ gorev mcp-proxy │ REST API        │ gorev mcp-proxy│
       │ (stdio to HTTP) │ and WebSocket   │ (stdio to HTTP)│
       └─────────────────┴─────────────────┴────────────────┘
                               │
                    ┌──────────▼──────────┐
                    │  Lock File          │
                    │  ~/.gorev-daemon/   │
                    │      .lock          │
                    └─────────────────────┘
```

### Component Responsibilities

| Component | File | Port | Purpose |
|-----------|------|------|---------|
| **Daemon Manager** | `cmd/gorev/daemon.go` | - | Process lifecycle management |
| **Lock File** | `internal/daemon/lockfile.go` | - | Single instance enforcement |
| **MCP Proxy** | `cmd/gorev/mcp_proxy.go` | stdio | stdio to HTTP bridge per MCP client |
| **REST API** | `internal/api/server.go` | 5082 | REST API, Web UI and MCP bridge (40 routes) |
| **WebSocket** | `internal/websocket/` | 5082, path `/ws` | Real-time task update broadcasts |
| **MCP Bridge** | `internal/api/mcp_bridge.go` | 5082, `/api/v1/mcp/*` | Dispatches tool calls to MCP handlers |
| **MCP Handlers** | `internal/mcp/handlers.go` | - | 27 MCP tools (registry: `tool_registry.go`) |
| **Business Logic** | `internal/gorev/` | - | Task management core |
| **Health Monitor** | `internal/daemon/health.go` | - | Health checks for daemon detection and startup wait |

---

## Lock File Mechanism

The lock file ensures **single daemon instance** per user and provides **service discovery** for clients.

### Location

- **Linux/macOS:** `~/.gorev-daemon/.lock`
- **Windows:** `%USERPROFILE%\.gorev-daemon\.lock`

### Structure

```json
{
  "pid": 12345,
  "port": "5082",
  "start_time": "2026-12-23T10:30:00Z",
  "daemon_url": "http://localhost:5082",
  "version": "v0.19.0"
}
```

### Lock File Lifecycle

```go
// 1. Daemon startup: claim the lock file (cmd/gorev/daemon.go)
// CreateLockFile is exclusive: of two daemons which start at once, only one gets
// the file. The lock file of a daemon which runs is left as it is, and so is one
// held by a process which may be the daemon, hung: each refusal is the answer as
// it is
if err := daemon.CreateLockFile(os.Getpid(), port, version); err != nil {
    return err
}

// 2. Release the lock on exit, while the file is the daemon's own: one which
// names another process is the lock of a daemon which took over, and stays
defer func() {
    if err := daemon.ReleaseLockFile(os.Getpid()); err != nil {
        log.Printf("Warning: Failed to remove lock file: %v", err)
    }
}()

// 3. Create the API server and start its services
apiServer := newAPIServer(port, nil)
```

A look at a lock file, `LockFile.look()`, says what became of the daemon it names, from its process and from what
answers at its address. The claim, `gorev daemon --detach`, `gorev daemon-status` and the `gorev mcp-proxy` client
go by this one look:

| What the look finds | `gorev daemon-status` | A start |
|---|---|---|
| The daemon answers there and names the process of the lock, or no process as a daemon of an older version does | Running | `A daemon runs already`; nothing is started |
| The lock was written less than ten seconds ago: a daemon which is still starting | Running until it answers | The same |
| The process of the lock is gone | Not running: `stale lock file found`; the file is removed | Takes the file |
| Another daemon answers there | Not running, naming both processes; the file is removed | Takes the file |
| Nothing listens at the address, and the process of the lock runs | Not running, naming the process; the file is kept | Takes the file |
| Something may be taking connections at the address without answering: the daemon may be hung | Not running, naming the process; the file is kept | Refused with the reason: the daemon which would start could not claim the file |

`gorev daemon-status` never removes the lock file of a process which runs and answers nothing: nothing proves that
the process is not the daemon. A start takes that file only where nothing listens at its address, which is the
case of a daemon which crashed and whose PID was given since to another process. `gorev daemon --detach` names
the daemon which runs already in place of starting a second one, and reports the daemon it started by the lock
file, which names the daemon that answers. The client of the proxy waits for a daemon which is still starting
instead of starting another one. The lock file is made whole or not at all, so that a daemon which starts at the
same moment, or a `gorev daemon-status`, never reads a part of it.

`gorev daemon-stop` signals the process of the lock only when it is known to be the daemon: the daemon answers
`/api/health` with the PID of the lock, or as one of an older version, which names no process, or the lock was
written less than ten seconds ago. Otherwise nothing is signalled, and the command says why: the PID of a daemon
which crashed may have been given to another process since.

### Client Discovery

```go
// internal/daemon/lockfile.go - one look at a lock file says what became of the
// daemon it names, from its process and from what answers at its address. The
// look reaches that daemon itself: through no proxy of the environment and behind
// no redirect
func (l *LockFile) look() lockLook

// internal/daemon/health.go - GetDaemonInfo answers the lock of the daemon which runs,
// or the reason why none does. It removes a lock file whose process is gone or at
// whose address another daemon answers, and keeps the others
lock, err := daemon.GetDaemonInfo()
```

`gorev daemon-status`, `gorev daemon --detach` and `gorev mcp-proxy` discover the daemon this way. The VS Code
extension does not read the lock file: it checks that the TCP port at `gorev.apiHost`/`gorev.apiPort` accepts a
connection, then requires `GET /api/v1/health` to answer `status: "ok"`
(see [VS Code Integration](#vs-code-integration)).

---

## Process Lifecycle

### Startup Sequence

1. **Configuration**
   - Port: `--port`, default `GOREV_API_PORT`, else 5082 (`constants.DefaultAPIPort`)
   - Mode: `--mode`, default `GOREV_MODE`, else `local`
   - Database (centralized mode): `--db-path`, default `GOREV_DB_PATH`, else `/data/gorev.db`

2. **Lock Acquisition**
   - `daemon.CreateLockFile(pid, port, version)`: fails with `*daemon.RunningError` naming the URL of a
     daemon which runs already, or with `*daemon.HeldError` when a process which may be the daemon, hung,
     holds the lock file
   - Register cleanup with `defer daemon.ReleaseLockFile(pid)`, which leaves a lock file which names another
     process, and one which cannot be read: who wrote it is not known
   - Register signal handlers for SIGINT and SIGTERM

3. **Service Initialization**
   - Build the Fiber API server (`newAPIServer(port, nil)`): recover, logger, CORS, workspace middleware,
     REST routes, MCP bridge routes, WebSocket routes and the embedded Web UI
   - Start the WebSocket hub loop (`go wsHub.Run()`)
   - Start the server (`apiServer.Start()`), which listens on `daemon.APIAddress(port)` (`127.0.0.1` by
     default, `GOREV_API_HOST` names another address)

4. **Client Acceptance**
   - Serve REST API and WebSocket requests on the same port
   - Workspaces and their databases are opened on demand when a client registers a workspace
     (`POST /api/v1/workspaces/register`)
   - MCP stdio clients use `gorev mcp-proxy`, a separate process per client (see
     [Multi-Client MCP Proxy](#multi-client-mcp-proxy))

### Shutdown Sequence

```go
// cmd/gorev/daemon.go - after SIGINT/SIGTERM (or a server error)
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
if err := apiServer.Shutdown(ctx); err != nil {
    return fmt.Errorf("%s: %w", i18n.T("error.daemonShutdownFailed"), err)
}

// internal/api/server.go - ShutdownWithContext, then close every workspace: the
// handlers of its MCP tools and its database. The global handlers of the bridge are
// closed too when they were created
func (s *APIServer) Shutdown(ctx context.Context) error {
    err := s.app.ShutdownWithContext(ctx)
    err = errors.Join(err, s.workspaceManager.CloseAll())
    // ...
}
```

The deferred `daemon.ReleaseLockFile(pid)` then removes the lock file, unless it names another process by then,
or cannot be read: who wrote it is not known, and the daemon logs the error of the read.
There is no shutdown broadcast to WebSocket clients; their connections end with the server. `gorev daemon-stop`
ends the process only when `lock.ProcessToSignal()` knows it is the daemon: with SIGTERM, which the daemon
answers by releasing its lock file, then waits up to 30 seconds (`daemonStopWait`) before killing a process which
still runs. Windows sends no signal to a process: there the daemon is killed at once and keeps its lock file,
which the next look finds stale. `IsProcessRunning` sends signal 0 on Unix and asks a process whether it has
ended on Windows.

### Health Monitoring

```bash
# Liveness probe (is daemon running?)
$ curl http://localhost:5082/api/health
{
  "status": "healthy",
  "version": "v0.19.0",
  "pid": 12345,
  "uptime": 8130.5,
  "time": 1764930000
}

# Versioned health check used by the VS Code extension
$ curl http://localhost:5082/api/v1/health
{
  "status": "ok",
  "pid": 12345,
  "time": 1764930000
}
```

`uptime` is the number of seconds since the server process started, `time` is the Unix time, and `version` is
the build version (`dev` when none was set). There is no separate readiness endpoint: a server is healthy when
`/api/health` answers 200, and the VS Code extension needs `/api/v1/health` to answer `status: "ok"`.

---

## Multi-Client MCP Proxy

The MCP proxy lets **multiple MCP clients** (Claude Code, Windsurf, Cursor) connect simultaneously without
port conflicts.

### Architecture

```text
┌─────────────┐       ┌─────────────┐       ┌─────────────┐
│ Client 1    │       │ Client 2    │       │ Client 3    │
│ (Claude)    │       │ (Windsurf)  │       │ (Cursor)    │
└──────┬──────┘       └──────┬──────┘       └──────┬──────┘
       │ stdio              │ stdio              │ stdio
       ▼                    ▼                    ▼
┌─────────────┐       ┌─────────────┐       ┌─────────────┐
│ gorev       │       │ gorev       │       │ gorev       │
│ mcp-proxy   │       │ mcp-proxy   │       │ mcp-proxy   │
└──────┬──────┘       └──────┬──────┘       └──────┬──────┘
       │ POST /api/v1/mcp/<method>              │
       │ X-Workspace-Id / Path / Name           │
       └────────────────────┬────────────────────┘
                            ▼
                 ┌────────────────────┐
                 │ Gorev REST API     │
                 │ /api/v1/mcp/*      │
                 └─────────┬──────────┘
                           ▼
                 ┌────────────────────┐
                 │ MCP Bridge         │
                 │ dispatchMCPTool    │
                 └─────────┬──────────┘
                           ▼
                 ┌────────────────────┐
                 │ MCP Handlers       │
                 │ (27 MCP Tools)     │
                 └─────────┬──────────┘
                           ▼
                 ┌────────────────────┐
                 │ Workspace Database │
                 └────────────────────┘
```

### Connection Management

`gorev mcp-proxy` is a separate process per MCP client (`cmd/gorev/mcp_proxy.go` and `internal/mcp/proxy.go`):

1. `getOrStartDaemon()` (`cmd/gorev/process_manager.go`) uses a daemon found through `daemon.GetDaemonInfo()`
   when it answers within 10 seconds. Without one, it follows `GOREV_MCP_CONNECTION_MODE` (default
   `auto`, or `local`, `docker`, `remote`): `remote` needs a healthy daemon at `daemon.APIURL(port)`; `local`
   runs `<GOREV_SERVER_PATH or gorev> daemon --detach --port <port>` and waits 15 seconds; `docker` runs
   `docker-compose -f <GOREV_DOCKER_COMPOSE_FILE or ./docker-compose.yml> up -d` and waits 30 seconds; `auto`
   tries remote when `GOREV_API_HOST` names another machine, then Docker when `docker-compose.yml` is there,
   then local. Where the look at the lock file finds it held by a process which may be the daemon, hung, `local`
   and the last resort of `auto` answer with the reason of that look and run no binary.
2. `findWorkspaceRoot(cwd)` walks up from the working directory to the nearest `.gorev` directory, or falls
   back to the home directory.
3. `POST /api/v1/workspaces/register` with `{"path": ..., "name": ...}` gives the workspace context
   (`workspace_id`, `workspace.name`, `workspace.path`).
4. `mcp.NewProxy(daemonURL, workspaceCtx, debug).Serve()` reads JSON-RPC lines from stdin and forwards each
   request to the daemon. The proxy registers itself with `POST /api/v1/daemon/clients/register`
   (`client_type: "mcp-proxy"`, TTL 300 seconds) and sends a heartbeat every 60 seconds to
   `POST /api/v1/daemon/heartbeat`. Its HTTP client has a 30-second timeout.

### Request Routing

```go
// internal/mcp/proxy.go - a request with an id is forwarded; a notification
// (no id) is skipped
func (p *Proxy) forwardToDaemon(req JSONRPCRequest) (string, error) {
    endpoint := p.mapMethodToEndpoint(req.Method) // "/api/v1/mcp/" + method
    httpReq, err := http.NewRequest("POST", p.daemonURL+endpoint, bytes.NewReader(body))
    httpReq.Header.Set("X-Workspace-Id", p.workspaceCtx.ID)
    httpReq.Header.Set("X-Workspace-Path", p.workspaceCtx.Path)
    httpReq.Header.Set("X-Workspace-Name", p.workspaceCtx.Name)
    resp, err := p.client.Do(httpReq)
    return p.convertHTTPToJSONRPC(resp, req.ID)
}
```

On the daemon side, `handleMCPToolCall` (`internal/api/mcp_bridge.go`) takes the method from the path after
`/api/v1/mcp/` and the workspace from the `X-Workspace-Id` header. `dispatchMCPTool` routes it to an MCP tool
or to an MCP protocol method (`initialize`, `tools/list`, `notifications/initialized`, `resources/list`,
`resources/templates/list`, `tools/call`). A workspace which is not registered falls back to the handlers of
the server itself. The bridge emits WebSocket change events for the tool calls that change data.

---

## REST API Server

The REST API (Fiber framework) serves **40 routes** for the VS Code extension, the Web UI and MCP clients.

### Endpoint Categories

| Category | Count | Examples |
|----------|-------|----------|
| Health | 2 | GET `/api/health`, GET `/api/v1/health` |
| Tasks | 13 | GET/POST `/api/v1/tasks`, GET/PUT/DELETE `/api/v1/tasks/:id`, POST `/api/v1/tasks/from-template`, subtask, hierarchy and dependency routes |
| Projects | 7 | GET/POST `/api/v1/projects`, GET `/api/v1/projects/:id/tasks`, PUT `/api/v1/projects/:id/activate`, GET/DELETE `/api/v1/active-project` |
| Templates | 2 | GET `/api/v1/templates`, POST `/api/v1/template/init` |
| Summary and language | 3 | GET `/api/v1/summary`, GET/POST `/api/v1/language` |
| Workspaces | 4 | POST `/api/v1/workspaces/register`, GET `/api/v1/workspaces`, GET/DELETE `/api/v1/workspaces/:id` |
| Daemon clients | 4 | GET `/api/v1/daemon/clients/count`, POST `/api/v1/daemon/clients/register`, POST `/api/v1/daemon/clients/unregister`, POST `/api/v1/daemon/heartbeat` |
| Export and import | 2 | POST `/api/v1/export`, POST `/api/v1/import` |
| MCP bridge | 1 | POST `/api/v1/mcp/*` |
| WebSocket | 2 | GET `/ws`, GET `/api/v1/ws/stats` |

### Example Endpoints

```go
// internal/api/server.go - setupRoutes (excerpt); api is the /api/v1 group
s.app.Get("/api/health", ...) // status, version, pid, uptime, time
api := s.app.Group("/api/v1")

// Tasks (POST /tasks answers 501: direct creation is deprecated)
api.Get("/tasks", s.getTasks)
api.Post("/tasks", s.createTask)
api.Get("/tasks/:id", s.getTask)
api.Put("/tasks/:id", s.updateTask)
api.Delete("/tasks/:id", s.deleteTask)
api.Post("/tasks/from-template", s.createTaskFromTemplate)
api.Get("/tasks/:id/subtasks", s.getSubtasks)
api.Post("/tasks/:id/subtasks", s.createSubtask)
api.Put("/tasks/:id/parent", s.changeParent)
api.Get("/tasks/:id/hierarchy", s.getHierarchy)
api.Get("/tasks/:id/dependencies", s.getDependencies)
api.Post("/tasks/:id/dependencies", s.addDependency)
api.Delete("/tasks/:id/dependencies/:dep_id", s.removeDependency)

// Projects
api.Get("/projects", s.getProjects)
api.Post("/projects", s.createProject)
api.Get("/projects/:id", s.getProject)
api.Get("/projects/:id/tasks", s.getProjectTasks)
api.Put("/projects/:id/activate", s.activateProject)
api.Get("/active-project", s.getActiveProject)
api.Delete("/active-project", s.removeActiveProject)

// Templates, summary, language, workspaces and daemon clients
api.Get("/templates", s.getTemplates)
api.Post("/template/init", s.initializeTemplates)
api.Get("/summary", s.getSummary)
api.Get("/language", s.getLanguage)
api.Post("/language", s.setLanguage)
api.Post("/workspaces/register", s.registerWorkspaceHandler)
api.Get("/workspaces", s.listWorkspacesHandler)
api.Get("/workspaces/:id", s.getWorkspaceHandler)
api.Delete("/workspaces/:id", s.unregisterWorkspaceHandler)
api.Get("/daemon/clients/count", s.getActiveClientCountHandler)
api.Post("/daemon/clients/register", s.registerClientHandler)
api.Post("/daemon/clients/unregister", s.unregisterClientHandler)
api.Post("/daemon/heartbeat", s.heartbeatHandler)

// Export, import and MCP bridge
api.Post("/export", s.exportData)
api.Post("/import", s.importData)
api.Post("/mcp/*", s.handleMCPToolCall)

// internal/api/mcp_bridge.go - registerWebSocketRoutes
s.app.Get("/ws", ws.WebSocketUpgradeMiddleware(), ws.HandleWebSocket(s.wsHub))
s.app.Get("/api/v1/ws/stats", ...) // total_clients, timestamp
```

### Embedded Web UI

The React + TypeScript UI of `gorev-web` is embedded in the binary (`//go:embed web/dist` in
`cmd/gorev/web_embed.go`) and served at the root, `http://localhost:5082`.

```go
// internal/api/static.go - called by newAPIServer in cmd/gorev/main.go after the API routes
func ServeStaticFiles(app *fiber.App, webDistFS embed.FS) error {
    distFS, err := fs.Sub(webDistFS, "web/dist")
    if err != nil {
        return err
    }
    app.Use("/", filesystem.New(filesystem.Config{
        Root:   http.FS(distFS),
        Browse: false,
        Index:  "index.html",
    }))
    return nil
}
```

**UI Features:**

- Task list with nested subtasks and dependency indicators
- Task creation through templates and task editing
- Project selection and project statistics
- Search and filter toolbar, language switcher (Turkish/English)
- REST API requests through TanStack Query (`@tanstack/react-query`); no WebSocket client
- Responsive layout with Tailwind CSS

---

## WebSocket Real-Time Updates

WebSocket broadcasts keep subscribed clients **synchronized in real-time** when tasks, projects or templates
change. The endpoint is `GET /ws` on the same port as the REST API. A client sends `workspace_id` as a query
parameter or in the `X-Workspace-Id` header; a connection without a workspace is closed. The server sends a
`workspace_sync` event with `action: "connected"` as welcome message. A client ping
`{"type": "ping", "timestamp": ...}` is answered with `{"type": "pong", "timestamp": ...}`.

### Hub Architecture

```go
// internal/websocket/server.go
type Hub struct {
    clients    map[string]map[*Client]bool // workspace ID -> clients
    broadcast  chan *ChangeEvent
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
}

func NewHub() *Hub {
    return &Hub{
        clients:    make(map[string]map[*Client]bool),
        broadcast:  make(chan *ChangeEvent, 256),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }
}
```

`go wsHub.Run()` in `internal/api/server.go` handles register, unregister and broadcast. A broadcast goes only
to the clients of the event's workspace, each through a `Send` channel of 256 events; a client whose buffer is
full is disconnected and removed. Every registered workspace gets a `HubEventEmitter` (`emitter.go`); database
changes and the MCP bridge emit through it.

### Event Types

```go
// internal/websocket/server.go
const (
    EventTaskCreated     EventType = "task_created"
    EventTaskUpdated     EventType = "task_updated"
    EventTaskDeleted     EventType = "task_deleted"
    EventProjectCreated  EventType = "project_created"
    EventProjectUpdated  EventType = "project_updated"
    EventProjectDeleted  EventType = "project_deleted"
    EventTemplateChanged EventType = "template_changed"
    EventWorkspaceSync   EventType = "workspace_sync"
)

type ChangeEvent struct {
    Type        EventType              `json:"type"`
    WorkspaceID string                 `json:"workspace_id"`
    EntityID    string                 `json:"entity_id,omitempty"`
    EntityType  string                 `json:"entity_type,omitempty"`
    Action      string                 `json:"action,omitempty"`
    Data        map[string]interface{} `json:"data,omitempty"`
    Timestamp   int64                  `json:"timestamp"`
}
```

`HubEventEmitter` has a method per event (`EmitTaskCreated`, `EmitTaskUpdated`, `EmitTaskDeleted`,
`EmitProjectCreated`, `EmitProjectUpdated`, `EmitProjectDeleted`, `EmitTemplateChanged`, `EmitWorkspaceSync`);
`Timestamp` is Unix time in seconds. `NoOpEventEmitter` is the fallback when no hub is set.

### Client-Side Integration

```typescript
// gorev-vscode/src/managers/websocketClient.ts
// ws://<daemon host>:<port>/ws?workspace_id=<workspace id>
// reconnect 5 seconds after close, ping every 30 seconds
// task_created, task_updated, task_deleted -> refresh tasks
// project_created, project_updated, project_deleted -> refresh projects
// template_changed -> refresh templates; workspace_sync -> refresh all
```

The VS Code extension subscribes with the workspace ID it registered; events trigger a refresh through
`RefreshManager`. The extension also watches `.gorev/gorev.db` with `DatabaseFileWatcher` (500 ms debounce).
The Web UI has no WebSocket client; it reads the REST API through TanStack Query.

---

## VS Code Integration

The VS Code extension (gorev-vscode) manages the server it connects to through `UnifiedServerManager`
(`gorev-vscode/src/managers/unifiedServerManager.ts`). It does not read the lock file: it checks the configured
port and `/api/v1/health`.

### Auto-Start Flow

```typescript
// gorev-vscode/src/extension.ts and managers/unifiedServerManager.ts (simplified)
const serverManager = new UnifiedServerManager(apiHost, apiPort); // from gorev.serverUrl or apiHost/apiPort
await serverManager.initialize();
// 1. isServerRunning(): TCP connect to apiHost:apiPort (1 s timeout), then GET
//    /api/v1/health; apiClient.connect() requires status "ok"
// 2. if not running: startServer() by gorev.connectionMode (auto, local, docker, remote)
// 3. waitForServerReady(): poll every 1 s, up to 60 s
// 4. apiClient.connect() and registerWorkspace(): POST /api/v1/workspaces/register
// 5. health check every 30 s (apiClient.connect() when disconnected)
const workspaceContext = serverManager.getWorkspaceContext();
new WebSocketClient(`http://${apiHost}:${apiPort}`, workspaceContext.workspaceId, outputChannel).connect();
```

`apiHost` and `apiPort` come from `gorev.serverUrl` when it is set, otherwise from `gorev.apiHost` (default
`localhost`) and `gorev.apiPort` (default 5082). `registerWorkspace` sends `path`, `name` and the saved
`gorev.workspaceId` (when there is one); it stores the returned workspace ID in the workspace settings
(`.vscode/settings.json`) and sets the `X-Workspace-Id`, `X-Workspace-Path` and `X-Workspace-Name` headers on
the API client.

### Connection Modes

| Mode | Behavior |
|------|----------|
| `auto` (default) | Starts `npx @mehmetsenol/gorev-mcp-server serve --debug` (`npx.cmd` on Windows) |
| `local` | Starts `gorev.serverPath` (when the file exists) or `gorev` from PATH with `serve --debug` |
| `docker` | Runs `docker-compose -f <gorev.serverPath or ./docker-compose.yml> up -d` in a shell |
| `remote` | Starts nothing; expects a server already running and warns that it must be started manually |

The spawned process gets `GOREV_DB_PATH` set to `<workspace folder>/.gorev/gorev.db` (or
`~/.gorev/gorev.db` without a workspace folder), and the extension creates the `.gorev` directory first. The
extension starts `serve`, not `daemon --detach`: when a daemon already answers on the configured port it is used
as it is, without a child process.

### Server Lifecycle Management

```typescript
// managers/unifiedServerManager.ts - dispose() on deactivate
// 1. clear the 30 s health check, disconnect the API client
// 2. if this extension spawned the process, ask GET /api/v1/daemon/clients/count
// 3. count > 1: leave the process running (other clients are registered)
//    otherwise: SIGTERM, then SIGKILL after 5 seconds
```

The count comes from `ClientTracker` (`internal/daemon/client_tracker.go`), which holds the clients registered
through `POST /api/v1/daemon/clients/register` (the MCP proxy registers with a 300-second TTL and a heartbeat
every 60 seconds). The extension does not register itself, and a server it did not spawn is never stopped.

### Extension Settings

```json
{
    "gorev.apiHost": "localhost",
    "gorev.apiPort": 5082,
    "gorev.connectionMode": "auto",
    "gorev.serverPath": "",
    "gorev.dockerComposeFile": "./docker-compose.yml",
    "gorev.serverUrl": "",
    "gorev.workspaceId": ""
}
```

`gorev.connectionMode` is one of `auto`, `local`, `docker` and `remote`. `gorev.workspaceId` is written by the
extension to the workspace settings after the first registration. `gorev.dockerComposeFile` is contributed with
default `./docker-compose.yml`; the current manager reads `gorev.serverPath` first for the compose file. There
are no `gorev.daemon.*` or `gorev.websocket.*` settings: the reconnect delay (5 s) and ping interval (30 s) are
fixed in `websocketClient.ts`.

---

## Security & Isolation

### Workspace Isolation

In the default `local` mode each workspace (folder) gets its **own database** under it; its workspace ID is
the first 8 bytes (16 hex characters) of the SHA256 hash of its absolute path:

```go
// internal/api/workspace_manager.go
func generateWorkspaceID(path string) string {
    hash := sha256.Sum256([]byte(path))
    return fmt.Sprintf("%x", hash[:8]) // first 8 bytes: 16 hex characters
}

// RegisterWorkspace (local mode): path is made absolute with filepath.Abs first
dbPath := filepath.Join(absPath, ".gorev", "gorev.db")
```

In `centralized` mode (`--mode centralized` or `GOREV_MODE=centralized`) all workspaces share the database at
`--db-path` / `GOREV_DB_PATH` (default `/data/gorev.db`), and rows are filtered by the `workspace_id` column.
A workspace there is registered by `workspace_id` or `name` without a local path.

**Benefits:**

- No cross-workspace data leakage (one database per workspace, or `workspace_id` filtering)
- Multiple projects can run simultaneously
- Workspace portability (the database moves with the folder in local mode)

### Network Security

- **Loopback by default:** the daemon binds to `127.0.0.1` on its port, not to `0.0.0.0`; `GOREV_API_HOST`
  names another address to listen on (`0.0.0.0`: every interface)
- **No Authentication:** the API has no login; it assumes a single-user environment (not exposed to network)
- **CORS:** enabled for `http://localhost:5000` to `http://localhost:5003` only, with methods
  `GET,POST,PUT,DELETE,OPTIONS`, the headers `Origin,Content-Type,Accept,X-Workspace-Id,X-Workspace-Path`
  and `X-Workspace-Name`, and credentials disabled

**Production Deployment Warning:**
> ⚠️ Do NOT expose port 5082 to the internet. This daemon is designed for local development only.

### File Permissions

```go
// internal/daemon/lockfile.go - the lock file is written whole, mode 0644
err := atomicfile.CreateExclusive(lockPath, data, 0644)

// internal/daemon/lockfile.go - ~/.gorev-daemon directory, mode 0755
os.MkdirAll(filepath.Dir(GetLockFilePath()), 0755)

// internal/api/workspace_manager.go - .gorev directory, mode 0755
os.MkdirAll(gorevDir, 0755)
```

The lock file is created through `atomicfile.CreateExclusive` (a staged temporary file and a hard link, or a
direct create where hard links are not available), with mode `0644`. The database file is created by SQLite
with the process umask; the code sets no mode on it.

---

## Performance Considerations

### Connection Pooling

```go
// internal/gorev/veri_yonetici.go (excerpt); each Exec error is returned wrapped
const maxOpenConns = 5

db.Exec("PRAGMA journal_mode=WAL")
db.Exec("PRAGMA busy_timeout=10000")
db.SetMaxOpenConns(maxOpenConns) // 5
db.SetMaxIdleConns(2)
db.SetConnMaxLifetime(time.Hour)
```

SQLite runs in WAL mode with a 10-second busy timeout and a pool of at most 5 open connections (2 idle, one
hour lifetime). A busy operation is retried by `retryOnBusy` with exponential backoff.

### Workspace Contexts

`WorkspaceManager` keeps one `WorkspaceContext` per registered workspace: its `VeriYonetici` (the pool above),
its `IsYonetici`, one `mcp.Handlers` (which holds the file watcher and AI context), its event emitter, the
cached task count and the last access time. `CloseAll()` closes the handlers and then the database of every
workspace at shutdown.

---

## Troubleshooting

### Common Issues

#### 1. The lock file names a process which is gone

**Cause:** The daemon crashed, so its lock file stayed

**Solution:**

```bash
# The status says so
gorev daemon-status

# Nothing has to be removed: the next start replaces the lock file
gorev daemon --detach
```

`gorev daemon-status` prints `❌ Daemon Status: NOT RUNNING`, then an indented line
`Reason: stale lock file found (PID 123 not running)`, and it removes the stale lock file itself.

#### 2. Port 5082 already in use

**Cause:** Another process using the port

**Solution:**

```bash
# Find process using port 5082
lsof -i :5082

# Or give the daemon another port
gorev daemon --detach --port 8080
```

#### 3. VS Code extension can't connect

**Cause:** Daemon not started or health check failing

**Solution:**

```bash
# Check daemon status
curl http://localhost:5082/api/health

# Check lock file: the process, the port and the address of the daemon
cat ~/.gorev-daemon/.lock

# Stop the daemon and start it again: the binary has no restart command
gorev daemon-stop
gorev daemon --detach
```

#### 4. WebSocket disconnects frequently

**Cause:** Network instability or timeout issues

**Solution:**

The client of the extension connects again by itself five seconds after the connection closes, and sends a ping
every thirty seconds; the extension has no setting for either. Check that the daemon is reachable (item 3).

#### 5. High memory usage

**Cause:** Too many idle connections or large result sets

**Solution:**

```bash
# Stop the daemon and start it again: the binary has no restart command
gorev daemon-stop
gorev daemon --detach
```

#### 6. A second daemon is asked for

**Cause:** `gorev daemon --detach` or `gorev daemon` while a daemon runs under the same home directory

**Solution:**

Nothing is started: one daemon runs under a home directory. `gorev daemon --detach` names the daemon that runs and
answers with its exit status that there is one:

```text
$ gorev --lang en daemon --detach
A daemon runs already
   PID: 12345
   URL: http://localhost:5082
   Port: 5082
   Version: v0.19.0
   Started: 2026-12-23T10:30:00+01:00
   Uptime: 2m0s
   Lock file: /home/user/.gorev-daemon/.lock
Use 'curl http://localhost:5082/api/health' to check status
```

`gorev daemon` in the foreground prints `Error: a daemon runs already (URL: http://localhost:5082)` and exits with
status 1. To start the daemon with other arguments, stop the one that runs first: `gorev daemon-stop`, then
`gorev daemon --detach`.

#### 7. The lock file names a process which answers nothing

**Cause:** The process of the lock file runs and nothing answers at its address. The daemon may be hung, or it
crashed and its PID was given to another process since, after an unclean shutdown for one

**Solution:**

```text
$ gorev --lang en daemon-status
❌ Daemon Status: NOT RUNNING
   Reason: nothing answers at http://localhost:5082, and the process 12345 the lock file names runs: the daemon
   may be hung, and its lock file is kept. Look at it with `ps -p 12345` and end it yourself if it is the daemon
```

The lock file is kept: nothing proves that the process is not the daemon. Where nothing listens at the address,
the reason ends with `nothing listens at its address. The lock file is kept, and the next start replaces it`: the
next `gorev daemon --detach` or `gorev mcp-proxy` takes the file. Where something takes connections there without
answering, a start is refused with the reason: look at the process, end it yourself if it is the daemon, then
start again.

### Debug Logging

```bash
# A daemon started with --detach writes nothing: it has no log file and no debug flag.
# Stop it and run it in the foreground, where it prints to the terminal
gorev daemon-stop
gorev daemon

# The server and the proxy have a debug flag
gorev serve --debug
gorev mcp-proxy --debug
```

No variable selects what is logged.

### Health Check Diagnostics

```bash
# Full health report
curl http://localhost:5082/api/health | jq

# Versioned health status (status "ok")
curl http://localhost:5082/api/v1/health | jq

# WebSocket client count
curl http://localhost:5082/api/v1/ws/stats | jq
```

`/api/v1/ws/stats` answers `{"total_clients": <count>, "timestamp": <unix time>}`.

---

## References

- [Main README - Daemon Architecture Section](../../README.md#-daemon-architecture)
- [v0.16.3 in the changelog](../../CHANGELOG.md#0163---2025-10-07)
- [MCP Tools Reference](../api/MCP_TOOLS_REFERENCE.md)
- [VS Code Extension README](../../gorev-vscode/README.md)

---

**Document Version:** 1.2 | **Last Updated:** December 27, 2026 | **Maintained By:** Mehmet Şenol
