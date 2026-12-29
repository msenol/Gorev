# Sequence Diagrams - Gorev Daemon

**Version:** v0.19.0 | **Last Updated:** December 28, 2026

Detailed sequence diagrams showing the flow of operations in Gorev daemon architecture.

---

## 1. Daemon Startup Sequence

```mermaid
sequenceDiagram
    participant User
    participant CLI as gorev CLI
    participant Daemon as gorev daemon
    participant Lock as Lock File
    participant API as REST API

    User->>CLI: gorev daemon --detach
    CLI->>Lock: GetDaemonInfo()
    alt Lock names a running daemon
        Lock-->>CLI: PID, port, daemon URL, version, start time
        CLI-->>User: Daemon already running
    else Lock is held by a process which may be the daemon, hung
        CLI-->>User: Error: nothing answers at the address; the process is named
    else No daemon is known to run
        CLI->>Daemon: fork gorev daemon --port <port> --lang <lang>
        Daemon->>Lock: CreateLockFile(pid, port, version)
        alt Lock claimed
            Note over Lock: PID, port, start_time,<br/>daemon_url, version
            Daemon->>API: Start() in a goroutine
            Note over API: Fiber listens on GOREV_API_HOST<br/>(127.0.0.1 by default) and the port
            Note over API: No database is opened at startup;<br/>each workspace opens its own on registration
        else Lock names a running daemon
            Lock-->>Daemon: RunningError
            Daemon-->>Daemon: Exit
        end
        CLI->>API: GET /api/health every 500 ms, up to 10 s
        alt Health answers
            API-->>CLI: 200 {status: "healthy", pid, version, uptime, time}
            CLI->>Lock: GetDaemonInfo()
            alt Lock PID is not the daemon forked
                CLI-->>User: Daemon already running (PID, URL, port)
            else Lock PID is the daemon forked
                CLI-->>User: Started in background (PID, URL, mode, lock file)
            end
        else No health answer in 10 s
            CLI-->>User: Error: daemon failed to start
        end
    end
```

The lock file lives at `~/.gorev-daemon/.lock`; `CreateLockFile` claims it exclusively, and a lock which names a
running daemon is left as it is, and so is one held by a process which may be the daemon, hung. The daemon removes
its lock file when it shuts down, unless it names another process by then. The default port is 5082
(`GOREV_API_PORT` or `--port`); `GOREV_API_HOST` names the bind address and defaults to the loopback interface.
The fork passes the language of the caller (`--lang`) to the daemon.

---

## 2. VS Code Extension Auto-Start

```mermaid
sequenceDiagram
    participant VSCode as VS Code Extension
    participant Api as ApiClient
    participant Server as Gorev server
    participant WS as WebSocket /ws

    VSCode->>VSCode: activate()
    VSCode->>Server: TCP connect to apiHost:apiPort (1 s timeout)
    alt Port answers and GET /api/v1/health returns status "ok"
        VSCode->>Server: GET /api/v1/health
        Server-->>VSCode: {status: "ok", pid, time}
    else No server answers
        VSCode->>Server: Start by gorev.connectionMode
        Note over VSCode,Server: local: gorev serve --debug (or gorev.serverPath)
        Note over VSCode,Server: auto: npx @mehmetsenol/gorev-mcp-server serve --debug
        Note over VSCode,Server: docker: docker-compose -f <file> up -d; remote: not started
        loop Every 1 s, up to 60 s
            VSCode->>Server: TCP connect + GET /api/v1/health
        end
        Server-->>VSCode: {status: "ok"}
    end
    VSCode->>Api: connect()
    Api->>Server: GET /api/v1/health
    Server-->>Api: {status: "ok"}
    VSCode->>Server: POST /api/v1/workspaces/register
    Note over VSCode,Server: {path, name, workspace_id (saved value)}
    Server-->>VSCode: {success, workspace_id, workspace}
    VSCode->>VSCode: Save workspace_id in gorev.workspaceId; inject X-Workspace-* headers
    VSCode->>Server: GET /api/v1/tasks?durum=...
    Server-->>VSCode: {success, data, total}
    VSCode->>WS: Connect /ws?workspace_id=<workspace_id>
    WS-->>VSCode: workspace_sync event (action: "connected")
    Note over VSCode,Server: Health check every 30 s; WebSocket ping every 30 s
```

