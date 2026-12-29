// Package platform answers the API of accounts, channels and everything around
// them. The routes are bound in webserver/handlers/platformRoutes.go, which
// also checks that a request that changes something comes from this site and
// that the admin is signed in for /admin.
package platform

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/broadcastrepository"
	"github.com/Anthonysu798/djl-stream/persistence/chatmessagerepository"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/accounts"
	"github.com/Anthonysu798/djl-stream/services/announcements"
	"github.com/Anthonysu798/djl-stream/services/botguard"
	"github.com/Anthonysu798/djl-stream/services/broadcasts"
	"github.com/Anthonysu798/djl-stream/services/channels"
	"github.com/Anthonysu798/djl-stream/services/chat"
	"github.com/Anthonysu798/djl-stream/services/copyright"
	"github.com/Anthonysu798/djl-stream/services/levels"
	"github.com/Anthonysu798/djl-stream/services/mailer"
	"github.com/Anthonysu798/djl-stream/services/media"
	"github.com/Anthonysu798/djl-stream/services/safety"
	"github.com/Anthonysu798/djl-stream/services/stream"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
)

// csrfHeader is what a client that sends no Origin has to set.
const csrfHeader = "X-DJL-Stream-CSRF-Protection"

// Deps are what the handlers need.
type Deps struct {
	Accounts              *accounts.Service
	Channels              *channels.Service
	Broadcasts            *broadcasts.Service
	Levels                *levels.Service
	Guard                 *botguard.Service
	Mailer                *mailer.Service
	Media                 *media.Service
	Safety                *safety.Service
	Announcements         *announcements.Service
	Copyright             *copyright.Service
	Chat                  *chat.Service
	ChatMessageRepository chatmessagerepository.ChatMessageRepository
	BroadcastRepository   *broadcastrepository.Repository
	// Stream is the server's own stream, the channel models.MainChannelHandle.
	Stream           *stream.Service
	ConfigRepository configrepository.ConfigRepository
	Config           *config.Config
}

// Handler answers the API of the platform.
type Handler struct {
	Deps
	// pages has what everybody sees of a channel, by its handle in lower case.
	pages *utils.RecentCache[string, *sharedPage]
}

// New returns a Handler.
func New(deps Deps) *Handler {
	return &Handler{Deps: deps, pages: newSharedPages()}
}

// Codes of errors that more than one handler answers with. The web interface
// translates them, see web/components/platform/errors.ts.
const (
	codeInvalid       = "invalid"
	codeSignedOut     = "signed_out"
	codeForbidden     = "forbidden"
	codeNotFound      = "not_found"
	codeTooMany       = "too_many_attempts"
	codeInternal      = "internal"
	codeNotOnThisSite = "not_on_this_site"
)

// FromThisSite refuses a request that another website made a browser send. The
// session cookie is not enough to tell.
func (h *Handler) FromThisSite(w http.ResponseWriter, r *http.Request) bool {
	if h.isFromThisSite(r) {
		return true
	}
	writeError(w, http.StatusForbidden, codeNotOnThisSite, "This request has to come from this site.", "")
	return false
}

func (h *Handler) isFromThisSite(r *http.Request) bool {
	// Browsers send this over https and to localhost, and no page can change it.
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" {
		return site == "same-origin"
	}
	header := r.Header.Get("Origin")
	if header == "" {
		return r.Header.Get(csrfHeader) == "1"
	}
	origin, err := url.Parse(header)
	if err != nil || origin.Host == "" {
		return false
	}
	if strings.EqualFold(origin.Host, r.Host) {
		return true
	}
	// A proxy may have replaced the host with one of its own.
	server, err := url.Parse(h.ConfigRepository.GetServerURL())
	return err == nil && server.Host != "" && strings.EqualFold(origin.Host, server.Host)
}

// requireAccount returns who sent the request, or answers it and returns nil.
func (h *Handler) requireAccount(w http.ResponseWriter, r *http.Request) *models.Account {
	account, _ := h.Accounts.Authenticate(r)
	if account == nil {
		writeError(w, http.StatusUnauthorized, codeSignedOut, "You have to sign in first.", "")
	}
	return account
}

// decode reads a JSON body into v, or answers the request and returns false.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	// Another website can make a browser send this type only after asking.
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, codeInvalid, "The request has to be application/json.", "")
		return false
	}
	body, err := io.ReadAll(r.Body)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", "The request is too large.", "")
		return false
	}
	if err != nil || json.Unmarshal(body, v) != nil {
		writeError(w, http.StatusBadRequest, codeInvalid, "The request could not be read.", "")
		return false
	}
	return true
}

// writeJSON answers with v. Nothing here may be kept by a cache, because most
// of it depends on who asks.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Debugln("unable to answer a request:", err)
	}
}

// writeDone answers a request that has nothing to tell.
func writeDone(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

// writeError refuses a request. field names what has to change, if anything.
func writeError(w http.ResponseWriter, status int, code, message, field string) {
	answer := generated.PlatformError{Code: code, Message: message}
	if field != "" {
		answer.Field = &field
	}
	writeJSON(w, status, answer)
}

// writeInternalError answers a request that failed for a reason of our own.
func writeInternalError(w http.ResponseWriter, err error) {
	log.Errorln("unable to answer a request:", err)
	writeError(w, http.StatusInternalServerError, codeInternal, "Something went wrong here. Try again.", "")
}

// mediaURL returns the address of an uploaded picture, or nil without one. kind
// is "avatars" or "banners".
func mediaURL(kind, file string) *string {
	if file == "" {
		return nil
	}
	address := "/media/" + kind + "/" + file
	return &address
}
