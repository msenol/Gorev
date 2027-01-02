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

// initializeWithEmbedded loads the nested locale files from the filesystem when they
// are there (development) and from the embedded copy otherwise, and flattens each
// into the dotted keys the bundle is read by. The nested files are the only copy:
// there is no second, flat file to keep in step with them.
func initializeWithEmbedded() error {
	bundle := i18n.NewBundle(language.Turkish) // Default language is Turkish
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

	var files []*i18n.MessageFile
	var lastErr error

	for _, name := range []string{"tr.json", "en.json"} {
		data, err := readLocaleFile(name)
		if err != nil {
			lastErr = err
			continue
		}
		flat, err := flattenLocaleData(data)
		if err != nil {
			lastErr = fmt.Errorf("%s: %w", name, err)
			continue
		}
		if file, err := bundle.ParseMessageFileBytes(flat, name); err == nil {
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

// readLocaleFile reads a locale file from the filesystem when it is there
// (development) and from the embedded copy otherwise
func readLocaleFile(name string) ([]byte, error) {
	if data, err := os.ReadFile(getLocaleFilePath(name)); err == nil {
		return data, nil
	}
	return embeddedLocales.ReadFile("locales/" + name)
}

// flattenLocaleData turns a nested locale document into the flat JSON of its
// dotted keys, which is how the bundle reads the messages
func flattenLocaleData(data []byte) ([]byte, error) {
	var nested map[string]any
	if err := json.Unmarshal(data, &nested); err != nil {
		return nil, err
	}
	flat, err := FlattenLocale(nested)
	if err != nil {
		return nil, err
	}
	return json.Marshal(flat)
}

// FlattenLocale turns a nested locale into the map of its dotted keys to its
// messages; a leaf which is not a message is an error, not a dropped key. The
// loader reads the bundles through it, and the tests which read the locale
// files do too, so the flattening exists once.
func FlattenLocale(nested map[string]any) (map[string]string, error) {
	flat := map[string]string{}
	var walk func(prefix string, value map[string]any) error
	walk = func(prefix string, value map[string]any) error {
		for key, item := range value {
			id := key
			if prefix != "" {
				id = prefix + "." + key
			}
			switch v := item.(type) {
			case map[string]any:
				if err := walk(id, v); err != nil {
					return err
				}
			case string:
				flat[id] = v
			default:
				return fmt.Errorf("%s is a %T, not a message", id, item)
			}
		}
		return nil
	}
	if err := walk("", nested); err != nil {
		return nil, err
	}
	return flat, nil
}
