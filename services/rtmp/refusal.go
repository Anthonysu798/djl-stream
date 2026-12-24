package rtmp

import (
	"errors"
	"net"
	"time"

	log "github.com/sirupsen/logrus"
)

// RefusalReason says why a broadcast was turned away.
type RefusalReason string

const (
	// RefusedStreamKey means that the stream key is not one of this server's.
	RefusedStreamKey RefusalReason = "streamKey"
	// RefusedVideo means that nothing came in that can be shown as video.
	RefusedVideo RefusalReason = "video"
)

// refusedError is the error of a broadcast that is turned away because of what
// the broadcasting software sent.
type refusedError struct {
	reason  RefusalReason
	message string
}

func (e *refusedError) Error() string { return e.message }

// Refusal is a broadcast that was turned away.
type Refusal struct {
	Reason  RefusalReason
	Address string
	Time    time.Time
}

// LastRefusal returns the last broadcast that was turned away, or nil when one
// went live since.
func (s *Service) LastRefusal() *Refusal {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.refusal
}

func (s *Service) setRefusal(refusal *Refusal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refusal = refusal
}

// refuse logs that a broadcast is turned away and remembers why.
func (s *Service) refuse(conn net.Conn, err error) {
	log.Errorf("Refused the broadcast from %s: %s", conn.RemoteAddr(), err)

	var refused *refusedError
	if !errors.As(err, &refused) {
		return
	}
	address, _, splitErr := net.SplitHostPort(conn.RemoteAddr().String())
	if splitErr != nil {
		address = conn.RemoteAddr().String()
	}
	s.setRefusal(&Refusal{Reason: refused.reason, Address: address, Time: time.Now()})
}
