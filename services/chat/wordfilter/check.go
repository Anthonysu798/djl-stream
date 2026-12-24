package wordfilter

import (
	"slices"
	"strings"
)

// maxWork is how many steps a message can take. The longest ordinary message
// needs less than a tenth of it with a full list. A message that needs more was
// made to, and is refused: it could hide a word behind the rest.
const maxWork = 10_000_000

// check is the comparison of one message with the list.
type check struct {
	*Filter
	work int
	// words has every different word of the message once.
	words map[string]*form
	order []*form
	// matches remembers what a word of a phrase was compared with.
	matches map[*pattern]map[*form]bool
}

// Blocks reports whether text has one of the words.
func (f *Filter) Blocks(text string) bool {
	if f.Empty() {
		return false
	}
	return f.newCheck().blocks(text)
}

func (f *Filter) newCheck() *check {
	return &check{Filter: f, words: map[string]*form{}, matches: map[*pattern]map[*form]bool{}}
}

func (c *check) blocks(text string) bool {
	folded := fold(text)
	runes := []rune(folded)

	if c.hasPart(folded, runes) {
		return true
	}

	var sentences [][]token
	if len(c.Filter.words)+len(c.wildcards)+len(c.phrases) > 0 {
		for _, symbols := range []bool{false, true} {
			tokens := tokenize(runes, symbols)
			sentences = append(sentences, c.read(runes, tokens))
			for _, word := range spelledOut(runes, tokens) {
				c.form(word)
			}
		}
	}
	return c.hasWord() || c.hasPhrase(sentences) || c.tooMuchWork()
}

func (c *check) tooMuchWork() bool { return c.work > maxWork }

func (c *check) hasPart(folded string, runes []rune) bool {
	for _, part := range c.parts {
		// Looking for a literal is many times faster than running a machine.
		c.work += 1 + len(folded)/16
		if !strings.Contains(folded, part.literal) {
			continue
		}
		if part.machine == nil {
			return true
		}
		c.work += len(runes)
		if part.machine.isIn(runes, part.startsWord, part.endsWord) || c.tooMuchWork() {
			return true
		}
	}
	return false
}

// form returns what there is to know about a word, which is found out once.
func (c *check) form(word []rune) *form {
	text := string(word)
	if known := c.words[text]; known != nil {
		return known
	}
	result := newForm(text, word)
	c.words[text] = result
	c.order = append(c.order, result)
	return result
}

func (c *check) read(text []rune, tokens []span) []token {
	sentence := make([]token, len(tokens))
	for i, word := range tokens {
		for _, reading := range readings(text[word.start:word.end]) {
			sentence[i] = append(sentence[i], c.form(reading))
		}
	}
	return sentence
}

func (c *check) hasWord() bool {
	for _, word := range c.order {
		for _, blocked := range c.Filter.words[word.skeleton] {
			if c.compare(blocked, word) || c.tooMuchWork() {
				return true
			}
		}
		for _, blocked := range c.wildcards {
			if c.compare(blocked, word) || c.tooMuchWork() {
				return true
			}
		}
	}
	return false
}

func (c *check) hasPhrase(sentences [][]token) bool {
	for _, phrase := range c.phrases {
		for _, sentence := range sentences {
			for start := 0; start+len(phrase) <= len(sentence); start++ {
				if c.startsWith(sentence[start:], phrase) || c.tooMuchWork() {
					return true
				}
			}
		}
	}
	return false
}

func (c *check) startsWith(sentence []token, phrase []*pattern) bool {
	for i, word := range phrase {
		if !slices.ContainsFunc(sentence[i], func(reading *form) bool { return c.remember(word, reading) }) {
			return false
		}
	}
	return true
}

func (c *check) remember(p *pattern, word *form) bool {
	c.work++
	if p.machine == nil && p.skeleton != word.skeleton {
		return false
	}
	known := c.matches[p]
	if known == nil {
		known = map[*form]bool{}
		c.matches[p] = known
	}
	result, ok := known[word]
	if !ok {
		result = c.compare(p, word)
		known[word] = result
	}
	return result
}

// compare reports whether a word is another spelling of a pattern with the same
// skeleton, or fits its wildcards.
func (c *check) compare(p *pattern, word *form) bool {
	c.work++
	if p.machine == nil {
		if word.text == p.text {
			return true
		}
		if !word.canLookLike(p) {
			return false
		}
		c.work += len(word.squeezed) * len(p.runs)
		return looksLike(word.squeezed, p.runs)
	}

	if len(word.runes) < len(p.letters) {
		return false
	}
	c.work += len(word.runes)
	disguised := word.isDisguise(p.letters)
	if p.machine.matchesWord(word.runes, disguised) {
		return true
	}
	if !word.isStretched() || len(p.letters) < longWord {
		return false
	}
	c.work += 2 * len(word.squeezed)
	return p.machine.matchesWord(shorten(word.squeezed, 1), disguised) ||
		p.machine.matchesWord(shorten(word.squeezed, 2), disguised)
}
