package gorev

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAWorkspaceReadsATaskByIDOnlyInItsOwnWorkspace pins the isolation of the
// centralized mode for a task named by its ID: a manager of one workspace does not
// read a task of another workspace, by its full ID or by the start of it, and the
// task is reported as one that is not there. A manager without a workspace (local
// mode, one database per workspace) reads every task of its database.
func TestAWorkspaceReadsATaskByIDOnlyInItsOwnWorkspace(t *testing.T) {
	setupTestI18n()
	vy := openFileVeriYonetici(t)
	ctx := context.Background()

	alpha := YeniIsYoneticiWithWorkspaceID(vy, "alpha")
	beta := YeniIsYoneticiWithWorkspaceID(vy, "beta")

	kaydet := func(workspaceID, baslik string) *Gorev {
		gorev := &Gorev{
			ID:          uuid.New().String(),
			Title:       baslik,
			Status:      constants.TaskStatusPending,
			Priority:    constants.PriorityMedium,
			WorkspaceID: workspaceID,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		require.NoError(t, vy.GorevKaydet(ctx, gorev))
		return gorev
	}
	alphaTask := kaydet("alpha", "a task of alpha")
	betaTask := kaydet("beta", "a task of beta")

	okunan, err := alpha.GorevGetir(ctx, alphaTask.ID)
	require.NoError(t, err)
	assert.Equal(t, "a task of alpha", okunan.Title)
	assert.Equal(t, "alpha", okunan.WorkspaceID,
		"the read of a task hands out the workspace it is stored under")

	var gone *NotFoundError
	_, err = alpha.GorevGetir(ctx, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha does not read the task of beta by its full ID")
	_, err = alpha.GorevGetir(ctx, betaTask.ID[:8])
	require.ErrorAs(t, err, &gone, "alpha does not read the task of beta by the start of its ID")
	_, err = beta.GorevGetir(ctx, alphaTask.ID)
	require.ErrorAs(t, err, &gone, "beta does not read the task of alpha")

	yerel := YeniIsYonetici(vy)
	_, err = yerel.GorevGetir(ctx, betaTask.ID)
	require.NoError(t, err, "a manager without a workspace reads its own database whole")
}
