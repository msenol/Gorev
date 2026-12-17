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

// templatesWithAlias returns how many templates the workspace has under the alias,
// in every language
func templatesWithAlias(t *testing.T, vy *gorev.VeriYonetici, alias string) int {
	t.Helper()

	db, err := vy.GetDB()
	require.NoError(t, err)
	var sayi int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM gorev_templateleri WHERE alias = ?", alias).Scan(&sayi))
	return sayi
}

// resolutionsByType counts the conflicts of a result by the type of their record
// and fails unless every one of them has the given resolution
func resolutionsByType(t *testing.T, result *gorev.ImportResult, resolution string) map[string]int {
	t.Helper()

	resolutions := map[string]int{}
	for _, conflict := range result.Conflicts {
		require.Equal(t, resolution, conflict.Resolution)
		resolutions[conflict.Type]++
	}
	return resolutions
}

// TestImportKnowsATemplateByItsAlias imports a file with templates into a
// workspace that has templates under the same aliases, as two workspaces with the
// default templates do: a template of the file takes the ID of the one the
// workspace has instead of running into the one-alias-per-language rule, and a
// template new to the workspace gets a new ID and names the base it has there.
func TestImportKnowsATemplateByItsAlias(t *testing.T) {
	ctx := context.Background()
	source := newImportTestVeriYonetici(t)
	testinghelpers.SeedExportShape(t, source)
	file := testinghelpers.ExportWorkspaceToFile(t, gorev.YeniIsYonetici(source))

	// The file holds a template on its own, a base template and one in English
	// that names the base
	baseID := "file-base"
	data := readExportFile(t, file)
	data.Templates = []*gorev.GorevTemplate{
		{ID: "file-template", Name: "Dosyadaki", Definition: "Dosyadan tanım", Alias: "sekil", LanguageCode: "tr", Active: true},
		{ID: baseID, Name: "Kök", Alias: "kok", LanguageCode: "tr", Active: true},
		{ID: "file-english", Name: "Root", Alias: "kok", LanguageCode: "en", BaseTemplateID: &baseID, Active: true},
	}
	writeExportFile(t, file, data)

	// The workspace has the template on its own and the base, under other IDs, and
	// nothing in English
	target := newImportTestVeriYonetici(t)
	for _, template := range []*gorev.GorevTemplate{
		{ID: "target-template", Name: "Çalışma alanındaki", Alias: "sekil", LanguageCode: "tr", Active: true},
		{ID: "target-base", Name: "Kök", Alias: "kok", LanguageCode: "tr", Active: true},
	} {
		require.NoError(t, target.TemplateOlustur(ctx, template))
	}
	iy := gorev.YeniIsYonetici(target)

	// The default options skip what the workspace has and create what it lacks
	skipped, err := iy.ImportData(ctx, gorev.DefaultImportOptions(file))
	require.NoError(t, err)
	require.True(t, skipped.Success, skipped.Errors)
	require.Equal(t, 1, skipped.ImportedProjects)
	require.Equal(t, 2, skipped.ImportedTasks)
	require.Equal(t, 1, skipped.ImportedTemplates)
	require.Equal(t, map[string]int{"template": 2}, resolutionsByType(t, skipped, "skip"))

	kept, err := target.TemplateGetir(ctx, "target-template")
	require.NoError(t, err)
	require.Equal(t, "Çalışma alanındaki", kept.Name)

	created, err := target.TemplateAliasVeDilIleGetir(ctx, "kok", "en")
	require.NoError(t, err)
	require.NotEqual(t, "file-english", created.ID)
	require.Equal(t, "target-base", *created.BaseTemplateID)
	require.Equal(t, 1, templatesWithAlias(t, target, "sekil"))
	require.Equal(t, 2, templatesWithAlias(t, target, "kok"))

	// With overwrite, the templates the workspace has take what the file holds and
	// keep their IDs; the one in English keeps naming the base of the workspace
	overwrite := gorev.DefaultImportOptions(file)
	overwrite.ConflictResolution = "overwrite"
	overwritten, err := iy.ImportData(ctx, overwrite)
	require.NoError(t, err)
	require.True(t, overwritten.Success, overwritten.Errors)
	require.Equal(t, map[string]int{"template": 3}, resolutionsByType(t, overwritten, "overwrite"))

	updated, err := target.TemplateGetir(ctx, "target-template")
	require.NoError(t, err)
	require.Equal(t, "Dosyadan tanım", updated.Definition)
	english, err := target.TemplateAliasVeDilIleGetir(ctx, "kok", "en")
	require.NoError(t, err)
	require.Equal(t, created.ID, english.ID)
	require.Equal(t, "target-base", *english.BaseTemplateID)
	require.Equal(t, 1, templatesWithAlias(t, target, "sekil"))
	require.Equal(t, 2, templatesWithAlias(t, target, "kok"))
}

