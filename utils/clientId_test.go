package utils

import (
	"net"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"

	logtest "github.com/sirupsen/logrus/hooks/test"
)

func TestGetIPAddressFromRequest(t *testing.T) {
	expectedIpv4Result := "203.0.113.195"
	expectedIpv6Result := "2001:9e8:5221:4201:5221:7dff:fe53:1"

	request := httptest.NewRequest("GET", "/", nil)

	// Test ipv4 address without X-FORWARDED-FOR header (With Port set up)
	request.RemoteAddr = "203.0.113.195:41237"
	result := GetIPAddressFromRequest(request)
	if result != expectedIpv4Result {
		t.Errorf("IPV4 Remote address only (with Port) test failed: Expected %s, got %s", expectedIpv4Result, result)
	}

	// Test ipv4 without X-FORWARDED-FOR header (Without Port set up)
	request.RemoteAddr = "203.0.113.195"
	result = GetIPAddressFromRequest(request)
	if result != expectedIpv4Result {
		t.Errorf("IPV4 Remote address only (without Port) test failed: Expected %s, got %s", expectedIpv4Result, result)
	}

	// Test ipv6 address without X-FORWARDED-FOR header (With Port Set Up)
	request.RemoteAddr = "[2001:9e8:5221:4201:5221:7dff:fe53:1]:9080"
	result = GetIPAddressFromRequest(request)
	if result != expectedIpv6Result {
		t.Errorf("IPV6 Remote address only (with Port) test failed: Expected %s, got %s", expectedIpv6Result, result)
	}

	// Test ipv6 address without X-FORWARDED-FOR header (Without Port Set Up)
	request.RemoteAddr = "2001:9e8:5221:4201:5221:7dff:fe53:1"
	result = GetIPAddressFromRequest(request)
	if result != expectedIpv6Result {
		t.Errorf("IPV6 Remote address only (with Port) test failed: Expected %s, got %s", expectedIpv6Result, result)
	}
}

func TestForwardedAddress(t *testing.T) {
	const visitor = "198.51.100.7"

	tests := []struct {
		name      string
		peer      string
		forwarded []string
		want      string
	}{
		{"a visitor cannot name another address", visitor + ":4000", []string{"203.0.113.9"}, visitor},
		{"a visitor cannot name a proxy", visitor + ":4000", []string{"203.0.113.9, 127.0.0.1"}, visitor},
		{"proxy on the same machine", "127.0.0.1:4000", []string{visitor}, visitor},
		{"proxy on the same machine over IPv6", "[::1]:4000", []string{visitor}, visitor},
		{"proxy in another container", "172.18.0.3:4000", []string{visitor}, visitor},
		{"proxy on a private IPv6 network", "[fd00::3]:4000", []string{"2001:9e8::7"}, "2001:9e8::7"},
		{"the entry the visitor sent is skipped", "127.0.0.1:4000", []string{"203.0.113.9, " + visitor}, visitor},
		{"no space after the comma", "127.0.0.1:4000", []string{"203.0.113.9," + visitor}, visitor},
		{"several headers", "127.0.0.1:4000", []string{"203.0.113.9", visitor}, visitor},
		{"two proxies", "127.0.0.1:4000", []string{"203.0.113.9, " + visitor + ", 10.0.0.2"}, visitor},
		{"with ports", "127.0.0.1:4000", []string{visitor + ":55, 10.0.0.2:66"}, visitor},
		{"IPv6 with a port", "127.0.0.1:4000", []string{"[2001:9e8::7]:55"}, "2001:9e8::7"},
		{"visitor on the local network", "127.0.0.1:4000", []string{"192.168.1.20"}, "192.168.1.20"},
		{"not an address", "127.0.0.1:4000", []string{"<script>"}, "127.0.0.1"},
		{"nothing before an entry that is not an address counts", "127.0.0.1:4000", []string{"203.0.113.9, unknown, 10.0.0.2"}, "10.0.0.2"},
		{"empty", "127.0.0.1:4000", []string{""}, "127.0.0.1"},
		{"IPv4 written as IPv6", "127.0.0.1:4000", []string{"::ffff:" + visitor}, visitor},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/", nil)
			request.RemoteAddr = test.peer
			for _, value := range test.forwarded {
				request.Header.Add("X-Forwarded-For", value)
			}
			if got := GetIPAddressFromRequest(request); got != test.want {
				t.Errorf("address = %q, want %q", got, test.want)
			}
		})
	}
}

