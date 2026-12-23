package api

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/msenol/gorev/internal/config"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAWorkspaceIsOpenedWithTheMigrationsOfTheBinary pins that the database of
// a workspace is created with the migrations the binary carries, wherever the
// server runs: from outside a source tree no directory of migrations is found
// next to the binary, and the database gets its tables all the same
func TestAWorkspaceIsOpenedWithTheMigrationsOfTheBinary(t *testing.T) {
	testinghelpers.Chdir(t, t.TempDir())
	manager := NewWorkspaceManager()
	defer func() { _ = manager.CloseAll() }()
	workspaceDir := setupTestWorkspaceDir(t)

	workspace, err := manager.RegisterWorkspace(context.Background(), workspaceDir, "Test Workspace")

	require.NoError(t, err)
	assert.True(t, testinghelpers.HoldsTable(t, workspace.DatabasePath, "gorevler"))
}

// TestACentralizedDatabaseIsOpenedWithTheMigrationsOfTheBinary pins the same
// for the one database the server shares between its workspaces in the
// centralized mode
func TestACentralizedDatabaseIsOpenedWithTheMigrationsOfTheBinary(t *testing.T) {
	testinghelpers.Chdir(t, t.TempDir())
	dbPath := filepath.Join(t.TempDir(), "shared", "gorev.db")
	config.SetGlobalConfig(&config.ServerConfig{Mode: config.ModeCentralized, CentralizedDBPath: dbPath})
	t.Cleanup(func() { config.SetGlobalConfig(nil) })

	manager := NewWorkspaceManager()
	workspace, err := manager.RegisterWorkspaceByID(context.Background(), "a-workspace", "A workspace")
	if manager.centralizedDB != nil {
		t.Cleanup(func() { _ = manager.centralizedDB.Kapat() })
	}

	require.NoError(t, err)
	assert.Equal(t, dbPath, workspace.DatabasePath)
	assert.True(t, testinghelpers.HoldsTable(t, dbPath, "gorevler"))
}
