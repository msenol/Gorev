package mcp

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"sort"
	"strconv"
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
)

// TestCallToolDispatchesEveryRegisteredTool reads the tools of the registry
// against the switch which dispatches them, CallTool: a tool the registry
// registers but the switch does not dispatch is answered as unknown, and a
// case of the switch the registry does not register is dead code which
// looks reachable. (The REST bridge dispatches through this same switch.)
func TestCallToolDispatchesEveryRegisteredTool(t *testing.T) {
	s := server.NewMCPServer("test", "1.0.0")
	NewToolRegistry(&Handlers{}).RegisterAllTools(s)
	registered := registeredTools(t, s)

	called := switchCases(t, "handlers.go", "CallTool")
	var missing, extra []string
	for name := range registered {
		if !slices.Contains(called, name) {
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
