package mcp

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/daemon"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/require"
)

// npmPage is the page of the npm package, the one a user reads before the first run
const npmPage = "gorev-npm/README.md"

// npmToolsHeading opens the section of the npm page which names the tools
const npmToolsHeading = "## 📊 MCP Tools Available"

// npmNewsHeading opens the section of the npm page which tells what the versions bring
const npmNewsHeading = "## ✨ What's New"

// extensionPage is a page of the extension, one of the ones the Marketplace shows:
// the file which holds its texts in that language, and the words of the page for
// the two booleans. The headings of its sections are named by their emoji, as the
// pages are written in two languages
type extensionPage struct {
	page, texts string
	on, off     string
}

// extensionPages are the pages of the extension
var extensionPages = []extensionPage{
	{"gorev-vscode/README.md", "gorev-vscode/package.nls.json", "on", "off"},
	{"gorev-vscode/README.tr.md", "gorev-vscode/package.nls.tr.json", "açık", "kapalı"},
}

var (
	// npmToolCount matches the number of tools before the words of the statement
	// which opens the section
	npmToolCount = regexp.MustCompile(`(\d+) MCP tools`)
	// npmToolBullet matches a bullet of the section: its label, the number of the
	// tools it names and what it names
	npmToolBullet = regexp.MustCompile(`^- \*\*[^*]+\*\* \((\d+) tools?\): (.*)$`)
	// toolName matches the name of a tool: words joined by an underscore, which
	// none of the other identifiers in backticks of the section have
	toolName = regexp.MustCompile("`([a-z]+(?:_[a-z]+)+)`")

	// npmNewsVersion matches the heading of the news of the npm page which opens
	// the part of a version: the capture is the version without its v
	npmNewsVersion = regexp.MustCompile(`(?m)^### v(\d+\.\d+\.\d+)$`)
	// npmVariableRow is the pattern of a row of the table of variables of the npm
	// page which names a variable, given in its place: its default, in backticks,
	// is the capture
	npmVariableRow = "(?m)^\\| `%s` \\| [^|]* \\| `([^`]*)` \\|"

	// commandsHeading and settingsHeading open the two sections of a page of the
	// extension
	commandsHeading = "## 🛠️ "
	settingsHeading = "## ⚙️ "
	// settingLine matches the line of a page of the extension which shows a
	// setting: its key, its default in parentheses and the start of its description
	settingLine = regexp.MustCompile("^  `(gorev\\.[A-Za-z0-9_.]+)` \\((.*)\\) - (.*)$")
	// textReference matches the reference of the manifest to a key of a language file
	textReference = regexp.MustCompile(`%([^%]+)%`)
	// namedCommand matches a command a page names anywhere: a group, a colon, a space
	namedCommand = regexp.MustCompile("^`Gorev(?: [A-Za-z]+)?: ")
	// listOfWords matches words in backticks joined by commas, with and or ve before
	// the last one
	listOfWords = regexp.MustCompile("`[a-z0-9]+`(?:,\\s*`[a-z0-9]+`)*(?:,?\\s*(?:and|ve)\\s*`[a-z0-9]+`)?")
)

// TestTheNpmPageNamesTheRegisteredTools pins the section of the npm page which
// names the tools against the registry: the pages of the project said 48 tools
// while the server registered 26
func TestTheNpmPageNamesTheRegisteredTools(t *testing.T) {
	s := server.NewMCPServer("test", "1.0.0")
	NewToolRegistry(&Handlers{}).RegisterAllTools(s)
	registered := registeredTools(t, s)

	section := sectionOf(t, string(repositoryFile(t, npmPage)), npmToolsHeading)

	stated, bullets := 0, 0
	var named []string
	for i := 0; i < len(section); i++ {
		line := section[i]
		if count := npmToolCount.FindStringSubmatch(line); count != nil {
			stated = numberOf(t, count[1])
		}
		bullet := npmToolBullet.FindStringSubmatch(line)
		if bullet == nil {
			continue
		}
		bullets++
		text := bullet[2]
		for i+1 < len(section) && strings.HasPrefix(section[i+1], "  ") {
			i++
			text += " " + strings.TrimSpace(section[i])
		}
		names := toolNames(text)
		if count := numberOf(t, bullet[1]); count != len(names) {
			t.Errorf("%s: the bullet which names %v says %d tools", npmPage, names, count)
		}
		named = append(named, names...)
	}
	require.NotZero(t, stated, "%s: the section states no number of MCP tools", npmPage)
	require.NotZero(t, bullets, "%s: the section has no bullet which names tools", npmPage)
	if stated != len(named) {
		t.Errorf("%s: the section states %d MCP tools and names %d", npmPage, stated, len(named))
	}
	compareNames(t, npmPage, "tools", named, slices.Sorted(maps.Keys(registered)), "the registry")
}

