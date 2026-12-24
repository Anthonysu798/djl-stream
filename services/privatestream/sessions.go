package privatestream

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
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

	// PasswordSession is the session of someone who knew the password. For a
	// guest's, see models.PrivateStream.
	PasswordSession = "password"

	adminUser = "admin"
)

// SignIn returns the session for a visitor who sent password, or the reason to
// turn them away.
func (a *Access) SignIn(r *http.Request, password string) (string, error) {
	if err := a.service.checkPassword(r, password, a.settings.PasswordHash); err != nil {
		return "", err
	}
	return PasswordSession, nil
}

// SignInAsGuest returns the session for a visitor who came with the key of the
// guest link. Nobody can guess a key, so there is no limit on trying.
func (a *Access) SignInAsGuest(key string) (string, error) {
	if a.settings.GuestKey == "" || subtle.ConstantTimeCompare([]byte(key), []byte(a.settings.GuestKey)) != 1 {
		return "", ErrGuestLinkEnded
	}
	return a.settings.GuestSession(), nil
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
	admitted, _ := a.Admit(r)
	return admitted
}

// Admit is Admits, and also reports whether r brought the password without a
// session. Remember one then, for PasswordSession. Most players keep cookies, and
// with one they no longer depend on what others at their address do.
func (a *Access) Admit(r *http.Request) (admitted, isNew bool) {
	if !a.Private() || a.SessionOf(r) != "" || a.service.hasAdminSession(r) {
		return true, false
	}
	return a.hasBasicAuth(r)
}

// SessionOf returns the session that r's browser signed in with, or nothing. The
// one from the password goes before a guest's.
func (a *Access) SessionOf(r *http.Request) string {
	// Without a key anyone could sign a session.
	if len(a.settings.SessionKey) == 0 {
		return ""
	}
	now := time.Now().Unix()
	guest := a.settings.GuestSession()
	found := ""
	for _, name := range []string{sessionCookieName, embedCookieName} {
		// There can be several. A sibling domain can set one for this domain too.
		for _, cookie := range r.CookiesNamed(name) {
			session, ok := plugins.VerifySession(a.settings.SessionKey, cookie.Value, now)
			if ok && session == PasswordSession {
				return session
			}
			if ok && guest != "" && session == guest {
				found = session
			}
		}
	}
	return found
}

// hasBasicAuth reports whether r brings the password with HTTP Basic Auth, which
// VLC and most other players can do. They ask for a name as well, and any will
// do. With "admin", the admin password gets in too, but starts no session: that
// would outlast a change of the admin password.
func (a *Access) hasBasicAuth(r *http.Request) (admitted, isViewer bool) {
	user, password, ok := r.BasicAuth()
	if !ok {
		return false, false
	}
	hashes := []string{a.settings.PasswordHash}
	if user == adminUser {
		hashes = append(hashes, a.service.configRepository.GetAdminPassword())
	}
	if a.service.checkPassword(r, password, hashes...) != nil {
		return false, false
	}
	isViewer, _ = a.service.proven.compare(a.settings.PasswordHash, password)
	return true, isViewer
}

// checkPassword compares password with hashes, one of which it has to match.
func (s *Service) checkPassword(r *http.Request, password string, hashes ...string) error {
	err := s.compare(r.Context(), utils.RateLimitKeys(r), password, hashes)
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

// compare gives a password an answer, within the limits. Comparing with a hash
// is slow, so it is only done for a hash whose password is not proven yet, and
// only a few at once. Players that send a proven password never wait for that.
func (s *Service) compare(ctx context.Context, visitor []string, password string, hashes []string) error {
	known := s.compareProven(visitor, password, hashes)
	if known.decided {
		return known.err
	}

	select {
	case s.checks <- struct{}{}:
		defer func() { <-s.checks }()
	case <-ctx.Done():
		return ctx.Err()
	}

	if !known.counted {
		// Others were first. Their guesses count now, and one may have been right.
		if known = s.compareProven(visitor, password, hashes); known.decided {
			return known.err
		}
	}
	for _, hash := range known.unproven {
		if proven, ok := matchingForm(hash, password); ok {
			s.proven.add(hash, proven)
			if known.counted {
				s.forgive(visitor)
			}
			return nil
		}
	}
	if !known.counted {
		s.count(visitor)
	}
	return ErrWrongPassword
}

// comparison is what can be said about a password without the slow way.
type comparison struct {
	err     error
	decided bool
	// unproven are the hashes that still have to be compared the slow way.
	unproven []string
	// counted is set when the password was already counted as a guess.
	counted bool
}

// compareProven compares password with the hashes whose password is proven. One
// request at a time gets an answer here, and a wrong password counts before the
// next: otherwise any number of guesses sent at the same moment would find out
// whether they are right.
func (s *Service) compareProven(visitor []string, password string, hashes []string) comparison {
	s.answering.Lock()
	defer s.answering.Unlock()

	// Before anything else: an answer to a right password is an answer to a guess.
	for _, key := range visitor {
		if s.guesses.Exhausted(key) {
			return comparison{decided: true, err: ErrTooManyGuesses}
		}
	}
	if password == "" {
		return comparison{decided: true, err: ErrWrongPassword}
	}

	var unproven []string
	isWrongForOne := false
	for _, hash := range hashes {
		switch matches, isProven := s.proven.compare(hash, password); {
		case hash == "":
		case matches:
			return comparison{decided: true}
		case isProven:
			isWrongForOne = true
		default:
			unproven = append(unproven, hash)
		}
	}
	if len(unproven) == 0 {
		s.count(visitor)
		return comparison{decided: true, err: ErrWrongPassword}
	}
	if isWrongForOne {
		s.count(visitor)
	}
	return comparison{unproven: unproven, counted: isWrongForOne}
}

func (s *Service) count(visitor []string) {
	for _, key := range visitor {
		s.guesses.Allow(key)
	}
}

func (s *Service) forgive(visitor []string) {
	for _, key := range visitor {
		s.guesses.Forgive(key)
	}
}

// matchingForm returns password in the form that matches hash: as it is, or
// without a space that a phone has added.
func matchingForm(hash, password string) (string, bool) {
	if utils.CompareHash(hash, password) == nil {
		return password, true
	}
	cleaned := cleanPassword(password)
	if cleaned == "" || cleaned == password || utils.CompareHash(hash, cleaned) != nil {
		return "", false
	}
	return cleaned, true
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

// compare reports whether password is the proven one for hash, and whether there
// is a proven one at all.
func (p *provenPasswords) compare(hash, password string) (matches, isProven bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	proven, isProven := p.known[hash]
	return isProven && (hmac.Equal(proven, p.fingerprint(hash, password)) ||
		hmac.Equal(proven, p.fingerprint(hash, cleanPassword(password)))), isProven
}

func (p *provenPasswords) add(hash, password string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, known := p.known[hash]; !known && len(p.known) >= maxProven {
		clear(p.known)
	}
	p.known[hash] = p.fingerprint(hash, password)
}
