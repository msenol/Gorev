package constants

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestEveryNamedConstantIsUsed reads the string constants named in
// param_names.go and the Go sources of the module, and fails for every
// constant no source outside that file names: a constant which nothing
// reads eliminates no hardcoded string, it only looks as if it did.
func TestEveryNamedConstantIsUsed(t *testing.T) {
	names := namedConstants(t, "param_names.go")
	if len(names) == 0 {
		t.Fatal("param_names.go names no constant")
	}

	moduleRoot := "../.."
	var sources strings.Builder
	err := filepath.WalkDir(moduleRoot, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "node_modules", "vendor", "binaries":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || filepath.Base(path) == "param_names.go" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sources.Write(raw)
		sources.WriteByte('\n')
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	text := sources.String()

	var unused []string
	for _, name := range names {
		if !regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`).MatchString(text) {
			unused = append(unused, name)
		}
	}
	if len(unused) > 0 {
		t.Errorf("%d named constants are read nowhere outside param_names.go: %s",
			len(unused), strings.Join(unused, ", "))
	}
}

// namedConstants returns the names of the string constants a file declares
func namedConstants(t *testing.T, file string) []string {
	t.Helper()

	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, decl := range parsed.Decls {
		general, ok := decl.(*ast.GenDecl)
		if !ok || general.Tok != token.CONST {
			continue
		}
		for _, spec := range general.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, name := range value.Names {
				names = append(names, name.Name)
			}
		}
	}
	return names
}
