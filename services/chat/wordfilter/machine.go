package wordfilter

// machine compares text with an entry that has wildcards or spaces. It keeps
// track of every way to match at once, one bit for each letter of the entry, so
// a text takes as many steps as it has letters whatever the entry looks like.
type machine struct {
	// letters has the positions at which a letter leads to the next one.
	letters map[rune]uint64
	// wildcards has the positions that any letter of a word leaves unchanged.
	wildcards uint64
	// gaps has the positions that something between words takes to the next one,
	// where more of it changes nothing.
	gaps uint64
	// skips has the positions from which the next one is reached for nothing.
	skips uint64
	end   uint64
}

// newMachine needs an entry of at most MaxWordLength characters, which leaves
// room in the 64 bits.
func newMachine(entry []rune) *machine {
	m := &machine{letters: map[rune]uint64{}}
	position := uint64(1)
	for i, r := range entry {
		switch {
		case r == wildcard && i > 0 && entry[i-1] == ' ':
			// What is between the words must not go on after the wildcard.
			m.skips |= position
			position <<= 1
			m.wildcards |= position
		case r == wildcard:
			m.wildcards |= position
		case r == ' ':
			m.gaps |= position
			position <<= 1
		default:
			m.letters[r] |= position
			position <<= 1
		}
	}
	m.end = position
	return m
}

// step returns the positions after one more character.
func (m *machine) step(positions, matching uint64, inWord bool) uint64 {
	next := positions & matching << 1
	if inWord {
		next |= positions & m.wildcards
	} else {
		next |= positions&m.gaps<<1 | positions&(m.gaps<<1)
	}
	return next | next&m.skips<<1
}

// matchesWord compares a whole word.
func (m *machine) matchesWord(word []rune, disguised bool) bool {
	positions := uint64(1)
	for _, r := range word {
		matching := m.letters[r]
		if disguised {
			for _, letter := range standIns[r] {
				matching |= m.letters[letter]
			}
		}
		if positions = m.step(positions, matching, true); positions == 0 {
			return false
		}
	}
	return positions&m.end != 0
}

// isIn looks for the entry anywhere in the text.
func (m *machine) isIn(text []rune, startsWord, endsWord bool) bool {
	positions := uint64(0)
	afterWord := false
	for i, r := range text {
		if !startsWord || !afterWord {
			positions |= 1
		}
		positions = m.step(positions, m.letters[r], isWordRune(r))
		if positions&m.end != 0 && (!endsWord || i+1 == len(text) || !isSpacedRune(text[i+1])) {
			return true
		}
		afterWord = isSpacedRune(r)
	}
	return false
}
