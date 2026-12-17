package i18n

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestInitialize pins that Initialize loads the bundles whatever the language of
// the process is: the language is not an argument of the loading
func TestInitialize(t *testing.T) {
	t.Setenv(LanguageEnv, "")
	t.Setenv("LANG", "")
	assert.NoError(t, Initialize())
	assert.True(t, IsInitialized())
	assert.Contains(t, T("common.validation.required", map[string]interface{}{"Param": "x"}), "gerekli")

	t.Setenv(LanguageEnv, "en")
	assert.Contains(t, T("common.validation.required", map[string]interface{}{"Param": "x"}), "required")
}

// TestSetLanguage pins that the language of the process is checked: a supported one
// is set, anything else is refused
func TestSetLanguage(t *testing.T) {
	assert.NoError(t, Initialize())

	assert.NoError(t, SetLanguage("en"))
	assert.Equal(t, "en", GetCurrentLanguage())
	assert.NoError(t, SetLanguage("tr"))
	assert.Equal(t, "tr", GetCurrentLanguage())

	err := SetLanguage("invalid")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported language")
	assert.Equal(t, "tr", GetCurrentLanguage(), "a refused language changes nothing")

	// An empty language leaves it to the environment
	t.Setenv(LanguageEnv, "en")
	assert.NoError(t, SetLanguage(""))
	assert.Equal(t, "en", GetCurrentLanguage())
	t.Cleanup(func() { _ = SetLanguage("") })
}

// TestSetLanguageDoesNotNeedTheBundles pins that the language of the process can
// be set before the bundles are loaded
func TestSetLanguageDoesNotNeedTheBundles(t *testing.T) {
	originalManager := globalManager
	globalManager = nil
	defer func() { globalManager = originalManager }()

	assert.NoError(t, SetLanguage("en"))
	assert.Equal(t, "key", T("key"))
	assert.Equal(t, "en", GetCurrentLanguage())
	assert.NoError(t, SetLanguage("tr"))
}

func TestT(t *testing.T) {
	// Initialize with Turkish
	err := Initialize()
	assert.NoError(t, err)

	tests := []struct {
		name     string
		key      string
		data     map[string]interface{}
		expected string
		contains string
	}{
		{
			name:     "Simple key translation",
			key:      "common.validation.not_found",
			data:     nil,
			contains: "bulunamadı", // Should contain Turkish word
		},
		{
			name:     "Key with template data",
			key:      "common.operations.create_failed",
			data:     map[string]interface{}{"Entity": "data_manager", "Error": "test error"},
			contains: "test error",
		},
		{
			name:     "Non-existent key returns key itself",
			key:      "non.existent.key",
			data:     nil,
			expected: "non.existent.key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := T(tt.key, tt.data)

			if tt.expected != "" {
				assert.Equal(t, tt.expected, result)
			} else if tt.contains != "" {
				assert.Contains(t, result, tt.contains)
			}

			// Result should never be empty
			assert.NotEmpty(t, result)
		})
	}
}

func TestTWithLanguageSwitching(t *testing.T) {
	assert.NoError(t, Initialize())
	t.Cleanup(func() { _ = SetLanguage("") })

	assert.NoError(t, SetLanguage("tr"))
	turkishResult := T("common.validation.not_found", map[string]interface{}{"Entity": "görev", "Error": "test"})

	// Switch to English
	assert.NoError(t, SetLanguage("en"))
	englishResult := T("common.validation.not_found", map[string]interface{}{"Entity": "görev", "Error": "test"})

	assert.Contains(t, turkishResult, "bulunamadı")
	assert.Contains(t, englishResult, "not found")
}

func TestMultipleInitializations(t *testing.T) {
	// Test that multiple initializations don't cause issues
	err1 := Initialize()
	assert.NoError(t, err1)

	err2 := Initialize()
	assert.NoError(t, err2)

	// Should be able to translate after multiple initializations
	result := T("common.validation.not_found", map[string]interface{}{"Entity": "görev", "Error": "test"})
	assert.NotEmpty(t, result)
}

// Test additional manager.go functions not covered by existing tests

func TestGetCurrentLanguage(t *testing.T) {
	// GetCurrentLanguage names the language of the process; a language stored in a
	// context does not change it
	assert.NoError(t, Initialize())
	t.Cleanup(func() { _ = SetLanguage("") })
	t.Setenv(LanguageEnv, "")

	assert.Equal(t, "tr", GetCurrentLanguage())
	assert.NoError(t, SetLanguage("en"))
	assert.Equal(t, "en", GetCurrentLanguage())
	assert.Equal(t, "en", FromContext(context.Background()), "the process names the language when the context does not")
	assert.Equal(t, "tr", FromContext(WithLanguage(context.Background(), "tr")))
}