// TestTheHomepagesNameTheNewestVersion pins the version the homepages state to
// the changelog: every banner of the readmes, and the heading which opens the news
// of a version on the npm page. npm shows the README of the newest published
// version only, so a page which presents an older version stays on npm until the
// next version is: the README of v0.18.0 there said "What's New in v0.16.3"
func TestTheHomepagesNameTheNewestVersion(t *testing.T) {
	newest := testinghelpers.NewestReleaseNumber(t, repositoryRoot)

	for _, page := range []string{"README.md", "README.tr.md"} {
		t.Run(page, func(t *testing.T) {
			banners := testinghelpers.VersionBanners(string(repositoryFile(t, page)))
			require.NotEmpty(t, banners, "%s states no version where the test reads", page)
			for _, banner := range banners {
				require.Equal(t, newest, banner, "%s presents another version than the newest one", page)
			}
		})
	}

	t.Run(npmPage, func(t *testing.T) {
		document := strings.Join(sectionOf(t, string(repositoryFile(t, npmPage)), npmNewsHeading), "\n")
		shown := npmNewsVersion.FindStringSubmatch(document)
		require.NotNil(t, shown, "%s states no version where the test reads", npmPage)
		require.Equal(t, newest, shown[1], "%s presents another version than the newest one", npmPage)
	})
}

// TestTheNpmPageNamesTheDefaultsOfTheServer pins the rows of the table of
// variables of the npm page which show a default: the page told nothing of the
// address the REST API listens on, which is the loopback interface unless
// GOREV_API_HOST names another one
func TestTheNpmPageNamesTheDefaultsOfTheServer(t *testing.T) {
	t.Setenv(daemon.EnvAPIHost, "")
	page := string(repositoryFile(t, npmPage))

	rows := []struct{ variable, shown string }{
		{"GOREV_API_PORT", constants.DefaultAPIPort},
		{daemon.EnvAPIHost, daemon.APIHost()},
	}
	for _, row := range rows {
		t.Run(row.variable, func(t *testing.T) {
			shown := regexp.MustCompile(fmt.Sprintf(npmVariableRow, row.variable)).FindStringSubmatch(page)
			require.NotNil(t, shown, "%s has no row which names %s and its default", npmPage, row.variable)
			require.Equal(t, row.shown, shown[1])
		})
	}
}

// TestTheNpmPackageLeavesTheLanguageToTheBinary pins that the npm package names
// the rule of the binary for the language, GOREV_LANG, else the prefix of LANG,
// else Turkish, and that its wrapper sets none. The wrapper made the language
// Turkish when GOREV_LANG named none, whatever LANG said, and the page gave that
// as the default: a user got Turkish from the package and English from the binary
func TestTheNpmPackageLeavesTheLanguageToTheBinary(t *testing.T) {
	page := string(repositoryFile(t, npmPage))
	row := regexp.MustCompile(fmt.Sprintf(npmVariableRow, i18n.LanguageEnv)).FindStringSubmatch(page)
	require.NotNil(t, row, "%s has no row which names %s", npmPage, i18n.LanguageEnv)
	require.Contains(t, row[1], "LANG", "the row says where the language comes from when GOREV_LANG names none")
	require.Contains(t, row[1], i18n.DefaultLanguage)

	// The wrapper sets no language for the binary, and its help names the same rule
	wrapper := string(repositoryFile(t, "gorev-npm/index.js"))
	require.NotContains(t, wrapper, i18n.LanguageEnv+":")
	require.Contains(t, wrapper, "prefix of LANG")
}

// contributedCommand is a command of the extension as its manifest defines it
type contributedCommand struct {
	Command  string `json:"command"`
	Title    string `json:"title"`
	Category string `json:"category"`
}

// contributedSetting is a setting of the extension as its manifest defines it
type contributedSetting struct {
	Description string          `json:"description"`
	Default     json.RawMessage `json:"default"`
}

// extensionManifest is what the manifest of the extension defines for the two
// sections of its pages: its commands, the groups they are in and the properties
// of its configuration
type extensionManifest struct {
	commands   []contributedCommand
	settings   map[string]contributedSetting
	categories []string
}

