package utils

import (
	"html"
	"strings"
	"unicode"

	"github.com/microcosm-cc/bluemonday"
)

// StripHTML will strip HTML tags from a string.
func StripHTML(s string) string {
	p := bluemonday.NewPolicy()
	return p.Sanitize(s)
}

// withoutInvisibleControls takes out control characters except line breaks and tabs.
// A backup of the database would end a text at the first NUL.
func withoutInvisibleControls(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s)
}

// MakeSafeStringOfLength will take a string and strip HTML tags,
// trim whitespace, and limit the length.
func MakeSafeStringOfLength(s string, length int) string {
	newString, fullyUnescaped := unescapeHTML(s)
	// Before the tags are taken out, or "<", an invisible character and "script>"
	// would become one after it.
	newString = StripHTML(withoutInvisibleControls(newString))
	// Only decode display entities after the input is stable. If the pass limit
	// was reached, preserving the encoding prevents latent markup from activating.
	if fullyUnescaped {
		newString = html.UnescapeString(newString)
	}

	// Convert utf-8 string into Unicode code points.
	codePoints := []rune(newString)

	if len(codePoints) > length {
		codePoints = codePoints[:length]
	}

	newString = string(codePoints)
	newString = strings.TrimSpace(newString)

	return newString
}

func unescapeHTML(s string) (string, bool) {
	const maxPasses = 8
	for range maxPasses {
		unescaped := html.UnescapeString(s)
		if unescaped == s {
			return s, true
		}
		s = unescaped
	}
	return s, false
}
