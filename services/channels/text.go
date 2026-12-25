package channels

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/language"
)

// maxLanguageLength is enough for a language, a script and a region.
const maxLanguageLength = 35

// cleanLine makes one line of what somebody wrote, without characters that are
// not visible or turn the text around them.
func cleanLine(text string) string {
	return strings.Join(strings.Fields(strings.Map(cleanRune, text)), " ")
}

// cleanText is cleanLine for text that may have several lines.
func cleanText(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = cleanLine(line)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func cleanRune(r rune) rune {
	switch {
	case unicode.IsSpace(r), r == '\u2028', r == '\u2029':
		return ' '
	case unicode.IsControl(r):
		return -1
	// Zero-width spaces, which make two texts that look the same differ.
	case r == '\u200b', r == '\u2060', r == '\ufeff':
		return -1
	// Embedded and isolated directions, which can reorder what follows. The
	// marks that right-to-left languages need stay.
	case r >= '\u202a' && r <= '\u202e', r >= '\u2066' && r <= '\u2069':
		return -1
	}
	return r
}

// isLongerThan counts characters, not bytes.
func isLongerThan(text string, limit int) bool {
	return utf8.RuneCountInString(text) > limit
}

// normalizeLanguage returns a language tag in its usual spelling, and false for
// something else.
func normalizeLanguage(tag string) (string, bool) {
	if tag == "" {
		return "", true
	}
	if len(tag) > maxLanguageLength {
		return "", false
	}
	// Raw keeps the code as it is. Otherwise some codes become a newer one that
	// the interface does not know.
	parsed, err := language.Raw.Parse(tag)
	if err != nil || parsed == language.Und || len(parsed.Extensions()) > 0 {
		return "", false
	}
	return parsed.String(), true
}
