package wordfilter

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

const apostrophe = '\''

// unspaced lists the scripts that are written without spaces between words.
var unspaced = []*unicode.RangeTable{
	unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Bopomofo,
	unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar,
}

// unspacedClass is unspaced for use inside a regular expression's brackets.
// The mark that lengthens a vowel in Japanese belongs to no script.
const unspacedClass = `\p{Han}\p{Hiragana}\p{Katakana}\p{Bopomofo}\p{Thai}\p{Lao}\p{Khmer}\p{Myanmar}ー`

func isUnspaced(r rune) bool { return r == 'ー' || unicode.In(r, unspaced...) }

func isWordRune(r rune) bool { return unicode.In(r, unicode.L, unicode.N, unicode.M) }

func isSpacedRune(r rune) bool { return isWordRune(r) && !isUnspaced(r) }

// invisible has the characters that take no space on screen but are not in the
// format category: they would split a word without anyone seeing it.
var invisible = []rune{'\u115f', '\u1160', '\u2800'}

func isInvisible(r rune) bool {
	return unicode.Is(unicode.Cf, r) ||
		(r >= 0x300 && r <= 0x36f) || // accents that belong to no letter, stacked on top
		(r >= 0xfe00 && r <= 0xfe0f) || // variation selectors
		slices.Contains(invisible, r)
}

// fold brings text and words into the form in which they are compared: without
// case, styled and full-width letters, and characters that nobody can see. An
// accent that makes a letter another one, as in "año", stays.
func fold(text string) string {
	// A Caser has state, so it can't be shared.
	text = norm.NFKC.String(cases.Fold().String(norm.NFKC.String(text)))
	return strings.Map(func(r rune) rune {
		switch {
		case isInvisible(r):
			return -1
		case r == '’' || r == '‘' || r == 'ʼ' || r == '`':
			return apostrophe
		}
		return r
	}, text)
}

// form is one way to read a word.
type form struct {
	text     string
	runes    []rune
	skeleton string
	// plain has only letters of one alphabet, so nothing stands for another.
	plain bool
	// stretched has a letter that is repeated more often than words do.
	stretched bool
}

func newForm(runes []rune) form {
	return form{
		text:      string(runes),
		runes:     runes,
		skeleton:  skeleton(runes),
		stretched: len(squeeze(runes, stretched-1)) < len(runes),
		plain: !slices.ContainsFunc(runes, func(r rune) bool {
			return r != apostrophe && (!unicode.IsLetter(r) || alphabet(r) != alphabet(runes[0]))
		}),
	}
}

// token is a word of a message, which ends at the given position.
type token struct {
	forms      []form
	start, end int
}

// tokenize finds the words of scripts that put something between them. With
// symbols, "$" and the like are letters too.
func tokenize(text []rune, symbols bool) []token {
	inWord := func(i int) bool {
		r := text[i]
		if r == apostrophe {
			return i > 0 && i+1 < len(text) && isSpacedRune(text[i-1]) && isSpacedRune(text[i+1])
		}
		return isSpacedRune(r) || (symbols && isSymbol(r))
	}

	var tokens []token
	for i := 0; i < len(text); i++ {
		if !inWord(i) {
			continue
		}
		start := i
		for i < len(text) && inWord(i) {
			i++
		}
		first, last := start, i
		if symbols {
			first, last = trimSymbols(text, start, i)
		}
		if first < last {
			tokens = append(tokens, token{start: first, end: last, forms: formsOf(text[first:last])})
		}
	}
	return tokens
}

// trimSymbols leaves out the ones that end a sentence or surround a word.
func trimSymbols(text []rune, start, end int) (int, int) {
	if end-start == 1 {
		return start, end
	}
	for start < end && text[start] == '|' {
		start++
	}
	for end > start && (text[end-1] == '!' || text[end-1] == '|') {
		end--
	}
	return start, end
}

// formsOf also reads a word without what an apostrophe adds to it: "name's"
// and "l'homme", but not "can't".
func formsOf(word []rune) []form {
	forms := []form{newForm(word)}
	i := slices.Index(word, apostrophe)
	if i < 0 {
		return forms
	}
	before, after := word[:i], word[i+1:]
	if string(after) == "s" {
		forms = append(forms, newForm(before))
	} else if len(after) >= 3 {
		forms = append(forms, newForm(after))
	}
	return forms
}

// spelledOut joins single letters with one character between them: "w.o.r.d".
func spelledOut(text []rune, tokens []token) []token {
	var joined []token
	for i := 0; i < len(tokens); i++ {
		first := i
		for i+1 < len(tokens) && isLetterBefore(text, tokens[i], tokens[i+1]) {
			i++
		}
		if i-first < 2 {
			continue
		}
		word := make([]rune, 0, i-first+1)
		for _, letter := range tokens[first : i+1] {
			word = append(word, text[letter.start])
		}
		joined = append(joined, token{start: tokens[first].start, end: tokens[i].end, forms: []form{newForm(word)}})
	}
	return joined
}

func isLetterBefore(text []rune, letter, next token) bool {
	return letter.end-letter.start == 1 && next.end-next.start == 1 &&
		next.start-letter.end == 1 && !isWordRune(text[letter.end])
}