// TestFromContext pins the one rule for the language: the context, then the
// language the process set, then the environment, then Turkish.
func TestFromContext(t *testing.T) {
	assert.NoError(t, Initialize())
	t.Cleanup(func() { _ = SetLanguage("") })

	t.Run("Turkish when nothing names a language", func(t *testing.T) {
		_ = SetLanguage("")
		t.Setenv(LanguageEnv, "")
		t.Setenv("LANG", "")
		assert.Equal(t, "tr", FromContext(context.Background()))
	})

	t.Run("the context names the language", func(t *testing.T) {
		_ = SetLanguage("")
		t.Setenv(LanguageEnv, "")
		assert.Equal(t, "en", FromContext(WithLanguage(context.Background(), "en")))
	})

	t.Run("the environment names the language when the context does not", func(t *testing.T) {
		_ = SetLanguage("")
		t.Setenv(LanguageEnv, "en")
		assert.Equal(t, "en", FromContext(context.Background()))
		assert.Equal(t, "tr", FromContext(WithLanguage(context.Background(), "tr")))
	})

	t.Run("the language the process set comes before the environment", func(t *testing.T) {
		assert.NoError(t, SetLanguage("en"))
		t.Setenv(LanguageEnv, "tr")
		assert.Equal(t, "en", FromContext(context.Background()))
		assert.NoError(t, SetLanguage(""))
		assert.Equal(t, "tr", FromContext(context.Background()), "an empty language leaves it to the environment")
	})
}

// TestTFollowsTheProcessLanguage pins that T translates in the language of the
// process, which GOREV_LANG names until the process sets one
func TestTFollowsTheProcessLanguage(t *testing.T) {
	assert.NoError(t, Initialize())
	t.Cleanup(func() { _ = SetLanguage("") })
	_ = SetLanguage("")

	data := map[string]interface{}{"Entity": "task", "Error": "test"}
	t.Setenv(LanguageEnv, "en")
	assert.Contains(t, T("common.validation.not_found", data), "not found")
	assert.Equal(t, "en", GetCurrentLanguage())

	t.Setenv(LanguageEnv, "tr")
	assert.Contains(t, T("common.validation.not_found", data), "bulunamadı")
	assert.Equal(t, "tr", GetCurrentLanguage())

	// A language the process set is the one T follows, over the environment
	t.Setenv(LanguageEnv, "tr")
	assert.NoError(t, SetLanguage("en"))
	assert.Contains(t, T("common.validation.not_found", data), "not found")
}

// TestDetectLanguage pins the order of the detection: GOREV_LANG, then the prefix
// of LANG, then Turkish; a LANG too short to hold a language is not one
func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		name string
		env  string
		lang string
		want string
	}{
		{name: "nothing", want: "tr"},
		{name: "GOREV_LANG", env: "en", want: "en"},
		{name: "a GOREV_LANG the bundles lack falls through to LANG", env: "fr", lang: "en_US.UTF-8", want: "en"},
		{name: "GOREV_LANG comes before LANG", env: "tr", lang: "en_US.UTF-8", want: "tr"},
		{name: "LANG by its prefix", lang: "tr_TR.UTF-8", want: "tr"},
		{name: "LANG with a language only", lang: "en", want: "en"},
		{name: "a LANG the bundles lack", lang: "de_DE.UTF-8", want: "tr"},
		{name: "a one-letter LANG does not panic", lang: "e", want: "tr"},
		{name: "a two-letter LANG the bundles lack", lang: "fr", want: "tr"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(LanguageEnv, tt.env)
			t.Setenv("LANG", tt.lang)
			assert.Equal(t, tt.want, DetectLanguage())
		})
	}
}

func TestIsInitialized(t *testing.T) {
	// Reset global manager first (simulate uninitialized state)
	originalManager := globalManager
	globalManager = nil

	// Test uninitialized state
	assert.False(t, IsInitialized())

	// Test initialized state
	err := Initialize()
	assert.NoError(t, err)
	assert.True(t, IsInitialized())

	// Restore original state
	globalManager = originalManager
}

func TestTWithUninitializedManager(t *testing.T) {
	// Reset global manager to simulate uninitialized state
	originalManager := globalManager
	globalManager = nil
	defer func() { globalManager = originalManager }()

	// Should return the key itself when manager is not initialized
	result := T("test.key", map[string]interface{}{"data": "value"})
	assert.Equal(t, "test.key", result)
}

// New tests for TWithLang (per-request language support)

func TestTWithLang(t *testing.T) {
	// Initialize with Turkish
	err := Initialize()
	assert.NoError(t, err)

	tests := []struct {
		name     string
		lang     string
		key      string
		data     map[string]interface{}
		contains string
	}{
		{
			name:     "Turkish translation",
			lang:     "tr",
			key:      "common.validation.not_found",
			data:     map[string]interface{}{"Entity": "görev", "Error": "test"},
			contains: "bulunamadı",
		},
		{
			name:     "English translation",
			lang:     "en",
			key:      "common.validation.not_found",
			data:     map[string]interface{}{"Entity": "task", "Error": "test"},
			contains: "not found",
		},
		{
			name:     "Invalid language defaults to Turkish",
			lang:     "invalid",
			key:      "common.validation.not_found",
			data:     map[string]interface{}{"Entity": "görev", "Error": "test"},
			contains: "bulunamadı",
		},
		{
			name:     "Non-existent key returns key itself",
			lang:     "en",
			key:      "non.existent.key",
			data:     nil,
			contains: "non.existent.key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TWithLang(tt.lang, tt.key, tt.data)
			assert.Contains(t, result, tt.contains)
			assert.NotEmpty(t, result)
		})
	}
}

