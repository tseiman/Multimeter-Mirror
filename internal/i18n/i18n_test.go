package i18n

import (
	"encoding/json"
	"fmt"
	"regexp"
	"testing"
)

func TestDeviceLocaleSelection(t *testing.T) {
	previous := Language()
	t.Cleanup(func() { SetLocale(previous) })
	for _, tc := range []struct{ tag, language, reading string }{
		{"de-DE", "de", "Spannung"}, {"de_CH", "de", "Spannung"},
		{"de_AT.UTF-8", "de", "Spannung"}, {"en-US", "en", "Voltage"},
		{"fr-FR", "en", "Voltage"}, {"", "en", "Voltage"}, {"invalid", "en", "Voltage"},
	} {
		SetLocale(tc.tag)
		if Language() != tc.language || T("Voltage") != tc.reading {
			t.Fatalf("%q: %s %s", tc.tag, Language(), T("Voltage"))
		}
	}
}

func TestTranslationsPreserveFormattingAndFallback(t *testing.T) {
	previous := Language()
	t.Cleanup(func() { SetLocale(previous) })
	data, _ := translations.ReadFile("de.json")
	var entries map[string]string
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatal(err)
	}
	placeholder := regexp.MustCompile(`%[^\s%]*[a-zA-Z]`)
	for source, translated := range entries {
		if translated == "" || fmt.Sprint(placeholder.FindAllString(source, -1)) != fmt.Sprint(placeholder.FindAllString(translated, -1)) {
			t.Fatalf("invalid translation: %q -> %q", source, translated)
		}
	}
	SetLocale("de")
	if T("Untranslated diagnostic") != "Untranslated diagnostic" {
		t.Fatal("English fallback lost")
	}
	if fmt.Sprintf(T("Live · %.0f queries/s"), 20.0) != "Live · 20 Abfragen/s" {
		t.Fatal("German formatted footer failed")
	}
	SetLocale("en")
	if fmt.Sprintf(T("Live · %.0f queries/s"), 20.0) != "Live · 20 queries/s" {
		t.Fatal("English formatted footer failed")
	}
}
