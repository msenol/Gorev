package test

import (
	"io/fs"

	"github.com/msenol/gorev/internal/veri"
)

// getEmbeddedMigrationsFS returns the migrations embedded in the test binary. This
// ensures integration tests can always access migrations.
func getEmbeddedMigrationsFS() (fs.FS, error) {
	return veri.MigrationsFS()
}
