package api

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/msenol/gorev/internal/config"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	ws "github.com/msenol/gorev/internal/websocket"
)

// WorkspaceManager manages multiple workspace contexts with their database connections
type WorkspaceManager struct {
	workspaces          map[string]*WorkspaceContext // Keyed by workspace ID
	migrationsFS        fs.FS                        // Embedded migrations filesystem (optional)
	wsHub               *ws.Hub                      // WebSocket hub for real-time updates
	centralizedDB       *gorev.VeriYonetici          // Shared DB for centralized mode
	centralizedDBInitMu sync.Once                    // Ensures centralized DB is initialized once
	mu                  sync.RWMutex
}

// NewWorkspaceManager creates a new workspace manager
func NewWorkspaceManager() *WorkspaceManager {
	return &WorkspaceManager{
		workspaces: make(map[string]*WorkspaceContext),
	}
}

// SetMigrationsFS sets the embedded migrations filesystem for database initialization
func (wm *WorkspaceManager) SetMigrationsFS(migrationsFS fs.FS) {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	wm.migrationsFS = migrationsFS
}

// initCentralizedDB initializes the shared database for centralized mode
func (wm *WorkspaceManager) initCentralizedDB() error {
	var initErr error
	wm.centralizedDBInitMu.Do(func() {
		cfg := config.GetGlobalConfig()
		dbPath := cfg.CentralizedDBPath
		if dbPath == "" {
			dbPath = "/data/gorev.db"
		}

		// Ensure parent directory exists
		if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
			initErr = fmt.Errorf("failed to create centralized DB directory: %w", err)
			return
		}

		// Create event emitter
		var eventEmitter ws.EventEmitter
		if wm.wsHub != nil {
			eventEmitter = ws.NewHubEventEmitter(wm.wsHub)
		} else {
			eventEmitter = ws.NewNoOpEventEmitter()
		}

		// Initialize the centralized database
		var err error
		if wm.migrationsFS != nil {
			wm.centralizedDB, err = gorev.YeniVeriYoneticiWithEmbeddedMigrationsAndEventEmitter(
				dbPath, wm.migrationsFS, eventEmitter, "centralized",
			)
		} else {
			migrationsPath := findMigrationsPath()
			if migrationsPath == "" {
				migrationsPath = "embedded://migrations"
			}
			wm.centralizedDB, err = gorev.YeniVeriYoneticiWithEventEmitter(
				dbPath, migrationsPath, eventEmitter, "centralized",
			)
		}
		if err != nil {
			initErr = fmt.Errorf("failed to initialize centralized database: %w", err)
		}
	})
	return initErr
}

// RegisterWorkspaceByID registers a workspace by ID only (for centralized mode)
// This is used when no local path is available (Docker, remote)
func (wm *WorkspaceManager) RegisterWorkspaceByID(ctx context.Context, workspaceID string, name string) (*WorkspaceContext, error) {
	if !config.IsCentralizedMode() {
		return nil, fmt.Errorf("RegisterWorkspaceByID is only available in centralized mode")
	}

	// Initialize centralized DB if not already done
	if err := wm.initCentralizedDB(); err != nil {
		return nil, err
	}

	wm.mu.Lock()
	defer wm.mu.Unlock()

	// Check if workspace already registered
	if ws, exists := wm.workspaces[workspaceID]; exists {
		ws.Touch()
		return ws, nil
	}

	// Set default name if not provided
	if name == "" {
		name = workspaceID
	}

	// Create event emitter for this workspace
	var eventEmitter ws.EventEmitter
	if wm.wsHub != nil {
		eventEmitter = ws.NewHubEventEmitter(wm.wsHub)
	} else {
		eventEmitter = ws.NewNoOpEventEmitter()
	}

	// Create IsYonetici with the shared centralized DB
	// The workspace_id filtering will be done at query level
	isYonetici := gorev.YeniIsYoneticiWithWorkspaceID(wm.centralizedDB, workspaceID)

	// Get task count for this workspace
	taskCount, _ := wm.getTaskCount(isYonetici)

	// Create workspace context
	workspace := &WorkspaceContext{
		ID:           workspaceID,
		Name:         name,
		Path:         "", // No local path in centralized mode
		DatabasePath: config.GetGlobalConfig().CentralizedDBPath,
		VeriYonetici: wm.centralizedDB, // Shared DB
		IsYonetici:   isYonetici,
		EventEmitter: eventEmitter,
		CreatedAt:    time.Now(),
		lastAccessed: time.Now(),
		taskCount:    taskCount,
	}

	wm.workspaces[workspaceID] = workspace
	return workspace, nil
}

