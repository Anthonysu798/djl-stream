package rtmp

import (
	"errors"
	"io"
	"net"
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
func (s *Service) Start(setStreamAsConnected func(*io.PipeReader) error, setBroadcaster func(models.Broadcaster)) {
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
	s.mu.Unlock()

	s.Disconnect()
}

// handleConn is fired when an inbound RTMP connection takes place.
func (s *Service) handleConn(c *rtmp.Conn, nc net.Conn) {
	c.LogTagEvent = func(isRead bool, t flvio.Tag) {
		if t.Type == flvio.TAG_AMF0 {
			log.Tracef("%+v\n", t.DebugFields())
			s.setCurrentBroadcasterInfo(t, nc.RemoteAddr().String())
		}
	}

	if !s.hasValidStreamKey(c.URL.Path) {
		log.Errorln("invalid streaming key; rejecting incoming stream from", nc.RemoteAddr().String())
		_ = nc.Close()
		return
	}

	rtmpOut, rtmpIn := io.Pipe()
	if !s.claimBroadcast(nc, rtmpIn) {
		log.Errorln("stream already running; can not overtake an existing stream from", nc.RemoteAddr().String())
		_ = nc.Close()
		return
	}
	defer s.handleDisconnect(nc)

	log.Infoln("Inbound stream connected from", nc.RemoteAddr().String())
	if err := s.setStreamAsConnected(rtmpOut); err != nil {
		log.Errorf("Refused the broadcast from %s: %s", nc.RemoteAddr(), err)
		return
	}

	forwardPackets(c, nc, rtmpIn)
}

func (s *Service) hasValidStreamKey(path string) bool {
	validStreamingKeys := s.configRepository.GetStreamKeys()

	// If a stream key override was specified then use that instead.
	if s.cfg.TemporaryStreamKey != "" {
		validStreamingKeys = []models.StreamKey{{Key: &s.cfg.TemporaryStreamKey}}
	}

	for _, key := range validStreamingKeys {
		if key.Key != nil && secretMatch(*key.Key, path) {
			return true
		}
	}
	return false
}

// packetReader is the slice of the RTMP connection that forwardPackets reads.
type packetReader interface {
	ReadPacket() (av.Packet, error)
}

// forwardPackets hands the inbound video to the transcoder until the
// broadcaster disconnects or the transcoder stops reading.
func forwardPackets(c packetReader, nc net.Conn, rtmpIn io.Writer) {
	w := flv.NewMuxer(rtmpIn)

	for {
		// If we don't get a readable packet in 10 seconds give up and disconnect.
		if err := nc.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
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
	}
}

// claimBroadcast makes conn the one broadcaster. It returns false when there
// already is one.
func (s *Service) claimBroadcast(conn net.Conn, pipe *io.PipeWriter) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.rtmpConnection != nil {
		return false
	}
	s.rtmpConnection = conn
	s.pipe = pipe
	return true
}

// handleDisconnect ends the broadcast of conn. It does nothing when conn is
// not the current broadcaster anymore.
func (s *Service) handleDisconnect(conn net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if conn == nil || s.rtmpConnection != conn {
		return
	}

	log.Infoln("Inbound stream disconnected.")
	_ = conn.Close()
	_ = s.pipe.Close()
	s.rtmpConnection = nil
	s.pipe = nil
}

// Disconnect will force disconnect the current inbound RTMP connection.
func (s *Service) Disconnect() {
	s.mu.Lock()
	conn := s.rtmpConnection
	s.mu.Unlock()

	log.Traceln("Inbound stream disconnect requested.")
	s.handleDisconnect(conn)
}
