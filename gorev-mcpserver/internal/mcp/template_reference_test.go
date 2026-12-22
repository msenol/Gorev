package mcp

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/require"
)

// templateGuidePath is the guide that describes the built-in templates, by its path
// in the repository
const templateGuidePath = "docs/guides/features/template-system.md"

// templateLanguages are the two languages of every built-in template
var templateLanguages = []string{"tr", "en"}

// paraphrasedPurposeAlias is the template whose purpose the guide writes in its own
// words instead of quoting the English definition. A paraphrase has no exact value
// to pin, so the Purpose line of that section is left out of the comparison.
const paraphrasedPurposeAlias = "bug"

// templateHeading matches the heading of a template section under Default Templates:
// its number, its name and its alias in backticks
var templateHeading = regexp.MustCompile("^### \\d+\\. (.+) \\(`([^`]+)`\\)$")

// templateFieldColumns are the columns of every field table under Default Templates
var templateFieldColumns = []string{"Field", "Type", "Required", "Default", "Options"}

// aliasTableColumns are the columns of the alias table under Template Alias
var aliasTableColumns = []string{"Alias", "Template", "Category"}

// templateDifferenceColumns are the columns of the table of differences under Default
// Templates, which lists the cells in which the Turkish template differs from the
// English one
var templateDifferenceColumns = []string{"Template", "Field", "In Turkish"}

// localizedDefault and localizedOptions name the two kinds of cell the table of
// differences lists
const (
	localizedDefault = "default"
	localizedOptions = "options"
)

// localizedDefaultCell matches the In Turkish cell that names a default:
// the default `x`
var localizedDefaultCell = regexp.MustCompile("^the default `([^`]+)`$")

// localizedOptionsCell matches the In Turkish cell that names options as a set: one or
// more backticked options separated by a comma and a space
var localizedOptionsCell = regexp.MustCompile("^the options (`[^`]+`(?:, `[^`]+`)*)$")

// documentedLocalization is a row of the table of differences: a cell in which the
// Turkish template differs from the English one
type documentedLocalization struct {
	alias        string
	field        string
	kind         string // localizedDefault or localizedOptions
	defaultValue string
	options      []string
}

// localizationKey names a cell of a template: its template alias, its field and the
// kind of value
type localizationKey struct {
	alias string
	field string
	kind  string
}

// documentedTemplateAlias is a row of the alias table
type documentedTemplateAlias struct {
	alias    string
	template string
	category string
}

// documentedTemplateField is a field as a field table states it
type documentedTemplateField struct {
	name         string
	fieldType    string
	required     bool
	defaultValue string
	options      []string
}

// documentedTemplateSection is a section under Default Templates as the guide states it
type documentedTemplateSection struct {
	headingName      string
	alias            string
	purpose          string
	purposeRead      bool
	category         string
	categoryRead     bool
	titlePattern     string
	titlePatternRead bool
	fields           []documentedTemplateField
	fieldsRead       bool
}

