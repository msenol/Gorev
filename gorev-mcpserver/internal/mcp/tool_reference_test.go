package mcp

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
)

// The documents that describe the MCP tools live in the repository, three levels
// above this package. Each states the tools, their parameters and the values of an
// enumerated parameter, and each has to agree with what the registry defines.
const repositoryRoot = "../../.."

// toolDocuments are the documents the test reads, by their path in the repository
var toolDocuments = []string{
	"docs/api/MCP_TOOLS_REFERENCE.md",
	"docs/guides/user/mcp-tools.md",
	"gorev-mcpserver/docs/mcp-araclari.md",
}

// toolHeading matches the heading of a tool section: the name of the tool alone or
// after its number, followed by nothing or by a remark
var toolHeading = regexp.MustCompile(`^#{2,4} (?:\d+\.\s*)?([a-z][a-z0-9_]*)(?:\s.*)?$`)

// parameterList matches the line that opens the parameter list of a tool: a bold
// label or a heading, with nothing else on the line
var parameterList = regexp.MustCompile(`^(?:\*\*(?:Parameters|Parametreler):?\*\*|#{3,4} (?:Parameters|Parametreler)):?\s*$`)

// leadingNames match the names a parameter bullet starts with, in backticks
var leadingNames = regexp.MustCompile("^((?:`[^`]+`\\s*,\\s*)*`[^`]+`)")

// backticked matches a word in backticks
var backticked = regexp.MustCompile("`([^`]+)`")

// parenthesized matches a group in parentheses
var parenthesized = regexp.MustCompile(`\(([^()]*)\)`)

// identifierList matches a list of identifiers separated by a vertical bar
var identifierList = regexp.MustCompile(`^([a-z0-9_]+(?:\|[a-z0-9_]+)*)$`)

// documentedParameter is a parameter as a document states it
type documentedParameter struct {
	name   string
	values []string // the values the document lists for it, else nil
}

// documentedTool is a tool as a document states it
type documentedTool struct {
	parameters []documentedParameter // the first parameter list of its section
	lists      int                   // how many parameter lists its section has
}

// TestToolDocumentsAgreeWithTheRegistry pins that the documents describe the tools
// the registry registers, with the parameters of their schemas and the values of
// their enums: a document that names a parameter the schema does not have sends an
// assistant into a refusal, one that leaves a property out hides it.
func TestToolDocumentsAgreeWithTheRegistry(t *testing.T) {
	s := server.NewMCPServer("test", "1.0.0")
	NewToolRegistry(&Handlers{}).RegisterAllTools(s)
	registered := registeredTools(t, s)

	for _, path := range toolDocuments {
		t.Run(path, func(t *testing.T) {
			documented := parseToolDocument(t, path)

			var missing, unknown []string
			for name := range registered {
				if _, ok := documented[name]; !ok {
					missing = append(missing, name)
				}
			}
			for name := range documented {
				if _, ok := registered[name]; !ok {
					unknown = append(unknown, name)
				}
			}
			if len(missing) > 0 || len(unknown) > 0 {
				t.Errorf("%s: tools unknown to the registry: %v; tools missing from the document: %v",
					path, listed(unknown), listed(missing))
			}

			for name, tool := range registered {
				if doc, ok := documented[name]; ok {
					compareParameters(t, path, name, tool, doc)
				}
			}
		})
	}
}

