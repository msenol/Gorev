package mcp

import (
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The example the missing-fields answer shows names the parameter as the
// registry does: values, not degerler, the alias a caller may still send but
// no user should be taught
func TestTheExampleOfAMissingFieldNamesValues(t *testing.T) {
	_, handlers, cleanup := setupTestEnvironment(t)
	defer cleanup()

	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	result, err := handlers.TemplatedenGorevOlustur(map[string]interface{}{
		constants.ParamTemplateID: "bug",
		constants.ParamValues:     map[string]interface{}{"title": "Only a title"},
	})
	require.NoError(t, err)
	text := getResultText(result)
	assert.Contains(t, text, "values=", text)
	assert.NotContains(t, text, "degerler=", text)
}
