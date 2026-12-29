// Package announcements writes to everybody with an account on behalf of the
// operator: about a change of the terms, or a breach. The emails are sent one by
// one in the background, and go on after a restart.
package announcements

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/announcementrepository"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	maxSubjectRunes = 150
	maxBodyRunes    = 10_000
	// mostPerHour is one in a second.
	mostPerHour = 3600
	mostPerDay  = 100_000

	// listKept is how long it is known who got an announcement.
	listKept      = 90 * 24 * time.Hour
	cleanInterval = 24 * time.Hour
	// longestSleep is when a paused announcement looks at the clock again.
	longestSleep = time.Hour

	// failuresInARow are taken for a problem of the mail server, such as a limit
	// for each day, and not of the people.
	failuresInARow = 5
	// retryAfter is for a problem of the database.
	retryAfter = time.Minute
)

// Problem is why a draft is refused. The admin shows it.
type Problem struct {
	Field, Message string
}

func (p *Problem) Error() string { return p.Message }

// Mailer sends one email.
type Mailer interface {
	Enabled() bool
	Send(to, subject, body string) error
}

// Site is what the emails say about who sends them.
type Site interface {
	GetServerURL() string
	GetPlatformSettings() models.PlatformSettings
}

// Deps are what the service needs.
type Deps struct {
	Repository *announcementrepository.Repository
	Mailer     Mailer
	Site       Site
	// SiteName is what visitors know the site as.
	SiteName func() string
}

// Service writes to people.
type Service struct {
	Deps
	// changed wakes up the sending when there is something else to do.
	changed chan struct{}
	sending sync.WaitGroup
	cancel  context.CancelFunc
	// hour is shorter in tests, and now another day.
	hour time.Duration
	now  func() time.Time
	// failures counts those in a row.
	failures int
}

// New returns a Service.
func New(deps Deps) *Service {
	return &Service{Deps: deps, changed: make(chan struct{}, 1), cancel: func() {}, hour: time.Hour, now: time.Now}
}

// Start goes on with what was being sent when the server ended.
func (s *Service) Start(ctx context.Context) error {
	if err := s.Repository.GiveUpInterrupted(); err != nil {
		return err
	}
	s.clean()
	ctx, s.cancel = context.WithCancel(ctx)
	context.AfterFunc(ctx, utils.RunEvery(cleanInterval, s.clean))
	s.sending.Go(func() { s.run(ctx) })
	return nil
}

// clean forgets who got the announcements that ended long ago.
func (s *Service) clean() {
	if err := s.Repository.DeleteLists(s.now().Add(-listKept)); err != nil {
		log.Errorln("unable to delete who got an old announcement:", err)
	}
}

// Stop waits until the email that is on its way is sent, or ctx ends.
func (s *Service) Stop(ctx context.Context) {
	s.cancel()
	stopped := make(chan struct{})
	go func() {
		s.sending.Wait()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-ctx.Done():
	}
}

func (s *Service) run(ctx context.Context) {
	for {
		wait, busy := s.step()
		if !busy {
			// Until there is something to do.
			wait = math.MaxInt64
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-s.changed:
			timer.Stop()
		case <-timer.C:
		}
	}
}

// step sends the next email if it is time for it. It returns how long to wait
// for the one after that, or false when there is nothing to send.
func (s *Service) step() (wait time.Duration, busy bool) {
	announcement, err := s.Repository.Current()
	if err != nil {
		log.Errorln("unable to read the announcement:", err)
		return retryAfter, true
	}
	if announcement == nil {
		return 0, false
	}
	pause := s.hour / time.Duration(max(announcement.PerHour, 1))
	// More than a pause means that the clock was set back. Waiting for it could take
	// days.
	if early := announcement.LastAttemptAt.Add(pause).Sub(s.now()); early > 0 && early <= pause {
		return early, true
	}
	if err := s.addPause(announcement); err != nil {
		log.Errorln("unable to read how many emails were sent today:", err)
		return retryAfter, true
	}
	if announcement.PausedUntil != nil {
		return min(announcement.PausedUntil.Sub(s.now()), longestSleep), true
	}

	recipient, err := s.Repository.Next(announcement.ID, s.now())
	if err == nil && recipient == nil {
		if err = s.Repository.Finish(announcement.ID); err == nil {
			log.Infoln("The announcement was sent to everybody.")
			return 0, false
		}
	}
	if err != nil {
		log.Errorln("unable to go on with the announcement:", err)
		return retryAfter, true
	}

	if err := s.sendTo(announcement, recipient); err != nil {
		log.Errorln("unable to store how far the announcement is:", err)
		return retryAfter, true
	}
	return pause, true
}

// addPause sets until when an announcement waits, if the limit of the day is
// reached. The mail provider has one, and the codes for signing up and for new
// passwords need what is left of it.
func (s *Service) addPause(announcement *announcementrepository.Announcement) error {
	if announcement.State != announcementrepository.Sending {
		return nil
	}
	now := s.now().UTC()
	sent, err := s.Repository.SentOn(now)
	if err != nil || sent < announcement.PerDay {
		return err
	}
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
	announcement.PausedUntil = &tomorrow
	return nil
}

func (s *Service) byID(id string) (*announcementrepository.Announcement, error) {
	announcement, err := s.Repository.ByID(id)
	if err != nil {
		return nil, err
	}
	return announcement, s.addPause(announcement)
}

