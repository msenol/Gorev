package api

import (
	"sync"
	"time"

	"github.com/msenol/gorev/internal/gorev"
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
	EventEmitter ws.EventEmitter     `json:"-"`             // Event emitter for real-time updates (not serialized)
	CreatedAt    time.Time           `json:"created_at"`    // When workspace was registered

	// mu guards the fields below, which keep changing while the workspace is in use:
	// lastAccessed on every lookup, taskCount on every update. They are read and
	// written only through the accessors below.
	mu           sync.RWMutex
	lastAccessed time.Time // Last time this workspace was accessed
	taskCount    int       // Cached task count for UI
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
