# Web UI Guide

**Version**: v0.19.0
**Last Updated**: December 26, 2026
**Feature Status**: Embedded in the server binary; the page shows a heavy-development warning banner

---

## Overview

Gorev v0.16.0 introduces an **embedded web UI** - a modern React + TypeScript interface built directly into the Go
binary. This provides a browser-based alternative to the VS Code extension and CLI, with zero configuration required.

### Key Features

- ✅ **Zero Configuration**: Served by the API server when `gorev serve` runs (unless `--no-api`)
- ✅ **Embedded in Binary**: No separate installation or build step needed
- ✅ **Multi-Workspace Support**: Switch between project workspaces seamlessly
- ✅ **Server Synchronization**: React Query caches server data and refetches after each change
- ✅ **Bilingual Interface**: Turkish/English switcher; it stores the choice and calls `POST /api/v1/language`
- ✅ **Task Management**: Template-based creation, editing, status changes and deletion
- ✅ **Responsive Design**: Works on desktop, tablet, and mobile devices

---

## Quick Start

### 1. Start the MCP Server

```bash
# Using NPX (no installation)
npx @mehmetsenol/gorev-mcp-server@latest

# Or if installed globally
gorev daemon --detach          # release binary
gorev-mcp daemon --detach      # npm package
```

### 2. Access Web UI

Open your browser and navigate to:

```text
http://localhost:5082
```

That's it! No additional setup required.

---

## Architecture

### Technology Stack

| Layer | Technology | Purpose |
|-------|-----------|---------|
| **Frontend** | React 18 + TypeScript | UI components and state management |
| **Data Fetching** | React Query (TanStack Query) + Axios | Caching, synchronization, and HTTP requests |
| **Routing** | None (single page) | `App.tsx` keeps the selected project and filter in state; there is no router package |
| **Styling** | Tailwind CSS 3 | Utility classes and `src/index.css` component classes |
| **Icons** | Lucide React | Icons in the components |
| **Build Tool** | Vite 5 | Fast development and optimized production builds |
| **Backend** | Fiber (Go) | REST API server (40 routes, listed in the [daemon architecture](../../architecture/daemon-architecture.md)) |
| **Embedding** | embed.FS (Go) | Static file serving from binary |

### Build Process

```mermaid
graph LR
    A[gorev-web/src/] -->|npm run build| B[gorev-mcpserver/cmd/gorev/web/dist/]
    B -->|go:embed web/dist| C[Go Binary]
    C -->|gorev serve| D[http://localhost:5082]
```

**Production Build**:

1. `cd gorev-mcpserver && make build` runs `cd ../gorev-web && npm run build` first
2. Vite writes the bundle directly to `gorev-mcpserver/cmd/gorev/web/dist/` (`outDir` in `gorev-web/vite.config.ts`)
3. `go:embed web/dist` in `cmd/gorev/web_embed.go` packages the files into the binary at compile time
4. Fiber serves the embedded files (`internal/api/static.go`) when `gorev serve` runs

The root `make build` reaches the same server target.

---

## Features

### 1. Multi-Workspace Management

**Workspace Switcher** (Top Right Corner):

- Lists all registered workspaces (name, path, task count) with a refresh button
- Shows the current workspace name next to the search and filters in the header
- Click to switch between workspaces
- Stores the selection in localStorage under `gorev:selected-workspace`; selects the first workspace when none is stored

**Workspace Context**:

- In the default local mode each workspace has its own SQLite database (`.gorev/gorev.db`); centralized mode keeps
  one database and separates workspaces by `workspace_id`
- In local mode the ID is the first 8 bytes of the SHA-256 hash of the workspace path (16 hex characters);
  centralized mode takes a `workspace_id` from the request, else a hash of the path or the name
- The VS Code extension and `gorev mcp-proxy` register their workspace with the running server
- `gorev init` initializes `.gorev/gorev.db` but does not register it; register manually with
  `POST /api/v1/workspaces/register`

**HTTP Headers**:

```http
X-Workspace-Id: <workspace-id>
X-Workspace-Path: /path/to/workspace
X-Workspace-Name: Project Name
```

The axios interceptor in `src/api/client.ts` adds these headers to every request once a workspace is selected.

### 2. Task Management

**Task Card Components**:

