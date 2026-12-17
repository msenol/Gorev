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

	vy, cleanup := testinghelpers.SetupTestDatabase(t, &testinghelpers.TestDatabaseConfig{
		UseTempFile:    true,
		MigrationsPath: constants.TestMigrationsPath,
	})
	t.Cleanup(cleanup)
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

// addTemplatesToFile adds templates to an export file: an export leaves the
// templates out, so a test puts them in by hand
func addTemplatesToFile(t *testing.T, file string, templates ...*gorev.GorevTemplate) {
	t.Helper()

	data := readExportFile(t, file)
	data.Templates = append(data.Templates, templates...)
	writeExportFile(t, file, data)
}

// shapeFile writes a workspace that holds the shape (see
// testinghelpers.SeedExportShape) to a file with the default export options
func shapeFile(t *testing.T) (source *gorev.VeriYonetici, shape testinghelpers.ExportShape, file string) {
	t.Helper()

	source = newImportTestVeriYonetici(t)
	shape = testinghelpers.SeedExportShape(t, source)
	return source, shape, testinghelpers.ExportWorkspaceToFile(t, gorev.YeniIsYonetici(source))
}

// TestImportWithNewIDsKeepsTheShapeOfTheFile imports a file into an empty
// workspace with the default options, which give every record a new ID: the
// tasks are still in their project, the subtask under its parent, the tags on
// their tasks and the dependency between the two, and no ID of the file is used
// again.
func TestImportWithNewIDsKeepsTheShapeOfTheFile(t *testing.T) {
	ctx := context.Background()
	_, shape, file := shapeFile(t)

	target := newImportTestVeriYonetici(t)
	result, err := gorev.YeniIsYonetici(target).ImportData(ctx, gorev.DefaultImportOptions(file))
	require.NoError(t, err)
	require.True(t, result.Success, result.Errors)
	require.Empty(t, result.Errors, result.Warnings)
	require.Equal(t, 1, result.ImportedProjects)
	require.Equal(t, 2, result.ImportedTasks)
	require.Equal(t, 2, result.ImportedTags)

	// The shape of the file, under the project the import created, and no ID of the file used again
	shape.CheckImportedWithNewIDs(t, target)
}

