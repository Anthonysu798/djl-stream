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
	limit, limited := l.limitFor(key)
	if !limited {
		return true
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	recent := l.recentLocked(key, now)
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

// Forgive takes back the latest event of key, one that turned out not to count.
func (l *RateLimiter) Forgive(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch events := l.events[key]; {
	case len(events) > 1:
		l.events[key] = events[:len(events)-1]
	default:
		delete(l.events, key)
	}
}

// Exhausted reports whether key has reached its limit, without recording an
// event. It is for events that only count once their outcome is known.
func (l *RateLimiter) Exhausted(key string) bool {
	limit, limited := l.limitFor(key)
	if !limited {
		return false
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recentLocked(key, l.now())) >= limit
}

func (l *RateLimiter) limitFor(key string) (limit int, limited bool) {
	if key == "" {
		return l.shared, l.shared > 0
	}
	return l.limit, true
}

// recentLocked returns the events of key that still count. mu is held.
func (l *RateLimiter) recentLocked(key string, now time.Time) []time.Time {
	recent := l.events[key]
	for len(recent) > 0 && now.Sub(recent[0]) >= l.period {
		recent = recent[1:]
	}
	return recent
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

// RateLimitNetworkKey is a wider RateLimitKey for a second limit. A company can rent
// an IPv6 /32, which has 65536 of the networks that RateLimitKey tells apart. It is
// empty for IPv4, where addresses are few, and when RateLimitKey is.
func RateLimitNetworkKey(r *http.Request) string {
	ip := net.ParseIP(RateLimitKey(r))
	if ip == nil || ip.To4() != nil {
		return ""
	}
	return ip.Mask(net.CIDRMask(32, 128)).String()
}

// RateLimitKeys returns every key that a request counts for: that of its
// visitor, and the empty one when the address may be made up. That is so when it
// was forwarded by a loopback or private address the owner has not named as a
// proxy. It may be one, but Docker Desktop and rootless containers make visitors
// themselves appear there, and they can write a new address into each request.
//
// Only for limits where guessing without end is worse than strangers using up
// the limit of all.
func RateLimitKeys(r *http.Request) []string {
	return rateLimitKeys(r, configuredProxies())
}

func rateLimitKeys(r *http.Request, proxies trustedProxies) []string {
	key := RateLimitKey(r)
	peer := parseAddress(r.RemoteAddr)
	if key != "" && peer != nil && proxies.canBeMadeUp(peer) {
		return []string{key, ""}
	}
	return []string{key}
}
