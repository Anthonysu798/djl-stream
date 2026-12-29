package rtmp

import (
	"fmt"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/sirupsen/logrus/hooks/test"
)

type connFrom struct {
	net.Conn
	address string
}

func (c connFrom) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP(c.address), Port: 50000}
}

// Scanners try keys at every open port, for hours and from many addresses.
func TestStrangersWithWrongStreamKeys(t *testing.T) {
	hook := test.NewLocal(log.StandardLogger())
	t.Cleanup(func() { log.StandardLogger().ReplaceHooks(make(log.LevelHooks)) })
	s := &Service{}

	s.refuse(connFrom{address: "192.0.2.1"}, ErrNoVideo)
	hook.Reset()
	for i := range 1000 {
		s.refuseStreamKey(connFrom{address: fmt.Sprintf("198.51.%d.%d", i/200, i%200)})
	}
	// The clock of Windows stands still for a moment at a time.
	time.Sleep(20 * time.Millisecond)
	s.refuseStreamKey(connFrom{address: "192.0.2.1"})
	time.Sleep(20 * time.Millisecond)
	s.refuseStreamKey(connFrom{address: "198.51.100.7"})

	if video := s.RefusedVideo(); video == nil || video.Address != "192.0.2.1" {
		t.Error("strangers hide a refused broadcast of somebody with a stream key")
	}
	if n := len(s.refusals.streamKeys); n > maxRefusedAddresses {
		t.Errorf("%d addresses are kept", n)
	}
	// Connections of other tests can still be ending, which is in the log too.
	lines := slices.DeleteFunc(hook.AllEntries(), func(line *log.Entry) bool { return !strings.HasPrefix(line.Message, "Refused ") })
	if len(lines) != 1 || lines[0].Level != log.InfoLevel {
		t.Errorf("%d lines in the log about this, want one that is no warning: %v", len(lines), lines)
	}
	if r := s.RefusedStreamKey("192.0.2.1"); r.Address != "192.0.2.1" {
		t.Errorf("the streamer's own attempt is hidden by one from %s", r.Address)
	}
	if r := s.RefusedStreamKey("203.0.113.1"); r.Address != "198.51.100.7" {
		t.Errorf("the last attempt came from %s", r.Address)
	}

	for address := range s.refusals.streamKeys {
		s.refusals.streamKeys[address] = time.Now().Add(-refusalMemory)
	}
	if s.RefusedStreamKey("192.0.2.1") != nil {
		t.Error("an attempt long ago is still mentioned")
	}
}