// RegisterWorkspace registers a new workspace or returns existing one
func (wm *WorkspaceManager) RegisterWorkspace(ctx context.Context, path string, name string) (*WorkspaceContext, error) {
	// Clean and validate path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.invalidWorkspacePath", map[string]interface{}{"Error": err}))
	}

	// Check if path exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.workspacePathNotExist", map[string]interface{}{"Path": absPath}))
	}

	// Generate workspace ID from path
	workspaceID := generateWorkspaceID(absPath)

	wm.mu.Lock()
	defer wm.mu.Unlock()

	// Check if workspace already registered
	if ws, exists := wm.workspaces[workspaceID]; exists {
		// Update last accessed time
		ws.Touch()
		return ws, nil
	}

	// Set default name if not provided
	if name == "" {
		name = filepath.Base(absPath)
	}

	// Determine database path (prefer workspace-local .gorev folder)
	dbPath := filepath.Join(absPath, ".gorev", "gorev.db")

	// Ensure .gorev directory exists
	gorevDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(gorevDir, 0755); err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.gorevDirCreateFailed", map[string]interface{}{"Error": err}))
	}

	// Create event emitter for real-time updates BEFORE initializing database
	var eventEmitter ws.EventEmitter
	if wm.wsHub != nil {
		eventEmitter = ws.NewHubEventEmitter(wm.wsHub)
	} else {
		// Fallback to no-op emitter if hub not available
		eventEmitter = ws.NewNoOpEventEmitter()
	}

	// Initialize database manager with event emitter
	var veriYonetici *gorev.VeriYonetici
	// Already holding write lock, no need for read lock
	migrationsFS := wm.migrationsFS

	if migrationsFS != nil {
		// Use embedded migrations if available with event emitter
		veriYonetici, err = gorev.YeniVeriYoneticiWithEmbeddedMigrationsAndEventEmitter(dbPath, migrationsFS, eventEmitter, workspaceID)
	} else {
		// Fallback to filesystem migrations (for tests and backwards compatibility)
		// Search for migrations in standard locations
		migrationsPath := findMigrationsPath()
		if migrationsPath == "" {
			// Use embedded path as last resort (will use embedded FS if available in binary)
			migrationsPath = "embedded://migrations"
		}
		veriYonetici, err = gorev.YeniVeriYoneticiWithEventEmitter(dbPath, migrationsPath, eventEmitter, workspaceID)
	}

	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.workspaceDbInitFailed", map[string]interface{}{"Name": name, "Error": err}))
	}

	// Initialize business logic manager
	isYonetici := gorev.YeniIsYonetici(veriYonetici)

	// Get task count
	taskCount, _ := wm.getTaskCount(isYonetici)

	// Create workspace context (eventEmitter already created above)
	workspace := &WorkspaceContext{
		ID:           workspaceID,
		Name:         name,
		Path:         absPath,
		DatabasePath: dbPath,
		VeriYonetici: veriYonetici,
		IsYonetici:   isYonetici,
		EventEmitter: eventEmitter,
		CreatedAt:    time.Now(),
		lastAccessed: time.Now(),
		taskCount:    taskCount,
	}

	wm.workspaces[workspaceID] = workspace
	return workspace, nil
}

// GetWorkspace retrieves a workspace by ID
// Returns any to satisfy middleware.WorkspaceGetter interface
func (wm *WorkspaceManager) GetWorkspace(ctx context.Context, workspaceID string) (any, error) {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	workspace, exists := wm.workspaces[workspaceID]
	if !exists {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.workspaceNotFound", map[string]interface{}{"ID": workspaceID}))
	}

	// Update last accessed time
	workspace.Touch()
	return workspace, nil
}

// GetWorkspaceContext retrieves a workspace by ID and returns the concrete type
// Use this when you need the full WorkspaceContext struct
func (wm *WorkspaceManager) GetWorkspaceContext(ctx context.Context, workspaceID string) (*WorkspaceContext, error) {
	workspace, err := wm.GetWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if ws, ok := workspace.(*WorkspaceContext); ok {
		return ws, nil
	}
	return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.unexpectedWorkspaceType"))
}

