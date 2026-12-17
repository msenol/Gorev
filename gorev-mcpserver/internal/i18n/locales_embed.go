package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed locales/*.json
var embeddedLocales embed.FS

// initializeWithEmbedded loads the flat locale files from the filesystem when they
// are there (development) and from the embedded copy otherwise. It is the only
// loading path: the runtime reads the flat files, which carry the same keys as
// the nested tr.json and en.json.
func initializeWithEmbedded() error {
	bundle := i18n.NewBundle(language.Turkish) // Default language is Turkish
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

	var files []*i18n.MessageFile
	var lastErr error

	for _, name := range []string{"tr_flat.json", "en_flat.json"} {
		path := getLocaleFilePath(name)
		if data, err := os.ReadFile(path); err == nil {
			// The filesystem has the file
			if file, err := bundle.ParseMessageFileBytes(data, path); err == nil {
				files = append(files, file)
				continue
			} else {
				lastErr = err
			}
		}
		// Else the embedded copy
		data, err := embeddedLocales.ReadFile("locales/" + name)
		if err != nil {
			lastErr = err
			continue
		}
		if file, err := bundle.ParseMessageFileBytes(data, name); err == nil {
			files = append(files, file)
		} else {
			lastErr = err
		}
	}

	if len(files) == 0 {
		if lastErr != nil {
			return fmt.Errorf("failed to load any locale files (neither filesystem nor embedded), last error: %w", lastErr)
		}
		return fmt.Errorf("failed to load any locale files (neither filesystem nor embedded)")
	}

	globalManager = newManager(bundle, files...)

	return nil
}
