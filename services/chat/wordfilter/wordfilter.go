// Package wordfilter finds the words a streamer does not want in chat.
//
// It compares whole words, so that "class" is fine when "ass" is not, and
// recognizes the usual ways to disguise a word. Where both can't be had it lets
// a disguise through rather than refuse an innocent word.
package wordfilter

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxWords is how many entries a list can have.
	MaxWords = 500
	// MaxWordLength is how many characters an entry can have.
	MaxWordLength = 50

	// wildcard stands for any letters within a word, or none.
	wildcard = '*'
	// minWildcardLetters keeps an entry like "a*" from blocking everything.
	minWildcardLetters = 2
)

// Filter holds a list of words prepared for matching. It is safe for
// concurrent use, and a nil Filter blocks nothing.
type Filter struct {
	// Entries that are one word, by their skeleton. This is what most lists
	// consist of, and looking them up takes the same time for any length.
	words map[string][][]rune
	// Entries of several words or with a wildcard.
	phrases []phrase
	// Entries that are looked for anywhere in the text.
	parts []part
}

// phrase is a list of words that follow each other.
type phrase []pattern

// pattern is one word of a phrase.
type pattern struct {
	runes []rune
	// letters is the word without its wildcards.
	letters  []rune
	skeleton string
}

func newPattern(word []rune) pattern {
	letters := slices.DeleteFunc(slices.Clone(word), func(r rune) bool { return r == wildcard })
	return pattern{runes: word, letters: letters, skeleton: skeleton(letters)}
}

func (p pattern) hasWildcard() bool { return len(p.letters) < len(p.runes) }

// part is an entry in a script without spaces, or one with an emoji or sign.
type part struct {
	// literal has to be in the text, which is quick to find out. It is all
	// there is to check when expression is nil.
	literal    string
	expression *regexp.Regexp
}

// Clean checks a list as someone typed it, and returns it without empty and
// repeated entries.
func Clean(words []string) ([]string, error) {
	cleaned := make([]string, 0, len(words))
	seen := map[string]bool{}
	for _, word := range words {
		word = strings.Join(strings.Fields(word), " ")
		folded := fold(word)
		if word == "" || seen[folded] {
			continue
		}
		if utf8.RuneCountInString(word) > MaxWordLength || utf8.RuneCountInString(folded) > MaxWordLength {
			return nil, fmt.Errorf("a blocked word can have at most %d characters", MaxWordLength)
		}
		if err := checkLetters(folded); err != nil {
			return nil, err
		}
		seen[folded] = true
		cleaned = append(cleaned, word)
	}
	if len(cleaned) > MaxWords {
		return nil, fmt.Errorf("the list can have at most %d blocked words", MaxWords)
	}
	return cleaned, nil
}

func checkLetters(folded string) error {
	letters := 0
	for _, r := range folded {
		switch {
		case isUnspaced(r):
			letters += minWildcardLetters
		case r != wildcard && !unicode.IsSpace(r):
			letters++
		}
	}
	if letters == 0 {
		return errors.New("a blocked word needs at least one letter")
	}
	if letters < minWildcardLetters && strings.ContainsRune(folded, wildcard) {
		return fmt.Errorf("a blocked word with * needs at least %d letters", minWildcardLetters)
	}
	return nil
}

// New prepares a list of words. Entries that Clean would refuse are left out.
func New(words []string) *Filter {
	filter := &Filter{words: map[string][][]rune{}}
	for _, word := range words {
		if cleaned, err := Clean([]string{word}); err == nil && len(cleaned) == 1 {
			filter.add([]rune(fold(cleaned[0])))
		}
	}
	return filter
}

func (f *Filter) add(entry []rune) {
	words := splitWords(entry)
	switch {
	case words == nil:
		f.parts = append(f.parts, newPart(entry))
	case len(words) == 1 && !words[0].hasWildcard():
		key := skeleton(words[0].runes)
		f.words[key] = append(f.words[key], words[0].runes)
	default:
		f.phrases = append(f.phrases, words)
	}
}

// splitWords returns the words of an entry, or nil if it has something that is
// not part of a word and means something by itself.
func splitWords(entry []rune) phrase {
	for _, r := range entry {
		if isUnspaced(r) || (unicode.IsSymbol(r) && !isSymbol(r)) {
			return nil
		}
	}

	// A letter in place of the wildcard, so that it becomes part of a word.
	marked := slices.Clone(entry)
	for i, r := range marked {
		if r == wildcard {
			marked[i] = 'x'
		}
	}

	var words phrase
	for _, word := range tokenize(marked, slices.ContainsFunc(entry, isSymbol)) {
		words = append(words, newPattern(entry[word.start:word.end]))
	}
	return words
}

const wordClass = `\p{L}\p{N}\p{M}`