The extension does not read the lock file and does not call the daemon client-tracking endpoints on startup. It
probes the TCP port and `GET /api/v1/health`, which answers `{"status":"ok"}`; the daemon's own health check is
`GET /api/health` and answers `{"status":"healthy", ...}`. In `local` and `auto` modes the extension starts
`gorev serve --debug` (or the npm package with the same arguments), which serves the REST API and MCP stdio from
one process and writes no lock file. In `remote` mode it starts nothing and expects a server that is already
running. On shutdown the extension stops only a server process it started, and only when
`GET /api/v1/daemon/clients/count` reports at most one active client; a failed count also stops it.

---

## 3. MCP Client Connection (Claude)

```mermaid
sequenceDiagram
    participant Claude as Claude Desktop
    participant Proxy as gorev mcp-proxy
    participant Lock as Lock File
    participant API as REST API
    participant Handler as MCP Bridge / Handlers
    participant DB as Workspace SQLite

    Claude->>Proxy: stdio connect (JSON-RPC)
    Proxy->>Lock: GetDaemonInfo()
    alt No daemon answers
        Proxy->>Proxy: getOrStartDaemon() by GOREV_MCP_CONNECTION_MODE
        Note over Proxy,Lock: auto: remote, docker or local
        Note over Proxy,Lock: local: gorev daemon --detach --port <port>
        Note over Proxy,Lock: docker: docker-compose up -d
        Proxy->>Lock: Wait for GET /api/health
    end
    Proxy->>Proxy: findWorkspaceRoot(cwd) (walks up to .gorev/, else home)
    Proxy->>API: POST /api/v1/workspaces/register {path, name}
    API-->>Proxy: {success, workspace_id, workspace}
    Proxy->>API: POST /api/v1/daemon/clients/register
    Note over Proxy,API: {client_id: "client-<pid>-<unixnano>",
    Note over Proxy,API: client_type: "mcp-proxy", workspace_id, ttl_seconds: 300}
    Note over Proxy: Heartbeat every 60 s:<br/>POST /api/v1/daemon/heartbeat
    Claude->>Proxy: JSON-RPC tools/list
    Proxy->>API: POST /api/v1/mcp/tools/list
    API->>Handler: mcp.ListTools()
    Handler-->>API: 27 tools
    API-->>Proxy: {"tools": [...]}
    Proxy-->>Claude: JSON-RPC result
    Claude->>Proxy: JSON-RPC tools/call {name: "gorev_listele"}
    Proxy->>API: POST /api/v1/mcp/tools/call (X-Workspace-Id)
    API->>Handler: dispatchMCPTool("gorev_listele", arguments)
    Handler->>DB: List tasks
    DB-->>Handler: Task rows
    Handler-->>API: CallToolResult (markdown text)
    API-->>Proxy: {content: [...]}
    Proxy-->>Claude: JSON-RPC result
    Note over Claude,DB: Every forward carries X-Workspace-Id,<br/>X-Workspace-Path and X-Workspace-Name
```

Notifications (a JSON-RPC request with a null `id`) are skipped. The workspace is registered before the proxy reads
from stdin, and the proxy is registered as an active client with a 300-second TTL, extended by a heartbeat every 60
seconds. MCP tool calls go to `POST /api/v1/mcp/<method>`; the bridge dispatches the tool and the MCP server
registers 27 tools. `gorev_listele` answers with a rendered task tree; the bridge wraps the tool result in a
JSON-RPC response.

---

## 4. Task Creation Flow

Task creation goes through a template; `POST /api/v1/tasks` answers 501 Not Implemented (direct creation is
deprecated).