// TestImportPutsTheRecordsInTheWorkspaceOfTheManager checks that an import into
// a workspace files the tasks under that workspace, not under the one the file
// came from
func TestImportPutsTheRecordsInTheWorkspaceOfTheManager(t *testing.T) {
	ctx := context.Background()
	_, _, file := shapeFile(t)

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
	_, shape, file := shapeFile(t)

	// A template in the file, which an export leaves out
	addTemplatesToFile(t, file, &gorev.GorevTemplate{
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
	data := readExportFile(t, file)
	data.Projects[0].Name = "Yeni ad"
	data.Projects[0].Definition = "Yeni tanım"
	changed := testinghelpers.TaskIn(t, data.Tasks, "Ana görev")
	changed.Title = "Yeni başlık"
	changed.Description = "Yeni açıklama"
	changed.Status = constants.TaskStatusCompleted
	changed.DueDate = &sonTarih
	testinghelpers.TaskIn(t, data.Tasks, "Alt görev").ParentID = ""
	data.Templates[0].Definition = "Yeni şablon tanımı"
	writeExportFile(t, file, data)

	overwrite := withIDs
	overwrite.ConflictResolution = "overwrite"
	second, err := iy.ImportData(ctx, overwrite)
	require.NoError(t, err)
	require.True(t, second.Success, second.Errors)

	// Every record of the file was a conflict that was resolved by overwriting
	require.Equal(t, map[string]int{"project": 1, "task": 2, "template": 1}, resolutionsByType(t, second, "overwrite"))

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
	_, _, file := shapeFile(t)

	// The file holds a template on its own, a base template and one in English
	// that names the base
	baseID := "file-base"
	addTemplatesToFile(t, file,
		&gorev.GorevTemplate{ID: "file-template", Name: "Dosyadaki", Definition: "Dosyadan tanım", Alias: "sekil", LanguageCode: "tr", Active: true},
		&gorev.GorevTemplate{ID: baseID, Name: "Kök", Alias: "kok", LanguageCode: "tr", Active: true},
		&gorev.GorevTemplate{ID: "file-english", Name: "Root", Alias: "kok", LanguageCode: "en", BaseTemplateID: &baseID, Active: true},
	)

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
	require.Equal(t, 1, testinghelpers.CountTemplates(t, target, "sekil"))
	require.Equal(t, 2, testinghelpers.CountTemplates(t, target, "kok"))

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
	require.Equal(t, 1, testinghelpers.CountTemplates(t, target, "sekil"))
	require.Equal(t, 2, testinghelpers.CountTemplates(t, target, "kok"))
}

// TestImportDryRunReportsWhatTheImportWouldRunInto checks a dry run on the
// workspace the file was exported from. With the default options the records of
// the file get new IDs, so only the template, which is known by its alias, would
// be run into; with the IDs of the file every record exists already. Nothing is
// written either way.
func TestImportDryRunReportsWhatTheImportWouldRunInto(t *testing.T) {
	ctx := context.Background()
	source, shape, file := shapeFile(t)
	require.NoError(t, source.TemplateOlustur(ctx, &gorev.GorevTemplate{
		ID: "workspace-template", Name: "Çalışma alanındaki", Alias: "sekil", LanguageCode: "tr", Active: true,
	}))
	iy := gorev.YeniIsYonetici(source)

	// A template in the file under another ID
	addTemplatesToFile(t, file, &gorev.GorevTemplate{ID: "file-template", Name: "Dosyadaki", Alias: "sekil", LanguageCode: "tr", Active: true})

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
	require.Equal(t, 1, testinghelpers.CountTemplates(t, source, "sekil"))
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
	orphanInteraction := filepath.Join(t.TempDir(), "orphan-interaction.json")
	writeExportFile(t, orphanInteraction, &gorev.ExportFormat{Version: "v0.11.1", AIContext: []*gorev.AIInteraction{{GorevID: "no-such-task", ActionType: "viewed"}}})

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
		{name: "an import of an AI interaction about a task the file does not hold", call: func() error {
			_, err := iy.ImportData(ctx, gorev.DefaultImportOptions(orphanInteraction))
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

func TestExportAndImportCarryTheAIContext(t *testing.T) {
	ctx := context.Background()

	// A workspace with two tasks and three AI interactions about them, oldest first
	kaynak := newImportTestVeriYonetici(t)
	proje := &gorev.Proje{ID: "ai-proje", Name: "AI Projesi", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	require.NoError(t, kaynak.ProjeKaydet(ctx, proje))
	now := time.Now()
	for _, task := range []*gorev.Gorev{
		{ID: "ai-task", Title: "Ana görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium, ProjeID: proje.ID, CreatedAt: now, UpdatedAt: now},
		{ID: "ai-sub", Title: "Alt görev", Status: constants.TaskStatusPending, Priority: constants.PriorityLow, ProjeID: proje.ID, ParentID: "ai-task", CreatedAt: now, UpdatedAt: now},
	} {
		require.NoError(t, kaynak.GorevKaydet(ctx, task))
	}
	eklenen := []*gorev.AIInteraction{
		{GorevID: "ai-sub", ActionType: "set_active", Timestamp: time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC)},
		{GorevID: "ai-task", ActionType: "viewed", Context: `{"assistant":"one"}`, Timestamp: time.Date(2026, 3, 4, 11, 30, 0, 0, time.UTC)},
		{GorevID: "ai-task", ActionType: "updated", Context: `{"assistant":"two"}`, Timestamp: time.Date(2026, 3, 5, 9, 15, 0, 0, time.UTC)},
	}
	require.NoError(t, kaynak.AIInteraksiyonlariEkle(ctx, eklenen))

	// Only an export that asks for the AI context holds it
	kaynakIs := gorev.YeniIsYonetici(kaynak)
	options := gorev.DefaultExportOptions("")
	data, err := kaynakIs.ExportData(ctx, options)
	require.NoError(t, err)
	require.Empty(t, data.AIContext)

	options.IncludeAIContext = true
	data, err = kaynakIs.ExportData(ctx, options)
	require.NoError(t, err)
	require.Equal(t, interactionTaskIDs(eklenen), interactionTaskIDs(data.AIContext))
	for i := range eklenen {
		assertInteractionCarried(t, eklenen[i], data.AIContext[i])
	}

	path := filepath.Join(t.TempDir(), "with-ai-context.json")
	options.OutputPath = path
	require.NoError(t, kaynakIs.SaveExportToFile(ctx, data, options))

	// In another workspace the interactions follow the tasks to the IDs they got there
	hedef := newImportTestVeriYonetici(t)
	sonuc, err := gorev.YeniIsYonetici(hedef).ImportData(ctx, gorev.DefaultImportOptions(path))
	require.NoError(t, err)
	require.True(t, sonuc.Success, "errors: %v", sonuc.Errors)
	require.Empty(t, sonuc.Warnings)

	// The IDs the two tasks have in the workspace, found by their titles
	idler := func() []string {
		allTasks, err := hedef.GorevListele(ctx, nil)
		require.NoError(t, err)
		idOfTitle := make(map[string]string, len(allTasks))
		for _, task := range allTasks {
			idOfTitle[task.Title] = task.ID
		}
		return []string{idOfTitle["Ana görev"], idOfTitle["Alt görev"]}
	}
	require.NotEqual(t, "ai-task", idler()[0], "the tasks got new IDs")

	assertCarried := func() {
		interactions, err := hedef.GorevAIInteraksiyonlariGetir(ctx, idler())
		require.NoError(t, err)
		require.Len(t, interactions, len(eklenen))
		for i, interaction := range interactions {
			assertInteractionCarried(t, eklenen[i], interaction)
		}
	}
	assertCarried()

	// A file that is imported again adds nothing, whether its tasks are kept or
	// overwritten: they keep their history, so that the file cannot double it
	for _, cozum := range []string{"skip", "overwrite"} {
		secenekler := gorev.DefaultImportOptions(path)
		secenekler.ConflictResolution = cozum
		sonuc, err = gorev.YeniIsYonetici(hedef).ImportData(ctx, secenekler)
		require.NoError(t, err)
		require.True(t, sonuc.Success, "errors: %v", sonuc.Errors)
		assertCarried()
	}
}

// TestAIInteraksiyonlariEkleWritesAllOrNothing checks that an interaction the table
// refuses is not paid for with the ones before it
func TestAIInteraksiyonlariEkleWritesAllOrNothing(t *testing.T) {
	ctx := context.Background()
	vy := newImportTestVeriYonetici(t)
	now := time.Now()
	require.NoError(t, vy.GorevKaydet(ctx, &gorev.Gorev{ID: "task", Title: "Görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium, CreatedAt: now, UpdatedAt: now}))

	// The table knows no such action
	err := vy.AIInteraksiyonlariEkle(ctx, []*gorev.AIInteraction{
		{GorevID: "task", ActionType: "viewed", Timestamp: now},
		{GorevID: "task", ActionType: "teleported", Timestamp: now},
	})
	require.Error(t, err)

	interactions, err := vy.AIInteractionlariGetir(ctx, 10)
	require.NoError(t, err)
	require.Empty(t, interactions)
}

// interactionTaskIDs lists the tasks the interactions are about, in their order
func interactionTaskIDs(interactions []*gorev.AIInteraction) []string {
	ids := make([]string, len(interactions))
	for i, interaction := range interactions {
		ids[i] = interaction.GorevID
	}
	return ids
}

// assertInteractionCarried checks that an interaction is the one that was stored
// before: the action, the context and the moment, which the store rounds
func assertInteractionCarried(t *testing.T, carried *gorev.AIInteraction, stored *gorev.AIInteraction) {
	t.Helper()

	require.Equal(t, carried.ActionType, stored.ActionType)
	require.Equal(t, carried.Context, stored.Context)
	require.WithinDuration(t, carried.Timestamp, stored.Timestamp, time.Second)
}
