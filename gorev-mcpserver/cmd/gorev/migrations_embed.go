package main

import (
	"io/fs"

	"github.com/msenol/gorev/internal/veri"
)

// getEmbeddedMigrationsFS returns the migrations embedded in the binary. This lets the
// binary work without migration files next to it.
func getEmbeddedMigrationsFS() (fs.FS, error) {
	return veri.MigrationsFS()
}
