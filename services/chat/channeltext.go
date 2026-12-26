package chat

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
	"mvdan.cc/xurls/v2"

	"github.com/Anthonysu798/djl-stream/services/chat/events"
	"github.com/Anthonysu798/djl-stream/services/chat/wordfilter"
)

const (
	zeroWidthSpace     = '\u200b'
	zeroWidthNonJoiner = '\u200c'
	zeroWidthJoiner    = '\u200d'
	softHyphen         = '\u00ad'
	byteOrderMark      = '\ufeff'
	blackFlag          = '\U0001f3f4'
)

var (
	// The scripts that never join letters with something nobody can see.
	unjoined = []*unicode.RangeTable{
		unicode.Latin, unicode.Greek, unicode.Cyrillic, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul,
	}
	// Thai and its neighbours, where a break between words may be written.
	unspaced = []*unicode.RangeTable{unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar}

	// blank has what is empty on screen but in no category that says so.
	blank = &unicode.RangeTable{
		R16: []unicode.Range16{
			{Lo: 0x034f, Hi: 0x034f, Stride: 1},
			{Lo: 0x115f, Hi: 0x1160, Stride: 1},
			{Lo: 0x17b4, Hi: 0x17b5, Stride: 1},
			{Lo: 0x180b, Hi: 0x180f, Stride: 1},
			{Lo: 0x2800, Hi: 0x2800, Stride: 1},
			{Lo: 0x3164, Hi: 0x3164, Stride: 1},
			{Lo: 0xfe00, Hi: 0xfe0f, Stride: 1},
			{Lo: 0xffa0, Hi: 0xffa0, Stride: 1},
		},
		R32: []unicode.Range32{{Lo: 0xe0000, Hi: 0xe0fff, Stride: 1}},
	}

	// signs has the signs before a number in Arabic and other scripts. They are
	// format characters that can be seen.
	signs = &unicode.RangeTable{
		R16: []unicode.Range16{
			{Lo: 0x0600, Hi: 0x0605, Stride: 1},
			{Lo: 0x06dd, Hi: 0x06dd, Stride: 1},
			{Lo: 0x070f, Hi: 0x070f, Stride: 1},
			{Lo: 0x0890, Hi: 0x0891, Stride: 1},
			{Lo: 0x08e2, Hi: 0x08e2, Stride: 1},
		},
		R32: []unicode.Range32{{Lo: 0x110bd, Hi: 0x110cd, Stride: 0x10}},
	}

	// accents has the marks that can be stacked on any letter.
	accents = &unicode.RangeTable{
		R16: []unicode.Range16{
			{Lo: 0x0300, Hi: 0x036f, Stride: 1},
			{Lo: 0x1ab0, Hi: 0x1aff, Stride: 1},
			{Lo: 0x1dc0, Hi: 0x1dff, Stride: 1},
			{Lo: 0x20d0, Hi: 0x20ff, Stride: 1},
			{Lo: 0xfe20, Hi: 0xfe2f, Stride: 1},
		},
	}

	pictures = &unicode.RangeTable{
		R16: []unicode.Range16{
			{Lo: 0x2300, Hi: 0x23ff, Stride: 1},
			{Lo: 0x2600, Hi: 0x27bf, Stride: 1},
			{Lo: 0x2b00, Hi: 0x2bff, Stride: 1},
		},
		R32: []unicode.Range32{{Lo: 0x1f000, Hi: 0x1faff, Stride: 1}},
	}
)

func isPicture(r rune) bool  { return unicode.Is(pictures, r) }
func isSkinTone(r rune) bool { return r >= 0x1f3fb && r <= 0x1f3ff }
func isFlagHalf(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }
func isFlagTag(r rune) bool  { return r >= 0xe0020 && r <= 0xe007f }

// isVariation is for the characters that choose between two ways to draw the one
// before them, such as an emoji in color.
func isVariation(r rune) bool {
	return (r >= 0xfe00 && r <= 0xfe0f) || (r >= 0xe0100 && r <= 0xe01ef)
}

