package copyright

import (
	"strings"
	"unicode"

	"golang.org/x/text/width"
)

const (
	// quoteMark is in front of every line of a notice.
	quoteMark = "| "
	// quoteWidth is how much of a notice is in one line, in columns of a font whose
	// letters all have the same width. Mail programs break longer lines themselves,
	// and what they put into the next line has no mark.
	quoteWidth = 70
	// linkTail is how far from the end of a line a long link is broken after a sign
	// that divides it, rather than anywhere.
	linkTail = 25
	// maxMarks is how many accents a letter keeps. No language needs as many, and
	// more of them cover the lines around it.
	maxMarks = 8

	// maxCluster is as wide as the largest emoji are when a font can't join them.
	maxCluster = 20

	zeroWidthNonJoiner = '\u200c'
	zeroWidthJoiner    = '\u200d'
)

// quoted marks every line of a notice, so that nothing in it can look like a word of
// the operator. Mail programs hide what is behind a ">".
func quoted(text string) string {
	var lines []string
	isBlank := false
	for _, paragraph := range strings.Split(lineBreaks.Replace(text), "\n") {
		words := strings.Fields(withoutBlanks(paragraph))
		// Many empty lines push what follows them out of sight.
		if len(words) == 0 && isBlank {
			continue
		}
		isBlank = len(words) == 0
		lines = append(lines, wrap(words)...)
	}
	return quoteMark + strings.Join(lines, "\n"+quoteMark)
}

// withoutBlanks makes a plain space of every letter that is as empty as one, and
// drops those that take no room, such as marks for the direction. The joiners stay
// between letters, because Persian, Hindi and emoji are written with them.
func withoutBlanks(text string) string {
	var clean strings.Builder
	marks := 0
	// after is the letter before, or 0 where a joiner has nothing to join.
	after := rune(0)
	letters := []rune(text)
	for i, r := range letters {
		if r != '\n' && isEmptyLetter(r) {
			r = ' '
		}
		if r == zeroWidthJoiner || r == zeroWidthNonJoiner {
			if after == 0 || i+1 == len(letters) || takesNoRoom(letters[i+1]) || isEmptyLetter(letters[i+1]) || unicode.IsSpace(letters[i+1]) {
				continue
			}
			clean.WriteRune(r)
			after, marks = 0, 0
			continue
		}
		if takesNoRoom(r) {
			continue
		}
		if unicode.Is(unicode.M, r) {
			if marks++; marks > maxMarks {
				continue
			}
		} else {
			marks = 0
		}
		clean.WriteRune(r)
		if after = r; unicode.IsSpace(r) {
			after = 0
		}
	}
	return clean.String()
}

// isEmptyLetter reports the letters that take room and show nothing.
func isEmptyLetter(r rune) bool {
	switch r {
	case '\u2800', // Braille without a dot.
		'\u115f', '\u1160', '\u3164', '\uffa0', // Hangul fillers.
		'\ufffc',     // Stands for something that is not there.
		'\U0001d159': // A note without a head.
		return true
	}
	return unicode.Is(unicode.Zs, r)
}

// takesNoRoom reports the letters that nobody can see. Those of category Cf that
// Arabic, Syriac and Kaithi draw around numbers can be seen.
func takesNoRoom(r rune) bool {
	if unicode.Is(unicode.Prepended_Concatenation_Mark, r) || isEmptyLetter(r) {
		return false
	}
	return unicode.In(r, unicode.Cf, unicode.Other_Default_Ignorable_Code_Point)
}

// cluster is what a reader sees as one letter.
type cluster struct {
	text  string
	width int
}

// wrap puts words into lines of quoteWidth. Without any there is one empty line.
func wrap(words []string) []string {
	lines, line, used := []string{}, strings.Builder{}, 0
	next := func() {
		lines = append(lines, line.String())
		line.Reset()
		used = 0
	}
	for _, word := range words {
		letters, wide := clusters(word)
		isDivided := isLink(word) || isASCII(word)
		switch {
		case line.Len() == 0:
		// A text without spaces, as in Chinese or Thai, goes on in the same line. A link
		// starts in a new one, where most fit.
		case used+1+wide <= quoteWidth, wide > quoteWidth && !isDivided:
			line.WriteByte(' ')
			used++
		default:
			next()
		}
		for used+wide > quoteWidth {
			count := fitting(letters, quoteWidth-used, isDivided)
			for _, letter := range letters[:count] {
				line.WriteString(letter.text)
				wide -= letter.width
			}
			letters = letters[count:]
			next()
		}
		for _, letter := range letters {
			line.WriteString(letter.text)
		}
		used += wide
	}
	return append(lines, line.String())
}

func isLink(word string) bool {
	return strings.Contains(word, "://") || strings.HasPrefix(strings.ToLower(word), "www.")
}

func isASCII(word string) bool {
	return !strings.ContainsFunc(word, func(r rune) bool { return r > unicode.MaxASCII })
}

// fitting returns how many letters of a word fit into columns, which can be none. A
// link ends after a sign that divides it if there is one near the end.
func fitting(letters []cluster, columns int, isDivided bool) int {
	used, count, divided := 0, 0, 0
	for _, letter := range letters {
		if used += letter.width; used > columns {
			break
		}
		count++
		if isDivided && used > columns-linkTail && strings.ContainsAny(letter.text, "/?&=#.-_") {
			divided = count
		}
	}
	if divided > 0 {
		return divided
	}
	return count
}

// clusters takes a word apart into letters with their accents, and emoji that are
// joined to one picture or have a color. It returns how wide the word is.
func clusters(word string) ([]cluster, int) {
	letters, wide, isJoined := []cluster{}, 0, false
	for _, r := range word {
		isPart := isJoined || unicode.Is(unicode.M, r) || r == zeroWidthJoiner || r == zeroWidthNonJoiner || (r >= 0x1f3fb && r <= 0x1f3ff)
		isJoined = r == zeroWidthJoiner
		columns := columnsOf(r)
		wide += columns
		// Somebody can also join letters that no font draws as one.
		if last := len(letters) - 1; isPart && last >= 0 && letters[last].width+columns <= maxCluster {
			letters[last].text += string(r)
			letters[last].width += columns
			continue
		}
		letters = append(letters, cluster{string(r), columns})
	}
	return letters, wide
}

// columnsOf is a guess, as every font differs. It is rather too much than too little.
func columnsOf(r rune) int {
	switch {
	case unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf):
		return 0
	case r == '\ufdfd':
		// A whole sentence in one letter.
		return 14
	case r == '\u2e3b' || (r >= 0xfdf0 && r <= 0xfdff):
		return 4
	case unicode.In(r, unicode.Cuneiform, unicode.Egyptian_Hieroglyphs):
		return 6
	case r >= 0x1f000:
		return 2
	}
	if kind := width.LookupRune(r).Kind(); kind == width.EastAsianWide || kind == width.EastAsianFullwidth || kind == width.EastAsianAmbiguous && r > 0x2e00 {
		return 2
	}
	return 1
}
