package i18n

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Manager holds the bundle of the loaded locale files and the message IDs they
// carry. Localizers are created per request; the manager itself has no language.
type Manager struct {
	bundle *i18n.Bundle
	ids    map[string]bool // the message IDs of every loaded locale file
}

var globalManager *Manager

// newManager builds the manager from a bundle and the locale files loaded into it
func newManager(bundle *i18n.Bundle, files ...*i18n.MessageFile) *Manager {
	ids := make(map[string]bool)
	for _, file := range files {
		for _, message := range file.Messages {
			ids[message.ID] = true
		}
	}
	return &Manager{bundle: bundle, ids: ids}
}

// Initialize loads the locale files, from the filesystem when they are there and
// from the embedded copy otherwise
func Initialize(lang string) error {
	return initializeWithEmbedded()
}

// TWithLang translates a message key with specified language and optional template data
// This is the primary translation function for multi-client support
func TWithLang(lang string, messageID string, templateData ...map[string]interface{}) string {
	if globalManager == nil {
		// Fallback to messageID if i18n is not initialized
		return messageID
	}

	// Create localizer for this specific language
	localizer := createLocalizerForLanguage(globalManager.bundle, lang)

	var data map[string]interface{}
	if len(templateData) > 0 {
		data = templateData[0]
	}

	msg, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: data,
	})

	if err != nil {
		// Return the message ID if translation fails
		return messageID
	}

	return msg
}

// T translates a message key with optional template data in the language of the
// process, the one FromContext names for a context without a language. Code that
// answers a request uses TWithLang(FromContext(ctx), ...) instead.
func T(messageID string, templateData ...map[string]interface{}) string {
	return TWithLang(FromContext(context.Background()), messageID, templateData...)
}

// SetLanguage changes the current language
// Deprecated: This function is kept for backward compatibility only
// New code should use TWithLang() for per-request language control
func SetLanguage(lang string) error {
	if globalManager == nil {
		return fmt.Errorf("i18n manager not initialized")
	}
	// Note: No-op in new architecture (per-request localizers)
	// Kept for backward compatibility
	return nil
}

// GetCurrentLanguage returns the language of the process, the one T translates in
func GetCurrentLanguage() string {
	return FromContext(context.Background())
}

// createLocalizerForLanguage creates a localizer for the specified language
// This is a helper function used by TWithLang for per-request localization
func createLocalizerForLanguage(bundle *i18n.Bundle, lang string) *i18n.Localizer {
	// Validate and normalize language
	if lang != "en" && lang != DefaultLanguage {
		lang = DefaultLanguage // Default for unsupported languages
	}

	if lang == "en" {
		return i18n.NewLocalizer(bundle, "en", DefaultLanguage) // English with Turkish fallback
	}
	return i18n.NewLocalizer(bundle, DefaultLanguage) // Turkish
}

// getLocaleFilePath returns the absolute path to a locale file
func getLocaleFilePath(filename string) string {
	// Try to get the executable directory first
	execPath, err := os.Executable()
	if err == nil {
		execDir := filepath.Dir(execPath)
		localesPath := filepath.Join(execDir, "locales", filename)
		if _, err := os.Stat(localesPath); err == nil {
			return localesPath
		}
	}

	// Try multiple relative paths for different execution contexts
	possiblePaths := []string{
		filepath.Join("locales", filename),             // Direct execution from root
		filepath.Join("..", "..", "locales", filename), // Test execution from internal/mcp/
		filepath.Join("..", "locales", filename),       // Test execution from internal/
	}

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	// Final fallback to relative path from working directory
	return filepath.Join("locales", filename)
}

// IsInitialized returns true if the i18n system is initialized
func IsInitialized() bool {
	return globalManager != nil
}
