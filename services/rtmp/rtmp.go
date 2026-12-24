package rtmp

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/nareix/joy5/av"
	"github.com/nareix/joy5/format/flv"
	"github.com/nareix/joy5/format/flv/flvio"
	"github.com/nareix/joy5/format/rtmp"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
)

// Start binds the RTMP listener and runs the accept loop. Blocks until
// Stop closes the listener. setStreamAsConnected is invoked once per
// authenticated connection and can refuse it with an error; setBroadcaster is
// invoked when the inbound metadata tag arrives.
func (s *Service) Start(setStreamAsConnected func(*Broadcast) error, setBroadcaster func(models.Broadcaster)) {
	s.setStreamAsConnected = setStreamAsConnected
	s.setBroadcaster = setBroadcaster

	bindAddr := s.configRepository.GetRTMPBindAddress()
	port := s.configRepository.GetRTMPPortNumber()
	listenAddress := net.JoinHostPort(bindAddr, strconv.Itoa(port))
	srv := rtmp.NewServer()
	lis, err := net.Listen("tcp", listenAddress)
	if err != nil {
		log.Fatal(err)
	}
	if !s.setListener(lis) {
		return
	}

	srv.LogEvent = func(c *rtmp.Conn, nc net.Conn, e int) {
		es := rtmp.EventString[e]
		log.Traceln("RTMP", nc.LocalAddr(), nc.RemoteAddr(), es)
	}

	srv.HandleConn = s.handleConn

	log.Tracef("RTMP server is listening for incoming stream on port: %d", port)

	for {
		nc, err := lis.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		go srv.HandleNetConn(nc)
	}
}

// setListener records the listener for Stop. It closes it and returns false
// when Stop was called first.
func (s *Service) setListener(lis net.Listener) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		_ = lis.Close()
		return false
	}
	s.listener = lis
	return true
}

// Stop ends the accept loop and disconnects the broadcaster, if any.
func (s *Service) Stop() {
	s.mu.Lock()
	s.stopped = true
	if s.listener != nil {
		_ = s.listener.Close()
	}
	for in := range s.ignored {
		s.dropIgnored(in)
	}
	s.mu.Unlock()

	s.Disconnect()
}

// handleConn is fired when an inbound RTMP connection takes place.
func (s *Service) handleConn(c *rtmp.Conn, nc net.Conn) {
	streamKey, ok := s.matchStreamKey(c.URL.Path)
	if !ok {
		s.refuseStreamKey(nc)
		_ = nc.Close()
		return
	}

	in := newInbound(c, nc, streamKey)
	defer s.forget(in)
	s.disconnectSilent(streamKey)
	rtmpOut, rtmpIn := io.Pipe()
	if !s.claimBroadcast(in, rtmpIn) {
		if s.isHeld(streamKey) {
			s.ignore(in)
			return
		}
		log.Errorln("stream already running; can not overtake an existing stream from", nc.RemoteAddr().String())
		_ = nc.Close()
		return
	}
	// Does nothing once the broadcast was put on hold.
	defer s.handleDisconnect(in)

	log.Infoln("Inbound stream connected from", nc.RemoteAddr().String())
	in.broadcast.Video = rtmpOut
	if err := s.goLive(in); err != nil {
		s.refuse(nc, err)
	} else {
		forwardPackets(in, nc, rtmpIn, in.broadcast.OnPacket)
	}

	if s.isHeld(streamKey) {
		s.ignore(in)
	}
}

// goLive hands a connection to the stream service once it is known what comes
// in.
func (s *Service) goLive(in *inbound) error {
	if err := in.readAhead(); err != nil && (in.hasVideo || !errors.Is(err, os.ErrDeadlineExceeded)) {
		return fmt.Errorf("the connection ended before the stream could start: %w", err)
	}
	if !in.hasVideo {
		return errNoVideo
	}
	if err := s.setStreamAsConnected(&in.broadcast); err != nil {
		return err
	}

	s.forgetRefusals()
	in.announce(func(t flvio.Tag) {
		s.setCurrentBroadcasterInfo(t, in.conn.RemoteAddr().String())
	})
	return nil
}

// matchStreamKey returns the stream key that the path ends in, if it is valid.
func (s *Service) matchStreamKey(path string) (string, bool) {
	validStreamingKeys := s.configRepository.GetStreamKeys()

	// If a stream key override was specified then use that instead.
	if s.cfg.TemporaryStreamKey != "" {
		validStreamingKeys = []models.StreamKey{{Key: &s.cfg.TemporaryStreamKey}}
	}

	for _, key := range validStreamingKeys {
		if key.Key != nil && secretMatch(*key.Key, path) {
			return *key.Key, true
		}
	}
	return "", false
}

// forwardPackets hands the inbound video to the transcoder until the
// broadcaster disconnects or the transcoder stops reading. onPacket can be nil.
func forwardPackets(c packetReader, nc net.Conn, rtmpIn io.Writer, onPacket func(av.Packet)) {
	w := flv.NewMuxer(rtmpIn)

	for {
		// If we don't get a readable packet in 10 seconds give up and disconnect.
		if err := nc.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			log.Debugln(err)
		}

		pkt, err := c.ReadPacket()
		if err != nil {
			log.Debugln("The inbound stream can't be read anymore. Assuming that the broadcaster disconnected and ending the stream:", err)
			return
		}

		if err := w.WritePacket(pkt); err != nil {
			// A closed pipe means that the stream was ended on purpose.
			if !errors.Is(err, io.ErrClosedPipe) {
				log.Errorln("unable to write rtmp packet", err)
			}
			return
		}
		if onPacket != nil {
			onPacket(pkt)
		}
	}
}

// claimBroadcast makes in the one broadcaster. It returns false when there
// already is one, or when its stream key is on hold.
func (s *Service) claimBroadcast(in *inbound, pipe *io.PipeWriter) bool {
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
func (s *Service) disconnectSilent(streamKey string) {
	in := s.currentBroadcaster()
	if in == nil || in.broadcast.StreamKey != streamKey || in.silentFor() < takeOverSilence {
		return
	}
	in.broadcast.End(ConnectionLost)
	s.handleDisconnect(in)
}

func (s *Service) currentBroadcaster() *inbound {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.broadcaster
}

// handleDisconnect ends the connection of in. It does nothing when in is not
// the current broadcaster anymore.
func (s *Service) handleDisconnect(in *inbound) {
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

// Disconnect will force disconnect the current inbound RTMP connection.
func (s *Service) Disconnect() {
	log.Traceln("Inbound stream disconnect requested.")
	in := s.currentBroadcaster()
	if in == nil {
		return
	}
	in.broadcast.End(EndedByServer)
	s.handleDisconnect(in)
}