// TestTheTemplateGuideAgreesWithTheBuiltInTemplates pins that the template system
// guide describes the built-in templates the code defines: the aliases it lists, the
// name and category of each alias, the purpose, category, title pattern and fields of
// each template, and the cells in which the Turkish template differs from the English
// one. A guide that names an alias, a field, an option or a value the code does not
// have leaves a reader with a template that validates a task in another way than the
// guide promises.
func TestTheTemplateGuideAgreesWithTheBuiltInTemplates(t *testing.T) {
	builtIn := loadBuiltInTemplates(t)

	raw, err := os.ReadFile(filepath.Join(repositoryRoot, templateGuidePath))
	require.NoError(t, err)
	lines := outsideFences(strings.Split(string(raw), "\n"))

	aliases := parseTemplateAliasTable(t, templateGuidePath, lines)
	region, ok := sectionLines(lines, "## Default Templates", 2)
	if !ok {
		t.Errorf("%s: the guide has no ## Default Templates section", templateGuidePath)
	}
	differences := parseTemplateDifferences(t, templateGuidePath, region)
	sections := parseDefaultTemplateSections(t, templateGuidePath, region)

	localized := make(map[localizationKey]bool, len(differences))
	for _, row := range differences {
		localized[localizationKey{alias: row.alias, field: row.field, kind: row.kind}] = true
	}
	compareTemplateDifferences(t, differences, builtIn)

	aliasNames := make(map[string]string, len(aliases))
	for _, row := range aliases {
		aliasNames[row.alias] = row.template
	}
	sectionNames := make(map[string]string, len(sections))
	for _, section := range sections {
		sectionNames[section.alias] = section.headingName
	}
	for _, lang := range templateLanguages {
		compareAliases(t, lang, "the alias table", aliasNames, builtIn[lang])
		compareAliases(t, lang, "the Default Templates sections", sectionNames, builtIn[lang])
	}

	for _, row := range aliases {
		en, ok := builtIn["en"][row.alias]
		if !ok {
			continue
		}
		if row.template != en.Name {
			t.Errorf("%s: the alias table row for %s names the template %q, the English template says %q",
				templateGuidePath, row.alias, row.template, en.Name)
		}
		if row.category != en.Category {
			t.Errorf("%s: the alias table row for %s names the category %q, the English template says %q",
				templateGuidePath, row.alias, row.category, en.Category)
		}
	}

	for _, section := range sections {
		if en, ok := builtIn["en"][section.alias]; ok {
			compareTemplateMetadata(t, section, en)
		}
		if !section.fieldsRead {
			continue
		}
		if en, ok := builtIn["en"][section.alias]; ok {
			compareTemplateFields(t, "en", section, en, nil)
		}
		if tr, ok := builtIn["tr"][section.alias]; ok {
			compareTemplateFields(t, "tr", section, tr, localized)
		}
	}

	if !t.Failed() {
		rows := 0
		for _, section := range sections {
			rows += len(section.fields)
		}
		t.Logf("%s: read %d alias rows, %d difference rows and %d field tables with %d field rows",
			templateGuidePath, len(aliases), len(differences), len(sections), rows)
	}
}

// loadBuiltInTemplates creates the built-in templates in a temporary workspace and
// lists them in each language, by alias
func loadBuiltInTemplates(t *testing.T) map[string]map[string]*gorev.GorevTemplate {
	t.Helper()

	ctx := context.Background()
	vy, err := gorev.YeniVeriYonetici(filepath.Join(t.TempDir(), "gorev.db"), constants.TestMigrationsPath)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, vy.Kapat())
	})
	require.NoError(t, vy.VarsayilanTemplateleriOlustur(ctx))

	byLanguage := make(map[string]map[string]*gorev.GorevTemplate, len(templateLanguages))
	for _, lang := range templateLanguages {
		templates, err := vy.TemplateListele(i18n.WithLanguage(ctx, lang), "")
		require.NoError(t, err)
		require.NotEmpty(t, templates, "the workspace has no built-in templates in %s", lang)
		byAlias := make(map[string]*gorev.GorevTemplate, len(templates))
		for _, template := range templates {
			require.NotEmpty(t, template.Alias, "%s: the built-in template %q has no alias", lang, template.Name)
			byAlias[template.Alias] = template
		}
		byLanguage[lang] = byAlias
	}
	return byLanguage
}

// parseTemplateAliasTable reads the rows of the table under Template Alias
func parseTemplateAliasTable(t *testing.T, path string, lines []string) []documentedTemplateAlias {
	t.Helper()

	body, ok := sectionLines(lines, "### Template Alias", 3)
	if !ok {
		t.Errorf("%s: the guide has no ### Template Alias section", path)
		return nil
	}
	table := firstTable(body)
	if table == nil {
		t.Errorf("%s: the Template Alias section has no table", path)
		return nil
	}
	if len(table) < 2 {
		t.Errorf("%s: the alias table has %d lines, expected a header and a separator", path, len(table))
		return nil
	}
	header := tableCells(table[0])
	if !slices.Equal(header, aliasTableColumns) {
		t.Errorf("%s: the alias table has the columns %v, expected %v", path, header, aliasTableColumns)
		return nil
	}
	if len(table) < 3 {
		t.Errorf("%s: the alias table has no rows", path)
		return nil
	}

	var rows []documentedTemplateAlias
	seen := map[string]bool{}
	for _, line := range table[2:] {
		cells := tableCells(line)
		if len(cells) != len(aliasTableColumns) {
			t.Errorf("%s: the alias table row %q has %d cells, expected %d",
				path, line, len(cells), len(aliasTableColumns))
			continue
		}
		alias, ok := singleBackticked(cells[0])
		if !ok {
			t.Errorf("%s: the alias cell %q does not hold one alias in backticks", path, cells[0])
			continue
		}
		if seen[alias] {
			t.Errorf("%s: the alias table lists %s twice", path, alias)
			continue
		}
		seen[alias] = true
		if cells[1] == "" || cells[2] == "" {
			t.Errorf("%s: the alias table row for %s has an empty template or category", path, alias)
			continue
		}
		rows = append(rows, documentedTemplateAlias{alias: alias, template: cells[1], category: cells[2]})
	}
	return rows
}