// TestImportDryRunReportsWhatTheImportWouldRunInto checks a dry run on the
// workspace the file was exported from. With the default options the records of
// the file get new IDs, so only the template, which is known by its alias, would
// be run into; with the IDs of the file every record exists already. Nothing is
// written either way.
func TestImportDryRunReportsWhatTheImportWouldRunInto(t *testing.T) {
	ctx := context.Background()
	source := newImportTestVeriYonetici(t)
	shape := testinghelpers.SeedExportShape(t, source)
	require.NoError(t, source.TemplateOlustur(ctx, &gorev.GorevTemplate{
		ID: "workspace-template", Name: "Çalışma alanındaki", Alias: "sekil", LanguageCode: "tr", Active: true,
	}))
	iy := gorev.YeniIsYonetici(source)

	// A template in the file under another ID: an export leaves the templates out
	file := testinghelpers.ExportWorkspaceToFile(t, iy)
	data := readExportFile(t, file)
	data.Templates = []*gorev.GorevTemplate{{ID: "file-template", Name: "Dosyadaki", Alias: "sekil", LanguageCode: "tr", Active: true}}
	writeExportFile(t, file, data)

	// New IDs: the file would be copied in as new records, except the template,
	// which the workspace has under its alias
	dryRun := gorev.DefaultImportOptions(file)
	dryRun.DryRun = true
	copied, err := iy.ImportData(ctx, dryRun)
	require.NoError(t, err)
	require.Equal(t, 2, copied.TotalTasks)
	require.Equal(t, 1, copied.TotalProjects)
	require.Equal(t, map[string]int{"template": 1}, resolutionsByType(t, copied, "skip"))
	require.Equal(t, 0, copied.ImportedTasks)

	// The IDs of the file: every record would be skipped, or overwritten
	dryRun.PreserveIDs = true
	skipped, err := iy.ImportData(ctx, dryRun)
	require.NoError(t, err)
	require.Equal(t, map[string]int{"project": 1, "task": 2, "template": 1}, resolutionsByType(t, skipped, "skip"))

	dryRun.ConflictResolution = "overwrite"
	overwritten, err := iy.ImportData(ctx, dryRun)
	require.NoError(t, err)
	require.Equal(t, map[string]int{"project": 1, "task": 2, "template": 1}, resolutionsByType(t, overwritten, "overwrite"))

	// Nothing was written
	testinghelpers.CheckExportShape(t, source, shape.Proje.ID)
	template, err := source.TemplateGetir(ctx, "workspace-template")
	require.NoError(t, err)
	require.Equal(t, "Çalışma alanındaki", template.Name)
	require.Equal(t, 1, templatesWithAlias(t, source, "sekil"))
}

// TestExportAndImportReportTheMistakeOfTheCaller checks that options and a file
// an export or an import cannot work with come back as one kind of error, the one
// the REST API answers with 400
func TestExportAndImportReportTheMistakeOfTheCaller(t *testing.T) {
	ctx := context.Background()
	iy := gorev.YeniIsYonetici(newImportTestVeriYonetici(t))

	notJSON := filepath.Join(t.TempDir(), "not.json")
	require.NoError(t, os.WriteFile(notJSON, []byte("not json"), 0o600))
	dangling := filepath.Join(t.TempDir(), "dangling.json")
	writeExportFile(t, dangling, &gorev.ExportFormat{Version: "v0.11.1", Tasks: []*gorev.Gorev{{ID: "task", ProjeID: "no-such-project"}}})

	from := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	inXML := gorev.DefaultExportOptions(filepath.Join(t.TempDir(), "export.xml"))
	inXML.Format = "xml"
	backwards := gorev.DefaultExportOptions(filepath.Join(t.TempDir(), "export.json"))
	backwards.DateRange = &gorev.DateRange{From: &from, To: &to}

	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "an export to no path",
			call: func() error {
				data, err := iy.ExportData(ctx, gorev.DefaultExportOptions(""))
				require.NoError(t, err)
				return iy.SaveExportToFile(ctx, data, gorev.DefaultExportOptions(""))
			},
		},
		{name: "an export in an unknown format", call: func() error {
			data, err := iy.ExportData(ctx, inXML)
			require.NoError(t, err)
			return iy.SaveExportToFile(ctx, data, inXML)
		}},
		{name: "an export of a date range that ends before it starts", call: func() error {
			_, err := iy.ExportData(ctx, backwards)
			return err
		}},
		{name: "an import from no path", call: func() error {
			_, err := iy.ImportData(ctx, gorev.ImportOptions{})
			return err
		}},
		{name: "an import in a mode an import does not have", call: func() error {
			_, err := iy.ImportData(ctx, gorev.ImportOptions{FilePath: notJSON, ImportMode: "replace"})
			return err
		}},
		{name: "an import with an unknown conflict resolution", call: func() error {
			_, err := iy.ImportData(ctx, gorev.ImportOptions{FilePath: notJSON, ConflictResolution: "rename"})
			return err
		}},
		{name: "an import of a file that does not exist", call: func() error {
			_, err := iy.ImportData(ctx, gorev.DefaultImportOptions(filepath.Join(t.TempDir(), "missing.json")))
			return err
		}},
		{name: "an import of a file that is not JSON", call: func() error {
			_, err := iy.ImportData(ctx, gorev.DefaultImportOptions(notJSON))
			return err
		}},
		{name: "an import of a task that names a project the file does not hold", call: func() error {
			_, err := iy.ImportData(ctx, gorev.DefaultImportOptions(dangling))
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			var invalid *gorev.InvalidInputError
			require.ErrorAs(t, err, &invalid)
			require.NotEmpty(t, invalid.Message)
		})
	}
}