```mermaid
sequenceDiagram
    participant Client
    participant API as REST API
    participant Logic as IsYonetici
    participant Data as VeriYonetici
    participant DB as SQLite
    participant Hub as WebSocket Hub
    participant WS as Workspace WS Clients

    Client->>API: POST /api/v1/tasks/from-template
    Note over Client,API: {template_id, degerler or values,<br/>project_id or proje_id}
    API->>Data: TemplateIDVeyaAliasIleGetir(template_id)
    alt Template not found
        Data-->>API: error
        API-->>Client: 404 Not Found
    else Template found
        alt Request names project_id or proje_id
            API->>Data: ProjeGetir(project_id)
            Data-->>API: project or error
        else No project given
            API->>Data: AktifProjeGetir()
            Data-->>API: active project ID or ""
        end
        Note over API: A missing project or no active project answers 400
        API->>Logic: TemplatedenGorevOlustur(template_id, values)
        Logic->>Data: TemplatedenGorevOlustur(template_id, values)
        Data->>Data: Validate fields (required, select options, date format)
        Data->>DB: INSERT INTO gorevler (retryOnBusy)
        DB-->>Data: Row inserted
        Data->>Hub: EmitTaskCreated(workspace_id, task_id)
        Hub->>WS: {type: "task_created", workspace_id, entity_id, action: "created"}
        opt Template has tags
            Data->>DB: Find or create tags, set the task tags
        end
        Data-->>Logic: *Gorev
        Logic-->>API: *Gorev
        API-->>Client: 201 {success, data: task, message}
    end
```

The rules of the template fields live in the data layer, so a missing or blank required field, a value outside the
options of a `select` field or a date in another form than `YYYY-MM-DD` answers 400 and leaves no task behind. The
task goes to the project the request names, else to the active project. Tag changes after the insert are separate
writes.

---

## 5. Bulk Update Flow

```mermaid
sequenceDiagram
    participant Client
    participant Handler as gorev_bulk
    participant Context as AIContextYonetici
    participant Data as VeriYonetici
    participant DB as SQLite
    participant Hub as WebSocket Hub
    participant WS as Workspace WS Clients

    Client->>Handler: gorev_bulk
    Note over Client,Handler: {operation: "update", ids: [a, b, c],<br/>data: {priority: "yuksek"}}
    Handler->>Handler: Transform to updates [{id: a, priority: "yuksek"}, ...]
    Handler->>Context: BatchUpdate(updates)
    loop For each update
        Context->>Data: GorevGetir(id) (full or short ID)
        alt Task not found
            Data-->>Context: not-found error
            Context->>Context: Record the failure and continue
        else Task found
            Context->>Context: Validate fields (status, priority, title, due_date)
            alt A field is invalid
                Context->>Context: Record the failure and continue
            else Fields are valid
                opt At least one recognized field is present
                    Context->>Data: GorevGuncelle(id, fields)
                    Data->>DB: BEGIN; UPDATE gorevler; COMMIT (retryOnBusy)
                    DB-->>Data: Committed
                    Data->>Hub: EmitTaskUpdated(workspace_id, id)
                    Hub->>WS: {type: "task_updated", entity_id: id, ...}
                    Data-->>Context: nil or error
                end
                Context->>Context: Append to successful or failed
            end
        end
    end
    Context-->>Handler: BatchUpdateResult
    Handler-->>Client: Markdown: processed, successful, failed
```

`data` takes `status`, `priority`, `title`, `description` and `due_date`; other names are ignored. A status is
checked against the rules of a change of status (a task that waits for an incomplete task does not start, and a
task with an incomplete subtask does not complete). For each task that names at least one recognized field, the
update runs in a transaction of its own with the `retryOnBusy` retry, so a failed task does not roll back the
others. The answer is a markdown summary of processed, successful and failed tasks, not a JSON object.

---

## 6. Advanced Search Flow (with FTS5)

