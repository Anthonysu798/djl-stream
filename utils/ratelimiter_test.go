package utils

import (
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	now := time.Now()
	limiter := NewRateLimiter(2, time.Minute)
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
	for range 5 {
		if !limiter.Allow("") {
			t.Fatal("visitors who cannot be told apart were limited")
		}
	}

	now = now.Add(time.Minute)
	if !limiter.Allow("a") {
		t.Fatal("the limit did not lift after the period")
	}
}

func TestRateLimiterMemoryIsBounded(t *testing.T) {
	now := time.Now()
	limiter := NewRateLimiter(1, time.Hour)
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
	tests := map[string]string{
		"198.51.100.7:80":         "198.51.100.7",
		"[2001:9e8:1:2:3::4]:80":  "2001:9e8:1:2::",
		"[2001:9e8:1:2:ff::1]:80": "2001:9e8:1:2::",
		"127.0.0.1:80":            "",
		"192.168.1.4:80":          "",
		"[fd00::1]:80":            "",
	}
	for address, want := range tests {
		request := httptest.NewRequest("GET", "/", nil)
		request.RemoteAddr = address
		if got := RateLimitKey(request); got != want {
			t.Errorf("key of %s = %q, want %q", address, got, want)
		}
	}
}
