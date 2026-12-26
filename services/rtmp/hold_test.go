package rtmp

import (
	"io"
	"testing"
	"time"

	"github.com/nareix/joy5/av"
	"github.com/nareix/joy5/format/flv/flvio"
	"github.com/nareix/joy5/format/rtmp"
)

func newInboundWithKey(t *testing.T, streamKey string) *inbound {
	t.Helper()
	in := newTestInbound(t)
	in.broadcast.StreamKey = streamKey
	in.lastPacket.Store(time.Now().UnixNano())
	return in
}

// The hold can begin after a connection was accepted and before it is the
// broadcaster.
func TestHeldStreamKeyCanNotBecomeTheBroadcaster(t *testing.T) {
	s := &Service{}
	s.Hold("key")

	_, pipe := io.Pipe()
	if s.claimBroadcast(newInboundWithKey(t, "key"), pipe) {
		t.Fatal("a stream that was just ended starts again")
	}
	if !s.claimBroadcast(newInboundWithKey(t, "other key"), pipe) {
		t.Error("another stream key was refused")
	}
}

func TestScriptDataIsDroppedOnceIgnored(t *testing.T) {
	tag := flvio.Tag{Type: flvio.TAG_AMF0, Data: flvio.FillAMF0ValsMalloc([]any{"onMetaData", flvio.AMFMap{}})}

	t.Run("while on the air before", func(t *testing.T) {
		s, c := &Service{}, &rtmp.Conn{}
		in := newInbound(c, newConn(t), "key")
		described := 0
		in.announce(func(flvio.Tag) { described++ })
		_, pipe := io.Pipe()
		if !s.claimBroadcast(in, pipe) {
			t.Fatal("the broadcaster was refused")
		}
		c.LogTagEvent(true, tag)
		s.Hold("key")
		c.LogTagEvent(true, tag)
		if described != 1 {
			t.Errorf("the broadcaster was described %d times, want once", described)
		}
	})

	t.Run("while never on the air", func(t *testing.T) {
		s, c := &Service{}, &rtmp.Conn{}
		s.Hold("key")
		in := newInbound(c, newConn(t), "key")
		c.LogTagEvent(true, tag)
		if !s.startIgnoring(in) {
			t.Fatal("the connection is not ignored")
		}
		for range 100 {
			c.LogTagEvent(true, tag)
		}
		if len(in.metadata) != 0 {
			t.Errorf("%d tags are kept", len(in.metadata))
		}
	})
}

// sending is a connection that sends until it is told to stop or is lost.
type sending struct{ end chan error }

func (c *sending) ReadPacket() (av.Packet, error) {
	select {
	case err := <-c.end:
		return av.Packet{}, err
	case <-time.After(time.Millisecond):
		return av.Packet{Type: av.H264}, nil
	}
}

// ignoreInBackground returns how to end the connection, and a channel that is
// closed once nothing reads from it anymore.
func (s *Service) ignoreInBackground(t *testing.T) (func(error), <-chan struct{}) {
	t.Helper()
	in := newInboundWithKey(t, "key")
	packets := &sending{end: make(chan error, 1)}
	in.packets = packets
	done := make(chan struct{})
	go func() {
		s.ignore(in)
		close(done)
	}()
	eventually(t, "ignoring", func() bool {
		s.Slot.mu.Lock()
		defer s.Slot.mu.Unlock()
		_, ok := s.ignored[in]
		return ok
	})
	return func(err error) { packets.end <- err }, done
}

func TestHoldLastsUntilAllSoftwareStops(t *testing.T) {
	s := &Service{}
	s.Hold("key")
	endFirst, firstDone := s.ignoreInBackground(t)
	endSecond, secondDone := s.ignoreInBackground(t)

	endFirst(errEndedBySoftware)
	<-firstDone
	if !s.isHeld("key") || !s.IsIgnoring() {
		t.Error("the stream can come back although other software still sends with its key")
	}

	endSecond(errEndedBySoftware)
	<-secondDone
	if s.isHeld("key") || s.IsIgnoring() {
		t.Error("still on hold although all software has stopped")
	}
}

// Software that lost its network has a dead connection next to the new one.
func TestDeadConnectionDoesNotKeepTheHold(t *testing.T) {
	s := &Service{}
	s.Hold("key")
	dead := newInboundWithKey(t, "key")
	if !s.startIgnoring(dead) {
		t.Fatal("not ignored")
	}
	dead.lastPacket.Store(time.Now().Add(-takeOverSilence).UnixNano())
	end, done := s.ignoreInBackground(t)

	end(errEndedBySoftware)
	<-done
	if s.isHeld("key") {
		t.Error("a dead connection keeps the streamer from starting again")
	}
	if s.IsIgnoring() {
		t.Error("a dead connection counts as software that is still sending")
	}
}

// The software stops while its last packets are still on their way to the
// transcoder, before the connection is ignored.
func TestStopRightAfterTheHoldBegins(t *testing.T) {
	s := &Service{}
	in := newInboundWithKey(t, "key")
	_, pipe := io.Pipe()
	if !s.claimBroadcast(in, pipe) {
		t.Fatal("the broadcaster was refused")
	}
	s.Hold("key")
	in.packets = &recorded{err: errEndedBySoftware}
	forwardPackets(in, in.conn, io.Discard, nil)

	in.packets = &recorded{err: io.EOF}
	s.ignore(in)
	if s.isHeld("key") {
		t.Error("the stop was missed, so the streamer can't start again")
	}
}
