package api

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	ws "github.com/msenol/gorev/internal/websocket"
)

// WorkspaceContextInterface is satisfied by *WorkspaceContext
// This allows the middleware package to work with workspace contexts without circular dependencies
type WorkspaceContextInterface interface {
	GetIsYonetici() any // Returns *gorev.IsYonetici but typed as 'any' for middleware compatibility
	ToWorkspaceInfo() *WorkspaceInfo
}

// WorkspaceContext represents a registered workspace with its database connection
type WorkspaceContext struct {
	ID           string              `json:"id"`            // Workspace unique identifier (typically absolute path)
	Name         string              `json:"name"`          // Workspace display name
	Path         string              `json:"path"`          // Absolute filesystem path
	DatabasePath string              `json:"database_path"` // Path to workspace database
	VeriYonetici *gorev.VeriYonetici `json:"-"`             // Database manager (not serialized)
	IsYonetici   *gorev.IsYonetici   `json:"-"`             // Business logic manager (not serialized)
	// Handlers runs the MCP tools of the workspace. There is one for the life of
	// the workspace: it holds its file watcher and its AI context, and is closed
	// with it
	Handlers     *mcp.Handlers   `json:"-"`          // MCP tool handlers (not serialized)
	EventEmitter ws.EventEmitter `json:"-"`          // Event emitter for real-time updates (not serialized)
	CreatedAt    time.Time       `json:"created_at"` // When workspace was registered

	// sharedDatabase says that the database is the one every workspace of the
	// centralized mode shares. It belongs to the server, which closes it once when
	// it closes its workspaces (see WorkspaceManager.CloseAll), not to the workspace
	sharedDatabase bool

	// mu guards the fields below, which keep changing while the workspace is in use:
	// lastAccessed on every lookup, taskCount on every update. They are read and
	// written only through the accessors below.
	mu           sync.RWMutex
	lastAccessed time.Time // Last time this workspace was accessed
	taskCount    int       // Cached task count for UI
}

// close releases what the workspace holds: its MCP handlers, then its database,
// when the database is the workspace's own. What could not be closed is named in
// the error, in the language of the context, and keeps its cause
func (wc *WorkspaceContext) close(ctx context.Context) error {
	lang := i18n.FromContext(ctx)
	var errs []error
	if wc.Handlers != nil {
		if err := wc.Handlers.Close(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.handlersCloseFailed"), err))
		}
	}
	if wc.VeriYonetici != nil && !wc.sharedDatabase {
		if err := wc.VeriYonetici.Kapat(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", i18n.TWithLang(lang, "error.dbCloseFailed"), err))
		}
	}
	return errors.Join(errs...)
}

// Touch records that the workspace was accessed just now
func (wc *WorkspaceContext) Touch() {
	wc.markAccessedAt(time.Now())
}

// markAccessedAt records an access at the given time
func (wc *WorkspaceContext) markAccessedAt(at time.Time) {
	wc.mu.Lock()
	wc.lastAccessed = at
	wc.mu.Unlock()
}

// LastAccessed returns the time the workspace was last accessed
func (wc *WorkspaceContext) LastAccessed() time.Time {
	wc.mu.RLock()
	defer wc.mu.RUnlock()
	return wc.lastAccessed
}

// SetTaskCount updates the cached task count
func (wc *WorkspaceContext) SetTaskCount(count int) {
	wc.mu.Lock()
	wc.taskCount = count
	wc.mu.Unlock()
}

// TaskCount returns the cached task count
func (wc *WorkspaceContext) TaskCount() int {
	wc.mu.RLock()
	defer wc.mu.RUnlock()
	return wc.taskCount
}

// WorkspaceRegistration represents a workspace registration request
type WorkspaceRegistration struct {
	Path        string `json:"path"`         // Absolute path to workspace folder (required in local mode)
	Name        string `json:"name"`         // Optional display name (defaults to folder name)
	WorkspaceID string `json:"workspace_id"` // Explicit workspace ID (for centralized mode)
}

// WorkspaceInfo is a lightweight representation of a workspace for API responses
type WorkspaceInfo struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	TaskCount    int       `json:"task_count"`
	LastAccessed time.Time `json:"last_accessed"`
	CreatedAt    time.Time `json:"created_at"`
}

// ToWorkspaceInfo converts WorkspaceContext to WorkspaceInfo for API responses
func (wc *WorkspaceContext) ToWorkspaceInfo() *WorkspaceInfo {
	return &WorkspaceInfo{
		ID:           wc.ID,
		Name:         wc.Name,
		Path:         wc.Path,
		TaskCount:    wc.TaskCount(),
		LastAccessed: wc.LastAccessed(),
		CreatedAt:    wc.CreatedAt,
	}
}

// GetIsYonetici returns the business logic manager for this workspace
// Returns as 'any' for interface compatibility with middleware
func (wc *WorkspaceContext) GetIsYonetici() any {
	return wc.IsYonetici
}
