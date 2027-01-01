package gorev

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// An import is atomic: when a step fails, the steps before it leave nothing
// behind. The file here carries a project and two templates under the same
// alias: the second template is refused, and the project its step had
// already written must not stay.
func TestAFailedImportLeavesNothingBehind(t *testing.T) {
	vy := openFileVeriYonetici(t)
	iy := YeniIsYonetici(vy)

	data := &ExportFormat{
		Version: "v0.19.0",
		Projects: []*Proje{
			{ID: "file-project", Name: "Project of the file"},
		},
		Templates: []*GorevTemplate{
			{ID: "one", Name: "First", Alias: "same", LanguageCode: "tr", Active: true},
			{ID: "two", Name: "Second", Alias: "same", LanguageCode: "tr", Active: true},
		},
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("marshal the import file: %v", err)
	}
	path := filepath.Join(t.TempDir(), "import.json")
	if err := os.WriteFile(path, encoded, 0644); err != nil {
		t.Fatalf("write the import file: %v", err)
	}

	result, err := iy.ImportData(context.Background(), DefaultImportOptions(path))
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if result.Success {
		t.Fatalf("the import succeeded; want the second template refused")
	}
	if len(result.Errors) == 0 {
		t.Fatalf("the import failed without naming why: %+v", result)
	}
	if result.ImportedProjects != 0 || result.ImportedTemplates != 0 {
		t.Errorf("the import reports %d projects and %d templates written, want none after a rollback",
			result.ImportedProjects, result.ImportedTemplates)
	}

	projects, err := iy.VeriYonetici().ProjeleriGetir(context.Background())
	if err != nil {
		t.Fatalf("list projects: %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("the project of the failed import stayed: %d projects", len(projects))
	}
	if _, err := vy.TemplateIDVeyaAliasIleGetir(context.Background(), "same"); err == nil {
		t.Errorf("the first template of the failed import stayed")
	}
}