// parseTemplateDifferences reads the table of differences under Default Templates,
// which precedes the template sections
func parseTemplateDifferences(t *testing.T, path string, region []string) []documentedLocalization {
	t.Helper()

	preamble := region
	for i, line := range region {
		if headingLevel(line) > 0 {
			preamble = region[:i]
			break
		}
	}
	table := firstTable(preamble)
	if table == nil {
		t.Errorf("%s: the Default Templates section has no table of differences", path)
		return nil
	}
	if len(table) < 2 {
		t.Errorf("%s: the table of differences has %d lines, expected a header and a separator",
			path, len(table))
		return nil
	}
	header := tableCells(table[0])
	if !slices.Equal(header, templateDifferenceColumns) {
		t.Errorf("%s: the table of differences has the columns %v, expected %v",
			path, header, templateDifferenceColumns)
		return nil
	}
	if len(table) < 3 {
		t.Errorf("%s: the table of differences has no rows", path)
		return nil
	}

	var rows []documentedLocalization
	seen := map[localizationKey]bool{}
	for _, line := range table[2:] {
		cells := tableCells(line)
		if len(cells) != len(templateDifferenceColumns) {
			t.Errorf("%s: the difference row %q has %d cells, expected %d",
				path, line, len(cells), len(templateDifferenceColumns))
			continue
		}
		alias, ok := singleBackticked(cells[0])
		if !ok {
			t.Errorf("%s: the template cell %q of a difference row does not hold one alias in backticks",
				path, cells[0])
			continue
		}
		field, ok := singleBackticked(cells[1])
		if !ok {
			t.Errorf("%s: the field cell %q of the difference row for %s does not hold one name in backticks",
				path, cells[1], alias)
			continue
		}
		localization, ok := readLocalization(cells[2])
		if !ok {
			t.Errorf("%s: the In Turkish cell %q of the difference row for %s.%s is neither "+
				"\"the default `...`\" nor \"the options `...`, ...\"", path, cells[2], alias, field)
			continue
		}
		key := localizationKey{alias: alias, field: field, kind: localization.kind}
		if seen[key] {
			t.Errorf("%s: the table of differences lists the %s of field %s of %s twice",
				path, localization.kind, field, alias)
			continue
		}
		seen[key] = true
		localization.alias, localization.field = alias, field
		rows = append(rows, localization)
	}
	return rows
}

// readLocalization reads an In Turkish cell of the table of differences: the default
// of a field or a set of options
func readLocalization(cell string) (documentedLocalization, bool) {
	if match := localizedDefaultCell.FindStringSubmatch(cell); match != nil {
		return documentedLocalization{kind: localizedDefault, defaultValue: match[1]}, true
	}
	if match := localizedOptionsCell.FindStringSubmatch(cell); match != nil {
		var options []string
		for _, option := range backticked.FindAllStringSubmatch(match[1], -1) {
			options = append(options, option[1])
		}
		if len(options) > 0 {
			return documentedLocalization{kind: localizedOptions, options: options}, true
		}
	}
	return documentedLocalization{}, false
}

// parseDefaultTemplateSections reads the template sections under Default Templates:
// each section of the heading, its labels and its field table
func parseDefaultTemplateSections(t *testing.T, path string, region []string) []documentedTemplateSection {
	t.Helper()

	var sections []documentedTemplateSection
	seen := map[string]bool{}
	for i := 0; i < len(region); {
		trimmed := strings.TrimSpace(region[i])
		if !strings.HasPrefix(trimmed, "### ") {
			i++
			continue
		}
		end := i + 1
		for end < len(region) && headingLevel(region[end]) == 0 {
			end++
		}
		body := region[i+1 : end]
		heading := templateHeading.FindStringSubmatch(trimmed)
		if heading == nil {
			t.Errorf("%s: the heading %q under Default Templates does not name a template and its alias",
				path, trimmed)
			i = end
			continue
		}
		alias := heading[2]
		if seen[alias] {
			t.Errorf("%s: the guide has two sections for the template %s", path, alias)
			i = end
			continue
		}
		seen[alias] = true
		section := parseTemplateSection(t, path, alias, body)
		section.headingName = heading[1]
		sections = append(sections, section)
		i = end
	}
	return sections
}

