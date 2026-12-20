// Package veri holds the schema migrations of the database and embeds them for the binaries.
package veri

import (
	"embed"
	"io/fs"
)

// migrationsFS holds the migrations of the repository. It is the only copy: the server
// and its tests embed it from here, so a migration cannot be missing from one of them.
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

// MigrationsFS returns the embedded migrations, with every file directly at its name
// under the root.
func MigrationsFS() (fs.FS, error) {
	return fs.Sub(migrationsFS, "migrations")
}
