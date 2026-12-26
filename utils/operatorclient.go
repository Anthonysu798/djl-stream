package utils

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"syscall"
	"time"
)

// ErrLinkLocal is why an operator's client refuses to connect.
var ErrLinkLocal = errors.New("it is a link-local address")

// GetOperatorHTTPClient returns a client for addresses that the operator entered,
// such as those of webhooks. They can be on the operator's own network, but not
// where cloud servers hand out credentials. A redirect to another host is not
// followed: the operator chose the first one only, and whoever runs it must not
// choose what this server calls next.
func GetOperatorHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second, Control: refuseLinkLocal}
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:               http.ProxyFromEnvironment,
			DialContext:         dialer.DialContext,
			ForceAttemptHTTP2:   true,
			TLSHandshakeTimeout: 10 * time.Second,
			// Each client is used once.
			DisableKeepAlives: true,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 || !strings.EqualFold(req.URL.Hostname(), via[0].URL.Hostname()) {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
}

// refuseLinkLocal looks at the address that a name was resolved to.
func refuseLinkLocal(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	host, _, _ = strings.Cut(host, "%")
	ip := net.ParseIP(host)
	if ip == nil || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.Equal(net.ParseIP("fd00:ec2::254")) {
		return fmt.Errorf("refusing to connect to %s: %w", host, ErrLinkLocal)
	}
	return nil
}
