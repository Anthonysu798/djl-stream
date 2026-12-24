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
	period time.Duration
	now    func() time.Time
}

// NewRateLimiter returns a limiter that allows limit events per period.
func NewRateLimiter(limit int, period time.Duration) *RateLimiter {
	return &RateLimiter{
		events: make(map[string][]time.Time),
		limit:  limit,
		period: period,
		now:    time.Now,
	}
}

// Allow records an event for key and reports whether it is within the limit.
// An event that is not allowed is not counted. An empty key stands for
// visitors who cannot be told apart, and is always allowed.
func (l *RateLimiter) Allow(key string) bool {
	if key == "" {
		return true
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	recent := l.events[key]
	for len(recent) > 0 && now.Sub(recent[0]) >= l.period {
		recent = recent[1:]
	}
	if len(recent) >= l.limit {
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
	quietest := ""
	var quietSince time.Time
	for key, events := range l.events {
		last := events[len(events)-1]
		if now.Sub(last) >= l.period {
			delete(l.events, key)
			continue
		}
		if quietest == "" || last.Before(quietSince) {
			quietest, quietSince = key, last
		}
	}
	if len(l.events) >= maxRateLimiterKeys {
		delete(l.events, quietest)
	}
}

// RateLimitKey identifies the visitor behind a request for a RateLimiter. An
// IPv6 visitor holds a whole /64, so that is what counts.
//
// It is empty for a loopback or private address. Either the visitor is on the
// owner's network, or a proxy does not say who it is calling for and every
// visitor would share one limit.
func RateLimitKey(r *http.Request) string {
	ip := net.ParseIP(GetIPAddressFromRequest(r))
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() {
		return ""
	}
	if ip.To4() == nil {
		return ip.Mask(net.CIDRMask(64, 128)).String()
	}
	return ip.String()
}
