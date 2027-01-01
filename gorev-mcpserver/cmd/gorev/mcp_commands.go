package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	mcpgo "github.com/mark3labs/mcp-go/mcp"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	"github.com/spf13/cobra"
)

var debugMode bool

// mcpCommand creates the root mcp command
func createMCPCommand() *cobra.Command {
	mcpCmd := &cobra.Command{
		Use:   "mcp",
		Short: i18n.T("cli.mcpTest"),
		Long:  i18n.T("cli.mcpDescription"),
	}

	// Global debug flag
	mcpCmd.PersistentFlags().BoolVar(&debugMode, "debug", false, i18n.T("cli.debug"))

	// Add subcommands
	mcpCmd.AddCommand(
		createMCPListCommand(),
		createMCPCallCommand(),
		createMCPListTasksCommand(),
		createMCPCreateTaskCommand(),
		createMCPTaskDetailCommand(),
		createMCPProjectsCommand(),
	)

	return mcpCmd
}

// createMCPListCommand lists all available MCP tools
func createMCPListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: i18n.T("cli.list"),
		RunE: func(cmd *cobra.Command, args []string) error {
			// The tools the registry registers: what the server answers to tools/list
			tools := mcp.ListTools()

			fmt.Println(i18n.T("display.availableTools"))
			fmt.Println("=" + strings.Repeat("=", 50))

			for _, tool := range tools {
				fmt.Printf("\n%s\n", tool.Name)
				fmt.Printf("  %s\n", i18n.T("display.toolDescription", map[string]interface{}{"Description": tool.Description}))

				if len(tool.InputSchema.Properties) > 0 {
					fmt.Println("  " + i18n.T("display.parameters") + ":")
					for _, name := range slices.Sorted(maps.Keys(tool.InputSchema.Properties)) {
						schema, _ := tool.InputSchema.Properties[name].(map[string]interface{})
						fmt.Printf("    - %s (%v): %v\n", name, schema["type"], schema["description"])
					}
				}
				if len(tool.InputSchema.Required) > 0 {
					fmt.Println("  " + i18n.T("display.requiredParams") + ": " + strings.Join(tool.InputSchema.Required, ", "))
				}
			}

			return nil
		},
	}
}

// createMCPCallCommand calls a specific MCP tool
func createMCPCallCommand() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "call <tool> [param=value...]",
		Short: i18n.T("cli.call"),
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tool, err := toolNamed(args[0])
			if err != nil {
				return err
			}
			params, err := argumentsOf(tool, args[1:])
			if err != nil {
				return err
			}

			result, err := callTool(tool.Name, params)
			if err != nil {
				return err
			}
			return printToolResult(os.Stdout, result, jsonOutput)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, i18n.T("flags.jsonOutput"))
	return cmd
}

// Shortcut commands for common operations

func createMCPListTasksCommand() *cobra.Command {
	var allProjects bool
	var status string
	var limit, offset int

	cmd := &cobra.Command{
		Use:   "list-tasks",
		Short: i18n.T("cli.listTasks"),
		RunE: func(cmd *cobra.Command, args []string) error {
			// The parameters of gorev_listele, by the names of its schema
			params := map[string]interface{}{
				constants.ParamAllProjects: allProjects,
				constants.ParamLimit:       limit,
				constants.ParamOffset:      offset,
			}
			if status != "" {
				params[constants.ParamStatus] = status
			}
			return callMCPTool("gorev_listele", params)
		},
	}

	cmd.Flags().BoolVar(&allProjects, "all-projects", true, i18n.T("flags.allProjects"))
	cmd.Flags().StringVar(&status, "status", "", i18n.T("flags.statusFilter"))
	cmd.Flags().IntVar(&limit, "limit", 50, i18n.T("flags.maxTasks"))
	cmd.Flags().IntVar(&offset, "offset", 0, i18n.T("flags.offset"))

	return cmd
}

// createMCPCreateTaskCommand creates a task from a template: the flags fill the
// fields of the template by their names, and the task goes to the active project
func createMCPCreateTaskCommand() *cobra.Command {
	var templateID, title, description, priority string
	var values []string

	cmd := &cobra.Command{
		Use:   "create-task --template=<template-id-or-alias>",
		Short: i18n.T("cli.createTask"),
		Long:  i18n.T("cli.createTaskLong"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if templateID == "" {
				return errors.New(i18n.T("error.templateRequired"))
			}

			degerler := make(map[string]interface{})
			for name, value := range map[string]string{
				constants.ParamTitle:       title,
				constants.ParamDescription: description,
				constants.ParamPriority:    priority,
			} {
				if value != "" {
					degerler[name] = value
				}
			}
			for _, pair := range values {
				name, value, found := strings.Cut(pair, "=")
				if !found || name == "" {
					return errors.New(i18n.T("error.fieldValueExpected", map[string]interface{}{"Value": pair}))
				}
				degerler[name] = value
			}

			// The database is opened once: to read the template whose
			// defaults fill what the flags did not give (the priority of
			// the security template is yuksek; a hard-coded orta was
			// refused by it), and to call the tool on the same manager
			dbPath := findDatabasePath()
			if dbPath == "" {
				return errors.New(i18n.T("error.databaseNotFound"))
			}
			if debugMode {
				fmt.Fprintf(os.Stderr, "Debug: Using database: %s\n", dbPath)
			}
			veriYonetici, err := openVeriYonetici(dbPath)
			if err != nil {
				return fmt.Errorf("%s: %w", i18n.T("error.dataManagerCreate"), err)
			}
			defer func() { _ = veriYonetici.Kapat() }()

			fillTemplateDefaults(cmd.Context(), veriYonetici, degerler, templateID)

			params := map[string]interface{}{
				constants.ParamTemplateID: templateID,
				constants.ParamValues:     degerler,
			}
			if debugMode {
				fmt.Fprintf(os.Stderr, "Debug: Calling tool %s with params: %v\n", "templateden_gorev_olustur", params)
			}
			result, err := callToolOnManager(veriYonetici, "templateden_gorev_olustur", params)
			if err != nil {
				return err
			}
			return printToolResult(os.Stdout, result, false)
		},
	}

	cmd.Flags().StringVar(&templateID, "template", "", i18n.T("flags.templateIdOrAlias"))
	cmd.Flags().StringVar(&title, "title", "", i18n.T("flags.title"))
	cmd.Flags().StringVar(&description, "description", "", i18n.T("flags.taskDescription"))
	cmd.Flags().StringVar(&priority, "priority", "", i18n.T("flags.priority"))
	cmd.Flags().StringArrayVar(&values, "value", nil, i18n.T("flags.fieldValue"))

	return cmd
}

