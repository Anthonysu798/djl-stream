package pluginhost

// The part of the viewer gate for private streams, where a shared password lets
// people in. See authgate.go for the rest.

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/privatestream"
	"github.com/Anthonysu798/djl-stream/utils"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
)

const (
	privateSignInPage = "/private/"
	privateSignInAPI  = "/api/access"

	// privateStreamCode tells the web app that a request failed because the
	// stream is private, so that it can ask for the password.
	privateStreamCode = "private_stream"
)

// privateExemptions is everything that answers without the password while the
// stream is private. Whatever is not listed is closed, also when it is new.
//
//   - admin: has a sign-in of its own, on every route.
//   - static-assets: the scripts, styles and fonts of the web app, which are the
//     same on every server. The password page needs them.
//   - logo, icon: the password page and the preview of a link to it show whose
//     stream this is.
//   - robots: says nothing about the server. Search engines have to be able to
//     read it to learn that they may not list the answers of the gate.
//   - private-stream-sign-in: the password page and what it calls.
//   - fediverse-actor: other servers need its key to believe that the stream has
//     left. It answers without the profile.
//   - external-api: every route checks an access token that the owner made.
//   - platform: the channels of other people, see platformgate.go.
var privateExemptions = []gateExemption{
	{"admin", exemptAdminRoutes},
	{"static-assets", exemptStaticAssets},
	{"logo", exemptLogoRoutes},
	{"icon", exemptIcon},
	{"robots", exemptRobots},
	{"private-stream-sign-in", exemptPrivateStreamSignIn},
	{"fediverse-actor", exemptFediverseActor},
	{"external-api", exemptExternalAPIRoutes},
	{"platform", exemptPlatform},
}

// exemptFediverseActor has the document of the actor, but not its inbox, outbox
// and followers.
func exemptFediverseActor(r *http.Request, _ string, _ AuthGateSettings) bool {
	name, isActor := strings.CutPrefix(r.URL.Path, "/federation/user/")
	return isActor && name != "" && !strings.Contains(name, "/") && (r.Method == http.MethodGet || r.Method == http.MethodHead)
}

// exemptPrivateStreamSignIn has the exact addresses of the password page and its
// API. A prefix would be too much: "/private/index.html" is the viewer's page.
func exemptPrivateStreamSignIn(r *http.Request, _ string, _ AuthGateSettings) bool {
	return r.URL.Path == privateSignInPage || r.URL.Path == "/private" || r.URL.Path == privateSignInAPI
}

func exemptIcon(r *http.Request, _ string, _ AuthGateSettings) bool {
	return r.URL.Path == "/favicon.ico"
}

func exemptRobots(r *http.Request, _ string, _ AuthGateSettings) bool {
	return r.URL.Path == "/robots.txt"
}

// ViewerGate returns the gate in front of every route. A private stream comes
// first, then the login plugin, if there is one. host is nil when the plugins
// could not be started, which must not open a private stream.
func ViewerGate(host *Host, private *privatestream.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if host != nil {
			next = host.pluginGate(next)
		}
		return privateGate(private, next)
	}
}

func (h *Host) pluginGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slug, loaded := h.manager.ActiveAuthGate()
		h.serveGated(w, r, next, slug, loaded)
	})
}

func privateGate(private *privatestream.Service, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if firstExemption(privateExemptions, r, "", AuthGateSettings{}) != "" {
			next.ServeHTTP(w, r)
			return
		}

		access := private.Access()
		admitted, isNew := access.Admit(r)
		if !admitted {
			rejectVisitor(w, r)
			return
		}
		if isNew {
			access.Remember(w, r, privatestream.PasswordSession, false)
		}

		// Chat and the event streams of plugins stay connected for hours. They end
		// when the password is no longer the one that let them in, or when a
		// public stream becomes private.
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		defer context.AfterFunc(access.Context(), cancel)()

		if access.Private() || r.Header.Get("Upgrade") != "" {
			w = &admittedWriter{ResponseWriter: w, access: access}
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// rejectVisitor leads someone who opens a page to the password, and tells
// everything else that it is needed.
func rejectVisitor(w http.ResponseWriter, r *http.Request) {
	middleware.DisableCache(w)
	w.Header().Set("X-Robots-Tag", "noindex")

	if isPageVisit(r) {
		target := privateSignInPage
		if r.URL.RequestURI() != "/" {
			target += "?next=" + url.QueryEscape(r.URL.RequestURI())
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	}

	// Players answer this by sending the password that is part of the address
	// they were given, or by asking for it. A browser would cover the page with a
	// dialog of its own, and the video of a page is requested by AppleCoreMedia on
	// Apple's devices.
	if !middleware.IsBrowser(r) && !strings.HasPrefix(r.UserAgent(), "AppleCoreMedia") {
		w.Header().Set("WWW-Authenticate", `Basic realm="Private stream", charset="UTF-8"`)
	}
	middleware.EnableCors(w)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(models.BaseAPIResponse{
		Message:   "This stream is private. A password is needed to watch it.",
		ErrorCode: privateStreamCode,
	})
}

// isPageVisit reports whether r is someone opening a page, or a service that
// wants to show a preview of one.
func isPageVisit(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	return strings.Contains(r.Header.Get("Accept"), "text/html") || utils.IsUserAgentABot(r.UserAgent())
}

// admittedWriter writes the answer to a visitor who was let in.
type admittedWriter struct {
	http.ResponseWriter
	access  *privatestream.Access
	started bool
}

// start keeps the answer out of shared caches. A proxy or a content delivery
// network that kept a video segment would hand it to people without the password.
func (w *admittedWriter) start() {
	if w.started {
		return
	}
	w.started = true
	if !w.access.Private() {
		return
	}

	directives := []string{"private"}
	for _, directive := range strings.Split(w.Header().Get("Cache-Control"), ",") {
		directive = strings.TrimSpace(directive)
		if directive != "" && !strings.EqualFold(directive, "public") && !strings.EqualFold(directive, "private") {
			directives = append(directives, directive)
		}
	}
	w.Header().Set("Cache-Control", strings.Join(directives, ", "))
	w.Header().Set("X-Robots-Tag", "noindex")
}

func (w *admittedWriter) WriteHeader(status int) {
	w.start()
	w.ResponseWriter.WriteHeader(status)
}

func (w *admittedWriter) Write(data []byte) (int, error) {
	w.start()
	return w.ResponseWriter.Write(data)
}

func (w *admittedWriter) Flush() {
	w.start()
	_ = http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *admittedWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Hijack hands over the connection of a websocket, which outlives the request.
func (w *admittedWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, buffer, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err != nil {
		return nil, nil, err
	}
	stop := context.AfterFunc(w.access.Context(), func() { _ = conn.Close() })
	return &admittedConn{Conn: conn, stop: stop}, buffer, nil
}

type admittedConn struct {
	net.Conn
	stop func() bool
}

func (c *admittedConn) Close() error {
	c.stop()
	return c.Conn.Close()
}
