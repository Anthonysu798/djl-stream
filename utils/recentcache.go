package utils

import (
	"container/list"
	"errors"
	"sync"
	"time"
)

// errNoAnswer is for those who waited for a look that never returned.
var errNoAnswer = errors.New("looking this up was interrupted")

// RecentCache keeps answers for a short time and forgets the ones that nobody
// asked for lately when there are too many. People who ask the same at the same
// moment wait for one answer.
type RecentCache[K comparable, V any] struct {
	mu       sync.Mutex
	entries  map[K]*list.Element
	order    *list.List
	lifetime time.Duration
	limit    int
	now      func() time.Time
}

type recentEntry[K comparable, V any] struct {
	key K
	// ready is closed once the fields below have the answer.
	ready chan struct{}
	value V
	err   error
	// until is zero while the answer is looked up. The lock of the cache guards
	// it.
	until time.Time
}

// NewRecentCache returns a cache that keeps up to limit answers for lifetime.
// now is the clock.
func NewRecentCache[K comparable, V any](limit int, lifetime time.Duration, now func() time.Time) *RecentCache[K, V] {
	return &RecentCache[K, V]{
		entries:  map[K]*list.Element{},
		order:    list.New(),
		lifetime: lifetime,
		limit:    limit,
		now:      now,
	}
}

// Get returns what is kept for key, or else what look finds. An error is not
// kept. look runs without a lock, so it only holds up those who ask the same.
func (c *RecentCache[K, V]) Get(key K, look func() (V, error)) (V, error) {
	c.mu.Lock()
	if element, exists := c.entries[key]; exists {
		entry := element.Value.(*recentEntry[K, V])
		if entry.until.IsZero() || c.now().Before(entry.until) {
			c.order.MoveToFront(element)
			c.mu.Unlock()
			<-entry.ready
			return entry.value, entry.err
		}
		c.remove(element)
	}
	entry := &recentEntry[K, V]{key: key, ready: make(chan struct{}), err: errNoAnswer}
	element := c.order.PushFront(entry)
	c.entries[key] = element
	if len(c.entries) > c.limit {
		c.remove(c.order.Back())
	}
	c.mu.Unlock()

	// Deferred, so that nobody waits forever when look panics.
	defer func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		entry.until = c.now().Add(c.lifetime)
		if entry.err != nil && c.entries[key] == element {
			c.remove(element)
		}
		close(entry.ready)
	}()
	entry.value, entry.err = look()
	return entry.value, entry.err
}

// Forget drops what is kept for key. An answer that is being looked up right now
// may be from before the change, so it is not kept either.
func (c *RecentCache[K, V]) Forget(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if element, exists := c.entries[key]; exists {
		c.remove(element)
	}
}

// Clear drops everything.
func (c *RecentCache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.entries)
	c.order.Init()
}

// remove needs the lock.
func (c *RecentCache[K, V]) remove(element *list.Element) {
	c.order.Remove(element)
	delete(c.entries, element.Value.(*recentEntry[K, V]).key)
}
