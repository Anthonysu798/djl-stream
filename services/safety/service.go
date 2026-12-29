// Package safety is for the operator of a public site: who is kept out, what the
// operator did, and an email when a report can't wait.
package safety

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"sync"
	"time"
	"unicode"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/safetyrepository"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	cleanInterval = 24 * time.Hour
	// broadcastAddressDays is how long the address of a stream can be of use for a
	// record.
	broadcastAddressDays = 90
	// maxNoteLength is how much is kept of a note, in characters.
	maxNoteLength = 1000
)

// Errors that say why something was refused.
var (
	ErrAlreadyBlocked = safetyrepository.ErrAlreadyBlocked
	ErrNotBlocked     = safetyrepository.ErrNotBlocked
	ErrTooManyBlocked = safetyrepository.ErrTooManyBlocked
	// ErrSource is for something that is neither a domain nor an address.
	ErrSource = errors.New("this is not a domain, an address or a range")
	// ErrSourceTooLarge is for a range that would keep out much of the world.
	ErrSourceTooLarge = errors.New("this range is too large")
	// ErrSourceIsProxy is for the operator's own proxy. Everybody behind it whose
	// address did not get through would be kept out.
	ErrSourceIsProxy = errors.New("this has the address of a proxy of this site")
)

// Deps are what the service needs.
type Deps struct {
	Repository       *safetyrepository.Repository
	Accounts         *accountrepository.Repository
	ConfigRepository configrepository.ConfigRepository
	Mailer           *mailer.Service
	// HasProxy tells whether a range has an address of the operator's own proxies.
	// Without it there are none.
	HasProxy func(netip.Prefix) bool
}

// Service helps the operator to keep the site safe.
type Service struct {
	repository       *safetyrepository.Repository
	accounts         *accountrepository.Repository
	configRepository configrepository.ConfigRepository
	mailer           *mailer.Service
	hasProxy         func(netip.Prefix) bool
	now              func() time.Time

	// alarm is for urgent reports, notices for copyright notices.
	alarm, notices alarm
}

var _ models.Gate = (*Service)(nil)

// New returns a Service. Call Start before using it.
func New(deps Deps) *Service {
	return &Service{
		repository:       deps.Repository,
		accounts:         deps.Accounts,
		configRepository: deps.ConfigRepository,
		mailer:           deps.Mailer,
		hasProxy:         deps.HasProxy,
		now:              time.Now,
		alarm:            alarm{pause: alarmPause, after: time.AfterFunc},
		notices:          alarm{pause: noticePause, after: time.AfterFunc},
	}
}

// Start forgets what is old, now and every day until ctx ends.
func (s *Service) Start(ctx context.Context) error {
	s.clean()
	context.AfterFunc(ctx, utils.RunEvery(cleanInterval, s.clean))
	context.AfterFunc(ctx, s.alarm.stop)
	context.AfterFunc(ctx, s.notices.stop)
	return nil
}

// clean keeps what the operator did and the reports that were handled for one
// year, and the addresses that streams came from for 90 days after their end.
func (s *Service) clean() {
	aYearAgo := s.now().AddDate(-1, 0, 0)
	if err := s.repository.DeleteActionsBefore(aYearAgo); err != nil {
		log.Errorln("unable to forget old actions of the operator:", err)
	}
	if err := s.repository.DeleteReportsHandledBefore(aYearAgo); err != nil {
		log.Errorln("unable to delete reports that were handled long ago:", err)
	}
	if err := s.repository.ClearAddressesOfBroadcastsBefore(s.now().AddDate(0, 0, -broadcastAddressDays)); err != nil {
		log.Errorln("unable to forget the addresses of old broadcasts:", err)
	}
}

// Note writes down what the operator did. That it can't be stored is no reason to
// take back what was done.
func (s *Service) Note(action models.AdminAction) {
	action.CreatedAt = s.now()
	action.Note = cleanNote(action.Note, maxNoteLength)
	if err := s.repository.AddAction(action); err != nil {
		log.Errorf("unable to write down that the operator did this: %s of %s: %v", action.Action, action.Target, err)
	}
}

// cleanNote makes one line of a note and shortens it to a number of characters.
func cleanNote(note string, length int) string {
	note = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case !unicode.IsPrint(r) && !unicode.Is(unicode.Cf, r):
			return -1
		// These turn the text around them into something else.
		case (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069):
			return -1
		}
		return r
	}, strings.ToValidUTF8(note, ""))), " ")
	if characters := []rune(note); len(characters) > length {
		note = string(characters[:length])
	}
	return note
}

// Actions returns some of what the operator did, the latest first, and how much
// there is.
func (s *Service) Actions(offset, limit int) ([]models.AdminAction, int, error) {
	return s.repository.Actions(offset, limit)
}

// alarm limits how often the operator gets an email.
type alarm struct {
	pause time.Duration
	// after is time.AfterFunc, except in tests.
	after func(time.Duration, func()) *time.Timer

	mu   sync.Mutex
	last time.Time
	// next is set while an email waits for the pause to end.
	next    *time.Timer
	stopped bool
}

func (a *alarm) stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stopped = true
	if a.next != nil {
		a.next.Stop()
	}
}
