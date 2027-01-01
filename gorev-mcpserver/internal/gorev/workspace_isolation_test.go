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

// kaydetWorkspaceTask stores a task under the workspace it is given, in the shared
// database of the centralized mode
func kaydetWorkspaceTask(t *testing.T, vy *VeriYonetici, workspaceID, baslik string) *Gorev {
	t.Helper()
	gorev := &Gorev{
		ID:          uuid.New().String(),
		Title:       baslik,
		Status:      constants.TaskStatusPending,
		Priority:    constants.PriorityMedium,
		WorkspaceID: workspaceID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	require.NoError(t, vy.GorevKaydet(context.Background(), gorev))
	return gorev
}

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
		return kaydetWorkspaceTask(t, vy, workspaceID, baslik)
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

// TestAWorkspaceDoesNotWriteATaskOfAnotherWorkspace pins that the writes which name
// a task by its ID are refused across workspaces: a manager changes no field of a
// task of another workspace, deletes none, and makes no subtask under one, no link
// to one and no hierarchy of one. The task is reported as not there, as on a read.
func TestAWorkspaceDoesNotWriteATaskOfAnotherWorkspace(t *testing.T) {
	setupTestI18n()
	vy := openFileVeriYonetici(t)
	ctx := context.Background()

	alpha := YeniIsYoneticiWithWorkspaceID(vy, "alpha")
	beta := YeniIsYoneticiWithWorkspaceID(vy, "beta")
	alphaTask := kaydetWorkspaceTask(t, vy, "alpha", "a task of alpha")
	betaTask := kaydetWorkspaceTask(t, vy, "beta", "a task of beta")

	var gone *NotFoundError
	degismedi := func() {
		okunan, err := beta.GorevGetir(ctx, betaTask.ID)
		require.NoError(t, err, "the task of beta is still there")
		assert.Equal(t, "a task of beta", okunan.Title, "and its title is as it was")
		assert.Equal(t, constants.TaskStatusPending, okunan.Status, "and its status is as it was")
	}

	err := alpha.GorevDurumGuncelle(ctx, betaTask.ID, constants.TaskStatusInProgress)
	require.ErrorAs(t, err, &gone, "alpha does not move a task of beta to in progress")
	degismedi()

	_, err = alpha.GorevDuzenle(ctx, betaTask.ID, "changed by alpha", "", "", "", "", true, false, false, false, false)
	require.ErrorAs(t, err, &gone, "alpha does not edit a task of beta")
	degismedi()

	betaTaskRead, err := vy.GorevGetir(ctx, betaTask.ID)
	require.NoError(t, err)
	err = alpha.GorevGuncelle(ctx, betaTaskRead, map[string]interface{}{"title": "changed by alpha"})
	require.ErrorAs(t, err, &gone, "alpha does not update a task of beta it was handed")
	degismedi()

	err = alpha.GorevSil(ctx, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha does not delete a task of beta")
	degismedi()

	_, err = alpha.AltGorevOlustur(ctx, betaTask.ID, "subtask by alpha", "", "", "", nil)
	require.ErrorAs(t, err, &gone, "alpha makes no subtask under a task of beta")

	_, err = alpha.GorevBagimlilikEkle(ctx, betaTask.ID, alphaTask.ID, "depends_on")
	require.ErrorAs(t, err, &gone, "alpha links no task of beta as the source")
	_, err = alpha.GorevBagimlilikEkle(ctx, alphaTask.ID, betaTask.ID, "depends_on")
	require.ErrorAs(t, err, &gone, "alpha links no task of beta as the target")

	_, err = alpha.GorevHiyerarsiGetir(ctx, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha reads no hierarchy of a task of beta")
	_, err = alpha.AltGorevleriGetir(ctx, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha lists no subtasks of a task of beta")
	_, _, err = alpha.GorevBagimliMi(ctx, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha asks no links of a task of beta")

	err = alpha.GorevUstDegistir(ctx, betaTask.ID, "")
	require.ErrorAs(t, err, &gone, "alpha moves no task of beta to the root")
	err = alpha.GorevUstDegistir(ctx, alphaTask.ID, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha puts no task of beta over its own task")
}
