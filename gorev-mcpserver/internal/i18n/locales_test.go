package i18n

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The locale files live in the module two levels above this package: the tests read
// them, and the sources that use the keys, from there.
const moduleRoot = "../.."

// localeFiles names the nested and the flat file of each language
var localeFiles = map[string][2]string{
	"tr": {"tr.json", "tr_flat.json"},
	"en": {"en.json", "en_flat.json"},
}

// placeholder matches a template field such as {{.Name}}
var placeholder = regexp.MustCompile(`\{\{\s*\.(\w+)\s*\}\}`)

func readLocale(t *testing.T, name string) map[string]any {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(moduleRoot, "internal", "i18n", "locales", name))
	require.NoError(t, err)
	var messages map[string]any
	require.NoError(t, json.Unmarshal(raw, &messages), name)
	return messages
}

// stringLocale reads a flat locale file as the map of keys to messages
func stringLocale(t *testing.T, lang string) map[string]string {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(moduleRoot, "internal", "i18n", "locales", localeFiles[lang][1]))
	require.NoError(t, err)
	var messages map[string]string
	require.NoError(t, json.Unmarshal(raw, &messages))
	return messages
}

// flattenLocale turns a nested locale into the dotted keys that the flat files use
func flattenLocale(nested map[string]any, prefix string, out map[string]string) error {
	for key, value := range nested {
		id := key
		if prefix != "" {
			id = prefix + "." + key
		}
		switch v := value.(type) {
		case map[string]any:
			if err := flattenLocale(v, id, out); err != nil {
				return err
			}
		case string:
			out[id] = v
		default:
			return fmt.Errorf("%s is a %T, not a message", id, value)
		}
	}
	return nil
}

