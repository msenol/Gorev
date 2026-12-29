# Gorev Web UI

Modern React + TypeScript web interface for Gorev task management system.

**Version:** v0.19.0 | **License:** MIT

## 📋 Overview

Gorev Web UI is a browser-based interface to the Gorev server's REST API. It offers an intuitive, modern interface for
managing tasks with templates, filtering them by project, and viewing dependency counts without requiring any IDE or
extension installation. The server embeds the built bundle in its binary.

## ✨ Features

### Task Management

- **Create Tasks**: Use templates to create structured tasks
- **View Tasks**: Card-based task visualization with filtering
- **Update Tasks**: Change the status inline; edit the title (and status) in the edit dialog
- **Delete Tasks**: Remove tasks with confirmation

### Advanced Features

- **Subtask Hierarchy**: View a task's direct subtasks under its card with expand/collapse (read-only)
- **Dependencies**: View dependency count and unfinished dependency count badges
- **Project Organization**: Filter tasks by project from the sidebar ("Tüm Projeler" for all projects)
- **Status Management**: Track task progress (Beklemede, Devam Ediyor, Tamamlandı)
- **Priority Levels**: High, medium, low priority indicators
- **Date Formatting**: Turkish locale date display (`tr-TR` in the components)
- **Data Synchronization**: React Query caches lists and refetches after each change (staleTime 5 minutes)

### UI Components

- **Sidebar**: Project list with task counts, and the first 8 templates
- **Header**: Search, status and priority filters, workspace switcher, language switcher
- **Task Cards**: Rich task display with metadata, status change and actions menu
- **Task List**: Sections for `beklemede`, `devam_ediyor` and `tamamlandi`
- **Create Modal**: Template-based task creation wizard
- **Project Selector**: Project cards shown when no project is selected

## 🚀 Quick Start

> **⚠️ ÖNEMLI**: Web UI artık Go binary'sine embedded olarak gömülüdür. Kullanıcıların ayrı kurulum yapmasına gerek yoktur!

### Production Kullanım (Kullanıcılar İçin)

Web UI otomatik olarak MCP sunucusuyla birlikte gelir:

```bash
# MCP sunucusunu başlat (daemon auto-starts)
npx @mehmetsenol/gorev-mcp-server@latest

# Or start daemon directly
gorev daemon --detach          # release binary
gorev-mcp daemon --detach      # npm global install

# Web UI otomatik olarak şu adreste hazır:
# http://localhost:5082
```

The server listens on `127.0.0.1` unless `GOREV_API_HOST` names another address.

### Development (Sadece Geliştirme İçin)

Bu bölüm sadece web UI üzerinde geliştirme yapmak isteyenler içindir:

#### Prerequisites

- Node.js 18+ and npm
- Gorev server running with the API enabled (port 5082)

#### Installation

```bash
# Navigate to web UI directory
cd gorev-web

# Install dependencies
npm install

# Start development server
npm run dev
```

The web UI will be available at `http://localhost:5001`

### Start API Server

The web UI requires the REST API server to be running:

```bash
# In another terminal
cd gorev-mcpserver

# Build the server
make build

# Start with API enabled
./gorev serve --api-port 5082 --debug
```

`make build` also runs `npm run build` in `../gorev-web` first and embeds the output from `cmd/gorev/web/dist`.

## 🔧 Available Scripts

| Command | Description |
|---------|-------------|
| `npm run dev` | Start development server with hot reload (port 5001) |
| `npm run build` | Run `tsc && vite build`; writes to `../gorev-mcpserver/cmd/gorev/web/dist` |
| `npm run preview` | Preview the production build locally |
| `npm run lint` | Run ESLint over `.ts`/`.tsx` files (`--max-warnings 0`) |

## 🏗️ Architecture

### Tech Stack

- **React 18** - UI library
- **TypeScript** - Type safety
- **Vite 5** - Build tool and dev server
- **React Query (TanStack Query)** - Server state management
- **Axios** - HTTP client with workspace headers
- **Tailwind CSS 3** - Utility-first CSS framework
- **Lucide React** - Icon library