// parseTemplateSection reads the labels and the field table of one section
func parseTemplateSection(t *testing.T, path, alias string, body []string) documentedTemplateSection {
	t.Helper()

	section := documentedTemplateSection{alias: alias}

	if purpose, ok := labeledValue(body, "Purpose"); ok {
		section.purpose, section.purposeRead = purpose, true
	} else if alias != paraphrasedPurposeAlias {
		t.Errorf("%s: %s: the section has no **Purpose** line", path, alias)
	}

	if category, ok := labeledValue(body, "Category"); ok && category != "" {
		section.category, section.categoryRead = category, true
	} else {
		t.Errorf("%s: %s: the section has no **Category** line with a value", path, alias)
	}

	if title, ok := labeledValue(body, "Title Pattern"); ok {
		if pattern, ok := singleBackticked(title); ok {
			section.titlePattern, section.titlePatternRead = pattern, true
		} else {
			t.Errorf("%s: %s: the title pattern %q is not one backticked text", path, alias, title)
		}
	} else {
		t.Errorf("%s: %s: the section has no **Title Pattern** line", path, alias)
	}

	fields, ok := parseTemplateFieldTableInSection(t, path, alias, body)
	section.fields, section.fieldsRead = fields, ok
	return section
}

// parseTemplateFieldTableInSection finds the table that follows the **Fields** line
func parseTemplateFieldTableInSection(t *testing.T, path, alias string, body []string) (
	[]documentedTemplateField, bool) {
	t.Helper()

	fieldsAt := -1
	for i, line := range body {
		if strings.TrimSpace(line) == "**Fields**:" {
			fieldsAt = i
			break
		}
	}
	if fieldsAt < 0 {
		t.Errorf("%s: %s: the section has no **Fields** line", path, alias)
		return nil, false
	}
	start := fieldsAt + 1
	for start < len(body) && strings.TrimSpace(body[start]) == "" {
		start++
	}
	if start >= len(body) || !strings.HasPrefix(strings.TrimSpace(body[start]), "|") {
		t.Errorf("%s: %s: **Fields** is not followed by a field table", path, alias)
		return nil, false
	}
	end := start
	for end < len(body) && strings.HasPrefix(strings.TrimSpace(body[end]), "|") {
		end++
	}
	table := make([]string, 0, end-start)
	for _, line := range body[start:end] {
		table = append(table, strings.TrimSpace(line))
	}
	return parseTemplateFieldTable(t, path, alias, table)
}

// parseTemplateFieldTable reads a field table: the header, the separator and one row
// per field. It answers whether every row could be read.
func parseTemplateFieldTable(t *testing.T, path, alias string, table []string) (
	[]documentedTemplateField, bool) {
	t.Helper()

	if len(table) < 2 {
		t.Errorf("%s: %s: the field table has %d lines, expected a header and a separator",
			path, alias, len(table))
		return nil, false
	}
	header := tableCells(table[0])
	if !slices.Equal(header, templateFieldColumns) {
		t.Errorf("%s: %s: the field table has the columns %v, expected %v",
			path, alias, header, templateFieldColumns)
		return nil, false
	}
	if len(table) < 3 {
		t.Errorf("%s: %s: the field table has no field rows", path, alias)
		return nil, false
	}

	readable := true
	seen := map[string]bool{}
	fields := make([]documentedTemplateField, 0, len(table)-2)
	for _, line := range table[2:] {
		cells := tableCells(line)
		if len(cells) != len(templateFieldColumns) {
			t.Errorf("%s: %s: the field row %q has %d cells, expected %d",
				path, alias, line, len(cells), len(templateFieldColumns))
			readable = false
			continue
		}
		name, ok := singleBackticked(cells[0])
		if !ok {
			t.Errorf("%s: %s: the field name cell %q does not hold one name in backticks",
				path, alias, cells[0])
			readable = false
			continue
		}
		if seen[name] {
			t.Errorf("%s: %s: field %s is listed twice", path, alias, name)
			readable = false
			continue
		}
		seen[name] = true

		fieldType := cells[1]
		if fieldType == "" {
			t.Errorf("%s: %s: the type of field %s is empty", path, alias, name)
			readable = false
			continue
		}
		required, ok := readRequired(cells[2])
		if !ok {
			t.Errorf("%s: %s: the required mark %q of field %s is neither yes nor no",
				path, alias, cells[2], name)
			readable = false
			continue
		}
		defaultValue, ok := readDefault(cells[3])
		if !ok {
			t.Errorf("%s: %s: the default cell %q of field %s cannot be read", path, alias, cells[3], name)
			readable = false
			continue
		}
		options, ok := readOptions(cells[4])
		if !ok {
			t.Errorf("%s: %s: the options cell %q of field %s cannot be read", path, alias, cells[4], name)
			readable = false
			continue
		}
		fields = append(fields, documentedTemplateField{
			name:         name,
			fieldType:    fieldType,
			required:     required,
			defaultValue: defaultValue,
			options:      options,
		})
	}
	return fields, readable
}

