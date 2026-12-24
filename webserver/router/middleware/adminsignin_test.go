package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/utils"
)

const testBrowser = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36"

// passwordRepository is a config repository that only knows the password.
type passwordRepository struct {
	configrepository.ConfigRepository
	hash string
}

func (p *passwordRepository) GetAdminPassword() string { return p.hash }

func (p *passwordRepository) SetAdminPassword(password string) error {
	hash, err := utils.HashPassword(password)
	p.hash = hash
	return err
}

func newSignInMiddleware(t *testing.T) *Middleware {
	t.Helper()
	repository := &passwordRepository{}
	if err := repository.SetAdminPassword("right"); err != nil {
		t.Fatal(err)
	}
	return New(Deps{ConfigRepository: repository})
}

func signIn(m *Middleware, password string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "http://stream.example/api/admin/login", strings.NewReader(`{"password":"`+password+`"}`))
	req.Header.Set("Origin", "http://stream.example")
	rec := httptest.NewRecorder()
	m.SignInAdmin(rec, req)
	return rec
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	res := rec.Result()
	defer res.Body.Close()
	for _, cookie := range res.Cookies() {
		if cookie.Name == adminSessionCookieName {
			return cookie
		}
	}
	t.Fatalf("no session cookie in a %d response", rec.Code)
	return nil
}

func adminStatus(m *Middleware, cookie *http.Cookie) int {
	req := httptest.NewRequest(http.MethodGet, "http://stream.example/api/admin/status", nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	m.RequireAdminAuth(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })(rec, req)
	return rec.Code
}

func TestSignInAndOut(t *testing.T) {
	m := newSignInMiddleware(t)

	wrong := signIn(m, "wrong")
	if wrong.Code != http.StatusUnauthorized || wrong.Header().Get("Set-Cookie") != "" {
		t.Fatalf("wrong password: got %d with cookie %q", wrong.Code, wrong.Header().Get("Set-Cookie"))
	}
	if challenge := wrong.Header().Get("WWW-Authenticate"); challenge != "" {
		t.Errorf("a wrong password must not open the browser's own dialog, got %q", challenge)
	}

	right := signIn(m, "right")
	if right.Code != http.StatusOK {
		t.Fatalf("right password: got %d", right.Code)
	}
	cookie := sessionCookie(t, right)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("session cookie is not protected: %+v", cookie)
	}
	if code := adminStatus(m, cookie); code != http.StatusOK {
		t.Fatalf("signed-in request: got %d", code)
	}

	req := httptest.NewRequest(http.MethodPost, "http://stream.example/api/admin/logout", nil)
	req.Header.Set("Origin", "http://stream.example")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	m.SignOutAdmin(rec, req)
	if removed := sessionCookie(t, rec); removed.MaxAge >= 0 || removed.Value != "" {
		t.Errorf("sign-out should remove the cookie, got %+v", removed)
	}
	if code := adminStatus(m, cookie); code != http.StatusUnauthorized {
		t.Errorf("the session should be over on the server too, got %d", code)
	}
}

func TestSignInSlowsGuessingWithoutLockingOut(t *testing.T) {
	m := newSignInMiddleware(t)
	for range 3 {
		started := time.Now()
		if code := signIn(m, "wrong").Code; code != http.StatusUnauthorized {
			t.Fatalf("wrong password: got %d", code)
		}
		if took := time.Since(started); took < wrongPasswordDelay {
			t.Errorf("a wrong password was answered after %v", took)
		}
	}
	if code := signIn(m, "right").Code; code != http.StatusOK {
		t.Errorf("wrong guesses must not lock the admin out, got %d", code)
	}
}

func TestSignInRejectsOtherWebsites(t *testing.T) {
	m := newSignInMiddleware(t)
	for _, handler := range []http.HandlerFunc{m.SignInAdmin, m.SignOutAdmin} {
		for _, origin := range []string{"https://attacker.example", ""} {
			req := httptest.NewRequest(http.MethodPost, "http://stream.example/", strings.NewReader(`{"password":"right"}`))
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			rec := httptest.NewRecorder()
			handler(rec, req)
			if rec.Code != http.StatusForbidden || rec.Header().Get("Set-Cookie") != "" {
				t.Errorf("origin %q: got %d", origin, rec.Code)
			}
		}
	}
}

