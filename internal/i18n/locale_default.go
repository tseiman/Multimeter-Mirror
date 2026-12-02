//go:build !windows

package i18n

import "github.com/jeandeaual/go-locale"

func deviceLocale() string {
	tag, _ := locale.GetLocale()
	return tag
}