func sortedKeys(messages map[string]string) []string {
	keys := make([]string, 0, len(messages))
	for key := range messages {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func placeholders(message string) []string {
	found := placeholder.FindAllStringSubmatch(message, -1)
	names := make([]string, 0, len(found))
	for _, match := range found {
		names = append(names, match[1])
	}
	sort.Strings(names)
	return names
}

func TestNestedAndFlatLocalesAgree(t *testing.T) {
	for lang, files := range localeFiles {
		t.Run(lang, func(t *testing.T) {
			nested := map[string]string{}
			require.NoError(t, flattenLocale(readLocale(t, files[0]), "", nested))
			assert.Equal(t, nested, stringLocale(t, lang))
		})
	}
}

func TestLocalesHaveTheSameKeys(t *testing.T) {
	turkish, english := stringLocale(t, "tr"), stringLocale(t, "en")
	onlyTurkish, onlyEnglish := []string{}, []string{}
	for _, key := range sortedKeys(turkish) {
		if _, ok := english[key]; !ok {
			onlyTurkish = append(onlyTurkish, key)
		}
	}
	for _, key := range sortedKeys(english) {
		if _, ok := turkish[key]; !ok {
			onlyEnglish = append(onlyEnglish, key)
		}
	}
	assert.Empty(t, onlyTurkish, "keys without an English message")
	assert.Empty(t, onlyEnglish, "keys without a Turkish message")
}

func TestLocalesHaveTheSamePlaceholders(t *testing.T) {
	turkish, english := stringLocale(t, "tr"), stringLocale(t, "en")
	for _, key := range sortedKeys(turkish) {
		if _, ok := english[key]; !ok {
			continue // TestLocalesHaveTheSameKeys reports it
		}
		assert.Equal(t, placeholders(turkish[key]), placeholders(english[key]), "%s", key)
	}
}

func TestNoLocaleKeyIsRepeated(t *testing.T) {
	for _, files := range localeFiles {
		for _, name := range files {
			t.Run(name, func(t *testing.T) {
				raw, err := os.ReadFile(filepath.Join(moduleRoot, "internal", "i18n", "locales", name))
				require.NoError(t, err)
				repeated, err := repeatedKeys(raw)
				require.NoError(t, err)
				assert.Empty(t, repeated, "of a repeated key only the last message is read")
			})
		}
	}
}

// repeatedKeys returns every key that an object of a JSON file lists twice, as the
// dotted key of the nested locale. A parser that maps keys to messages keeps the
// last message of a repeated key without a word about the one it drops
func repeatedKeys(raw []byte) ([]string, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	var repeated []string
	var value, object, array func(path string) error

	value = func(path string) error {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		delim, isDelim := token.(json.Delim)
		if !isDelim {
			return nil
		}
		if delim == '[' {
			return array(path)
		}
		return object(path)
	}
	object = func(path string) error {
		seen := map[string]bool{}
		for decoder.More() {
			token, err := decoder.Token()
			if err != nil {
				return err
			}
			key := token.(string)
			id := key
			if path != "" {
				id = path + "." + key
			}
			if seen[key] {
				repeated = append(repeated, id)
			}
			seen[key] = true
			if err := value(id); err != nil {
				return err
			}
		}
		_, err := decoder.Token()
		return err
	}
	array = func(path string) error {
		for decoder.More() {
			if err := value(path); err != nil {
				return err
			}
		}
		_, err := decoder.Token()
		return err
	}

	if err := value(""); err != nil {
		return nil, err
	}
	return repeated, nil
}

func TestEveryKeyTheCodeUsesIsTranslated(t *testing.T) {
	require.NoError(t, Initialize())
	turkish, english := stringLocale(t, "tr"), stringLocale(t, "en")

	uses := keyUsesOf(t)
	require.NotEmpty(t, uses, "the sources of the module use translation keys")
	for _, use := range uses {
		if use.key != "" {
			if _, ok := turkish[use.key]; !ok {
				t.Errorf("%s: %s has no Turkish message", use.where, use.key)
			}
			if _, ok := english[use.key]; !ok {
				t.Errorf("%s: %s has no English message", use.where, use.key)
			}
			continue
		}
		if !matchesAny(turkish, use) {
			t.Errorf("%s: no Turkish key is %s", use.where, use)
		}
		if !matchesAny(english, use) {
			t.Errorf("%s: no English key is %s", use.where, use)
		}
	}
}

// matchesAny says whether a locale has a key of the form prefix + anything + suffix
func matchesAny(messages map[string]string, use keyUse) bool {
	for key := range messages {
		if strings.HasPrefix(key, use.prefix) && strings.HasSuffix(key, use.suffix) {
			return true
		}
	}
	return false
}

// keyUse is one translation key that the code asks for, and where it does so. When
// an argument of a helper was not a literal the key is open: prefix and suffix
// delimit it, and any key between them satisfies the use.
type keyUse struct {
	key    string
	prefix string
	suffix string
	where  string
}

func (u keyUse) String() string {
	if u.key != "" {
		return u.key
	}
	return u.prefix + "*" + u.suffix
}

// sourceFile is a parsed non-test file of the module
type sourceFile struct {
	dir    string // relative to the module root
	path   string // relative to the module root
	fset   *token.FileSet
	file   *ast.File
	isI18n bool // a file of this package
}

func (s sourceFile) where(node ast.Node) string {
	return fmt.Sprintf("%s:%d", s.path, s.fset.Position(node.Pos()).Line)
}

func parseModule(t *testing.T) []sourceFile {
	t.Helper()

	var sources []sourceFile
	err := filepath.WalkDir(moduleRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "node_modules", "vendor", "binaries":
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(moduleRoot, path)
		if err != nil {
			return err
		}
		dir := filepath.Dir(rel)
		sources = append(sources, sourceFile{dir: dir, path: rel, fset: fset, file: file, isI18n: dir == "internal/i18n"})
		return nil
	})
	require.NoError(t, err)
	return sources
}

// i18nFunction returns the name of the function of this package that a call calls
func i18nFunction(call *ast.CallExpr) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "i18n" {
		return "", false
	}
	return sel.Sel.Name, true
}

// stringLiteral returns the value of a string literal expression
func stringLiteral(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	return value, err == nil
}

// keyOf returns the expression that a call of T or TWithLang gives as the key
func keyOf(call *ast.CallExpr) (ast.Expr, bool) {
	name, _ := i18nFunction(call)
	if name == "T" && len(call.Args) >= 1 {
		return call.Args[0], true
	}
	if name == "TWithLang" && len(call.Args) >= 2 {
		return call.Args[1], true
	}
	return nil, false
}

// forwardingFunctions returns, for every function of the module that passes one of
// its own parameters on as the key of T or TWithLang, the index of that parameter
// among the call arguments. gorev.invalidInput is such a function.
func forwardingFunctions(sources []sourceFile) map[string]int {
	forwarding := map[string]int{}
	for _, source := range sources {
		for _, decl := range source.file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Recv != nil {
				continue
			}
			index := 0
			for _, param := range fn.Type.Params.List {
				for _, name := range param.Names {
					if passesKeyOn(fn.Body, name) {
						forwarding[source.dir+"/"+fn.Name.Name] = index
					}
					index++
				}
			}
		}
	}
	return forwarding
}

// passesKeyOn says whether the body calls T or TWithLang with the parameter as the key
func passesKeyOn(body *ast.BlockStmt, param *ast.Ident) bool {
	passes := false
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if name, ok := i18nFunction(call); !ok || (name != "T" && name != "TWithLang") {
			return true
		}
		key, ok := keyOf(call)
		if !ok {
			return true
		}
		if ident, ok := key.(*ast.Ident); ok && ident.Name == param.Name {
			passes = true
		}
		return true
	})
	return passes
}