func TestPasswordChangeEndsOtherSessions(t *testing.T) {
	m := newSignInMiddleware(t)
	mine, other := sessionCookie(t, signIn(m, "right")), sessionCookie(t, signIn(m, "right"))

	change := m.EndOtherSessionsOnPasswordChange(func(http.ResponseWriter, *http.Request) {
		_ = m.configRepository.SetAdminPassword("new")
	})
	req := httptest.NewRequest(http.MethodPost, "http://stream.example/api/admin/config/adminpass", nil)
	req.AddCookie(mine)
	change(httptest.NewRecorder(), req)

	if code := adminStatus(m, mine); code != http.StatusOK {
		t.Errorf("the browser that changed the password was signed out: %d", code)
	}
	if code := adminStatus(m, other); code != http.StatusUnauthorized {
		t.Errorf("another browser stayed signed in: %d", code)
	}

	change = m.EndOtherSessionsOnPasswordChange(func(http.ResponseWriter, *http.Request) {})
	third := sessionCookie(t, signIn(m, "new"))
	change(httptest.NewRecorder(), req)
	if code := adminStatus(m, third); code != http.StatusOK {
		t.Errorf("a failed change ended sessions: %d", code)
	}
}

func TestSignedOutRequests(t *testing.T) {
	tests := []struct {
		name, path, agent, accept string
		code                      int
		location                  string
		challenge                 bool
	}{
		{"admin home", "/admin/", testBrowser, "text/html", http.StatusFound, "/admin/login/", false},
		{"admin page", "/admin/logs/?level=1", testBrowser, "text/html", http.StatusFound, "/admin/login/?next=%2Fadmin%2Flogs%2F%3Flevel%3D1", false},
		{"IndieAuth approval", indieAuthPath + "?client_id=a", testBrowser, "text/html", http.StatusFound, "/admin/login/?next=%2Fapi%2Fauth%2Fprovider%2Findieauth%3Fclient_id%3Da", false},
		{"browser API call", "/api/admin/status", testBrowser, "*/*", http.StatusUnauthorized, "", false},
		{"plugin page in a frame", "/plugins/demo/admin/", testBrowser, "text/html", http.StatusUnauthorized, "", false},
		{"API client", "/api/admin/status", "curl/8.0", "*/*", http.StatusUnauthorized, "", true},
	}
	m := newSignInMiddleware(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://stream.example"+test.path, nil)
			req.Header.Set("User-Agent", test.agent)
			req.Header.Set("Accept", test.accept)
			rec := httptest.NewRecorder()
			m.RequireAdminAuth(func(http.ResponseWriter, *http.Request) { t.Error("let through") })(rec, req)

			if rec.Code != test.code || rec.Header().Get("Location") != test.location {
				t.Errorf("got %d to %q", rec.Code, rec.Header().Get("Location"))
			}
			if challenged := rec.Header().Get("WWW-Authenticate") != ""; challenged != test.challenge {
				t.Errorf("basic auth challenge = %v", challenged)
			}
		})
	}
}

func TestAdminDestinationStaysInTheAdmin(t *testing.T) {
	tests := map[string]string{
		"/admin/logs/?level=1":          "/admin/logs/?level=1",
		"":                              adminHomePath,
		"/":                             adminHomePath,
		indieAuthPath + "?client_id=a":  indieAuthPath + "?client_id=a",
		"/api/admin/status":             adminHomePath,
		"/administrator/":               adminHomePath,
		"/admin/login/?next=/admin/":    adminHomePath,
		"//evil.example/admin/":         adminHomePath,
		"https://evil.example/admin/":   adminHomePath,
		`/\evil.example/admin/`:         adminHomePath,
		"/admin/../../evil":             adminHomePath,
		"/admin/%2e%2e/%2e%2e/evil":     adminHomePath,
		"javascript:alert(1)//admin/":   adminHomePath,
		"/admin/\r\nSet-Cookie: a=b":    adminHomePath,
		"/admin/users/%0d%0aLocation:x": "/admin/users/%0d%0aLocation:x",
	}
	for next, want := range tests {
		if got := adminDestination(next); got != want {
			t.Errorf("adminDestination(%q) = %q, want %q", next, got, want)
		}
	}
}

func TestSignInPageSkipsItselfWhenSignedIn(t *testing.T) {
	m := newSignInMiddleware(t)
	page := m.AdminSignInPage(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "http://stream.example/admin/login/?next=/admin/logs/", nil)
	rec := httptest.NewRecorder()
	page(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("signed out: got %d", rec.Code)
	}

	req.AddCookie(sessionCookie(t, signIn(m, "right")))
	rec = httptest.NewRecorder()
	page(rec, req)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/admin/logs/" {
		t.Errorf("signed in: got %d to %q", rec.Code, rec.Header().Get("Location"))
	}
}
