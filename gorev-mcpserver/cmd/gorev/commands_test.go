package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The module lives two directories above this package; the repository around it
// holds the pages which show its commands
const (
	moduleRoot     = "../.."
	repositoryRoot = moduleRoot + "/.."
)

// skippedDirectories hold no page: the files of git, the worktrees of the agents,
// the dependencies, the output of the builds and the instance of VS Code which the
// tests of the extension download
var skippedDirectories = []string{".git", ".claude", "node_modules", "out", "dist", "binaries", ".vscode-test"}

// historicalDirectories hold the pages which show an older version or a design on
// purpose and say so by the name of their directory: release notes, reports and the
// pages kept for reference
var historicalDirectories = []string{"docs/legacy", "docs/releases", "docs/reports"}

// historicalFiles are the pages in their own right which show the commands or the
// version of an older release, or of a design, with the words at their top which say so
var historicalFiles = map[string]string{
	"CHANGELOG.md":                "All notable changes to Gorev will be documented in this file",
	"CHANGELOG_v0.14.1.md":        "Release notes of v0.14.1",
	"ROADMAP.md":                  "A record of the plan of September 2025",
	"docs/development/ROADMAP.md": "A record of the plan of September 2025",
	"docs/analysis/mcp-gorev-ai-perspective-analysis.md":              "Eski bir inceleme",
	"docs/architecture/architecture-v2.md":                            "not a description of the binary",
	"docs/architecture/technical-specification-v2.md":                 "not a description of the binary",
	"docs/debugging/DEBUG_CONNECTION_ISSUE.md":                        "A record of a debug made in July 2025",
	"docs/debugging/MCP_DEBUG_GUIDE.md":                               "A record of a debug made in July 2025",
	"docs/debugging/VS_CODE_CONNECTION_FIX_SUMMARY.md":                "A record of a fix made for v0.9.0",
	"docs/development/MULTI_WORKSPACE_IMPLEMENTATION.md":              "A record of the multi-workspace work made for v0.16.0",
	"docs/development/REFACTOR_ENGLISH_FIELDS.md":                     "Tamamlanmış bir işin kaydı",
	"docs/development/REST_API_MIGRATION_SUMMARY.md":                  "A record of the move to the REST API",
	"docs/development/TASKS.md":                                       "Eski bir yol haritasının kaydı",
	"docs/development/V0.16.0_PROGRESS_SUMMARY.md":                    "A record of the development of v0.16.0",
	"docs/development/V0.16.0_TEST_SUMMARY.md":                        "A record of the tests of v0.16.0",
	"docs/development/documentation-update-report-v0.11.1-phase10.md": "A record of a documentation update made for v0.11.1",
	"docs/development/documentation-update-report.md":                 "A record of a documentation update made for v0.11.1",
	"docs/development/documentation_update_v0.16.0.md":                "A record of a documentation update made for v0.16.0",
	"docs/development/dry-patterns-guide.md":                          "A historical guide",
	"docs/development/vscode-api-migration.md":                        "A record of a plan written for v0.17.0",
	"docs/guides/user/bug_fixes_testing_guide_v0.16.0.md":             "v0.16.0 için yazılmış bir test planının kaydı",
	"docs/guides/user/vscode-extension.md":                            "Eski bir sürümün kaydı",
	"docs/migration/v0.15-to-v0.16.md":                                "A historical guide",
	"docs/tasks/I18N_TRANSLATION_REFACTORING.md":                      "A record of the plan to move the texts to the i18n system",
	"gorev-mcpserver/docs/MIGRATION_GUIDE_v0.17.md":                   "A historical guide",
	"gorev-mcpserver/docs/TEMPLATE_TESTS_SUMMARY.md":                  "A record of the tests of the template system",
	"gorev-mcpserver/docs/i18n/PHASE_1_COMPLETE.md":                   "A record of the first phase of the i18n work",
	"gorev-mcpserver/docs/i18n/PHASE_2_REFACTORING_GUIDE.md":          "A record of the second phase of the i18n work",
	"gorev-mcpserver/docs/test-coverage-phase1-summary.md":            "A record of the test coverage work of phase 1",
	"gorev-mcpserver/docs/testing-framework-decision.md":              "A record of the decision on the testing framework",
	"gorev-vscode/CHANGELOG_v0.6.1.md":                                "Release notes of v0.6.1 of the extension",
	"gorev-vscode/MANUAL_TEST_CHECKLIST.md":                           "v0.8.0 sürümü için yazılmış bir elle test listesinin kaydı",
	"gorev-vscode/RELEASE_NOTES_v0.5.0.md":                            "Release notes of v0.5.0 of the extension",
	"gorev-vscode/RELEASE_NOTES_v0.5.1.md":                            "Release notes of v0.5.1 of the extension",
	"gorev-vscode/diagnose-extension.md":                              "A record of a diagnosis made for v0.8.1",
	"gorev-vscode/docs/TEMPLATE_WIZARD_v0.6.14.md":                    "A record of the template wizard made for v0.6.14",
	"plans/2025-08-13-ai-context-management-system-v1.md":             "A record of a plan made in August 2025",
}