func newPart(entry []rune) part {
	text := string(entry)
	trimmed := strings.Trim(text, string(wildcard)+" ")
	literals := strings.FieldsFunc(trimmed, func(r rune) bool { return r == wildcard || r == ' ' })
	longest := slices.MaxFunc(literals, func(a, b string) int { return len(a) - len(b) })

	first, _ := utf8.DecodeRuneInString(text)
	last, _ := utf8.DecodeLastRuneInString(text)
	if len(literals) == 1 && !isSpacedRune(first) && !isSpacedRune(last) {
		return part{literal: longest}
	}

	expression := regexp.QuoteMeta(trimmed)
	expression = strings.ReplaceAll(expression, `\*`, `[`+wordClass+`]*`)
	expression = strings.ReplaceAll(expression, " ", `[^`+wordClass+`]+`)
	// Latin letters next to Japanese ones are a word of their own.
	if isSpacedRune(first) {
		expression = `(?:^|[^` + wordClass + `]|[` + unspacedClass + `])` + expression
	}
	if isSpacedRune(last) {
		expression += `(?:$|[^` + wordClass + `]|[` + unspacedClass + `])`
	}
	return part{literal: longest, expression: regexp.MustCompile(expression)}
}

// Empty reports whether there is nothing to look for.
func (f *Filter) Empty() bool {
	return f == nil || (len(f.words) == 0 && len(f.phrases) == 0 && len(f.parts) == 0)
}

// Blocks reports whether text has one of the words.
func (f *Filter) Blocks(text string) bool {
	if f.Empty() {
		return false
	}

	folded := fold(text)
	for _, part := range f.parts {
		if strings.Contains(folded, part.literal) &&
			(part.expression == nil || part.expression.MatchString(folded)) {
			return true
		}
	}
	if len(f.words) == 0 && len(f.phrases) == 0 {
		return false
	}

	runes := []rune(folded)
	for _, symbols := range []bool{false, true} {
		tokens := tokenize(runes, symbols)
		if f.blocksTokens(tokens) || f.blocksTokens(spelledOut(runes, tokens)) {
			return true
		}
	}
	return false
}

func (f *Filter) blocksTokens(tokens []token) bool {
	for _, token := range tokens {
		if slices.ContainsFunc(token.forms, f.blocksWord) {
			return true
		}
	}

	// Repeating a word costs whoever sends it nothing, so check it only once.
	distinct := make([]token, 0, len(tokens))
	seen := map[string]bool{}
	for _, token := range tokens {
		if text := token.forms[0].text; !seen[text] {
			seen[text] = true
			distinct = append(distinct, token)
		}
	}
	for _, phrase := range f.phrases {
		if (len(phrase) == 1 && phrase.isIn(distinct)) || (len(phrase) > 1 && phrase.isIn(tokens)) {
			return true
		}
	}
	return false
}

func (f *Filter) blocksWord(word form) bool {
	for _, blocked := range f.words[word.skeleton] {
		if word.text == string(blocked) || looksLike(word.runes, blocked) {
			return true
		}
	}
	return false
}

func (p phrase) isIn(tokens []token) bool {
	for start := 0; start+len(p) <= len(tokens); start++ {
		matches := true
		for i := 0; matches && i < len(p); i++ {
			matches = slices.ContainsFunc(tokens[start+i].forms, func(word form) bool {
				return p[i].matches(word)
			})
		}
		if matches {
			return true
		}
	}
	return false
}

func (p pattern) matches(word form) bool {
	if !p.hasWildcard() {
		return word.skeleton == p.skeleton &&
			(slices.Equal(word.runes, p.runes) || looksLike(word.runes, p.runes))
	}
	if len(word.runes) < len(p.letters) {
		return false
	}

	same := isSame
	if !word.plain && isDisguise(word.runes, p.letters) {
		same = standsFor
	}
	if matchesWildcard(word.runes, p.runes, same) {
		return true
	}
	return word.stretched && len(p.letters) >= longWord &&
		(matchesWildcard(shorten(word.runes, 1), p.runes, same) ||
			matchesWildcard(shorten(word.runes, 2), p.runes, same))
}

func isSame(text, letter rune) bool { return text == letter }

// matchesWildcard compares a word with a pattern. It never goes back further
// than to the last wildcard, so the time it takes is bounded by the product of
// both lengths.
func matchesWildcard(text, pattern []rune, same func(text, letter rune) bool) bool {
	t, p := 0, 0
	lastWildcard, resume := -1, 0
	for t < len(text) {
		switch {
		case p < len(pattern) && pattern[p] == wildcard:
			lastWildcard, resume = p, t
			p++
		case p < len(pattern) && same(text[t], pattern[p]):
			t++
			p++
		case lastWildcard >= 0:
			resume++
			t, p = resume, lastWildcard+1
		default:
			return false
		}
	}
	for p < len(pattern) && pattern[p] == wildcard {
		p++
	}
	return p == len(pattern)
}
