package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	adminHomePath   = "/admin/"
	adminSignInPath = "/admin/login/"

	// indieAuthPath is where other websites send the admin to confirm that
	// they own this server.
	indieAuthPath = "/api/auth/provider/indieauth"

	// wrongPasswordDelay slows down guessing. It is not a limit on attempts:
	// behind a proxy, anyone could use one up and lock the admin out.
	wrongPasswordDelay = time.Second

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

		password, ok := m.checkAdminPassword(request.Password)
		if !ok {
			slowDownGuessing(r)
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

// slowDownGuessing holds back the answer to a wrong password.
func slowDownGuessing(r *http.Request) {
	log.Warnf("Wrong admin password from %s", utils.GetIPAddressFromRequest(r))
	select {
	case <-time.After(wrongPasswordDelay):
	case <-r.Context().Done():
	}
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
		m.adminSessions.end(adminSessionToken(r))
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

		before, ok := m.authenticateAdmin(r)
		if !ok {
			rejectAdminRequest(w, r)
			return
		}
		handler(w, r)
		m.adminSessions.keep(adminSessionToken(r), before, m.configRepository.GetAdminPassword())
	}
}

// AdminSignInPage serves the sign-in page, or the admin to a browser that is
// signed in already.
func (m *Middleware) AdminSignInPage(page http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if m.hasValidAdminSessionCookie(r) {
			DisableCache(w)
			// adminDestination only returns pages of this server.
			http.Redirect(w, r, adminDestination(r.URL.Query().Get("next")), http.StatusFound) //nolint:gosec // G710: see above
			return
		}
		page(w, r)
	}
}

// adminDestination returns next when it is a page of this server that only the
// admin can open, and the admin's home for anything else.
func adminDestination(next string) string {
	target, err := url.Parse(next)
	if err != nil || target.Scheme != "" || target.Host != "" || target.User != nil ||
		strings.Contains(next, `\`) ||
		strings.Contains(target.Path, "..") ||
		!isAdminPage(target.Path) ||
		strings.HasPrefix(target.Path, strings.TrimSuffix(adminSignInPath, "/")) {
		return adminHomePath
	}
	return target.RequestURI()
}

// rejectAdminRequest answers a request without valid admin credentials.
//
// Opening an admin page leads to the sign-in page. Other requests get a 401,
// and only clients that are not browsers are asked for Basic Auth: a browser
// would cover the page with a password dialog of its own.
func rejectAdminRequest(w http.ResponseWriter, r *http.Request) {
	DisableCache(w)

	if isAdminPageVisit(r) {
		target := adminSignInPath
		if next := adminDestination(r.URL.RequestURI()); next != adminHomePath {
			target += "?next=" + url.QueryEscape(next)
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	}

	if !isBrowser(r) {
		w.Header().Set("WWW-Authenticate", `Basic realm="`+adminAuthRealm+`"`)
	}
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}

func isAdminPage(path string) bool {
	return strings.HasPrefix(path, adminHomePath) || path == indieAuthPath
}

func isAdminPageVisit(r *http.Request) bool {
	return (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
		isAdminPage(r.URL.Path) &&
		strings.Contains(r.Header.Get("Accept"), "text/html")
}

// isBrowser recognizes requests made by a web browser. Sec-Fetch-Mode is only
// sent over HTTPS or to localhost, so the user agent covers plain HTTP.
func isBrowser(r *http.Request) bool {
	return r.Header.Get("Sec-Fetch-Mode") != "" || strings.HasPrefix(r.UserAgent(), "Mozilla/")
}
