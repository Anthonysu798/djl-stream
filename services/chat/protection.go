package chat

import (
	"maps"
	"math"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/chat/events"
)

// protection is what one level of models.ChatProtection refuses. The owner and
// the moderators of a channel are exempt.
//
//	                                        off    low    medium  high
//	Messages of one person in 10 seconds    10     8      6       4
//	The same text of one person             -      3/30s  2/30s   1/60s
//	The same text of different people       -      10/30s 5/30s   3/60s
//	Capitals, from 20 letters on            -      -      80%     60%
//	Symbols, from 30, 15 and 12 on          -      80%    60%     50%
//	Emoji in a message                      -      30     15      8
//	One character in a row                  -      100    50      25
//	Characters that nobody can see          -      10     3       0
//	Stacked accents ("zalgo")               -      none   none    none
//
// Messages are counted over all connections of a person in all channels, the
// rest within one channel. "The same" ignores case, disguised letters, digits,
// signs and small additions; between different people, who greet and cheer with
// the same few words, it only counts for texts of 25 letters or more.
// Characters that nobody can see are taken out at every level.
type protection struct {
	messages int

	// repeats is how often one person can say the same, and echoes how many
	// different people can.
	repeats   int
	repeatsIn time.Duration
	echoes    int
	echoesIn  time.Duration

	capitals    float64
	symbols     float64
	symbolsFrom int
	emoji       int
	row         int
	hidden      int
	// text is false for a level that looks at nothing but the rate.
	text bool
}

const (
	messagesIn        = 10 * time.Second
	capitalsFrom      = 20
	sharedTextFrom    = 25
	longestComparison = time.Minute
)

func protectionOf(level models.ChatProtection) protection {
	switch level {
	case models.ChatProtectionOff:
		return protection{messages: 10}
	case models.ChatProtectionLow:
		return protection{
			messages: 8, repeats: 3, repeatsIn: 30 * time.Second, echoes: 10, echoesIn: 30 * time.Second,
			capitals: 1, symbols: 0.8, symbolsFrom: 30, emoji: 30, row: 100, hidden: 10, text: true,
		}
	case models.ChatProtectionHigh:
		return protection{
			messages: 4, repeats: 1, repeatsIn: time.Minute, echoes: 3, echoesIn: time.Minute,
			capitals: 0.6, symbols: 0.5, symbolsFrom: 12, emoji: 8, row: 25, hidden: 0, text: true,
		}
	default:
		return protection{
			messages: 6, repeats: 2, repeatsIn: 30 * time.Second, echoes: 5, echoesIn: 30 * time.Second,
			capitals: 0.8, symbols: 0.6, symbolsFrom: 15, emoji: 15, row: 50, hidden: 3, text: true,
		}
	}
}

// isFlood reports whether a message is made to fill the screen or to get past
// the other checks. rendered has the emotes, which text doesn't.
func (p protection) isFlood(rendered, text string, hidden int) bool {
	if !p.text {
		return false
	}
	if hidden > p.hidden || hasStackedAccents(text) {
		return true
	}
	looks := shapeOf(text)
	switch {
	case looks.emoji+strings.Count(rendered, "<img ") > p.emoji, looks.row > p.row:
		return true
	case looks.letters >= capitalsFrom && float64(looks.capitals) > p.capitals*float64(looks.letters):
		return true
	}
	return looks.symbols >= p.symbolsFrom && float64(looks.symbols) > p.symbols*float64(looks.visible)
}

// refusal is why a message is not accepted.
type refusal struct {
	code events.RefusalCode
	// wait is until the same message could be accepted, if that is known.
	wait   time.Duration
	needed int
}

func (r *refusal) event() events.ChatRefusedEvent {
	return events.ChatRefusedEvent{
		Type:       events.ChatRefused,
		Code:       r.code,
		RetryAfter: int(math.Ceil(r.wait.Seconds())),
		Needed:     r.needed,
	}
}

// line is something that was said. text is its likeness.
type line struct {
	at        time.Time
	channelID string
	userID    string
	text      string
}

// talker is what one person said lately, in all channels.
type talker struct {
	mu sync.Mutex
	// lines are those of the last minute. The rate limit keeps them few.
	lines []line
	// latest has when the person last wrote in a channel, for slow mode.
	latest map[string]time.Time
}