// sectionLines returns the lines of the section whose heading is heading, up to the
// next heading at level or above
func sectionLines(lines []string, heading string, stopAtLevel int) ([]string, bool) {
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == heading {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return nil, false
	}
	end := len(lines)
	for i := start; i < len(lines); i++ {
		if level := headingLevel(lines[i]); level > 0 && level <= stopAtLevel {
			end = i
			break
		}
	}
	return lines[start:end], true
}

// headingLevel returns the level of a Markdown heading line, else 0
func headingLevel(line string) int {
	trimmed := strings.TrimSpace(line)
	n := 0
	for n < len(trimmed) && trimmed[n] == '#' {
		n++
	}
	if n == 0 || n >= len(trimmed) || trimmed[n] != ' ' {
		return 0
	}
	return n
}

// firstTable returns the first Markdown table in lines, its contiguous rows that
// start with a bar
func firstTable(lines []string) []string {
	for i, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), "|") {
			continue
		}
		var table []string
		for _, row := range lines[i:] {
			trimmed := strings.TrimSpace(row)
			if !strings.HasPrefix(trimmed, "|") {
				break
			}
			table = append(table, trimmed)
		}
		return table
	}
	return nil
}

// labeledValue returns the value of a bold label line such as **Category**: Technical
func labeledValue(body []string, label string) (string, bool) {
	prefix := "**" + label + "**:"
	for _, line := range body {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, prefix)), true
		}
	}
	return "", false
}

// singleBackticked returns the text of the only backticked name in text, when the
// text is that name alone
func singleBackticked(text string) (string, bool) {
	matches := backticked.FindAllStringSubmatch(text, -1)
	if len(matches) != 1 {
		return "", false
	}
	return matches[0][1], strings.TrimSpace(text) == "`"+matches[0][1]+"`"
}

// readRequired reads the required mark of a field: yes or no
func readRequired(cell string) (bool, bool) {
	switch cell {
	case "yes":
		return true, true
	case "no":
		return false, true
	default:
		return false, false
	}
}

// readDefault reads the default cell of a field: a dash is no default
func readDefault(cell string) (string, bool) {
	switch cell {
	case "-":
		return "", true
	case "":
		return "", false
	default:
		return cell, true
	}
}

// readOptions reads the options cell of a field: a dash is none, else options
// separated by a comma and a space
func readOptions(cell string) ([]string, bool) {
	switch cell {
	case "-":
		return nil, true
	case "":
		return nil, false
	}
	options := strings.Split(cell, ", ")
	for _, option := range options {
		if option == "" {
			return nil, false
		}
	}
	return options, true
}

