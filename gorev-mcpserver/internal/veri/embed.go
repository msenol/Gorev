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
func MigrationsFS() fs.FS {
	migrations, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		// fs.Sub fails only on an invalid path, and "migrations" is a valid
		// path the embed declares above: unreachable
		panic("veri: the embedded migrations: " + err.Error())
	}
	return migrations
}