// slowestMode is how long it is remembered when somebody wrote in a channel. No
// chat can be slower.
const slowestMode = time.Hour

// memory is what everybody said lately. It is kept when somebody disconnects,
// so that coming back does not help.
type memory struct {
	mu      sync.Mutex
	talkers map[string]*talker
	// tidyAt is at how many talkers those who have been quiet are forgotten.
	tidyAt int
}

const minTidyAt = 1000

func newMemory() *memory {
	return &memory{talkers: map[string]*talker{}, tidyAt: minTidyAt}
}

func (m *memory) talker(userID string, now time.Time) *talker {
	m.mu.Lock()
	defer m.mu.Unlock()

	if known := m.talkers[userID]; known != nil {
		return known
	}
	if len(m.talkers) >= m.tidyAt {
		for id, talker := range m.talkers {
			if talker.isQuiet(now) {
				delete(m.talkers, id)
			}
		}
		m.tidyAt = max(minTidyAt, 2*len(m.talkers))
	}
	added := &talker{latest: map[string]time.Time{}}
	m.talkers[userID] = added
	return added
}

func (t *talker) isQuiet(now time.Time) bool {
	// Somebody who is being asked about right now is not quiet.
	if !t.mu.TryLock() {
		return false
	}
	defer t.mu.Unlock()
	maps.DeleteFunc(t.latest, func(_ string, at time.Time) bool { return now.Sub(at) >= slowestMode })
	return len(t.latest) == 0
}

// admit checks what depends on earlier messages, and remembers this one if it
// passes. Both happen at once, so that two connections can't both be the first.
func (t *talker) admit(room *channelRoom, said line, settings models.ChatSettings) *refusal {
	t.mu.Lock()
	defer t.mu.Unlock()

	slow := time.Duration(settings.SlowModeSeconds) * time.Second
	if last, wrote := t.latest[said.channelID]; wrote && slow > 0 && said.at.Sub(last) < slow {
		return &refusal{code: events.RefusedSlowMode, wait: slow - said.at.Sub(last)}
	}

	level := protectionOf(settings.Protection)
	t.lines = slices.DeleteFunc(t.lines, func(old line) bool { return said.at.Sub(old.at) >= longestComparison })
	if refused := t.checkRate(level, said.at); refused != nil {
		return refused
	}
	if refused := t.checkRepeats(level, said); refused != nil {
		return refused
	}
	if !room.hear(level, said) {
		return &refusal{code: events.RefusedRepeated, wait: level.echoesIn}
	}

	t.lines = append(t.lines, said)
	t.latest[said.channelID] = said.at
	return nil
}

func (t *talker) checkRate(level protection, now time.Time) *refusal {
	if len(t.lines) < level.messages {
		return nil
	}
	oldest := t.lines[len(t.lines)-level.messages]
	if passed := now.Sub(oldest.at); passed < messagesIn {
		return &refusal{code: events.RefusedTooFast, wait: messagesIn - passed}
	}
	return nil
}

func (t *talker) checkRepeats(level protection, said line) *refusal {
	if level.repeats == 0 {
		return nil
	}
	count := 0
	for _, old := range slices.Backward(t.lines) {
		passed := said.at.Sub(old.at)
		if passed >= level.repeatsIn {
			break
		}
		if old.channelID != said.channelID || !areAlike(old.text, said.text) {
			continue
		}
		if count++; count == level.repeats {
			return &refusal{code: events.RefusedRepeated, wait: level.repeatsIn - passed}
		}
	}
	return nil
}

// hear reports whether a text is fine after what others in the room said, and
// remembers it if so.
func (r *channelRoom) hear(level protection, said line) bool {
	if utf8.RuneCountInString(said.text) < sharedTextFrom {
		return true
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = slices.DeleteFunc(r.lines, func(old line) bool { return said.at.Sub(old.at) >= longestComparison })

	others := map[string]bool{}
	for _, old := range r.lines {
		if old.text == said.text && old.userID != said.userID && said.at.Sub(old.at) < level.echoesIn {
			others[old.userID] = true
		}
	}
	if level.echoes > 0 && len(others) >= level.echoes {
		return false
	}
	r.lines = append(r.lines, said)
	return true
}
