package gorev

import (
	"context"
	"testing"
)

// The metadata of an export names the version of the build that wrote it and
// the schema version of the database it read, not the versions of v0.11.1
func TestAnExportNamesTheVersionOfTheBuildAndTheSchema(t *testing.T) {
	SetBuildVersion("v9.9.9-test")
	t.Cleanup(func() { SetBuildVersion("") })

	vy := openFileVeriYonetici(t)
	iy := YeniIsYonetici(vy)

	data, err := iy.ExportData(context.Background(), DefaultExportOptions(t.TempDir()+"/export.json"))
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if data.Version != "v9.9.9-test" {
		t.Errorf("export version = %q, want the version of the build", data.Version)
	}
	if data.Metadata.GorevVersion != "v9.9.9-test" {
		t.Errorf("metadata version = %q, want the version of the build", data.Metadata.GorevVersion)
	}

	sema, err := vy.SemaSurumu(context.Background())
	if err != nil {
		t.Fatalf("schema version: %v", err)
	}
	if sema == "" || sema == "1.9" {
		t.Errorf("schema version = %q, want the current one", sema)
	}
	if data.Metadata.DatabaseVersion != sema {
		t.Errorf("metadata database version = %q, want %q", data.Metadata.DatabaseVersion, sema)
	}
}
