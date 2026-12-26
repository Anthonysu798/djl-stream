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

// ErrNoVideo refuses software that sends nothing that can be shown.
var ErrNoVideo = errors.New("no H.264 video is coming in")

// Refusal is a broadcast that was turned away.
type Refusal struct {
	Address string
	Time    time.Time
}

// refusals is about wrong stream keys. They can come from anybody, so they are
// kept apart from the refusals of a slot, which are about somebody who has one.
type refusals struct {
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
func (s *Slot) RefusedVideo() *Refusal {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refusedVideo == nil || time.Since(s.refusedVideo.Time) >= refusalMemory {
		return nil
	}
	return s.refusedVideo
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

func (s *Slot) forgetRefusedVideo() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusedVideo = nil
}

func (s *Service) forgetRefusedStreamKeys() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusals.streamKeys = nil
}

// refuse logs that a broadcast is turned away and remembers what the streamer
// can do something about.
func (s *Slot) refuse(conn net.Conn, err error) {
	const message = "Refused the broadcast from %s: %s"
	if s.onRefused == nil && errors.Is(err, ErrAlreadyLive) {
		log.Errorln("stream already running; can not overtake an existing stream from", conn.RemoteAddr().String())
	} else if s.onRefused == nil {
		log.Errorf(message, conn.RemoteAddr(), err)
	} else {
		// Creators can't fill the log of the operator with what they do wrong.
		log.Debugf(message, conn.RemoteAddr(), err)
		s.onRefused(err)
	}
	if !errors.Is(err, ErrNoVideo) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusedVideo = &Refusal{Address: hostOf(conn), Time: time.Now()}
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
