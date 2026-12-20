package testing

import (
	"context"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/stretchr/testify/require"
)

// shapeBaglantiID is the ID of the dependency of the shape
const shapeBaglantiID = "shape-baglanti"

// ExportShape holds the records of a workspace shaped for an export and import
// test: a project with a tagged task, a tagged subtask of it, and a dependency from
// the task to the subtask
type ExportShape struct {
	Proje *gorev.Proje
	Task  *gorev.Gorev
	Sub   *gorev.Gorev
	Tag   *gorev.Etiket
}

// IDs returns every ID the shape uses in the workspace it was written to: the
// ones an import with new IDs must not use again
func (s ExportShape) IDs() []string {
	return []string{s.Proje.ID, s.Task.ID, s.Sub.ID, s.Tag.ID, shapeBaglantiID}
}

// CheckImportedWithNewIDs fails the test unless the workspace holds the shape once,
// under a project the import created, and none of the IDs the shape had in the file
// is used again
func (s ExportShape) CheckImportedWithNewIDs(t testing.TB, vy *gorev.VeriYonetici) {
	t.Helper()

	projeler, err := vy.ProjeleriGetir(context.Background())
	require.NoError(t, err)
	require.Len(t, projeler, 1)
	for _, id := range ShapeIDsInWorkspace(t, vy, projeler[0].ID) {
		require.NotContains(t, s.IDs(), id, "an ID of the file is used again")
	}
}

// SeedExportShape writes the shape into the database
func SeedExportShape(t testing.TB, vy *gorev.VeriYonetici) ExportShape {
	t.Helper()

	ctx := context.Background()
	proje := &gorev.Proje{ID: "shape-proje", Name: "Şekil Projesi", Definition: "İçe aktarma testi", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	require.NoError(t, vy.ProjeKaydet(ctx, proje))

	etiketler, err := vy.EtiketleriGetirVeyaOlustur(ctx, []string{"iş", "acil"})
	require.NoError(t, err)

	task := &gorev.Gorev{ID: "shape-task", Title: "Ana görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium, ProjeID: proje.ID, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	sub := &gorev.Gorev{ID: "shape-sub", Title: "Alt görev", Status: constants.TaskStatusPending, Priority: constants.PriorityHigh, ProjeID: proje.ID, ParentID: task.ID, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	require.NoError(t, vy.GorevKaydet(ctx, task))
	require.NoError(t, vy.GorevKaydet(ctx, sub))
	require.NoError(t, vy.GorevEtiketleriniAyarla(ctx, task.ID, etiketler[:1]))
	require.NoError(t, vy.GorevEtiketleriniAyarla(ctx, sub.ID, etiketler))
	require.NoError(t, vy.BaglantiEkle(ctx, &gorev.Baglanti{ID: shapeBaglantiID, SourceID: task.ID, TargetID: sub.ID, ConnectionType: "onceki"}))

	return ExportShape{Proje: proje, Task: task, Sub: sub, Tag: etiketler[0]}
}

// ExportWorkspaceToFile writes the data of the workspace to a file with the
// default export options and returns the path of the file
func ExportWorkspaceToFile(t testing.TB, iy *gorev.IsYonetici) string {
	t.Helper()

	options := gorev.DefaultExportOptions(filepath.Join(t.TempDir(), "export.json"))
	data, err := iy.ExportData(context.Background(), options)
	require.NoError(t, err)
	require.NoError(t, iy.SaveExportToFile(context.Background(), data, options))
	return options.OutputPath
}

// CheckExportShape fails the test unless the workspace holds the shape under the
// project with the given ID: every task in the project, the subtask under its
// parent, the tags on their tasks and the dependency between the two. It returns
// the two tasks.
func CheckExportShape(t testing.TB, vy *gorev.VeriYonetici, projeID string) (task, sub *gorev.Gorev) {
	t.Helper()

	task, sub, _ = checkExportShape(t, vy, projeID)
	return task, sub
}

// ShapeIDsInWorkspace checks the shape in the workspace (see CheckExportShape) and
// returns the IDs it takes there: the project, the two tasks, their tags and the
// dependency between them
func ShapeIDsInWorkspace(t testing.TB, vy *gorev.VeriYonetici, projeID string) []string {
	t.Helper()

	task, sub, baglanti := checkExportShape(t, vy, projeID)

	ids := []string{projeID, task.ID, sub.ID, baglanti.ID}
	for _, gorev := range []*gorev.Gorev{task, sub} {
		for _, etiket := range gorev.Tags {
			ids = append(ids, etiket.ID)
		}
	}
	return ids
}

// checkExportShape is CheckExportShape and returns the dependency of the shape too
func checkExportShape(t testing.TB, vy *gorev.VeriYonetici, projeID string) (task, sub *gorev.Gorev, baglanti *gorev.Baglanti) {
	t.Helper()

	ctx := context.Background()
	proje, err := vy.ProjeGetir(ctx, projeID)
	require.NoError(t, err)
	require.Equal(t, "Şekil Projesi", proje.Name)

	tasks, err := vy.GorevListele(ctx, map[string]interface{}{})
	require.NoError(t, err)
	task = TaskIn(t, tasks, "Ana görev")
	sub = TaskIn(t, tasks, "Alt görev")
	require.Equal(t, proje.ID, task.ProjeID)
	require.Equal(t, proje.ID, sub.ProjeID)
	require.Empty(t, task.ParentID)
	require.Equal(t, task.ID, sub.ParentID)
	require.Equal(t, []string{"iş"}, SortedTagNames(task.Tags))
	require.Equal(t, []string{"acil", "iş"}, SortedTagNames(sub.Tags))

	baglantilar, err := vy.BaglantilariGetir(ctx, task.ID)
	require.NoError(t, err)
	require.Len(t, baglantilar, 1)
	baglanti = baglantilar[0]
	require.Equal(t, task.ID, baglanti.SourceID)
	require.Equal(t, sub.ID, baglanti.TargetID)
	require.Equal(t, "onceki", baglanti.ConnectionType)
	return task, sub, baglanti
}

// TaskByTitle returns the task of the workspace with the given title
func TaskByTitle(t testing.TB, vy *gorev.VeriYonetici, title string) *gorev.Gorev {
	t.Helper()

	tasks, err := vy.GorevListele(context.Background(), map[string]interface{}{})
	require.NoError(t, err)
	return TaskIn(t, tasks, title)
}

// TaskIn returns the task with the given title among the tasks
func TaskIn(t testing.TB, tasks []*gorev.Gorev, title string) *gorev.Gorev {
	t.Helper()

	for _, task := range tasks {
		if task.Title == title {
			return task
		}
	}
	t.Fatalf("no task with the title %q", title)
	return nil
}

// CountTemplates returns how many templates the workspace has: every one, or the
// ones with the given alias
func CountTemplates(t testing.TB, vy *gorev.VeriYonetici, alias string) int {
	t.Helper()

	db, err := vy.GetDB()
	require.NoError(t, err)

	sorgu := "SELECT COUNT(*) FROM gorev_templateleri WHERE alias = ? OR ? = ''"
	var sayi int
	require.NoError(t, db.QueryRow(sorgu, alias, alias).Scan(&sayi))
	return sayi
}

// SortedTagNames returns the sorted names of the tags
func SortedTagNames(etiketler []*gorev.Etiket) []string {
	names := make([]string, 0, len(etiketler))
	for _, etiket := range etiketler {
		names = append(names, etiket.Name)
	}
	sort.Strings(names)
	return names
}
