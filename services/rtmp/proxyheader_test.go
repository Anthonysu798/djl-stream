package rtmp

import (
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestParseProxyHeader(t *testing.T) {
	for line, want := range map[string]string{
		"PROXY TCP4 203.0.113.7 172.30.99.3 51234 1936\r\n":       "203.0.113.7:51234",
		"PROXY TCP6 2001:db8::7 fd44:4a4c:5354::3 51234 1936\r\n": "[2001:db8::7]:51234",
		"PROXY TCP6 ::ffff:203.0.113.7 ::1 1 65535\r\n":           "203.0.113.7:1",
		"PROXY TCP4 203.0.113.7 172.30.99.3 0 0\r\n":              "203.0.113.7:0",
	} {
		if got, err := parseProxyHeader(line); err != nil || got.String() != want {
			t.Errorf("%q is from %v, %v, not %s", line, got, err, want)
		}
	}
	for _, line := range []string{
		"", "\r\n", "PROXY\r\n", "PROXY \r\n", "PROXY UNKNOWN\r\n",
		"PROXY UNKNOWN 203.0.113.7 172.30.99.3 1 2\r\n",
		"PROXY TCP4 203.0.113.7 172.30.99.3 1 2\n",
		"PROXY TCP4 203.0.113.7 172.30.99.3 1 2",
		"PROXY TCP4 203.0.113.7 172.30.99.3 1\r\n",
		"PROXY TCP4 203.0.113.7 172.30.99.3 1 2 3\r\n",
		"PROXY  TCP4 203.0.113.7 172.30.99.3 1 2\r\n",
		"proxy TCP4 203.0.113.7 172.30.99.3 1 2\r\n",
		"PROXY tcp4 203.0.113.7 172.30.99.3 1 2\r\n",
		"PROXY TCP4 2001:db8::7 2001:db8::8 1 2\r\n",
		"PROXY TCP6 203.0.113.7 172.30.99.3 1 2\r\n",
		"PROXY TCP4 203.0.113.256 172.30.99.3 1 2\r\n",
		"PROXY TCP4 203.0.113.7 nonsense 1 2\r\n",
		"PROXY TCP4 0.0.0.0 172.30.99.3 1 2\r\n",
		"PROXY TCP4 224.0.0.1 172.30.99.3 1 2\r\n",
		"PROXY TCP6 fe80::1%eth0 ::1 1 2\r\n",
		"PROXY TCP4 203.0.113.7 172.30.99.3 65536 2\r\n",
		"PROXY TCP4 203.0.113.7 172.30.99.3 -1 2\r\n",
		"PROXY TCP4 203.0.113.7 172.30.99.3 +1 2\r\n",
		"PROXY TCP4 203.0.113.7 172.30.99.3 01 2\r\n",
		"PROXY TCP4 203.0.113.7 172.30.99.3 1 \r\n",
		"PROXY TCP4 203.0.113.7\r 172.30.99.3 1 2\r\n",
	} {
		if got, err := parseProxyHeader(line); !errors.Is(err, errProxyHeader) || got != nil {
			t.Errorf("%q is from %v, %v", line, got, err)
		}
	}
}

// With a clock of its own, a busy machine makes no difference.
func TestThroughProxy(t *testing.T) { synctest.Test(t, testThroughProxy) }

func testThroughProxy(t *testing.T) {
	const header = "PROXY TCP4 203.0.113.7 172.30.99.3 51234 1936\r\n"
	try := func(sent string, thenClose bool) (net.Conn, time.Duration, error) {
		server, proxy := net.Pipe()
		t.Cleanup(func() { _, _ = server.Close(), proxy.Close() })
		go func() {
			_, _ = io.WriteString(proxy, sent)
			if thenClose {
				_ = proxy.Close()
			}
		}()
		start := time.Now()
		conn, err := throughProxy(server)
		return conn, time.Since(start), err
	}

	conn, _, err := try(header+"the rest", true)
	if err != nil || hostOf(conn) != "203.0.113.7" {
		t.Fatalf("%v, %v", conn, err)
	}
	if rest, err := io.ReadAll(conn); string(rest) != "the rest" || err != nil {
		t.Errorf("the rest is %q, %v", rest, err)
	}

	// These end at once and not with the time.
	for what, sent := range map[string]string{
		"RTMP":            "\x03" + strings.Repeat("\x00", 1536),
		"version 2":       "\r\n\r\n\x00\r\nQUIT\n\x21\x11\x00\x0c",
		"another command": "PROXZ TCP4",
		"without an end":  "PROXY TCP4 " + strings.Repeat("1", 5000),
	} {
		if _, took, err := try(sent, false); !errors.Is(err, errProxyHeader) || took != 0 {
			t.Errorf("%s: %v after %v", what, err, took)
		}
	}
	if _, _, err := try(header[:20], true); !errors.Is(err, errProxyHeader) || !errors.Is(err, io.EOF) {
		t.Errorf("half a line: %v", err)
	}
	if _, took, err := try("", false); !errors.Is(err, errProxyHeader) || took != proxyHeaderLimit {
		t.Errorf("nothing: %v after %v", err, took)
	}
}

// startProxy passes connections on to a server, after a header.
func startProxy(t *testing.T, target, header string) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			from, err := listener.Accept()
			if err != nil {
				return
			}
			to, err := net.Dial("tcp", target)
			if err != nil {
				_ = from.Close()
				continue
			}
			_, _ = io.WriteString(to, header)
			go func() { _, _ = io.Copy(to, from); _ = to.Close() }()
			go func() { _, _ = io.Copy(from, to); _ = from.Close() }()
		}
	}()
	return listener.Addr().String()
}