// ListWorkspaces returns all registered workspaces
func (wm *WorkspaceManager) ListWorkspaces() []*WorkspaceContext {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	workspaces := make([]*WorkspaceContext, 0, len(wm.workspaces))
	for _, ws := range wm.workspaces {
		workspaces = append(workspaces, ws)
	}

	// Map order is random: list workspaces in registration order so that callers,
	// including the /api/workspaces response, get a stable result
	sort.Slice(workspaces, func(i, j int) bool {
		if workspaces[i].CreatedAt.Equal(workspaces[j].CreatedAt) {
			return workspaces[i].ID < workspaces[j].ID
		}
		return workspaces[i].CreatedAt.Before(workspaces[j].CreatedAt)
	})

	return workspaces
}

// UnregisterWorkspace removes a workspace and closes its database connection
func (wm *WorkspaceManager) UnregisterWorkspace(ctx context.Context, workspaceID string) error {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	workspace, exists := wm.workspaces[workspaceID]
	if !exists {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.workspaceNotFound", map[string]interface{}{"ID": workspaceID}))
	}

	// Close database connection
	if workspace.VeriYonetici != nil {
		if err := workspace.VeriYonetici.Kapat(); err != nil {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.dbCloseFailed", map[string]interface{}{"Error": err}))
		}
	}

	delete(wm.workspaces, workspaceID)
	return nil
}

// UpdateTaskCount updates the cached task count for a workspace
func (wm *WorkspaceManager) UpdateTaskCount(ctx context.Context, workspaceID string) error {
	workspace, err := wm.GetWorkspaceContext(ctx, workspaceID)
	if err != nil {
		return err
	}

	taskCount, err := wm.getTaskCount(workspace.IsYonetici)
	if err != nil {
		return err
	}

	workspace.SetTaskCount(taskCount)

	return nil
}

// Cleanup removes workspaces that haven't been accessed recently
func (wm *WorkspaceManager) Cleanup(maxAge time.Duration) error {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	now := time.Now()
	for id, ws := range wm.workspaces {
		if now.Sub(ws.LastAccessed()) > maxAge {
			// Close database connection
			if ws.VeriYonetici != nil {
				_ = ws.VeriYonetici.Kapat()
			}
			delete(wm.workspaces, id)
		}
	}

	return nil
}

// CloseAll closes all workspace database connections
func (wm *WorkspaceManager) CloseAll() error {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	var closeErrors []error
	for id, ws := range wm.workspaces {
		if ws.VeriYonetici != nil {
			if err := ws.VeriYonetici.Kapat(); err != nil {
				closeErrors = append(closeErrors, errors.New(i18n.T("error.workspaceCloseFailed", map[string]interface{}{"ID": id, "Error": err})))
			}
		}
	}

	// Clear workspace map
	wm.workspaces = make(map[string]*WorkspaceContext)

	if len(closeErrors) > 0 {
		return errors.New(i18n.T("error.workspacesCloseFailed", map[string]interface{}{"Errors": closeErrors}))
	}

	return nil
}

// Helper functions

// generateWorkspaceID generates a unique ID for a workspace based on its path
func generateWorkspaceID(path string) string {
	// Use SHA256 hash of absolute path for consistent IDs
	hash := sha256.Sum256([]byte(path))
	return fmt.Sprintf("%x", hash[:8]) // Use first 8 bytes of hash
}

// findMigrationsPath searches for the migrations directory in standard locations
func findMigrationsPath() string {
	// Get current working directory
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}

	// List of possible migration paths (relative to CWD)
	possiblePaths := []string{
		"internal/veri/migrations",       // From project root
		"../veri/migrations",             // From internal/api
		"../../internal/veri/migrations", // From test subdirectory
		filepath.Join(cwd, "internal/veri/migrations"),
		filepath.Join(filepath.Dir(cwd), "veri/migrations"),
		filepath.Join(filepath.Dir(filepath.Dir(cwd)), "internal/veri/migrations"),
	}

	for _, path := range possiblePaths {
		absPath, err := filepath.Abs(path)
		if err != nil {
			continue
		}
		if stat, err := os.Stat(absPath); err == nil && stat.IsDir() {
			return absPath
		}
	}

	return ""
}

// getTaskCount gets the total task count for a workspace
func (wm *WorkspaceManager) getTaskCount(isYonetici *gorev.IsYonetici) (int, error) {
	ctx := context.Background()
	filters := make(map[string]interface{})
	gorevler, err := isYonetici.GorevListele(ctx, filters)
	if err != nil {
		return 0, err
	}
	return len(gorevler), nil
}