- Visual task cards with metadata (status, priority, creation date, due date, project, tags)
- Expandable/collapsible list of the task's direct subtasks
- Dependency badges with the dependency count and the count of unfinished (waiting) links
- Quick actions: change status inline; Edit (title and status) and Delete (with confirmation) from the menu
- Task descriptions rendered as plain text clamped to three lines (`line-clamp-3`), not Markdown

**Task Creation**:

- Template-based creation wizard opened from the sidebar (template list, then dynamic form)
- Lists the templates the API returns, including the 9 built-in templates
- Dynamic form generation based on the template's fields (`text`, `select`, `date`)
- Browser-required validation on required fields, and a project must be selected in the sidebar first

**Task Filtering**:

- Filter by status (`beklemede`, `devam_ediyor`, `tamamlandi`)
- Filter by priority (`dusuk`, `orta`, `yuksek`)
- Search by text in the task title or description
- Filter by project from the sidebar (or show all projects)

### 3. Project Organization

**Sidebar Navigation**:

- Project list with the total task count per project, and "Tüm Projeler" with the sum
- Selected project highlighted; a green dot marks the active project (`is_active`)
- Quick project switching, including "Tüm Projeler"
- Templates section listing the first 8 templates and a `+N daha fazla şablon...` link to the modal
- There is no project creation form in the UI

**Project Details**:

- Project cards show name, description, creation date and task count
- Selecting a project filters the task list to it
- The task list groups tasks under `beklemede`, `devam_ediyor` and `tamamlandi` sections; `iptal` tasks are not shown

### 4. Template System

**Available Templates** (the built-in templates, nine aliases):

| Alias | Template Name | Use Case |
|-------|--------------|----------|
| `bug` | Bug Raporu | Software bug reporting |
| `feature` | Özellik İsteği | New feature or enhancement requests |
| `debt` | Teknik Borç | Refactoring or technical improvements |
| `research` | Araştırma Görevi | Technology or solution research |
| `bug2` | Bug Raporu v2 | Detailed bug report with environment and steps |
| `spike` | Spike Araştırma | Time-boxed technical research and proof of concept |
| `performance` | Performans Sorunu | Performance problems and optimization tasks |
| `security` | Güvenlik Düzeltmesi | Security vulnerabilities and fixes |
| `refactor` | Yeniden Düzenleme | Code quality and architectural improvements |

The names above are the Turkish names; the API serves the template names and fields in the process language
(`GOREV_LANG`, `--lang`). The same nine aliases exist in English (`Bug Report`, `Feature Request`, and so on).

**Template Features**:

- Predefined field schemas (title, description, priority, tags, etc.)
- Required vs. optional fields validation (required marker, `required` attribute, and server-side validation)
- Select fields with predefined options, and date fields
- Task titles built on the server from the template's title pattern with the field values (for example
  `{{title}}` inside the template's default title)

### 5. Language Synchronization

**Bilingual Support**:

- Language switcher in the header
- Options: Turkish (`tr`) / English (`en`)
- Stores the choice in localStorage under `gorev_language`; starts in Turkish when nothing is stored
- Calls `POST /api/v1/language` with the selected language to change the server's language too

**Translation Coverage**:

- `LanguageContext.tsx` translates the app title, search placeholder, filter labels and empty-state messages
- Many strings stay fixed in either language: sidebar, task cards, task list sections, template dialog, edit dialog
  and status/priority labels are hardcoded in Turkish; the workspace switcher texts are hardcoded in English
- Status values are `beklemede`, `devam_ediyor`, `tamamlandi`; priority values are `dusuk`, `orta`, `yuksek`
- Server answers follow the language set by `POST /api/v1/language` (`tr` or `en`)

---

## API Integration

### REST API Endpoints

The Web UI communicates with the Fiber-based REST API server. The axios instance in `src/api/client.ts` has
`baseURL: '/api/v1'`; `/api/health` sits outside that prefix.

