package gorev_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/require"
)

// newImportTestVeriYonetici opens an empty workspace database on disk, so that
// every pooled connection of the import works on the same data
func newImportTestVeriYonetici(t *testing.T) *gorev.VeriYonetici {
	t.Helper()

	vy, err := gorev.YeniVeriYonetici(filepath.Join(t.TempDir(), "gorev.db"), constants.TestMigrationsPath)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, vy.Kapat()) })
	return vy
}

// readExportFile reads an export file
func readExportFile(t *testing.T, path string) *gorev.ExportFormat {
	t.Helper()

	content, err := os.ReadFile(path)
	require.NoError(t, err)
	var data gorev.ExportFormat
	require.NoError(t, json.Unmarshal(content, &data))
	return &data
}

// writeExportFile writes an export file
func writeExportFile(t *testing.T, path string, data *gorev.ExportFormat) {
	t.Helper()

	content, err := json.Marshal(data)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, content, 0o600))
}

// gorevInFileByTitle returns the task of an export with the given title
func gorevInFileByTitle(t *testing.T, data *gorev.ExportFormat, title string) *gorev.Gorev {
	t.Helper()

	for _, gorev := range data.Tasks {
		if gorev.Title == title {
			return gorev
		}
	}
	t.Fatalf("no task with the title %q in the file", title)
	return nil
}

// TestImportWithNewIDsKeepsTheShapeOfTheFile imports a file into an empty
// workspace with the default options, which give every record a new ID: the
// tasks are still in their project, the subtask under its parent, the tags on
// their tasks and the dependency between the two, and no ID of the file is used
// again.
func TestImportWithNewIDsKeepsTheShapeOfTheFile(t *testing.T) {
	ctx := context.Background()
	source := newImportTestVeriYonetici(t)
	shape := testinghelpers.SeedExportShape(t, source)
	file := testinghelpers.ExportWorkspaceToFile(t, gorev.YeniIsYonetici(source))

	target := newImportTestVeriYonetici(t)
	result, err := gorev.YeniIsYonetici(target).ImportData(ctx, gorev.DefaultImportOptions(file))
	require.NoError(t, err)
	require.True(t, result.Success, result.Errors)
	require.Empty(t, result.Errors, result.Warnings)
	require.Equal(t, 1, result.ImportedProjects)
	require.Equal(t, 2, result.ImportedTasks)
	require.Equal(t, 2, result.ImportedTags)

	// The shape of the file, under the project the import created, and no ID of
	// the file used again
	projeler, err := target.ProjeleriGetir(ctx)
	require.NoError(t, err)
	require.Len(t, projeler, 1)
	for _, id := range testinghelpers.ShapeIDsInWorkspace(t, target, projeler[0].ID) {
		require.NotContains(t, shape.IDs(), id, "an ID of the file is used again")
	}
}

// TestImportPutsTheRecordsInTheWorkspaceOfTheManager checks that an import into
// a workspace files the tasks under that workspace, not under the one the file
// came from
func TestImportPutsTheRecordsInTheWorkspaceOfTheManager(t *testing.T) {
	ctx := context.Background()
	source := newImportTestVeriYonetici(t)
	testinghelpers.SeedExportShape(t, source)
	file := testinghelpers.ExportWorkspaceToFile(t, gorev.YeniIsYonetici(source))

	// The file comes from another workspace
	data := readExportFile(t, file)
	for _, task := range data.Tasks {
		task.WorkspaceID = "ws-source"
	}
	writeExportFile(t, file, data)

	target := newImportTestVeriYonetici(t)
	iy := gorev.YeniIsYoneticiWithWorkspaceID(target, "ws-target")
	result, err := iy.ImportData(ctx, gorev.DefaultImportOptions(file))
	require.NoError(t, err)
	require.True(t, result.Success, result.Errors)

	// The tasks are in the workspace of the manager, and in no other one
	gorevler, err := iy.GorevListele(ctx, nil)
	require.NoError(t, err)
	require.Len(t, gorevler, 2)
	elsewhere, err := target.GorevleriGetirWithWorkspace(ctx, "", "", "", "ws-source")
	require.NoError(t, err)
	require.Empty(t, elsewhere)
	projeler, err := target.ProjeleriGetir(ctx)
	require.NoError(t, err)
	require.Len(t, projeler, 1)
	testinghelpers.CheckExportShape(t, target, projeler[0].ID)
}

