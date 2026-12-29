// Package copyright handles notices of claimed infringement the way sections 41.25
// and 41.26 of the Canadian Copyright Act ask for it. A notice waits until the
// operator has read it. The owner of the channel then gets it by email, a record
// keeps who that is, and the claimant hears that it was forwarded, but never to
// whom.
package copyright

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/copyrightrepository"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	cleanInterval = 24 * time.Hour

	// noticesPerHour is for one address. Whoever has more to send can write an
	// email. All visitors share the other one while addresses may be made up, see
	// utils.RateLimitKeys.
	noticesPerHour       = 5
	sharedNoticesPerHour = 60

	// referenceSigns has nothing that looks like something else.
	referenceSigns  = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	referenceLength = 8
)

// The reasons for refusing something.
var (
	ErrNotFound = models.ErrCopyrightNoticeNotFound
	ErrHandled  = copyrightrepository.ErrHandled
	// ErrNoOwner is for a channel that never was, that is the server's own, or
	// whose owner is not known anymore.
	ErrNoOwner = errors.New("there is nobody to forward this notice to")
	// ErrNothingToTell is for a claimant who has heard already, or does not have
	// to.
	ErrNothingToTell = errors.New("the claimant does not have to hear anything")
)

// MailError is returned when the mail server did not take an email. Its text says
// nothing about the address.
type MailError struct{ err error }

func (e *MailError) Error() string { return e.err.Error() }

func (e *MailError) Unwrap() error { return e.err }

// Alarm tells the operator that there is something to do.
type Alarm interface {
	NewCopyrightNotice()
}

// Deps are what the service needs.
type Deps struct {
	Repository       *copyrightrepository.Repository
	Accounts         *accounts.Service
	ConfigRepository configrepository.ConfigRepository
	Mailer           *mailer.Service
	Guard            *botguard.Service
	Alarm            Alarm
}

// Service handles notices about copyright.
type Service struct {
	repository       *copyrightrepository.Repository
	accounts         *accounts.Service
	configRepository configrepository.ConfigRepository
	mailer           *mailer.Service
	guard            *botguard.Service
	alarm            Alarm
	now              func() time.Time

	notices *utils.RateLimiter
	// handling keeps two requests from sending the same email.
	handling sync.Mutex
}

// New returns a Service. Call Start before using it.
func New(deps Deps) *Service {
	return &Service{
		repository:       deps.Repository,
		accounts:         deps.Accounts,
		configRepository: deps.ConfigRepository,
		mailer:           deps.Mailer,
		guard:            deps.Guard,
		alarm:            deps.Alarm,
		now:              time.Now,
		notices:          utils.NewRateLimiter(noticesPerHour, sharedNoticesPerHour, time.Hour),
	}
}

// Start deletes the notices whose time is over, now and every day until ctx ends.
func (s *Service) Start(ctx context.Context) error {
	s.clean()
	context.AfterFunc(ctx, utils.RunEvery(cleanInterval, s.clean))
	return nil
}

func (s *Service) clean() {
	if _, err := s.repository.DeleteExpired(s.now()); err != nil {
		log.Errorln("unable to delete old copyright notices:", err)
	}
}

// Submit takes a notice from somebody who does not need an account, and returns
// the reference that they can ask about it with.
func (s *Service) Submit(r *http.Request, form Form) (string, error) {
	notice, err := s.fromForm(r, form)
	if err != nil {
		return "", err
	}
	addresses := utils.RateLimitKeys(r)
	for _, address := range addresses {
		if s.notices.Exhausted(address) {
			return "", accounts.ErrTooManyAttempts
		}
	}
	if s.guard.Verify(form.Proof) != nil {
		return "", accounts.ErrProofInvalid
	}
	for _, address := range addresses {
		if !s.notices.Allow(address) {
			return "", accounts.ErrTooManyAttempts
		}
	}
	added, err := s.add(notice)
	if err != nil {
		return "", err
	}
	s.alarm.NewCopyrightNotice()
	return added.Reference, nil
}

// Enter takes a notice that came to the operator in another way.
func (s *Service) Enter(r *http.Request, entry Entry) (*Details, error) {
	notice, err := s.fromEntry(r, entry)
	if err != nil {
		return nil, err
	}
	added, err := s.add(notice)
	if err != nil {
		return nil, err
	}
	return s.Notice(added.ID)
}