| Category | Endpoint | Method | Description |
|----------|----------|--------|-------------|
| **Health** | `/api/health` | GET | Server health and version |
| | `/api/v1/health` | GET | Legacy health check |
| **Workspaces** | `/api/v1/workspaces` | GET | List registered workspaces |
| | `/api/v1/workspaces/:id` | GET | Get one workspace |
| | `/api/v1/workspaces/register` | POST | Register a workspace (server route; the UI does not call it) |
| **Tasks** | `/api/v1/tasks` | GET | List tasks (status, priority, project, tag, search filters) |
| | `/api/v1/tasks` | POST | Not implemented (`501`): use `/api/v1/tasks/from-template` |
| | `/api/v1/tasks/:id` | GET | Get task details |
| | `/api/v1/tasks/:id` | PUT | Update task |
| | `/api/v1/tasks/:id` | DELETE | Delete task |
| | `/api/v1/tasks/from-template` | POST | Create task from template |
| **Projects** | `/api/v1/projects` | GET | List projects |
| | `/api/v1/projects` | POST | Create project |
| | `/api/v1/projects/:id` | GET | Get project details |
| | `/api/v1/projects/:id/tasks` | GET | Get project tasks |
| | `/api/v1/projects/:id/activate` | PUT | Set the active project |
| **Templates** | `/api/v1/templates` | GET | List templates |
| **Summary** | `/api/v1/summary` | GET | Workspace summary counts |
| **Language** | `/api/v1/language` | GET | Current server language |
| | `/api/v1/language` | POST | Set server language |

### React Query Integration

The `QueryClient` in `src/main.tsx` sets `staleTime: 1000 * 60 * 5` (5 minutes) and `retry: 1`. Workspaces are
loaded by `WorkspaceContext` directly, not through React Query.

**Query Keys**:

```typescript
['projects', workspaceId] // Projects for the workspace
['tasks', workspaceId, selectedProjectId, taskFilter] // Filtered tasks
['templates', workspaceId] // Templates
```

**Mutations**:

- A change calls `onUpdate`/`onTaskCreated` to refetch the task list (`refetchTasks`) after success
- A refused change shows the server's message with `alert(serverMessage(error))` (`src/main.tsx`)
- There are no optimistic updates or automatic rollback

**Refetching**:

- React Query's defaults refetch a stale query on window focus and network reconnect
- On workspace switch, `App.tsx` calls `queryClient.invalidateQueries()` for all queries
- The template and project lists stay cached for 5 minutes unless invalidated

---

## Development

### Local Development Setup

**Prerequisites**:

- Node.js 18+ and npm
- Go 1.23+
- Running server (`gorev serve` or `gorev daemon --detach`) with the API enabled

**Steps**:

1. **Install Web UI dependencies and start the API Server**:

   ```bash
   cd gorev-web && npm install
   cd ../gorev-mcpserver && make build
   ./gorev serve --api-port 5082 --debug
   ```

   `make build` builds the Web UI into `cmd/gorev/web/dist` first, then builds `./gorev`.

2. **Start Dev Server** (separate terminal):

   ```bash
   cd gorev-web
   npm run dev
   ```

3. **Access**:

   ```text
   http://localhost:5001  # Dev server with hot reload
   http://localhost:5082  # Production embedded UI (from Go binary)
   ```

### Development Workflow

**Hot Reload**: Vite provides instant hot module replacement (HMR)

**API Proxy**: Dev server proxies `/api` requests to `http://localhost:5082` (configured in `vite.config.ts`)

**TypeScript**: Type checking runs inside `npm run build` (`tsc && vite build`); there is no separate `type-check`
script

**Linting**: `npm run lint` runs ESLint over `.ts` and `.tsx` files with `--max-warnings 0`

**Build**: `npm run build` writes the optimized bundle to `../gorev-mcpserver/cmd/gorev/web/dist`

### Project Structure

```text
gorev-web/
├── src/
│   ├── api/
│   │   └── client.ts           # Axios client, workspace headers, API calls
│   ├── components/
│   │   ├── CreateTaskModal.tsx # Template selection and task form
│   │   ├── Header.tsx          # Search, filters, workspace and language switchers
│   │   ├── LanguageSwitcher.tsx
│   │   ├── ProjectSelector.tsx # Project cards shown when no project is selected
│   │   ├── Sidebar.tsx         # Project and template navigation
│   │   ├── TaskCard.tsx        # Task display, status change, edit and delete
│   │   ├── TaskList.tsx        # Status sections
│   │   └── WorkspaceSwitcher.tsx
│   ├── contexts/
│   │   ├── LanguageContext.tsx # Header translations and POST /api/v1/language
│   │   └── WorkspaceContext.tsx # Workspace list and selection
│   ├── types/
│   │   └── index.ts            # TypeScript type definitions
│   ├── App.tsx                 # Main application component
│   ├── index.css               # Tailwind directives and component classes
│   └── main.tsx                # React entry point and QueryClient
├── index.html
├── package.json
├── postcss.config.js
├── tailwind.config.js
├── tsconfig.json
├── tsconfig.node.json
├── vite.config.ts              # Vite configuration: port 5001, /api proxy, outDir
└── .eslintrc.cjs
```

