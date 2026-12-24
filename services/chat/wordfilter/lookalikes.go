package wordfilter

import (
	"slices"
	"strings"
	"unicode"
)

// stroke is what one vertical line can stand for, in any alphabet.
const stroke = "ilіι"

// lookalikes maps what people write in place of a letter to the letters it can
// stand for. The first one is the Latin letter that skeleton uses. Accented
// letters and "l" for "i" are missing on purpose: those make other words.
var lookalikes = map[rune]string{
	'0': "oоο", '1': stroke, '3': "eеε", '4': "aаα", '5': "sѕ", '7': "tтτ",
	'@': "aаα", '$': "sѕ", '!': stroke, '|': stroke, '€': "eеε",
	// Cyrillic
	'а': "a", 'в': "b", 'е': "e", 'ё': "e", 'і': "i", 'ї': "i", 'ј': "j", 'к': "k", 'м': "m",
	'н': "h", 'о': "o", 'р': "p", 'с': "c", 'т': "t", 'у': "y", 'х': "x", 'ѕ': "s", 'ԁ': "d",
	// Greek
	'α': "a", 'β': "b", 'ε': "e", 'η': "n", 'ι': "i", 'κ': "k", 'ν': "v", 'ο': "o",
	'ρ': "p", 'τ': "t", 'υ': "u", 'χ': "x",
}

const (
	// Stretched letters count from this many on. No language needs them.
	stretched = 3
	// A word can be stretched, or start or end with a digit, from this length
	// on. "A55" is a road and "goood" is not "god".
	longWord = 4
	// Longer than any word on the list, even with stretched letters.
	maxLookalikeLength = MaxWordLength * stretched
)

func isSymbol(r rune) bool { return !isWordRune(r) && lookalikes[r] != "" }

// standsFor reports whether text can be written for the letter.
func standsFor(text, letter rune) bool {
	return text == letter || strings.ContainsRune(lookalikes[text], letter) ||
		(unicode.IsLetter(letter) && strings.ContainsRune(lookalikes[letter], text))
}

// skeleton is the same for every spelling of a word that looksLike accepts.
func skeleton(word []rune) string {
	var result strings.Builder
	var last rune
	for _, r := range word {
		if letters := lookalikes[r]; letters != "" {
			r = rune(letters[0])
		}
		if r == 'l' {
			r = 'i'
		}
		if r != last {
			result.WriteRune(r)
		}
		last = r
	}
	return result.String()
}

// squeeze shortens runs of the same letter to at most limit.
func squeeze(word []rune, limit int) []rune {
	result := make([]rune, 0, len(word))
	run := 0
	for i, r := range word {
		if i == 0 || r != word[i-1] {
			run = 0
		}
		run++
		if run <= limit {
			result = append(result, r)
		}
	}
	return result
}

// shorten puts count letters in place of every stretched one.
func shorten(word []rune, count int) []rune {
	result := make([]rune, 0, len(word))
	for i := 0; i < len(word); {
		run := 1
		for i+run < len(word) && word[i+run] == word[i] {
			run++
		}
		length := run
		if run >= stretched {
			length = count
		}
		result = append(result, word[i:i+length]...)
		i += run
	}
	return result
}

// looksLike reports whether text is another spelling of word.
func looksLike(text, word []rune) bool {
	text = squeeze(text, stretched)
	if len(text) > maxLookalikeLength || !isDisguise(text, word) {
		return false
	}

	// The positions in text up to which the letters so far can reach. More
	// than one, since "1" can be the last "i" or the first "l".
	word = squeeze(word, stretched)
	reached := make([]bool, len(text)+1)
	reached[0] = true
	for i := 0; i < len(word); {
		letter, count := word[i], 1
		for i+count < len(word) && word[i+count] == letter {
			count++
		}
		reached = advance(text, reached, letter, count, count > 1 || len(word) >= longWord)
		i += count
	}
	return reached[len(text)]
}

func advance(text []rune, reached []bool, letter rune, count int, stretches bool) []bool {
	next := make([]bool, len(reached))
	for start, ok := range reached {
		if !ok {
			continue
		}
		for end := start; end < len(text) && standsFor(text[end], letter); end++ {
			length := end - start + 1
			if length == count || (stretches && length >= stretched) {
				next[end+1] = true
			}
		}
	}
	return next
}

// alphabet tells apart the ones whose letters look the same.
func alphabet(r rune) *unicode.RangeTable {
	for _, table := range []*unicode.RangeTable{unicode.Latin, unicode.Cyrillic, unicode.Greek} {
		if unicode.Is(table, r) {
			return table
		}
	}
	return nil
}

// isDisguise reports whether what replaces letters in text was put there to
// hide a word, going by how much of it is still written normally. "1080p" and
// words of another alphabet are not disguises.
func isDisguise(text, word []rune) bool {
	normal, others, symbols := 0, 0, 0
	digitAtEdge := false
	for i, r := range text {
		switch {
		case isSymbol(r):
			symbols++
		case unicode.IsDigit(r):
			others++
			digitAtEdge = digitAtEdge || i == 0 || i == len(text)-1
		case alphabet(r) != alphabet(word[0]):
			others++
		default:
			normal++
		}
	}

	switch {
	case symbols+others == 0:
		return true
	case len(word) < 3, digitAtEdge && len(word) < longWord:
		return false
	case slices.ContainsFunc(word, func(r rune) bool { return !unicode.IsLetter(r) }):
		// The word has digits or symbols of its own.
		return false
	case others == 0:
		return normal >= 1
	default:
		return normal >= 2
	}
}
