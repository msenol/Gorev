package testing

import (
	"context"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/stretchr/testify/require"
)

// LinksOfATask is a workspace for the tests of what is answered about the links of a
// task: four tasks and, between them, the links a task can have. Orta waits for Onceki,
// is waited for by Son, has only to do with Onceki, and waits for Giden, whose row is
// deleted under the link so that the link points at a task that is gone
type LinksOfATask struct {
	Onceki, Orta, Son, Giden *gorev.Gorev
}

// SeedLinksOfATask writes the workspace of LinksOfATask into the database of vy, the
// links through iy and so with the checks a link has to pass. The tasks are pending,
// have no project, no tags and no due date
func SeedLinksOfATask(t testing.TB, vy *gorev.VeriYonetici, iy *gorev.IsYonetici) LinksOfATask {
	t.Helper()

	ctx := context.Background()
	simdi := time.Now()
	sekil := LinksOfATask{
		Onceki: &gorev.Gorev{ID: "onceki", Title: "Önceki görev"},
		Orta:   &gorev.Gorev{ID: "orta", Title: "Orta görev"},
		Son:    &gorev.Gorev{ID: "son", Title: "Son görev"},
		Giden:  &gorev.Gorev{ID: "giden", Title: "Giden görev"},
	}
	for _, task := range []*gorev.Gorev{sekil.Onceki, sekil.Orta, sekil.Son, sekil.Giden} {
		task.Status = constants.TaskStatusPending
		task.Priority = constants.PriorityMedium
		task.CreatedAt = simdi
		task.UpdatedAt = simdi
		require.NoError(t, vy.GorevKaydet(ctx, task))
	}

	for _, link := range [][3]string{
		{sekil.Onceki.ID, sekil.Orta.ID, constants.DependencyTypeDependsOn},
		{sekil.Orta.ID, sekil.Son.ID, constants.DependencyTypeBlocker},
		{sekil.Onceki.ID, sekil.Orta.ID, constants.DependencyTypeRelated},
		{sekil.Orta.ID, sekil.Giden.ID, "onceki"},
	} {
		_, err := iy.GorevBagimlilikEkle(ctx, link[0], link[1], link[2])
		require.NoError(t, err)
	}
	DeleteTaskRow(t, vy, sekil.Giden.ID)

	return sekil
}

// DeleteTaskRow removes the row of a task from the database without going through the
// data manager, so that the links of the task stay behind it: a link whose task is gone,
// as a workspace can hold one that was not written through the manager. The foreign keys
// of the links are switched off on the connection of the delete, since a migration
// switches them on for the connection that runs it
func DeleteTaskRow(t testing.TB, vy *gorev.VeriYonetici, taskID string) {
	t.Helper()

	db, err := vy.GetDB()
	require.NoError(t, err)
	conn, err := db.Conn(context.Background())
	require.NoError(t, err)
	defer func() { require.NoError(t, conn.Close()) }()

	_, err = conn.ExecContext(context.Background(), "PRAGMA foreign_keys = OFF")
	require.NoError(t, err)
	_, err = conn.ExecContext(context.Background(), "DELETE FROM gorevler WHERE id = ?", taskID)
	require.NoError(t, err)
}

// SayanVeriYonetici wraps a data manager and counts the calls of the methods that read
// a task by its ID and the links of a task with their tasks, so that a test can check
// that a handler reads no task per link
type SayanVeriYonetici struct {
	gorev.VeriYoneticiInterface

	TaskReads           int // the calls of GorevGetir
	LinksWithTasksReads int // the calls of BaglantilariGorevlerleGetir
}

// GorevGetir counts the read and hands it to the data manager
func (s *SayanVeriYonetici) GorevGetir(ctx context.Context, id string) (*gorev.Gorev, error) {
	s.TaskReads++
	return s.VeriYoneticiInterface.GorevGetir(ctx, id)
}

// GorevGetirWithWorkspace counts the read and hands it to the data manager
func (s *SayanVeriYonetici) GorevGetirWithWorkspace(ctx context.Context, id, workspaceID string) (*gorev.Gorev, error) {
	s.TaskReads++
	return s.VeriYoneticiInterface.GorevGetirWithWorkspace(ctx, id, workspaceID)
}

// BaglantilariGorevlerleGetir counts the read and hands it to the data manager
func (s *SayanVeriYonetici) BaglantilariGorevlerleGetir(ctx context.Context, gorevID string) ([]*gorev.BaglantiDetay, error) {
	s.LinksWithTasksReads++
	return s.VeriYoneticiInterface.BaglantilariGorevlerleGetir(ctx, gorevID)
}

// Sifirla sets both counts to zero: the next call is measured on its own
func (s *SayanVeriYonetici) Sifirla() {
	s.TaskReads = 0
	s.LinksWithTasksReads = 0
}