### Adding New Features

**Example: Add New API Endpoint** (the task dependencies endpoint)

1. **Define TypeScript Type** (`src/types/index.ts`):

   ```typescript
   export interface DependencyLink {
     source_id: string;
     target_id: string;
     connection_type: string;
     source_title?: string;
     source_status?: TaskStatus;
     target_title?: string;
     target_status?: TaskStatus;
   }
   ```

2. **Add API Function** (`src/api/client.ts`; the base URL is already `/api/v1`):

   ```typescript
   export const getTaskDependencies = async (taskId: string): Promise<ApiResponse<DependencyLink[]>> => {
     const { data } = await api.get(`/tasks/${taskId}/dependencies`);
     return data;
   };
   ```

3. **Create React Query Hook** (`src/api/client.ts`):

   ```typescript
   import { useQuery } from '@tanstack/react-query';

   export const useTaskDependencies = (taskId: string) => {
     return useQuery({
       queryKey: ['task-dependencies', taskId],
       queryFn: () => getTaskDependencies(taskId),
       enabled: !!taskId,
     });
   };
   ```

4. **Use in Component**:

   ```typescript
   const TaskDependencies: React.FC<{ taskId: string }> = ({ taskId }) => {
     const { data: response, isLoading } = useTaskDependencies(taskId);

     if (isLoading) return <div>Loading...</div>;

     return (
       <div>
         {response?.data.map((dep) => (
           <div key={`${dep.source_id}-${dep.target_id}`}>
             {dep.source_title} ({dep.connection_type}) -> {dep.target_id}
           </div>
         ))}
       </div>
     );
   };
   ```

---

## Production Deployment

### Building for Production

**1. Install Web UI dependencies**:

```bash
cd gorev-web
npm install
```

**2. Build the Binary**:

```bash
cd ../gorev-mcpserver
make build
```

`make build` runs `build-web` first (`cd ../gorev-web && npm run build`), then `go build`. Vite writes the bundle
directly to `gorev-mcpserver/cmd/gorev/web/dist/` (`outDir` in `vite.config.ts`), and `go:embed web/dist` embeds it.
The root `make build` runs the same server target.

**3. Build All Platforms**:

```bash
cd gorev-mcpserver
make build-all
```

`build-all` also depends on `build-web` and writes `dist/gorev-linux-amd64`, `dist/gorev-darwin-amd64` and
`dist/gorev-windows-amd64.exe`.

**4. Verify Embedding**:

```bash
./gorev serve --debug
```

The startup log shows `🚀 Unified Gorev Server started:`, then `📱 Web UI: http://localhost:5082` and
`🔧 API: http://localhost:5082/api/v1`.

### Deployment Options

**Option 1: NPM Package** (Recommended):

```bash
npm install -g @mehmetsenol/gorev-mcp-server
gorev-mcp daemon --detach
```

Web UI automatically available at http://localhost:5082. The server listens on `127.0.0.1` unless
`GOREV_API_HOST` names another address.

**Option 2: Docker**:

The `docker-compose.yml` at the root of a clone builds the image and starts the server in centralized mode, and the
Web UI answers on port 5082. The [Docker Guide](../../docker/README.md) shows the steps.

