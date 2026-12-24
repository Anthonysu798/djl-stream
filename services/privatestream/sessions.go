package privatestream

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/services/plugins"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	// sessionLifetime is how long a browser is remembered.
	sessionLifetime = 30 * 24 * time.Hour

	sessionCookieName = "djl_stream_viewer"
	// embedCookieName is the session inside a page of another website.
	embedCookieName = "djl_stream_viewer_embed"

	// The two ways in, as a session records them. A guest's also names the link,
	// so that it ends with the link.
	passwordSession    = "password"
	guestSessionPrefix = "guest:"

	adminUser = "admin"
)

// SignIn returns the session for a visitor who sent password, or the reason to
// turn them away.
func (a *Access) SignIn(r *http.Request, password string) (string, error) {
	if err := a.service.checkPassword(r, password, a.settings.PasswordHash); err != nil {
		return "", err
	}
	return passwordSession, nil
}

// SignInAsGuest returns the session for a visitor who came with the key of the
// guest link. Nobody can guess a key, so there is no limit on trying.
func (a *Access) SignInAsGuest(key string) (string, error) {
	if a.settings.GuestKey == "" || subtle.ConstantTimeCompare([]byte(key), []byte(a.settings.GuestKey)) != 1 {
		return "", ErrGuestLinkEnded
	}
	return a.guestSession(), nil
}

func (a *Access) guestSession() string {
	sum := sha256.Sum256([]byte(a.settings.GuestKey))
	return guestSessionPrefix + hex.EncodeToString(sum[:8])
}

// Remember sets the cookie that lets this browser in from now on.
//
// A browser does not send the ordinary cookie to a stream that is embedded in
// another website, which also keeps that website from using it. A visitor who
// signs in there gets a second one, which only counts within that website. That
// takes https.
func (a *Access) Remember(w http.ResponseWriter, r *http.Request, session string, embedded bool) {
	secure := plugins.RequestIsSecure(r)
	token := plugins.SignSession(a.settings.SessionKey, session, time.Now().Add(sessionLifetime).Unix())
	cookie := http.Cookie{ //nolint:gosec // G124: a stream on a home network has no https, see RequestIsSecure
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionLifetime.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, &cookie)

	if embedded && secure {
		cookie.Name = embedCookieName
		cookie.SameSite = http.SameSiteNoneMode
		cookie.Partitioned = true
		http.SetCookie(w, &cookie)
	}
}

// Admits reports whether r may watch: it comes from a browser that signed in, or
// from the admin, or brings the password along the way players do.
func (a *Access) Admits(r *http.Request) bool {
	return !a.Private() || a.hasSession(r) || a.service.hasAdminSession(r) || a.hasBasicAuth(r)
}

func (a *Access) hasSession(r *http.Request) bool {
	// Without a key anyone could sign a session.
	if len(a.settings.SessionKey) == 0 {
		return false
	}
	now := time.Now().Unix()
	for _, name := range []string{sessionCookieName, embedCookieName} {
		cookie, err := r.Cookie(name)
		if err != nil {
			continue
		}
		session, ok := plugins.VerifySession(a.settings.SessionKey, cookie.Value, now)
		if ok && (session == passwordSession || (a.settings.GuestKey != "" && session == a.guestSession())) {
			return true
		}
	}
	return false
}

// hasBasicAuth reports whether r brings the password with HTTP Basic Auth, which
// VLC and most other players can do. They ask for a name as well, and any will
// do. With "admin", the admin password gets in too.
func (a *Access) hasBasicAuth(r *http.Request) bool {
	user, password, ok := r.BasicAuth()
	if !ok {
		return false
	}
	hashes := []string{a.settings.PasswordHash}
	if user == adminUser {
		hashes = append(hashes, a.service.configRepository.GetAdminPassword())
	}
	return a.service.checkPassword(r, password, hashes...) == nil
}

// checkPassword compares password with hashes, one of which it has to match.
func (s *Service) checkPassword(r *http.Request, password string, hashes ...string) error {
	err := s.compare(r.Context(), utils.RateLimitKey(r), password, hashes)
	if !errors.Is(err, ErrWrongPassword) {
		return err
	}

	log.Warnf("Wrong password for the private stream from %s", utils.GetIPAddressFromRequest(r))
	select {
	case <-time.After(s.delay):
	case <-r.Context().Done():
	}
	return err
}

func (s *Service) compare(ctx context.Context, address, password string, hashes []string) error {
	select {
	case s.checks <- struct{}{}:
		defer func() { <-s.checks }()
	case <-ctx.Done():
		return ctx.Err()
	}

	// Before anything else: an answer to a right password is an answer to a guess.
	if s.guesses.Exhausted(address) {
		return ErrTooManyGuesses
	}
	for _, hash := range hashes {
		if s.proven.has(hash, password) || matches(hash, password) {
			s.proven.add(hash, password)
			return nil
		}
	}
	if password != "" {
		s.guesses.Allow(address)
	}
	return ErrWrongPassword
}

// matches also accepts a password with a space that a phone has added.
func matches(hash, password string) bool {
	if hash == "" || password == "" {
		return false
	}
	if utils.CompareHash(hash, password) == nil {
		return true
	}
	cleaned := cleanPassword(password)
	return cleaned != password && utils.CompareHash(hash, cleaned) == nil
}

// maxProven is the viewers' password and the admin's, before and after a change.
const maxProven = 4

// provenPasswords remembers which password was right for a hash. A player sends
// it with every segment, and comparing it with the hash is slow on purpose. What
// is kept is of no use outside this process.
type provenPasswords struct {
	mu    sync.Mutex
	known map[string][]byte
	key   []byte
}

func newProvenPasswords() *provenPasswords {
	key := make([]byte, keyBytes)
	_, _ = rand.Read(key) // Never fails.
	return &provenPasswords{known: map[string][]byte{}, key: key}
}

func (p *provenPasswords) fingerprint(hash, password string) []byte {
	mac := hmac.New(sha256.New, p.key)
	mac.Write([]byte(hash + "\x00" + password))
	return mac.Sum(nil)
}

func (p *provenPasswords) has(hash, password string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return hmac.Equal(p.known[hash], p.fingerprint(hash, password))
}

func (p *provenPasswords) add(hash, password string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, known := p.known[hash]; !known && len(p.known) >= maxProven {
		clear(p.known)
	}
	p.known[hash] = p.fingerprint(hash, password)
}
