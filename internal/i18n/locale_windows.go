//go:build windows

package i18n

import (
	"github.com/jeandeaual/go-locale"
	"golang.org/x/sys/windows"
)

func deviceLocale() string {
	// Prefer the display language over regional date/number formatting settings.
	tags, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err == nil && len(tags) > 0 {
		return tags[0]
	}
	tag, _ := locale.GetLocale()
	return tag
}
