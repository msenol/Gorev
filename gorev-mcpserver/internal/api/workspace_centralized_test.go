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

// inCentralizedMode puts the server in the centralized mode, whose workspaces share
// one database in a temporary directory, until the test ends
func inCentralizedMode(t *testing.T) {
	t.Helper()
	testinghelpers.Chdir(t, t.TempDir())
	config.SetGlobalConfig(&config.ServerConfig{
		Mode: config.ModeCentralized, CentralizedDBPath: filepath.Join(t.TempDir(), "shared", "gorev.db"),
	})
	t.Cleanup(func() { config.SetGlobalConfig(nil) })
}

// aCentralizedManager gives a workspace manager of the centralized mode, whose
// workspaces share one database in a temporary directory, and closes it when the
// test ends
func aCentralizedManager(t *testing.T) *WorkspaceManager {
	t.Helper()
	inCentralizedMode(t)

	manager := NewWorkspaceManager()
	t.Cleanup(func() { _ = manager.CloseAll() })
	return manager
}

// TestUnregisteringAWorkspaceOfTheCentralizedModeLeavesTheSharedDatabase pins that
// the one database the workspaces of the centralized mode share belongs to the
// server: unregistering one workspace closed it, and every other workspace failed
// from then on. It is closed once, when the server closes its workspaces
func TestUnregisteringAWorkspaceOfTheCentralizedModeLeavesTheSharedDatabase(t *testing.T) {
	manager := aCentralizedManager(t)
	ctx := context.Background()
	for _, id := range []string{"first", "second"} {
		_, err := manager.RegisterWorkspaceByID(ctx, id, id)
		require.NoError(t, err)
	}
	second, err := manager.GetWorkspaceContext(ctx, "second")
	require.NoError(t, err)
	_, err = testinghelpers.StoreTask(ctx, second.IsYonetici, "A task of the second workspace", "", "", "", "", nil)
	require.NoError(t, err)

	require.NoError(t, manager.UnregisterWorkspace(ctx, "first"))

	tasks, err := second.IsYonetici.GorevListele(ctx, nil)
	require.NoError(t, err, "the shared database stays open while a workspace uses it")
	assert.Len(t, tasks, 1)

	require.NoError(t, manager.CloseAll())
	_, err = second.IsYonetici.GorevListele(ctx, nil)
	assert.Error(t, err, "the shared database is closed when the server closes its workspaces")
}