// commandMention matches the binary named with a command, and with its subcommand
// when there is one. The binary is named gorev, or as the npm package names it,
// gorev-mcp and gorev-mcp-server, which give it their own arguments. The binary
// alone is left out: what follows it may be the flags of another command which
// takes it as an argument
var commandMention = regexp.MustCompile(
	`(^|[^A-Za-z0-9_.])gorev(?:-mcp(?:-server)?)? ([a-z][a-z0-9-]*)(?: ([a-z][a-z0-9-]*))?`)

// commandEnd are the characters which end a command on a line of code: a span in
// backticks, a pipe, a list separator, a redirection, a bracket
var commandEnd = regexp.MustCompile("[`|;&<>()]")

// flagMention matches a flag, long or short, at a start or after a space. The
// characters after its name, an = with a value or a space, are not part of it
var flagMention = regexp.MustCompile(`(^|\s)--?([a-z][a-z0-9-]*)`)

// argument matches a word which can be the first argument of a command
var argument = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// htmlCode matches a code element of a page in HTML
var htmlCode = regexp.MustCompile(`(?s)<code>(.*?)</code>`)

// command is a command of the binary as the user sees it: the names of its
// subcommands and of the flags it takes
type command struct {
	subcommands []string
	flags       []string
}

// commandsOf are the commands of the binary by their path
type commandsOf map[string]command

// newCommandsOf walks the commands of the binary as the user sees them. The flags
// of a command are its own and the ones it inherits
func newCommandsOf() commandsOf {
	tree := commandsOf{}
	var walk func(cmd *cobra.Command)
	walk = func(cmd *cobra.Command) {
		cmd.InitDefaultHelpFlag() // --help exists once the binary runs
		var names, flags []string
		for _, child := range cmd.Commands() {
			names = append(names, child.Name())
			walk(child)
		}
		visit := func(f *pflag.Flag) { flags = append(flags, f.Name) }
		cmd.LocalFlags().VisitAll(visit)
		cmd.InheritedFlags().VisitAll(visit)
		tree[cmd.CommandPath()] = command{names, flags}
	}
	root := newRootCommand()
	root.InitDefaultHelpCmd() // the help command exists once the binary runs
	walk(root)
	return tree
}

// toolNames are the names of the tools the server registers
func toolNames() []string {
	var names []string
	for _, tool := range mcp.ListTools() {
		names = append(names, tool.Name)
	}
	return names
}

