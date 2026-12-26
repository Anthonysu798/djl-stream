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

// The mark that lengthens a vowel in Japanese belongs to no script.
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

// Fold brings text into the form in which words are compared: without case,
// styled letters and characters that nobody can see.
func Fold(text string) string { return fold(text) }

// NameKey is the same for names that look alike: without case, accents, styled
// letters and characters that nobody can see, with letters of other alphabets as
// the Latin ones they look like, and with one sign for all that separates words.
// Usernames in lower case are their own key.
func NameKey(name string) string {
	var key strings.Builder
	separates := false
	for _, r := range norm.NFD.String(fold(name)) {
		switch {
		case unicode.Is(unicode.M, r):
			continue
		case r == '_' || r == '-' || r == '.' || unicode.IsSpace(r):
			separates = true
			continue
		case unicode.IsLetter(r) && r > unicode.MaxASCII && lookalikes[r] != "":
			r = rune(lookalikes[r][0])
		}
		if separates && key.Len() > 0 {
			key.WriteByte('_')
		}
		separates = false
		key.WriteRune(r)
	}
	return key.String()
}

// Gist is what is left of a text without case, disguises, numbers, signs and
// stretched letters. Two texts with the same one say the same thing. It is
// empty for a text without letters.
func Gist(text string) string {
	var letters []rune
	for _, word := range strings.Fields(fold(text)) {
		// A digit inside a word stands for a letter.
		word = strings.TrimFunc(word, func(r rune) bool { return !unicode.In(r, unicode.L, unicode.M) })
		for _, r := range word {
			if isWordRune(r) {
				letters = append(letters, r)
			}
		}
	}
	return skeleton(letters)
}

// span is where a word starts and ends in a text.
type span struct{ start, end int }

// token is a word of a message, in each way it can be read.
type token []*form

// tokenize finds the words of scripts that put something between them. With
// symbols, "$" and the like are letters too.
func tokenize(text []rune, symbols bool) []span {
	inWord := func(i int) bool {
		r := text[i]
		if r == apostrophe {
			return i > 0 && i+1 < len(text) && isSpacedRune(text[i-1]) && isSpacedRune(text[i+1])
		}
		return isSpacedRune(r) || (symbols && isSymbol(r))
	}

	var words []span
	for i := 0; i < len(text); i++ {
		if !inWord(i) {
			continue
		}
		word := span{start: i}
		for i < len(text) && inWord(i) {
			i++
		}
		word.end = i
		if symbols {
			word = trimSymbols(text, word)
		}
		if word.start < word.end {
			words = append(words, word)
		}
	}
	return words
}

// trimSymbols leaves out the ones that end a sentence or surround a word.
func trimSymbols(text []rune, word span) span {
	if word.end-word.start == 1 {
		return word
	}
	for word.start < word.end && text[word.start] == '|' {
		word.start++
	}
	for word.end > word.start && (text[word.end-1] == '!' || text[word.end-1] == '|') {
		word.end--
	}
	return word
}

// readings also has a word without what an apostrophe adds to it: "name's" and
// "l'homme", but not "can't".
func readings(word []rune) [][]rune {
	i := slices.Index(word, apostrophe)
	if i < 0 {
		return [][]rune{word}
	}
	before, after := word[:i], word[i+1:]
	switch {
	case string(after) == "s":
		return [][]rune{word, before}
	case len(after) >= 3:
		return [][]rune{word, after}
	}
	return [][]rune{word}
}

// maxSeparator is how many characters can be between spelled out letters.
const maxSeparator = 3

// spelledOut joins single letters: "w.o.r.d" and "w - o - r - d".
func spelledOut(text []rune, words []span) [][]rune {
	var joined [][]rune
	for i := 0; i < len(words); i++ {
		if words[i].end-words[i].start != 1 {
			continue
		}
		letters := []rune{text[words[i].start]}
		listed := false
		for i+1 < len(words) && words[i+1].end-words[i+1].start == 1 {
			separator := text[words[i].end:words[i+1].start]
			if len(separator) > maxSeparator || slices.ContainsFunc(separator, isWordRune) {
				break
			}
			listed = listed || isListSeparator(separator)
			i++
			letters = append(letters, text[words[i].start])
		}
		// Three initials or items of a list can be any word by chance.
		if len(letters) >= longWord || (len(letters) == longWord-1 && !listed) {
			joined = append(joined, letters)
		}
		// The "a" of "a w o r d" can be a word of its own. The last one is not left
		// out, or "h e l l o" would be a bad word.
		if len(letters) > longWord && isWordAlone(letters[0]) {
			joined = append(joined, letters[1:])
		}
	}
	return joined
}

// isWordAlone reports whether a letter is a word in a language that is widely
// spoken, such as "a", "I", "y" or "o".
func isWordAlone(letter rune) bool { return strings.ContainsRune("aeiouy", letter) }

// isListSeparator tells what is between initials, "A. B.", or the items of a
// list, "a, b", from one character that is repeated or has a space around it.
func isListSeparator(separator []rune) bool {
	same := func(a, b rune) bool { return a == b || (unicode.IsSpace(a) && unicode.IsSpace(b)) }
	first, last := separator[0], separator[len(separator)-1]
	if len(separator) == maxSeparator && unicode.IsSpace(first) && unicode.IsSpace(last) {
		return false
	}
	return slices.ContainsFunc(separator, func(r rune) bool { return !same(r, first) })
}
