package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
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
// the dependencies and the output of the builds
var skippedDirectories = []string{".git", ".claude", "node_modules", "out", "dist", "binaries"}

// historicalDirectories hold the pages which show the commands of older versions
// on purpose and say so by the name of their directory: release notes, reports
// and the pages kept for reference
var historicalDirectories = []string{"docs/legacy", "docs/releases", "docs/reports"}

// historicalFiles are the pages in their own right which show the commands of an
// older version or of a design, with the words at their top which say so
var historicalFiles = map[string]string{
	"CHANGELOG.md":                                     "All notable changes to Gorev will be documented in this file",
	"docs/architecture/architecture-v2.md":             "not a description of the binary",
	"docs/architecture/technical-specification-v2.md":  "not a description of the binary",
	"docs/debugging/VS_CODE_CONNECTION_FIX_SUMMARY.md": "A record of a fix made for v0.9.0",
	"docs/development/REFACTOR_ENGLISH_FIELDS.md":      "Tamamlanmış bir işin kaydı",
	"docs/migration/v0.15-to-v0.16.md":                 "A historical guide",
	"gorev-vscode/diagnose-extension.md":               "A record of a diagnosis made for v0.8.1",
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

// inlineCode matches a span in backticks, htmlCode a code element
var (
	inlineCode = regexp.MustCompile("`([^`\n]+)`")
	htmlCode   = regexp.MustCompile(`(?s)<code>(.*?)</code>`)
)

// command is a command of the binary as the user sees it: the names of its
// subcommands and of the flags it takes
type command struct {
	subcommands []string
	flags       []string
}

// commandsOf are the commands of the binary by their path
type commandsOf map[string]command

// codeLine is a line of code a page shows, with the number of the line
type codeLine struct {
	line int
	text string
}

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
			raw, err := os.ReadFile(filepath.Join(moduleRoot, "internal", "i18n", "locales", lang+"_flat.json"))
			require.NoError(t, err)
			var texts map[string]string
			require.NoError(t, json.Unmarshal(raw, &texts))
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
	for _, page := range pages(t) {
		raw, err := os.ReadFile(filepath.Join(repositoryRoot, page))
		require.NoError(t, err)
		document := string(raw)
		if note, isOld := historicalFiles[page]; isOld {
			require.Contains(t, top(document), note, "%s shows the commands of an older version and does not say so at its top", page)
			continue
		}
		if slices.ContainsFunc(historicalDirectories, func(dir string) bool {
			return strings.HasPrefix(page, dir+"/")
		}) {
			continue
		}
		shown := codeOf(page, document)
		if !slices.ContainsFunc(shown, func(code codeLine) bool { return commandMention.MatchString(code.text) }) {
			continue
		}
		t.Run(page, func(t *testing.T) {
			for _, code := range shown {
				checkCommands(t, fmt.Sprintf("%s:%d", page, code.line), code.text, tree, tools)
			}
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
	lines := strings.Split(document, "\n")
	return strings.Join(lines[:min(len(lines), 20)], "\n")
}

// codeOf returns the code a page shows, line by line: the fenced blocks and the
// spans in backticks of a page in Markdown, the code elements of a page in HTML.
// The prose is left out: it names the binary without naming a command. A fence
// may be indented, as the blocks of a list are
func codeOf(path, document string) []codeLine {
	if strings.HasSuffix(path, ".html") {
		var found []codeLine
		for _, span := range htmlCode.FindAllStringSubmatchIndex(document, -1) {
			found = append(found, codeLine{strings.Count(document[:span[2]], "\n") + 1, document[span[2]:span[3]]})
		}
		return found
	}

	var found []codeLine
	inFence := false
	for n, line := range strings.Split(document, "\n") {
		switch {
		case strings.HasPrefix(strings.TrimSpace(line), "```"):
			inFence = !inFence
		case inFence:
			found = append(found, codeLine{n + 1, line})
		default:
			for _, span := range inlineCode.FindAllStringSubmatch(line, -1) {
				found = append(found, codeLine{n + 1, span[1]})
			}
		}
	}
	return found
}
