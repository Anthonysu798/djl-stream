package middleware

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"net/url"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/utils"
)

type userContextKey struct{}

// UserFromRequest returns the moderator attached by
// RequireUserModerationScopeAccesstoken, or nil for other authentication paths.
func UserFromRequest(r *http.Request) *models.User {
	user, _ := r.Context().Value(userContextKey{}).(*models.User)
	return user
}

// ExternalAccessTokenHandlerFunc is a function that is called after validing access.
type ExternalAccessTokenHandlerFunc func(models.ExternalAPIUser, http.ResponseWriter, *http.Request)

// UserAccessTokenHandlerFunc is a function that is called after validing user access.
type UserAccessTokenHandlerFunc func(models.User, http.ResponseWriter, *http.Request)

// adminAuthRealm is the WWW-Authenticate realm string used by every admin
// auth challenge in DJL Stream. Anything that gates on admin Basic Auth (the
// main admin API, the plugin management API, plugin admin pages) must
// challenge with this exact realm so the browser shares one credential
// cache across all of them.
const adminAuthRealm = "DJL Stream Authenticated Request"

const (
	adminCSRFHeader        = "X-DJL-Stream-CSRF-Protection"
	developmentAdminOrigin = "http://localhost:3000"
)

// IsAdminRequest reports whether r carries valid admin credentials: the
// session cookie the sign-in page sets, or Basic Auth from an API client.
// Shared by
// RequireAdminAuth and any caller that needs the same check without
// rejecting the request (e.g. a handler filling an "authenticated"
// boolean on a downstream payload).
//
// A change that another website had the browser of the admin send is not theirs.
func (m *Middleware) IsAdminRequest(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead && !isAdminOriginAllowed(r) {
		return false
	}
	_, err := m.authenticateAdmin(r)
	return err == nil
}

// authenticateAdmin returns the password hash that r was checked against, or why
// it is not from the admin.
func (m *Middleware) authenticateAdmin(r *http.Request) (string, error) {
	if m.HasAdminSession(r) {
		return m.configRepository.GetAdminPassword(), nil
	}
	if user, pass, ok := r.BasicAuth(); ok && subtle.ConstantTimeCompare([]byte(user), []byte("admin")) == 1 {
		return m.tryAdminPassword(r, pass)
	}
	return "", errWrongPassword
}

func isAdminOriginAllowed(r *http.Request) bool {
	originValue := r.Header.Get("Origin")
	if originValue == "" {
		return true
	}

	origin, err := url.Parse(originValue)
	if err != nil || origin.Scheme == "" || origin.Host == "" || origin.User != nil ||
		origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" {
		return false
	}

	if originValue == developmentAdminOrigin {
		return isDevelopmentAdminOrigin(r)
	}

	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}

	return strings.EqualFold(origin.Scheme, scheme) && strings.EqualFold(origin.Host, r.Host)
}

// isDevelopmentAdminOrigin reports whether a request comes from the dev server of
// the web app. A release never trusts it: that address belongs to whatever else
// somebody develops on the machine.
func isDevelopmentAdminOrigin(r *http.Request) bool {
	if config.BuildPlatform != config.DevelopmentPlatform || r.Header.Get("Origin") != developmentAdminOrigin {
		return false
	}

	hostname := r.Host
	if host, _, err := net.SplitHostPort(r.Host); err == nil {
		hostname = host
	}
	hostname = strings.Trim(hostname, "[]")
	if strings.EqualFold(hostname, "localhost") {
		return true
	}
	ip := net.ParseIP(hostname)
	return ip != nil && ip.IsLoopback()
}

func requiresCSRFHeader(r *http.Request) bool {
	return r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions &&
		r.Header.Get("Origin") == "" && r.Header.Get("Authorization") == ""
}

