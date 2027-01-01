package i18n

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The hints that teach how to call templateden_gorev_olustur name the
// parameter values, as the registry does, in both languages: the template
// aliases hint of the CLI and the usage command of the answers
func TestTheTemplateHintsNameValues(t *testing.T) {
	require.NoError(t, Initialize())

	for _, lang := range SupportedLanguages() {
		aliases := TWithLang(lang, "display.templateAliasesInfo", map[string]interface{}{"ID": "bug"})
		assert.Contains(t, aliases, "values=", lang+": "+aliases)
		assert.NotContains(t, aliases, "degerler=", lang+": "+aliases)

		usage := TWithLang(lang, "messages.templateUsageCommand", map[string]interface{}{
			"TemplateID": "bug", "Values": "{}",
		})
		assert.Contains(t, usage, "values=", lang+": "+usage)
		assert.NotContains(t, usage, "degerler=", lang+": "+usage)
	}
}
