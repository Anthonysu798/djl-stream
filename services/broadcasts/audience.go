package broadcasts

import (
	"net/http"
	"net/netip"
	"sync"
	"time"

	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	// viewerTimeout is how long somebody counts as a viewer after the last call.
	viewerTimeout = time.Minute

	// maxGuestsPerAddress limits how much one connection to the internet can add
	// to the viewers. Several people can share one, and so can a script. For IPv6
	// it goes for a /64, which is one network at home.
	maxGuestsPerAddress = 4

	// maxGuestsPerSite limits all networks of one IPv6 customer, who can have a
	// whole /48.
	maxGuestsPerSite = 16

	// maxAccountsPerAddress and maxAccountsPerSite are the same for people who are
	// signed in. There can be more of them at an address, as each had to sign up
	// and confirm an email address.
	maxAccountsPerAddress = 20
	maxAccountsPerSite    = 60

	// maxHiddenGuests limits all guests together whose address is not known for
	// sure, see utils.RateLimitKeys. They can be the real visitors of a site
	// behind a proxy that the operator has not named, and they can be made up.
	maxHiddenGuests = 5000

	// maxTracked limits the accounts and the guests that are kept, each. More
	// than this is not counted.
	maxTracked = 50_000

	// pruneInterval is the least time between two searches for viewers who left.
	pruneInterval = time.Second
)

// audience counts who watches one broadcast.
type audience struct {
	mu sync.Mutex

	// accounts has the viewers who are signed in, and guests all others by what
	// tells them apart. used counts them for every allowance that they take part
	// of.
	accounts map[string]*viewer
	guests   map[string]*viewer
	used     map[string]int

	peak   int
	pruned time.Time
}

type viewer struct {
	lastSeen   time.Time
	allowances []allowance
}

// allowance is how many viewers can have something in common.
type allowance struct {
	key  string
	most int
}

func newAudience() *audience {
	return &audience{accounts: make(map[string]*viewer), guests: make(map[string]*viewer), used: make(map[string]int)}
}

// watch notes a viewer and returns how many there are. accountID is empty for a
// guest.
func (a *audience) watch(r *http.Request, accountID string, now time.Time) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.prune(now)

	if accountID != "" {
		a.add(a.accounts, accountID, accountAllowances(r), now)
	} else {
		a.add(a.guests, utils.GenerateClientIDFromRequest(r), guestAllowances(r), now)
	}
	a.peak = max(a.peak, a.count())
	return a.count()
}

// viewers returns how many there are, and the most there have been.
func (a *audience) viewers(now time.Time) (count, peak int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.prune(now)
	return a.count(), a.peak
}

func (a *audience) count() int { return len(a.accounts) + len(a.guests) }

// add notes somebody among the accounts or the guests.
func (a *audience) add(viewers map[string]*viewer, id string, allowances []allowance, now time.Time) {
	if known := viewers[id]; known != nil {
		known.lastSeen = now
		return
	}
	if len(viewers) >= maxTracked {
		return
	}
	for _, allowed := range allowances {
		if a.used[allowed.key] >= allowed.most {
			return
		}
	}
	for _, allowed := range allowances {
		a.used[allowed.key]++
	}
	viewers[id] = &viewer{lastSeen: now, allowances: allowances}
}

// prune forgets who left. It looks at everybody, so it doesn't do that for every
// call.
func (a *audience) prune(now time.Time) {
	if now.Sub(a.pruned) < pruneInterval {
		return
	}
	a.pruned = now

	for _, viewers := range []map[string]*viewer{a.accounts, a.guests} {
		for id, v := range viewers {
			if now.Sub(v.lastSeen) < viewerTimeout {
				continue
			}
			delete(viewers, id)
			for _, allowed := range v.allowances {
				a.used[allowed.key]--
				if a.used[allowed.key] == 0 {
					delete(a.used, allowed.key)
				}
			}
		}
	}
}

func guestAllowances(r *http.Request) []allowance {
	return allowancesOf(r, "guest ", maxGuestsPerAddress, maxGuestsPerSite, maxHiddenGuests)
}

// accountAllowances has nothing for all together whose address is not known for
// sure. However many addresses somebody makes up, they need an account for each
// viewer.
func accountAllowances(r *http.Request) []allowance {
	return allowancesOf(r, "account ", maxAccountsPerAddress, maxAccountsPerSite, 0)
}

// allowancesOf returns what a viewer shares with others. The keys are those of
// the other limits on visitors, with the network at home added for IPv6.
func allowancesOf(r *http.Request, kind string, perAddress, perSite, hidden int) []allowance {
	var allowances []allowance
	for _, key := range utils.RateLimitKeys(r) {
		if key == "" {
			if hidden > 0 {
				allowances = append(allowances, allowance{key: kind + "hidden", most: hidden})
			}
			continue
		}
		network, isIPv6 := homeNetwork(utils.GetIPAddressFromRequest(r))
		if !isIPv6 {
			allowances = append(allowances, allowance{key: kind + key, most: perAddress})
			continue
		}
		allowances = append(allowances,
			allowance{key: kind + network, most: perAddress},
			allowance{key: kind + key + "/48", most: perSite})
	}
	return allowances
}

// homeNetwork returns the /64 of an IPv6 address.
func homeNetwork(address string) (network string, isIPv6 bool) {
	parsed, err := netip.ParseAddr(address)
	if err != nil || parsed.Unmap().Is4() {
		return "", false
	}
	return netip.PrefixFrom(parsed.WithZone(""), 64).Masked().String(), true
}
