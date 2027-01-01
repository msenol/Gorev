package api

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/msenol/gorev/internal/api/middleware"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/daemon"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	ws "github.com/msenol/gorev/internal/websocket"
)

// APIServer represents the HTTP API server
type APIServer struct {
	app              *fiber.App
	port             string
	isYonetici       *gorev.IsYonetici     // Legacy single workspace manager (deprecated)
	workspaceManager *WorkspaceManager     // Multi-workspace manager
	wsHub            *ws.Hub               // WebSocket hub for real-time updates
	clientTracker    *daemon.ClientTracker // Active client tracking for smart shutdown
	version          string                // The version of the build, as gorev version prints it

	// globalHandlers runs the MCP tools on the workspace of the server itself, for a
	// request of the bridge which names no registered workspace. It is made when it
	// is first needed and closed with the server
	globalHandlers     *mcp.Handlers
	globalHandlersOnce sync.Once
}

// SetVersion names the version of the build in the answers of the server. A server
// that was told none answers "dev" where it names its version
func (s *APIServer) SetVersion(version string) {
	s.version = version
}

// buildVersion is the version of the build, "dev" when the server was told none
func (s *APIServer) buildVersion() string {
	if s.version == "" {
		return "dev"
	}
	return s.version
}

// NewAPIServer creates a new API server instance
func NewAPIServer(port string, isYonetici *gorev.IsYonetici) *APIServer {
	if port == "" {
		port = constants.DefaultAPIPort
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			// What the client got wrong is answered with the message of the
			// server, not as a failure of the server
			if gorev.IsInvalidInput(err) {
				code = fiber.StatusBadRequest
			} else if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		},
		DisableStartupMessage: false,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${method} ${path} - ${latency}\n",
	}))

	// CORS for localhost development only
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5000,http://localhost:5001,http://localhost:5002,http://localhost:5003", // Restrict to localhost only
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,X-Workspace-Id,X-Workspace-Path,X-Workspace-Name", // Add workspace headers
		AllowCredentials: false,
	}))

	// Create WebSocket hub
	wsHub := ws.NewHub()

	// Create workspace manager with hub reference
	workspaceManager := NewWorkspaceManager()
	workspaceManager.wsHub = wsHub

	server := &APIServer{
		app:              app,
		port:             port,
		isYonetici:       isYonetici,
		workspaceManager: workspaceManager,
		wsHub:            wsHub,
		clientTracker:    daemon.NewClientTracker(),
	}

	// Start WebSocket hub in background
	go wsHub.Run()

	// Workspace detection middleware (must be after CORS, before routes)
	app.Use(middleware.WorkspaceMiddleware(server.workspaceManager))

	// Setup routes
	server.setupRoutes()

	// Register WebSocket routes
	server.registerWebSocketRoutes()

	return server
}

// Global variable to track server start time
var serverStartTime = time.Now()

// App returns the underlying Fiber app instance
func (s *APIServer) App() *fiber.App {
	return s.app
}

// setupRoutes configures all API routes
func (s *APIServer) setupRoutes() {
	// Health check endpoint (for daemon detection, no /v1 prefix)
	// The answer names the process of the server, which is how a client makes sure
	// that the daemon it reached is the one its lock file names
	s.app.Get("/api/health", func(c *fiber.Ctx) error {
		uptime := time.Since(serverStartTime)
		return c.JSON(fiber.Map{
			"status":  "healthy",
			"version": s.buildVersion(),
			"pid":     os.Getpid(),
			"uptime":  uptime.Seconds(),
			"time":    time.Now().Unix(),
		})
	})

	api := s.app.Group("/api/v1")

	// Health check (legacy, v1 prefix)
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"pid":    os.Getpid(),
			"time":   time.Now().Unix(),
		})
	})

	// Task routes
	api.Get("/tasks", s.getTasks)
	api.Post("/tasks", s.createTask)
	api.Get("/tasks/:id", s.getTask)
	api.Put("/tasks/:id", s.updateTask)
	api.Delete("/tasks/:id", s.deleteTask)
	api.Post("/tasks/from-template", s.createTaskFromTemplate)

	// Project routes
	api.Get("/projects", s.getProjects)
	api.Post("/projects", s.createProject)
	api.Get("/projects/:id", s.getProject)
	api.Get("/projects/:id/tasks", s.getProjectTasks)
	api.Put("/projects/:id/activate", s.activateProject)

	// Template routes
	api.Get("/templates", s.getTemplates)
	api.Post("/template/init", s.initializeTemplates)

	// Summary routes
	api.Get("/summary", s.getSummary)

	// Language routes
	api.Get("/language", s.getLanguage)
	api.Post("/language", s.setLanguage)

	// Subtask routes
	api.Get("/tasks/:id/subtasks", s.getSubtasks)
	api.Post("/tasks/:id/subtasks", s.createSubtask)
	api.Put("/tasks/:id/parent", s.changeParent)
	api.Get("/tasks/:id/hierarchy", s.getHierarchy)

	// Dependency routes
	api.Get("/tasks/:id/dependencies", s.getDependencies)
	api.Post("/tasks/:id/dependencies", s.addDependency)
	api.Delete("/tasks/:id/dependencies/:dep_id", s.removeDependency)

	// Active project routes
	api.Get("/active-project", s.getActiveProject)

	// Workspace routes
	api.Post("/workspaces/register", s.registerWorkspaceHandler)
	api.Get("/workspaces", s.listWorkspacesHandler)
	api.Get("/workspaces/:id", s.getWorkspaceHandler)
	api.Delete("/workspaces/:id", s.unregisterWorkspaceHandler)
	api.Delete("/active-project", s.removeActiveProject)

	// Client management routes (for smart shutdown)
	api.Get("/daemon/clients/count", s.getActiveClientCountHandler)
	api.Post("/daemon/clients/register", s.registerClientHandler)
	api.Post("/daemon/clients/unregister", s.unregisterClientHandler)
	api.Post("/daemon/heartbeat", s.heartbeatHandler)

	// Export/Import routes
	api.Post("/export", s.exportData)
	api.Post("/import", s.importData)

	// The route of the MCP bridge: every call of the proxy comes here. The
	// wildcard takes a method with a slash in it, as `tools/list`
	api.Post("/mcp/*", s.handleMCPToolCall)

	// Note: Static web UI is served by ServeStaticFiles() called from main.go after server creation
}

