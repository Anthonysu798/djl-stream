package utils

import (
	"net"
	"net/http/httptest"
	"testing"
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
		visitor = "198.51.100.7"
		proxy   = "203.0.113.20"
	)

	tests := []struct {
		name    string
		setting string
		peer    string
		want    string
	}{
		{"an address", proxy, proxy, visitor},
		{"a range", "2001:db8::/32, 203.0.113.0/24", proxy, visitor},
		{"mistakes are skipped", "proxy.example.com," + proxy, proxy, visitor},
		{"other addresses stay untrusted", "203.0.113.21", proxy, proxy},
		{"private addresses stay trusted", proxy, "10.0.0.2", visitor},
		{"none", "none", "127.0.0.1", "127.0.0.1"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := parseTrustedProxies(test.setting).clientAddress(net.ParseIP(test.peer), []string{visitor})
			if got.String() != test.want {
				t.Errorf("address = %s, want %s", got, test.want)
			}
		})
	}
}
