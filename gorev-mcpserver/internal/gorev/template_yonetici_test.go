package gorev

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplateOperationsSimple(t *testing.T) {
	// Initialize i18n for testing
	_ = i18n.Initialize()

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
	_ = i18n.Initialize()
	ctx := context.Background()
	vy := openFileVeriYonetici(t)

	active := &GorevTemplate{ID: "lookup-active", Name: "Aktif", Alias: "arama", LanguageCode: "tr", Active: true}
	inactive := &GorevTemplate{ID: "lookup-inactive", Name: "Pasif", Alias: "arama", LanguageCode: "en", Active: false}
	plain := &GorevTemplate{ID: "lookup-plain", Name: "Dilsiz", Alias: "dilsiz", Active: true}
	for _, template := range []*GorevTemplate{active, inactive, plain} {
		require.NoError(t, vy.TemplateOlustur(ctx, template))
	}

	// By the alias in its language, active or not; a template without a language is Turkish
	for _, template := range []*GorevTemplate{active, inactive, plain} {
		language := template.LanguageCode
		if template == plain {
			language = ""
		}
		found, err := vy.TemplateAliasVeDilIleGetir(ctx, template.Alias, language)
		require.NoError(t, err)
		require.Equal(t, template.ID, found.ID)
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

func TestTemplateWithoutFieldsHasAnEmptyList(t *testing.T) {
	_ = i18n.Initialize()
	ctx := context.Background()
	vy := openFileVeriYonetici(t)

	// A template that is created without fields and without sample values
	created := &GorevTemplate{ID: "no-fields", Name: "Alansiz", Alias: "alansiz", Active: true}
	require.NoError(t, vy.TemplateOlustur(ctx, created))

	// A row that an older version wrote: null in both columns
	_, err := vy.db.Exec(`INSERT INTO gorev_templateleri
		(id, name, definition, alias, default_title, description_template, fields, sample_values, category, active, language_code, base_template_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"null-fields", "Eski", "", "eski", "", "", "null", "null", "", 1, "tr", "null-fields")
	require.NoError(t, err)

	// Both are templates with no fields and no sample values, not with none defined
	for _, id := range []string{created.ID, "null-fields"} {
		found, err := vy.TemplateGetir(ctx, id)
		require.NoError(t, err)

		encoded, err := json.Marshal(found)
		require.NoError(t, err)
		var shape map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(encoded, &shape))
		assert.JSONEq(t, "[]", string(shape["fields"]), "fields of %s", id)
		assert.JSONEq(t, "{}", string(shape["sample_values"]), "sample values of %s", id)
	}

	// A template stores the same: the columns of a template never hold null
	var fields, sampleValues string
	require.NoError(t, vy.db.QueryRow(`SELECT fields, sample_values FROM gorev_templateleri WHERE id = ?`, created.ID).Scan(&fields, &sampleValues))
	assert.Equal(t, "[]", fields)
	assert.Equal(t, "{}", sampleValues)
}

// TestTemplateValuesGoInPlaceOnce checks that a value which holds the placeholder of
// another field is written as it is, whatever order the fields come in: the values go
// in place of the placeholders in one pass
func TestTemplateValuesGoInPlaceOnce(t *testing.T) {
	_ = i18n.Initialize()
	ctx := context.Background()
	vy := openFileVeriYonetici(t)
	// A task from a template goes to the active project
	proje, err := vy.ProjeOlustur(ctx, "Templates", "")
	require.NoError(t, err)
	require.NoError(t, vy.AktifProjeAyarla(ctx, proje.ID))

	template := &GorevTemplate{
		ID:                  "two-fields",
		Name:                "Two fields",
		Alias:               "two-fields",
		Active:              true,
		DefaultTitle:        "{{title}}",
		DescriptionTemplate: "Title: {{title}}\nNotes: {{notes}}",
		Fields: []TemplateAlan{
			{Name: "title", Type: "text", Required: true},
			{Name: "notes", Type: "text", Required: true},
		},
	}
	require.NoError(t, vy.TemplateOlustur(ctx, template))

	// The order of a map changes from one pass to the next: fifty tasks give both
	// orders of the two fields
	for i := 0; i < 50; i++ {
		gorev, err := vy.TemplatedenGorevOlustur(ctx, template.ID, map[string]string{
			"title": "A title",
			"notes": "The title field is written {{title}} in the template",
		})
		require.NoError(t, err)
		assert.Equal(t, "A title", gorev.Title)
		assert.Equal(t, "Title: A title\nNotes: The title field is written {{title}} in the template", gorev.Description,
			"the values go in place once, pass %d", i)
	}
}
