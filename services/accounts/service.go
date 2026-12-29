// Package accounts signs people up and in, and keeps their sessions, profile
// and email address.
package accounts

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/persistence/userrepository"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/services/media"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	// jobsAtOnce bounds how many emails are on their way.
	jobsAtOnce = 32

	secretBytes = 32
)

// Deps are what the service needs.
type Deps struct {
	Repository       *accountrepository.Repository
	UserRepository   userrepository.UserRepository
	ConfigRepository configrepository.ConfigRepository
	Guard            *botguard.Service
	Mailer           *mailer.Service
	Media            *media.Service
	// Gate knows whom the operator keeps out. Without one that is nobody.
	Gate models.Gate
}

// Service knows who has an account.
type Service struct {
	repository       *accountrepository.Repository
	configRepository configrepository.ConfigRepository
	guard            *botguard.Service
	mailer           *mailer.Service
	media            *media.Service
	gate             models.Gate
	chat             Chat

	limiters
	lanes lanes
	// strangers, newcomers and known are for sign-ins from new browsers, for
	// sign-ups, and for people who have been here before.
	strangers, newcomers, known slots

	// nobodysHash is compared with when there is no account, so that the answer
	// takes as long.
	nobodysHash string
	wrongDelay  time.Duration
	// sleep is time.Sleep, except in tests.
	sleep func(time.Duration)

	deviceSecret []byte
	// codeSecret keeps codes from being worked out from their hashes, which
	// have only a million possible inputs. Codes end with a restart.
	codeSecret []byte

	jobs    chan struct{}
	running sync.WaitGroup
}

// New returns a Service. Call SetChat and Start before using it.
func New(deps Deps) *Service {
	secret := make([]byte, secretBytes)
	// It never fails, see crypto/rand.
	_, _ = rand.Read(secret)
	nobodysHash, err := utils.HashPassword(hex.EncodeToString(secret))
	if err != nil {
		log.Errorln("unable to prepare the check of passwords:", err)
	}
	deviceSecret, err := deps.Repository.DeviceSecret()
	if err != nil {
		log.Errorln("unable to read the secret of known browsers, so all are strangers until they sign in again:", err)
		deviceSecret = secret
	}

	return &Service{
		repository:       deps.Repository,
		configRepository: deps.ConfigRepository,
		guard:            deps.Guard,
		mailer:           deps.Mailer,
		media:            deps.Media,
		gate:             deps.Gate,

		limiters:     newLimiters(),
		lanes:        lanes{busy: map[string]map[string]struct{}{}},
		strangers:    make(slots, strangersAtOnce),
		newcomers:    make(slots, newcomersAtOnce),
		known:        make(slots, knownAtOnce),
		nobodysHash:  nobodysHash,
		wrongDelay:   wrongPasswordDelay,
		sleep:        time.Sleep,
		deviceSecret: deviceSecret,
		codeSecret:   secret,
		jobs:         make(chan struct{}, jobsAtOnce),
	}
}

// SetChat resolves the cycle with the chat, which asks the channels who has an
// account.
func (s *Service) SetChat(chat Chat) {
	s.chat = chat
}

// AccountByID returns models.ErrAccountNotFound when there is none.
func (s *Service) AccountByID(id string) (*models.Account, error) {
	return s.repository.ByID(id)
}

// AccountByUserID finds the account of a chat user.
func (s *Service) AccountByUserID(userID string) (*models.Account, error) {
	return s.repository.ByUserID(userID)
}

// AccountByUsername does not mind upper and lower case.
func (s *Service) AccountByUsername(username string) (*models.Account, error) {
	return s.repository.ByUsername(username)
}

// ChannelID returns the channel of an account.
func (s *Service) ChannelID(accountID string) (string, error) {
	return s.repository.ChannelID(accountID)
}

// EmailRequired reports whether people have to verify their email address
// before they chat or stream. They don't on a server that can't send any.
func (s *Service) EmailRequired() bool {
	return s.mailer.Enabled()
}

// EmailVerified reports whether an account may do what takes a verified
// address.
func (s *Service) EmailVerified(account *models.Account) bool {
	return account.EmailVerifiedAt != nil || !s.EmailRequired()
}

// List returns a page of the accounts for the admin, and how many there are.
func (s *Service) List(filter accountrepository.Filter) ([]accountrepository.Listed, int, error) {
	return s.repository.List(filter)
}

// OfChannels returns the accounts of some channels for the admin.
func (s *Service) OfChannels(channelIDs []string) ([]accountrepository.Listed, error) {
	return s.repository.OfChannels(channelIDs)
}

// OfUsers returns the accounts of some chat users, by the id of the user.
func (s *Service) OfUsers(userIDs []string) (map[string]models.UserAccount, error) {
	return s.repository.OfUsers(userIDs)
}