// keyUsesOf returns the keys that the non-test sources of the module use: the
// literal keys of T and TWithLang, the keys that the helpers of this package build
// from their arguments, and the keys that callers give to a forwarding function.
func keyUsesOf(t *testing.T) []keyUse {
	t.Helper()

	sources := parseModule(t)
	forwarding := forwardingFunctions(sources)

	var uses []keyUse
	for _, source := range sources {
		ast.Inspect(source.file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			if name, ok := i18nFunction(call); ok {
				if name == "T" || name == "TWithLang" {
					if key, ok := keyOf(call); ok {
						if literal, isLiteral := stringLiteral(key); isLiteral {
							uses = append(uses, keyUse{key: literal, where: source.where(call)})
						}
					}
					return true
				}
				// The helpers call each other inside this package; the rules
				// describe what each of them asks for.
				if !source.isI18n && len(call.Args) > 1 {
					uses = append(uses, helperUses(call.Args[1:], name, source.where(call))...)
				}
				return true
			}
			ident, ok := call.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			index, ok := forwarding[source.dir+"/"+ident.Name]
			if !ok || index >= len(call.Args) {
				return true
			}
			if key, ok := stringLiteral(call.Args[index]); ok {
				uses = append(uses, keyUse{key: key, where: source.where(call)})
			}
			return true
		})
	}
	sort.Slice(uses, func(i, j int) bool {
		if uses[i].where != uses[j].where {
			return uses[i].where < uses[j].where
		}
		return uses[i].String() < uses[j].String()
	})
	return uses
}

// helperRule says which keys a helper of this package builds from its arguments:
// every template has as many %s marks as there are indexes, and the argument at
// each index fills one mark. The language, the first argument, is never one of them.
type helperRule struct {
	templates []string
	indexes   [][]int
}

func fixed(templates ...string) helperRule {
	rule := helperRule{templates: templates}
	for range templates {
		rule.indexes = append(rule.indexes, nil)
	}
	return rule
}

// helperUses resolves the rule of a helper against the arguments of a call
func helperUses(args []ast.Expr, name string, where string) []keyUse {
	if name == "TParam" {
		return paramUses(args, where)
	}
	rule, ok := helperRules[name]
	if !ok {
		return nil
	}
	var uses []keyUse
	for i, template := range rule.templates {
		use, ok := resolve(args, template, rule.indexes[i])
		if ok {
			use.where = where
			uses = append(uses, use)
		}
	}
	return uses
}