// compareParameters checks the parameters a document lists for a tool against the
// properties of the schema the registry defines for it
func compareParameters(t *testing.T, path, tool string, registered mcp.Tool, doc documentedTool) {
	t.Helper()

	if doc.lists > 1 {
		t.Errorf("%s: %s: the section has %d parameter lists, the test reads the first", path, tool, doc.lists)
	}

	properties := registered.InputSchema.Properties
	var missing, unknown []string
	seen := make(map[string]bool, len(doc.parameters))
	for _, param := range doc.parameters {
		if seen[param.name] {
			t.Errorf("%s: %s: %s is listed twice", path, tool, param.name)
		}
		seen[param.name] = true
		if _, ok := properties[param.name]; !ok {
			unknown = append(unknown, param.name)
		}
	}
	for name := range properties {
		if !seen[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 || len(unknown) > 0 {
		t.Errorf("%s: %s: parameters unknown to the schema: %v; parameters missing from the document: %v",
			path, tool, listed(unknown), listed(missing))
	}

	for _, param := range doc.parameters {
		raw, ok := properties[param.name]
		if !ok {
			continue
		}
		schema, ok := raw.(map[string]interface{})
		require.True(t, ok, "%s: %s: the property %s is not a schema", path, tool, param.name)
		enum := enumOf(t, path, tool, param.name, schema)
		switch {
		case enum != nil && param.values == nil:
			t.Errorf("%s: %s: %s lists no values, the schema offers %v", path, tool, param.name, listed(enum))
		case enum == nil && param.values != nil:
			t.Errorf("%s: %s: %s lists %v, the schema has no enum: values in parentheses belong to an enumerated parameter",
				path, tool, param.name, param.values)
		case enum != nil && !sameValues(enum, param.values):
			t.Errorf("%s: %s: %s lists %v, the schema offers %v", path, tool, param.name, param.values, listed(enum))
		}
	}
}

// enumOf returns the values the schema of a property enumerates, else nil. The
// server hands the tools of the registry over as they are, so an enum is the list
// of texts the registry builds.
func enumOf(t *testing.T, path, tool, param string, schema map[string]interface{}) []string {
	t.Helper()

	raw, hasEnum := schema["enum"]
	if !hasEnum {
		return nil
	}
	enum, ok := raw.([]string)
	require.True(t, ok, "%s: %s: the enum of %s is a %T, not a list of texts", path, tool, param, raw)
	if len(enum) == 0 {
		return nil
	}
	return enum
}

// parseToolDocument reads what a document states about the tools: a section per
// tool heading, with the parameter list of the tool
func parseToolDocument(t *testing.T, path string) map[string]documentedTool {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(repositoryRoot, path))
	require.NoError(t, err)

	sections := map[string][]string{}
	var name string
	for _, line := range outsideFences(strings.Split(string(raw), "\n")) {
		if heading := toolHeading.FindStringSubmatch(line); heading != nil {
			name = heading[1]
		}
		if name != "" {
			sections[name] = append(sections[name], line)
		}
	}

	tools := make(map[string]documentedTool, len(sections))
	for name, lines := range sections {
		parameters, lists := documentedParameters(lines)
		tools[name] = documentedTool{parameters: parameters, lists: lists}
	}
	return tools
}

// outsideFences drops the lines inside code fences: a document shows the calls and
// the answers of a tool in fenced blocks, which say nothing about its parameters
func outsideFences(lines []string) []string {
	kept := make([]string, 0, len(lines))
	inFence := false
	for _, line := range lines {
		if strings.HasPrefix(line, "```") {
			inFence = !inFence
			continue
		}
		if !inFence {
			kept = append(kept, line)
		}
	}
	return kept
}

// documentedParameters reads the parameter lists of a tool section. The first list
// is the parameters of the tool: bullets under a bold label, or the rows of a table
// under a heading.
func documentedParameters(lines []string) ([]documentedParameter, int) {
	var opens []int
	for i, line := range lines {
		if parameterList.MatchString(line) {
			opens = append(opens, i)
		}
	}
	if len(opens) == 0 {
		return nil, 0
	}

	body := lines[opens[0]+1:]
	for len(body) > 0 && strings.TrimSpace(body[0]) == "" {
		body = body[1:]
	}
	if len(body) == 0 {
		return nil, len(opens)
	}
	if strings.HasPrefix(body[0], "|") {
		return tableParameters(body), len(opens)
	}
	return bulletParameters(body), len(opens)
}

// bulletParameters reads the parameter bullets of a list: each starts with a name
// in backticks; an indented line continues the bullet before it. The list ends at
// the first line that is neither.
func bulletParameters(lines []string) []documentedParameter {
	var parameters []documentedParameter
	bullet := ""
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "- "):
			if bullet != "" {
				parameters = append(parameters, bulletParameter(bullet)...)
			}
			bullet = line[2:]
		case strings.HasPrefix(line, " ") && bullet != "":
			bullet += " " + strings.TrimSpace(line)
		default:
			if bullet != "" {
				parameters = append(parameters, bulletParameter(bullet)...)
			}
			return parameters
		}
	}
	if bullet != "" {
		parameters = append(parameters, bulletParameter(bullet)...)
	}
	return parameters
}

// bulletParameter reads one parameter bullet: the names it starts with, each with
// the values the bullet lists after the group that marks it
func bulletParameter(bullet string) []documentedParameter {
	names := leadingNames.FindString(bullet)
	if names == "" {
		return nil
	}
	var parameters []documentedParameter
	for _, name := range backticked.FindAllStringSubmatch(names, -1) {
		parameters = append(parameters, documentedParameter{name: name[1], values: valuesListed(bullet, true)})
	}
	return parameters
}

// tableParameters reads the parameter rows of a table: the name in the first cell,
// the values anywhere in the row. The header and the separator have no name.
func tableParameters(lines []string) []documentedParameter {
	var parameters []documentedParameter
	for _, line := range lines {
		if !strings.HasPrefix(line, "|") {
			break
		}
		cells := tableCells(line)
		if len(cells) == 0 {
			continue
		}
		if name := backticked.FindStringSubmatch(cells[0]); name != nil {
			parameters = append(parameters, documentedParameter{name: name[1], values: valuesListed(strings.Join(cells, " "), false)})
		}
	}
	return parameters
}

// tableCells splits a table row into its cells. A bar escaped as \| is part of a
// cell, which is how a cell lists values.
func tableCells(row string) []string {
	const escaped = "\x00"
	parts := strings.Split(strings.ReplaceAll(row, `\|`, escaped), "|")
	parts = parts[1 : len(parts)-1] // a row opens and closes with a bar
	cells := make([]string, 0, len(parts))
	for _, part := range parts {
		cells = append(cells, strings.ReplaceAll(strings.TrimSpace(part), escaped, "|"))
	}
	return cells
}

// valuesListed returns the values a parameter lists, else nil: the first list of
// identifiers in parentheses, after the group that marks a bullet (that it is
// required or optional, or the action it belongs to). A document states the values
// of an enumerated parameter this way and no other, so a parenthesized identifier
// under a parameter without an enum is a failure.
func valuesListed(text string, marked bool) []string {
	for i, group := range parenthesized.FindAllStringSubmatch(text, -1) {
		if marked && i == 0 {
			continue
		}
		if list := identifierList.FindStringSubmatch(group[1]); list != nil {
			return strings.Split(list[1], "|")
		}
	}
	return nil
}

// sameValues says whether two lists hold the same values, whatever their order
func sameValues(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// listed returns the names sorted, for a message
func listed(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	return slices.Sorted(slices.Values(names))
}