// Start starts the API server. It listens on the address GOREV_API_HOST names,
// else on the loopback interface: the API has no login, so a server which was
// told nothing is reached from its own machine only
func (s *APIServer) Start() error {
	url := daemon.APIURL(s.port)
	log.Printf("🚀 API Server starting on port %s", s.port)
	log.Printf("📱 Web UI: %s", url)
	log.Printf("🔧 API: %s/api/v1", url)

	return s.app.Listen(daemon.APIAddress(s.port))
}

// StartAsync starts the API server in a goroutine
func (s *APIServer) StartAsync() {
	go func() {
		if err := s.Start(); err != nil {
			log.Printf("❌ API Server error: %v", err)
		}
	}()
}

// Shutdown gracefully stops the API server, then closes every workspace it holds,
// with the handlers of its tools and its database. A workspace closes the same way
// when it is unregistered while the server goes on
func (s *APIServer) Shutdown(ctx context.Context) error {
	log.Println("🔽 Shutting down API server...")
	err := s.app.ShutdownWithContext(ctx)
	err = errors.Join(err, s.workspaceManager.CloseAll())

	// The handlers of the server's own workspace, made for the requests of the
	// bridge which name no registered workspace. The once ran, or there was
	// nothing to make: the field is read after its write
	s.globalHandlersOnce.Do(func() {})
	if s.globalHandlers != nil {
		err = errors.Join(err, s.globalHandlers.Close())
	}
	return err
}

// globalMCPHandlers gives the handlers which run the MCP tools on the workspace of
// the server itself, for a request of the bridge which names no registered
// workspace. They are made when they are first needed: a server which gets no such
// request starts no file watcher
func (s *APIServer) globalMCPHandlers() *mcp.Handlers {
	s.globalHandlersOnce.Do(func() { s.globalHandlers = mcp.YeniHandlers(s.isYonetici) })
	return s.globalHandlers
}

// Handler methods

// taskQueryFilters maps each task filter to the query parameters it goes by
var taskQueryFilters = map[string][]string{
	"status":   {"status", "durum"},
	"priority": {"priority", "oncelik"},
	"proje_id": {"proje_id", "project_id"},
	"tag":      {"tag", "etiket"},
	"search":   {"search"},
	"sirala":   {"sirala"},
	"filtre":   {"filtre"},
}

// getTasks retrieves all tasks with optional filtering and paging
func (s *APIServer) getTasks(c *fiber.Ctx) error {
	filters := make(map[string]interface{})
	queryFilters(c, filters, taskQueryFilters)
	if c.QueryBool("tum_projeler") {
		filters["tum_projeler"] = true
	}

	// Call business logic with workspace context
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	gorevler, err := iy.GorevListele(ctx, filters)
	if err != nil {
		return fmt.Errorf("failed to list tasks with filters %v: %w", filters, err)
	}

	limit, offset := paging(c)
	page, total := paginate(gorevler, limit, offset)

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jsonList(page),
		"total":   total,
	})
}