// checkCommands fails when a line of code names a command the binary does not
// have, a subcommand or a flag the command does not take, or calls with
// "gorev mcp" a tool the server does not register
func checkCommands(t *testing.T, where, line string, tree commandsOf, tools []string) {
	t.Helper()

	for _, match := range commandMention.FindAllStringSubmatchIndex(line, -1) {
		path := "gorev " + line[match[4]:match[5]]
		entry, isCommand := tree[path]
		if match[6] >= 0 {
			// A second word is a subcommand, or an argument: the subcommands of a
			// command which has none are not looked for
			if subcommand, isSubcommand := tree[path+" "+line[match[6]:match[7]]]; isSubcommand {
				path, entry = path+" "+line[match[6]:match[7]], subcommand
			} else if isCommand && len(entry.subcommands) > 0 &&
				!slices.Contains(entry.subcommands, line[match[6]:match[7]]) {
				assert.Failf(t, "no such subcommand", "%s names %q; the commands under %s are %v",
					where, line[match[0]+len(line[match[0]:match[4]]):match[7]], path, entry.subcommands)
				continue
			}
		}
		if !isCommand {
			assert.Failf(t, "no such command", "%s names %q, a command the binary does not have",
				where, line[match[0]+len(line[match[0]:match[4]]):match[5]])
			continue
		}
		rest := commandEnd.Split(line[match[1]:], 2)[0]
		for _, flag := range flagMention.FindAllStringSubmatch(rest, -1) {
			if !slices.Contains(entry.flags, flag[2]) {
				assert.Failf(t, "no such flag", "%s gives %q to %s, which takes %v", where, flag[0], path, entry.flags)
			}
		}
		if path == "gorev mcp call" {
			for _, field := range strings.Fields(rest) {
				if strings.HasPrefix(field, "-") {
					continue
				}
				if argument.MatchString(field) && !slices.Contains(tools, field) {
					assert.Failf(t, "no such tool", "%s calls %q with %s; the server registers %v", where, field, path, tools)
				}
				break
			}
		}
	}
}

// TestTheTextsNameCommandsTheBinaryHas pins that a command a text of the command
// line names is a command of the binary. The examples of the root command sent the
// user to "gorev task quick" and every template to "gorev task create": neither
// ever existed, the command is "gorev mcp create-task"
func TestTheTextsNameCommandsTheBinaryHas(t *testing.T) {
	tree, tools := newCommandsOf(), toolNames()
	for _, lang := range i18n.SupportedLanguages() {
		t.Run(lang, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(moduleRoot, "internal", "i18n", "locales", lang+".json"))
			require.NoError(t, err)
			var nested map[string]any
			require.NoError(t, json.Unmarshal(raw, &nested))
			texts, err := flattenLocale(t, nested)
			require.NoError(t, err)
			for key, text := range texts {
				for n, line := range strings.Split(text, "\n") {
					checkCommands(t, fmt.Sprintf("%s:%d (%s)", key, n+1, lang), line, tree, tools)
				}
			}
		})
	}
}

// TestTheDocumentsNameCommandsTheBinaryHas pins the same rule for every page of
// the repository. The homepages showed "gorev project list" and "gorev task create"
// for two versions, and nothing read them against the binary. A page which shows
// the commands of an older version on purpose says so at its top
func TestTheDocumentsNameCommandsTheBinaryHas(t *testing.T) {
	tree, tools := newCommandsOf(), toolNames()
	documents := pagesOfToday(t)
	for _, page := range slices.Sorted(maps.Keys(documents)) {
		shown := codeOf(page, documents[page])
		if !slices.ContainsFunc(shown, func(code testinghelpers.Line) bool { return commandMention.MatchString(code.Text) }) {
			continue
		}
		t.Run(page, func(t *testing.T) {
			for _, code := range shown {
				checkCommands(t, fmt.Sprintf("%s:%d", page, code.Number), code.Text, tree, tools)
			}
		})
	}
}