func (s *Service) add(notice models.CopyrightNotice) (*models.CopyrightNotice, error) {
	notice.Reference = newReference()
	// Six months that begin on the day it was received.
	notice.KeepUntil = notice.ReceivedAt.AddDate(0, 6, 0)
	return s.repository.Add(notice)
}

func newReference() string {
	signs := make([]byte, referenceLength)
	for i := range signs {
		// It never fails, see crypto/rand.
		at, _ := rand.Int(rand.Reader, big.NewInt(int64(len(referenceSigns))))
		signs[i] = referenceSigns[at.Int64()]
	}
	return "CN-" + string(signs[:4]) + "-" + string(signs[4:])
}

// Notices returns some of the notices and how many there are. Those that the
// operator has to do something about come first.
func (s *Service) Notices(offset, limit int) ([]models.CopyrightNotice, int, error) {
	return s.repository.Notices(offset, limit)
}

// CountOpen returns how many notices the operator has to do something about.
func (s *Service) CountOpen() (int, error) {
	return s.repository.CountOpen()
}

// Owner is whose channel a notice is about. Only the operator sees it.
type Owner struct {
	// AccountID is empty once the account was deleted. The rest is then from the
	// record.
	AccountID  string
	Username   string
	SignedUpAt time.Time
	email      string
}

// Details are everything about one notice.
type Details struct {
	models.CopyrightNotice
	// Owner is nil when nobody is known.
	Owner *Owner
	// OwnerLetter is what the owner gets when the notice is forwarded. It is nil
	// when that is done or not possible.
	OwnerLetter *Letter
	// ClaimantLetter is what the claimant still has to get, or nil.
	ClaimantLetter *Letter
	CanSendEmail   bool
	// MailProblem is why the claimant did not get an email right now.
	MailProblem string
}

// Notice returns everything about a notice.
func (s *Service) Notice(id string) (*Details, error) {
	notice, err := s.repository.Notice(id)
	if err != nil {
		return nil, err
	}
	details := &Details{CopyrightNotice: *notice, CanSendEmail: s.mailer.Enabled()}
	owner, err := s.ownerOf(notice)
	if err != nil && !errors.Is(err, ErrNoOwner) {
		return nil, err
	}
	details.Owner = owner
	if notice.State == models.CopyrightNoticeNew && owner != nil {
		details.OwnerLetter = s.ownerLetter(notice, owner)
	}
	if notice.Untold() {
		details.ClaimantLetter = s.claimantLetter(notice)
	}
	return details, nil
}

// ownerOf returns who had the channel when the notice came, not who has the name
// now. When the account is gone, the record knows.
func (s *Service) ownerOf(notice *models.CopyrightNotice) (*Owner, error) {
	if notice.AccountID == "" {
		return nil, ErrNoOwner
	}
	account, err := s.accounts.AccountByID(notice.AccountID)
	if err == nil {
		return &Owner{AccountID: account.ID, Username: account.Username, SignedUpAt: account.CreatedAt.UTC(), email: account.Email}, nil
	}
	if !errors.Is(err, models.ErrAccountNotFound) {
		return nil, err
	}
	_, content, err := s.accounts.Record(notice.RecordID)
	if errors.Is(err, models.ErrRecordNotFound) {
		return nil, ErrNoOwner
	}
	if err != nil {
		return nil, err
	}
	var snapshot accountrepository.Snapshot
	if err := json.Unmarshal(content, &snapshot); err != nil {
		return nil, fmt.Errorf("the record of a copyright notice: %w", err)
	}
	return &Owner{Username: snapshot.Account.Username, SignedUpAt: snapshot.Account.SignedUpAt, email: snapshot.Account.Email}, nil
}

// Forward sends a new notice to the owner of the channel and tells the claimant.
// byHand means that the operator has sent it to the owner already.
func (s *Service) Forward(id string, byHand bool) (*Details, error) {
	s.handling.Lock()
	defer s.handling.Unlock()

	notice, err := s.repository.Notice(id)
	if err != nil {
		return nil, err
	}
	if notice.State != models.CopyrightNoticeNew {
		return nil, ErrHandled
	}
	owner, err := s.ownerOf(notice)
	if err != nil {
		return nil, err
	}
	// First, because the owner may delete the account as soon as the email is
	// there.
	if _, err := s.keepRecord(notice); err != nil {
		return nil, err
	}
	if !byHand {
		letter := s.ownerLetter(notice, owner)
		if err := s.mailer.Send(letter.To, letter.Subject, letter.Body); err != nil {
			return nil, &MailError{err}
		}
	}
	if err := s.repository.SetHandled(id, models.CopyrightNoticeForwarded, s.now(), "", true); err != nil {
		return nil, err
	}
	return s.tellAfterwards(id)
}

