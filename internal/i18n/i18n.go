// Package i18n selects German or English using the device's preferred language.
package i18n

import (
	"embed"
	"encoding/json"
	"strings"
	"sync/atomic"
)

//go:embed de.json
var translations embed.FS
var german map[string]string
var selected atomic.Bool

func init() {
	data, err := translations.ReadFile("de.json")
	if err != nil {
		panic(err)
	}
	if err = json.Unmarshal(data, &german); err != nil {
		panic(err)
	}
	tag := deviceLocale()
	SetLocale(tag)
}

// SetLocale selects the primary device language. Unsupported locales use English.
// A language change takes effect when the app is restarted; tests can select it explicitly.
func SetLocale(tag string) {
	tag = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(tag), "_", "-"))
	base := strings.FieldsFunc(tag, func(r rune) bool { return r == '-' || r == '.' || r == '@' })
	selected.Store(len(base) > 0 && base[0] == "de")
}

// Language returns the active supported language code.
func Language() string {
	if selected.Load() {
		return "de"
	}
	return "en"
}

// T returns the German translation or the English source text as a safe fallback.
func T(english string) string {
	if selected.Load() {
		if value, ok := german[english]; ok {
			return value
		}
	}
	return english
}