// getTask retrieves a specific task by ID
func (s *APIServer) getTask(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Task ID is required")
	}

	// Get task details, named as every route names one, by a full or a short ID
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	task, err := gorevBul(ctx, iy, id)
	if err != nil {
		return err
	}

	// Load subtasks for the task
	subtasks, err := iy.AltGorevleriGetir(ctx, task.ID)
	if err == nil && len(subtasks) > 0 {
		task.Subtasks = subtasks
	}

	// Load the tasks that wait for this one (for VS Code extension task detail panel)
	baglantilari, err := iy.VeriYonetici().BaglantilariGorevlerleGetir(ctx, task.ID)
	if err == nil {
		bagimliliklar := make([]gorev.Bagimlilik, 0, len(baglantilari))
		for _, b := range baglantilari {
			// They are the targets of the links that have it as their source, when the
			// link holds them back: a relation holds nothing back
			if b.SourceID != task.ID || !b.BekletirMi() {
				continue
			}
			dep := gorev.Bagimlilik{
				KaynakID:    b.SourceID,
				HedefID:     b.TargetID,
				BaglantiTip: b.ConnectionType,
			}
			if b.Hedef != nil {
				dep.HedefBaslik = b.Hedef.Title
				dep.HedefDurum = b.Hedef.Status
			}
			bagimliliklar = append(bagimliliklar, dep)
		}
		if len(bagimliliklar) > 0 {
			task.Bagimliliklar = bagimliliklar
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    task,
	})
}

// createTask creates a new task using template (since direct creation is deprecated)
func (s *APIServer) createTask(c *fiber.Ctx) error {
	return fiber.NewError(fiber.StatusNotImplemented, "Direct task creation is deprecated. Use /tasks/from-template endpoint with a template.")
}

// updateTask updates an existing task
func (s *APIServer) updateTask(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Task ID is required")
	}

	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Handle task updates - use GorevGuncelle with params map and workspace context
	// Note: API accepts Turkish field names but DB columns are English since v0.17.0
	// Mapping: durum -> status, proje_id -> project_id, oncelik -> priority
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	vy := iy.VeriYonetici()

	// The task is named as every route names one, by a full or a short ID
	task, err := gorevBul(ctx, iy, id)
	if err != nil {
		return err
	}

	// Build update params with proper field name mapping. Each field goes by its
	// English name, or by the Turkish name older clients send.
	params := make(map[string]interface{})
	copyString(params, req, "status", "durum", "status")
	copyString(params, req, "project_id", "proje_id", "project_id")
	copyString(params, req, "priority", "oncelik", "priority")
	copyString(params, req, "title", "baslik", "title")
	copyString(params, req, "description", "aciklama", "description")

	// The due date is a date; an empty one clears it
	if dueDate, ok := stringField(req, "due_date", "son_tarih"); ok {
		tarih, err := parseDueDate(dueDate)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("due_date must be a date in the form %s", constants.DateFormatISO))
		}
		if tarih == nil {
			params["due_date"] = nil
		} else {
			params["due_date"] = *tarih
		}
	}

	if len(params) > 0 {
		// A change of status takes the rules of the business layer here, as it does in a
		// tool of the MCP server: a task does not start while it waits for a task which is
		// not completed, and does not complete over a subtask which is not
		if err := iy.GorevGuncelle(ctx, task, params); err != nil {
			return fmt.Errorf("failed to update task %s: %w", id, err)
		}
	}

	// The tags named by the request replace the tags of the task
	if tags, ok := tagNames(req, "tags", "etiketler"); ok {
		etiketler, err := vy.EtiketleriGetirVeyaOlustur(ctx, tags)
		if err != nil {
			return fmt.Errorf("failed to prepare the tags of task %s: %w", id, err)
		}
		if err := vy.GorevEtiketleriniAyarla(ctx, task.ID, etiketler); err != nil {
			return fmt.Errorf("failed to set the tags of task %s: %w", id, err)
		}
	}

	// Get updated task
	gorev, err := vy.GorevGetir(ctx, task.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("failed to get updated task with ID %s: %v", id, err))
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    gorev,
		"message": "Task updated successfully",
	})
}

// deleteTask deletes a task
func (s *APIServer) deleteTask(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Task ID is required")
	}

	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	task, err := gorevBul(ctx, iy, id)
	if err != nil {
		return err
	}
	// A task is not deleted under its subtasks, as a tool of the MCP server refuses to: a
	// subtask would keep the ID of a parent which is gone, and no list would show it
	if err := iy.GorevSil(ctx, task.ID); err != nil {
		return fmt.Errorf("failed to delete task with ID %s: %w", id, err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Task deleted successfully",
	})
}

