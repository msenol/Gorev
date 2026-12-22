package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/i18n"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The module lives two directories above this package; the repository around it
// holds the pages which show its commands one directory further
const (
	moduleRoot     = "../.."
	repositoryRoot = moduleRoot + "/.."
)

// documents are the pages which show the commands of the binary. A page joins the
// list when every command it shows is one the binary has
var documents = []string{
	"README.md",
	"README.tr.md",
	"gorev-npm/README.md",
	"gorev-vscode/README.md",
	"gorev-vscode/README.tr.md",
	"website/index.html",
	"docs/guides/features/template-system.md",
	"docs/guides/getting-started/installation.md",
}

// commandMention matches the binary named with one or two words after it, which
// are a command or a command and its subcommand: what follows a command is a flag,
// an argument or a sentence. The binary preceded by a dot is a file (.gorev)
var commandMention = regexp.MustCompile(`(^|[^A-Za-z0-9_.])gorev( [a-z][a-z0-9-]*){1,2}`)

// inlineCode matches a span in backticks, htmlCode a code element
var (
	inlineCode = regexp.MustCompile("`([^`\n]+)`")
	htmlCode   = regexp.MustCompile(`(?s)<code>(.*?)</code>`)
)

// subcommandsOf is every command of the binary by its path, with the names of its
// subcommands
type subcommandsOf map[string][]string

// codeLine is a line of code a page shows, with the number of the line
type codeLine struct {
	line int
	text string
}

// newSubcommandsOf walks the commands of the binary as the user sees them
func newSubcommandsOf() subcommandsOf {
	tree := subcommandsOf{}
	var walk func(cmd *cobra.Command)
	walk = func(cmd *cobra.Command) {
		var names []string
		for _, child := range cmd.Commands() {
			names = append(names, child.Name())
			walk(child)
		}
		tree[cmd.CommandPath()] = names
	}
	root := newRootCommand()
	root.InitDefaultHelpCmd() // the help command exists once the binary runs
	walk(root)
	return tree
}

// checkCommandMentions fails when a text names a command the binary does not have,
// or a subcommand the command before it does not have
func checkCommandMentions(t *testing.T, where, text string, tree subcommandsOf) {
	t.Helper()

	for _, match := range commandMention.FindAllStringSubmatch(text, -1) {
		mention := strings.TrimPrefix(match[0], match[1])
		words := strings.Split(strings.TrimPrefix(mention, "gorev "), " ")
		path := "gorev " + words[0]
		subcommands, isCommand := tree[path]
		switch {
		case !isCommand:
			assert.Failf(t, "no such command", "%s names %q, a command the binary does not have", where, mention)
		case len(words) == 2 && !slices.Contains(subcommands, words[1]):
			assert.Failf(t, "no such subcommand", "%s names %q; the commands under %s are %v",
				where, mention, path, subcommands)
		}
	}
}

// TestTheTextsNameCommandsTheBinaryHas pins that a command a text of the command
// line names is a command of the binary. The examples of the root command sent the
// user to "gorev task quick" and every template to "gorev task create": neither
// ever existed, the command is "gorev mcp create-task"
func TestTheTextsNameCommandsTheBinaryHas(t *testing.T) {
	tree := newSubcommandsOf()
	for _, lang := range i18n.SupportedLanguages() {
		t.Run(lang, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(moduleRoot, "internal", "i18n", "locales", lang+"_flat.json"))
			require.NoError(t, err)
			var texts map[string]string
			require.NoError(t, json.Unmarshal(raw, &texts))
			for key, text := range texts {
				checkCommandMentions(t, key+" ("+lang+")", text, tree)
			}
		})
	}
}

// TestTheDocumentsNameCommandsTheBinaryHas pins the same rule for the pages of the
// repository. The homepages showed "gorev project list" and "gorev task create" for
// two versions, and nothing read them against the binary
func TestTheDocumentsNameCommandsTheBinaryHas(t *testing.T) {
	tree := newSubcommandsOf()
	for _, path := range documents {
		t.Run(path, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(repositoryRoot, path))
			require.NoError(t, err)
			shown := codeOf(path, string(raw))
			require.NotEmpty(t, shown, "%s shows no code, so the test reads nothing", path)
			for _, code := range shown {
				checkCommandMentions(t, fmt.Sprintf("%s:%d", path, code.line), code.text, tree)
			}
		})
	}
}

// codeOf returns the code a page shows, line by line: the fenced blocks and the
// spans in backticks of a page in Markdown, the code elements of a page in HTML.
// The prose is left out: it names the binary without naming a command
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
		case strings.HasPrefix(line, "```"):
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
