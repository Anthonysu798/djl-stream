package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
)

const (
	adminHomePath   = "/admin/"
	adminSignInPath = "/admin/login/"

	signInMaxBodyBytes = 4 << 10
)

// SignInAdmin starts an admin session for a request with the right password.
func (m *Middleware) SignInAdmin(w http.ResponseWriter, r *http.Request) {
	requireAdminOrigin(func(w http.ResponseWriter, r *http.Request) {
		DisableCache(w)

		if requiresCSRFHeader(r) && r.Header.Get(adminCSRFHeader) != "1" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		var request struct {
			Password string `json:"password"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, signInMaxBodyBytes)).Decode(&request); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		password, err := m.tryAdminPassword(r, request.Password)
		if errors.Is(err, errTooManyGuesses) {
			writeTooManyGuesses(w)
			return
		}
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		if err := m.startAdminSession(w, r, password); err != nil {
			http.Error(w, "Unable to start a session", http.StatusInternalServerError)
			return
		}
		writeSignInResponse(w, "signed in")
	})(w, r)
}

func writeTooManyGuesses(w http.ResponseWriter) {
	w.Header().Set("Retry-After", strconv.Itoa(int(guessPeriod.Seconds())))
	http.Error(w, "Too many wrong passwords", http.StatusTooManyRequests)
}

func writeSignInResponse(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(models.BaseAPIResponse{Success: true, Message: message}); err != nil {
		log.Debugln("unable to answer sign-in request:", err)
	}
}

// SignOutAdmin ends the admin session of this browser.
func (m *Middleware) SignOutAdmin(w http.ResponseWriter, r *http.Request) {
	requireAdminOrigin(func(w http.ResponseWriter, r *http.Request) {
		if requiresCSRFHeader(r) && r.Header.Get(adminCSRFHeader) != "1" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		DisableCache(w)
		m.adminSessions.end(m.adminSessionToken(r))
		setAdminSessionCookie(w, r, "", 0)
		writeSignInResponse(w, "signed out")
	})(w, r)
}

// KeepSessionOnPasswordChange wraps the handler that changes the admin
// password. A new password ends every session, except that of the browser that
// made the change.
//
// Changes run one at a time, and the credentials are checked again once it is
// a request's turn. Otherwise a request held open with an old session could
// carry that session over to a password someone else has just set.
func (m *Middleware) KeepSessionOnPasswordChange(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Read before waiting in line, so a slow request holds nobody up.
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, signInMaxBodyBytes))
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		m.passwordChange.Lock()
		defer m.passwordChange.Unlock()

		before, err := m.authenticateAdmin(r)
		if err != nil {
			rejectAdminRequest(w, r, err)
			return
		}
		// Once the password has changed, the session looks like one that is over.
		token := m.adminSessionToken(r)
		handler(w, r)
		m.adminSessions.keep(token, before, m.configRepository.GetAdminPassword())
	}
}

// AdminSignInPage serves the sign-in page, or the admin to a browser that is
// signed in already.
func (m *Middleware) AdminSignInPage(page http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if m.HasAdminSession(r) {
			DisableCache(w)
			// adminDestination only returns pages of this server.
			http.Redirect(w, r, adminDestination(r.URL.Query().Get("next")), http.StatusFound) //nolint:gosec // G710: see above
			return
		}
		page(w, r)
	}
}

// adminDestination returns next when it is a page of this server's admin, and
// the admin's home for anything else.
func adminDestination(next string) string {
	target, err := url.Parse(next)
	if err != nil || target.Scheme != "" || target.Host != "" || target.User != nil ||
		strings.Contains(next, `\`) ||
		strings.Contains(target.Path, "..") ||
		!strings.HasPrefix(target.Path, adminHomePath) ||
		strings.HasPrefix(target.Path, strings.TrimSuffix(adminSignInPath, "/")) {
		return adminHomePath
	}
	page, isAdmin := strings.CutPrefix(target.RequestURI(), adminHomePath)
	if !isAdmin {
		return adminHomePath
	}
	return adminHomePath + page
}

// rejectAdminRequest answers a request without valid admin credentials. reason
// is what authenticateAdmin returned.
//
// Opening an admin page leads to the sign-in page. Other requests get a 401,
// and only clients that are not browsers are asked for Basic Auth: a browser
// would cover the page with a password dialog of its own.
func rejectAdminRequest(w http.ResponseWriter, r *http.Request, reason error) {
	DisableCache(w)
	if errors.Is(reason, errTooManyGuesses) {
		writeTooManyGuesses(w)
		return
	}

	if isAdminPageVisit(r) {
		target := adminSignInPath
		if next := adminDestination(r.URL.RequestURI()); next != adminHomePath {
			target += "?next=" + url.QueryEscape(next)
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	}

	if !IsBrowser(r) {
		w.Header().Set("WWW-Authenticate", `Basic realm="`+adminAuthRealm+`"`)
	}
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}

func isAdminPageVisit(r *http.Request) bool {
	return (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
		strings.HasPrefix(r.URL.Path, adminHomePath) &&
		strings.Contains(r.Header.Get("Accept"), "text/html")
}

// IsBrowser recognizes requests made by a web browser. Sec-Fetch-Mode is only
// sent over HTTPS or to localhost, so the user agent covers plain HTTP.
func IsBrowser(r *http.Request) bool {
	return r.Header.Get("Sec-Fetch-Mode") != "" || strings.HasPrefix(r.UserAgent(), "Mozilla/")
}