// createTaskFromTemplate creates a task from a template
func (s *APIServer) createTaskFromTemplate(c *fiber.Ctx) error {
	var req struct {
		TemplateID string            `json:"template_id"`
		ProjeID    string            `json:"proje_id"`
		ProjectID  string            `json:"project_id"`
		Degerler   map[string]string `json:"degerler"`
		Values     map[string]string `json:"values"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if req.TemplateID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Template ID is required")
	}

	// The template values go by "degerler", or by "values" as the Web UI sends them
	degerler := req.Degerler
	if degerler == nil {
		degerler = req.Values
	}

	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	vy := iy.VeriYonetici()

	// The template goes by its ID or by its alias
	if _, err := vy.TemplateIDVeyaAliasIleGetir(ctx, req.TemplateID); err != nil {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("template %s not found", req.TemplateID))
	}
	// The rules of the fields of the template hold in the data layer, the same for a tool
	// of the MCP server; a value which breaks one is answered with 400

	// A project named by the request receives the task. Without one the task goes to
	// the active project, which the Web UI has no way of setting.
	projeID := req.ProjeID
	if projeID == "" {
		projeID = req.ProjectID
	}
	if projeID != "" {
		if _, err := iy.ProjeGetir(ctx, projeID); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("project %s does not exist", projeID))
		}
		if degerler == nil {
			degerler = make(map[string]string)
		}
		degerler["project_id"] = projeID
	} else if aktifProje, err := iy.AktifProjeGetir(ctx); err != nil || aktifProje == nil {
		return fiber.NewError(fiber.StatusBadRequest, "no project is active: activate a project or name one with proje_id")
	}

	// Create task from template using business logic with workspace context
	gorev, err := iy.TemplatedenGorevOlustur(ctx, req.TemplateID, degerler)
	if err != nil {
		return fmt.Errorf("failed to create task from template %s: %w", req.TemplateID, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    gorev,
		"message": "Task created from template successfully",
	})
}

// workspaceOf gives the manager of the workspace a request answers for: the one the
// request names, else the one of the directory the server was started in. A daemon
// is started in no such directory: a request of it which names no registered
// workspace is answered with the mistake of the request, in the language of the
// request, in place of a manager which is not there
func (s *APIServer) workspaceOf(c *fiber.Ctx) (*gorev.IsYonetici, error) {
	if iy, ok := middleware.GetIsYonetici(c).(*gorev.IsYonetici); ok {
		return iy, nil
	}
	if s.onADaemon() {
		return nil, s.noWorkspace(c)
	}
	return s.isYonetici, nil
}

// onADaemon says whether the server runs as a daemon: it was started in no directory
// of a workspace, so it has no workspace of its own
func (s *APIServer) onADaemon() bool {
	return s.isYonetici == nil
}

// noWorkspace is the answer to a request which names no registered workspace, on a
// server which has no workspace of a directory of its own: the request names none,
// or one which is not registered
func (s *APIServer) noWorkspace(c *fiber.Ctx) *fiber.Error {
	lang := i18n.FromContext(s.getContextFromRequest(c))
	if id := middleware.GetWorkspaceID(c); id != "" {
		return fiber.NewError(fiber.StatusNotFound, i18n.TWithLang(lang, "error.workspaceNotFound", map[string]interface{}{"ID": id}))
	}
	return fiber.NewError(fiber.StatusBadRequest, i18n.TWithLang(lang, "error.workspaceRequired"))
}

// getContextFromRequest stores the language of the request in the context when the
// Accept-Language header names a supported one. Without it the context carries no
// language, and i18n.FromContext answers with the language of the process.
func (s *APIServer) getContextFromRequest(c *fiber.Ctx) context.Context {
	lang := c.Get("Accept-Language")
	// Simple language code extraction (take first 2 chars)
	if len(lang) >= 2 {
		lang = lang[:2]
	}
	if lang == "tr" || lang == "en" {
		return i18n.WithLanguage(c.UserContext(), lang)
	}
	return c.UserContext()
}

// getProjects retrieves all projects
func (s *APIServer) getProjects(c *fiber.Ctx) error {
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)

	projeler, err := iy.ProjeListele(ctx)
	if err != nil {
		return fmt.Errorf("failed to list projects: %w", err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jsonList(projeler),
		"total":   len(projeler),
	})
}

// getProject retrieves a specific project by ID
func (s *APIServer) getProject(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Project ID is required")
	}

	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	proje, err := iy.ProjeGetir(ctx, id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("failed to get project with ID %s: %v", id, err))
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    proje,
	})
}

// createProject creates a new project
func (s *APIServer) createProject(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// The project name and definition go by their English names, or by the Turkish
	// names older clients send
	name, _ := stringField(req, "isim", "name")
	definition, _ := stringField(req, "tanim", "definition")
	if name == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Project name is required")
	}

	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)

	// Create project using business logic
	proje, err := iy.ProjeOlustur(ctx, name, definition)
	if err != nil {
		return fmt.Errorf("failed to create project '%s': %w", name, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    proje,
		"message": "Project created successfully",
	})
}

// getProjectTasks retrieves all tasks for a specific project
func (s *APIServer) getProjectTasks(c *fiber.Ctx) error {
	projeID := c.Params("id")
	if projeID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Project ID is required")
	}

	// The project filter narrows the tasks to this project
	filters := map[string]interface{}{
		"proje_id": projeID,
	}

	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	gorevler, err := iy.GorevListele(ctx, filters)
	if err != nil {
		return fmt.Errorf("failed to list tasks for project %s: %w", projeID, err)
	}

	limit, offset := paging(c)
	page, total := paginate(gorevler, limit, offset)

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jsonList(page),
		"total":   total,
	})
}

// activateProject activates a project
func (s *APIServer) activateProject(c *fiber.Ctx) error {
	projeID := c.Params("id")
	if projeID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Project ID is required")
	}

	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	if err := projectNotFound(ctx, iy, projeID); err != nil {
		return err
	}
	if err := iy.AktifProjeAyarla(ctx, projeID); err != nil {
		return fmt.Errorf("failed to activate project with ID %s: %w", projeID, err)
	}

	// Return updated project
	proje, err := iy.ProjeGetir(ctx, projeID)
	if err != nil {
		return fmt.Errorf("failed to get activated project with ID %s: %w", projeID, err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    proje,
		"message": "Project activated successfully",
	})
}

// getTemplates retrieves all templates with optional category filtering
func (s *APIServer) getTemplates(c *fiber.Ctx) error {
	kategori := c.Query("kategori")

	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	templateler, err := iy.TemplateListele(ctx, kategori)
	if err != nil {
		return fmt.Errorf("failed to list templates with category '%s': %w", kategori, err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jsonList(templateler),
		"total":   len(templateler),
	})
}

// initializeTemplates creates default templates (TR/EN pairs) in the database
func (s *APIServer) initializeTemplates(c *fiber.Ctx) error {
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)

	// Call the business logic to initialize templates
	if err := iy.VeriYonetici().VarsayilanTemplateleriOlustur(ctx); err != nil {
		return fmt.Errorf("failed to initialize templates: %w", err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Default templates initialized successfully",
	})
}

// getSummary retrieves system-wide summary statistics
func (s *APIServer) getSummary(c *fiber.Ctx) error {
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)

	// Get the tasks of the workspace: a plain read, filtered here, so the summary
	// pays no subtask or link enrichment per task; the uncompleted link count of
	// every task is read in one query
	allTasks, err := iy.VeriYonetici().GorevleriGetir(ctx, "", "", "")
	if err != nil {
		return fmt.Errorf("failed to get tasks: %w", err)
	}
	if workspaceID := iy.GetWorkspaceID(); workspaceID != "" {
		allTasks = slices.DeleteFunc(allTasks, func(task *gorev.Gorev) bool {
			return task.WorkspaceID != workspaceID
		})
	}
	if len(allTasks) > 0 {
		ids := make([]string, len(allTasks))
		for i, task := range allTasks {
			ids[i] = task.ID
		}
		sayilar, _ := iy.VeriYonetici().BulkTamamlanmamiaBagimlilikSayilariGetir(ids)
		for _, task := range allTasks {
			task.UncompletedDependencyCount = sayilar[task.ID]
		}
	}

	// Get the projects of the workspace
	projects, err := iy.ProjeListele(ctx)
	if err != nil {
		return fmt.Errorf("failed to get projects: %w", err)
	}

	// Get the templates the workspace may use
	templates, err := iy.TemplateListele(ctx, "")
	if err != nil {
		return fmt.Errorf("failed to get templates: %w", err)
	}

	// Get the active project of the workspace
	activeProject, _ := iy.AktifProjeGetir(ctx)

	// Calculate statistics
	statusCounts := map[string]int{
		"pending":     0,
		"in_progress": 0,
		"completed":   0,
	}
	priorityCounts := map[string]int{
		"high":   0,
		"medium": 0,
		"low":    0,
	}

	var overdueTasks []*gorev.Gorev
	var dueTodayTasks []*gorev.Gorev
	var dueThisWeekTasks []*gorev.Gorev
	var highPriorityTasks []*gorev.Gorev
	var blockedTasks []*gorev.Gorev
	var recentTasks []*gorev.Gorev

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekEnd := today.AddDate(0, 0, 7)

	for _, task := range allTasks {
		// Status counts
		switch task.Status {
		case "pending", "beklemede":
			statusCounts["pending"]++
		case "in_progress", "devam_ediyor":
			statusCounts["in_progress"]++
		case "completed", "tamamlandi":
			statusCounts["completed"]++
		}

		// Priority counts
		switch task.Priority {
		case "high", "yuksek":
			priorityCounts["high"]++
			if task.Status != "completed" && task.Status != "tamamlandi" {
				highPriorityTasks = append(highPriorityTasks, task)
			}
		case "medium", "orta":
			priorityCounts["medium"]++
		case "low", "dusuk":
			priorityCounts["low"]++
		}

		// Due date analysis
		if task.DueDate != nil && task.Status != "completed" && task.Status != "tamamlandi" {
			dueDate := *task.DueDate
			if dueDate.Before(today) {
				overdueTasks = append(overdueTasks, task)
			} else if dueDate.Before(today.AddDate(0, 0, 1)) {
				dueTodayTasks = append(dueTodayTasks, task)
			} else if dueDate.Before(weekEnd) {
				dueThisWeekTasks = append(dueThisWeekTasks, task)
			}
		}

		// Blocked tasks (has uncompleted dependencies)
		if task.UncompletedDependencyCount > 0 {
			blockedTasks = append(blockedTasks, task)
		}

		// Recent tasks (last 5 updated)
		if len(recentTasks) < 5 {
			recentTasks = append(recentTasks, task)
		}
	}

	// Limit lists to reasonable size
	if len(highPriorityTasks) > 5 {
		highPriorityTasks = highPriorityTasks[:5]
	}
	if len(overdueTasks) > 5 {
		overdueTasks = overdueTasks[:5]
	}
	if len(blockedTasks) > 5 {
		blockedTasks = blockedTasks[:5]
	}

	// Calculate completion rate
	totalTasks := len(allTasks)
	completedTasks := statusCounts["completed"]
	completionRate := 0.0
	if totalTasks > 0 {
		completionRate = float64(completedTasks) / float64(totalTasks) * 100
	}

	// Build response
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"total_tasks":     totalTasks,
			"total_projects":  len(projects),
			"total_templates": len(templates),
			"active_project":  activeProject,
			"status_counts": fiber.Map{
				"pending":     statusCounts["pending"],
				"in_progress": statusCounts["in_progress"],
				"completed":   statusCounts["completed"],
			},
			"priority_counts": fiber.Map{
				"high":   priorityCounts["high"],
				"medium": priorityCounts["medium"],
				"low":    priorityCounts["low"],
			},
			"due_date_summary": fiber.Map{
				"overdue":       len(overdueTasks),
				"due_today":     len(dueTodayTasks),
				"due_this_week": len(dueThisWeekTasks),
			},
			"completion_rate":     completionRate,
			"high_priority_tasks": highPriorityTasks,
			"overdue_tasks":       overdueTasks,
			"blocked_tasks":       blockedTasks,
			"recent_tasks":        recentTasks,
		},
	})
}

// getLanguage retrieves the current language setting
func (s *APIServer) getLanguage(c *fiber.Ctx) error {
	currentLang := i18n.GetCurrentLanguage()
	return c.JSON(fiber.Map{
		"success":  true,
		"language": currentLang,
	})
}

// setLanguage changes the current language setting
func (s *APIServer) setLanguage(c *fiber.Ctx) error {
	type LanguageRequest struct {
		Language string `json:"language"`
	}

	var req LanguageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// The bundles name the languages the process can answer in
	if !i18n.IsSupported(req.Language) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fmt.Sprintf("Language must be one of '%s'", strings.Join(i18n.SupportedLanguages(), "', '")),
		})
	}

	// Set the language
	if err := i18n.SetLanguage(req.Language); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fmt.Sprintf("Failed to set language: %v", err),
		})
	}

	log.Printf("🌍 Language changed to: %s", req.Language)

	return c.JSON(fiber.Map{
		"success":  true,
		"language": req.Language,
		"message":  fmt.Sprintf("Language changed to %s", req.Language),
	})
}

// getSubtasks retrieves all subtasks for a parent task
func (s *APIServer) getSubtasks(c *fiber.Ctx) error {
	parentID := c.Params("id")
	if parentID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Parent task ID is required")
	}

	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)

	// The parent is named as every route names one, by a full or a short ID
	parent, err := gorevBul(ctx, iy, parentID)
	if err != nil {
		return err
	}

	subtasks, err := iy.AltGorevleriGetir(ctx, parent.ID)
	if err != nil {
		return fmt.Errorf("failed to get subtasks: %w", err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    jsonList(subtasks),
		"total":   len(subtasks),
	})
}

// createSubtask creates a subtask under a parent task
func (s *APIServer) createSubtask(c *fiber.Ctx) error {
	parentID := c.Params("id")
	if parentID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Parent task ID is required")
	}

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Priority    string `json:"priority"`
		DueDate     string `json:"due_date"`
		Tags        string `json:"etiketler"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if req.Title == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Title is required")
	}

	// The tags are given as a comma separated list
	etiketler := splitTags(req.Tags)

	// Create subtask using business logic with workspace context
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	parent, err := gorevBul(ctx, iy, parentID)
	if err != nil {
		return err
	}
	gorev, err := iy.AltGorevOlustur(ctx, parent.ID, req.Title, req.Description, req.Priority, req.DueDate, etiketler)
	if err != nil {
		return fmt.Errorf("failed to create subtask under parent %s: %w", parentID, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    gorev,
		"message": "Subtask created successfully",
	})
}

