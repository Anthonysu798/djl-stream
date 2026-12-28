package rtmp

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/nareix/joy5/format/flv/flvio"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
)

// ErrAlreadyLive refuses software while other software is connected.
var ErrAlreadyLive = errors.New("stream already running; can not overtake an existing stream")

// Slot is the place where one channel goes on the air. There is room for one
// broadcaster at a time, and nothing that happens in one slot affects another.
type Slot struct {
	// name is what the log calls the channel: its handle, never its key.
	name string

	// mu guards broadcaster, pipe, held, ignored, refusedVideo and stopped.
	mu sync.Mutex

	// broadcaster is the connection that is on the air, nil while there is
	// none. Holding it is what makes a broadcaster the only one, and lets
	// Disconnect() force-close it.
	broadcaster *inbound

	// pipe is the write end of the FLV bytestream handed to the stream
	// service via setStreamAsConnected. Closed on disconnect.
	pipe *io.PipeWriter

	// held has the stream keys that can't go live for now, and when each was
	// last used. ignored are the connections that use one anyway.
	held    map[string]time.Time
	ignored map[*inbound]struct{}

	// refusedVideo is the last broadcast that was turned away because of what
	// came in.
	refusedVideo *Refusal

	// stopped keeps everybody out for good.
	stopped bool

	// setStreamAsConnected is invoked once per connection when its video starts
	// to arrive. An error refuses the broadcast.
	setStreamAsConnected func(*Broadcast) error

	// setBroadcaster is invoked when the inbound onMetaData arrives with
	// the parsed broadcaster details.
	setBroadcaster func(models.Broadcaster)

	// onRefused is invoked with the reason when software is turned away. Only
	// the slots of channels have it.
	onRefused func(error)
}

// SlotDeps are the callbacks of a slot. The first two are those of
// Service.Start.
type SlotDeps struct {
	// Name is what the log calls the channel.
	Name          string
	OnConnect     func(*Broadcast) error
	OnBroadcaster func(models.Broadcaster)
	// OnRefused is called with the reason when software is turned away.
	OnRefused func(error)
}

// NewSlot returns the slot of a channel.
func NewSlot(deps SlotDeps) *Slot {
	return &Slot{
		name:                 deps.Name,
		setStreamAsConnected: deps.OnConnect,
		setBroadcaster:       deps.OnBroadcaster,
		onRefused:            deps.OnRefused,
	}
}

// Stop disconnects all software and keeps it out from now on.
func (s *Slot) Stop() {
	s.mu.Lock()
	s.stopped = true
	for in := range s.ignored {
		s.dropIgnored(in)
	}
	s.mu.Unlock()

	s.Disconnect()
}

// IsIdle reports whether nothing would be lost if this slot was replaced by a
// new one.
func (s *Slot) IsIdle() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.broadcaster != nil || len(s.ignored) > 0 {
		return false
	}
	for streamKey := range s.held {
		if s.holds(streamKey) {
			return false
		}
	}
	return true
}

// serve puts a connection on the air and returns when it has ended. leave is
// called as soon as it is off the air, which can be much earlier.
func (s *Slot) serve(in *inbound, leave func()) {
	defer leave()
	defer s.forget(in)

	streamKey := in.broadcast.StreamKey
	s.disconnectSilent(streamKey)
	rtmpOut, rtmpIn := io.Pipe()
	if !s.claimBroadcast(in, rtmpIn) {
		in.stopWaiting()
		if s.isHeld(streamKey) {
			leave()
			s.ignore(in)
			return
		}
		s.refuse(in.conn, ErrAlreadyLive)
		_ = in.conn.Close()
		return
	}
	// Does nothing once the broadcast was put on hold.
	defer s.handleDisconnect(in)

	log.Infof("Inbound stream of the channel %s connected from %s", s.name, in.conn.RemoteAddr())
	in.broadcast.Video = rtmpOut
	if err := s.goLive(in); err != nil {
		s.refuse(in.conn, err)
	} else {
		forwardPackets(in, in.conn, rtmpIn, in.broadcast.OnPacket)
	}

	if s.isHeld(streamKey) {
		leave()
		s.ignore(in)
	}
}

// goLive hands a connection to the stream service once it is known what comes
// in.
func (s *Slot) goLive(in *inbound) error {
	err := in.readAhead()
	in.stopWaiting()
	if err != nil && (in.hasVideo || !errors.Is(err, os.ErrDeadlineExceeded)) {
		return fmt.Errorf("the connection ended before the stream could start: %w", err)
	}
	if !in.hasVideo || (in.needsFrame && !in.hasFrame) {
		return ErrNoVideo
	}
	if err := s.setStreamAsConnected(&in.broadcast); err != nil {
		return err
	}

	s.forgetRefusedVideo()
	in.announce(func(t flvio.Tag) {
		s.setCurrentBroadcasterInfo(t, in.conn.RemoteAddr().String())
	})
	return nil
}

// claimBroadcast makes in the one broadcaster. It returns false when there
// already is one, or when its stream key is on hold.
func (s *Slot) claimBroadcast(in *inbound, pipe *io.PipeWriter) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.broadcaster != nil || s.holds(in.broadcast.StreamKey) {
		return false
	}
	s.broadcaster = in
	s.pipe = pipe
	return true
}

// disconnectSilent makes room for a broadcaster that is back before the loss of
// its old connection was noticed.
func (s *Slot) disconnectSilent(streamKey string) {
	in := s.currentBroadcaster()
	if in == nil || in.broadcast.StreamKey != streamKey || in.silentFor() < takeOverSilence {
		return
	}
	in.broadcast.End(ConnectionLost)
	s.handleDisconnect(in)
}

func (s *Slot) currentBroadcaster() *inbound {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.broadcaster
}

// handleDisconnect ends the connection of in. It does nothing when in is not
// the current broadcaster anymore.
func (s *Slot) handleDisconnect(in *inbound) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if in == nil || s.broadcaster != in {
		return
	}

	log.Infoln("Inbound stream disconnected.")
	_ = in.conn.Close()
	_ = s.pipe.Close()
	s.broadcaster = nil
	s.pipe = nil
}

// Disconnect will force disconnect the current inbound RTMP connection. It
// returns false when there is none.
func (s *Slot) Disconnect() bool {
	log.Traceln("Inbound stream disconnect requested.")
	in := s.currentBroadcaster()
	if in == nil {
		return false
	}
	in.broadcast.End(EndedByServer)
	s.handleDisconnect(in)
	return true
}
