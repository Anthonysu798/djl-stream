package rtmp

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nareix/joy5/av"
	"github.com/nareix/joy5/format/rtmp"
	log "github.com/sirupsen/logrus"
	"github.com/sirupsen/logrus/hooks/test"

	"github.com/Anthonysu798/djl-stream/models"
)

// testChannel is a channel whose creator is on the air while live has a
// broadcast that has not ended.
type testChannel struct {
	slot *Slot
	live chan *Broadcast
	// inside is how many connections were let in and have not left.
	inside      atomic.Int32
	alreadyLive atomic.Int32
}

// testChannels has a channel for each stream key.
type testChannels struct {
	mu       sync.Mutex
	channels map[string]*testChannel
	refusal  error
}

func (c *testChannels) Admit(streamKey, _ string) (*Slot, func(), error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	channel, ok := c.channels[streamKey]
	if !ok {
		return nil, nil, ErrUnknownStreamKey
	}
	if c.refusal != nil {
		return nil, nil, c.refusal
	}
	channel.inside.Add(1)
	return channel.slot, func() { channel.inside.Add(-1) }, nil
}

func newTestChannel(name string) *testChannel {
	c := &testChannel{live: make(chan *Broadcast, 10)}
	c.slot = NewSlot(SlotDeps{
		Name: name,
		OnConnect: func(b *Broadcast) error {
			go func() { _, _ = io.Copy(io.Discard, b.Video) }()
			c.live <- b
			return nil
		},
		OnBroadcaster: func(models.Broadcaster) {},
		OnRefused: func(reason error) {
			if errors.Is(reason, ErrAlreadyLive) {
				c.alreadyLive.Add(1)
			}
		},
	})
	return c
}

func (c *testChannel) waitForLive(t *testing.T) *Broadcast {
	t.Helper()
	return (&testServer{live: c.live}).waitForLive(t)
}

func newTestServerWithChannels(t *testing.T) (server *testServer, one, two *testChannel, channels *testChannels) {
	t.Helper()
	one, two = newTestChannel("ada"), newTestChannel("ben")
	channels = &testChannels{channels: map[string]*testChannel{"one": one, "two": two}}
	return newTestServer(t, func(s *Service) { s.SetChannels(channels) }), one, two, channels
}

// connect is software that is about to be refused. It sends nothing.
func (s *testServer) connect(streamKey string) {
	if _, conn, err := rtmp.NewClient().Dial("rtmp://"+s.listener.Addr().String()+"/live/"+streamKey, rtmp.PrepareWriting); err == nil {
		_ = conn.Close()
	}
}

func TestEveryStreamKeyLeadsToItsOwnSlot(t *testing.T) {
	s, one, two, _ := newTestServerWithChannels(t)

	s.broadcast(t, "key")
	own := s.waitForLive(t)
	s.broadcast(t, "one")
	first := one.waitForLive(t)
	secondSoftware := s.broadcast(t, "two")
	second := two.waitForLive(t)
	if own.StreamKey != "key" || first.StreamKey != "one" || second.StreamKey != "two" {
		t.Error("a stream went to the wrong place")
	}

	// The end of one leaves the others alone.
	one.slot.Disconnect()
	eventually(t, "one has left", func() bool { return one.inside.Load() == 0 && one.slot.IsIdle() })
	_ = secondSoftware.conn.Close()
	eventually(t, "two has left", func() bool { return two.inside.Load() == 0 && two.slot.IsIdle() })
	if first.EndReason() != EndedByServer || second.EndReason() != ConnectionLost {
		t.Errorf("ended for the reasons %d and %d", first.EndReason(), second.EndReason())
	}
	if own.EndReason() != StillConnected {
		t.Error("the server's own stream has ended too")
	}
}

func TestLogNamesTheChannelAndNotItsKey(t *testing.T) {
	hook := test.NewLocal(log.StandardLogger())
	t.Cleanup(func() { log.StandardLogger().ReplaceHooks(make(log.LevelHooks)) })
	s, one, _, _ := newTestServerWithChannels(t)
	s.broadcast(t, "one")
	if got := one.waitForLive(t).Address; got != "127.0.0.1" {
		t.Errorf("the address is %q", got)
	}
	s.broadcast(t, "key")
	s.waitForLive(t)

	lines := ""
	for _, entry := range hook.AllEntries() {
		lines += entry.Message + "\n"
	}
	for _, want := range []string{"the channel ada connected from 127.0.0.1:", "the channel main connected from 127.0.0.1:"} {
		if !strings.Contains(lines, want) {
			t.Errorf("%q is missing in the log:\n%s", want, lines)
		}
	}
	if strings.Contains(lines, "one") || strings.Contains(lines, "key") {
		t.Errorf("the log has a stream key:\n%s", lines)
	}
}

// The key from the command line replaces the server's own keys, and no others.
func TestTemporaryStreamKeyLeavesChannelsAlone(t *testing.T) {
	s, one, _, _ := newTestServerWithChannels(t)
	s.cfg.TemporaryStreamKey = "temporary"

	s.broadcast(t, "one")
	one.waitForLive(t)
	s.broadcast(t, "temporary")
	s.waitForLive(t)
}

