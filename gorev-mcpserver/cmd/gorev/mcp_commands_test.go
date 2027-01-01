package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Setup test environment
func setupTestEnvironment(t *testing.T) {
	// Initialize i18n for tests
	require.NoError(t, i18n.Initialize())
}

// Test the main MCP command creation
func TestCreateMCPCommand(t *testing.T) {
	setupTestEnvironment(t)

	cmd := createMCPCommand()

	assert.Equal(t, "mcp", cmd.Use)
	assert.NotEmpty(t, cmd.Short)
	assert.NotEmpty(t, cmd.Long)

	// Check that subcommands are added (check exact Use strings)
	expectedSubcommands := []string{"list", "call <tool> [param=value...]", "list-tasks", "create-task --template=<template-id-or-alias>", "task-detail <task-id>", "projects"}
	actualSubcommands := make([]string, len(cmd.Commands()))
	for i, subcmd := range cmd.Commands() {
		actualSubcommands[i] = subcmd.Use
	}

	for _, expected := range expectedSubcommands {
		assert.Contains(t, actualSubcommands, expected, "Missing subcommand: %s", expected)
	}
}

// Test shortcut commands structure
func TestMCPListTasksCommand(t *testing.T) {
	setupTestEnvironment(t)

	cmd := createMCPListTasksCommand()

	assert.Equal(t, "list-tasks", cmd.Use)
	assert.NotEmpty(t, cmd.Short)

	// Check flags
	assert.True(t, cmd.Flags().Lookup("all-projects") != nil)
	assert.True(t, cmd.Flags().Lookup("status") != nil)
	assert.True(t, cmd.Flags().Lookup("limit") != nil)
	assert.True(t, cmd.Flags().Lookup("offset") != nil)
}

func TestMCPCreateTaskCommand(t *testing.T) {
	setupTestEnvironment(t)

	cmd := createMCPCreateTaskCommand()

	assert.Equal(t, "create-task --template=<template-id-or-alias>", cmd.Use)
	assert.NotEmpty(t, cmd.Short)

	// Check flags
	assert.True(t, cmd.Flags().Lookup("title") != nil)
	assert.True(t, cmd.Flags().Lookup("description") != nil)
	assert.True(t, cmd.Flags().Lookup("priority") != nil)
	assert.True(t, cmd.Flags().Lookup("value") != nil)
	// The task goes to the active project: the tool has no project parameter
	assert.Nil(t, cmd.Flags().Lookup("project"))
}

func TestMCPTaskDetailCommand(t *testing.T) {
	setupTestEnvironment(t)

	cmd := createMCPTaskDetailCommand()

	assert.Equal(t, "task-detail <task-id>", cmd.Use)
	assert.NotEmpty(t, cmd.Short)
	assert.NotNil(t, cmd.Args, "Command should have Args validation")
}

func TestMCPProjectsCommand(t *testing.T) {
	setupTestEnvironment(t)

	cmd := createMCPProjectsCommand()

	assert.Equal(t, "projects", cmd.Use)
	assert.NotEmpty(t, cmd.Short)
}

// Test JSON output flag functionality
func TestMCPCallCommandJSONOutputFlag(t *testing.T) {
	setupTestEnvironment(t)

	cmd := createMCPCallCommand()

	// Test that the JSON flag exists and can be set
	assert.True(t, cmd.Flags().Lookup("json") != nil)

	err := cmd.Flags().Set("json", "true")
	assert.NoError(t, err)

	flagValue, err := cmd.Flags().GetBool("json")
	assert.NoError(t, err)
	assert.True(t, flagValue)
}

// Test debug mode global flag
func TestDebugModeFlag(t *testing.T) {
	setupTestEnvironment(t)

	cmd := createMCPCommand()

	// Test that debug flag exists
	assert.True(t, cmd.PersistentFlags().Lookup("debug") != nil)

	// Test setting debug flag
	err := cmd.PersistentFlags().Set("debug", "true")
	assert.NoError(t, err)

	flagValue, err := cmd.PersistentFlags().GetBool("debug")
	assert.NoError(t, err)
	assert.True(t, flagValue)
}

// Test the template creation command integration (structure only, no actual execution)
// englishProcess initializes the bundles and answers in English for the rest of the
// test, so that the texts of the answers can be named
func englishProcess(t *testing.T) {
	t.Helper()
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	require.NoError(t, i18n.SetLanguage("en"))
}

// workspaceWithTemplates points the commands at a database of their own for the rest
// of the test, with the default templates and a project that is active
func workspaceWithTemplates(t *testing.T) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "gorev.db")
	t.Setenv("GOREV_DB_PATH", dbPath)

	captureStdout(t, func() { require.NoError(t, initTemplates()) })

	iy, cleanup := isYoneticiAt(t, dbPath)
	project, err := iy.ProjeOlustur(context.Background(), "CLI Test Project", "The commands try their tools here")
	require.NoError(t, err)
	require.NoError(t, iy.AktifProjeAyarla(context.Background(), project.ID))
	cleanup()
	return dbPath
}