// changeParent changes the parent of a task
func (s *APIServer) changeParent(c *fiber.Ctx) error {
	taskID := c.Params("id")
	if taskID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Task ID is required")
	}

	var req struct {
		NewParentID string `json:"new_parent_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Change parent using business logic with workspace context. The task and its new
	// parent are named as every route names one, by a full or a short ID
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	task, err := gorevBul(ctx, iy, taskID)
	if err != nil {
		return err
	}
	// The new parent is named as every route names one too
	if req.NewParentID != "" {
		parent, err := gorevBul(ctx, iy, req.NewParentID)
		if err != nil {
			return err
		}
		req.NewParentID = parent.ID
	}
	if err := iy.GorevUstDegistir(ctx, task.ID, req.NewParentID); err != nil {
		return fmt.Errorf("failed to change parent for task %s: %w", taskID, err)
	}

	// Get updated task
	gorev, err := iy.GorevGetir(ctx, task.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("failed to get updated task with ID %s: %v", taskID, err))
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    gorev,
		"message": "Parent changed successfully",
	})
}

// getHierarchy retrieves the full hierarchy of a task
func (s *APIServer) getHierarchy(c *fiber.Ctx) error {
	taskID := c.Params("id")
	if taskID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Task ID is required")
	}

	// Get hierarchy using business logic with workspace context
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	task, err := gorevBul(ctx, iy, taskID)
	if err != nil {
		return err
	}
	hierarchy, err := iy.GorevHiyerarsiGetir(ctx, task.ID)
	if err != nil {
		return fmt.Errorf("failed to get hierarchy for task %s: %w", taskID, err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    hierarchy,
	})
}

// getDependencies retrieves all dependencies for a task
func (s *APIServer) getDependencies(c *fiber.Ctx) error {
	taskID := c.Params("id")
	if taskID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Task ID is required")
	}

	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)

	// The task is named as every route names one, by a full or a short ID
	task, err := gorevBul(ctx, iy, taskID)
	if err != nil {
		return err
	}

	// Get all connections for this task, with the tasks at their ends
	baglantilari, err := iy.VeriYonetici().BaglantilariGorevlerleGetir(ctx, task.ID)
	if err != nil {
		return fmt.Errorf("failed to get dependencies for task %s: %w", task.ID, err)
	}

	// Build dependency list with task details
	type DependencyInfo struct {
		SourceID       string `json:"source_id"`
		TargetID       string `json:"target_id"`
		ConnectionType string `json:"connection_type"`
		SourceTitle    string `json:"source_title,omitempty"`
		SourceStatus   string `json:"source_status,omitempty"`
		TargetTitle    string `json:"target_title,omitempty"`
		TargetStatus   string `json:"target_status,omitempty"`
	}

	dependencies := make([]DependencyInfo, 0)
	for _, b := range baglantilari {
		dep := DependencyInfo{
			SourceID:       b.SourceID,
			TargetID:       b.TargetID,
			ConnectionType: b.ConnectionType,
		}

		if b.Kaynak != nil {
			dep.SourceTitle = b.Kaynak.Title
			dep.SourceStatus = b.Kaynak.Status
		}
		if b.Hedef != nil {
			dep.TargetTitle = b.Hedef.Title
			dep.TargetStatus = b.Hedef.Status
		}

		dependencies = append(dependencies, dep)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    dependencies,
	})
}

// addDependency adds a dependency between tasks
func (s *APIServer) addDependency(c *fiber.Ctx) error {
	hedefID := c.Params("id")
	if hedefID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Target task ID is required")
	}

	var req struct {
		KaynakID     string `json:"kaynak_id"`
		BaglantiTipi string `json:"baglanti_tipi"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if req.KaynakID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "kaynak_id is required")
	}
	if req.BaglantiTipi == "" {
		req.BaglantiTipi = constants.DependencyTypeDependsOn
	}

	// Add dependency using business logic with workspace context
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	// Both ends of the dependency have to exist, each named as every route names a
	// task, by a full or a short ID
	hedef, err := gorevBul(ctx, iy, hedefID)
	if err != nil {
		return err
	}
	kaynak, err := gorevBul(ctx, iy, req.KaynakID)
	if err != nil {
		return err
	}
	// A task that would wait for itself, or for a task that waits for it, and a type of
	// link the server does not know are the mistake of the caller: the error handler
	// answers it with 400 and its message
	if _, err := iy.GorevBagimlilikEkle(ctx, kaynak.ID, hedef.ID, req.BaglantiTipi); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Dependency added successfully",
	})
}

