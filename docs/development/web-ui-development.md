# Web UI Development Guide

**Last Updated:** 2 January 2027
**Module:** gorev-web (v0.16.0+)
**Tech Stack:** React 18 + TypeScript + Vite + Tailwind CSS

## 📋 Overview

The Gorev Web UI is a modern React application that provides a browser-based interface for task management. It's built
with TypeScript, uses Vite for fast development, and is embedded into the Go binary for zero-configuration deployment.

## 🏗️ Architecture

### Module Structure

The current file tree of `gorev-web` is under [Project Structure](../../gorev-web/README.md#project-structure) in the
gorev-web README. The source lives in `gorev-web/src/`: the API client in `api/client.ts`, the components in
`components/`, the contexts in `contexts/` and the types in `types/`. The build output is not in `gorev-web`: Vite
writes it to `gorev-mcpserver/cmd/gorev/web/dist/`.

### Key Technologies

- **React 18**: Component library with hooks
- **TypeScript**: Type-safe development
- **Vite**: Fast build tool with HMR
- **React Query (@tanstack/react-query)**: Server state management
- **Tailwind CSS**: Utility-first CSS framework
- **Lucide React**: Modern SVG icon library

## 🚀 Development Setup

### Prerequisites

- Node.js 18+ (LTS recommended)
- npm or yarn
- Go 1.23+ (for running API server)

### Quick Start

```bash
# 1. Navigate to web UI directory
cd gorev-web

# 2. Install dependencies
npm install

# 3. Build and start the API server (in a separate terminal)
cd ../gorev-mcpserver
make build
./gorev serve --api-port 5082 --debug

# 4. Register a workspace (the VS Code extension and the MCP client register one too)
curl -X POST http://localhost:5082/api/v1/workspaces/register \
  -H "Content-Type: application/json" \
  -d '{"path":"/absolute/path/to/your/project","name":"My Project"}'

# 5. Start development server
cd ../gorev-web
npm run dev
```

Development server will start at `http://localhost:5001` with hot reload enabled. The Web UI loads the registered
workspaces from `GET /api/v1/workspaces`; with none registered it shows "No workspaces registered. Please use VS Code
extension or MCP client to register a workspace."

### Environment Variables

None are required. The axios client calls the relative base URL `/api/v1`; in development the Vite dev server
proxies `/api` to `http://localhost:5082` (`vite.config.ts`), and the production build is served from the same
origin as the API. To use another API server while developing, change the proxy target in `vite.config.ts`.

## 📦 Component Architecture

### 1. LanguageContext & i18n

**Purpose:** Manages UI language (Turkish/English) and syncs with the Gorev server

**File:** `src/contexts/LanguageContext.tsx`

```typescript
// Usage in components
import { useLanguage } from '../contexts/LanguageContext';

function MyComponent() {
  const { language, setLanguage, t } = useLanguage();

  return (
    <div>
      <h1>{t('app.title')}</h1>
      <button onClick={() => setLanguage('en')}>English</button>
    </div>
  );
}
```

**Features:**

- LocalStorage persistence
- Async API sync to the Gorev server (`POST /api/v1/language`)
- Translation function `t(key)` for all UI text
- Supports Turkish (tr) and English (en)

**Translation Keys:**

```typescript
// Example translations
{
  'app.title': 'Gorev Web UI',
  'projects': 'Projects',
  'tasks': 'tasks',
  'create_task': 'Create new task',
  // ... 30+ keys
}
```

### 2. API Client (Axios + React Query)

**Purpose:** `src/api/client.ts` wraps the REST API with axios and callers use its functions through React Query

**File:** `src/api/client.ts`

```typescript
// In a component (React Query)
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { getTasks, createTaskFromTemplate } from '../api/client';

// Fetch tasks
const { data: tasks, isLoading } = useQuery({
  queryKey: ['tasks', projectId],
  queryFn: () => getTasks({ proje_id: projectId })
});

// Create task
const queryClient = useQueryClient();
const mutation = useMutation({
  mutationFn: createTaskFromTemplate,
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['tasks'] });
  }
});
```

**React Query Configuration** (`src/main.tsx`):

- Stale time: 5 minutes (`staleTime: 1000 * 60 * 5`)
- Cache time (`gcTime`): not configured (React Query's default applies)
- Retry: 1 attempt
- Refetch on window focus: not configured (React Query's default applies)

### 3. TaskCard Component

**Purpose:** Displays individual task with metadata, status, and actions

**Features:**

- Subtask count badge
- Dependency indicator (🔗 count + ⚠️ incomplete)
- Inline status dropdown
- Priority badge (color-coded)
- Context menu (⋮) for edit/delete
- Expand/collapse for the subtask list

**Props:**

```typescript
interface TaskCardProps {
  task: Task;
  onUpdate: () => void;
}
```

### 4. CreateTaskModal Component

**Purpose:** Two-screen modal for creating tasks from templates

**Screens:**

1. Template selection (cards showing name, category and definition)
2. Template form (dynamic fields based on the template, with the selected project shown); the task is created on
   submit, with no separate preview or confirmation screen

**State Management:**

```typescript
const [selectedTemplate, setSelectedTemplate] = useState<Template | null>(null);
const [formData, setFormData] = useState<Record<string, string>>({});
```

### 5. LanguageSwitcher Component

**Purpose:** Globe icon dropdown for language selection

**Features:**

- 🌍 Globe icon (Lucide)
- Dropdown with flags (🇹🇷/🇬🇧)
- Auto-sync with the Gorev server
- LocalStorage persistence

**Implementation:**

```typescript
<select
  value={language}
  onChange={(e) => setLanguage(e.target.value as 'tr' | 'en')}
  className="px-3 py-2 border rounded-md"
>
  <option value="tr">🇹🇷 Türkçe</option>
  <option value="en">🇬🇧 English</option>
</select>
```

## 🔧 API Integration

### Endpoints Used

The endpoints the Web UI calls, with their methods and purposes, are listed under
[API Endpoints Used](../../gorev-web/README.md#api-endpoints-used) in the gorev-web README; all paths there are
relative to the `/api/v1` base URL of `src/api/client.ts`.

### Response Format

Success responses follow this structure:

```json
{
  "success": true,
  "data": { /* response data */ },
  "total": 42,
  "message": "Success message"
}
```

List endpoints answer `success`, `data` and `total`; single-item endpoints answer `success` and `data`, usually
with `message`.

Most errors come from the server's error handler:

```json
{
  "error": true,
  "message": "Error message"
}
```

Some endpoints (workspace registration, language) answer `{"success": false, "error": "..."}`. The Web UI reads
`message` first and falls back to the error's own message (`serverMessage` in `src/api/client.ts`).

## 🎨 Styling Guidelines

### Tailwind CSS Classes

**Common Patterns:**

```css
/* Card */
.card { @apply bg-white shadow-sm border border-gray-200 rounded-lg p-4 }

/* Button Primary */
.btn-primary { @apply bg-primary-500 hover:bg-primary-600 text-white font-medium py-2 px-4 rounded-lg }

/* Badges */
.badge { @apply inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium }
.badge-high { @apply bg-red-100 text-red-800 }
.badge-medium { @apply bg-orange-100 text-orange-800 }
.badge-low { @apply bg-gray-100 text-gray-800 }
```

### Color Scheme

- **Primary:** sky blue (`primary-500` `#0ea5e9`, `primary-600` `#0284c7`)
- **Success:** Green (#10B981)
- **Warning:** Yellow (#F59E0B)
- **Error:** Red (#EF4444)
- **Gray Scale:** 50-900 (overridden in `tailwind.config.js` with slate-like values)

### Responsive Breakpoints

```typescript
// Mobile first approach
sm: '640px',   // Small devices
md: '768px',   // Tablets
lg: '1024px',  // Desktops
xl: '1280px',  // Large screens
```

## 🏗️ Build & Deployment

### Development Build

```bash
npm run dev
# Starts Vite dev server at http://localhost:5001
```

### Production Build

```bash
npm run build
# Runs tsc and vite build; output goes directly to ../gorev-mcpserver/cmd/gorev/web/dist/
```

### Build Configuration

**vite.config.ts:**

```typescript
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5001,
    proxy: {
      '/api': 'http://localhost:5082'
    }
  },
  build: {
    outDir: '../gorev-mcpserver/cmd/gorev/web/dist',
    emptyOutDir: true
  }
})
```

### Embedding in Go Binary

The built web UI is embedded using Go's `embed` package:

```go
// cmd/gorev/web_embed.go
//go:embed web/dist
var WebDistFS embed.FS
```

This allows zero-configuration deployment - users just run `npx @mehmetsenol/gorev-mcp-server serve` and the Web UI is
automatically available at `http://localhost:5082`, listing the workspaces registered with that server.

## 🧪 Testing

`gorev-web` has unit tests with vitest (`npm test`): the pure rules of the UI, like the value a field shows
(`src/utils/fieldValue.test.ts`). There is no Storybook setup. The Web UI is also covered by the Playwright
suite of the VS Code extension:

```bash
cd gorev-vscode
npm run test:e2e:ui
```

The suite needs a running server on `http://localhost:5082` (`gorev serve` serves the API and the embedded Web UI)
and registers its own workspace (`gorev-vscode/test/integration/playwright/e2e/web-ui.spec.ts`).

## 🐛 Debugging

### React DevTools

Install React DevTools browser extension for component inspection.

### Network Debugging

Use browser DevTools Network tab to inspect API calls:

- Look for `http://localhost:5082/api/v1/*` requests
- Check request/response payloads
- Verify CORS headers

### Console Logging

Language changes are logged:

```javascript
console.log(`🌍 MCP server language changed to: ${lang}`);
```

### Common Issues

**1. API Connection Failed**

```text
Error: Failed to fetch
```

**Solution:** Ensure API server is running at `http://localhost:5082`

**2. CORS Error**

```text
Access to fetch at 'http://localhost:5082' from origin 'http://localhost:5001' has been blocked by CORS policy
```

**Solution:** Check CORS middleware in `internal/api/server.go`

**3. Build Errors**

```text
Error: Cannot find module '@tanstack/react-query'
```

**Solution:** Run `npm install` to install dependencies

## 📚 Best Practices

### 1. Component Guidelines

- **Single Responsibility:** Each component should have one clear purpose
- **Prop Validation:** Use TypeScript interfaces for all props
- **Error Boundaries:** Wrap components in error boundaries for graceful failures
- **Loading States:** Always show loading indicators during async operations

### 2. State Management

- **Server State:** Use React Query for API data
- **UI State:** Use React hooks (useState, useReducer)
- **Global State:** Use Context API (e.g., LanguageContext)
- **Form State:** Use controlled components with validation

### 3. Performance

- **Memoization:** Use `React.memo()` for expensive components
- **Code Splitting:** Use `React.lazy()` for route-based splitting
- **Image Optimization:** Use WebP format, lazy loading
- **Bundle Size:** Keep the built bundle under 500KB gzipped

### 4. Accessibility

- **Semantic HTML:** Use proper HTML5 elements
- **ARIA Labels:** Add `aria-label` for icon buttons
- **Keyboard Navigation:** Ensure all interactive elements are keyboard accessible
- **Color Contrast:** Follow WCAG 2.1 AA standards

## 🔄 Continuous Integration

### Pre-commit

There is no pre-commit hook. Before committing, run `npm run lint` (or `make web-lint` from the repository root).

### CI/CD Pipeline

CI builds the Web UI with the composite action `.github/actions/web-ui/action.yml` (Node 22, `npm install`,
`npm test` and `npm run build` in `gorev-web`) before the Go build and test steps: it is used by
`.github/workflows/go-test.yml`, `npm-publish.yml` and `build-release.yml`. The unit tests run inside the
action, before the build. There is no `web-ui.yml` workflow.

## 📖 Additional Resources

- [React Documentation](https://react.dev)
- [TypeScript Handbook](https://www.typescriptlang.org/docs/)
- [Vite Guide](https://vitejs.dev/guide/)
- [React Query Docs](https://tanstack.com/query/latest/docs/framework/react/overview)
- [Tailwind CSS](https://tailwindcss.com/docs)

## 🤝 Contributing

When contributing to the Web UI:

1. Follow existing component patterns
2. Add TypeScript types for all new code
3. Update this guide with new components/features
4. Test on both Chrome and Firefox
5. Ensure mobile responsiveness
6. Update translation keys for both TR and EN

---

**Questions?** Check the [main README](../../README.md) or open an issue on GitHub.
