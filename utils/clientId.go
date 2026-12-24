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
	proxies := configuredProxies()
	client := proxies.clientAddress(peer, req.Header.Values(forwardedForHeader))
	proxies.warnAboutSetup(req, peer, client)
	return client.String()
}
