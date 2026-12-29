package testing

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestMarkdown: the lines are in the order of the page, each with its number,
// and those inside a fence are told from those outside it. A fence may be
// indented, its own lines are left out, and the other lines keep their spans
// in backticks
func TestMarkdown(t *testing.T) {
	document := "# Title\n" +
		"Prose with a `span`.\n" +
		"```bash\n" +
		"gorev serve\n" +
		"```\n" +
		"1. A step:\n" +
		"   ```bash\n" +
		"   gorev init\n" +
		"   ```\n" +
		"Last line\n"
	assert.Equal(t, []Line{
		{Number: 1, Text: "# Title"},
		{Number: 2, Text: "Prose with a `span`."},
		{Number: 4, Text: "gorev serve", Fenced: true},
		{Number: 6, Text: "1. A step:"},
		{Number: 8, Text: "   gorev init", Fenced: true},
		{Number: 10, Text: "Last line"},
		{Number: 11, Text: ""},
	}, Markdown(document))
}

// TestCodeSpans: a line of prose gives the code of its spans, each without its
// backticks, and nothing when it has none
func TestCodeSpans(t *testing.T) {
	assert.Equal(t, []string{"gorev listele"}, CodeSpans("Run `gorev listele` first."))
	assert.Equal(t, []string{"a", "b"}, CodeSpans("`a` and `b`"))
	assert.Nil(t, CodeSpans("no code here"))
	assert.Nil(t, CodeSpans(""))
}

// TestVersionBannersAreReadInEveryForm: the pages write their banner in more
// than one way
func TestVersionBannersAreReadInEveryForm(t *testing.T) {
	tests := []struct {
		name     string
		document string
		banners  []string
	}{
		{"a colon inside the bold", "**Version:** v0.18.1\n", []string{"0.18.1"}},
		{"a colon after the bold", "**Version**: v0.18.1  \n", []string{"0.18.1"}},
		{"no v", "**Version:** 0.18.1 | **License:** MIT\n", []string{"0.18.1"}},
		{"words before the version", "> **Version**: This documentation is valid for v0.18.1\n", []string{"0.18.1"}},
		{"a line of metadata", "**Last Updated:** December 25, 2026 | **Version:** v0.18.1\n", []string{"0.18.1"}},
		{"a label in Turkish", "> **Versiyon**: Bu dokümantasyon v0.6.1 için geçerlidir.\n", []string{"0.6.1"}},
		{"the version a page is valid for", "**Geçerli Olduğu Sürüm:** v0.18.1\n", []string{"0.18.1"}},
		{"what a page applies to", "**Applies to**: v0.18.1\n", []string{"0.18.1"}},
		{"a date next to a label in Turkish", "**Son Güncelleme:** 29 Aralık 2026 | **Sürüm:** v0.18.1\n",
			[]string{"0.18.1"}},
		{"the version of a document", "**Document Version**: 1.2\n", nil},
		{"two banners", "**Version:** v0.18.1 | **Version:** v0.16.3\n", []string{"0.18.1", "0.16.3"}},
		{"a banner which states no version", "**Version:**\nv0.18.1\n", []string{""}},
		{"no banner", "# Title\n\n**Last Updated:** December 25, 2026\n", nil},
		{"a label of other words", "**Version Reviewed**: v0.14.0\n", nil},
		{"a label in a span of code", "A page opens with `**Version:** v0.16.3`.\n", nil},
		{"a label in a fence", "```md\n**Version:** v0.16.3\n```\n", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.banners, VersionBanners(test.document))
		})
	}
}