// removeDependency removes a dependency between tasks
func (s *APIServer) removeDependency(c *fiber.Ctx) error {
	hedefID := c.Params("id")
	kaynakID := c.Params("dep_id")

	if hedefID == "" || kaynakID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Both task IDs are required")
	}

	// Remove dependency using VeriYonetici with workspace context. Both tasks are
	// named as every route names one, by a full or a short ID
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	hedef, err := gorevBul(ctx, iy, hedefID)
	if err != nil {
		return err
	}
	kaynak, err := gorevBul(ctx, iy, kaynakID)
	if err != nil {
		return err
	}
	if err := dependencyNotFound(ctx, iy.VeriYonetici(), hedef.ID, kaynak.ID); err != nil {
		return err
	}
	err = iy.VeriYonetici().BaglantiSil(ctx, kaynak.ID, hedef.ID)
	if err != nil {
		return fmt.Errorf("failed to remove dependency: %w", err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Dependency removed successfully",
	})
}

// getActiveProject retrieves the currently active project
func (s *APIServer) getActiveProject(c *fiber.Ctx) error {
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	proje, err := iy.AktifProjeGetir(ctx)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("failed to get active project: %v", err))
	}

	if proje == nil {
		return c.JSON(fiber.Map{
			"success": true,
			"data":    nil,
			"message": "No active project set",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    proje,
	})
}