### Project Structure

```text
gorev-web/
├── src/
│   ├── api/
│   │   └── client.ts           # Axios client, workspace headers, React Query calls
│   ├── components/
│   │   ├── CreateTaskModal.tsx # Template selection and task form
│   │   ├── Header.tsx          # Search, filters, workspace and language switchers
│   │   ├── LanguageSwitcher.tsx
│   │   ├── ProjectSelector.tsx # Project cards
│   │   ├── Sidebar.tsx         # Project navigation and templates
│   │   ├── TaskCard.tsx        # Task display, status change, edit and delete
│   │   ├── TaskList.tsx        # Status sections
│   │   └── WorkspaceSwitcher.tsx
│   ├── contexts/
│   │   ├── LanguageContext.tsx # Header translations and POST /api/v1/language
│   │   └── WorkspaceContext.tsx # Workspace list and selection
│   ├── types/
│   │   └── index.ts            # TypeScript type definitions
│   ├── App.tsx                 # Main application component
│   ├── index.css               # Tailwind imports and component classes
│   └── main.tsx                # Application entry point and QueryClient
├── index.html                  # HTML template
├── package.json                # Dependencies and scripts
├── postcss.config.js           # PostCSS configuration
├── tailwind.config.js          # Tailwind CSS configuration
├── tsconfig.json               # TypeScript configuration
├── tsconfig.node.json          # TypeScript configuration for Vite
├── vite.config.ts              # Vite configuration
└── .eslintrc.cjs               # ESLint configuration
```

## 🔌 API Integration

The web UI communicates with the Gorev server's REST API:

### API Configuration

The axios instance uses the relative base URL `'/api/v1'`, so requests go to the origin that served the page
(`src/api/client.ts`):

```typescript
const api = axios.create({
  baseURL: '/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});
```

In development, Vite serves the UI on port 5001 and proxies `/api` to `http://localhost:5082` (`vite.config.ts`).
To use another API server while developing, change the proxy target there. The client adds the `X-Workspace-Id`,
`X-Workspace-Path` and `X-Workspace-Name` headers to every request once a workspace is selected. There is no
`VITE_API_URL` variable.

The embedded production build is served from the same origin as the API, so it needs no API URL setting.

### API Endpoints Used

All paths are relative to the `'/api/v1'` base URL:

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/health` | GET | Health check (`/api/v1/health`) |
| `/projects` | GET | Fetch all projects |
| `/projects/:id` | GET | Fetch one project |
| `/projects` | POST | Create a project |
| `/projects/:id/tasks` | GET | Fetch project tasks |
| `/projects/:id/activate` | PUT | Activate a project |
| `/tasks` | GET | Fetch tasks with filters |
| `/tasks/:id` | GET | Fetch one task |
| `/tasks/from-template` | POST | Create task from template |
| `/tasks/:id` | PUT | Update task |
| `/tasks/:id` | DELETE | Delete task |
| `/templates` | GET | Fetch task templates |
| `/summary` | GET | Fetch workspace summary |
| `/workspaces` | GET | Fetch registered workspaces |
| `/workspaces/:id` | GET | Fetch one workspace |
| `/language` | POST | Set the server language |

The server also serves `/api/health` (outside the `/api/v1` prefix); the client does not call it.

## 🎨 Customization

### Styling

The UI uses Tailwind CSS for styling. To customize:

1. Edit `tailwind.config.js` for theme configuration
2. Update `src/index.css` for global styles and component classes (`btn-primary`, `card`, `input-field`, ...)

### Colors

The theme defines a custom `primary` palette in `tailwind.config.js`:

```javascript
theme: {
  extend: {
    colors: {
      primary: {
        50: '#f0f9ff',
        100: '#e0f2fe',
        500: '#0ea5e9',
        600: '#0284c7',
        700: '#0369a1',
      },
    },
  },
}
```

## 🐛 Troubleshooting

### Common Issues

**Issue: "Failed to fetch" errors**

- Solution: Ensure the server is running with `--api-port 5082` (the Vite dev proxy targets this port)
- Check CORS settings in server configuration

**Issue: Dates showing "Invalid Date"**

- Solution: `TaskCard.tsx` checks `isNaN(date.getTime())` and renders an empty string; `ProjectSelector` renders
  the date when `created_at` is present

**Issue: Task counts showing "NaN"**

- Solution: Components render `task_count || 0` as a fallback

**Issue: Port 5001 already in use**

- Solution: Change port in `vite.config.ts`:

  ```typescript
  server: {
    port: 3000, // Your preferred port
  }
  ```

## 📦 Production Build

### Build for Production

```bash
# Create optimized production build
npm run build

