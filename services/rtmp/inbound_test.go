package rtmp

import (
	"io"
	"net"
	"testing"
	"time"

	"github.com/nareix/joy5/av"
	"github.com/nareix/joy5/format/flv/flvio"
	"github.com/nareix/joy5/format/rtmp"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
)

const waitLimit = 20 * time.Second

// recorded hands out packets, and then err.
type recorded struct {
	packets []av.Packet
	err     error
}

func (r *recorded) ReadPacket() (av.Packet, error) {
	if len(r.packets) == 0 {
		return av.Packet{}, r.err
	}
	pkt := r.packets[0]
	r.packets = r.packets[1:]
	return pkt, nil
}

func frames(packetType int, count int) []av.Packet {
	packets := make([]av.Packet, count)
	for i := range packets {
		packets[i] = av.Packet{Type: packetType, Time: time.Duration(i) * 100 * time.Millisecond}
	}
	return packets
}

func TestReadAhead(t *testing.T) {
	video := append([]av.Packet{{Type: av.Metadata}, {Type: av.H264DecoderConfig}}, frames(av.H264, 100)...)
	audio := append([]av.Packet{{Type: av.AACDecoderConfig}}, frames(av.AAC, 100)...)

	tests := map[string]struct {
		packets            []av.Packet
		hasVideo, hasAudio bool
		read               int
	}{
		"video and audio": {append(append([]av.Packet{}, audio[0]), video...), true, true, 3},
		"no audio":        {video, true, false, 23},
		"no video":        {audio, false, true, 22},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			in := newTestInbound(t)
			in.packets = &recorded{packets: test.packets, err: io.EOF}
			if err := in.readAhead(); err != nil {
				t.Fatal(err)
			}
			if in.hasVideo != test.hasVideo || in.broadcast.HasAudio != test.hasAudio {
				t.Errorf("video %t, audio %t", in.hasVideo, in.broadcast.HasAudio)
			}
			if len(in.ahead) != test.read {
				t.Errorf("read %d packets, want %d", len(in.ahead), test.read)
			}

			// Nothing gets lost.
			count := 0
			for {
				if _, err := in.ReadPacket(); err != nil {
					break
				}
				count++
			}
			if want := map[string]int{"video and audio": 103, "no audio": 102, "no video": 101}[name]; count != want {
				t.Errorf("read %d packets in all, want %d", count, want)
			}
			if in.broadcast.EndReason() != ConnectionLost {
				t.Error("a connection that breaks off does not count as lost")
			}
		})
	}
}

func TestSoftwareSaysThatItIsDone(t *testing.T) {
	for command, ends := range map[string]bool{
		"FCUnpublish": true, "deleteStream": true, "closeStream": true, "releaseStream": false,
	} {
		in := newTestInbound(t)
		data := flvio.FillAMF0ValsMalloc([]any{command, 5.0, nil, "key"})
		if _, err := in.handleMessage(messageCommandAMF0, data); (err != nil) != ends {
			t.Errorf("%s: %v", command, err)
		}
		// Reading fails after that, which must not look like a lost connection.
		in.broadcast.End(ConnectionLost)
		if (in.broadcast.EndReason() == EndedBySoftware) != ends {
			t.Errorf("%s: ended for reason %d", command, in.broadcast.EndReason())
		}
	}
}

type streamConfig struct {
	listenerConfig
	keys []models.StreamKey
}

func (c streamConfig) GetStreamKeys() []models.StreamKey { return c.keys }

// testServer is a running RTMP service. live gets every broadcast that goes
// live.
type testServer struct {
	*Service
	live chan *Broadcast
}

func newTestServer(t *testing.T, prepare ...func(*Service)) *testServer {
	t.Helper()
	key := "key"
	s := &testServer{
		Service: New(Deps{ConfigRepository: streamConfig{keys: []models.StreamKey{{Key: &key}}}, Config: &config.Config{}}),
		live:    make(chan *Broadcast, 10),
	}
	for _, do := range prepare {
		do(s.Service)
	}
	go s.Start(func(b *Broadcast) error {
		go func() { _, _ = io.Copy(io.Discard, b.Video) }()
		s.live <- b
		return nil
	}, func(models.Broadcaster) {})
	t.Cleanup(s.Stop)
	eventually(t, "listening", func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.listener != nil
	})
	return s
}

func eventually(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(waitLimit); !done(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("never happened:", what)
		}
	}
}

// software is broadcasting software that sends until its connection is closed.
type software struct {
	conn   net.Conn
	closed chan struct{}
}

func (s *testServer) broadcast(t *testing.T, key string) software {
	t.Helper()
	return broadcastTo(t, s.listener.Addr().String(), key)
}

