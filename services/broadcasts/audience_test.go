package broadcasts

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// from is a call from an address on the internet, or from an own network.
func from(address, browser string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.RemoteAddr = net.JoinHostPort(address, "50000")
	r.Header.Set("User-Agent", browser)
	return r
}

// forwarded is a call that something at peer passes on for an address.
func forwarded(peer, address, browser string) *http.Request {
	r := from(peer, browser)
	r.Header.Set("X-Forwarded-For", address)
	return r
}

func TestViewersAreCountedOnce(t *testing.T) {
	a := newAudience()
	now := time.Now()

	for range 3 {
		a.watch(from("192.0.2.1", "browser"), "ada", now)
	}
	// The same person on another connection.
	if got := a.watch(from("198.51.100.1", "phone"), "ada", now); got != 1 {
		t.Errorf("one account counts as %d viewers", got)
	}
	for range 3 {
		a.watch(from("192.0.2.1", "browser"), "", now)
	}
	if got := a.watch(from("192.0.2.1", "phone"), "", now); got != 3 {
		t.Errorf("%d viewers, want an account and two guests", got)
	}
}

func TestGuestsPerAddressAreLimited(t *testing.T) {
	browser := func(i int) string { return fmt.Sprint("browser ", i) }
	for name, test := range map[string]struct {
		call func(int) *http.Request
		want int
	}{
		"one IPv4 address": {func(i int) *http.Request { return from("192.0.2.1", browser(i)) }, 4},
		"IPv4 as IPv6":     {func(i int) *http.Request { return from("::ffff:192.0.2.1", browser(i)) }, 4},
		"a /64":            {func(i int) *http.Request { return from(fmt.Sprintf("2001:db8:0:1::%x", i+1), "browser") }, 4},
		"a /56":            {func(i int) *http.Request { return from(fmt.Sprintf("2001:db8:0:%x::1", i%256), browser(i)) }, 16},
		"a /48":            {func(i int) *http.Request { return from(fmt.Sprintf("2001:db8:0:%x::1", i), browser(i)) }, 16},
		"different /48":    {func(i int) *http.Request { return from(fmt.Sprintf("2001:db8:%x::1", i), browser(i)) }, 300},
		"behind a proxy that isn't named": {
			func(i int) *http.Request { return forwarded("127.0.0.1", "198.51.100.1", browser(i)) }, 4,
		},
		"made-up addresses": {
			func(i int) *http.Request {
				return forwarded("172.17.0.1", fmt.Sprintf("198.51.%d.%d", i/250, i%250), "browser")
			}, maxHiddenGuests,
		},
		"made-up IPv6 addresses": {
			func(i int) *http.Request { return forwarded("172.17.0.1", fmt.Sprintf("2001:db8:%x::1", i), "browser") }, maxHiddenGuests,
		},
		"visitors that something hides": {
			func(i int) *http.Request { return from("172.17.0.1", browser(i)) }, maxHiddenGuests,
		},
	} {
		a := newAudience()
		now := time.Now()
		calls := max(300, test.want)
		if test.want == maxHiddenGuests {
			calls += 10
		}
		for i := range calls {
			a.watch(test.call(i), "", now)
		}
		if count, _ := a.viewers(now); count != test.want {
			t.Errorf("%s: %d guests, want %d", name, count, test.want)
		}
	}
}

// People with an address that is known for sure count next to the made-up ones.
func TestMadeUpGuestsLeaveRoomForOthers(t *testing.T) {
	a := newAudience()
	now := time.Now()
	for i := range maxHiddenGuests + 10 {
		a.watch(forwarded("172.17.0.1", fmt.Sprintf("198.51.%d.%d", i/250, i%250), "browser"), "", now)
	}
	a.watch(from("192.0.2.1", "browser"), "", now)
	if got := a.watch(from("172.17.0.1", "browser"), "ada", now); got != maxHiddenGuests+2 {
		t.Errorf("%d viewers, want %d", got, maxHiddenGuests+2)
	}
}

func TestViewersLeave(t *testing.T) {
	a := newAudience()
	start := time.Now()
	call := func(i int) *http.Request { return from("2001:db8::1", fmt.Sprint(i)) }
	for i := range maxGuestsPerAddress {
		a.watch(call(i), "", start)
	}
	a.watch(call(0), "ada", start)
	later := start.Add(viewerTimeout / 2)
	a.watch(call(0), "", later)

	if count, _ := a.viewers(start.Add(viewerTimeout - time.Millisecond)); count != maxGuestsPerAddress+1 {
		t.Errorf("%d viewers right before they leave", count)
	}
	count, peak := a.viewers(start.Add(viewerTimeout + pruneInterval))
	if count != 1 || peak != maxGuestsPerAddress+1 {
		t.Errorf("%d viewers with a peak of %d, want 1 and %d", count, peak, maxGuestsPerAddress+1)
	}
	// There is room for others at this address again.
	if got := a.watch(call(100), "", start.Add(viewerTimeout+pruneInterval)); got != 2 {
		t.Errorf("%d viewers, want 2", got)
	}
	if count, _ := a.viewers(later.Add(2 * viewerTimeout)); count != 0 || len(a.accounts) != 0 || len(a.guests) != 0 || len(a.used) != 0 {
		t.Errorf("%d viewers, and %v is still used", count, a.used)
	}
}

func TestAccountsHaveALimitPerAddress(t *testing.T) {
	a := newAudience()
	now := time.Now()
	for i := range 3 * maxAccountsPerAddress {
		a.watch(from("203.0.113.7", "a browser"), fmt.Sprint("account ", i), now)
	}
	if got := a.watch(from("203.0.113.7", "a browser"), "", now); got != maxAccountsPerAddress+1 {
		t.Errorf("%d viewers, want %d accounts and a guest", got, maxAccountsPerAddress)
	}
	if got := a.watch(from("203.0.113.8", "a browser"), "somebody else", now); got != maxAccountsPerAddress+2 {
		t.Errorf("%d viewers after somebody came from elsewhere", got)
	}
}

func TestAudienceIsBounded(t *testing.T) {
	a := newAudience()
	now := time.Now()
	for i := range maxTracked + 1000 {
		a.add(a.guests, fmt.Sprint(i), nil, now)
		a.add(a.accounts, fmt.Sprint(i), nil, now)
	}
	if count, _ := a.viewers(now); count != 2*maxTracked {
		t.Errorf("%d viewers are kept", count)
	}
}