# Output directory: ../gorev-mcpserver/cmd/gorev/web/dist/
```

`npm run build` runs `tsc` and then `vite build`. The `outDir` in `vite.config.ts` is
`../gorev-mcpserver/cmd/gorev/web/dist`, wiped before the build (`emptyOutDir: true`), so there is no `gorev-web/dist`
directory. The Go binary embeds that directory with `go:embed web/dist`.

### Deployment Options

**Static Hosting** (Netlify, Vercel, GitHub Pages):

```bash
npm run build
# Deploy the files in ../gorev-mcpserver/cmd/gorev/web/dist/
```

The page calls the API under `/api/v1` on its own origin, so a static host needs a reverse proxy for `/api` to a
running Gorev server (see the Nginx example below).

**Docker**:

The repository's root `Dockerfile` builds the Web UI in a Node stage, copies the output to the Go build, and embeds
it in the server image. `docker compose up -d` at the root runs the container in centralized mode with the Web UI on
port 5082; see [Docker Guide](../docs/docker/README.md).

**Nginx**:

```nginx
server {
    listen 80;
    root /path/to/gorev-mcpserver/cmd/gorev/web/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api {
        proxy_pass http://localhost:5082;
    }
}
```

## 🔒 Security Considerations

- **API Authentication**: Currently no authentication (add JWT/OAuth in production)
- **CORS**: Ensure proper CORS configuration on server
- **Input Validation**: All inputs validated on server side
- **XSS Protection**: React's built-in XSS protection enabled

## 🌐 Browser Support

The build sets no browser target of its own: TypeScript compiles to ES2020 and Vite uses its default target,
`modules`, whose oldest browsers are Chrome 87, Edge 88, Firefox 78 and Safari 14.

## 📝 Development Workflow

1. Start API server: `cd gorev-mcpserver && make build && ./gorev serve --api-port 5082`
2. Start web UI: `cd gorev-web && npm run dev`
3. Make changes (hot reload enabled)
4. Test features manually
5. Build and verify: `npm run build && npm run preview`

## 🤝 Contributing

Contributions welcome! Please see [CONTRIBUTING.md](../CONTRIBUTING.md) for guidelines.

### Development Guidelines

- Follow React best practices
- Use TypeScript for type safety
- Write semantic HTML
- Keep components small and focused
- Use React Query for all API calls
- Follow existing code style

## 📄 License

MIT License - See [LICENSE](../LICENSE) for details

## 🔗 Related Documentation

- [Main README](../README.md) - Project overview
- [MCP Tools Reference](../docs/api/MCP_TOOLS_REFERENCE.md) - MCP tool documentation
- [API Reference](../docs/api/rest-api-reference.md) - REST API documentation
- [Development Guide](../docs/development/gelistirme.md) - Developer guide (Turkish)

## 🆘 Support

- **Issues**: [GitHub Issues](https://github.com/msenol/gorev/issues)
- **Discussions**: [GitHub Discussions](https://github.com/msenol/gorev/discussions)
- **Documentation**: [docs/](../docs/)

---

**Built with ❤️ using React, TypeScript, and Vite**
