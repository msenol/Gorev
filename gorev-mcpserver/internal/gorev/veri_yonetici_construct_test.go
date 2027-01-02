package gorev

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/msenol/gorev/internal/i18n"
)

// messagePrefix returns the part of a localized message that comes before its error. It
// lets a test check a message without depending on the language.
func messagePrefix(t *testing.T, key string) string {
	t.Helper()
	const marker = "<error>"
	prefix, _, found := strings.Cut(i18n.T(key, map[string]interface{}{"Error": marker}), marker)
	require.True(t, found, "%s does not show the error it is given", key)
	return prefix
}

// A data layer that cannot be set up is not handed out: the error names the step that
// failed, and the steps after it do not run.
func TestNewVeriYoneticiFailsAtTheStepThatBreaks(t *testing.T) {
	require.NoError(t, i18n.Initialize())

	t.Run("the database cannot be configured", func(t *testing.T) {
		// SQLite opens a directory lazily and fails on its first statement
		dbPath := filepath.Join(t.TempDir(), "not-a-database")
		require.NoError(t, os.Mkdir(dbPath, 0o755))

		vy, err := newVeriYonetici(dbPath, fstest.MapFS{}, nil, "")

		assert.Nil(t, vy)
		require.Error(t, err)
		// The message names the configuration and keeps the cause: the WAL mode it could not enable.
		// The configuration is the step before the migrations, so its failure is also the proof
		// that no migration ran on a database which could not be configured
		assert.True(t, strings.HasPrefix(err.Error(), messagePrefix(t, "error.dbConfigureFailed")), err.Error())
		assert.Contains(t, err.Error(), messagePrefix(t, "error.walModeFailed"))
	})

	t.Run("the migrations fail", func(t *testing.T) {
		// An empty filesystem holds no migration to run
		vy, err := newVeriYonetici(filepath.Join(t.TempDir(), "gorev.db"), fstest.MapFS{}, nil, "")

		assert.Nil(t, vy)
		require.Error(t, err)
		assert.EqualError(t, err, i18n.T("error.migrationFailed", map[string]interface{}{
			"Error": i18n.T("error.migrationFilesNotFound"),
		}))
	})
}