func (s *Service) sendTo(announcement *announcementrepository.Announcement, recipient *announcementrepository.Recipient) error {
	problem := s.Mailer.Send(recipient.Email, announcement.Subject, s.withSender(announcement.Body))

	outcome, text := announcementrepository.Sent, ""
	switch {
	case problem == nil:
		s.failures = 0
	case errors.Is(problem, mailer.ErrMayHaveArrived):
		outcome, text = announcementrepository.Unsure, problem.Error()
		s.failures++
	default:
		outcome, text = announcementrepository.Failed, problem.Error()
		s.failures++
	}
	if err := s.Repository.SetOutcome(announcement.ID, recipient.AccountID, outcome, text); err != nil {
		return err
	}
	if s.failures < failuresInARow && !errors.Is(problem, mailer.ErrNotConfigured) {
		return nil
	}
	s.failures = 0
	log.Warnln("The announcement was stopped, because the emails can't be sent:", text)
	return s.Repository.Stop(announcement.ID, text)
}

// withSender adds who writes and why. People have to be able to tell.
func (s *Service) withSender(body string) string {
	lines := []string{strings.TrimRight(body, "\n"), "", "-- ", strings.TrimSpace(s.SiteName() + " " + s.Site.GetServerURL())}
	operator := s.Site.GetPlatformSettings().Operator
	for _, line := range []string{operator.Name, operator.Address, operator.Contact} {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(append(lines, "", "You get this email because you have an account there. It is not advertising."), "\n") + "\n"
}

// Latest returns the latest announcements, the newest first.
func (s *Service) Latest() ([]announcementrepository.Announcement, error) {
	latest, err := s.Repository.Latest()
	if err != nil {
		return nil, err
	}
	for i := range latest {
		if err := s.addPause(&latest[i]); err != nil {
			return nil, err
		}
	}
	return latest, nil
}

// Deliveries returns what is known about the emails to one account.
func (s *Service) Deliveries(accountID string) ([]announcementrepository.Delivery, error) {
	return s.Repository.Deliveries(accountID)
}

// Audience returns how many people there are to write to.
func (s *Service) Audience() (announcementrepository.Audience, error) {
	return s.Repository.Audience()
}

// Test sends an announcement to one address.
func (s *Service) Test(to, subject, body string) error {
	subject, body, err := clean(subject, body)
	if err != nil {
		return err
	}
	return s.Mailer.Send(to, subject, s.withSender(body))
}

// Begin starts to write to everybody.
func (s *Service) Begin(draft announcementrepository.Draft) (*announcementrepository.Announcement, error) {
	var err error
	if draft.Subject, draft.Body, err = clean(draft.Subject, draft.Body); err != nil {
		return nil, err
	}
	if err := s.mayStart(draft.PerHour, draft.PerDay); err != nil {
		return nil, err
	}
	announcement, err := s.Repository.Add(draft)
	if err != nil {
		return nil, err
	}
	log.Infof("Writing to %d people with an account, %d in an hour and %d in a day.", announcement.Waiting, draft.PerHour, draft.PerDay)
	s.wake()
	return announcement, s.addPause(announcement)
}

// Halt stops writing to people. An email that is on its way still arrives.
func (s *Service) Halt(id string) (*announcementrepository.Announcement, error) {
	if err := s.Repository.Stop(id, ""); err != nil {
		return nil, err
	}
	s.wake()
	return s.byID(id)
}

// Resume goes on, and tries again where it surely failed.
func (s *Service) Resume(id string, perHour, perDay int) (*announcementrepository.Announcement, error) {
	if err := s.mayStart(perHour, perDay); err != nil {
		return nil, err
	}
	if err := s.Repository.Resume(id, perHour, perDay); err != nil {
		return nil, err
	}
	s.wake()
	return s.byID(id)
}

func (s *Service) mayStart(perHour, perDay int) error {
	if perHour < 1 || perHour > mostPerHour {
		return &Problem{Field: "perHour", Message: fmt.Sprintf("Choose a number from 1 to %d.", mostPerHour)}
	}
	if perDay < 1 || perDay > mostPerDay {
		return &Problem{Field: "perDay", Message: fmt.Sprintf("Choose a number from 1 to %d.", mostPerDay)}
	}
	if !s.Mailer.Enabled() {
		return mailer.ErrNotConfigured
	}
	return nil
}

func (s *Service) wake() {
	select {
	case s.changed <- struct{}{}:
	default:
	}
}

func clean(subject, body string) (cleanSubject, cleanBody string, err error) {
	subject = strings.TrimSpace(subject)
	body = strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
	if length := utf8.RuneCountInString(subject); length == 0 || length > maxSubjectRunes || strings.ContainsFunc(subject, isControl) {
		return "", "", &Problem{Field: "subject", Message: fmt.Sprintf("Enter a subject with at most %d characters.", maxSubjectRunes)}
	}
	if length := utf8.RuneCountInString(body); length == 0 || length > maxBodyRunes {
		return "", "", &Problem{Field: "body", Message: fmt.Sprintf("Enter a text with at most %d characters.", maxBodyRunes)}
	}
	return subject, body, nil
}

func isControl(r rune) bool {
	return r < ' ' || r == 0x7f
}
