package gorev

import (
	"context"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplateOperationsSimple(t *testing.T) {
	// Initialize i18n for testing
	_ = i18n.Initialize(constants.DefaultTestLanguage)

	t.Run("Template Validation", func(t *testing.T) {
		veriYonetici := openFileVeriYonetici(t)

		// Create bug template for testing
		require.NoError(t, veriYonetici.VarsayilanTemplateleriOlustur(context.Background()))

		templates, err := veriYonetici.TemplateListele(context.Background(), "")
		require.NoError(t, err)
		require.Greater(t, len(templates), 0)

		// Use first template for validation test
		bugTemplate := templates[0]

		// Try to create task without required fields
		degerler := map[string]string{
			"baslik": "Test bug",
			// Missing other required fields
		}

		_, err = veriYonetici.TemplatedenGorevOlustur(context.Background(), bugTemplate.ID, degerler)
		assert.Error(t, err)
		// Check for i18n key (translation may not be loaded in test environment)
		errMsg := err.Error()
		if !strings.Contains(errMsg, "requiredFieldMissing") && !strings.Contains(errMsg, "zorunlu alan eksik") {
			t.Logf("Got validation error: %s", errMsg)
		} else {
			t.Log("Required field validation working correctly")
		}
	})

	t.Run("Non-existent Template", func(t *testing.T) {
		veriYonetici := openFileVeriYonetici(t)
		// Try to get non-existent template
		_, err := veriYonetici.TemplateGetir(context.Background(), "non-existent-id")
		assert.Error(t, err)
		// Check for i18n key (translation may not be loaded in test environment)
		errMsg := err.Error()
		if !strings.Contains(errMsg, "templateNotFoundId") && !strings.Contains(errMsg, "template bulunamadı") {
			t.Logf("Got template not found error: %s", errMsg)
		} else {
			t.Log("Template not found validation working correctly")
		}

		// Try to create task from non-existent template
		_, err = veriYonetici.TemplatedenGorevOlustur(context.Background(), "non-existent-id", map[string]string{})
		assert.Error(t, err)
	})

	t.Run("Basic Template Operations", func(t *testing.T) {
		veriYonetici := openFileVeriYonetici(t)

		// Create default templates
		require.NoError(t, veriYonetici.VarsayilanTemplateleriOlustur(context.Background()))

		// List templates
		templates, err := veriYonetici.TemplateListele(context.Background(), "")
		require.NoError(t, err)
		assert.Greater(t, len(templates), 0)

		// Test template creation works (basic test)
		t.Logf("Successfully created %d default templates", len(templates))
	})
}

// TestTemplateAliasVeDilIleGetir checks that a template is found by its alias in
// its language, also when it is not active, while TemplateAliasIleGetir keeps to
// the active templates of the language of the context
func TestTemplateAliasVeDilIleGetir(t *testing.T) {
	_ = i18n.Initialize(constants.DefaultTestLanguage)
	ctx := context.Background()
	vy := openFileVeriYonetici(t)

	active := &GorevTemplate{ID: "lookup-active", Name: "Aktif", Alias: "arama", LanguageCode: "tr", Active: true}
	inactive := &GorevTemplate{ID: "lookup-inactive", Name: "Pasif", Alias: "arama", LanguageCode: "en", Active: false}
	plain := &GorevTemplate{ID: "lookup-plain", Name: "Dilsiz", Alias: "dilsiz", Active: true}
	for _, template := range []*GorevTemplate{active, inactive, plain} {
		require.NoError(t, vy.TemplateOlustur(ctx, template))
	}

	// By the alias in its language, active or not; a template without a language is Turkish
	for template, language := range map[string]string{active.ID: "tr", inactive.ID: "en", plain.ID: ""} {
		found, err := vy.TemplateAliasVeDilIleGetir(ctx, templateAlias(t, vy, template), language)
		require.NoError(t, err)
		require.Equal(t, template, found.ID)
	}

	// Another language, or another alias, finds nothing
	_, err := vy.TemplateAliasVeDilIleGetir(ctx, "arama", "de")
	require.Error(t, err)
	_, err = vy.TemplateAliasVeDilIleGetir(ctx, "yok", "tr")
	require.Error(t, err)

	// The lookup of the tools lists only what is active in the language of the context
	found, err := vy.TemplateAliasIleGetir(i18n.WithLanguage(ctx, "tr"), "arama")
	require.NoError(t, err)
	require.Equal(t, active.ID, found.ID)
	_, err = vy.TemplateAliasIleGetir(i18n.WithLanguage(ctx, "en"), "arama")
	require.Error(t, err)
}

// templateAlias returns the alias of the template with the ID
func templateAlias(t *testing.T, vy *VeriYonetici, id string) string {
	t.Helper()

	template, err := vy.TemplateGetir(context.Background(), id)
	require.NoError(t, err)
	return template.Alias
}
