package main

import (
	"path/filepath"
	"testing"

	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// noDatabaseAnywhere puts the process in a directory of the test, under a home
// directory of the test, where no database is: not next to the directory of the
// process and in its parents, not under the home directory, not where GOREV_DB_PATH
// or GOREV_ROOT names one
func noDatabaseAnywhere(t *testing.T) string {
	t.Helper()
	testinghelpers.UseTempHome(t)
	dir := t.TempDir()
	testinghelpers.Chdir(t, dir)
	t.Setenv("GOREV_DB_PATH", "")
	t.Setenv("GOREV_ROOT", "")
	return dir
}

// commandsWhichRead are the commands of `gorev mcp` which need a database and make
// none, with the arguments each needs to run
var commandsWhichRead = []struct {
	name string
	of   func() *cobra.Command
	args []string
}{
	{"projects", createMCPProjectsCommand, nil},
	{"list-tasks", createMCPListTasksCommand, nil},
	{"task-detail", createMCPTaskDetailCommand, []string{"550e8400-e29b-41d4-a716-446655440000"}},
	{"call", createMCPCallCommand, []string{"ozet_goster"}},
}

// TestACommandOfTheMcpNeedsADatabase pins that a command of `gorev mcp` which finds
// no database says so and how to make one, and makes none itself. The commands made
// an empty database in the directory they were called in
func TestACommandOfTheMcpNeedsADatabase(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	dir := noDatabaseAnywhere(t)

	for _, lang := range []string{"en", "tr"} {
		require.NoError(t, i18n.SetLanguage(lang))
		for _, command := range commandsWhichRead {
			t.Run(lang+" "+command.name, func(t *testing.T) {
				printed, err := tryCommand(t, command.of(), command.args...)
				assert.Empty(t, printed)
				assert.EqualError(t, err, i18n.T("error.databaseNotFound"))
			})
		}
	}
	assert.NoFileExists(t, filepath.Join(dir, "gorev.db"), "no database was made in the directory of the process")

	t.Run("a path which names no database yet", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "nowhere", "gorev.db")
		t.Setenv("GOREV_DB_PATH", missing)

		printed, err := tryCommand(t, createMCPProjectsCommand())
		assert.Empty(t, printed)
		assert.EqualError(t, err, i18n.T("error.databaseNotFound"))
		assert.NoFileExists(t, filepath.Dir(missing), "neither the database nor its directory was made")
	})

	t.Run("gorev init makes the database the commands read then", func(t *testing.T) {
		t.Setenv("GOREV_DB_PATH", "")
		captureStdout(t, func() { require.NoError(t, initWorkspaceDatabase(false)) })

		_, err := tryCommand(t, createMCPProjectsCommand())
		require.NoError(t, err)
	})
}
