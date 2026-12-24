// Package privatestream decides who may watch while the stream is private: it
// keeps the password, the guest link and the sessions of everyone who got in.
// The gate in pluginhost asks it about every request.
//
// A session is a signed cookie, checked without the database because the gate
// also stands in front of every video segment. The key that signs them is part
// of the settings, so a new key ends every session at once.
package privatestream

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	// MinPasswordLength keeps a password from being guessed within the limits
	// below. It is counted in characters.
	MinPasswordLength = 8
	maxPasswordLength = 200

	// Only wrong passwords count toward these, so a household or a class behind
	// one address does not notice them. The second is for everyone who cannot be
	// told apart: the owner's own network, or a proxy that hides the visitors.
	wrongPasswordsPerAddress = 50
	wrongPasswordsShared     = 300
	wrongPasswordPeriod      = 10 * time.Minute

	// wrongPasswordDelay holds back the answer to a wrong password.
	wrongPasswordDelay = time.Second

	// checksAtOnce bounds the processing power that passwords can take, and how
	// far requests sent at the same moment get past the limit.
	checksAtOnce = 4

	keyBytes = 32
)

// Reasons for turning a visitor away.
var (
	ErrWrongPassword  = errors.New("wrong password")
	ErrTooManyGuesses = errors.New("too many wrong passwords")
	ErrGuestLinkEnded = errors.New("this link no longer works")
)

// Reasons for refusing a change of the settings. The owner sees them.
var (
	ErrPasswordNeeded = errors.New("a private stream needs a password")
	ErrPasswordLength = fmt.Errorf("the password needs %d to %d characters", MinPasswordLength, maxPasswordLength)
	ErrNotPrivate     = errors.New("the stream is not private")
)

// Service is the private stream. Construct it with New.
type Service struct {
	configRepository configrepository.ConfigRepository
	hasAdminSession  func(*http.Request) bool

	// changing is held while the settings change.
	changing sync.Mutex
	current  atomic.Pointer[Access]

	guesses *utils.RateLimiter
	// answering is held while a password gets the quick answer.
	answering sync.Mutex
	checks    chan struct{}
	delay     time.Duration
	proven    *provenPasswords
}

// Deps lists the dependencies of the service.
type Deps struct {
	ConfigRepository configrepository.ConfigRepository
	// HasAdminSession reports whether a request comes from a browser that is
	// signed in to the admin.
	HasAdminSession func(*http.Request) bool
}

// New returns the service with the saved settings. When they cannot be read, the
// stream is private and only the admin gets in.
func New(deps Deps) *Service {
	s := &Service{
		configRepository: deps.ConfigRepository,
		hasAdminSession:  deps.HasAdminSession,
		guesses:          utils.NewRateLimiter(wrongPasswordsPerAddress, wrongPasswordsShared, wrongPasswordPeriod),
		checks:           make(chan struct{}, checksAtOnce),
		delay:            wrongPasswordDelay,
		proven:           newProvenPasswords(),
	}

	settings, err := deps.ConfigRepository.GetPrivateStream()
	if err != nil {
		log.Errorln("Unable to read whether the stream is private. Until it is set again under Configure, General, only the admin can watch:", err)
		settings = models.PrivateStream{Enabled: true}
	}
	s.current.Store(newAccess(s, settings))
	return s
}

// Access returns who may watch right now. Use one Access for the whole of a
// request, so that the check and what follows from it agree.
func (s *Service) Access() *Access {
	return s.current.Load()
}

// Enabled reports whether watching takes the password.
func (s *Service) Enabled() bool {
	return s.Access().Private()
}

// Settings is what the owner sees. The password is not part of it.
type Settings struct {
	GuestKey      string `json:"guestKey"`
	Enabled       bool   `json:"enabled"`
	HasPassword   bool   `json:"hasPassword"`
	ShowLiveState bool   `json:"showLiveState"`
}

// Settings returns the current settings for the admin.
func (s *Service) Settings() Settings {
	settings := s.Access().settings
	guestKey := settings.GuestKey
	if !settings.Enabled {
		// It leads nowhere, and is void once the stream is private again.
		guestKey = ""
	}
	return Settings{
		GuestKey:      guestKey,
		Enabled:       settings.Enabled,
		HasPassword:   settings.PasswordHash != "",
		ShowLiveState: settings.ShowLiveState,
	}
}

