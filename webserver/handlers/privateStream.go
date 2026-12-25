package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/privatestream"
	"github.com/Anthonysu798/djl-stream/static"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/handlers/generated"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
	webutils "github.com/Anthonysu798/djl-stream/webserver/utils"
)

const signInMaxBodyBytes = 4 << 10

// PrivateStreamPage serves the page that asks for the password. Everyone can
// open it, so nothing about the stream may be part of it.
func (h *Handlers) PrivateStreamPage(w http.ResponseWriter, r *http.Request) {
	middleware.DisableCache(w)
	w.Header().Set("X-Robots-Tag", "noindex")
	w.Header().Set("Referrer-Policy", "no-referrer")

	if !h.privateStream.Enabled() {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	if utils.IsUserAgentABot(r.UserAgent()) {
		h.previewPrivateStream(w, r)
		return
	}
	h.IndexHandler(w, r)
}

// previewPrivateStream answers the services that show a preview of a link. They
// get the name and the logo, like everyone who opens the link.
func (h *Handlers) previewPrivateStream(w http.ResponseWriter, r *http.Request) {
	tmpl, err := static.GetPrivatePreviewTemplate()
	if err != nil {
		webutils.InternalErrorHandler(w, err)
		return
	}

	origin := h.configRepository.GetServerURL()
	if origin == "" {
		origin = "http://" + r.Host
	}
	var page bytes.Buffer
	if err := tmpl.Execute(&page, map[string]string{
		"Name":        configrepository.PublicName(h.configRepository),
		"Description": "A private stream.",
		"Image":       origin + "/logo/external",
	}); err != nil {
		webutils.InternalErrorHandler(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(page.Bytes())
}

// GetAccess tells whether this visitor may watch, and what the password page
// shows. Everyone can ask, so it has nothing that the owner wants to hide.
func (h *Handlers) GetAccess(w http.ResponseWriter, r *http.Request) {
	middleware.DisableCache(w)

	access := h.privateStream.Access()
	response := generated.Access{Private: access.Private(), SignedIn: access.Admits(r)}
	if access.Private() {
		name := configrepository.PublicName(h.configRepository)
		response.Name = &name
		if access.ShowsLiveState() {
			online := h.stream.GetStatus().Online
			response.Online = &online
		}
	}
	webutils.WriteResponse(w, response)
}

// SignInToStream lets a browser in that sends the password or the key of the
// guest link.
func (h *Handlers) SignInToStream(w http.ResponseWriter, r *http.Request) {
	middleware.DisableCache(w)

	if !h.isFromThisSite(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	// Another website can make a browser send this type only after asking.
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		http.Error(w, "The request has to be application/json", http.StatusUnsupportedMediaType)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, signInMaxBodyBytes))
	var request generated.SignInToStreamJSONRequestBody
	if err != nil || json.Unmarshal(body, &request) != nil {
		webutils.WriteSimpleResponse(w, false, "The request could not be read.")
		return
	}

	access := h.privateStream.Access()
	if !access.Private() {
		webutils.WriteSimpleResponse(w, true, "The stream is not private.")
		return
	}

	var session string
	if request.GuestKey != nil {
		session, err = access.SignInAsGuest(*request.GuestKey)
	} else {
		session, err = access.SignIn(r, valueOf(request.Password))
	}
	if err != nil {
		rejectSignIn(w, err)
		return
	}

	access.Remember(w, r, session, valueOf(request.Embedded))
	webutils.WriteSimpleResponse(w, true, "Signed in.")
}

// isFromThisSite reports whether a request comes from a page of this server, or
// from a client that is no browser. Another website could otherwise use up the
// guesses of everyone at the address of whoever visits it. An embed is a page of
// this server, whatever website it is on.
func (h *Handlers) isFromThisSite(r *http.Request) bool {
	// Browsers send this over https and to localhost, and no page can change it.
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" {
		return site == "same-origin" || site == "none"
	}

	header := r.Header.Get("Origin")
	if header == "" {
		return true
	}
	origin, err := url.Parse(header)
	if err != nil || origin.Host == "" {
		return false
	}
	if strings.EqualFold(origin.Host, r.Host) {
		return true
	}
	// A proxy may have replaced the host with one of its own.
	server, err := url.Parse(h.configRepository.GetServerURL())
	return err == nil && strings.EqualFold(origin.Host, server.Host)
}

func rejectSignIn(w http.ResponseWriter, reason error) {
	if errors.Is(reason, privatestream.ErrTooManyGuesses) {
		webutils.WriteTooManyRequests(w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	if err := json.NewEncoder(w).Encode(models.BaseAPIResponse{Message: reason.Error()}); err != nil {
		log.Debugln("unable to answer a sign-in:", err)
	}
}

// valueOf returns what an optional part of a request holds, or the zero value.
func valueOf[T any](optional *T) T {
	if optional == nil {
		var zero T
		return zero
	}
	return *optional
}