func TestTWithLangConcurrentAccess(t *testing.T) {
	// Initialize
	err := Initialize()
	assert.NoError(t, err)

	// Test concurrent access with different languages
	// This verifies that per-request localizers don't interfere with each other
	const numGoroutines = 10
	done := make(chan bool, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		lang := "tr"
		if i%2 == 0 {
			lang = "en"
		}

		go func(language string) {
			defer func() { done <- true }()

			// Make multiple translation calls
			for j := 0; j < 100; j++ {
				result := TWithLang(language, "common.validation.not_found",
					map[string]interface{}{"Entity": "test", "Error": "err"})
				assert.NotEmpty(t, result)

				// Verify language-specific content
				if language == "tr" {
					assert.Contains(t, result, "bulunamadı")
				} else {
					assert.Contains(t, result, "not found")
				}
			}
		}(lang)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
}

func TestTWithLangTemplateData(t *testing.T) {
	err := Initialize()
	assert.NoError(t, err)

	tests := []struct {
		name     string
		lang     string
		key      string
		data     map[string]interface{}
		contains []string
	}{
		{
			name:     "Turkish with template data",
			lang:     "tr",
			key:      "common.operations.create_failed",
			data:     map[string]interface{}{"Entity": "veri yöneticisi", "Error": "bağlantı hatası"},
			contains: []string{"veri yöneticisi", "bağlantı hatası"},
		},
		{
			name:     "English with template data",
			lang:     "en",
			key:      "common.operations.create_failed",
			data:     map[string]interface{}{"Entity": "data manager", "Error": "connection error"},
			contains: []string{"data manager", "connection error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TWithLang(tt.lang, tt.key, tt.data)
			for _, str := range tt.contains {
				assert.Contains(t, result, str)
			}
		})
	}
}

func TestTBackwardCompatibility(t *testing.T) {
	// Initialize does not choose a language; T follows the process, which is
	// Turkish when GOREV_LANG is unset
	err := Initialize()
	assert.NoError(t, err)
	t.Setenv(LanguageEnv, "")

	result := T("common.validation.not_found", map[string]interface{}{"Entity": "görev", "Error": "test"})
	assert.Contains(t, result, "bulunamadı", "T() should answer in Turkish when GOREV_LANG is unset")
}

func TestGetCurrentLanguageWithUninitializedManager(t *testing.T) {
	// Reset global manager to simulate uninitialized state
	originalManager := globalManager
	globalManager = nil
	defer func() { globalManager = originalManager }()

	// Should return default "tr" when manager is not initialized
	result := GetCurrentLanguage()
	assert.Equal(t, "tr", result)
}

// TestInitializeWithEmbeddedFallback pins that the bundles load from the embedded
// copy, whatever the language of the process
func TestInitializeWithEmbeddedFallback(t *testing.T) {
	t.Setenv(LanguageEnv, "en")
	assert.NoError(t, Initialize())
	assert.True(t, IsInitialized())
	assert.NotEmpty(t, T("error.noArguments", nil))
}

func TestEmbeddedLocaleData(t *testing.T) {
	// Test that embedded locale data is valid JSON and contains expected keys
	assert.NoError(t, Initialize())
	t.Cleanup(func() { _ = SetLanguage("") })
	assert.NoError(t, SetLanguage("tr"))

	// Test Turkish embedded keys - using keys that exist in mock
	trResult := T("tools.params.descriptions.gorev_id", nil)
	assert.NotEmpty(t, trResult)
	assert.NotEqual(t, "tools.params.descriptions.gorev_id", trResult) // Should be translated
	assert.Contains(t, trResult, "ID")                                 // Translation contains ID

	// Switch to English and test
	assert.NoError(t, SetLanguage("en"))

	enResult := T("tools.params.descriptions.gorev_id", nil)
	assert.NotEmpty(t, enResult)
	assert.NotEqual(t, "tools.params.descriptions.gorev_id", enResult) // Should be translated
	assert.Contains(t, enResult, "ID")                                 // English translation contains ID
}

func TestHasKey(t *testing.T) {
	err := Initialize()
	assert.NoError(t, err)

	// HasKey knows the keys of the loaded locale files
	tests := []struct {
		name     string
		key      string
		expected bool
	}{
		{
			name:     "Known parameter key",
			key:      "tools.params.descriptions.gorev_id",
			expected: true,
		},
		{
			name:     "Another known key",
			key:      "tools.params.descriptions.template_id",
			expected: true,
		},
		{
			name:     "Non-existing key",
			key:      "non.existent.key",
			expected: false,
		},
		{
			name:     "Empty key",
			key:      "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HasKey(tt.key)
			assert.Equal(t, tt.expected, result)
		})
	}
}