// TestImportOverwriteWithPreservedIDsUpdatesWhatExists imports a file under the
// IDs of the file, changes the file and imports it again with overwrite: every
// record of the file is a conflict that is resolved by overwriting, the
// workspace shows the change and nothing is duplicated.
func TestImportOverwriteWithPreservedIDsUpdatesWhatExists(t *testing.T) {
	ctx := context.Background()
	source := newImportTestVeriYonetici(t)
	shape := testinghelpers.SeedExportShape(t, source)
	file := testinghelpers.ExportWorkspaceToFile(t, gorev.YeniIsYonetici(source))

	// A template in the file: an export leaves the templates out, so it is added by hand
	data := readExportFile(t, file)
	data.Templates = append(data.Templates, &gorev.GorevTemplate{
		ID:                  "shape-template",
		Name:                "Şekil Şablonu",
		Definition:          "Eski tanım",
		DefaultTitle:        "{{baslik}}",
		DescriptionTemplate: "{{aciklama}}",
		Fields:              []gorev.TemplateAlan{{Name: "baslik", Type: "text", Required: true}},
		SampleValues:        map[string]string{},
		Category:            "Genel",
		Active:              true,
	})
	writeExportFile(t, file, data)

	target := newImportTestVeriYonetici(t)
	iy := gorev.YeniIsYonetici(target)
	withIDs := gorev.ImportOptions{FilePath: file, ImportMode: "merge", ConflictResolution: "skip", PreserveIDs: true}

	first, err := iy.ImportData(ctx, withIDs)
	require.NoError(t, err)
	require.True(t, first.Success, first.Errors)
	require.Empty(t, first.Conflicts)
	require.Equal(t, 1, first.ImportedTemplates)

	// The records are in the workspace under the IDs of the file
	task, sub := testinghelpers.CheckExportShape(t, target, shape.Proje.ID)
	require.Equal(t, shape.Task.ID, task.ID)
	require.Equal(t, shape.Sub.ID, sub.ID)

	// The file changes: the project, the task, the subtask (which leaves its
	// parent) and the template
	sonTarih := time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)
	data = readExportFile(t, file)
	data.Projects[0].Name = "Yeni ad"
	data.Projects[0].Definition = "Yeni tanım"
	changed := gorevInFileByTitle(t, data, "Ana görev")
	changed.Title = "Yeni başlık"
	changed.Description = "Yeni açıklama"
	changed.Status = constants.TaskStatusCompleted
	changed.DueDate = &sonTarih
	gorevInFileByTitle(t, data, "Alt görev").ParentID = ""
	data.Templates[0].Definition = "Yeni şablon tanımı"
	writeExportFile(t, file, data)

	overwrite := withIDs
	overwrite.ConflictResolution = "overwrite"
	second, err := iy.ImportData(ctx, overwrite)
	require.NoError(t, err)
	require.True(t, second.Success, second.Errors)

	// Every record of the file was a conflict that was resolved by overwriting
	resolutions := map[string]int{}
	for _, conflict := range second.Conflicts {
		require.Equal(t, "overwrite", conflict.Resolution)
		resolutions[conflict.Type]++
	}
	require.Equal(t, map[string]int{"project": 1, "task": 2, "template": 1}, resolutions)

	// The workspace shows the change
	proje, err := target.ProjeGetir(ctx, shape.Proje.ID)
	require.NoError(t, err)
	require.Equal(t, "Yeni ad", proje.Name)
	require.Equal(t, "Yeni tanım", proje.Definition)

	updated, err := target.GorevGetir(ctx, shape.Task.ID)
	require.NoError(t, err)
	require.Equal(t, "Yeni başlık", updated.Title)
	require.Equal(t, "Yeni açıklama", updated.Description)
	require.Equal(t, constants.TaskStatusCompleted, updated.Status)
	require.NotNil(t, updated.DueDate)
	require.True(t, updated.DueDate.Equal(sonTarih))
	require.Equal(t, proje.ID, updated.ProjeID)
	require.Equal(t, []string{"iş"}, testinghelpers.SortedTagNames(updated.Tags))

	freed, err := target.GorevGetir(ctx, shape.Sub.ID)
	require.NoError(t, err)
	require.Empty(t, freed.ParentID)
	require.Equal(t, []string{"acil", "iş"}, testinghelpers.SortedTagNames(freed.Tags))

	template, err := target.TemplateGetir(ctx, "shape-template")
	require.NoError(t, err)
	require.Equal(t, "Yeni şablon tanımı", template.Definition)

	// Nothing was duplicated: the workspace still holds the one dependency of the file
	projeler, err := target.ProjeleriGetir(ctx)
	require.NoError(t, err)
	require.Len(t, projeler, 1)
	gorevler, err := target.GorevListele(ctx, map[string]interface{}{})
	require.NoError(t, err)
	require.Len(t, gorevler, 2)
	baglantilar, err := target.BaglantilariGetir(ctx, shape.Task.ID)
	require.NoError(t, err)
	require.Len(t, baglantilar, 1)
}
