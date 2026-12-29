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
	"slices"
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

	// noticesPerHour is for one address, and noticesPerNetwork for an IPv6 /32.
	// Whoever has more to send can write an email. All visitors share the third one
	// while addresses may be made up, see utils.RateLimitKeys. That is not so on a
	// site that is set up like in the guide.
	noticesPerHour       = 5
	noticesPerNetwork    = 200
	sharedNoticesPerHour = 60
	// announcedPerHour is how many notices of everybody together the operator hears
	// about by email. Those after it are only in the list.
	announcedPerHour = 100
	// everybody is the key for that.
	everybody = "everybody"
	// maxWaiting is how many notices from the form can wait for the operator. It
	// only keeps the disk from filling up. Visitors whose address may be made up get
	// half of it, so that they can't close the form for the others.
	maxWaiting       = 2000
	maxWaitingShared = maxWaiting / 2

	// daysAfterHandling is how long a notice stays at least once there is nothing
	// left to do about it, if that took longer than the law wants it kept.
	daysAfterHandling = 30

	// daysOfSpam is how long the operator still sees that a notice was thrown out as
	// spam. Its text goes at once, or somebody could fill the disk with it.
	daysOfSpam = 30

	// badProofs are the requests of one address with a proof that does not count,
	// within badProofPeriod. An honest browser has one now and then, when somebody
	// took long to fill in the form.
	badProofs      = 20
	badProofPeriod = 15 * time.Minute

	// maxSpam is how many notices the operator can throw out at once.
	maxSpam = 100

	// spamReason is what the operator reads later about a notice thrown out as spam.
	spamReason = "Spam"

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
	// ErrTooManyAtOnce is for more notices than the operator can throw out in one go.
	ErrTooManyAtOnce = errors.New("these are too many notices at once")
	// ErrCourtTooLate is for a court case that the operator hears about after the
	// time that the law gives the claimant to say so.
	ErrCourtTooLate = errors.New("the time to tell about a court case is over")
	// ErrInCourt is for a notice that is about a court case, so that it can't be spam.
	ErrInCourt = errors.New("this notice is about a court case")
	// ErrNothingToTell is for a claimant who has heard already, or does not have
	// to.
	ErrNothingToTell = errors.New("the claimant does not have to hear anything")
)

// UnfinishedError is returned when something was done and only what comes after it
// failed. The operator must not do it again, and Left says what to do instead.
type UnfinishedError struct {
	Notice models.CopyrightNotice
	Left   string
	err    error
}

func (e *UnfinishedError) Error() string { return e.Left + " (" + e.err.Error() + ")" }

func (e *UnfinishedError) Unwrap() error { return e.err }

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

	notices, networks *utils.RateLimiter
	// worthless counts the requests with a bad proof.
	worthless *utils.RateLimiter
	// announced counts the notices of everybody.
	announced *utils.RateLimiter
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
		networks:         utils.NewRateLimiter(noticesPerNetwork, 0, time.Hour),
		worthless:        utils.NewRateLimiter(badProofs, 0, badProofPeriod),
		announced:        utils.NewRateLimiter(announcedPerHour, 0, time.Hour),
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
	if s.worthless.Exhausted(utils.RateLimitKey(r)) {
		return "", accounts.ErrTooManyAttempts
	}
	happenedAt, err := s.checkForm(r, &form)
	if err != nil {
		return "", err
	}
	if err := s.mayAsk(r, form.Proof); err != nil {
		return "", err
	}
	// Only now, so that finding out which channels there are costs a proof each time.
	handle, accountID, err := s.findChannel(form.Channel)
	if err != nil {
		return "", err
	}
	if !form.ChannelGone {
		if err := s.isPublic(accountID, handle); err != nil {
			return "", err
		}
	} else if accountID != "" {
		// The claimant reads it in the letters, and how the owner writes it would say
		// that a suspended channel is there.
		handle = form.Channel
	}
	added, err := s.add(models.CopyrightNotice{
		Source:        models.CopyrightNoticeByForm,
		ReceivedAt:    s.now(),
		Claimant:      form.Name,
		ClaimantEmail: form.Email,
		Channel:       handle,
		AccountID:     accountID,
		HappenedAt:    &happenedAt,
		Content:       s.write(form, handle, happenedAt),
	})
	if err != nil {
		return "", err
	}
	if s.announced.Allow(everybody) {
		s.alarm.NewCopyrightNotice()
	}
	return added.Reference, nil
}

