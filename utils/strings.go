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

// withoutTags takes out HTML and returns the text as people read it.
//
// The filter leaves a "<" that begins no tag, and a tag that it takes out can have
// stood between that and the rest of another one. So it goes on until nothing changes.
func withoutTags(s string) string {
	const maxPasses = 8
	for range maxPasses {
		unescaped, isAll := unescapeHTML(s)
		filtered := StripHTML(unescaped)
		// With so many layers it stays encoded, and nothing in it can become active.
		if !isAll {
			return filtered
		}
		text := html.UnescapeString(filtered)
		if text == s {
			return s
		}
		s = text
	}
	return StripHTML(s)
}

// MakeSafeStringOfLength will take a string and strip HTML tags,
// trim whitespace, and limit the length.
func MakeSafeStringOfLength(s string, length int) string {
	newString := withoutTags(s)

	// Convert utf-8 string into Unicode code points.
	codePoints := []rune(newString)

	if len(codePoints) > length {
		codePoints = codePoints[:length]
	}

	newString = string(codePoints)
	newString = strings.TrimSpace(newString)

	return newString
}

// unescapeHTML decodes entities until none is left, and tells whether it got that far.
// Control characters go in each pass. One within "&lt;" keeps it from being decoded, so
// taking it out later would leave a tag that nobody has looked at.
func unescapeHTML(s string) (string, bool) {
	const maxPasses = 8
	for range maxPasses {
		unescaped := withoutInvisibleControls(html.UnescapeString(s))
		if unescaped == s {
			return s, true
		}
		s = unescaped
	}
	return s, false
}
