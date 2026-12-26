package levels

import (
	"sync"
	"time"
)

const (
	// maxCachedLevels is how many accounts can be in a chat before somebody's
	// level is read again.
	maxCachedLevels = 20000

	// forgetAfter is how long a started period of somebody who left is kept.
	forgetAfter = time.Hour
)

// experienceCache remembers how much experience people have.
type experienceCache struct {
	mu       sync.RWMutex
	accounts map[string]int
}

func newExperienceCache() *experienceCache {
	return &experienceCache{accounts: map[string]int{}}
}

func (c *experienceCache) get(accountID string) (xp int, known bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	xp, known = c.accounts[accountID]
	return xp, known
}

// raise remembers what an account has. Experience only grows, so a lower number
// was read before a change and arrives late.
func (c *experienceCache) raise(accountID string, xp int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	known, exists := c.accounts[accountID]
	if exists && known >= xp {
		return
	}
	if !exists && len(c.accounts) >= maxCachedLevels {
		// Anybody will do: it costs one query when they chat again.
		for other := range c.accounts {
			delete(c.accounts, other)
			break
		}
	}
	c.accounts[accountID] = xp
}

// stopwatch measures how long people have been doing something, in periods.
// Reports of one person that overlap count once, because only the time between
// them is added.
type stopwatch struct {
	mu     sync.Mutex
	period time.Duration
	// gap is the longest time between two reports that belong together.
	gap     time.Duration
	people  map[string]lap
	cleaned time.Time
}

type lap struct {
	latest  time.Time
	elapsed time.Duration
}

func newStopwatch(period, gap time.Duration) *stopwatch {
	return &stopwatch{period: period, gap: gap, people: map[string]lap{}}
}

// full reports whether this report completes a period.
func (w *stopwatch) full(accountID string, now time.Time) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.clean(now)

	current, known := w.people[accountID]
	if since := now.Sub(current.latest); known && since > 0 && since <= w.gap {
		current.elapsed += since
	}
	current.latest = now
	completed := current.elapsed >= w.period
	if completed {
		current.elapsed -= w.period
	}
	w.people[accountID] = current
	return completed
}

// first reports whether a period has passed since it last did.
func (w *stopwatch) first(accountID string, now time.Time) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.clean(now)

	if current, known := w.people[accountID]; known && now.Sub(current.latest) < w.period {
		return false
	}
	w.people[accountID] = lap{latest: now}
	return true
}

// clean forgets people who have been gone for long. mu is held.
func (w *stopwatch) clean(now time.Time) {
	if now.Sub(w.cleaned) < forgetAfter/4 {
		return
	}
	w.cleaned = now
	for accountID, current := range w.people {
		if now.Sub(current.latest) > forgetAfter {
			delete(w.people, accountID)
		}
	}
}