// TestThePagesOfHistorySaySoAtTheirTop: a page of historicalFiles is left out of the
// tests which read the pages of today. It is left out because it says at its top what
// it is: a page which loses those words would still be left out, and nothing else
// would say it
func TestThePagesOfHistorySaySoAtTheirTop(t *testing.T) {
	for _, page := range slices.Sorted(maps.Keys(historicalFiles)) {
		t.Run(page, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(repositoryRoot, page))
			require.NoError(t, err)
			require.Contains(t, top(string(raw)), historicalFiles[page],
				"%s shows an older version and does not say so at its top", page)
		})
	}
}

// pages are the Markdown and HTML pages of the repository, by their path from its
// root, without the report of a coverage run, which holds the lines of the source
func pages(t *testing.T) []string {
	t.Helper()

	var found []string
	walk := func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir():
			if slices.Contains(skippedDirectories, entry.Name()) {
				return filepath.SkipDir
			}
		case entry.Name() != "coverage.html" && (filepath.Ext(path) == ".md" || filepath.Ext(path) == ".html"):
			found = append(found, filepath.ToSlash(strings.TrimPrefix(path, repositoryRoot+"/")))
		}
		return nil
	}
	require.NoError(t, filepath.WalkDir(repositoryRoot, walk))
	return found
}

// top are the first lines of a page
func top(document string) string {
	lines := strings.SplitN(document, "\n", 21)
	return strings.Join(lines[:min(len(lines), 20)], "\n")
}

// pagesOfToday are the pages which are not history, with their text
func pagesOfToday(t *testing.T) map[string]string {
	t.Helper()
	found := map[string]string{}
	for _, page := range pages(t) {
		if isHistory(page) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(repositoryRoot, page))
		require.NoError(t, err)
		found[page] = string(raw)
	}
	return found
}

// isHistory tells whether a page shows an older version or a design on purpose: it is
// in a directory kept for reference, or it is one of the pages in their own right
// which say so at their top (see TestThePagesOfHistorySaySoAtTheirTop)
func isHistory(page string) bool {
	if _, isOld := historicalFiles[page]; isOld {
		return true
	}
	return slices.ContainsFunc(historicalDirectories, func(dir string) bool {
		return strings.HasPrefix(page, dir+"/")
	})
}

// codeOf returns the code a page shows, line by line and in the order of the page:
// the fenced blocks and the spans in backticks of a page in Markdown, the code
// elements of a page in HTML. The prose is left out: it names the binary without
// naming a command
func codeOf(path, document string) []testinghelpers.Line {
	if strings.HasSuffix(path, ".html") {
		var found []testinghelpers.Line
		for _, span := range htmlCode.FindAllStringSubmatchIndex(document, -1) {
			found = append(found, testinghelpers.Line{
				Number: strings.Count(document[:span[2]], "\n") + 1,
				Text:   document[span[2]:span[3]],
			})
		}
		return found
	}

	var code []testinghelpers.Line
	for _, line := range testinghelpers.Markdown(document) {
		if line.Fenced {
			code = append(code, line)
			continue
		}
		for _, span := range testinghelpers.CodeSpans(line.Text) {
			code = append(code, testinghelpers.Line{Number: line.Number, Text: span})
		}
	}
	return code
}

// flattenLocale turns a nested locale into the dotted keys of its messages,
// as the loader of internal/i18n does at start-up
func flattenLocale(t *testing.T, nested map[string]any) (map[string]string, error) {
	t.Helper()

	flat := map[string]string{}
	var walk func(prefix string, value map[string]any) error
	walk = func(prefix string, value map[string]any) error {
		for key, item := range value {
			id := key
			if prefix != "" {
				id = prefix + "." + key
			}
			switch v := item.(type) {
			case map[string]any:
				if err := walk(id, v); err != nil {
					return err
				}
			case string:
				flat[id] = v
			default:
				t.Fatalf("%s is a %T, not a message", id, item)
			}
		}
		return nil
	}
	if err := walk("", nested); err != nil {
		return nil, err
	}
	return flat, nil
}
