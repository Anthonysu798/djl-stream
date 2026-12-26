package accounts

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/plugins"
	"github.com/Anthonysu798/djl-stream/utils"
)

const (
	// SessionCookie is the cookie that a signed-in browser holds. Over https it
	// has hostPrefix before it. The sign-in of plugins has another one, see
	// plugins.SessionCookieName.
	SessionCookie = "djl_stream_account"

	// deviceCookie says that this browser was signed in to an account before. It
	// signs nobody in, but strangers who guess at the account can't get in the
	// way of a browser that has it.
	deviceCookie         = "djl_stream_device"
	deviceCookieLifetime = 365 * 24 * time.Hour

	// hostPrefix makes browsers take the cookie from this host alone and only
	// over https, so that a sibling domain can't set one.
	hostPrefix = "__Host-"

	// maxCookies is how many cookies of one name are looked at. There can be
	// several over http, where a sibling domain can set some for this domain too.
	// Browsers send at most about 180 of them for one site.
	maxCookies      = 200
	maxCookieLength = 200
)

// SetCookies signs a browser in, and makes it one that is known.
func (s *SignedIn) SetCookies(w http.ResponseWriter, r *http.Request) {
	setSessionCookie(w, r, s.Token)
	http.SetCookie(w, newCookie(r, deviceCookie, s.device, deviceCookieLifetime))
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, newCookie(r, SessionCookie, token, sessionLifetime))
}

func newCookie(r *http.Request, name, value string, lifetime time.Duration) *http.Cookie {
	return &http.Cookie{ //nolint:gosec // G124: a server on a home network has no https, see RequestIsSecure
		Name:     cookieName(r, name),
		Value:    value,
		Path:     "/",
		MaxAge:   int(lifetime.Seconds()),
		HttpOnly: true,
		Secure:   plugins.RequestIsSecure(r),
		SameSite: http.SameSiteLaxMode,
	}
}

func cookieName(r *http.Request, name string) string {
	if plugins.RequestIsSecure(r) {
		return hostPrefix + name
	}
	return name
}

// cookiesOf returns the values of a cookie. Only the name that fits how the
// request came counts, as somebody on the way can add the other one.
func cookiesOf(r *http.Request, name string) []string {
	var values []string
	for _, cookie := range r.CookiesNamed(cookieName(r, name)) {
		if cookie.Value != "" && len(cookie.Value) <= maxCookieLength && len(values) < maxCookies {
			values = append(values, cookie.Value)
		}
	}
	return values
}

// newDevice returns the value of a device cookie. It is void once the password
// changes.
func (s *Service) newDevice(account *models.Account, passwordHash string) string {
	id := rand.Text()
	return strings.Join([]string{account.ID, id, s.signDevice(account.ID, id, passwordHash)}, ".")
}

// deviceOf returns which known browser of an account sent these device cookies,
// or nothing.
func (s *Service) deviceOf(cookies []string, account *models.Account, passwordHash string) string {
	for _, value := range cookies {
		parts := strings.Split(value, ".")
		if len(parts) != 3 || parts[0] != account.ID {
			continue
		}
		if hmac.Equal([]byte(parts[2]), []byte(s.signDevice(account.ID, parts[1], passwordHash))) {
			return parts[1]
		}
	}
	return ""
}

func (s *Service) signDevice(accountID, id, passwordHash string) string {
	mac := hmac.New(sha256.New, s.deviceSecret)
	mac.Write([]byte(strings.Join([]string{accountID, id, passwordHash}, "\n")))
	return hex.EncodeToString(mac.Sum(nil))
}

// SignOut ends the session of the browser that sent a request. The browser is
// still known afterwards.
func (s *Service) SignOut(w http.ResponseWriter, r *http.Request) {
	s.endBrowser(r)
	http.SetCookie(w, newCookie(r, SessionCookie, "", -time.Second))

	// The next person at this browser must not chat as this one.
	chatCookie := newCookie(r, "", "", -time.Second) //nolint:gosec // G124: see newCookie
	chatCookie.Name = utils.ChatAccessTokenCookieName
	http.SetCookie(w, chatCookie)
}