// mayAsk checks the proof and the limits of a visitor. The database has a single
// connection, so nothing asks it before the proof is checked.
func (s *Service) mayAsk(r *http.Request, proof botguard.Solution) error {
	addresses, network := utils.RateLimitKeys(r), utils.RateLimitNetworkKey(r)
	if slices.ContainsFunc(addresses, s.notices.Exhausted) || s.networks.Exhausted(network) {
		return ErrTooManyNotices
	}
	if s.guard.Verify(proof) != nil {
		s.worthless.Allow(utils.RateLimitKey(r))
		return accounts.ErrProofInvalid
	}
	for _, address := range addresses {
		if !s.notices.Allow(address) {
			return ErrTooManyNotices
		}
	}
	if !s.networks.Allow(network) {
		return ErrTooManyNotices
	}

	limit := maxWaiting
	if slices.Contains(addresses, "") {
		limit = maxWaitingShared
	}
	waiting, err := s.repository.CountWaiting()
	if err == nil && waiting >= limit {
		log.Warnf("%d copyright notices wait for the operator, so the form does not take more.", waiting)
		return ErrTooManyNotices
	}
	return err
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
	return s.afterwards(added)
}

func (s *Service) add(notice models.CopyrightNotice) (*models.CopyrightNotice, error) {
	notice.Reference = newReference()
	notice.KeepUntil = models.CopyrightRecordUntil(notice.ReceivedAt, false)
	added, err := s.repository.Add(notice)
	if errors.Is(err, models.ErrAccountNotFound) {
		return nil, ErrChannelUnknown
	}
	return added, err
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
	// language is that of the account, or empty.
	language string
}

