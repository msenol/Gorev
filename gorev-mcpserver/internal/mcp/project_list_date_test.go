package mcp

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The creation date proje_listele prints names its month in the language of
// the answer: a Turkish answer says Haz for June, not the Jun of the Go
// layout both languages shared
func TestProjeListeleNamesTheMonthInTheLanguageOfTheAnswer(t *testing.T) {
	_, handlers, cleanup := setupTestEnvironment(t)
	defer cleanup()

	proje := &gorev.Proje{
		ID:        uuid.NewString(),
		Name:      "Haziran Projesi",
		CreatedAt: time.Date(2026, 6, 15, 10, 30, 0, 0, time.Local),
		UpdatedAt: time.Date(2026, 6, 15, 10, 30, 0, 0, time.Local),
	}
	require.NoError(t, handlers.isYonetici.VeriYonetici().ProjeKaydet(context.Background(), proje))

	for _, tc := range []struct {
		lang      string
		expected  string
		forbidden string
	}{
		{"tr", "15 Haz 2026", "15 Jun 2026"},
		{"en", "15 Jun 2026", "15 Haz 2026"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(tc.lang))
			t.Cleanup(func() { _ = i18n.SetLanguage("") })

			result, err := handlers.ProjeListele(map[string]interface{}{})
			require.NoError(t, err)
			text := getResultText(result)
			assert.Contains(t, text, tc.expected, text)
			assert.NotContains(t, text, tc.forbidden, text)
		})
	}
}