// removeActiveProject removes the active project setting
func (s *APIServer) removeActiveProject(c *fiber.Ctx) error {
	iy, err := s.workspaceOf(c)
	if err != nil {
		return err
	}
	ctx := s.getContextFromRequest(c)
	if err := iy.AktifProjeKaldir(ctx); err != nil {
		return fmt.Errorf("failed to remove active project: %w", err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Active project removed successfully",
	})
}

// getActiveClientCountHandler returns the number of active clients
func (s *APIServer) getActiveClientCountHandler(c *fiber.Ctx) error {
	count := s.clientTracker.GetActiveClientCount()
	return c.JSON(fiber.Map{
		"success":      true,
		"client_count": count,
	})
}

// registerClientHandler registers a new client connection
func (s *APIServer) registerClientHandler(c *fiber.Ctx) error {
	var req struct {
		ClientID    string `json:"client_id"`
		ClientType  string `json:"client_type"`
		WorkspaceID string `json:"workspace_id"`
		TTL         int    `json:"ttl_seconds"`
	}

	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if req.ClientID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "client_id is required")
	}

	if req.ClientType == "" {
		req.ClientType = "unknown"
	}

	if req.TTL <= 0 {
		req.TTL = 300 // Default 5 minutes
	}

	client := &daemon.ClientInfo{
		ClientID:     req.ClientID,
		ClientType:   req.ClientType,
		WorkspaceID:  req.WorkspaceID,
		ConnectedAt:  time.Now(),
		LastActivity: time.Now(),
		ExpiresAt:    time.Now().Add(time.Duration(req.TTL) * time.Second),
	}

	s.clientTracker.RegisterClient(client)

	log.Printf("[ClientTracker] Client registered: %s (%s)", req.ClientID, req.ClientType)

	return c.JSON(fiber.Map{
		"success":    true,
		"client_id":  req.ClientID,
		"expires_at": client.ExpiresAt.Unix(),
	})
}

// unregisterClientHandler removes a client connection
func (s *APIServer) unregisterClientHandler(c *fiber.Ctx) error {
	var req struct {
		ClientID string `json:"client_id"`
	}

	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if req.ClientID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "client_id is required")
	}

	s.clientTracker.UnregisterClient(req.ClientID)

	log.Printf("[ClientTracker] Client unregistered: %s", req.ClientID)

	return c.JSON(fiber.Map{
		"success":   true,
		"client_id": req.ClientID,
	})
}

// heartbeatHandler updates client activity to extend TTL
func (s *APIServer) heartbeatHandler(c *fiber.Ctx) error {
	var req struct {
		ClientID string `json:"client_id"`
		TTL      int    `json:"ttl_seconds"`
	}

	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if req.ClientID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "client_id is required")
	}

	if req.TTL <= 0 {
		req.TTL = 300
	}

	s.clientTracker.UpdateActivity(req.ClientID, time.Duration(req.TTL)*time.Second)

	return c.JSON(fiber.Map{
		"success":   true,
		"client_id": req.ClientID,
	})
}