func TestTrustedProxies(t *testing.T) {
	const (
		visitor    = "198.51.100.7"
		proxy      = "203.0.113.20"
		cloudflare = "172.70.1.5"
		relay      = "104.28.10.1" // an address of Cloudflare's that visitors have
	)

	tests := []struct {
		name      string
		setting   string
		peer      string
		forwarded string
		want      string
	}{
		{"an address", proxy, proxy, visitor, visitor},
		{"a range", "2001:db8::/32, 203.0.113.0/24", proxy, visitor, visitor},
		{"mistakes are skipped", "proxy.example.com," + proxy, proxy, visitor, visitor},
		{"other addresses stay untrusted", "203.0.113.21", proxy, visitor, proxy},
		{"private addresses stay trusted", proxy, "10.0.0.2", visitor, visitor},
		{"a named private address replaces the default", "172.18.0.5", "172.17.0.1", visitor, "172.17.0.1"},
		{"the named private address is trusted", "172.18.0.5", "172.18.0.5", visitor, visitor},
		{"loopback stays trusted next to it", "172.18.0.5", "127.0.0.1", visitor, visitor},
		{"none", "none", "127.0.0.1", visitor, "127.0.0.1"},
		{"Cloudflare", "cloudflare", cloudflare, visitor, visitor},
		{"Cloudflare over IPv6", "Cloudflare", "2606:4700::1", visitor, visitor},
		{"Cloudflare in front of nginx", "cloudflare", "127.0.0.1", "203.0.113.9, " + visitor + ", " + cloudflare, visitor},
		{"Cloudflare in front of nginx in a container", "cloudflare, 172.18.0.5", "172.18.0.5", visitor + ", " + cloudflare, visitor},
		{"a visitor with an address of Cloudflare's", "cloudflare", "127.0.0.1", "203.0.113.9, " + relay + ", " + cloudflare, relay},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := parseTrustedProxies(test.setting).clientAddress(net.ParseIP(test.peer), []string{test.forwarded})
			if got.String() != test.want {
				t.Errorf("address = %s, want %s", got, test.want)
			}
		})
	}

	if len(cloudflareRanges) != 22 {
		t.Errorf("%d of Cloudflare's 22 ranges were read", len(cloudflareRanges))
	}
}

func TestWarningsAboutProxies(t *testing.T) {
	const (
		visitor    = "198.51.100.7"
		cloudflare = "172.70.1.5"
	)

	tests := []struct {
		name    string
		setting string
		peer    string
		headers map[string]string
		want    string
	}{
		{"nginx that is not named", "", "127.0.0.1", map[string]string{"X-Forwarded-For": visitor}, "does not name"},
		{"Docker's own address", "", "172.17.0.1", map[string]string{"X-Forwarded-For": visitor}, "does not name"},
		{"nginx that is named", "127.0.0.1", "127.0.0.1", map[string]string{"X-Forwarded-For": visitor}, ""},
		{"a visitor on this machine", "", "127.0.0.1", nil, ""},
		{"a proxy that is not named", "", "203.0.113.20", map[string]string{"X-Forwarded-For": visitor}, "not a trusted proxy"},
		{"Cloudflare in front of nginx", "", "127.0.0.1", map[string]string{"X-Forwarded-For": visitor + ", " + cloudflare, "CF-Connecting-IP": visitor}, `"cloudflare"`},
		{"another network in front of nginx", "", "127.0.0.1", map[string]string{"X-Forwarded-For": visitor + ", 203.0.113.80", "CDN-Loop": "Fastly"}, "content delivery network"},
		{"Cloudflare is named, but not nginx", "cloudflare", "127.0.0.1", map[string]string{"X-Forwarded-For": visitor + ", " + cloudflare, "CF-Connecting-IP": visitor, "CDN-Loop": "cloudflare"}, "does not name"},
		{"Cloudflare and nginx are named", "cloudflare, 127.0.0.1", "127.0.0.1", map[string]string{"X-Forwarded-For": visitor + ", " + cloudflare, "CF-Connecting-IP": visitor, "CDN-Loop": "cloudflare"}, ""},
		{"a tunnel of Cloudflare's", "127.0.0.1", "127.0.0.1", map[string]string{"X-Forwarded-For": visitor, "CF-Connecting-IP": visitor, "CDN-Loop": "cloudflare"}, ""},
		{"no proxy", "none", "203.0.113.20", map[string]string{"X-Forwarded-For": visitor}, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			untrustedProxyWarning, unnamedProxyWarning, hiddenVisitorsWarning = sync.Once{}, sync.Once{}, sync.Once{}
			logged := logtest.NewGlobal()
			request := httptest.NewRequest("GET", "/", nil)
			for name, value := range test.headers {
				request.Header.Set(name, value)
			}

			proxies := parseTrustedProxies(test.setting)
			peer := net.ParseIP(test.peer)
			client := proxies.clientAddress(peer, request.Header.Values("X-Forwarded-For"))
			for range 2 {
				proxies.warnAboutSetup(request, peer, client)
			}

			entries := logged.AllEntries()
			if test.want == "" {
				if len(entries) != 0 {
					t.Errorf("logged %q", entries[0].Message)
				}
				return
			}
			if len(entries) != 1 || !strings.Contains(entries[0].Message, test.want) {
				t.Errorf("%d warnings, want one with %q", len(entries), test.want)
			}
		})
	}
}

func TestRTMPProxies(t *testing.T) {
	for setting, want := range map[string]bool{
		"": false, "none": false, "cloudflare": false, "nonsense, 172.30.99.4": false,
		"172.30.99.3": true, " 172.30.99.0/24 ,fd44::3": true,
	} {
		proxies := parseRTMPProxies(setting)
		if got := proxies.contain(net.ParseIP("172.30.99.3")); got != want {
			t.Errorf("%q: %t", setting, got)
		}
		// Unlike for the web, nobody is a proxy without being named.
		if proxies.contain(net.ParseIP("127.0.0.1")) {
			t.Errorf("%q trusts this machine", setting)
		}
	}
	proxies := parseRTMPProxies("172.30.99.3, fd44::/64")
	for network, want := range map[string]bool{
		"172.30.99.3/32": true, "172.30.0.0/16": true, "172.30.99.4/32": false,
		"fd44::5/128": true, "fd44:0:0:1::/64": false, "203.0.113.0/24": false,
	} {
		if got := proxies.overlap(netip.MustParsePrefix(network)); got != want {
			t.Errorf("%s: %t", network, got)
		}
	}
}
