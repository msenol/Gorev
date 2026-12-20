package main

import (
	"bytes"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/testing/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// uuidPattern matches the ID of a project or a task in the report of the seed
var uuidPattern = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// TestSeedTestData pins what the seed command reports in both languages: the
// database it fills, how many projects, tasks, subtasks and dependencies it made
// and in which statuses, and its refusal to fill a database twice without --force
func TestSeedTestData(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	// The values of the flags of the command, as the test leaves them
	previousLang, previousMinimal, previousForce := seedLang, seedMinimal, seedForce
	t.Cleanup(func() { seedLang, seedMinimal, seedForce = previousLang, previousMinimal, previousForce })

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(lang))
			// Each run fills a database of its own under this directory
			directory := t.TempDir()
			database := func(name string) string {
				dbPath := filepath.Join(directory, name)
				t.Setenv("GOREV_DB_PATH", dbPath)
				return dbPath
			}

			t.Run("minimal data", func(t *testing.T) {
				dbPath := database("minimal.db")
				seedLang, seedMinimal, seedForce = "en", true, false
				var out bytes.Buffer
				require.NoError(t, runSeedTestData(&out))
				assert.Equal(t,
					seedReport(dbPath, "en", true, fixtures.MinimalSampleProjects, fixtures.MinimalSampleTasks),
					uuidPattern.ReplaceAllString(out.String(), "<uuid>"))
			})

			t.Run("full data", func(t *testing.T) {
				dbPath := database("full.db")
				seedLang, seedMinimal, seedForce = "tr", false, false
				var out bytes.Buffer
				require.NoError(t, runSeedTestData(&out))
				assert.Equal(t,
					seedReport(dbPath, "tr", false, fixtures.SampleProjects, fixtures.SampleTasks),
					uuidPattern.ReplaceAllString(out.String(), "<uuid>"))
			})

			t.Run("a database that holds tasks is not filled again", func(t *testing.T) {
				dbPath := database("twice.db")
				seedLang, seedMinimal, seedForce = "tr", true, false
				var out bytes.Buffer
				require.NoError(t, runSeedTestData(&out))

				// The database is named before anything is made: the refusal comes after that line
				out.Reset()
				assert.EqualError(t, runSeedTestData(&out),
					i18n.T("error.seedDatabaseNotEmpty", map[string]interface{}{"Count": len(fixtures.MinimalSampleTasks)}))
				assert.Equal(t, i18n.T("cli.seedUsingDatabase", map[string]interface{}{"Path": dbPath})+"\n", out.String())

				// --force fills it again
				seedForce = true
				out.Reset()
				require.NoError(t, runSeedTestData(&out))
				assert.Equal(t, seedReport(dbPath, "tr", true, fixtures.MinimalSampleProjects, fixtures.MinimalSampleTasks),
					uuidPattern.ReplaceAllString(out.String(), "<uuid>"))
			})
		})
	}
}

// seedReport is the report of a seed in the language of the process: the data
// language, whether the minimal set was made, and the sample data it was made of
func seedReport(dbPath, dataLang string, minimal bool, projects []fixtures.SampleProject, tasks []fixtures.SampleTask) string {
	mode := i18n.T("cli.seedModeFull")
	if minimal {
		mode = i18n.T("cli.seedModeMinimal")
	}

	var report strings.Builder
	line := func(format string, args ...any) {
		_, _ = fmt.Fprintf(&report, format, args...)
	}
	line("%s\n", i18n.T("cli.seedUsingDatabase", map[string]interface{}{"Path": dbPath}))
	line("%s\n", i18n.T("cli.seedSeeding"))
	line("   %s\n", i18n.T("display.language", map[string]interface{}{"Language": dataLang}))
	line("   %s\n", i18n.T("display.mode", map[string]interface{}{"Mode": mode}))
	line("\n%s\n", i18n.T("cli.seedCompleted"))

	// The summary: every count behind its label, the labels at the same column
	subtasks := 0
	var count func([]fixtures.SampleSubtask) int
	count = func(hierarchy []fixtures.SampleSubtask) int {
		total := 0
		for _, subtask := range hierarchy {
			total += 1 + count(subtask.Children)
		}
		return total
	}
	if !minimal {
		subtasks = count(fixtures.SampleSubtasks)
	}
	dependencies := 0
	if !minimal {
		dependencies = len(fixtures.SampleDependencies)
	}
	summary := []struct {
		label string
		count int
	}{
		{i18n.T("display.projects"), len(projects)},
		{i18n.T("display.tasks"), len(tasks)},
		{i18n.T("display.subtasks"), subtasks},
		{i18n.T("display.dependencies"), dependencies},
	}
	line("%s\n", i18n.T("cli.seedSummaryTitle"))
	width := 0
	for _, entry := range summary {
		width = max(width, utf8.RuneCountInString(entry.label))
	}
	for _, entry := range summary {
		line("%s: %d\n", padRight(entry.label, width), entry.count)
	}

	line("\n%s\n", i18n.T("cli.seedProjectsCreated"))
	for i, project := range projects {
		name := project.NameTR
		if dataLang == "en" {
			name = project.NameEN
		}
		line("   %d. %s (ID: <uuid>)\n", i+1, name)
	}

	statuses := map[string]int{}
	for _, task := range tasks {
		statuses[task.Status]++
	}
	line("\n%s\n", i18n.T("cli.seedTasksByStatus"))
	for _, status := range slices.Sorted(maps.Keys(statuses)) {
		line("   %s %s: %d\n", seedStatusIcons[status], status, statuses[status])
	}

	line("\n%s\n", i18n.T("cli.seedStartHint"))
	line("%s\n", i18n.T("cli.seedWebUIHint"))
	return report.String()
}
