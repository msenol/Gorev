package constants

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestEveryNamedConstantIsUsed reads the constants this package declares
// against every identifier the Go sources of the module write, and fails
// for every constant nothing references beyond its own declaration: a
// constant which nothing reads eliminates no hardcoded value, it only
// looks as if it did. The reading is by identifier, not by text, so a
// mention in a comment or a string does not keep a constant alive.
func TestEveryNamedConstantIsUsed(t *testing.T) {
	declared, declarations := declaredConstants(t)
	if len(declared) == 0 {
		t.Fatal("the constants package declares no constant")
	}

	used := usedIdentifiers(t, "../..", declarations)

	var unused []string
	for name := range declared {
		if !used[name] {
			unused = append(unused, name)
		}
	}
	if len(unused) > 0 {
		t.Errorf("%d named constants are referenced nowhere beyond their declaration: %s",
			len(unused), strings.Join(unused, ", "))
	}
}

// declaredConstants returns the names of the constants the non-test files
// of this package declare, and the positions of their declarations
func declaredConstants(t *testing.T) (map[string]bool, map[string]bool) {
	t.Helper()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	names := map[string]bool{}
	positions := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			general, ok := decl.(*ast.GenDecl)
			if !ok || general.Tok != token.CONST {
				continue
			}
			for _, spec := range general.Specs {
				value, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, ident := range value.Names {
					names[ident.Name] = true
					positions[positionKey(fset, ident.NamePos)] = true
				}
			}
		}
	}
	return names, positions
}

// usedIdentifiers returns every identifier name the Go sources under root
// write anywhere but at one of the given declaration positions: the names
// a selector or a bare reference reads, in whatever package
func usedIdentifiers(t *testing.T, root string, declarations map[string]bool) map[string]bool {
	t.Helper()

	used := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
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
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if ident, ok := node.(*ast.Ident); ok && !declarations[positionKey(fset, ident.NamePos)] {
				used[ident.Name] = true
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return used
}

// positionKey identifies an identifier by the base name of its file and
// its byte offset in it, which is how a declaration read in one FileSet is
// recognized again in another
func positionKey(fset *token.FileSet, pos token.Pos) string {
	position := fset.Position(pos)
	return filepath.Base(position.Filename) + ":" + strconv.Itoa(position.Offset)
}
