package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	"github.com/spf13/cobra"
)

func createMCPProxyCommand() *cobra.Command {
	var debugMode bool

	cmd := &cobra.Command{
		Use:     "mcp-proxy",
		Short:   i18n.T("cli.mcpProxy"),
		Long:    i18n.T("cli.mcpProxyLong"),
		Example: i18n.T("cli.mcpProxyExamples"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMCPProxy(debugMode)
		},
	}

	cmd.Flags().BoolVar(&debugMode, "debug", false, i18n.T("flags.debugLogging"))

	return cmd
}

func runMCPProxy(debug bool) error {
	// 1. Detect or start daemon
	if debug {
		log.SetOutput(os.Stderr) // Send logs to stderr so stdout is clean for MCP protocol
		log.Printf("[MCP Proxy] Starting MCP proxy...")
	}

	daemonURL, err := getOrStartDaemon()
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.daemonAccessFailed"), err)
	}

	if debug {
		log.Printf("[MCP Proxy] Daemon URL: %s", daemonURL)
	}

	// 2. Auto-detect workspace
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.workingDirFailed"), err)
	}

	workspacePath := findWorkspaceRoot(cwd)
	if debug {
		log.Printf("[MCP Proxy] Workspace path: %s", workspacePath)
	}

	// 3. Register workspace with daemon
	workspaceCtx, err := registerWorkspaceWithDaemon(daemonURL, workspacePath, debug)
	if err != nil {
		return err
	}

	if debug {
		log.Printf("[MCP Proxy] Workspace registered:")
		log.Printf("  ID: %s", workspaceCtx.ID)
		log.Printf("  Name: %s", workspaceCtx.Name)
		log.Printf("  Path: %s", workspaceCtx.Path)
		log.Printf("[MCP Proxy] Ready to forward MCP messages")
	}

	// 4. Start MCP proxy (stdio ↔ HTTP bridge)
	proxy := mcp.NewProxy(daemonURL, workspaceCtx, debug)
	return proxy.Serve() // Blocking - reads from stdin, writes to stdout
}

// findWorkspaceRoot walks up directory tree to find .gorev/ directory
func findWorkspaceRoot(startPath string) string {
	current := startPath

	for {
		gorevDir := filepath.Join(current, ".gorev")
		if _, err := os.Stat(gorevDir); err == nil {
			return current
		}

		parent := filepath.Dir(current)
		if parent == current {
			// Reached filesystem root, fallback to home
			home, err := os.UserHomeDir()
			if err != nil {
				return startPath // Last resort
			}
			return home
		}

		current = parent
	}
}

// registerWorkspaceWithDaemon registers workspace with daemon and returns workspace context
func registerWorkspaceWithDaemon(daemonURL, workspacePath string, debug bool) (*mcp.WorkspaceContext, error) {
	body := map[string]string{
		"path": workspacePath,
		"name": filepath.Base(workspacePath),
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.requestMarshalFailed"), err)
	}

	if debug {
		log.Printf("[MCP Proxy] Registering workspace: %s", filepath.Base(workspacePath))
	}

	resp, err := http.Post(
		daemonURL+"/api/v1/workspaces/register",
		"application/json",
		bytes.NewReader(data),
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.workspaceRegisterFailed"), err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(i18n.T("error.workspaceRegisterStatus", map[string]interface{}{"Status": resp.StatusCode}))
	}

	var result struct {
		WorkspaceID string `json:"workspace_id"`
		Workspace   struct {
			Name string `json:"name"`
			Path string `json:"path"`
		} `json:"workspace"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.responseParseFailed"), err)
	}

	return &mcp.WorkspaceContext{
		ID:   result.WorkspaceID,
		Name: result.Workspace.Name,
		Path: result.Workspace.Path,
	}, nil
}
