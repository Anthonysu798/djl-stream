package chat

import (
	"maps"
	"sync"
	"time"
)

// maxShortCacheSize bounds the memory of a cache.
const maxShortCacheSize = 20000

// shortCache keeps what was looked up for a short time, so that not every
// message of a busy chat asks the database.
type shortCache[K comparable, V any] struct {
	mu       sync.Mutex
	entries  map[K]shortCacheEntry[V]
	lifetime time.Duration
	// changes counts how often something was forgotten. What was looked up
	// before that may be old, and is not kept.
	changes int
}

type shortCacheEntry[V any] struct {
	value V
	until time.Time
}

func newShortCache[K comparable, V any](lifetime time.Duration) *shortCache[K, V] {
	return &shortCache[K, V]{entries: map[K]shortCacheEntry[V]{}, lifetime: lifetime}
}

// get returns what is kept for key, or else what look finds. Errors are not
// kept. look runs without the lock, so a slow one holds up nobody else.
func (c *shortCache[K, V]) get(key K, look func() (V, error)) (V, error) {
	c.mu.Lock()
	entry, ok := c.entries[key]
	changes := c.changes
	c.mu.Unlock()
	if ok && time.Now().Before(entry.until) {
		return entry.value, nil
	}

	value, err := look()
	if err != nil {
		return value, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.changes == changes {
		c.makeRoom()
		c.entries[key] = shortCacheEntry[V]{value: value, until: time.Now().Add(c.lifetime)}
	}
	return value, nil
}

// makeRoom drops what is too old when the cache is full, and everything when
// that is not much. mu is held.
func (c *shortCache[K, V]) makeRoom() {
	if len(c.entries) < maxShortCacheSize {
		return
	}
	now := time.Now()
	for key, entry := range c.entries {
		if !now.Before(entry.until) {
			delete(c.entries, key)
		}
	}
	if len(c.entries) >= maxShortCacheSize/2 {
		clear(c.entries)
	}
}

func (c *shortCache[K, V]) forget(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, key)
	c.changes++
}

func (c *shortCache[K, V]) forgetWhere(isMeant func(K) bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	maps.DeleteFunc(c.entries, func(key K, _ shortCacheEntry[V]) bool { return isMeant(key) })
	c.changes++
}
