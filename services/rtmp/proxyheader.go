package rtmp

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

// A proxy for TCP can't add an address the way that one for HTTP does. It sends a
// line before everything else that says whom the connection is for, which is known
// as the PROXY protocol, version 1:
//
//	PROXY TCP4 203.0.113.7 172.30.99.3 51234 1936
//
// Only the proxies that the operator named are asked for it, and always. From
// anybody else the line is not RTMP, and the connection ends.

const (
	proxyHeaderStart = "PROXY "
	// maxProxyHeader is the longest line there can be, with its end.
	maxProxyHeader = 107
	// proxyHeaderLimit is how long a proxy has for it. It knows the line when it
	// connects.
	proxyHeaderLimit = 3 * time.Second
)

var errProxyHeader = errors.New("the proxy did not say whom the connection is for")

// proxiedConn is a connection that a proxy made for somebody.
type proxiedConn struct {
	net.Conn
	client net.Addr
}

// RemoteAddr returns the address of who is behind the proxy.
func (c proxiedConn) RemoteAddr() net.Addr { return c.client }

// throughProxy reads whom a proxy connects for. It takes nothing of what follows
// from the connection.
func throughProxy(nc net.Conn) (net.Conn, error) {
	if err := nc.SetReadDeadline(time.Now().Add(proxyHeaderLimit)); err != nil {
		return nil, err
	}
	line := make([]byte, 0, maxProxyHeader)
	// One byte at a time, because what comes after the line is not for us.
	for next := make([]byte, 1); ; {
		if _, err := io.ReadFull(nc, next); err != nil {
			return nil, fmt.Errorf("%w: %w", errProxyHeader, err)
		}
		line = append(line, next[0])
		if len(line) <= len(proxyHeaderStart) && next[0] != proxyHeaderStart[len(line)-1] {
			return nil, errProxyHeader
		}
		if next[0] == '\n' {
			break
		}
		if len(line) == maxProxyHeader {
			return nil, errProxyHeader
		}
	}
	client, err := parseProxyHeader(string(line))
	if err != nil {
		return nil, err
	}
	return proxiedConn{Conn: nc, client: client}, nc.SetReadDeadline(time.Time{})
}

// parseProxyHeader returns who a line is about. There are lines that say that this
// is not known, but then nobody could be told apart, so they are refused too.
func parseProxyHeader(line string) (net.Addr, error) {
	line, isWhole := strings.CutSuffix(line, "\r\n")
	fields := strings.Split(line, " ")
	if !isWhole || len(fields) != 6 || fields[0]+" " != proxyHeaderStart {
		return nil, errProxyHeader
	}
	source, isSource := parseProxyAddress(fields[1], fields[2])
	_, isDestination := parseProxyAddress(fields[1], fields[3])
	sourcePort, isSourcePort := parseProxyPort(fields[4])
	_, isDestinationPort := parseProxyPort(fields[5])
	if !isSource || !isDestination || !isSourcePort || !isDestinationPort {
		return nil, errProxyHeader
	}
	return net.TCPAddrFromAddrPort(netip.AddrPortFrom(source.Unmap(), sourcePort)), nil
}

func parseProxyAddress(family, text string) (netip.Addr, bool) {
	address, err := netip.ParseAddr(text)
	if err != nil || address.Zone() != "" || address.IsUnspecified() || address.IsMulticast() {
		return netip.Addr{}, false
	}
	return address, (family == "TCP4" && address.Is4()) || (family == "TCP6" && address.Is6())
}

func parseProxyPort(text string) (uint16, bool) {
	port, err := strconv.ParseUint(text, 10, 16)
	// Without signs and zeros in front, which the parser takes or a proxy never sends.
	return uint16(port), err == nil && strconv.FormatUint(port, 10) == text
}
