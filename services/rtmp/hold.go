package rtmp

import (
	"errors"
	"time"

	log "github.com/sirupsen/logrus"
)

// holdQuietPeriod is how long a stream key stays on hold once nothing connects
// with it anymore. It is longer than the pauses between the attempts of
// software that reconnects by itself.
const holdQuietPeriod = 2 * time.Minute

// hold keeps a stream that was ended on this server from coming back by
// itself.
//
// Broadcasting software takes a closed connection for a fault and connects
// again, at growing intervals and for hours. The protocol has no way to tell it
// to stop, and no way to tell such an attempt from a new broadcast. So the
// connection is left open and what arrives on it is thrown away. As long as it
// is open the software has no reason to connect again, and when the streamer
// stops and starts there, the software says so and the next broadcast goes live.
type hold struct {
	streamKey string

	// lastSeen is when the key was last used.
	lastSeen time.Time
}

// Hold takes the current broadcast with this stream key off the air, and
// ignores everything that comes in with the key. That ends when the software
// says that it is done, when nothing has used the key for a while, or with
// Release.
func (s *Service) Hold(streamKey string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.held = &hold{streamKey: streamKey, lastSeen: time.Now()}

	in := s.broadcaster
	if in == nil || in.broadcast.StreamKey != streamKey {
		return
	}
	// The connection stays open. handleConn goes on to ignore it.
	in.broadcast.End(EndedByServer)
	_ = s.pipe.Close()
	s.broadcaster = nil
	s.pipe = nil
	s.addIgnored(in)
}

// Release ends the hold on a stream key. Software that is still sending is
// disconnected, so that it connects again and goes live.
func (s *Service) Release() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.held = nil
	s.closeIgnored()
}

// IsIgnoring reports whether software is still sending video for a stream that
// was put on hold.
func (s *Service) IsIgnoring() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.ignored) > 0
}

func (s *Service) isHeld(streamKey string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expireHold()
	return s.held != nil && s.held.streamKey == streamKey
}

// expireHold and closeIgnored need mu.
func (s *Service) expireHold() {
	if s.held != nil && len(s.ignored) == 0 && time.Since(s.held.lastSeen) >= holdQuietPeriod {
		s.held = nil
	}
}

func (s *Service) closeIgnored() {
	for in := range s.ignored {
		_ = in.conn.Close()
	}
}

// ignore reads a connection to its end and throws away what it sends.
func (s *Service) ignore(in *inbound) {
	defer in.conn.Close()
	defer s.forget(in)
	if !s.startIgnoring(in) {
		return
	}
	log.Infoln("The stream was ended on the server. Ignoring the video that still comes in from", in.conn.RemoteAddr().String())

	in.ahead = nil
	for {
		if err := in.conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			log.Debugln(err)
		}
		_, err := in.receive()
		if err != nil {
			s.stopIgnoring(in, err)
			return
		}
	}
}

func (s *Service) startIgnoring(in *inbound) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	// The hold may have been released in the meantime.
	if s.stopped || s.held == nil {
		return false
	}
	s.addIgnored(in)
	return true
}

// addIgnored needs mu.
func (s *Service) addIgnored(in *inbound) {
	if s.ignored == nil {
		s.ignored = make(map[*inbound]struct{})
	}
	s.ignored[in] = struct{}{}
}

// forget is called when nothing reads from a connection anymore.
func (s *Service) forget(in *inbound) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.ignored, in)
}

func (s *Service) stopIgnoring(in *inbound, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.held == nil || s.held.streamKey != in.broadcast.StreamKey {
		return
	}
	if errors.Is(err, errEndedBySoftware) {
		log.Infoln("The broadcasting software has stopped. The next broadcast goes live again.")
		s.held = nil
		return
	}
	s.held.lastSeen = time.Now()
}
