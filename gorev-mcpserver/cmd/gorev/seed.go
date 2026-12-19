package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"unicode/utf8"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/spf13/cobra"
)

var (
	seedLang    string
	seedMinimal bool
	seedForce   bool
)

// createSeedCommand creates the seed-test-data CLI command
func createSeedCommand() *cobra.Command {
	seedCmd := &cobra.Command{
		Use:     "seed-test-data",
		Short:   i18n.T("cli.seedTestData"),
		Long:    i18n.T("cli.seedTestDataLong"),
		Example: i18n.T("cli.seedTestDataExamples"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSeedTestData(cmd.OutOrStdout())
		},
	}

	seedCmd.Flags().StringVar(&seedLang, "lang", "tr", i18n.T("flags.seedLanguage"))
	seedCmd.Flags().BoolVar(&seedMinimal, "minimal", false, i18n.T("flags.seedMinimal"))
	seedCmd.Flags().BoolVar(&seedForce, "force", false, i18n.T("flags.seedForce"))

	return seedCmd
}

// seedStatusIcons are the icons the report of the seed puts before the status of
// a task; a status it does not know has none
var seedStatusIcons = map[string]string{
	constants.TaskStatusPending:    constants.EmojiStatusPending,
	constants.TaskStatusInProgress: constants.EmojiStatusInProgress,
	constants.TaskStatusCompleted:  constants.EmojiStatusCompleted,
	constants.TaskStatusCancelled:  constants.EmojiStatusCancelled,
}

// runSeedTestData fills the database with sample data and reports to w, as it goes,
// what it uses and what it made
func runSeedTestData(w io.Writer) error {
	report := &lines{w: w}

	// Find or create database
	dbPath := findOrCreateTestDatabase()
	if dbPath == "" {
		return errors.New(i18n.T("error.databasePathUnknown"))
	}

	report.printf("%s\n", i18n.T("cli.seedUsingDatabase", map[string]interface{}{"Path": dbPath}))

	// Ensure directory exists
	dbDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.failedToCreateDirectory", map[string]interface{}{"Path": dbDir}), err)
	}

	veriYonetici, _, err := openVeriYonetici(dbPath)
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.dbInitFailed"), err)
	}
	defer func() { _ = veriYonetici.Kapat() }()

	// Create default templates if not exist
	if err := veriYonetici.VarsayilanTemplateleriOlustur(context.Background()); err != nil {
		log.Printf("%s", i18n.T("messages.seedTemplatesFailed", map[string]interface{}{"Error": err}))
	}

	// Create IsYonetici
	isYonetici := gorev.YeniIsYonetici(veriYonetici)

	// Configure seeder
	config := &testinghelpers.SeederConfig{
		Language:        seedLang,
		WorkspaceID:     "", // Local mode
		IncludeSubtasks: !seedMinimal,
		IncludeDeps:     !seedMinimal,
		Minimal:         seedMinimal,
	}

	// Check if data already exists
	if !seedForce {
		existingTasks, err := isYonetici.GorevListele(context.Background(), nil)
		if err == nil && len(existingTasks) > 0 {
			return errors.New(i18n.T("error.seedDatabaseNotEmpty", map[string]interface{}{"Count": len(existingTasks)}))
		}
	}

	mode := i18n.T("cli.seedModeFull")
	if seedMinimal {
		mode = i18n.T("cli.seedModeMinimal")
	}
	report.printf("%s\n", i18n.T("cli.seedSeeding"))
	report.printf("   %s\n", i18n.T("display.language", map[string]interface{}{"Language": seedLang}))
	report.printf("   %s\n", i18n.T("display.mode", map[string]interface{}{"Mode": mode}))

	// Create seeder and seed data
	seeder := testinghelpers.NewTestDataSeeder(isYonetici, config)
	result, err := seeder.SeedAll()
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.seedFailed"), err)
	}

	// Print summary
	report.printf("\n%s\n", i18n.T("cli.seedCompleted"))
	writeSeedSummary(report, result)

	// Print project details
	report.printf("\n%s\n", i18n.T("cli.seedProjectsCreated"))
	for i, p := range result.Projects {
		report.printf("   %d. %s (ID: %s)\n", i+1, p.Name, p.ID)
	}

	// Print task summary by status, in a fixed order
	statusCounts := make(map[string]int)
	for _, task := range result.Tasks {
		statusCounts[task.Status]++
	}
	report.printf("\n%s\n", i18n.T("cli.seedTasksByStatus"))
	for _, status := range slices.Sorted(maps.Keys(statusCounts)) {
		report.printf("   %s %s: %d\n", seedStatusIcons[status], status, statusCounts[status])
	}

	report.printf("\n%s\n", i18n.T("cli.seedStartHint"))
	report.printf("%s\n", i18n.T("cli.seedWebUIHint"))
	return report.err
}

// writeSeedSummary writes how many projects, tasks, subtasks and dependencies the
// seed made, their labels at the same column
func writeSeedSummary(report *lines, result *testinghelpers.SeedResult) {
	report.printf("%s\n", i18n.T("cli.seedSummaryTitle"))
	counts := []struct {
		label string
		count int
	}{
		{i18n.T("display.projects"), len(result.Projects)},
		{i18n.T("display.tasks"), len(result.Tasks)},
		{i18n.T("display.subtasks"), len(result.Subtasks)},
		{i18n.T("display.dependencies"), len(result.Dependencies)},
	}
	width := 0
	for _, entry := range counts {
		width = max(width, utf8.RuneCountInString(entry.label))
	}
	for _, entry := range counts {
		report.printf("%s: %d\n", padRight(entry.label, width), entry.count)
	}
}

// lines writes a report line by line and remembers the first line it could not
// write, so that the report is one error at the end
type lines struct {
	w   io.Writer
	err error
}

// printf writes a line of the report unless an earlier one could not be written
func (l *lines) printf(format string, args ...any) {
	if l.err == nil {
		_, l.err = fmt.Fprintf(l.w, format, args...)
	}
}

// findOrCreateTestDatabase finds an existing database or determines where to create one
func findOrCreateTestDatabase() string {
	// 1. Check GOREV_DB_PATH environment variable
	if dbPath := os.Getenv("GOREV_DB_PATH"); dbPath != "" {
		return dbPath
	}

	// 2. Check for workspace database in current directory
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}

	workspaceDBPath := filepath.Join(cwd, ".gorev", "gorev.db")
	if _, err := os.Stat(workspaceDBPath); err == nil {
		return workspaceDBPath
	}

	// 3. Check home directory
	homeDir, err := os.UserHomeDir()
	if err == nil {
		homeDBPath := filepath.Join(homeDir, ".gorev", "gorev.db")
		if _, err := os.Stat(homeDBPath); err == nil {
			return homeDBPath
		}
	}

	// 4. Create new workspace database in current directory
	return workspaceDBPath
}