// fillTemplateDefaults gives every field of the template that degerler does
// not have the default the template gives it, as the Web UI submits the
// default it shows. It is a convenience before the tool call on the same
// manager, not a validation: the call itself checks the values and names
// what is missing or wrong, so a template this helper cannot read leaves
// the values as they are and the call reports it
func fillTemplateDefaults(ctx context.Context, veriYonetici *gorev.VeriYonetici, degerler map[string]interface{}, templateID string) {
	template, err := veriYonetici.TemplateIDVeyaAliasIleGetir(ctx, templateID)
	if err != nil {
		return
	}
	for _, alan := range template.Fields {
		if alan.Default == "" {
			continue
		}
		if _, given := degerler[alan.Name]; !given {
			degerler[alan.Name] = alan.Default
		}
	}
}

func createMCPTaskDetailCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "task-detail <task-id>",
		Short: i18n.T("cli.showTask"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			params := map[string]interface{}{
				"id": args[0],
			}
			return callMCPTool("gorev_detay", params)
		},
	}
}

func createMCPProjectsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "projects",
		Short: i18n.T("cli.listProjects"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return callMCPTool("proje_listele", map[string]interface{}{})
		},
	}
}

// callTool opens the database of the workspace, calls the tool in this process and
// returns its answer. A workspace which has no database yet is named as such: the
// commands of `gorev mcp` make none, `gorev init` does
func callTool(toolName string, params map[string]interface{}) (*mcpgo.CallToolResult, error) {
	dbPath := findDatabasePath()
	if dbPath == "" {
		return nil, errors.New(i18n.T("error.databaseNotFound"))
	}
	if debugMode {
		fmt.Fprintf(os.Stderr, "Debug: Using database: %s\n", dbPath)
		fmt.Fprintf(os.Stderr, "Debug: Calling tool %s with params: %v\n", toolName, params)
	}

	veriYonetici, err := openVeriYonetici(dbPath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.dataManagerCreate"), err)
	}
	defer func() { _ = veriYonetici.Kapat() }()

	return callToolOnManager(veriYonetici, toolName, params)
}

// callToolOnManager calls the tool on a data manager which is already open:
// a command which reads the database itself before calling (create-task
// reads its template to fill the defaults) opens it once and answers here
func callToolOnManager(veriYonetici *gorev.VeriYonetici, toolName string, params map[string]interface{}) (*mcpgo.CallToolResult, error) {
	handlers := mcp.YeniHandlers(gorev.YeniIsYonetici(veriYonetici))
	result, err := handlers.CallTool(toolName, params)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.toolCallFailed"), err)
	}
	return result, nil
}

// printToolResult prints what a tool answered: its text, or the whole answer as JSON.
// An answer that is an error fails the command with the message of the tool, so that
// a script sees the failure; with --json the answer is printed all the same
func printToolResult(w io.Writer, result *mcpgo.CallToolResult, asJSON bool) error {
	if !asJSON {
		if err := toolAnswerError(result); err != nil {
			return err
		}
		if text := mcp.TextOf(result); text != "" {
			_, err := fmt.Fprintln(w, text)
			return err
		}
		return nil
	}

	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.jsonOutputFailed"), err)
	}
	if _, err = fmt.Fprintln(w, string(encoded)); err != nil {
		return err
	}
	return toolAnswerError(result)
}

// toolAnswerError gives the error a command returns when its tool answered with an
// error: the message of the tool
func toolAnswerError(result *mcpgo.CallToolResult) error {
	if result == nil || !result.IsError {
		return nil
	}
	if text := mcp.TextOf(result); text != "" {
		return errors.New(text)
	}
	return errors.New(i18n.T("error.toolCallFailed"))
}

// callMCPTool calls the tool and prints the text of its answer
func callMCPTool(toolName string, params map[string]interface{}) error {
	result, err := callTool(toolName, params)
	if err != nil {
		return err
	}
	return printToolResult(os.Stdout, result, false)
}