```mermaid
sequenceDiagram
    participant Client
    participant Handler as gorev_search
    participant Parser as parseQueryFilters
    participant Engine as SearchEngine
    participant NLP as NLPProcessor
    participant FTS as FTS5 (gorevler_fts)
    participant DB as Workspace SQLite
    participant History as search_history

    Client->>Handler: gorev_search
    Note over Client,Handler: {mode: "advanced", query: "login", filters: {...}}
    opt query is given and no filters were sent
        Handler->>Parser: parseQueryFilters(query)
        Parser-->>Handler: key:value pairs found in the query
        Note over Handler: The pairs become filters and query is cleared
    end
    Handler->>Engine: Search(options)
    opt Query text remains
        Engine->>NLP: ProcessQuery(query)
        NLP-->>Engine: filters and the text left of them
        Note over Engine: Missing filter keys take the intent's filters;<br/>options.Query becomes intent.Text
        opt intent.Text is not empty
            Engine->>FTS: MATCH with OR of prefix terms, ORDER BY rank LIMIT max_results
            FTS-->>Engine: Hits with rank
            opt Fewer than max_results/2 hits and use_fuzzy_search
                Engine->>DB: List up to 1000 tasks
                Engine->>Engine: Levenshtein similarity >= fuzzy_threshold
            end
        end
    end
    opt Filters are present
        Engine->>DB: When there are no hits yet, list up to 1000 tasks
        Engine->>Engine: matchesFilters in memory (durum, oncelik, proje_id, son_tarih, etiket)
    end
    Engine->>Engine: Remove duplicate IDs, sort, limit to max_results
    Engine-->>Handler: SearchResponse
    Handler->>History: aramaKaydet(query, filters, total, time)
    Handler-->>Client: Header, query, count, ms, fuzzy, top 5 results
```

Defaults are `max_results` 50, `use_fuzzy_search` true, `fuzzy_threshold` 0.6, `sort_by` `relevance` and
`sort_direction` `desc`. The filters are applied in memory by `matchesFilters`; a step that needs database rows
calls the data layer, not a `WHERE` clause on status or priority. The search is recorded in the workspace's history
with its query, filters, result count and time.

---

## 7. WebSocket Real-Time Updates

```mermaid
sequenceDiagram
    participant VSCode1 as VS Code Client 1
    participant VSCode2 as VS Code Client 2
    participant Hub as WebSocket Hub
    participant API as REST API
    participant Data as VeriYonetici
    participant DB as SQLite

    VSCode1->>Hub: CONNECT /ws?workspace_id=<id>
    Hub->>Hub: Register client under workspace_id
    Hub-->>VSCode1: {type: "workspace_sync", action: "connected", data: {client_id}}
    VSCode2->>Hub: CONNECT /ws?workspace_id=<id>
    Hub->>Hub: Register client under workspace_id
    Hub-->>VSCode2: {type: "workspace_sync", action: "connected", data: {client_id}}

    Note over VSCode1,DB: Client 1 updates a task
    VSCode1->>API: PUT /api/v1/tasks/<id>
    API->>Data: GorevGuncelle(id, params)
    Data->>DB: BEGIN; UPDATE gorevler; COMMIT
    DB-->>Data: Committed
    Data->>Hub: EmitTaskUpdated(workspace_id, id, params)
    Hub-->>VSCode1: task_updated event
    Hub-->>VSCode2: task_updated event
    Note over Hub,VSCode2: {type: "task_updated", workspace_id, entity_id,
    Note over Hub,VSCode2: entity_type: "task", action: "updated", data, timestamp}
    VSCode2->>VSCode2: Refresh the task tree
```

A connection needs `workspace_id` in the query string or `X-Workspace-Id` in the header; one without it is closed.
The hub keeps clients in a map per workspace and broadcasts an event only to the clients of the same workspace.
Besides the task events, the event emitter defines `project_created`, `project_updated`, `project_deleted`,
`template_changed` and `workspace_sync`. Today `project_created` and `workspace_sync` are emitted by the MCP bridge
(`proje_olustur`, the hierarchy, dependency and bulk handlers, `gorev_context` with `set_active`, and others), and
`project_updated`, `project_deleted` and `template_changed` have no caller. Clients may send
`{"type":"ping"}` and receive `{"type":"pong","timestamp":...}`; the extension pings every 30 seconds.

