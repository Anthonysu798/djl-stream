package rtmp

import (
	"maps"
	"slices"
	"time"

	log "github.com/sirupsen/logrus"
)

// holdQuietPeriod is how long a stream key stays on hold once nothing connects
// with it anymore. It is longer than the pauses between the attempts of
// software that reconnects by itself.
const holdQuietPeriod = 2 * time.Minute

// Hold takes the current broadcast with this stream key off the air, and
// ignores everything that comes in with the key, so that a stream which was
// ended on this server doesn't come back by itself. That ends when the software
// says that it is done, when nothing has used the key for a while, or with
// Release.
//
// Broadcasting software takes a closed connection for a fault and connects
// again, at growing intervals and for hours. The protocol has no way to tell it
// to stop, and no way to tell such an attempt from a new broadcast. So the
// connection is left open and what arrives on it is thrown away. As long as it
// is open the software has no reason to connect again, and when the streamer
// stops and starts there, the software says so and the next broadcast goes live.
func (s *Slot) Hold(streamKey string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.held == nil {
		s.held = make(map[string]time.Time)
	}
	s.held[streamKey] = time.Now()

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

// Release ends every hold. Software that is still sending is disconnected, so
// that it connects again and goes live.
func (s *Slot) Release() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.held = nil
	for in := range s.ignored {
		s.dropIgnored(in)
	}
}

// ReleaseKey is Release for one stream key.
func (s *Slot) ReleaseKey(streamKey string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.held, streamKey)
	for _, in := range s.ignoredWith(streamKey) {
		s.dropIgnored(in)
	}
}

// HeldKeys returns the stream keys that are on hold.
func (s *Slot) HeldKeys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Collect(maps.Keys(s.held))
}

// IsHeld reports whether a stream key is on hold.
func (s *Slot) IsHeld(streamKey string) bool {
	return s.isHeld(streamKey)
}

// IsIgnoring reports whether software is still sending video for a stream that
// was put on hold.
func (s *Slot) IsIgnoring() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.ignored) > 0
}

func (s *Slot) isHeld(streamKey string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.holds(streamKey)
}

// holds is isHeld for callers that have mu.
func (s *Slot) holds(streamKey string) bool {
	lastUse, ok := s.held[streamKey]
	if !ok {
		return false
	}
	if time.Since(lastUse) < holdQuietPeriod || len(s.ignoredWith(streamKey)) > 0 {
		return true
	}
	delete(s.held, streamKey)
	return false
}

// ignoredWith returns the ignored connections that use a stream key. It needs
// mu, like the two after it.
func (s *Slot) ignoredWith(streamKey string) []*inbound {
	var connections []*inbound
	for in := range s.ignored {
		if in.broadcast.StreamKey == streamKey {
			connections = append(connections, in)
		}
	}
	return connections
}

func (s *Slot) addIgnored(in *inbound) {
	if s.ignored == nil {
		s.ignored = make(map[*inbound]struct{})
	}
	s.ignored[in] = struct{}{}
}

func (s *Slot) dropIgnored(in *inbound) {
	delete(s.ignored, in)
	_ = in.conn.Close()
}

// ignore reads a connection to its end and throws away what it sends.
func (s *Slot) ignore(in *inbound) {
	defer in.conn.Close()
	if !s.startIgnoring(in) {
		return
	}
	log.Infof("The stream of the channel %s was ended on the server. Ignoring the video that still comes in from %s", s.name, in.conn.RemoteAddr())

	// The software may have stopped since the hold began.
	for !in.stopped {
		if err := in.conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			log.Debugln(err)
		}
		if _, err := in.receive(); err != nil {
			break
		}
	}
	s.stopIgnoring(in)
}

func (s *Slot) startIgnoring(in *inbound) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	// The hold may have been released in the meantime.
	if s.stopped || !s.holds(in.broadcast.StreamKey) {
		return false
	}
	// From here on nothing it says about its video matters.
	in.broadcast.End(EndedByServer)
	in.ahead = nil
	in.metadata = nil
	s.addIgnored(in)
	return true
}

// stopIgnoring is called when an ignored connection has ended. The hold ends
// with it if the software said that it is done, unless other software is still
// sending with the same key.
func (s *Slot) stopIgnoring(in *inbound) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.ignored, in)

	streamKey := in.broadcast.StreamKey
	if _, held := s.held[streamKey]; !held {
		return
	}
	others := s.ignoredWith(streamKey)
	if !in.stopped || slices.ContainsFunc(others, func(other *inbound) bool { return other.silentFor() < takeOverSilence }) {
		s.held[streamKey] = time.Now()
		return
	}

	log.Infoln("The broadcasting software has stopped. The next broadcast goes live again.")
	delete(s.held, streamKey)
	// Dead connections of the same software, from before it reconnected.
	for _, other := range others {
		s.dropIgnored(other)
	}
}

// forget is called when nothing reads from a connection anymore.
func (s *Slot) forget(in *inbound) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.ignored, in)
}
