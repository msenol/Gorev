package testing

import (
	"regexp"
	"strings"
)

// inlineCode matches a span in backticks: code which a page shows in its prose
var inlineCode = regexp.MustCompile("`([^`\n]+)`")

// versionLabel matches the banner of a page: the label in bold which states the
// version the page is written for, with a colon inside the bold or after it. The label
// is written in English or Turkish, and names the version the page is valid for or
// what it applies to
var versionLabel = regexp.MustCompile(`\*\*(?:Version|Versiyon|Sürüm|Geçerli Olduğu Sürüm|Applies to):?\*\*[: ]*`)

// firstVersion matches a version a text names, with a v or without one
var firstVersion = regexp.MustCompile(`\bv?(\d+\.\d+\.\d+)`)

// versionIn returns the first version a text names, without its v, or an empty
// text when it names none
func versionIn(text string) string {
	version := firstVersion.FindStringSubmatch(text)
	if version == nil {
		return ""
	}
	return version[1]
}

// Line is a line of a page with its number, as an editor numbers the lines from
// 1, and whether the line is inside a code fence
type Line struct {
	Number int
	Text   string
	Fenced bool
}

// Markdown returns the lines of a page outside its code fences and inside them,
// in the order of the page. A fence may be indented, as the blocks of a list are.
// The lines which open and close a fence are left out. The lines outside keep
// their text as the page writes it, the spans in backticks included
func Markdown(document string) []Line {
	var lines []Line
	inFence := false
	for n, line := range strings.Split(document, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		lines = append(lines, Line{Number: n + 1, Text: line, Fenced: inFence})
	}
	return lines
}

// CodeSpans returns what the spans in backticks of a line of prose hold: the code
// which a page shows in a sentence. It returns nil when the line has no span
func CodeSpans(line string) []string {
	var found []string
	for _, span := range inlineCode.FindAllStringSubmatch(line, -1) {
		found = append(found, span[1])
	}
	return found
}

// VersionBanners returns the version of every banner of a page in Markdown,
// without its v. A banner which states no version gives an empty text. A label
// in code is not a banner: a page which tells what the banner looks like states
// no version. It returns nil when the page has no banner
func VersionBanners(document string) []string {
	var found []string
	for _, line := range Markdown(document) {
		if line.Fenced {
			continue
		}
		for _, after := range versionLabel.Split(inlineCode.ReplaceAllString(line.Text, ""), -1)[1:] {
			found = append(found, versionIn(after))
		}
	}
	return found
}

// TitleVersions returns every version a page in Markdown names in its first
// heading of the first level, without its v. It returns nil when the heading
// names none or the page has none. A heading inside a code fence is not the
// title of the page
func TitleVersions(document string) []string {
	for _, line := range Markdown(document) {
		if line.Fenced {
			continue
		}
		if heading := strings.TrimSpace(line.Text); strings.HasPrefix(heading, "# ") {
			var found []string
			for _, version := range firstVersion.FindAllStringSubmatch(heading, -1) {
				found = append(found, version[1])
			}
			return found
		}
	}
	return nil
}