// expectClosed is for a connection that the server ends by itself.
func expectClosed(t *testing.T, what string, conn net.Conn) {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(waitLimit))
	_, err := io.Copy(io.Discard, conn)
	if timeout, ok := errors.AsType[net.Error](err); ok && timeout.Timeout() {
		t.Errorf("%s: still connected", what)
	}
}

func TestStreamThroughAProxy(t *testing.T) {
	const header = "PROXY TCP4 203.0.113.7 172.30.99.3 51234 1936\r\n"
	s := newTestServer(t, func(s *Service) { s.isProxy = net.IP.IsLoopback })
	target := s.listener.Addr().String()

	broadcastTo(t, startProxy(t, target, header), "key")
	if got := s.waitForLive(t).Address; got != "203.0.113.7" {
		t.Errorf("the stream is from %q", got)
	}

	// The proxy itself, without a word about whom it is for.
	conn, err := net.Dial("tcp", target)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, _ = conn.Write(make([]byte, handshakeBytes))
	expectClosed(t, "a proxy without a header", conn)

	eventually(t, "nobody is left to greet", func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.greetings == 0
	})
}

func TestHeaderOfAStrangerIsNotBelieved(t *testing.T) {
	const forged = "PROXY TCP4 203.0.113.7 172.30.99.3 51234 1936\r\n"
	for name, isProxy := range map[string]func(net.IP) bool{
		"no proxies":      nil,
		"another address": func(ip net.IP) bool { return ip.Equal(net.IPv4(172, 30, 99, 3)) },
	} {
		s := newTestServer(t, func(s *Service) { s.isProxy = isProxy })
		conn, err := net.Dial("tcp", s.listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		_, _ = io.WriteString(conn, forged)
		_, _ = conn.Write(make([]byte, handshakeBytes))
		expectClosed(t, name, conn)
		if len(s.live) != 0 {
			t.Errorf("%s: a stream went live", name)
		}
		// Without the line it is as before.
		s.broadcast(t, "key")
		if got := s.waitForLive(t).Address; got != "127.0.0.1" {
			t.Errorf("%s: the stream is from %q", name, got)
		}
	}
}

// The limits are for who is behind the proxy, not for the proxy.
func TestLimitsBehindAProxy(t *testing.T) {
	s := &Service{isProxy: func(ip net.IP) bool { return ip.Equal(net.IPv4(172, 30, 99, 3)) }}
	connect := func(client string) bool {
		server, proxy := net.Pipe()
		t.Cleanup(func() { _, _ = server.Close(), proxy.Close() })
		go func() { _, _ = io.WriteString(proxy, "PROXY TCP4 "+client+" 172.30.99.3 1 1936\r\n") }()
		_, _, ok := s.identify(proxiedConn{Conn: server, client: &net.TCPAddr{IP: net.IPv4(172, 30, 99, 3), Port: 1}})
		return ok
	}
	for range maxGreetingsPerAddress {
		if !connect("203.0.113.7") {
			t.Fatal("refused too early")
		}
	}
	if connect("203.0.113.7") {
		t.Error("one address has no limit")
	}
	if !connect("203.0.113.8") {
		t.Error("somebody else is refused as well")
	}
	if s.greetings != maxGreetingsPerAddress+1 {
		t.Errorf("%d are counted", s.greetings)
	}
}