// isDirection is for the marks that people who mix scripts type. The ones that
// turn around whole sentences are not among them.
func isDirection(r rune) bool { return r == 0x200e || r == 0x200f || r == 0x061c }

// isUnseen reports whether a character takes no place on screen, or an empty one.
func isUnseen(r rune) bool {
	return unicode.IsControl(r) || unicode.Is(blank, r) || (unicode.Is(unicode.Cf, r) && !unicode.Is(signs, r))
}

// belongs reports whether an unseen character does something for the one before
// it, as in emoji, flags, Persian and Hindi.
func belongs(r, before rune) bool {
	joins := unicode.In(before, unicode.L, unicode.M) && !unicode.In(before, unjoined...)
	switch {
	case r == zeroWidthNonJoiner:
		return joins
	case r == zeroWidthJoiner:
		return joins || isPicture(before) || isVariation(before)
	case isDirection(r):
		return !isDirection(before)
	case isVariation(r):
		return before > ' ' && !isVariation(before) &&
			(!unicode.IsLetter(before) || before == 'ℹ' || unicode.Is(unicode.Han, before))
	case isFlagTag(r):
		return before == blackFlag || isFlagTag(before)
	}
	return unicode.Is(unicode.Mongolian, before) && unicode.Is(unicode.Mongolian, r)
}

// cleanText puts what somebody wrote on one line, without the characters that
// nobody can see. hidden is how many of those there were, not counting what
// comes along when text is copied from a page.
func cleanText(raw string) (text string, hidden int) {
	var clean strings.Builder
	var before rune
	for _, r := range raw {
		switch {
		case unicode.IsSpace(r):
			r = ' '
		case isUnseen(r) && !belongs(r, before):
			copied := r == softHyphen || r == byteOrderMark || isVariation(r) ||
				(r == zeroWidthSpace && unicode.In(before, unspaced...))
			if !copied {
				hidden++
			}
			continue
		}
		clean.WriteRune(r)
		before = r
	}
	return strings.Join(strings.Fields(clean.String()), " "), hidden
}

// hasUnseen reports whether something that cleanText takes out is in a text.
func hasUnseen(text string) bool {
	var before rune
	for _, r := range text {
		if !unicode.IsSpace(r) && isUnseen(r) && !belongs(r, before) {
			return true
		}
		before = r
	}
	return false
}

// hasStackedAccents recognizes text that grows out of its line. No language puts
// three accents on a letter that has none in Unicode, or seven marks in a row.
func hasStackedAccents(text string) bool {
	marks, stacked := 0, 0
	for _, r := range norm.NFC.String(text) {
		if !unicode.In(r, unicode.Mn, unicode.Me) {
			marks, stacked = 0, 0
			continue
		}
		marks++
		if unicode.Is(accents, r) {
			stacked++
		}
		if stacked >= 3 || marks >= 7 {
			return true
		}
	}
	return false
}

// shape is what a text looks like from a distance.
type shape struct {
	// letters are those that have capitals, and capitals how many of them are.
	// Stretched letters count once, and mentions of people not at all.
	letters, capitals int
	// visible is everything but spaces.
	visible, symbols, emoji int
	// row is the most of one character in a row.
	row int
}

func shapeOf(text string) shape {
	var result shape
	var before rune
	row, flagHalves, mention := 0, 0, false
	for _, r := range text {
		switch {
		case r == ' ':
			mention = false
		case isVariation(r), isSkinTone(r), isFlagTag(r), r == zeroWidthJoiner:
			// Part of the emoji before it.
		case isFlagHalf(r):
			flagHalves++
			result.visible++
		default:
			if row++; r != before {
				row = 1
			}
			result.row = max(result.row, row)
			mention = mention || (r == '@' && (before == ' ' || before == 0))
			result.count(r, before, mention)
		}
		before = r
	}
	result.emoji += (flagHalves + 1) / 2
	return result
}

