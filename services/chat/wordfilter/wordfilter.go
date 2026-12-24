// Package wordfilter finds the words a streamer does not want in chat.
//
// It compares whole words, so that "class" is fine when "ass" is not, and
// recognizes the usual ways to disguise a word. Where both can't be had it lets
// a disguise through rather than refuse an innocent word.
package wordfilter

import (
	"errors"
	"fmt"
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
	words map[string][]*pattern
	// Entries that are one word with a wildcard.
	wildcards []*pattern
	// Entries of several words that follow each other.
	phrases [][]*pattern
	// Entries that are looked for anywhere in the text.
	parts []part
}

// pattern is one word of an entry.
type pattern struct {
	text string
	// letters is the word without its wildcards.
	letters  []rune
	skeleton string
	runs     []letterRun
	// size is the length with every stretched letter at its shortest.
	size int
	// machine compares words with a pattern that has a wildcard, or is nil.
	machine *machine
}

func newPattern(word []rune) *pattern {
	letters := slices.DeleteFunc(slices.Clone(word), func(r rune) bool { return r == wildcard })
	p := &pattern{text: string(word), letters: letters, skeleton: skeleton(letters), runs: letterRuns(letters)}
	for _, run := range p.runs {
		p.size += run.count
	}
	if len(letters) < len(word) {
		p.machine = newMachine(word)
	}
	return p
}

// part is an entry in a script without spaces, or one with an emoji or sign.
type part struct {
	// literal has to be in the text, which is quick to find out. It is all
	// there is to check when machine is nil.
	literal string
	machine *machine
	// Latin letters at either end have to be the start or end of a word.
	startsWord, endsWord bool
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
	filter := &Filter{words: map[string][]*pattern{}}
	patterns := map[string]*pattern{}
	for _, word := range words {
		if cleaned, err := Clean([]string{word}); err == nil && len(cleaned) == 1 {
			filter.add([]rune(fold(cleaned[0])), patterns)
		}
	}
	return filter
}

// add uses each different word only once, so that it is also compared once.
func (f *Filter) add(entry []rune, patterns map[string]*pattern) {
	words := splitWords(entry)
	if words == nil {
		f.parts = append(f.parts, newPart(entry))
		return
	}

	phrase := make([]*pattern, len(words))
	for i, word := range words {
		if patterns[string(word)] == nil {
			patterns[string(word)] = newPattern(word)
		}
		phrase[i] = patterns[string(word)]
	}
	switch first := phrase[0]; {
	case len(phrase) > 1:
		f.phrases = append(f.phrases, phrase)
	case first.machine != nil:
		f.wildcards = append(f.wildcards, first)
	default:
		f.words[first.skeleton] = append(f.words[first.skeleton], first)
	}
}

// splitWords returns the words of an entry, or nil if it has something that is
// not part of a word and means something by itself.
func splitWords(entry []rune) [][]rune {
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

	var words [][]rune
	for _, word := range tokenize(marked, slices.ContainsFunc(entry, isSymbol)) {
		words = append(words, entry[word.start:word.end])
	}
	return words
}

func newPart(entry []rune) part {
	text := string(entry)
	trimmed := strings.Trim(text, string(wildcard)+" ")
	literals := strings.FieldsFunc(trimmed, func(r rune) bool { return r == wildcard || r == ' ' })

	result := part{
		literal:    slices.MaxFunc(literals, func(a, b string) int { return len(a) - len(b) }),
		startsWord: isSpacedRune(entry[0]),
		endsWord:   isSpacedRune(entry[len(entry)-1]),
	}
	if len(literals) > 1 || result.startsWord || result.endsWord {
		result.machine = newMachine([]rune(trimmed))
	}
	return result
}

// Empty reports whether there is nothing to look for.
func (f *Filter) Empty() bool {
	return f == nil || len(f.words)+len(f.wildcards)+len(f.phrases)+len(f.parts) == 0
}