// compareTemplateDifferences checks every row of the table of differences against the
// Turkish and English templates, and that every cell in which the two versions differ
// has a row
func compareTemplateDifferences(t *testing.T, differences []documentedLocalization,
	builtIn map[string]map[string]*gorev.GorevTemplate) {
	t.Helper()

	documented := make(map[localizationKey]bool, len(differences))
	for _, row := range differences {
		documented[localizationKey{alias: row.alias, field: row.field, kind: row.kind}] = true
		compareLocalization(t, row, builtIn)
	}

	for alias, tr := range builtIn["tr"] {
		en, ok := builtIn["en"][alias]
		if !ok {
			continue
		}
		enFields := make(map[string]gorev.TemplateAlan, len(en.Fields))
		for _, field := range en.Fields {
			enFields[field.Name] = field
		}
		for _, trField := range tr.Fields {
			enField, ok := enFields[trField.Name]
			if !ok {
				continue
			}
			defaultKey := localizationKey{alias: alias, field: trField.Name, kind: localizedDefault}
			if trField.Default != enField.Default && !documented[defaultKey] {
				t.Errorf("%s: %s: the table of differences has no row for the default of field %s: "+
					"the Turkish template has %q and the English template has %q",
					templateGuidePath, alias, trField.Name, trField.Default, enField.Default)
			}
			optionsKey := localizationKey{alias: alias, field: trField.Name, kind: localizedOptions}
			if !sameValues(trField.Options, enField.Options) && !documented[optionsKey] {
				t.Errorf("%s: %s: the table of differences has no row for the options of field %s: "+
					"the Turkish template has %v and the English template has %v",
					templateGuidePath, alias, trField.Name, listed(trField.Options), listed(enField.Options))
			}
		}
	}
}

// compareLocalization checks one row of the table of differences: the Turkish template
// has the default or the options the row shows, and the English template differs from
// the Turkish one in that cell
func compareLocalization(t *testing.T, row documentedLocalization,
	builtIn map[string]map[string]*gorev.GorevTemplate) {
	t.Helper()

	tr, trOK := builtIn["tr"][row.alias]
	en, enOK := builtIn["en"][row.alias]
	if !trOK || !enOK {
		var missing []string
		if !trOK {
			missing = append(missing, "tr")
		}
		if !enOK {
			missing = append(missing, "en")
		}
		t.Errorf("%s: the table of differences names the alias %s of field %s, "+
			"which the built-in templates do not have in %s",
			templateGuidePath, row.alias, row.field, strings.Join(listed(missing), ", "))
		return
	}
	trField, trFieldOK := templateField(tr, row.field)
	enField, enFieldOK := templateField(en, row.field)
	if !trFieldOK || !enFieldOK {
		var missing []string
		if !trFieldOK {
			missing = append(missing, "tr")
		}
		if !enFieldOK {
			missing = append(missing, "en")
		}
		t.Errorf("%s: the table of differences names the field %s of template %s, "+
			"which the built-in template does not have in %s",
			templateGuidePath, row.field, row.alias, strings.Join(listed(missing), ", "))
		return
	}

	switch row.kind {
	case localizedDefault:
		if row.defaultValue != trField.Default {
			t.Errorf("%s: %s (tr): the table of differences gives the default of field %s as %q, "+
				"the Turkish template has %q", templateGuidePath, row.alias, row.field,
				row.defaultValue, shownDefault(trField.Default))
		}
		if enField.Default == trField.Default {
			t.Errorf("%s: %s: the table of differences names the default of field %s, "+
				"but the Turkish and English templates both have %q",
				templateGuidePath, row.alias, row.field, shownDefault(trField.Default))
		}
	case localizedOptions:
		if !sameValues(row.options, trField.Options) {
			t.Errorf("%s: %s (tr): the table of differences gives the options of field %s as %v, "+
				"the Turkish template has %v", templateGuidePath, row.alias, row.field,
				listed(row.options), listed(trField.Options))
		}
		if sameValues(enField.Options, trField.Options) {
			t.Errorf("%s: %s: the table of differences names the options of field %s, "+
				"but the Turkish and English templates both have %v",
				templateGuidePath, row.alias, row.field, listed(trField.Options))
		}
	}
}

// templateField returns the field of a template with the given name
func templateField(template *gorev.GorevTemplate, name string) (gorev.TemplateAlan, bool) {
	for _, field := range template.Fields {
		if field.Name == name {
			return field, true
		}
	}
	return gorev.TemplateAlan{}, false
}

