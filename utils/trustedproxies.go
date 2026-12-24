package utils

import (
	"net"
	"os"
	"strings"
	"sync"

	log "github.com/sirupsen/logrus"
)

// trustedProxiesEnv names proxies on public addresses, as a comma-separated
// list of addresses and CIDR ranges. "none" ignores forwarded addresses
// altogether, for a server that is reached without a proxy.
const trustedProxiesEnv = "DJL_STREAM_TRUSTED_PROXIES"

// trustedProxies decides whose X-Forwarded-For is believed.
type trustedProxies struct {
	none   bool
	ranges []*net.IPNet
}

var configuredProxies = sync.OnceValue(func() trustedProxies {
	return parseTrustedProxies(os.Getenv(trustedProxiesEnv))
})

var untrustedProxyWarning sync.Once

// warnUntrustedProxy tells the owner once that their proxy may need to be named.
func warnUntrustedProxy(peer net.IP) {
	untrustedProxyWarning.Do(func() {
		log.Warnf("Ignored X-Forwarded-For from %s, which is not a trusted proxy. A visitor can send this too, but if it is the address of your proxy, add it to %s. Until then everyone behind it appears to have its address.", peer, trustedProxiesEnv)
	})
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
		if ip := net.ParseIP(entry); ip != nil {
			if v4 := ip.To4(); v4 != nil {
				ip = v4
			}
			bits := len(ip) * 8
			proxies.ranges = append(proxies.ranges, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
			continue
		}
		_, network, err := net.ParseCIDR(entry)
		if err != nil {
			log.Warnf("%s: %q is neither an IP address nor a range, ignoring it", trustedProxiesEnv, entry)
			continue
		}
		proxies.ranges = append(proxies.ranges, network)
	}
	return proxies
}

// trusts reports whether ip belongs to a proxy. Loopback and private
// addresses always do, which covers a proxy on the same machine or in another
// container.
func (p trustedProxies) trusts(ip net.IP) bool {
	if p.none {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() {
		return true
	}
	for _, network := range p.ranges {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// clientAddress finds the visitor's address. Each proxy adds the address it
// was called from to the end of forwarded, and a visitor can put anything in
// front of that, so it reads from the end up to the first address that is not
// a proxy.
func (p trustedProxies) clientAddress(peer net.IP, forwarded []string) net.IP {
	client := peer
	entries := strings.Split(strings.Join(forwarded, ","), ",")
	for i := len(entries) - 1; i >= 0 && p.trusts(client); i-- {
		ip := parseAddress(entries[i])
		if ip == nil {
			break
		}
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