---

## 8. Graceful Shutdown Sequence

```mermaid
sequenceDiagram
    participant User
    participant Daemon as gorev daemon
    participant API as REST API
    participant WS as Workspaces
    participant Lock as Lock File

    User->>Daemon: SIGTERM or SIGINT
    Daemon->>API: Shutdown(ctx) with a 30 s timeout
    API->>API: app.ShutdownWithContext(ctx)<br/>stop accepting requests, wait for in-flight ones
    API->>WS: workspaceManager.CloseAll()
    loop Each registered workspace
        WS->>WS: Handlers.Close() (file watcher)<br/>VeriYonetici.Kapat() (database)
    end
    WS-->>API: Joined close errors
    API->>API: globalHandlers.Close() when they were created
    API-->>Daemon: Joined errors or nil
    Daemon->>Lock: ReleaseLockFile(pid) (defer)
    alt Shutdown returned an error
        Daemon-->>User: Exit with the wrapped error
    else No error
        Daemon-->>User: "Daemon stopped successfully"
    end
```

`gorev daemon-stop` reads the lock, checks that its PID is the daemon (`ProcessToSignal`), sends SIGTERM and polls
`IsProcessRunning` every second for up to 30 seconds before sending SIGKILL. On Windows, which sends no signal,
the process is killed at once and the poll finds it gone. The daemon broadcasts no shutdown warning over
WebSocket and does not stop the WebSocket hub or the client tracker; the connections end with the process. The
30-second value is the context given to `Shutdown`: when it expires, Fiber stops waiting and `CloseAll` still
closes each workspace.

---

## 9. Multi-Workspace Handling

```mermaid
sequenceDiagram
    participant Client
    participant API as REST API
    participant MW as WorkspaceMiddleware
    participant Manager as WorkspaceManager
    participant DB1 as Workspace A SQLite
    participant DB2 as Workspace B SQLite

    Client->>API: POST /api/v1/workspaces/register {path: "/home/user/project-a"}
    API->>Manager: RegisterWorkspace(path)
    Manager->>Manager: id = first 8 bytes of SHA-256(abs path), hex
    Manager->>Manager: Create the .gorev directory and the event emitter
    Manager->>DB1: Open <path>/.gorev/gorev.db with embedded migrations
    DB1-->>Manager: *VeriYonetici
    Manager->>Manager: Create IsYonetici and MCP handlers; count tasks
    Manager-->>API: WorkspaceContext
    API-->>Client: {success, workspace_id: <id>, workspace}

    Client->>API: GET /api/v1/tasks with X-Workspace-Id: <id>
    API->>MW: Read X-Workspace-Id, X-Workspace-Path, X-Workspace-Name
    MW->>Manager: GetWorkspace(ctx, id)
    Manager-->>MW: WorkspaceContext (IsYonetici)
    MW->>MW: Store is_yonetici in request locals
    API->>DB1: GorevListele on the workspace DB
    DB1-->>API: Tasks
    API-->>Client: {success, data, total}

    Client->>API: POST /api/v1/workspaces/register {path: "/home/user/project-b"}
    API->>Manager: RegisterWorkspace(path)
    Manager->>DB2: Open <path>/.gorev/gorev.db with embedded migrations
    DB2-->>Manager: *VeriYonetici
    Manager-->>API: WorkspaceContext
    API-->>Client: {success, workspace_id: <id2>, workspace}

    Client->>API: GET /api/v1/tasks with X-Workspace-Id: <id2>
    API->>MW: Read headers
    MW->>Manager: GetWorkspace(ctx, id2)
    Manager-->>MW: WorkspaceContext (IsYonetici)
    API->>DB2: GorevListele on the workspace DB
    DB2-->>API: Tasks
    API-->>Client: {success, data, total}
```