// compareAliases checks the aliases a guide region lists against the aliases of the
// built-in templates in one language
func compareAliases(t *testing.T, lang, where string, documented map[string]string,
	templates map[string]*gorev.GorevTemplate) {
	t.Helper()

	var unknown, missing []string
	for alias, template := range documented {
		if _, ok := templates[alias]; !ok {
			unknown = append(unknown, namedAlias(alias, template))
		}
	}
	for alias, template := range templates {
		if _, ok := documented[alias]; !ok {
			missing = append(missing, namedAlias(alias, template.Name))
		}
	}
	if len(unknown) > 0 || len(missing) > 0 {
		t.Errorf("%s: %s (%s): aliases unknown to the built-in templates: %v; "+
			"aliases missing from the guide: %v", templateGuidePath, where, lang, listed(unknown), listed(missing))
	}
}

// namedAlias writes an alias with the template it names, for a message
func namedAlias(alias, template string) string {
	if template == "" {
		return alias
	}
	return alias + " (" + template + ")"
}

// compareTemplateMetadata checks the category, title pattern and quoted purpose of
// a section against the English template
func compareTemplateMetadata(t *testing.T, section documentedTemplateSection, template *gorev.GorevTemplate) {
	t.Helper()

	if section.categoryRead && section.category != template.Category {
		t.Errorf("%s: %s: the category is %q in the guide, the English template says %q",
			templateGuidePath, section.alias, section.category, template.Category)
	}
	if section.titlePatternRead && section.titlePattern != template.DefaultTitle {
		t.Errorf("%s: %s: the title pattern is %q in the guide, the English template says %q",
			templateGuidePath, section.alias, section.titlePattern, template.DefaultTitle)
	}
	if section.alias != paraphrasedPurposeAlias && section.purposeRead && section.purpose != template.Definition {
		t.Errorf("%s: %s: the purpose is %q in the guide, the English definition is %q",
			templateGuidePath, section.alias, section.purpose, template.Definition)
	}
}

// compareTemplateFields checks the field table of a section against the template of
// one language: the same fields, with the same type, required mark, default and
// options. A cell in localized is one the table of differences explains: its default
// or its options are checked against that table instead.
func compareTemplateFields(t *testing.T, lang string, section documentedTemplateSection,
	template *gorev.GorevTemplate, localized map[localizationKey]bool) {
	t.Helper()

	guideFields := make(map[string]documentedTemplateField, len(section.fields))
	for _, field := range section.fields {
		guideFields[field.name] = field
	}
	templateFields := make(map[string]gorev.TemplateAlan, len(template.Fields))
	for _, field := range template.Fields {
		templateFields[field.Name] = field
	}

	var unknown, missing []string
	for name := range guideFields {
		if _, ok := templateFields[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	for name := range templateFields {
		if _, ok := guideFields[name]; !ok {
			missing = append(missing, name)
		}
	}
	if len(unknown) > 0 || len(missing) > 0 {
		t.Errorf("%s: %s (%s): fields unknown to the template: %v; fields missing from the guide: %v",
			templateGuidePath, section.alias, lang, listed(unknown), listed(missing))
	}

	for _, field := range section.fields {
		code, ok := templateFields[field.name]
		if !ok {
			continue
		}
		if field.fieldType != code.Type {
			t.Errorf("%s: %s (%s): the type of field %s is %q in the guide, the template says %q",
				templateGuidePath, section.alias, lang, field.name, field.fieldType, code.Type)
		}
		if field.required != code.Required {
			t.Errorf("%s: %s (%s): field %s is marked %q in the guide, the template says %q",
				templateGuidePath, section.alias, lang, field.name, yesNo(field.required), yesNo(code.Required))
		}
		if field.defaultValue != code.Default &&
			!localized[localizationKey{alias: section.alias, field: field.name, kind: localizedDefault}] {
			t.Errorf("%s: %s (%s): the default of field %s is %q in the guide, the template says %q",
				templateGuidePath, section.alias, lang, field.name,
				shownDefault(field.defaultValue), shownDefault(code.Default))
		}
		if !sameValues(field.options, code.Options) &&
			!localized[localizationKey{alias: section.alias, field: field.name, kind: localizedOptions}] {
			t.Errorf("%s: %s (%s): the options of field %s are %v in the guide, the template says %v",
				templateGuidePath, section.alias, lang, field.name, listed(field.options), listed(code.Options))
		}
	}
}

// yesNo writes a required mark the way the guide does
func yesNo(required bool) string {
	if required {
		return "yes"
	}
	return "no"
}

// shownDefault writes a default the way the guide does: a dash when it is empty
func shownDefault(value string) string {
	if value == "" {
		return "-"
	}
	return value
}
