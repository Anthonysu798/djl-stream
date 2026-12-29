package utils

import (
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	now := time.Now()
	limiter := NewRateLimiter(2, 4, time.Minute)
	limiter.now = func() time.Time { return now }

	if !limiter.Allow("a") || !limiter.Allow("a") {
		t.Fatal("events within the limit were turned away")
	}
	if limiter.Allow("a") {
		t.Fatal("an event over the limit was allowed")
	}
	if !limiter.Allow("b") {
		t.Fatal("one visitor used up the limit of another")
	}
	for range 4 {
		if !limiter.Allow("") {
			t.Fatal("visitors who cannot be told apart were limited too early")
		}
	}
	if limiter.Allow("") {
		t.Fatal("visitors who cannot be told apart have no limit")
	}
	unlimited := NewRateLimiter(2, 0, time.Minute)
	for range 5 {
		if !unlimited.Allow("") {
			t.Fatal("visitors who cannot be told apart were limited without a shared limit")
		}
	}

	now = now.Add(time.Minute)
	if !limiter.Allow("a") {
		t.Fatal("the limit did not lift after the period")
	}
}

func TestRateLimiterExhausted(t *testing.T) {
	now := time.Now()
	limiter := NewRateLimiter(2, 0, time.Minute)
	limiter.now = func() time.Time { return now }

	for range 5 {
		if limiter.Exhausted("a") {
			t.Fatal("asking counts as an event")
		}
	}
	limiter.Allow("a")
	limiter.Allow("a")
	if !limiter.Exhausted("a") {
		t.Fatal("the limit is reached, but not reported")
	}
	if limiter.Exhausted("b") || limiter.Exhausted("") {
		t.Fatal("another visitor is limited")
	}
	now = now.Add(time.Minute)
	if limiter.Exhausted("a") {
		t.Fatal("the limit did not lift after the period")
	}
}

func TestRateLimiterMemoryIsBounded(t *testing.T) {
	now := time.Now()
	limiter := NewRateLimiter(1, 0, time.Hour)
	limiter.now = func() time.Time { return now }

	for i := range maxRateLimiterKeys + 10 {
		now = now.Add(time.Millisecond)
		limiter.Allow(strconv.Itoa(i))
	}
	if len(limiter.events) != maxRateLimiterKeys {
		t.Errorf("remembers %d visitors, want %d", len(limiter.events), maxRateLimiterKeys)
	}
	if limiter.Allow(strconv.Itoa(maxRateLimiterKeys + 9)) {
		t.Error("the latest visitor was forgotten")
	}

	now = now.Add(time.Hour)
	limiter.Allow("new")
	if len(limiter.events) != 1 {
		t.Errorf("remembers %d visitors after the period, want 1", len(limiter.events))
	}
}

func TestRateLimitKey(t *testing.T) {
	tests := []struct{ peer, forwarded, want string }{
		{"198.51.100.7:80", "", "198.51.100.7"},
		{"[2001:9e8:1:2:3::4]:80", "", "2001:9e8:1::"},
		{"[2001:9e8:1:ffff::1]:80", "", "2001:9e8:1::"},
		// Nothing says who these are for.
		{"127.0.0.1:80", "", ""},
		{"172.17.0.1:80", "", ""},
		{"[fd00::1]:80", "", ""},
		// A header never lifts the limit.
		{"172.17.0.1:80", "10.9.9.9", "10.9.9.9"},
		{"172.17.0.1:80", "127.0.0.1", "127.0.0.1"},
		{"172.17.0.1:80", "nonsense", "172.17.0.1"},
		{"172.17.0.1:80", "198.51.100.7", "198.51.100.7"},
	}
	for _, test := range tests {
		request := httptest.NewRequest("GET", "/", nil)
		request.RemoteAddr = test.peer
		if test.forwarded != "" {
			request.Header.Set("X-Forwarded-For", test.forwarded)
		}
		if got := RateLimitKey(request); got != test.want {
			t.Errorf("key of %s for %q = %q, want %q", test.peer, test.forwarded, got, test.want)
		}
	}
}

func TestRateLimiterForgive(t *testing.T) {
	limiter := NewRateLimiter(2, 2, time.Minute)
	for range 5 {
		if !limiter.Allow("a") {
			t.Fatal("an event that was taken back still counts")
		}
		limiter.Forgive("a")
	}
	limiter.Forgive("never seen")
	limiter.Allow("a")
	limiter.Allow("a")
	limiter.Forgive("a")
	if limiter.Exhausted("a") || !limiter.Allow("a") || limiter.Allow("a") {
		t.Error("taking back one event changed the others")
	}
}

func TestRateLimitNetworkKey(t *testing.T) {
	for peer, want := range map[string]string{
		"[2001:9e8:1:2::4]:80": "2001:9e8::", "[2001:9e8:ffff::1]:80": "2001:9e8::", "[2001:9e9::1]:80": "2001:9e9::",
		"198.51.100.7:80": "", "127.0.0.1:80": "", "[fd00::1]:80": "",
	} {
		request := httptest.NewRequest("GET", "/", nil)
		request.RemoteAddr = peer
		if got := RateLimitNetworkKey(request); got != want {
			t.Errorf("network of %s = %q, want %q", peer, got, want)
		}
	}
}

func TestRateLimitKeys(t *testing.T) {
	const visitor = "198.51.100.7"
	alone, together := []string{visitor}, []string{visitor, ""}
	tests := []struct {
		name, proxies, peer, forwarded string
		want                           []string
	}{
		{"no proxy", "", visitor, "", alone},
		{"address made up by a public visitor", "", visitor, "203.0.113.1", alone},
		{"private peer that may be anyone", "", "172.17.0.1", visitor, together},
		{"loopback peer that may be anyone", "", "127.0.0.1", visitor, together},
		{"only another proxy named", "cloudflare", "172.17.0.1", visitor, together},
		{"private proxy named", "172.17.0.1", "172.17.0.1", visitor, alone},
		{"loopback proxy named", "127.0.0.1", "127.0.0.1", visitor, alone},
		{"no proxy, said so", "none", "172.17.0.1", visitor, alone},
		{"the owner's network", "", "192.168.1.5", "", []string{""}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tc.peer + ":4000"
			if tc.forwarded != "" {
				r.Header.Set("X-Forwarded-For", tc.forwarded)
			}
			got := rateLimitKeys(r, parseTrustedProxies(tc.proxies))
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