func isYoneticiAt(t *testing.T, dbPath string) (*gorev.IsYonetici, func()) {
	t.Helper()
	vy, err := openVeriYonetici(dbPath)
	require.NoError(t, err)
	return gorev.YeniIsYonetici(vy), func() { _ = vy.Kapat() }
}

// tasksOf returns every task of the workspace
func tasksOf(t *testing.T, dbPath string) []*gorev.Gorev {
	t.Helper()
	iy, cleanup := isYoneticiAt(t, dbPath)
	defer cleanup()
	tasks, err := iy.GorevListele(context.Background(), map[string]interface{}{})
	require.NoError(t, err)
	return tasks
}

// runCommand runs the command with the arguments and returns what it printed
func runCommand(t *testing.T, cmd *cobra.Command, args ...string) string {
	t.Helper()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)
	return captureStdout(t, func() { require.NoError(t, cmd.Execute()) })
}

// TestMCPCreateTaskCreatesTheTask pins that "mcp create-task" fills the fields of the
// template by their names, the flags as well as --value, and that the task lands in
// the active project. The command sent the values under names no template has, so
// every call answered that the required fields were missing
func TestMCPCreateTaskCreatesTheTask(t *testing.T) {
	englishProcess(t)
	dbPath := workspaceWithTemplates(t)

	printed := runCommand(t, createMCPCreateTaskCommand(),
		"--template", "bug",
		"--title", "Login fails",
		"--description", "The login page answers 404",
		"--priority", constants.PriorityHigh,
		"--value", "module=auth",
		"--value", "environment=production",
		"--value", "steps=Open the login page",
		"--value", "expected=A form",
		"--value", "actual=404",
	)
	assert.Contains(t, printed, i18n.T("messages.templateTaskCreated"), printed)

	tasks := tasksOf(t, dbPath)
	require.Len(t, tasks, 1)
	assert.Contains(t, tasks[0].Title, "Login fails")
	assert.Contains(t, tasks[0].Description, "The login page answers 404")
	assert.Equal(t, constants.PriorityHigh, tasks[0].Priority)

	// A field the template needs and nothing gives is named by the tool, and the
	// command fails with that message
	cmd := createMCPCreateTaskCommand()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--template", "bug", "--title", "Only a title", "--description", "Short"})
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "module, environment, steps, expected, actual")
	assert.Len(t, tasksOf(t, dbPath), 1, "nothing is created without the required fields")

	// A value that is no name=value is refused before anything is opened
	cmd.SetArgs([]string{"--template", "bug", "--title", "Login fails", "--description", "Short", "--value", "module"})
	assert.EqualError(t, cmd.Execute(), i18n.T("error.fieldValueExpected", map[string]interface{}{"Value": "module"}))
}

// TestMCPCreateTaskWithoutPriorityTakesTheDefaultOfTheTemplate pins that a
// create-task without --priority does not invent one: the priority of the
// security template only takes yuksek and defaults to it, so a task from it
// without the flag is created with yuksek instead of being refused for orta
func TestMCPCreateTaskWithoutPriorityTakesTheDefaultOfTheTemplate(t *testing.T) {
	englishProcess(t)
	dbPath := workspaceWithTemplates(t)

	printed := runCommand(t, createMCPCreateTaskCommand(),
		"--template", "security",
		"--title", "Injection in the login form",
		"--description", "The form takes SQL in the user field",
		"--value", "vulnerability_type=SQL Injection",
		"--value", "severity=critical",
		"--value", "affected_components=Login form",
		"--value", "potential_impact=Every account",
		"--value", "mitigation_steps=Parameterize the query",
		"--value", "testing_requirements=A penetration test",
	)
	assert.Contains(t, printed, i18n.T("messages.templateTaskCreated"), printed)

	tasks := tasksOf(t, dbPath)
	require.Len(t, tasks, 1)
	assert.Equal(t, constants.PriorityHigh, tasks[0].Priority)
}

// TestMCPListTasksFlagsReachTheTool pins that the flags of "mcp list-tasks" are the
// parameters of gorev_listele. The command sent them under names the tool does not
// take, and its numbers as text, so no flag had an effect
func TestMCPListTasksFlagsReachTheTool(t *testing.T) {
	englishProcess(t)
	dbPath := workspaceWithTemplates(t)

	var first string
	for i, title := range []string{"First task", "Second task"} {
		print := runCommand(t, createMCPCreateTaskCommand(),
			"--template", "bug", "--title", title, "--description", "Two tasks for the list",
			"--value", "module=auth", "--value", "environment=production", "--value", "steps=Open it",
			"--value", "expected=A form", "--value", "actual=An error")
		assert.Contains(t, print, i18n.T("messages.templateTaskCreated"), print)
		if i == 0 {
			first = tasksOf(t, dbPath)[0].ID
		}
	}
	require.NoError(t, callMCPTool("gorev_guncelle", map[string]interface{}{
		constants.ParamID: first, constants.ParamStatus: constants.TaskStatusCompleted,
	}))

	// By status: only the completed task
	printed := runCommand(t, createMCPListTasksCommand(), "--status", constants.TaskStatusCompleted)
	assert.Contains(t, printed, "First task")
	assert.NotContains(t, printed, "Second task")

	// By limit: one task of the two
	printed = runCommand(t, createMCPListTasksCommand(), "--limit", "1")
	assert.NotEqual(t, strings.Contains(printed, "First task"), strings.Contains(printed, "Second task"), printed)
}