// Refuse says why a new notice is not forwarded. Without tellClaimant nobody hears
// about it, which is for spam: a notice that the act calls complete needs an answer.
func (s *Service) Refuse(id, reason string, tellClaimant bool) (*Details, error) {
	s.handling.Lock()
	defer s.handling.Unlock()

	notice, err := s.repository.Notice(id)
	if err != nil {
		return nil, err
	}
	if notice.State != models.CopyrightNoticeNew {
		return nil, ErrHandled
	}
	if reason, err = checkText(fieldReason, reason, maxReason, true); err != nil {
		return nil, err
	}
	owner, err := s.ownerOf(notice)
	if err != nil && !errors.Is(err, ErrNoOwner) {
		return nil, err
	}
	if owner != nil && owner.email != "" && strings.Contains(strings.ToLower(reason), strings.ToLower(owner.email)) {
		return nil, ErrReasonTells
	}
	if err := s.repository.SetHandled(id, models.CopyrightNoticeRefused, s.now(), reason, tellClaimant); err != nil {
		return nil, err
	}
	return s.tellAfterwards(id)
}

// tellAfterwards tells the claimant what became of a notice, if that is possible.
// What was done stays done if not: the notice stays open until the claimant knows.
func (s *Service) tellAfterwards(id string) (*Details, error) {
	details, err := s.Notice(id)
	if err != nil || details.ClaimantLetter == nil || details.ClaimantLetter.To == "" || !details.CanSendEmail {
		return details, err
	}
	err = s.tell(details)
	var refused *MailError
	if errors.As(err, &refused) {
		log.Warnln("unable to tell a claimant what became of a notice:", err)
		details.MailProblem = refused.Error()
		return details, nil
	}
	if err != nil {
		return nil, err
	}
	return s.Notice(id)
}

func (s *Service) tell(details *Details) error {
	letter := details.ClaimantLetter
	if err := s.mailer.Send(letter.To, letter.Subject, letter.Body); err != nil {
		return &MailError{err}
	}
	return s.repository.SetTold(details.ID, s.now())
}

// Tell tells the claimant what became of a notice when that did not work before.
// byHand means that the operator has done so already.
func (s *Service) Tell(id string, byHand bool) (*Details, error) {
	s.handling.Lock()
	defer s.handling.Unlock()

	details, err := s.Notice(id)
	if err != nil {
		return nil, err
	}
	if details.ClaimantLetter == nil {
		return nil, ErrNothingToTell
	}
	if byHand {
		err = s.repository.SetTold(id, s.now())
	} else {
		err = s.tell(details)
	}
	if err != nil {
		return nil, err
	}
	return s.Notice(id)
}

// Court keeps a notice and its record for a year from the day it was received,
// because the claimant went to court.
func (s *Service) Court(id string) (*Details, error) {
	s.handling.Lock()
	defer s.handling.Unlock()

	notice, err := s.repository.Notice(id)
	if err != nil {
		return nil, err
	}
	if notice.CourtAt != nil {
		return nil, ErrHandled
	}
	// The year begins after that day.
	until := notice.ReceivedAt.AddDate(1, 0, 1)
	record, err := s.keepRecord(notice)
	if err != nil {
		return nil, err
	}
	if record != nil && record.KeepUntil.Before(until) {
		if _, err := s.accounts.ExtendRecord(record.ID, until); err != nil {
			return nil, err
		}
	}
	if err := s.repository.SetCourt(id, s.now(), until); err != nil {
		return nil, err
	}
	return s.Notice(id)
}

// keepRecord returns the record that says whose channel a notice is about, and
// makes it if there is none yet. Without an account there may be none.
func (s *Service) keepRecord(notice *models.CopyrightNotice) (*models.AccountRecord, error) {
	record, _, err := s.accounts.Record(notice.RecordID)
	if err == nil || !errors.Is(err, models.ErrRecordNotFound) {
		return record, err
	}
	if notice.AccountID == "" {
		return nil, nil
	}
	record, err = s.accounts.KeepRecord(notice.AccountID, models.RecordCopyright, "Copyright notice "+notice.Reference)
	if errors.Is(err, models.ErrAccountNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return record, s.repository.SetRecord(notice.ID, record.ID)
}
