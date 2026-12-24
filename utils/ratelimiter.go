package utils

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// maxRateLimiterKeys bounds the memory of a limiter. When it is full, the
// visitor who has been quiet for longest is forgotten first.
const maxRateLimiterKeys = 10000

// RateLimiter allows each visitor a number of events within a period.
type RateLimiter struct {
	mu     sync.Mutex
	events map[string][]time.Time
	limit  int
	shared int
	period time.Duration
	now    func() time.Time
}

// NewRateLimiter returns a limiter that allows each visitor limit events per
// period, and all visitors who cannot be told apart shared events together.
// With shared at 0 those are not limited.
func NewRateLimiter(limit, shared int, period time.Duration) *RateLimiter {
	return &RateLimiter{
		events: make(map[string][]time.Time),
		limit:  limit,
		shared: shared,
		period: period,
		now:    time.Now,
	}
}

// Allow records an event for key and reports whether it is within the limit.
// An event that is not allowed is not counted. An empty key stands for all
// visitors who cannot be told apart.
func (l *RateLimiter) Allow(key string) bool {
	limit := l.limit
	if key == "" {
		if l.shared == 0 {
			return true
		}
		limit = l.shared
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	recent := l.events[key]
	for len(recent) > 0 && now.Sub(recent[0]) >= l.period {
		recent = recent[1:]
	}
	if len(recent) >= limit {
		l.events[key] = recent
		return false
	}

	if _, known := l.events[key]; !known && len(l.events) >= maxRateLimiterKeys {
		l.makeRoom(now)
	}
	l.events[key] = append(recent, now)
	return true
}

// makeRoom forgets the visitors whose events have all passed or, when there
// are none, the one that has been quiet for longest.
func (l *RateLimiter) makeRoom(now time.Time) {
	var quietest string
	var quietSince time.Time
	for key, events := range l.events {
		last := events[len(events)-1]
		if now.Sub(last) >= l.period {
			delete(l.events, key)
			continue
		}
		if quietSince.IsZero() || last.Before(quietSince) {
			quietest, quietSince = key, last
		}
	}
	if len(l.events) >= maxRateLimiterKeys {
		delete(l.events, quietest)
	}
}

// RateLimitKey identifies the visitor behind a request for a RateLimiter. One
// customer can hold a whole IPv6 /48, so that is what counts.
//
// It is empty when the connection comes from a loopback or private address and
// nothing says who it is for. Then the visitor is on the owner's network, or
// all visitors arrive through something that hides them. Anything in the header
// gives a key with a limit, as a visitor can write the header too.
func RateLimitKey(r *http.Request) string {
	ip := net.ParseIP(GetIPAddressFromRequest(r))
	if ip == nil {
		return ""
	}
	if (ip.IsLoopback() || ip.IsPrivate()) && len(r.Header.Values(forwardedForHeader)) == 0 {
		return ""
	}
	if ip.To4() == nil {
		return ip.Mask(net.CIDRMask(48, 128)).String()
	}
	return ip.String()
}