// resolve fills the marks of a template with the arguments at the indexes. A mark
// whose argument is not a literal opens the key: the part before its first open
// mark is the prefix, the part after its last open mark the suffix. A mark whose
// argument the call does not give (a variadic one) leaves the template unused.
func resolve(args []ast.Expr, template string, indexes []int) (keyUse, bool) {
	parts := strings.Split(template, "%s")
	values := make([]string, len(indexes))
	open := false
	for i, index := range indexes {
		if index >= len(args) {
			return keyUse{}, false
		}
		value, literal := stringLiteral(args[index])
		values[i] = value
		open = open || !literal
	}
	if !open {
		key := parts[0]
		for i, value := range values {
			key += value + parts[i+1]
		}
		return keyUse{key: key}, true
	}

	first, last := -1, -1
	for i, index := range indexes {
		if _, literal := stringLiteral(args[index]); !literal {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	prefix := parts[0]
	for i := 0; i < first; i++ {
		prefix += values[i] + parts[i+1]
	}
	suffix := parts[last+1]
	for i := last + 1; i < len(indexes); i++ {
		suffix = values[i] + parts[i+1] + suffix
	}
	return keyUse{prefix: prefix, suffix: suffix}, true
}

// paramUses follows TParam: it asks for the description of the parameter when the
// bundle has one, else for the common description of the field, else it has
// nothing to translate and answers the name of the parameter.
func paramUses(args []ast.Expr, where string) []keyUse {
	specific, ok := resolve(args, "tools.params.descriptions.%s", []int{0})
	if !ok {
		return nil
	}
	common, _ := resolve(args, "common.fields.%s", []int{0})
	if specific.key == "" {
		specific.where, common.where = where, where
		return []keyUse{specific, common}
	}
	switch {
	case HasKey(specific.key):
		specific.where = where
		return []keyUse{specific}
	case HasKey(common.key):
		common.where = where
		return []keyUse{common}
	}
	// Nothing to translate: the specific key names what is missing
	specific.where = where
	return []keyUse{specific}
}

// keyed returns the rule of a helper with one template that takes one argument
func keyed(template string, index int) helperRule {
	return helperRule{templates: []string{template}, indexes: [][]int{{index}}}
}

// ofEntity returns the rule of a helper with a fixed key and the name of the
// entity, its first argument after the language
func ofEntity(template string) helperRule {
	return helperRule{templates: []string{template, "common.entities.%s"}, indexes: [][]int{nil, {0}}}
}

var helperRules = buildHelperRules()

// buildHelperRules lists what every helper of helpers.go asks for
func buildHelperRules() map[string]helperRule {
	label := func(index int) helperRule { return keyed("common.labels.%s", index) }
	rules := map[string]helperRule{
		"TCommon":                    keyed("common.%s", 0),
		"TValidation":                keyed("common.validation.%s", 0),
		"BuildFieldDescription":      {templates: []string{"common.prefixes.%s", "common.entities.%s", "common.patterns.new_field"}, indexes: [][]int{{0}, {1}, nil}},
		"BuildIDDescription":         fixed("common.fields.task_id", "common.fields.id_base"),
		"BuildPaginationDescription": keyed("common.pagination.%s_pattern", 0),
		"BuildPrefixedDescription":   keyed("common.prefixes.%s", 0),
		"GetCommonSuffix":            keyed("common.suffixes.%s", 0),
		"GetEntityName":              keyed("common.entities.%s", 0),
		"FormatParameterRequired":    fixed("common.suffixes.required"),
		"FormatInvalidValue":         fixed("common.suffixes.invalid"),
		"TRequiredParam":             fixed("common.validation.required"),
		"TRequiredArray":             fixed("common.validation.required_array"),
		"TRequiredObject":            fixed("common.validation.required_object"),
		"TEntityNotFound":            ofEntity("common.validation.not_found"),
		"TEntityNotFoundByID":        ofEntity("common.validation.not_found_id"),
		"TOperationFailed":           {templates: []string{"common.operations.%s_failed", "common.entities.%s"}, indexes: [][]int{{0}, {1}}},
		"TSuccess":                   {templates: []string{"common.success.%s", "common.entities.%s"}, indexes: [][]int{{0}, {1}}},
		"TInvalidValue":              fixed("common.validation.invalid_value"),
		"TInvalidStatus":             fixed("common.validation.invalid_status"),
		"TInvalidPriority":           fixed("common.validation.invalid_priority"),
		"TInvalidDate":               fixed("common.validation.invalid_date"),
		"TInvalidFormat":             fixed("common.validation.invalid_format"),
		"TFieldID":                   {templates: []string{"common.fields.id_descriptions.%s_%s"}, indexes: [][]int{{0, 1}}},
		"TTaskCount":                 {templates: []string{"common.fields.task_count.%s", "common.fields.defaults.default_%s"}, indexes: [][]int{{0}, {1}}},
		"TProjectField":              keyed("common.fields.project.project_%s", 0),
		"TSubtaskField":              keyed("common.fields.subtask.%s", 0),
		"TCommaSeparated":            fixed("common.fields.patterns.comma_separated"),
		"TWithFormat":                fixed("common.fields.patterns.with_format"),
		"TFilePath":                  keyed("common.fields.patterns.file_path.%s", 0),
		"TTemplate":                  keyed("common.fields.patterns.template.%s", 0),
		"TBatch":                     keyed("common.fields.patterns.batch.%s", 0),
		"TLabel":                     label(0),
		"TMarkdownLabel":             label(0),
		"TMarkdownHeader":            label(1),
		"TMarkdownBold":              label(0),
		"TMarkdownSection":           label(1),
		"TCount":                     label(0),
		"TDuration":                  label(0),
		"TListItem":                  label(0),
		"TStatus":                    fixed("common.status.pending", "common.status.in_progress", "common.status.completed", "common.status.cancelled"),
		"TPriority":                  fixed("common.priority.low", "common.priority.medium", "common.priority.high"),
	}

	// The operation helpers name the operation and take the entity as their argument
	for _, operation := range []string{"create", "update", "delete", "fetch", "save", "set", "init", "check", "query", "process", "list", "edit", "add", "remove", "read", "parse", "convert"} {
		rules[helperName(operation)+"Failed"] = ofEntity("common.operations." + operation + "_failed")
	}
	// The success helpers name the success and take the entity as their argument
	for _, success := range []string{"created", "updated", "deleted", "set", "removed", "added", "moved", "edited"} {
		rules[helperName(success)] = ofEntity("common.success." + success)
	}
	return rules
}

// helperName turns "create" into the "TCreate" of TCreateFailed
func helperName(word string) string {
	return "T" + strings.ToUpper(word[:1]) + word[1:]
}