// Details are everything about one notice.
type Details struct {
	models.CopyrightNotice
	// Owner is nil when nobody is known.
	Owner *Owner
	// OwnerLetter is what the owner gets when the notice is forwarded. It stays until
	// the claimant was told, because it can turn out that it did not arrive. It is nil
	// after that and when it is not possible.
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
	canBeSent := notice.State == models.CopyrightNoticeNew || (notice.State == models.CopyrightNoticeForwarded && notice.Untold())
	if canBeSent && owner != nil {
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
		return &Owner{AccountID: account.ID, Username: account.Username, SignedUpAt: account.CreatedAt.UTC(), email: account.Email, language: account.Language}, nil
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
	return &Owner{Username: snapshot.Account.Username, SignedUpAt: snapshot.Account.SignedUpAt, email: snapshot.Account.Email, language: snapshot.Account.Language}, nil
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
	var unsure error
	if !byHand {
		letter := s.ownerLetter(notice, owner)
		unsure = s.mailer.Send(letter.To, letter.Subject, letter.Body)
		if unsure != nil && !errors.Is(unsure, mailer.ErrMayHaveArrived) {
			return nil, &MailError{unsure}
		}
	}
	if err := s.setHandled(notice, models.CopyrightNoticeForwarded, "", true); err != nil {
		if byHand {
			return nil, err
		}
		return nil, &UnfinishedError{*notice, "The owner of the channel got the email, but the site could not store that. Open the notice again and choose “I sent it myself”, or the owner gets it twice.", err}
	}
	if unsure != nil {
		// The claimant hears about it once somebody knows.
		return nil, &UnfinishedError{*notice, "The mail server did not say whether it took the email to the owner of the channel, so it may have arrived. It counts as sent. Ask the owner whether it is there, and send it yourself if not. Then tell the sender of the notice.", unsure}
	}
	return s.tellAfterwards(notice)
}

// setHandled stores what became of a notice, and changes notice as well. A notice
// that nobody has to hear about is spam: it loses its text at once, and what is left
// of it soon. It takes its record along.
func (s *Service) setHandled(notice *models.CopyrightNotice, state models.CopyrightNoticeState, reason string, tellClaimant bool) error {
	now := s.now()
	until := s.keptAfter(notice, now)
	if !tellClaimant {
		if notice.CourtAt != nil {
			return ErrInCourt
		}
		until = now.AddDate(0, 0, daysOfSpam)
	}
	err := s.repository.SetHandled(notice.ID, copyrightrepository.Handled{
		State: state, At: now, Reason: reason, TellClaimant: tellClaimant, KeepUntil: until, IsSpam: !tellClaimant,
	})
	if err != nil {
		return err
	}
	notice.State, notice.HandledAt, notice.Reason, notice.TellClaimant, notice.KeepUntil = state, &now, reason, tellClaimant, until
	return nil
}

// keptAfter returns until when a notice stays that was handled now.
func (s *Service) keptAfter(notice *models.CopyrightNotice, now time.Time) time.Time {
	if atLeast := now.AddDate(0, 0, daysAfterHandling); atLeast.After(notice.KeepUntil) {
		return atLeast
	}
	return notice.KeepUntil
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
	if err := s.setHandled(notice, models.CopyrightNoticeRefused, reason, tellClaimant); err != nil {
		return nil, err
	}
	return s.tellAfterwards(notice)
}

// Spam throws out several notices at once without a word to anybody, and returns
// those that were still new. It does nothing when one of them is about a court case.
func (s *Service) Spam(ids []string) ([]models.CopyrightNotice, error) {
	if len(ids) > maxSpam {
		return nil, ErrTooManyAtOnce
	}
	s.handling.Lock()
	defer s.handling.Unlock()

	// First all of them are read, so that nothing is done when one is no spam.
	notices := make([]*models.CopyrightNotice, 0, len(ids))
	for _, id := range ids {
		notice, err := s.repository.Notice(id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if notice.State != models.CopyrightNoticeNew {
			continue
		}
		if notice.CourtAt != nil {
			return nil, ErrInCourt
		}
		notices = append(notices, notice)
	}

	done := make([]models.CopyrightNotice, 0, len(notices))
	for _, notice := range notices {
		err := s.setHandled(notice, models.CopyrightNoticeRefused, spamReason, false)
		if errors.Is(err, ErrHandled) {
			continue
		}
		if err != nil {
			// What was done so far stays done.
			return done, err
		}
		done = append(done, *notice)
	}
	return done, nil
}

// afterwards returns a notice after something was done with it.
func (s *Service) afterwards(notice *models.CopyrightNotice) (*Details, error) {
	details, err := s.Notice(notice.ID)
	if err != nil {
		return nil, &UnfinishedError{*notice, "This was done, but the site could not show the notice again. Open it again to see whether there is something left to do.", err}
	}
	return details, nil
}

// tellAfterwards tells the claimant what became of a notice, if that is possible.
// What was done stays done if not: the notice stays open until the claimant knows.
func (s *Service) tellAfterwards(notice *models.CopyrightNotice) (*Details, error) {
	details, err := s.afterwards(notice)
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
	return s.afterwards(notice)
}

func (s *Service) tell(details *Details) error {
	letter := details.ClaimantLetter
	unsure := s.mailer.Send(letter.To, letter.Subject, letter.Body)
	if unsure != nil && !errors.Is(unsure, mailer.ErrMayHaveArrived) {
		return &MailError{unsure}
	}
	if err := s.setTold(details); err != nil {
		return &UnfinishedError{details.CopyrightNotice, "The sender of the notice got the email, but the site could not store that. Open the notice again and choose “I sent it myself”, or the sender gets it twice.", err}
	}
	if unsure != nil {
		return &UnfinishedError{details.CopyrightNotice, "The mail server did not say whether it took the email to the sender of the notice, so it may have arrived. It counts as sent. Ask the sender whether it is there.", unsure}
	}
	return nil
}

func (s *Service) setTold(details *Details) error {
	now := s.now()
	return s.repository.SetTold(details.ID, now, s.keptAfter(&details.CopyrightNotice, now))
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
		err = s.setTold(details)
	} else {
		err = s.tell(details)
	}
	if err != nil {
		return nil, err
	}
	return s.afterwards(&details.CopyrightNotice)
}

// Court keeps a notice and its record for a year from the day it was received,
// because the claimant went to court and said so within the six months.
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
	now := s.now()
	if now.After(models.CopyrightRecordUntil(notice.ReceivedAt, false)) {
		return nil, ErrCourtTooLate
	}
	until := models.CopyrightRecordUntil(notice.ReceivedAt, true)
	notice.CourtAt = &now
	record, err := s.keepRecord(notice)
	if err != nil {
		return nil, err
	}
	if record != nil && record.KeepUntil.Before(until) {
		if _, err := s.accounts.ExtendRecord(record.ID, until); err != nil {
			return nil, err
		}
	}
	if notice.KeepUntil.After(until) {
		until = notice.KeepUntil
	}
	if err := s.repository.SetCourt(id, now, until); err != nil {
		return nil, err
	}
	return s.afterwards(notice)
}

// keepRecord returns the record that says whose channel a notice is about, and
// makes it if there is none yet. There is none without an account, or when the time
// for which the law wants it is over.
func (s *Service) keepRecord(notice *models.CopyrightNotice) (*models.AccountRecord, error) {
	record, _, err := s.accounts.Record(notice.RecordID)
	if err == nil || !errors.Is(err, models.ErrRecordNotFound) {
		return record, err
	}
	until := models.CopyrightRecordUntil(notice.ReceivedAt, notice.CourtAt != nil)
	if notice.AccountID == "" || !until.After(s.now()) {
		return nil, nil
	}
	record, err = s.accounts.KeepOwnerRecord(notice.AccountID, "Copyright notice "+notice.Reference, until)
	if errors.Is(err, models.ErrAccountNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return record, s.repository.SetRecord(notice.ID, record.ID)
}