// TestTheExtensionPagesAgreeWithTheManifest pins the pages of the extension against
// its manifest: the page of the Marketplace listed twenty commands and seven
// settings which the manifest does not have. Every command is shown with the title
// of its language, every setting with its default and its description, and nothing
// else is shown
func TestTheExtensionPagesAgreeWithTheManifest(t *testing.T) {
	manifest := readExtensionManifest(t)
	for _, page := range extensionPages {
		t.Run(page.page, func(t *testing.T) {
			texts := readTexts(t, page.texts)
			document := string(repositoryFile(t, page.page))

			commands, groups := commandsShown(t, page.page, sectionOf(t, document, commandsHeading))
			require.NotEmpty(t, commands, "%s: the Commands section shows no command", page.page)
			compareNames(t, page.page, "groups", groups, manifest.categories, "the manifest")
			expected := make([]string, 0, len(manifest.commands))
			for _, command := range manifest.commands {
				expected = append(expected, command.Category+": "+localized(t, page.texts, texts, command.Title))
			}
			compareNames(t, page.page, "commands", commands, expected, "the manifest")
			for _, line := range strings.Split(document, "\n") {
				for _, span := range backticked.FindAllString(line, -1) {
					if namedCommand.MatchString(span) && !slices.Contains(expected, strings.Trim(span, "`")) {
						t.Errorf("%s: the page names %s, a command the manifest does not have", page.page, span)
					}
				}
			}

			shown := settingsShown(t, page.page, sectionOf(t, document, settingsHeading))
			require.NotEmpty(t, shown, "%s: the Settings section shows no setting", page.page)
			for key, setting := range manifest.settings {
				shownSetting, ok := shown[key]
				if !ok {
					continue // compareNames says so below
				}
				if expected := page.defaultText(setting.Default); strings.Trim(shownSetting.defaultText, "`") != expected {
					t.Errorf("%s: %s is shown with the default %s, the manifest has %s",
						page.page, key, shownSetting.defaultText, expected)
				}
				if expected := localized(t, page.texts, texts, setting.Description); shownSetting.description != expected {
					t.Errorf("%s: %s is shown as %q, the manifest says %q", page.page, key, shownSetting.description, expected)
				}
			}
			compareNames(t, page.page, "settings",
				slices.Sorted(maps.Keys(shown)), slices.Sorted(maps.Keys(manifest.settings)), "the manifest")
		})
	}
}

// pagesNameAliases are the pages which list the aliases of the built-in templates
var pagesNameAliases = []string{
	"README.md",
	"README.tr.md",
	"gorev-npm/README.md",
	"gorev-vscode/README.md",
	"gorev-vscode/README.tr.md",
	templateGuidePath,
}

// TestThePagesNameEveryAliasOfTheBuiltInTemplates pins the aliases the pages list:
// a list which names more than half of them names all of them, as prose names two
// or three as examples. The Features of a readme named nine templates and listed
// eight
func TestThePagesNameEveryAliasOfTheBuiltInTemplates(t *testing.T) {
	builtIn := loadBuiltInTemplates(t)
	var aliases []string
	for alias := range builtIn["en"] {
		aliases = append(aliases, alias)
	}
	slices.Sort(aliases)

	for _, path := range pagesNameAliases {
		prose := strings.Join(outsideFences(string(repositoryFile(t, path))), " ")
		for _, list := range listOfWords.FindAllString(prose, -1) {
			var named, missing []string
			for _, word := range backticked.FindAllStringSubmatch(list, -1) {
				if slices.Contains(aliases, word[1]) {
					named = append(named, word[1])
				}
			}
			for _, alias := range aliases {
				if !slices.Contains(named, alias) {
					missing = append(missing, alias)
				}
			}
			if len(named) > len(aliases)/2 && len(missing) > 0 {
				t.Errorf("%s: a list names %d of the %d aliases of the built-in templates: %v are missing",
					path, len(named), len(aliases), missing)
			}
		}
	}
}

// sectionOf returns the lines of the section which a heading opens, up to the next
// heading of its level. The heading is given as it is written, or by its start
func sectionOf(t *testing.T, document, heading string) []string {
	t.Helper()

	lines := strings.Split(document, "\n")
	start := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(line, heading) })
	require.NotEqual(t, -1, start, "no line starts with %q", heading)
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "## ") {
			end = i
			break
		}
	}
	return lines[start+1 : end]
}

// numberOf reads the number a pattern of this file captured
func numberOf(t *testing.T, digits string) int {
	t.Helper()

	n, err := strconv.Atoi(digits)
	require.NoError(t, err)
	return n
}

// toolNames returns the names of the tools a text names in backticks
func toolNames(text string) []string {
	var names []string
	for _, name := range toolName.FindAllStringSubmatch(text, -1) {
		names = append(names, name[1])
	}
	return names
}

