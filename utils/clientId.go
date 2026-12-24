package utils

import (
	"crypto/md5" //nolint
	"encoding/hex"
	"net/http"
)

// GenerateClientIDFromRequest generates a client id from the provided request.
func GenerateClientIDFromRequest(req *http.Request) string {
	ipAddress := GetIPAddressFromRequest(req)
	clientID := ipAddress + req.UserAgent()

	// Create a MD5 hash of this ip + useragent
	b := md5.Sum([]byte(clientID)) // nolint
	return hex.EncodeToString(b[:])
}

// GetIPAddressFromRequest returns the IP address a request came from. Behind a
// proxy that is the visitor's address, not the proxy's.
func GetIPAddressFromRequest(req *http.Request) string {
	peer := parseAddress(req.RemoteAddr)
	if peer == nil {
		return ""
	}
	forwarded := req.Header.Values("X-Forwarded-For")
	proxies := configuredProxies()
	if len(forwarded) > 0 && !proxies.none && !proxies.trusts(peer) {
		warnUntrustedProxy(peer)
	}
	return proxies.clientAddress(peer, forwarded).String()
}