// Suspend keeps somebody out and signs them out everywhere. Their pictures are
// not served anymore, and what was known goes into a record. Ending their stream
// and chat is up to the caller.
func (s *Service) Suspend(account *models.Account, reason string) error {
	if err := s.repository.Suspend(account, shorten(cleanText(reason, false), maxReasonRunes)); err != nil {
		return err
	}
	// As they are now, not as they were when the caller looked.
	s.withPictures(account.ID, s.media.Hide)
	return nil
}

// Restore lifts a suspension.
func (s *Service) Restore(accountID string) error {
	if err := s.repository.Restore(accountID); err != nil {
		return err
	}
	s.withPictures(accountID, s.media.Show)
	return nil
}

// withPictures does something to the pictures of an account. What came before it
// has happened, so a failure must not keep the caller from finishing.
func (s *Service) withPictures(accountID string, do func(media.Kind, string)) {
	account, err := s.repository.ByID(accountID)
	if err != nil {
		log.Errorln("unable to look up the pictures of an account:", err)
		return
	}
	do(media.Avatars, account.Avatar)
	do(media.Banners, account.Banner)
}

// hidePictures hides those of everybody who is suspended. Suspending does that
// too, but earlier versions did not, and a crash can come in between.
func (s *Service) hidePictures() {
	avatars, banners, err := s.repository.PicturesOfSuspended()
	if err != nil {
		log.Errorln("unable to look up the pictures of suspended accounts:", err)
	}
	for _, file := range avatars {
		s.media.Hide(media.Avatars, file)
	}
	for _, file := range banners {
		s.media.Hide(media.Banners, file)
	}
}

// maySignUp asks the gate about an email address and where a request is from.
func (s *Service) maySignUp(r *http.Request, email emailAddress) error {
	if s.gate == nil {
		return nil
	}
	allowed, err := s.gate.MaySignUp(email.key, utils.GetIPAddressFromRequest(r))
	if err == nil && !allowed {
		err = ErrBlocked
	}
	return err
}

// background does something that nobody waits for. It returns false when there is
// too much to do already.
func (s *Service) background(job func()) bool {
	select {
	case s.jobs <- struct{}{}:
	default:
		log.Warnln("Too many emails are on their way, so one was not sent.")
		return false
	}
	s.running.Add(1)
	go func() {
		defer func() {
			<-s.jobs
			s.running.Done()
		}()
		job()
	}()
	return true
}

// hash makes the hash of a new password.
func (s *Service) hash(ctx context.Context, places slots, password string) (hash string, err error) {
	leave, err := places.enter(ctx)
	if err != nil {
		return "", err
	}
	defer leave()
	return utils.HashPassword(password)
}

// matches compares a password with a hash.
func (s *Service) matches(ctx context.Context, places slots, hash, password string) (bool, error) {
	leave, err := places.enter(ctx)
	if err != nil {
		return false, err
	}
	defer leave()
	return utils.CompareHash(hash, password) == nil, nil
}

// confirmPassword checks the password of somebody who is signed in.
func (s *Service) confirmPassword(ctx context.Context, account *models.Account, password string) error {
	leave, ok := s.enterOwnLane(account.ID)
	if !ok {
		return ErrTooManyAttempts
	}
	defer leave()
	if !s.confirmations.Allow(account.ID) {
		return ErrTooManyAttempts
	}
	hash, err := s.repository.PasswordHash(account.ID)
	if err != nil {
		return err
	}
	matches, err := s.matches(ctx, s.known, hash, password)
	if err != nil {
		return err
	}
	if !matches {
		return ErrWrongPassword
	}
	if s.right.Allow(account.ID) {
		s.confirmations.Forgive(account.ID)
	}
	return nil
}

// hashOf is what is stored of a token.
func hashOf(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// hashOfCode is what is stored of a code.
func (s *Service) hashOfCode(accountID string, purpose accountrepository.CodePurpose, code string) string {
	mac := hmac.New(sha256.New, s.codeSecret)
	mac.Write([]byte(strings.Join([]string{accountID, string(purpose), code}, "\n")))
	return hex.EncodeToString(mac.Sum(nil))
}

// asProblem turns the refusals of the repository into those of this package.
func asProblem(err error) error {
	switch {
	case errors.Is(err, accountrepository.ErrUsernameTaken):
		return ErrUsernameTaken
	case errors.Is(err, accountrepository.ErrEmailTaken):
		return ErrEmailTaken
	case errors.Is(err, accountrepository.ErrCodeTooSoon):
		return ErrTooManyAttempts
	case errors.Is(err, accountrepository.ErrSessionNotFound):
		return ErrSessionNotFound
	case errors.Is(err, accountrepository.ErrPasswordChanged):
		return ErrWrongCredentials
	}
	return err
}
