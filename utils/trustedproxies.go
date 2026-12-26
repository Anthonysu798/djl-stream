package utils

import (
	"net"
	"net/http"
	"os"
	"strings"
	"sync"

	log "github.com/sirupsen/logrus"
)

// trustedProxiesEnv names the proxies whose X-Forwarded-For is believed, as a
// comma-separated list of addresses, CIDR ranges and the word "cloudflare".
// "none" ignores forwarded addresses altogether, for a server that is reached
// without a proxy.
const trustedProxiesEnv = "DJL_STREAM_TRUSTED_PROXIES"

const forwardedForHeader = "X-Forwarded-For"

// cloudflareRanges are the addresses that Cloudflare connects from, as
// published at https://www.cloudflare.com/ips/. The list was last updated
// there on 2023-09-28 and was copied on 2026-12-24.
var cloudflareRanges = parseRanges(
	"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22",
	"141.101.64.0/18", "108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20",
	"197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13",
	"104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
	"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32",
	"2405:8100::/32", "2a06:98c0::/29", "2c0f:f248::/32",
)

func parseRanges(values ...string) ipRanges {
	ranges := make(ipRanges, 0, len(values))
	for _, value := range values {
		if network := parseRange(value); network != nil {
			ranges = append(ranges, network)
		}
	}
	return ranges
}

type ipRanges []*net.IPNet

func (r ipRanges) contain(ip net.IP) bool {
	for _, network := range r {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// trustedProxies decides whose X-Forwarded-For is believed.
type trustedProxies struct {
	none       bool
	cloudflare bool
	ranges     ipRanges
	// namesPrivate is set when the owner named proxies on a private network.
	// Only those are trusted then, not every private address.
	namesPrivate bool
}

var configuredProxies = sync.OnceValue(func() trustedProxies {
	return parseTrustedProxies(os.Getenv(trustedProxiesEnv))
})

var untrustedProxyWarning, unnamedProxyWarning, hiddenVisitorsWarning sync.Once

// warnAboutSetup tells the owner, once for each case, that a proxy may need to
// be named. client is the address that was found for the request.
func (p trustedProxies) warnAboutSetup(req *http.Request, peer, client net.IP) {
	if p.none || len(req.Header.Values(forwardedForHeader)) == 0 {
		return
	}
	if !p.trusts(peer) {
		untrustedProxyWarning.Do(func() {
			log.Warnf("Ignored X-Forwarded-For from %s, which is not a trusted proxy. A visitor can send this too, but if it is the address of your proxy, add it to %s. Until then everyone behind it appears to have its address.", peer, trustedProxiesEnv)
		})
		return
	}
	if p.hidesVisitors(req, client) {
		hiddenVisitorsWarning.Do(func() {
			log.Warnf("Took %s for the address of a visitor, but it looks like a content delivery network in front of your own proxy. If you use one, add its addresses to %s, or the word \"cloudflare\" for Cloudflare. Until then many visitors appear to have one address, and a ban on it bans them all.", client, trustedProxiesEnv)
		})
		return
	}
	if p.canBeMadeUp(peer) {
		unnamedProxyWarning.Do(func() {
			log.Warnf("Got X-Forwarded-For from %s, which %s does not name. If that is your proxy, add it there. If visitors reach this server without a proxy, set it to \"none\". Until then visitors could make up their address, so all of them together have limits on signing up and on wrong passwords.", peer, trustedProxiesEnv)
		})
	}
}

// canBeMadeUp reports whether an address that peer forwards may be the invention
// of a visitor. That is so for a loopback or private address that the owner has
// not named as a proxy, see RateLimitKeys.
func (p trustedProxies) canBeMadeUp(peer net.IP) bool {
	return !p.none && !p.ranges.contain(peer) && (peer.IsLoopback() || peer.IsPrivate())
}

// hidesVisitors reports whether client seems to belong to a network such as
// Cloudflare, which adds these headers, and not to a visitor.
func (p trustedProxies) hidesVisitors(req *http.Request, client net.IP) bool {
	if client.IsLoopback() || client.IsPrivate() {
		return false
	}
	if visitor := parseAddress(req.Header.Get("CF-Connecting-IP")); visitor != nil {
		return !visitor.Equal(client)
	}
	return req.Header.Get("CDN-Loop") != "" && !p.cloudflare && len(p.ranges) == 0
}

func parseTrustedProxies(value string) trustedProxies {
	if strings.EqualFold(strings.TrimSpace(value), "none") {
		return trustedProxies{none: true}
	}

	var proxies trustedProxies
	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if strings.EqualFold(entry, "cloudflare") {
			proxies.cloudflare = true
			continue
		}
		network := parseRange(entry)
		if network == nil {
			log.Warnf("%s: %q is neither an IP address nor a range, ignoring it", trustedProxiesEnv, entry)
			continue
		}
		proxies.ranges = append(proxies.ranges, network)
		proxies.namesPrivate = proxies.namesPrivate || network.IP.IsPrivate()
	}
	return proxies
}

// parseRange reads a CIDR range or a single address. It returns nil for
// anything else.
func parseRange(value string) *net.IPNet {
	if ip := net.ParseIP(value); ip != nil {
		if v4 := ip.To4(); v4 != nil {
			ip = v4
		}
		bits := len(ip) * 8
		return &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)}
	}
	_, network, err := net.ParseCIDR(value)
	if err != nil {
		return nil
	}
	return network
}

// trusts reports whether ip belongs to a proxy. Loopback addresses always do,
// for a proxy on the same machine. Private ones do too, for a proxy in another
// container, unless the owner named the private addresses to trust.
func (p trustedProxies) trusts(ip net.IP) bool {
	if p.none {
		return false
	}
	return ip.IsLoopback() || (ip.IsPrivate() && !p.namesPrivate) || p.ranges.contain(ip) || p.isCloudflare(ip)
}

func (p trustedProxies) isCloudflare(ip net.IP) bool {
	return p.cloudflare && cloudflareRanges.contain(ip)
}

// clientAddress finds the visitor's address. Each proxy adds the address it
// was called from to the end of forwarded, and a visitor can put anything in
// front of that, so it reads from the end up to the first address that is not
// a proxy.
//
// Cloudflare is passed only once, because visitors have its addresses too when
// they use its VPN or Apple's private relay.
func (p trustedProxies) clientAddress(peer net.IP, forwarded []string) net.IP {
	client := peer
	entries := strings.Split(strings.Join(forwarded, ","), ",")
	passedCloudflare := false
	for i := len(entries) - 1; i >= 0 && p.trusts(client); i-- {
		ip := parseAddress(entries[i])
		if ip == nil || (passedCloudflare && p.isCloudflare(client)) {
			break
		}
		passedCloudflare = passedCloudflare || p.isCloudflare(client)
		client = ip
	}
	return client
}

// parseAddress reads an IP address that may come with a port or, for IPv6, a
// zone. It returns nil for anything else.
func parseAddress(address string) net.IP {
	address = strings.TrimSpace(address)
	if host, _, err := net.SplitHostPort(address); err == nil {
		address = host
	}
	address, _, _ = strings.Cut(strings.Trim(address, "[]"), "%")
	return net.ParseIP(address)
}