Local mode is the default: every workspace has its own `.gorev/gorev.db`, its ID is the first 8 bytes of the
SHA-256 of the absolute path in hex, and a registration of a path that is not a directory answers 400. In
`centralized` mode (`--mode centralized` or `GOREV_MODE=centralized`) all workspaces share `CentralizedDBPath`
(default `/data/gorev.db`); the ID comes from `workspace_id`, else the path hash, else the name, and queries are
isolated by the `workspace_id` column. The middleware looks up only `X-Workspace-Id`; an unknown ID leaves the
request without a workspace context. REST handlers then fall back to the server's own `IsYonetici`, and on a daemon,
which has none, answer `400` without the header and `404` for an unknown ID.

---

## 10. Error Handling and Retry Flow

```mermaid
sequenceDiagram
    participant Client
    participant Handler as gorev_guncelle
    participant Logic as IsYonetici
    participant Data as VeriYonetici
    participant DB as SQLite

    Client->>Handler: call tool gorev_guncelle
    Handler->>Handler: Validate id, status and priority
    alt Invalid id, status or priority
        Handler-->>Client: Tool error (validation message)
    else Valid input
        Handler->>Logic: GorevGetir(id) (full or short ID)
        alt Task not found
            Logic-->>Handler: NotFoundError
            Handler-->>Client: Tool error with its message
        else Task found
            Handler->>Logic: GorevGuncelle(task, changes)
            Logic->>Logic: Rule of a change of status<br/>(dependencies for devam_ediyor,<br/>subtasks for tamamlandi)
            alt Rule refuses the change
                Logic-->>Handler: InvalidInputError
                Handler-->>Client: Tool error with its message
            else Rule passes
                Logic->>Data: GorevGuncelle(id, fields)
                loop Initial attempt plus up to 10 retries on a busy database
                    Data->>DB: BEGIN; UPDATE gorevler; COMMIT
                    alt Committed
                        DB-->>Data: OK
                    else database is locked or SQLITE_BUSY
                        DB-->>Data: busy error
                        Data->>Data: Back off (10 ms doubling, capped at 1 s)
                    else Other error
                        DB-->>Data: error
                        Data->>DB: ROLLBACK (deferred)
                        Data->>Data: Stop retrying
                    end
                end
                Data->>Data: EmitTaskUpdated when committed
                Data-->>Logic: nil or error
                Logic-->>Handler: nil or error
                Handler-->>Client: "taskUpdatedWithChanges" text or tool error
            end
        end
    end
```

The database runs in WAL mode with `busy_timeout` 10000 ms, five open connections and two idle ones. Each
attempt's transaction is rolled back on error; `retryOnBusy` retries only an error that contains `database is
locked` or `SQLITE_BUSY` (initial attempt plus up to 10 retries), and any other error returns at once. A caller
mistake (`InvalidInputError`) and a missing record (`NotFoundError`, which unwraps to `sql.ErrNoRows`) are answered
with their own message; other failures are wrapped by `islemHatasi` with the operation that failed.

---

## Performance Metrics

Earlier versions of this page listed daemon timings "based on v0.16.3 benchmarks"; the repository holds no
benchmark run behind those figures for the current code. The Go benchmarks that exist are in
`gorev-mcpserver/internal/mcp/benchmark_test.go` (for example `BenchmarkToolRegistration`,
`BenchmarkParameterValidation`, `BenchmarkTaskFormatter`, `BenchmarkConcurrentToolCalls` and
`BenchmarkMemoryAllocation`) and in `internal/gorev/nlp_processor_test.go`. Run them from `gorev-mcpserver` with
`go test -bench=. ./...`; no run is recorded in the repository.

---

## See Also

- [Daemon Architecture](./daemon-architecture.md) - Complete technical documentation
- [API Integration Examples](../api/integration-examples.md) - Client implementation examples
- [Performance Benchmarks](../reports/SECURITY_PERFORMANCE_REPORT.md) - Detailed metrics

---

**Last Updated:** December 28, 2026 | **Version:** v0.19.0