**Option 3: Standalone Binary**:
Download from [GitHub Releases](https://github.com/msenol/gorev/releases), then:

```bash
chmod +x gorev-linux-amd64
./gorev-linux-amd64 serve
```

---

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `GOREV_API_PORT` | Web UI and API port | `5082` |
| `GOREV_API_HOST` | Address the Web UI and API listen on | `127.0.0.1` |
| `GOREV_LANG` | Language of the server's answers (`tr`, `en`); the UI starts in Turkish unless `gorev_language` is stored | `tr` |
| `GOREV_DB_PATH` | Database path | Auto-detected |

**Example**:

```bash
GOREV_API_PORT=8080 GOREV_LANG=en gorev serve
```

### Port Configuration

**Change Default Port**:

```bash
gorev serve --api-port 8080
```

Web UI will be available at http://localhost:8080

---

## Troubleshooting

### Common Issues

#### 1. Web UI Not Loading

**Symptoms**: 404 errors, blank page

**Solutions**:

```bash
# Check if server is running
curl http://localhost:5082/api/health

# Verify embedded files
gorev serve --debug  # Should log "📱 Web UI: http://localhost:5082"

# Check port availability
lsof -i :5082  # Linux/macOS
netstat -ano | findstr :5082  # Windows
```

#### 2. API Connection Errors

**Symptoms**: "Network Error", "Failed to fetch"

**Solutions**:

```bash
# Verify API server is running
gorev serve --debug

# Check CORS configuration (allows localhost:5000-5003, including the dev server on 5001)
# Check workspace headers in browser DevTools → Network tab

# Test API directly
curl http://localhost:5082/api/health
curl http://localhost:5082/api/v1/workspaces
```

#### 3. Workspace Not Loading

**Symptoms**: Empty workspace list, "No workspaces registered. Please use VS Code extension or MCP client to
register a workspace."

**Solutions**:

```bash
# Initialize the workspace database (does not register it with a running server)
cd /path/to/project
gorev init

# Verify database exists
ls -la .gorev/gorev.db

# List the tables in the database
sqlite3 .gorev/gorev.db ".tables"

# Register the workspace with the running server
curl -s -X POST http://localhost:5082/api/v1/workspaces/register \
  -H 'Content-Type: application/json' \
  -d '{"path":"/path/to/project","name":"My Project"}'
```

The workspace list lives in the running server's memory; a restart forgets it until clients register again.
The Web UI reads `GET /api/v1/workspaces` and does not register workspaces itself. If an old workspace stays
selected, clear the localStorage key `gorev:selected-workspace` in DevTools or press the refresh button in the
workspace switcher.

#### 4. Language Not Switching

**Symptoms**: UI stays in Turkish despite setting English

**Solutions**:

```bash
# Clear localStorage (key gorev_language)
# Browser DevTools → Application → Local Storage → clear gorev_language

# Restart server with language flag
gorev serve --lang=en

# Check if MCP server environment variable is set
echo $GOREV_LANG
```

Some UI strings are hardcoded in Turkish in either language; see Language Synchronization above.

---

## Performance

### Optimization Strategies

**1. Chunking**:

- `vite.config.ts` splits `react` + `react-dom` into a `vendor` chunk and `axios` + `@tanstack/react-query` into an
  `api` chunk with `manualChunks`
- `src/` has no route-level code splitting: the application has a single page and no router

**2. Caching**:

- React Query `staleTime` is 5 minutes (`src/main.tsx`), and queries retry once
- localStorage stores the workspace choice (`gorev:selected-workspace`) and the language choice (`gorev_language`)
- The embedded files are served by Fiber's filesystem middleware without an explicit `Cache-Control` header

**3. Bundle Size**:

- The embedded build in `gorev-mcpserver/cmd/gorev/web/dist/` splits into `vendor`, `api` and `index` chunks and
  totals about 94 KiB gzipped (JavaScript and CSS)
- Vite tree-shaking removes unused code
- No JavaScript is loaded from a CDN, but `index.html` loads the Inter and JetBrains Mono fonts from Google Fonts

**4. API Requests**:

- `GET /api/v1/tasks` carries the status, priority, project and search filters in one request
- Each change refetches the task list; there are no batched requests, optimistic updates or debounced search
  (the search field updates the query on each keystroke)

---

## Security

### Considerations

1. **Local-Only**: The server listens on `127.0.0.1` by default; `GOREV_API_HOST` can open another address
2. **No Authentication**: Designed for single-user local usage
3. **CORS**: Allowed origins are `http://localhost:5000` to `http://localhost:5003`; the embedded UI is same-origin
4. **Database Access**: Direct SQLite access, no encryption
5. **XSS Protection**: React escapes user input by default
6. **CSRF**: No login or session; the API allows no credentials

### Production Hardening (Future)

- Optional authentication layer
- HTTPS support with self-signed certificates
- Remote access via SSH tunnel
- Database encryption option

---

## Browser Compatibility

The build sets no browser target of its own: `tsconfig.json` compiles to ES2020 and Vite builds with its default
target, `modules`, which keeps ES2020 syntax and takes Edge 88, Firefox 78, Chrome 87 and Safari 14 as the oldest
browsers.

| Browser | Oldest version the build is made for |
|---------|--------------------------------------|
| Chrome | 87 |
| Edge | 88 |
| Firefox | 78 |
| Safari | 14 |

The end-to-end test of the Web UI (`npm run test:e2e:ui` in `gorev-vscode`) runs in the Chromium, Firefox and WebKit
browsers of Playwright, on a desktop screen and on a phone screen.

**Required Features**:

- ES modules and ES2020 syntax (the `tsconfig.json` target)
- `localStorage`
- CSS Grid and Flexbox (used by Tailwind classes)
- HTTP requests through Axios (`src/api/client.ts`)

---

## Future Enhancements

### Roadmap

- [ ] **WebSocket Updates in the UI**: the server broadcasts change events at `/ws` (the VS Code extension
  listens); the Web UI does not subscribe yet
- [ ] **Dark Mode**: User preference for dark/light theme
- [ ] **Keyboard Shortcuts**: Vim-style navigation
- [ ] **Gantt Chart View**: Timeline visualization for tasks
- [ ] **Export/Import UI**: Visual interface for data backup/restore
- [ ] **Mobile App**: React Native wrapper for iOS/Android
- [ ] **PWA Support**: Install as Progressive Web App
- [ ] **Offline Mode**: Service worker for offline functionality

---

## Comparison: Web UI vs. VS Code Extension

| Feature | Web UI | VS Code Extension |
|---------|--------|-------------------|
| **Installation** | None (embedded) | Marketplace install |
| **Platform** | Any browser | VS Code/Cursor/Windsurf |
| **Setup** | Zero config | MCP config file |
| **Task Creation** | ✅ Full support | ✅ Full support |
| **Subtasks** | ✅ Visual hierarchy | ✅ TreeView |
| **Templates** | ✅ Wizard UI | ✅ Quick pick |
| **Multi-Workspace** | ✅ Switcher | ✅ Auto-detection |
| **Real-time Updates** | ⚠️ React Query refetches after changes; no WebSocket | ✅ File watcher and `/ws` events |
| **Mobile Access** | ✅ Responsive | ❌ Desktop only |
| **Offline** | ❌ Requires server | ✅ Local MCP |
| **AI Integration** | ❌ None | ✅ Claude/Copilot |

**Use Web UI When**:

- You want browser-based access
- You need mobile/tablet support
- You don't use VS Code daily
- You want a browser view that refetches task data after changes

**Use VS Code Extension When**:

- You work primarily in VS Code
- You need AI assistant integration (Claude Code, Copilot)
- You want keyboard-driven workflow
- You need offline access

---

## Contributing

### Reporting Bugs

Found a bug in the Web UI? Please report it at:
https://github.com/msenol/gorev/issues

Include:

- Browser name and version
- Steps to reproduce
- Screenshots or screen recordings
- Browser console errors (DevTools → Console)

### Feature Requests

Submit feature requests with:

- Use case description
- Expected behavior
- Mockups or wireframes (if applicable)

### Pull Requests

1. Fork the repository
2. Create feature branch: `git checkout -b feature/web-ui-improvement`
3. Make changes in `gorev-web/src/`
4. Test locally: `npm run dev`
5. Build: `npm run build`
6. Submit PR with description and screenshots

---

## Additional Resources

- **API Reference**: [REST API Documentation](../../api/rest-api-reference.md)
- **Multi-Workspace Guide**: [Multi-Workspace Support](multi-workspace.md)
- **Template System**: [Template System Guide](template-system.md)
- **GitHub Repository**: https://github.com/msenol/gorev
- **NPM Package**: https://www.npmjs.com/package/@mehmetsenol/gorev-mcp-server

---

**Need Help?** Open an issue at [GitHub Issues](https://github.com/msenol/gorev/issues) with the `web-ui` label.
