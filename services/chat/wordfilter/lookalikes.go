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
)

// standIns has the letters that something can be written for, and those of
// another alphabet that look like it.
var standIns = func() map[rune][]rune {
	result := map[rune][]rune{}
	for written, letters := range lookalikes {
		for _, letter := range letters {
			result[written] = append(result[written], letter)
			if unicode.IsLetter(written) {
				result[letter] = append(result[letter], written)
			}
		}
	}
	return result
}()

func isSymbol(r rune) bool { return !isWordRune(r) && lookalikes[r] != "" }

// standsFor reports whether text can be written for the letter.
func standsFor(text, letter rune) bool {
	return text == letter || slices.Contains(standIns[text], letter)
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

// letterRun is a letter and how often it is repeated.
type letterRun struct {
	letter rune
	count  int
	// stretches allows any higher number from stretched on.
	stretches bool
}

func letterRuns(word []rune) []letterRun {
	word = squeeze(word, stretched)
	var runs []letterRun
	for i, r := range word {
		if i > 0 && r == word[i-1] {
			runs[len(runs)-1].count++
			runs[len(runs)-1].stretches = true
			continue
		}
		runs = append(runs, letterRun{letter: r, count: 1, stretches: len(word) >= longWord})
	}
	return runs
}

// looksLike reports whether text is another spelling of a word.
func looksLike(text []rune, word []letterRun) bool {
	// The positions in text up to which the letters so far can reach. More
	// than one, since "1" can be the last "i" or the first "l".
	reached := make([]bool, len(text)+1)
	reached[0] = true
	for _, run := range word {
		next := make([]bool, len(reached))
		if !run.advance(text, reached, next) {
			return false
		}
		reached = next
	}
	return reached[len(text)]
}

func (run letterRun) advance(text []rune, reached, next []bool) bool {
	moved := false
	// Since start, every character can stand for the letter.
	start, isLong := 0, false
	for end := 1; end <= len(text); end++ {
		if !standsFor(text[end-1], run.letter) {
			start, isLong = end, false
			continue
		}
		isLong = isLong || (end-stretched >= start && reached[end-stretched])
		next[end] = (end-run.count >= start && reached[end-run.count]) || (isLong && run.stretches)
		moved = moved || next[end]
	}
	return moved
}

// alphabets are the ones whose letters look the same.
var alphabets = []*unicode.RangeTable{unicode.Latin, unicode.Cyrillic, unicode.Greek}

// alphabet returns an index of alphabets, or one more for all others.
func alphabet(r rune) int {
	for i, table := range alphabets {
		if unicode.Is(table, r) {
			return i
		}
	}
	return len(alphabets)
}

// form is a word of a message and what is needed to compare it.
type form struct {
	text     string
	runes    []rune
	squeezed []rune
	skeleton string
	// How many of the letters are of each alphabet, how many digits there are,
	// and how many symbols that stand for a letter.
	letters         [4]int
	digits, symbols int
	digitAtEdge     bool
}

func newForm(text string, runes []rune) *form {
	word := &form{text: text, runes: runes, squeezed: squeeze(runes, stretched), skeleton: skeleton(runes)}
	for i, r := range runes {
		switch {
		case r == apostrophe:
		case isSymbol(r):
			word.symbols++
		case unicode.IsDigit(r):
			word.digits++
			word.digitAtEdge = word.digitAtEdge || i == 0 || i == len(runes)-1
		default:
			word.letters[alphabet(r)]++
		}
	}
	return word
}

func (f *form) isStretched() bool {
	return len(squeeze(f.squeezed, stretched-1)) < len(f.squeezed)
}

// canLookLike rules out what a glance at the length and the letters can.
func (f *form) canLookLike(p *pattern) bool {
	if len(f.squeezed) < p.size || len(f.squeezed) > p.size*stretched {
		return false
	}
	isPlain := f.symbols+f.digits+f.foreign(p.letters) == 0
	return (isPlain && f.isStretched()) || f.isDisguise(p.letters)
}

// foreign counts the letters of another alphabet than the word's.
func (f *form) foreign(word []rune) int {
	total := 0
	for _, count := range f.letters {
		total += count
	}
	return total - f.letters[alphabet(word[0])]
}

// isDisguise reports whether what replaces letters was put there to hide a
// word, going by how much of it is still written normally. "1080p" and words of
// another alphabet are not disguises.
func (f *form) isDisguise(word []rune) bool {
	normal, others := f.letters[alphabet(word[0])], f.digits+f.foreign(word)
	switch {
	case f.symbols+others == 0:
		return false
	case len(word) < longWord-1, f.digitAtEdge && len(word) < longWord:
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