// requireAdminOrigin answers preflight requests and turns away requests that
// another website made a browser send.
func requireAdminOrigin(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if isDevelopmentAdminOrigin(r) {
			w.Header().Set("Access-Control-Allow-Origin", developmentAdminOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization, "+adminCSRFHeader)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if !isAdminOriginAllowed(r) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		handler(w, r)
	}
}

// RequireAdminAuth wraps a handler that only the admin may use, signed in
// through the sign-in page or with Basic Auth as "admin" and the admin
// password.
func (m *Middleware) RequireAdminAuth(handler http.HandlerFunc) http.HandlerFunc {
	return requireAdminOrigin(func(w http.ResponseWriter, r *http.Request) {
		password, err := m.authenticateAdmin(r)
		if err != nil {
			rejectAdminRequest(w, r, err)
			return
		}

		if requiresCSRFHeader(r) && r.Header.Get(adminCSRFHeader) != "1" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		m.ensureAdminSessionCookie(w, r, password)

		handler(w, r)
	})
}

func accessDenied(w http.ResponseWriter) {
	w.WriteHeader(http.StatusUnauthorized) //nolint
	w.Write([]byte("unauthorized"))        //nolint
}

func logInvalidAccessToken(r *http.Request, scope string) {
	log.Warnf(
		"Invalid access token from %s for %s %s (required scope: %s)",
		utils.GetIPAddressFromRequest(r),
		r.Method,
		r.URL.Path,
		scope,
	)
}

// RequireExternalAPIAccessToken will validate a 3rd party access token.
func (m *Middleware) RequireExternalAPIAccessToken(scope string, handler ExternalAccessTokenHandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// We should accept 3rd party preflight OPTIONS requests.
		if r.Method == "OPTIONS" {
			// All OPTIONS requests should have a wildcard CORS header.
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		authHeader := r.Header.Get("Authorization")
		token := ""
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			token = authHeader[len("bearer "):]
		}

		if token == "" {
			logInvalidAccessToken(r, scope)
			accessDenied(w)
			return
		}

		integration, err := m.userRepository.GetExternalAPIUserForAccessTokenAndScope(token, scope)
		if integration == nil || err != nil {
			logInvalidAccessToken(r, scope)
			accessDenied(w)
			return
		}

		// All auth'ed 3rd party requests should have a wildcard CORS header.
		w.Header().Set("Access-Control-Allow-Origin", "*")

		handler(*integration, w, r)

		if err := m.userRepository.SetExternalAPIUserAccessTokenAsUsed(token); err != nil {
			log.Debugln("token not found when updating last_used timestamp")
		}
	})
}

// RequireUserAccessToken will validate a provided user's access token and make sure the associated user is enabled.
// Not to be used for validating 3rd party access.
func (m *Middleware) RequireUserAccessToken(handler UserAccessTokenHandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accessToken := r.URL.Query().Get("accessToken")
		if accessToken == "" {
			accessDenied(w)
			return
		}

		ipAddress := utils.GetIPAddressFromRequest(r)
		// Check if this client's IP address is banned.
		if blocked, err := m.authRepository.IsIPAddressBanned(ipAddress); blocked {
			log.Debugln("Client ip address has been blocked. Rejecting.")
			accessDenied(w)
			return
		} else if err != nil {
			log.Errorln("error determining if IP address is blocked: ", err)
		}

		// A user is required to use the websocket
		user := m.userRepository.GetUserByToken(accessToken)
		if user == nil || !user.IsEnabled() {
			accessDenied(w)
			return
		}

		handler(*user, w, r)
	})
}

// RequireUserModerationScopeAccesstoken will validate a provided user's access token and make sure the associated user is enabled
// and has "MODERATOR" scope assigned to the user.
func (m *Middleware) RequireUserModerationScopeAccesstoken(handler http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accessToken := r.URL.Query().Get("accessToken")
		if accessToken == "" {
			accessDenied(w)
			return
		}
		// A user is required to use the websocket
		user := m.userRepository.GetUserByToken(accessToken)
		if user == nil || !user.IsEnabled() || !user.IsModerator() {
			accessDenied(w)
			return
		}

		// Keep the authenticated moderator attached to the request so handlers
		// can attribute moderation events without re-reading untrusted request
		// parameters.
		r = r.WithContext(context.WithValue(r.Context(), userContextKey{}, user))
		handler(w, r)
	})
}