// Change holds the settings to change. The ones that are nil stay as they are.
type Change struct {
	Enabled       *bool
	Password      *string
	ShowLiveState *bool
}

// Update changes the settings. A new password, or making the stream private,
// signs everybody out, ends their connections and voids the guest link.
func (s *Service) Update(change Change) error {
	s.changing.Lock()
	defer s.changing.Unlock()

	before := s.Access().settings
	after := before

	if change.Password != nil {
		hash, err := hashNewPassword(*change.Password)
		if err != nil {
			return err
		}
		after.PasswordHash = hash
	}
	if change.ShowLiveState != nil {
		after.ShowLiveState = *change.ShowLiveState
	}
	if change.Enabled != nil {
		after.Enabled = *change.Enabled
	}
	if after.Enabled && after.PasswordHash == "" {
		return ErrPasswordNeeded
	}

	signOut := change.Password != nil || (after.Enabled && !before.Enabled)
	if signOut {
		key := make([]byte, keyBytes)
		if _, err := rand.Read(key); err != nil {
			return err
		}
		after.SessionKey = key
		after.SessionsSince = time.Now()
		after.GuestKey = ""
	}
	return s.save(after, signOut)
}

// MakeGuestLink makes a new guest link, which voids the one before.
func (s *Service) MakeGuestLink() error {
	s.changing.Lock()
	defer s.changing.Unlock()

	settings := s.Access().settings
	if !settings.Enabled {
		return ErrNotPrivate
	}

	key := make([]byte, keyBytes)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	hadLink := settings.GuestKey != ""
	settings.GuestKey = base64.RawURLEncoding.EncodeToString(key)
	return s.save(settings, hadLink)
}

// RemoveGuestLink voids the guest link and signs out everyone who used it.
func (s *Service) RemoveGuestLink() error {
	s.changing.Lock()
	defer s.changing.Unlock()

	settings := s.Access().settings
	if settings.GuestKey == "" {
		return nil
	}
	settings.GuestKey = ""
	return s.save(settings, true)
}

// EndConnections makes whoever is connected come back and be checked again.
// Nobody is signed out by it.
func (s *Service) EndConnections() {
	s.changing.Lock()
	defer s.changing.Unlock()

	before := s.Access()
	s.current.Store(newAccess(s, before.settings))
	before.end()
}

// save stores the settings and puts them to use. With endConnections, whoever is
// connected has to come back and be checked again. changing is held.
func (s *Service) save(settings models.PrivateStream, endConnections bool) error {
	if err := s.configRepository.SetPrivateStream(settings); err != nil {
		return err
	}

	before := s.Access()
	after := newAccess(s, settings)
	if !endConnections {
		after.ctx, after.end = before.ctx, before.end
	}
	s.current.Store(after)
	if endConnections {
		before.end()
	}
	return nil
}

func hashNewPassword(password string) (string, error) {
	password = cleanPassword(password)
	if length := utf8.RuneCountInString(password); length < MinPasswordLength || length > maxPasswordLength {
		return "", ErrPasswordLength
	}
	return utils.HashPassword(password)
}

// cleanPassword drops the space that phones add after a word they completed.
func cleanPassword(password string) string {
	return strings.TrimSpace(password)
}

// Access is who may watch at one moment. It does not change: new settings come
// with a new Access.
type Access struct {
	service  *Service
	ctx      context.Context
	end      context.CancelFunc
	settings models.PrivateStream
}

func newAccess(s *Service, settings models.PrivateStream) *Access {
	ctx, cancel := context.WithCancel(context.Background())
	return &Access{service: s, settings: settings, ctx: ctx, end: cancel}
}

// Private reports whether watching takes the password.
func (a *Access) Private() bool { return a.settings.Enabled }

// ShowsLiveState reports whether visitors without the password may know that the
// stream is live.
func (a *Access) ShowsLiveState() bool { return a.settings.ShowLiveState }

// Context ends when connections that were let in have to be checked again.
func (a *Access) Context() context.Context { return a.ctx }
