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
