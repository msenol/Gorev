package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// The binary has to carry the migrations of the repository: it once carried a copy
// under cmd/gorev that lacked the migrations the tests ran with. What it embeds is
// compared with the directory that holds them, file by file.
func TestGetEmbeddedMigrationsFS(t *testing.T) {
	migrations, err := getEmbeddedMigrationsFS()
	require.NoError(t, err)

	embedded, err := fs.ReadDir(migrations, ".")
	require.NoError(t, err)
	require.NotEmpty(t, embedded)

	// Both listings are sorted by name
	directory := filepath.Join("..", "..", "internal", "veri", "migrations")
	onDisk, err := os.ReadDir(directory)
	require.NoError(t, err)

	names := make([]string, 0, len(onDisk))
	for _, entry := range onDisk {
		names = append(names, entry.Name())
	}
	embeddedNames := make([]string, 0, len(embedded))
	for _, entry := range embedded {
		embeddedNames = append(embeddedNames, entry.Name())
	}
	require.Equal(t, names, embeddedNames)

	for _, name := range embeddedNames {
		want, err := os.ReadFile(filepath.Join(directory, name))
		require.NoError(t, err)

		got, err := fs.ReadFile(migrations, name)
		require.NoError(t, err)
		require.Equal(t, want, got, name)
	}
}