func (s *shape) count(r, before rune, mention bool) {
	s.visible++
	switch {
	case isPicture(r):
		// A family is one emoji that others are joined to.
		if before != zeroWidthJoiner {
			s.emoji++
		}
	case !unicode.In(r, unicode.L, unicode.M, unicode.N):
		s.symbols++
	case mention || r == before:
	case unicode.IsUpper(r):
		s.letters++
		s.capitals++
	case unicode.IsLower(r):
		s.letters++
	}
}

var (
	// writtenDot is how people get an address past a filter: "example (dot) com".
	writtenDot = regexp.MustCompile(`\s*[(\[{]\s*(?:dot|\.)\s*[)\]}]\s*`)
	// Browsers take this for a dot. Between other letters it ends a sentence.
	wideDot = regexp.MustCompile(`([a-z0-9])。([a-z0-9])`)
)

// hasLink reports whether a message has an address, also one without "https://".
// rendered is the message as it is shown, and text what people read in it.
func hasLink(rendered, text string) bool {
	if strings.Contains(rendered, "<a ") {
		return true
	}
	text = writtenDot.ReplaceAllString(wordfilter.Fold(text), ".")
	text = wideDot.ReplaceAllString(text, "$1.$2")
	return slices.ContainsFunc(xurls.Relaxed().FindAllString(text, -1), func(address string) bool {
		// The others are things like "std::move", which could be IPv6.
		return strings.Contains(address, "://") || strings.Contains(address, ".")
	})
}

// likeness is what is compared to find out whether two messages say the same.
func likeness(text string) string {
	gist := wordfilter.Gist(text)
	if utf8.RuneCountInString(gist) >= 4 {
		return gist
	}

	// In "10", "B2" and emoji the rest is what matters.
	result := []rune(gist)
	for _, r := range wordfilter.Fold(text) {
		isRest := !unicode.In(r, unicode.L, unicode.M, unicode.P, unicode.Z)
		if isRest && (unicode.IsNumber(r) || len(result) == 0 || result[len(result)-1] != r) {
			result = append(result, r)
		}
	}
	if len(result) == 0 {
		return text
	}
	return string(result)
}

const (
	// alike is how much of two messages has to be the same.
	alike = 0.9
	// worthComparing is how long messages have to be for a small difference not to
	// matter. "yes" and "yep" are two answers.
	worthComparing = 10
)

// areAlike compares two results of likeness by their pairs of letters, so that
// it doesn't matter where something was added.
func areAlike(a, b string) bool {
	if a == b {
		return true
	}
	first, second := []rune(a), []rune(b)
	shorter, longer := min(len(first), len(second)), max(len(first), len(second))
	if shorter < worthComparing || float64(shorter) < alike*alike*float64(longer) {
		return false
	}

	pairs := make(map[[2]rune]int, len(first))
	for i := range len(first) - 1 {
		pairs[[2]rune(first[i:i+2])]++
	}
	shared := 0
	for i := range len(second) - 1 {
		if pair := [2]rune(second[i : i+2]); pairs[pair] > 0 {
			pairs[pair]--
			shared++
		}
	}
	return float64(2*shared) >= alike*float64(len(first)+len(second)-2)
}

// lineBreaks are the tags that start a new line. There are no others in a
// message that was sanitized.
var lineBreaks = strings.NewReplacer("<br>", " ", "<br/>", " ", "<p>", " ", "</p>", " ", "<pre>", " ", "</pre>", " ")

// renderChannelMessage returns a message as it is shown, on one line whatever
// tags somebody wrote. It is empty when there is nothing to see.
func renderChannelMessage(text string) (rendered, readable, addresses string) {
	rendered = strings.Join(strings.Fields(lineBreaks.Replace(events.RenderAndSanitize(text))), " ")
	readable, addresses = readableText(rendered)
	readable = strings.TrimSpace(readable)
	if readable == "" && !strings.Contains(rendered, "<img ") {
		return "", "", ""
	}
	return "<p>" + rendered + "</p>", readable, addresses
}
