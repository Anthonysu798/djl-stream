package rtmp

import (
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nareix/joy5/av"

	"github.com/Anthonysu798/djl-stream/models"
)

func newTestInbound(t *testing.T) *inbound {
	t.Helper()
	return &inbound{conn: newConn(t)}
}

func newConn(t *testing.T) net.Conn {
	t.Helper()
	conn, peer := net.Pipe()
	t.Cleanup(func() {
		_ = conn.Close()
		_ = peer.Close()
	})
	return conn
}

func TestOnlyOneBroadcasterAtATime(t *testing.T) {
	s := &Service{}

	var accepted atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		conn := newTestInbound(t)
		_, pipe := io.Pipe()
		wg.Go(func() {
			if s.claimBroadcast(conn, pipe) {
				accepted.Add(1)
			}
		})
	}
	wg.Wait()

	if accepted.Load() != 1 {
		t.Errorf("%d broadcasters were accepted, want 1", accepted.Load())
	}
}

func TestOldConnectionDoesNotDisconnectNewOne(t *testing.T) {
	s := &Service{}
	oldConn, newerConn := newTestInbound(t), newTestInbound(t)

	_, oldPipe := io.Pipe()
	if !s.claimBroadcast(oldConn, oldPipe) {
		t.Fatal("the first broadcaster was refused")
	}
	s.Disconnect()

	_, newPipe := io.Pipe()
	if !s.claimBroadcast(newerConn, newPipe) {
		t.Fatal("the second broadcaster was refused after the first disconnected")
	}
	s.handleDisconnect(oldConn)
	if s.broadcaster != newerConn {
		t.Fatal("the end of the old connection disconnected the new one")
	}

	s.Disconnect()
	if s.broadcaster != nil {
		t.Error("the broadcaster is still connected")
	}
	if _, err := newPipe.Write([]byte("video")); err != io.ErrClosedPipe {
		t.Errorf("writing to the transcoder = %v, want %v", err, io.ErrClosedPipe)
	}
}

// brokenConnection fails every read with an error that is neither the end of
// the stream nor a timeout, like a connection that was reset.
type brokenConnection struct{ reads int }

func (c *brokenConnection) ReadPacket() (av.Packet, error) {
	c.reads++
	return av.Packet{}, io.ErrUnexpectedEOF
}

func TestReadErrorEndsTheStream(t *testing.T) {
	c := &brokenConnection{}
	done := make(chan struct{})
	go func() {
		forwardPackets(c, newConn(t), io.Discard, nil)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("the stream goes on after its connection broke")
	}
	if c.reads != 1 {
		t.Errorf("read %d times from a broken connection, want 1", c.reads)
	}
}

// threePackets is a connection that ends after three packets.
type threePackets struct{ reads int }

func (c *threePackets) ReadPacket() (av.Packet, error) {
	c.reads++
	if c.reads > 3 {
		return av.Packet{}, io.EOF
	}
	return av.Packet{Type: av.H264, Data: []byte{byte(c.reads)}}, nil
}

func TestPacketsAreHandedOnAfterTheTranscoder(t *testing.T) {
	var got []byte
	onPacket := func(packet av.Packet) { got = append(got, packet.Data...) }
	forwardPackets(&threePackets{}, newConn(t), io.Discard, onPacket)
	if string(got) != "\x01\x02\x03" {
		t.Errorf("got %x", got)
	}

	// Once the stream was ended there is nothing more to record.
	got = nil
	reader, writer := io.Pipe()
	_ = reader.Close()
	forwardPackets(&threePackets{}, newConn(t), writer, onPacket)
	if len(got) > 0 {
		t.Errorf("got %x after the end", got)
	}
}

type listenerConfig struct{ models.EngineConfig }

func (listenerConfig) GetRTMPBindAddress() string { return "127.0.0.1" }
func (listenerConfig) GetRTMPPortNumber() int     { return 0 }

func TestStopEndsTheAcceptLoop(t *testing.T) {
	s := New(Deps{ConfigRepository: listenerConfig{}})
	done := make(chan struct{})
	go func() {
		s.Start(nil, nil)
		close(done)
	}()
	s.Stop()

	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("still accepting connections after Stop")
	}
	if s.claimBroadcast(newTestInbound(t), nil) {
		t.Error("a broadcaster was accepted after Stop")
	}
}
