package rtmp

import (
	"errors"
	"net"
	"time"

	log "github.com/sirupsen/logrus"
)

const (
	// refusalMemory is how long a refused broadcast is worth mentioning when
	// nobody tries again.
	refusalMemory = 10 * time.Minute

	// maxRefusedAddresses limits what is kept about connections with a wrong
	// stream key. Anybody can make them, and scanners do.
	maxRefusedAddresses = 20

	// streamKeyLogInterval is the least time between two lines in the log about
	// wrong stream keys.
	streamKeyLogInterval = time.Minute
)

var errNoVideo = errors.New("no H.264 video is coming in")

// Refusal is a broadcast that was turned away.
type Refusal struct {
	Address string
	Time    time.Time
}

// refusals keeps the two kinds apart. A broadcast without video comes from
// somebody who has a stream key. A wrong stream key can come from anybody, so it
// must not take the place of anything else.
type refusals struct {
	video *Refusal

	// streamKeys has the time of the last wrong stream key by address.
	streamKeys map[string]time.Time

	// logged is when a wrong stream key was last written to the log, and
	// unlogged how many have come in since.
	logged   time.Time
	unlogged int
}

// RefusedVideo returns the last broadcast that was turned away because there was
// no video in it that can be shown. It is nil when that is long ago or a
// broadcast went live since.
func (s *Service) RefusedVideo() *Refusal {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refusals.video == nil || time.Since(s.refusals.video.Time) >= refusalMemory {
		return nil
	}
	return s.refusals.video
}

// RefusedStreamKey is RefusedVideo for a wrong stream key. An attempt from the
// given address goes before later ones, because it is likely to be the one of
// the person who asks.
func (s *Service) RefusedStreamKey(address string) *Refusal {
	s.mu.Lock()
	defer s.mu.Unlock()

	var last *Refusal
	for from, at := range s.refusals.streamKeys {
		if time.Since(at) >= refusalMemory {
			delete(s.refusals.streamKeys, from)
			continue
		}
		if from == address {
			return &Refusal{Address: from, Time: at}
		}
		if last == nil || at.After(last.Time) {
			last = &Refusal{Address: from, Time: at}
		}
	}
	return last
}

func (s *Service) forgetRefusals() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusals.video = nil
	s.refusals.streamKeys = nil
}

// refuse logs that a broadcast is turned away and remembers what the streamer
// can do something about.
func (s *Service) refuse(conn net.Conn, err error) {
	log.Errorf("Refused the broadcast from %s: %s", conn.RemoteAddr(), err)
	if !errors.Is(err, errNoVideo) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusals.video = &Refusal{Address: hostOf(conn), Time: time.Now()}
}

// refuseStreamKey is refuse for a wrong stream key. It is not an error of this
// server, and strangers can't fill the log with it.
func (s *Service) refuseStreamKey(conn net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()

	r := &s.refusals
	if r.streamKeys == nil {
		r.streamKeys = make(map[string]time.Time)
	}
	r.streamKeys[hostOf(conn)] = now
	if len(r.streamKeys) > maxRefusedAddresses {
		delete(r.streamKeys, oldest(r.streamKeys))
	}

	if now.Sub(r.logged) < streamKeyLogInterval {
		r.unlogged++
		return
	}
	message := "Refused the broadcast from %s: invalid streaming key."
	if r.unlogged > 0 {
		log.Infof(message+" There were %d more since the last message about this.", conn.RemoteAddr(), r.unlogged)
	} else {
		log.Infof(message, conn.RemoteAddr())
	}
	r.logged = now
	r.unlogged = 0
}

func oldest(times map[string]time.Time) string {
	var name string
	var first time.Time
	for n, t := range times {
		if name == "" || t.Before(first) {
			name, first = n, t
		}
	}
	return name
}

func hostOf(conn net.Conn) string {
	address := conn.RemoteAddr().String()
	if host, _, err := net.SplitHostPort(address); err == nil {
		return host
	}
	return address
}
