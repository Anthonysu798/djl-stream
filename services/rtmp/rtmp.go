package rtmp

import (
	"errors"
	"io"
	"net"
	"runtime/debug"
	"strconv"
	"sync"
	"time"

	"github.com/nareix/joy5/av"
	"github.com/nareix/joy5/format/flv"
	"github.com/nareix/joy5/format/rtmp"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
)

const (
	// maxStreamKeyLength is more than any stream key of a channel has.
	maxStreamKeyLength = 200

	// maxWaitingPerAddress is how much software of channels can be connected
	// from one address without having sent any video. Normally that takes less
	// than a second.
	maxWaitingPerAddress = 5

	// maxGreetings is how many connections there can be that did not say yet what
	// they want to publish, and maxGreetingsPerAddress how many from one address.
	// Software takes less than a second for that, and has 15 at most.
	maxGreetings           = 500
	maxGreetingsPerAddress = 20

	// maxAheadBytes ends the search for an audio track in a stream that is much
	// larger than it should be, and maxMetadata is how many descriptions of the
	// video are kept until the stream is live.
	maxAheadBytes = 48 << 20
	maxMetadata   = 8
)

// Start binds the RTMP listener and runs the accept loop. Blocks until
// Stop closes the listener. setStreamAsConnected is invoked once per
// authenticated connection and can refuse it with an error; setBroadcaster is
// invoked when the inbound metadata tag arrives.
func (s *Service) Start(setStreamAsConnected func(*Broadcast) error, setBroadcaster func(models.Broadcaster)) {
	s.setStreamAsConnected = func(broadcast *Broadcast) error {
		if err := setStreamAsConnected(broadcast); err != nil {
			return err
		}
		s.forgetRefusedStreamKeys()
		return nil
	}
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
		go s.receive(srv, nc)
	}
}

// receive looks after one connection until it ends.
func (s *Service) receive(srv *rtmp.Server, nc net.Conn) {
	nc, leave, ok := s.identify(nc)
	if !ok {
		_ = nc.Close()
		return
	}
	defer leave()
	// What strangers send must not take the whole server down, whatever the
	// library makes of it.
	defer func() {
		if reason := recover(); reason != nil {
			log.Errorf("ended a broadcast from %s that could not be read: %v\n%s", nc.RemoteAddr(), reason, debug.Stack())
			_ = nc.Close()
		}
	}()
	srv.HandleNetConn(newGuard(nc, leave))
}

// identify finds out where a connection is from and counts it, see greet. The
// connection that it returns is never nil and has the address of who is behind a
// proxy.
func (s *Service) identify(nc net.Conn) (from net.Conn, leave func(), ok bool) {
	if s.isProxy == nil || !s.isProxy(net.ParseIP(hostOf(nc))) {
		leave, ok = s.greet(nc, networkOf(nc))
		return nc, leave, ok
	}

	// Until the proxy has said who it is, it only counts for all together.
	leave, ok = s.greet(nc, "")
	if !ok {
		return nc, nil, false
	}
	from, err := throughProxy(nc)
	leave()
	if err != nil {
		proxyHeaderWarning.Do(func() {
			log.Warnf("Refused a stream from the proxy %s: %s. It has to send the PROXY protocol, version 1, as nginx does with \"proxy_protocol on;\".", hostOf(nc), err)
		})
		return nc, nil, false
	}
	leave, ok = s.greet(from, networkOf(from))
	return from, leave, ok
}

var proxyHeaderWarning sync.Once

// greet counts a connection from an address until leave is called. Visitors on a
// private address can be all there are, for example with Docker Desktop, so they
// only have the limit of all together.
func (s *Service) greet(nc net.Conn, address string) (leave func(), ok bool) {
	if ip := net.ParseIP(hostOf(nc)); ip == nil || ip.IsLoopback() || ip.IsPrivate() {
		address = ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.greetings >= maxGreetings || (address != "" && s.greeting[address] >= maxGreetingsPerAddress) {
		return nil, false
	}
	if s.greeting == nil {
		s.greeting = make(map[string]int)
	}
	s.greetings++
	s.greeting[address]++
	return sync.OnceFunc(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.greetings--
		if s.greeting[address]--; s.greeting[address] == 0 {
			delete(s.greeting, address)
		}
	}), true
}

// setListener records the listener for Stop. It closes it and returns false
// when Stop was called first.
func (s *Service) setListener(lis net.Listener) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		_ = lis.Close()
		return false
	}
	s.listener = lis
	return true
}

// Stop ends the accept loop and disconnects the broadcaster, if any.
func (s *Service) Stop() {
	s.mu.Lock()
	s.closed = true
	if s.listener != nil {
		_ = s.listener.Close()
	}
	s.mu.Unlock()

	s.Slot.Stop()
}

// handleConn is fired when an inbound RTMP connection takes place.
func (s *Service) handleConn(c *rtmp.Conn, nc net.Conn) {
	if streamKey, ok := s.matchStreamKey(c.URL.Path); ok {
		s.serve(newInbound(c, nc, streamKey), func() {})
		return
	}

	streamKey := streamKeyOf(c.URL.Path)
	slot, leave, err := s.admit(streamKey, hostOf(nc))
	if err != nil {
		if errors.Is(err, ErrUnknownStreamKey) {
			s.refuseStreamKey(nc)
		} else {
			log.Debugf("Refused the broadcast from %s: %s", nc.RemoteAddr(), err)
		}
		_ = nc.Close()
		return
	}
	in := newInbound(c, nc, streamKey)
	in.needsFrame = true
	if !s.awaitVideo(in) {
		log.Debugln("Too much software without video is connected from", hostOf(nc))
		leave()
		_ = nc.Close()
		return
	}
	defer in.stopWaiting()
	slot.serve(in, sync.OnceFunc(leave))
}

// awaitVideo notes software that has yet to send video. It returns false when
// there is too much from the same address already. Until there is video it takes
// no place of a live channel, so this is all that limits it.
func (s *Service) awaitVideo(in *inbound) bool {
	address := networkOf(in.conn)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.waiting[address] >= maxWaitingPerAddress {
		return false
	}
	if s.waiting == nil {
		s.waiting = make(map[string]int)
	}
	s.waiting[address]++
	in.onVideoKnown = func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.waiting[address]--
		if s.waiting[address] == 0 {
			delete(s.waiting, address)
		}
	}
	return true
}

// admit finds the slot of a channel by its stream key.
func (s *Service) admit(streamKey, address string) (*Slot, func(), error) {
	if s.channels == nil || streamKey == "" || len(streamKey) > maxStreamKeyLength {
		return nil, nil, ErrUnknownStreamKey
	}
	return s.channels.Admit(streamKey, address)
}

// matchStreamKey returns the stream key that the path ends in, if it is one of
// the server's own.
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