// captureStdout returns what fn printed to the standard output
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	original := os.Stdout
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = writer
	defer func() { os.Stdout = original }()

	done := make(chan string)
	go func() {
		printed, _ := io.ReadAll(reader)
		done <- string(printed)
	}()

	fn()
	require.NoError(t, writer.Close())
	os.Stdout = original
	return <-done
}

// TestMCPListCommandListsTheRegisteredTools pins that the command line lists the
// tools that exist, the ones the registry registers, and none of the tools that
// were replaced, with the texts of the process language
func TestMCPListCommandListsTheRegisteredTools(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(lang))
			cmd := createMCPListCommand()

			printed := captureStdout(t, func() {
				require.NoError(t, cmd.RunE(cmd, nil))
			})

			tools := mcp.ListTools()
			require.NotEmpty(t, tools)
			for _, tool := range tools {
				assert.Contains(t, printed, "\n"+tool.Name+"\n", tool.Name)
			}
			assert.NotContains(t, printed, "gorev_altgorev_olustur")
			assert.Contains(t, printed, i18n.T("display.availableTools")+"\n")
			assert.Contains(t, printed, "  "+i18n.T("display.parameters")+":\n")
			assert.Contains(t, printed, "  "+i18n.T("display.requiredParams")+": id\n")

			// The parameter of the detail tool is listed with its description
			detail := -1
			for i, tool := range tools {
				if tool.Name == "gorev_detay" {
					detail = i
				}
			}
			require.NotEqual(t, -1, detail, "gorev_detay is registered")
			id, ok := tools[detail].InputSchema.Properties["id"].(map[string]interface{})
			require.True(t, ok)
			assert.Contains(t, printed, "    - id (string): "+id["description"].(string)+"\n")
		})
	}
}

// TestMCPCommandsFailWhenTheToolAnswersAnError pins that a command of `gorev mcp`
// fails with the message of its tool when the tool answers an error, so that a script
// sees the failure. The commands printed the message and exited with 0
func TestMCPCommandsFailWhenTheToolAnswersAnError(t *testing.T) {
	englishProcess(t)
	workspaceWithTemplates(t)

	// run runs the command and returns what it printed and its error
	run := func(cmd *cobra.Command, args ...string) (printed string, err error) {
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(args)
		printed = captureStdout(t, func() { err = cmd.Execute() })
		return printed, err
	}

	t.Run("a status the tool does not offer", func(t *testing.T) {
		printed, err := run(createMCPListTasksCommand(), "--status", "not-a-status")
		require.EqualError(t, err,
			"invalid value for field 'status': 'not-a-status'. Valid values: beklemede, devam_ediyor, tamamlandi, iptal")
		assert.Empty(t, printed, "the message of the tool is the error, not the output")
	})

	t.Run("a task that is not there", func(t *testing.T) {
		_, err := run(createMCPTaskDetailCommand(), "550e8400-e29b-41d4-a716-446655440000")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("with --json the answer is printed and the command fails all the same", func(t *testing.T) {
		printed, err := run(createMCPCallCommand(), "gorev_listele", "status=not-a-status", "--json")
		require.EqualError(t, err,
			"invalid value for field 'status': 'not-a-status'. Valid values: beklemede, devam_ediyor, tamamlandi, iptal")
		assert.Contains(t, printed, `"isError": true`)
	})
}

// TestMCPCommandsRefuseBadInput pins that the mcp commands name what the caller
// got wrong before anything is opened, in both languages
func TestMCPCommandsRefuseBadInput(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(lang))

			t.Run("values is not a JSON object", func(t *testing.T) {
				cmd := createMCPCallCommand()
				cmd.SetOut(io.Discard)
				cmd.SetErr(io.Discard)
				cmd.SetArgs([]string{"templateden_gorev_olustur", constants.ParamValues + `={baslik:"Test"}`})
				err := cmd.Execute()
				require.Error(t, err)
				assert.True(t, strings.HasPrefix(err.Error(),
					i18n.T("error.valueNotObject", map[string]interface{}{"Name": constants.ParamValues})+":"), err.Error())
				var syntax *json.SyntaxError
				assert.True(t, errors.As(err, &syntax), "the cause stays reachable: %v", err)
			})

			t.Run("create-task without a template", func(t *testing.T) {
				cmd := createMCPCreateTaskCommand()
				cmd.SetOut(io.Discard)
				cmd.SetErr(io.Discard)
				require.EqualError(t, cmd.Execute(), i18n.T("error.templateRequired"))
			})
		})
	}
}