func TestSecondSoftwareOfAChannelIsRefused(t *testing.T) {
	s, one, _, _ := newTestServerWithChannels(t)
	s.broadcast(t, "one")
	first := one.waitForLive(t)

	s.connect("one")
	eventually(t, "the refusal is reported", func() bool { return one.alreadyLive.Load() == 1 })
	eventually(t, "only the first is inside", func() bool { return one.inside.Load() == 1 })
	if first.EndReason() != StillConnected {
		t.Error("the first software was disconnected")
	}
}

func TestHeldChannelTakesNoPlace(t *testing.T) {
	s, one, two, _ := newTestServerWithChannels(t)
	software := s.broadcast(t, "one")
	one.waitForLive(t)
	s.broadcast(t, "two")
	other := two.waitForLive(t)

	one.slot.Hold("one")
	eventually(t, "the held software has left", func() bool { return one.inside.Load() == 0 })
	if one.slot.IsIdle() || !one.slot.IsHeld("one") || !one.slot.IsIgnoring() {
		t.Error("the hold is forgotten")
	}
	if two.slot.IsHeld("one") || other.EndReason() != StillConnected {
		t.Error("another channel is held too")
	}

	// Once the key is good for nothing, the software is sent away.
	one.slot.ReleaseKey("one")
	select {
	case <-software.closed:
	case <-time.After(waitLimit):
		t.Fatal("the software is still connected")
	}
	eventually(t, "nothing is left", one.slot.IsIdle)
}

func TestChannelThatMayNotGoLive(t *testing.T) {
	s, one, _, channels := newTestServerWithChannels(t)
	channels.mu.Lock()
	channels.refusal = errors.New("there is no room")
	channels.mu.Unlock()

	s.connect("one")
	if len(one.live) != 0 {
		t.Error("the channel went live")
	}
	if s.RefusedStreamKey("") != nil {
		t.Error("a good stream key counts as a wrong one")
	}
}

// What the operator sees about wrong keys is about the server's own stream.
func TestChannelsDontHideWrongStreamKeys(t *testing.T) {
	s, one, _, _ := newTestServerWithChannels(t)
	s.connect("wrong")
	eventually(t, "refusal", func() bool { return s.RefusedStreamKey("") != nil })
	s.broadcast(t, "one")
	one.waitForLive(t)
	if s.RefusedStreamKey("") == nil {
		t.Error("a channel that goes live hides the refusal")
	}
}

func TestSoftwareWithoutVideoIsLimitedPerAddress(t *testing.T) {
	s := &Service{}
	var waiting []*inbound
	from := func(address string) *inbound {
		in := newTestInbound(t)
		in.conn = connFrom{Conn: in.conn, address: address}
		return in
	}
	for i := range maxWaitingPerAddress {
		in := from(fmt.Sprintf("2001:db8:1:%x::1", i))
		if !s.awaitVideo(in) {
			t.Fatalf("number %d was refused", i+1)
		}
		waiting = append(waiting, in)
	}
	if s.awaitVideo(from("2001:db8:1:ff::1")) {
		t.Error("there is no limit for one address")
	}
	if !s.awaitVideo(from("2001:db8:2::1")) || !s.awaitVideo(from("192.0.2.1")) {
		t.Error("another address is refused")
	}

	waiting[0].stopWaiting()
	waiting[0].stopWaiting()
	if !s.awaitVideo(from("2001:db8:1::1")) || s.awaitVideo(from("2001:db8:1::1")) {
		t.Error("the first video did not make room for exactly one")
	}
}

// The announcement of video is enough for the server's own stream, and not for a
// channel.
func TestChannelNeedsAPicture(t *testing.T) {
	announced := []av.Packet{{Type: av.H264DecoderConfig}, {Type: av.AACDecoderConfig}}
	for name, test := range map[string]struct {
		packets  []av.Packet
		hasFrame bool
		read     int
	}{
		"a picture":  {append(slices.Clone(announced), frames(av.H264, 5)...), true, 3},
		"no picture": {append(slices.Clone(announced), frames(av.AAC, 50)...), false, 23},
	} {
		in := newTestInbound(t)
		in.needsFrame = true
		in.packets = &recorded{packets: test.packets, err: io.EOF}
		if err := in.readAhead(); err != nil {
			t.Fatal(err)
		}
		if !in.hasVideo || in.hasFrame != test.hasFrame || len(in.ahead) != test.read {
			t.Errorf("%s: a picture %t after %d packets", name, in.hasFrame, len(in.ahead))
		}
	}
}

func TestStoppedSlotKeepsEverybodyOut(t *testing.T) {
	s := newTestChannel("cleo").slot
	in := newInboundWithKey(t, "key")
	in.packets = &recorded{packets: []av.Packet{{Type: av.H264DecoderConfig}}, err: io.EOF}
	s.Stop()
	left := false
	s.serve(in, func() { left = true })
	if !left || !s.IsIdle() {
		t.Error("the connection was let in")
	}
}

func TestStreamKeyOfAPath(t *testing.T) {
	for path, want := range map[string]string{
		"/live/key": "key", "/live/": "", "/live": "", "/other/key": "", "": "", "/live/a/b": "a/b",
	} {
		if got := streamKeyOf(path); got != want {
			t.Errorf("%q: got %q, want %q", path, got, want)
		}
	}
}