// commandsShown reads the Commands section of a page of the extension: the
// commands it shows, each a title after its group, and the groups it names
func commandsShown(t *testing.T, page string, lines []string) (commands, groups []string) {
	t.Helper()

	for _, line := range lines {
		for _, span := range backticked.FindAllString(line, -1) {
			span = strings.Trim(span, "`")
			if !strings.Contains(span, ": ") {
				require.NotContains(t, groups, span, "%s: the group %s is named twice", page, span)
				groups = append(groups, span)
				continue
			}
			require.NotContains(t, commands, span, "%s: the command %s is shown twice", page, span)
			commands = append(commands, span)
		}
	}
	return commands, groups
}

// settingShown is a setting as a page of the extension shows it
type settingShown struct {
	defaultText string
	description string
}

// settingsShown reads the Settings section of a page of the extension: a line per
// setting, and the lines indented under it which go on with its description
func settingsShown(t *testing.T, page string, lines []string) map[string]settingShown {
	t.Helper()

	shown := map[string]settingShown{}
	current := ""
	for _, line := range lines {
		setting := settingLine.FindStringSubmatch(line)
		switch {
		case setting != nil:
			require.NotContains(t, shown, setting[1], "%s: %s is shown twice", page, setting[1])
			current = setting[1]
			shown[current] = settingShown{setting[2], setting[3]}
		case current != "" && strings.HasPrefix(line, "    "):
			one := shown[current]
			one.description += " " + strings.TrimSpace(line)
			shown[current] = one
		case !strings.HasPrefix(line, "  "):
			current = ""
		}
	}
	return shown
}

// readExtensionManifest reads the manifest of the extension: the commands it
// contributes and the properties of its configuration, which it writes as one
// object or as a list of objects
func readExtensionManifest(t *testing.T) extensionManifest {
	t.Helper()

	var document struct {
		Contributes struct {
			Commands      []contributedCommand `json:"commands"`
			Configuration json.RawMessage      `json:"configuration"`
		} `json:"contributes"`
	}
	require.NoError(t, json.Unmarshal(repositoryFile(t, "gorev-vscode/package.json"), &document))

	type group struct {
		Properties map[string]contributedSetting `json:"properties"`
	}
	var groups []group
	if configuration := document.Contributes.Configuration; len(configuration) > 0 && configuration[0] == '[' {
		require.NoError(t, json.Unmarshal(configuration, &groups))
	} else {
		var one group
		require.NoError(t, json.Unmarshal(configuration, &one))
		groups = append(groups, one)
	}
	settings := map[string]contributedSetting{}
	for _, one := range groups {
		for key, setting := range one.Properties {
			settings[key] = setting
		}
	}

	var categories []string
	for _, command := range document.Contributes.Commands {
		if !slices.Contains(categories, command.Category) {
			categories = append(categories, command.Category)
		}
	}
	return extensionManifest{document.Contributes.Commands, settings, categories}
}

// readTexts reads a language file of the extension
func readTexts(t *testing.T, path string) map[string]string {
	t.Helper()

	var texts map[string]string
	require.NoError(t, json.Unmarshal(repositoryFile(t, path), &texts))
	return texts
}

// localized replaces, in a text of the manifest, every reference to a key of a
// language file with the text of the key
func localized(t *testing.T, path string, texts map[string]string, text string) string {
	t.Helper()

	return textReference.ReplaceAllStringFunc(text, func(reference string) string {
		key := strings.Trim(reference, "%")
		message, ok := texts[key]
		require.True(t, ok, "%s has no key %s, which the manifest refers to", path, key)
		return message
	})
}

// defaultText returns the default of a setting as the page shows it, without the
// backticks it puts around a value: as the manifest writes it, and as the word of
// the page for a boolean
func (page extensionPage) defaultText(raw json.RawMessage) string {
	switch string(raw) {
	case "true":
		return page.on
	case "false":
		return page.off
	}
	return string(raw)
}

// compareNames fails when a page does not show every name its source defines, or
// shows a name the source does not have
func compareNames(t *testing.T, page, what string, shown, defined []string, source string) {
	t.Helper()

	var missing, unknown []string
	for _, name := range defined {
		if !slices.Contains(shown, name) {
			missing = append(missing, name)
		}
	}
	for _, name := range shown {
		if !slices.Contains(defined, name) {
			unknown = append(unknown, name)
		}
	}
	if len(missing) > 0 || len(unknown) > 0 {
		t.Errorf("%s: %s unknown to %s: %v; %s missing from the page: %v",
			page, what, source, listed(unknown), what, listed(missing))
	}
}
