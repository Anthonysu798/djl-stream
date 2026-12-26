package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"github.com/Anthonysu798/djl-stream/services/plugins"
)

// adminSessionCookieName is the cookie carrying an opaque admin session
// token. The sign-in page sets it, and every browser request to the DJL
// Stream origin carries it. API clients can use Basic Auth instead.
const adminSessionCookieName = "djl_stream_admin_session"

// adminSessionCookie is the name of that cookie for a request. Over https,
// browsers take one that begins with __Host- from this host alone, so that no
// sibling domain can set it.
func adminSessionCookie(r *http.Request) string {
	if plugins.RequestIsSecure(r) {
		return "__Host-" + adminSessionCookieName
	}
	return adminSessionCookieName
}

// adminSessionTTL is how long a session lasts without a request. Using the
// admin extends it, up to adminSessionMaxAge.
const adminSessionTTL = 8 * time.Hour

// adminSessionMaxAge is when a session ends however much it is used, because
// an open admin tab polls the server and would otherwise never expire.
const adminSessionMaxAge = 7 * 24 * time.Hour

// adminSessionTokenBytes is the entropy of a minted session token before
// hex encoding. 32 bytes → 64 hex chars, comfortably resistant to guessing.
const adminSessionTokenBytes = 32

type adminSession struct {
	// password is the hash of the admin password it was started with. The
	// session is over once that is no longer the password.
	password string
	started  time.Time
	expires  time.Time
}

// adminSessionStore is an in-memory map of opaque session tokens. Sessions
// are not persisted, so a server restart asks everyone to sign in again.
type adminSessionStore struct {
	mu       sync.Mutex
	sessions map[string]adminSession
}

func newAdminSessionStore() *adminSessionStore {
	return &adminSessionStore{sessions: make(map[string]adminSession)}
}

// mint generates a fresh token, records it with TTL adminSessionTTL, and
// returns the token. The caller is responsible for surfacing it to the
// client (typically as a Set-Cookie).
func (s *adminSessionStore) mint(password string) (string, error) {
	buf := make([]byte, adminSessionTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)

	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.sessions[token] = adminSession{password: password, started: now, expires: now.Add(adminSessionTTL)}
	s.gcLocked(now)
	return token, nil
}

// valid reports whether token is a currently-active session for the given
// password hash. An unknown
// or expired token returns false; expired tokens are pruned as a side
// effect so the map doesn't grow unboundedly.
func (s *adminSessionStore) valid(token, password string) bool {
	if token == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[token]
	if !ok {
		return false
	}
	if time.Now().After(session.expires) {
		delete(s.sessions, token)
		return false
	}
	return session.password == password
}

// extend renews a session that is past the middle of its life and reports
// how long it now has left. It returns false when nothing changed.
func (s *adminSessionStore) extend(token string) (time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[token]
	now := time.Now()
	if !ok || session.expires.Sub(now) > adminSessionTTL/2 {
		return 0, false
	}
	expires := now.Add(adminSessionTTL)
	if end := session.started.Add(adminSessionMaxAge); expires.After(end) {
		expires = end
	}
	if !expires.After(session.expires) {
		return 0, false
	}
	session.expires = expires
	s.sessions[token] = session
	return expires.Sub(now), true
}

func (s *adminSessionStore) end(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
}

// keep carries a session over from one password hash to the next.
func (s *adminSessionStore) keep(token, from, to string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if session, ok := s.sessions[token]; ok && session.password == from {
		session.password = to
		s.sessions[token] = session
	}
}

// gcLocked drops any sessions whose expiry has passed. Called under mu
// from mint() so the cost is amortized over new sessions; the map size
// is bounded by concurrent admins, which is small.
func (s *adminSessionStore) gcLocked(now time.Time) {
	for token, session := range s.sessions {
		if now.After(session.expires) {
			delete(s.sessions, token)
		}
	}
}

// HasAdminSession reports whether r carries an admin session
// cookie that is currently active. Used as an alternative auth path in
// IsAdminRequest for clients that cannot inject the Authorization header.
func (m *Middleware) HasAdminSession(r *http.Request) bool {
	return m.adminSessions.valid(m.adminSessionToken(r), m.configRepository.GetAdminPassword())
}

// ensureAdminSessionCookie keeps a signed-in browser signed in. A valid
// session is extended while it is in use, and a browser that authenticated
// with Basic Auth, like the development build, gets a session of its own:
// plugin admin iframes cannot send the Authorization header. API clients get
// none, as they would leave one behind with every request.
//
// A mint failure is swallowed: the request itself is authenticated and still
// succeeds, and the next one tries again.
func (m *Middleware) ensureAdminSessionCookie(w http.ResponseWriter, r *http.Request, password string) {
	if m.HasAdminSession(r) {
		token := m.adminSessionToken(r)
		if left, extended := m.adminSessions.extend(token); extended {
			setAdminSessionCookie(w, r, token, left)
		}
		return
	}
	if IsBrowser(r) {
		_ = m.startAdminSession(w, r, password)
	}
}

// startAdminSession signs a browser in. password is the hash its password was
// checked against.
func (m *Middleware) startAdminSession(w http.ResponseWriter, r *http.Request, password string) error {
	token, err := m.adminSessions.mint(password)
	if err != nil {
		return err
	}
	setAdminSessionCookie(w, r, token, adminSessionTTL)
	return nil
}

// adminSessionToken returns the token of the session that a request belongs to,
// or nothing. Over http, a sibling domain can set a cookie of the same name that
// comes first.
func (m *Middleware) adminSessionToken(r *http.Request) string {
	password := m.configRepository.GetAdminPassword()
	for _, cookie := range r.CookiesNamed(adminSessionCookie(r)) {
		if m.adminSessions.valid(cookie.Value, password) {
			return cookie.Value
		}
	}
	return ""
}

// setAdminSessionCookie writes the session cookie. A zero or negative
// lifetime removes it from the browser.
func setAdminSessionCookie(w http.ResponseWriter, r *http.Request, token string, lifetime time.Duration) {
	maxAge := int(lifetime.Seconds())
	if maxAge <= 0 {
		maxAge = -1
	}
	// Secure mirrors whether the request itself came in over TLS:
	// always-on would silently break DJL Stream admin deployments running
	// over plain HTTP on a LAN, and always-off downgrades cookie
	// security on every HTTPS deployment. Reading r.TLS catches direct
	// HTTPS; checking X-Forwarded-Proto catches the common reverse-proxy
	// case where TLS terminates upstream.
	secure := plugins.RequestIsSecure(r)
	// gosec G124: Secure is a constant `true`/`false` rather than a
	// literal, but it's request-scheme-aware (set when TLS is in play,
	// cleared when the admin is on a LAN HTTP deployment). The linter
	// can't model that and would force a single hard-coded value.
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // G124: see comment above
		Name:     adminSessionCookie(r),
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		// SameSite=Lax so the cookie reaches same-origin iframe loads and
		// top-level navigations triggered from the admin UI, without
		// being sent on third-party requests.
		SameSite: http.SameSiteLaxMode,
	})
}
