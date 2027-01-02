package mcp

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
)

// protocolMethods are the methods the bridge answers besides the tools: the
// handshake and the listings of the MCP protocol itself
var protocolMethods = map[string]bool{
	"initialize":                 true,
	"notifications/initialized":  true,
	"resources/list":             true,
	"resources/templates/list":   true,
	"tools/call":                 true,
	"tools/list":                 true,
}

// TestTheThreeListsOfTheToolsAgree reads the tools of the registry against
// the switches which dispatch them: CallTool, which the server of the binary
// calls, and dispatchMCPTool, which the REST bridge calls. A tool the
// registry registers but a switch does not dispatch is answered as unknown
// on that path, and a case of a switch the registry does not register is
// dead code which looks reachable.
func TestTheThreeListsOfTheToolsAgree(t *testing.T) {
	s := server.NewMCPServer("test", "1.0.0")
	NewToolRegistry(&Handlers{}).RegisterAllTools(s)
	registered := registeredTools(t, s)

	called := switchCases(t, "handlers.go", "CallTool")
	var missing, extra []string
	for name := range registered {
		if !contains(called, name) {
			missing = append(missing, name)
		}
	}
	for _, name := range called {
		if _, ok := registered[name]; !ok {
			extra = append(extra, name)
		}
	}
	if len(missing) > 0 || len(extra) > 0 {
		sort.Strings(missing)
		sort.Strings(extra)
		t.Errorf("CallTool dispatches other tools than the registry registers: missing %v, extra %v",
			missing, extra)
	}

	dispatched := switchCases(t, "../api/mcp_bridge.go", "dispatchMCPTool")
	for name := range registered {
		if !contains(dispatched, name) {
			t.Errorf("dispatchMCPTool dispatches no case for the registered tool %s", name)
		}
	}
	for _, name := range dispatched {
		if _, ok := registered[name]; !ok && !protocolMethods[name] {
			t.Errorf("dispatchMCPTool dispatches %s, which is neither a registered tool nor a protocol method of the bridge", name)
		}
	}
}

func contains(names []string, name string) bool {
	for _, candidate := range names {
		if candidate == name {
			return true
		}
	}
	return false
}

// switchCases returns the labels of the first switch of the named function
// in a source file of the module
func switchCases(t *testing.T, path, function string) []string {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	require.NoError(t, err)

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != function || fn.Body == nil {
			continue
		}

		var sw *ast.SwitchStmt
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			if sw != nil {
				return false
			}
			if stmt, ok := node.(*ast.SwitchStmt); ok {
				sw = stmt
				return false
			}
			return true
		})
		require.NotNil(t, sw, "%s has no switch", function)

		var labels []string
		for _, stmt := range sw.Body.List {
			clause, ok := stmt.(*ast.CaseClause)
			if !ok {
				continue
			}
			for _, expr := range clause.List {
				lit, ok := expr.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				value, err := strconv.Unquote(lit.Value)
				require.NoError(t, err)
				labels = append(labels, value)
			}
		}
		return labels
	}
	t.Fatalf("no function %s in %s", function, path)
	return nil
}
