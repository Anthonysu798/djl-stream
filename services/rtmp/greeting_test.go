package rtmp

import (
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nareix/joy5/format/flv/flvio"
	"github.com/nareix/joy5/format/rtmp"
)

// stranger is a connection that remembers whether it was closed.
type stranger struct {
	addressed
	closed *atomic.Bool
}

func (s stranger) Close() error {
	s.closed.Store(true)
	return nil
}

func newStranger(address string) stranger {
	return stranger{addressed: addressed{address: address + ":1"}, closed: &atomic.Bool{}}
}

func TestWhoMakesRoom(t *testing.T) {
	s := &Service{maxGreetings: 20}
	come := func(address string) (stranger, *greeting, func()) {
		conn := newStranger(address)
		g, leave := s.greet(conn, networkOf(conn))
		return conn, g, leave
	}

	// One address has its own limit, and whoever got further there stays.
	first, busy, _ := come("203.0.113.7")
	s.advance(busy, stepFirstHalf)
	second, mute, _ := come("203.0.113.7")
	for _, g := range []*greeting{busy, mute} {
		g.steppedAt = g.steppedAt.Add(-2 * firstWord)
	}
	for range maxGreetingsPerAddress - 1 {
		come("203.0.113.7")
	}
	if first.closed.Load() || !second.closed.Load() || s.greetingsOf["203.0.113.7"] != maxGreetingsPerAddress {
		t.Errorf("the first is closed: %v, the second: %v, there are %v", first.closed.Load(), second.closed.Load(), s.greetingsOf)
	}

	// When all places are taken, it is one of the address with the most.
	creator, _, _ := come("198.51.100.1")
	for i := range 30 {
		come(fmt.Sprintf("192.0.2.%d", 1+i%3))
		if len(s.greetings) > 20 {
			t.Fatalf("there are %d", len(s.greetings))
		}
	}
	if creator.closed.Load() {
		t.Error("the only one of an address had to go")
	}

	// All from as many addresses: who does not get further goes first, and then who
	// said nothing.
	s = &Service{maxGreetings: 3}
	stuck, late, _ := come("192.0.2.1")
	s.advance(late, stepCommand)
	late.steppedAt = late.steppedAt.Add(-2 * stepUsual)
	silent, mute, _ := come("192.0.2.2")
	quick, g, leave := come("192.0.2.3")
	s.advance(g, stepFirstHalf)
	mute.steppedAt = mute.steppedAt.Add(-2 * firstWord)
	g.steppedAt = mute.steppedAt.Add(-firstWord / 2)
	come("192.0.2.4")
	if !stuck.closed.Load() || silent.closed.Load() || quick.closed.Load() {
		t.Error("somebody else than the stuck one had to go")
	}
	come("192.0.2.5")
	if !silent.closed.Load() || quick.closed.Load() {
		t.Error("somebody else than the silent one had to go")
	}

	leave()
	leave()
	if len(s.greetings) != 2 || s.greetingsOf["192.0.2.3"] != 0 {
		t.Errorf("there are %v", s.greetingsOf)
	}
}

func TestSilenceEndsSoon(t *testing.T) {
	t.Parallel()
	s := newTestServer(t)
	address := s.listener.Addr().String()
	slow := startSlowLine(t, address, 600*time.Millisecond)
	silent, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	started := time.Now()

	// A creator on a very slow line takes as long as the silent one has in all, but
	// goes on all the time.
	broadcastTo(t, slow, "key")
	s.waitForLive(t)

	expectClosed(t, "a silent connection", silent)
	if took := time.Since(started); took < stepLimit-time.Second || took > stepLimit+5*time.Second {
		t.Errorf("a silent connection is closed after %v", took)
	}
}

// startSlowLine passes connections on, and everything arrives late.
func startSlowLine(t *testing.T, target string, delay time.Duration) string {
	t.Helper()
	return listen(t, func(from net.Conn) {
		to, err := net.Dial("tcp", target)
		if err != nil {
			_ = from.Close()
			return
		}
		go late(to, from, delay)
		go late(from, to, delay)
	})
}

func late(to, from net.Conn, delay time.Duration) {
	type part struct {
		data []byte
		at   time.Time
	}
	parts := make(chan part, 10_000)
	go func() {
		for p := range parts {
			time.Sleep(time.Until(p.at))
			if _, err := to.Write(p.data); err != nil {
				_ = from.Close()
			}
		}
		_ = to.Close()
	}()
	for {
		data := make([]byte, 4096)
		n, err := from.Read(data)
		if n > 0 {
			parts <- part{data: data[:n], at: time.Now().Add(delay)}
		}
		if err != nil {
			close(parts)
			return
		}
	}
}

func listen(t *testing.T, handle func(net.Conn)) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			handle(conn)
		}
	}()
	return listener.Addr().String()
}

// A crowd from more addresses than there are places connects again as soon as it is
// thrown out. Some say nothing, some greet as software does and then stop.
func TestCreatorGetsThroughACrowd(t *testing.T) {
	const places, crowd = 300, 400
	hello := make([]byte, handshakeBytes)
	hello[0] = 3
	connect := session([]message{{id: 3, kind: messageCommandAMF0, body: command("connect", 1, flvio.AMFMap{{K: "app", V: "live"}})}}, defaultChunkSize, true)

	for name, says := range map[string]func(i int) []byte{
		"silent": func(int) []byte { return nil },
		"polite": func(int) []byte { return append(append([]byte{}, hello...), connect...) },
		"mixed": func(i int) []byte {
			return [][]byte{nil, hello[:1], hello, append(append([]byte{}, hello...), connect...)}[i%4]
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newTestServer(t, func(s *Service) {
				s.isProxy = net.IP.IsLoopback
				s.maxGreetings = places
			})
			target := s.listener.Addr().String()

			stop := make(chan struct{})
			var attackers sync.WaitGroup
			var connections atomic.Int64
			defer func() { close(stop); attackers.Wait() }()
			for i := range crowd {
				attackers.Go(func() {
					for {
						// What a connection takes over the internet.
						select {
						case <-stop:
							return
						case <-time.After(50 * time.Millisecond):
						}
						conn, err := net.Dial("tcp", target)
						if err != nil {
							continue
						}
						connections.Add(1)
						over := make(chan struct{})
						go func() {
							select {
							case <-stop:
							case <-over:
							}
							_ = conn.Close()
						}()
						_, _ = fmt.Fprintf(conn, "PROXY TCP4 11.%d.%d.1 172.30.99.3 1 1936\r\n", 1+i/250, i%250)
						_, _ = conn.Write(says(i))
						_, _ = io.Copy(io.Discard, conn)
						close(over)
					}
				})
			}
			eventually(t, "the crowd is there", func() bool {
				s.mu.Lock()
				defer s.mu.Unlock()
				return len(s.greetings) >= places && connections.Load() > crowd+places
			})

			line := startSlowLine(t, startProxy(t, target, "PROXY TCP4 203.0.113.7 172.30.99.3 51234 1936\r\n"), 30*time.Millisecond)
			tries := 0
			eventually(t, "the creator is live", func() bool {
				tries++
				_, conn, err := rtmp.NewClient().Dial("rtmp://"+line+"/live/key", rtmp.PrepareWriting)
				if err != nil {
					return false
				}
				_ = conn.Close()
				return true
			})
			if tries > 3 {
				t.Errorf("it took %d tries", tries)
			}
			t.Logf("%d tries, against %d connections", tries, connections.Load())
		})
	}
}
