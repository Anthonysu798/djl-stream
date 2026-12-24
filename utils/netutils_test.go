package utils

import (
	"context"
	"errors"
	"net"
	"testing"
)

func TestIPAddressInternal(t *testing.T) {
	tests := []struct {
		address  string
		internal bool
	}{
		{address: "0.0.0.0", internal: true},
		{address: "10.0.0.1", internal: true},
		{address: "100.64.0.1", internal: true},
		{address: "127.0.0.1", internal: true},
		{address: "169.254.169.254", internal: true},
		{address: "192.168.1.1", internal: true},
		{address: "198.18.0.1", internal: true},
		{address: "224.0.0.1", internal: true},
		{address: "::", internal: true},
		{address: "::1", internal: true},
		{address: "64:ff9b::a00:1", internal: true},      // NAT64-embedded 10.0.0.1
		{address: "64:ff9b::7f00:1", internal: true},     // NAT64-embedded 127.0.0.1
		{address: "64:ff9b::5db8:d822", internal: false}, // NAT64-embedded 93.184.216.34
		{address: "64:ff9b:1::1", internal: true},        // local-use NAT64 stays blocked
		{address: "2002:a00:1::", internal: true},
		{address: "fe80::1", internal: true},
		{address: "93.184.216.34", internal: false},
		{address: "2606:2800:220:1:248:1893:25c8:1946", internal: false},
	}

	for _, test := range tests {
		t.Run(test.address, func(t *testing.T) {
			got := isIPAddressInternal(net.ParseIP(test.address))
			if got != test.internal {
				t.Fatalf("isIPAddressInternal(%s) = %v, want %v", test.address, got, test.internal)
			}
		})
	}
}

func TestIsHostnameInternalFailsClosed(t *testing.T) {
	if !isHostnameInternal("does-not-exist.invalid", false) {
		t.Fatal("unresolvable hostname should be rejected")
	}
}

func TestPublicIPAddressesFiltersNonPublic(t *testing.T) {
	public := publicIPAddresses([]net.IPAddr{
		{IP: net.ParseIP("93.184.216.34")},
		{IP: net.ParseIP("10.0.0.1")},
		{IP: net.ParseIP("fe80::1")},
	})
	if len(public) != 1 || public[0].IP.String() != "93.184.216.34" {
		t.Fatalf("publicIPAddresses returned %v, want only 93.184.216.34", public)
	}
}

func TestCheckPublicHost(t *testing.T) {
	for host, public := range map[string]bool{
		"1.1.1.1": true, "2606:4700::1111": true,
		"127.0.0.1": false, "10.0.0.1": false, "::1": false, "::ffff:10.0.0.1": false, "localhost": false,
	} {
		if err := CheckPublicHost(context.Background(), host); (err == nil) != public {
			t.Errorf("%s: %v, want public = %v", host, err, public)
		} else if err != nil && !errors.Is(err, ErrNotPublic) {
			t.Errorf("%s: %v is not ErrNotPublic", host, err)
		}
	}
}