func broadcastTo(t *testing.T, address, key string) software {
	t.Helper()
	client := rtmp.NewClient()
	c, nc, err := client.Dial("rtmp://"+address+"/live/"+key, rtmp.PrepareWriting)
	if err != nil {
		t.Fatal(err)
	}
	sw := software{conn: nc, closed: make(chan struct{})}
	t.Cleanup(func() { _ = nc.Close() })
	go func() {
		defer close(sw.closed)
		for _, pkt := range []av.Packet{{Type: av.H264DecoderConfig, Data: []byte{1}}, {Type: av.AACDecoderConfig, Data: []byte{1}}} {
			if c.WritePacket(pkt) != nil {
				return
			}
		}
		for i := range 100000 {
			pkt := av.Packet{Type: av.H264, Data: make([]byte, 100), Time: time.Duration(i) * 10 * time.Millisecond}
			if c.WritePacket(pkt) != nil {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	return sw
}

func (s *testServer) waitForLive(t *testing.T) *Broadcast {
	t.Helper()
	select {
	case b := <-s.live:
		return b
	case <-time.After(waitLimit):
		t.Fatal("the broadcast did not go live")
		return nil
	}
}

func TestHeldStreamStaysOffAirUntilReleased(t *testing.T) {
	s := newTestServer(t)
	first := s.broadcast(t, "key")
	broadcast := s.waitForLive(t)

	s.Hold("key")
	if broadcast.EndReason() != EndedByServer {
		t.Error("the broadcast was not ended")
	}
	if !s.IsIgnoring() {
		t.Error("the software is not known to be still sending")
	}

	// Software that lost its connection and connects by itself.
	_ = first.conn.Close()
	eventually(t, "not ignoring", func() bool { return !s.IsIgnoring() })
	second := s.broadcast(t, "key")
	eventually(t, "ignoring again", s.IsIgnoring)
	if len(s.live) != 0 {
		t.Fatal("the stream came back by itself")
	}

	s.Release()
	select {
	case <-second.closed:
	case <-time.After(waitLimit):
		t.Fatal("the software was not disconnected, so it would never connect again")
	}
	s.broadcast(t, "key")
	s.waitForLive(t)
}

func TestHoldEndsWhenTheSoftwareStops(t *testing.T) {
	s := &Service{}
	s.Hold("key")
	in := newTestInbound(t)
	in.broadcast.StreamKey = "key"

	in.packets = &recorded{packets: frames(av.H264, 3), err: io.EOF}
	s.ignore(in)
	if !s.isHeld("key") {
		t.Error("a lost connection ended the hold")
	}
	if s.isHeld("other key") {
		t.Error("another stream key is held too")
	}

	in.packets = &recorded{packets: frames(av.H264, 3), err: errEndedBySoftware}
	s.ignore(in)
	if s.isHeld("key") {
		t.Error("still held although the software stopped")
	}

	s.Hold("key")
	s.held["key"] = time.Now().Add(-holdQuietPeriod)
	if s.isHeld("key") {
		t.Error("held although nothing has used the key for long")
	}
}

func TestSilentBroadcasterIsReplaced(t *testing.T) {
	s := &Service{}
	old := newTestInbound(t)
	old.broadcast.StreamKey = "key"
	_, pipe := io.Pipe()
	if !s.claimBroadcast(old, pipe) {
		t.Fatal("the first broadcaster was refused")
	}

	old.lastPacket.Store(time.Now().UnixNano())
	s.disconnectSilent("key")
	if s.currentBroadcaster() != old {
		t.Fatal("a broadcaster that is sending was replaced")
	}

	old.lastPacket.Store(time.Now().Add(-takeOverSilence).UnixNano())
	s.disconnectSilent("other key")
	if s.currentBroadcaster() != old {
		t.Fatal("a broadcaster was replaced by one with another key")
	}
	s.disconnectSilent("key")
	if s.currentBroadcaster() != nil || old.broadcast.EndReason() != ConnectionLost {
		t.Error("a silent broadcaster keeps others out")
	}
}

func TestRefusedStreamKeyIsRemembered(t *testing.T) {
	s := newTestServer(t)
	if _, conn, err := rtmp.NewClient().Dial("rtmp://"+s.listener.Addr().String()+"/live/wrong", rtmp.PrepareWriting); err == nil {
		_ = conn.Close()
	}
	eventually(t, "refusal", func() bool { return s.RefusedStreamKey("") != nil })
	if r := s.RefusedStreamKey(""); r.Address != "127.0.0.1" {
		t.Errorf("remembered %+v", *r)
	}

	s.broadcast(t, "key")
	s.waitForLive(t)
	eventually(t, "refusal is over", func() bool { return s.RefusedStreamKey("") == nil })
}
