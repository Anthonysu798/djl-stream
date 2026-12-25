package router

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CAFxX/httpcompression"
	"github.com/go-chi/chi/v5"
	chiMW "github.com/go-chi/chi/v5/middleware"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/config"
	apcontrollers "github.com/Anthonysu798/djl-stream/services/activitypub/controllers"
	"github.com/Anthonysu798/djl-stream/webserver/handlers"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
)

const (
	pluginUploadReadTimeout = 5 * time.Minute

	// openRequestsLimit is how long a stopping server waits for the requests
	// that are still open. Event streams never end by themselves.
	openRequestsLimit = 2 * time.Second

	// recordingPath is where recordings are downloaded, which can take hours.
	recordingPath = "/api/admin/recordings/"
)

func withPluginUploadReadTimeout(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/admin/plugins" {
			_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(pluginUploadReadTimeout))
		}

		next.ServeHTTP(w, r)
	})
}

// Start starts the router for the http, ws, and rtmp. It blocks until ctx ends
// and the server has stopped.
//
// cfg supplies the bound port + IP for the public web server. h carries
// dependency-injected handler methods. Free-function handlers (the
// majority during the migration) are referenced directly by package
// path; methods on *handlers.Handlers are registered via the h receiver.
// mw carries the methodified HTTP middleware (admin basic-auth, federation
// content-type gating). apc carries the methodified ActivityPub HTTP
// handler set. viewerGate keeps out visitors who may not watch.
func Start(ctx context.Context, cfg *config.Config, enableVerboseLogging bool, h *handlers.Handlers, mw *middleware.Middleware, apc *apcontrollers.Controllers, pluginContent http.Handler, pluginAdmin http.Handler, viewerGate func(http.Handler) http.Handler) error {
	// The gate goes around everything below, the outer mux included, so an
	// unauthenticated visitor can't reach the page, the video, chat, or the API.
	// It lets everyone through while the stream is public and no plugin asks for
	// a sign-in.
	handler := chiMW.Recoverer(mw.KnowOwnScheme(middleware.Protect(viewerGate(routes(h, mw, apc, pluginContent, pluginAdmin)))))
	if enableVerboseLogging {
		handler = chiMW.RequestLogger(&chiMW.DefaultLogFormatter{Logger: log.StandardLogger(), NoColor: true})(handler)
	}

	port := cfg.WebServerPort
	ip := cfg.WebServerIP

	// Allow cleartext (unencrypted) HTTP/2 in addition to HTTP/1, replacing the
	// previously used and now-deprecated golang.org/x/net/http2/h2c wrapper.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	compress, _ := newHTTPCompressionAdapter()
	server := &http.Server{
		Addr:              net.JoinHostPort(ip, strconv.Itoa(port)),
		ReadHeaderTimeout: 4 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
		Handler:           withPluginUploadReadTimeout(compress(handler)),
		Protocols:         protocols,
	}

	if ip != "0.0.0.0" {
		log.Infof("Web server is listening at %s:%d.", ip, port)
	} else {
		log.Infof("Web server is listening on port %d.", port)
	}
	log.Infoln("Configure this server by visiting /admin.")

	return serve(ctx, server)
}

// appRoutes returns the routes of the app itself.
func appRoutes(h *handlers.Handlers, mw *middleware.Middleware, apc *apcontrollers.Controllers, pluginContent http.Handler) chi.Router {
	// @behlers New Router
	r := chi.NewRouter()

	addStaticFileEndpoints(r, h, apc)

	// websocket
	r.HandleFunc("/ws", h.HandleWebsocketConnection)

	// Pictures that people uploaded for their account.
	r.HandleFunc("/media/avatars/*", h.ServeAvatar)
	r.HandleFunc("/media/banners/*", h.ServeBanner)

	// serve files
	fs := http.FileServer(http.Dir(config.PublicFilesPath))
	r.Handle("/public/*", middleware.IsolatePublicFiles(http.StripPrefix("/public/", fs)))

	// Return HLS video
	r.HandleFunc("/hls/*", h.HandleHLSRequest)

	// The admin web app. Its sign-in page is the one part open to everyone.
	// None of it can be shown inside another website.
	adminApp := middleware.DenyFraming(h.IndexHandler)
	r.HandleFunc("/admin/login", mw.AdminSignInPage(adminApp))
	r.HandleFunc("/admin/login/", mw.AdminSignInPage(adminApp))
	r.HandleFunc("/admin/*", mw.RequireAdminAuth(adminApp))

	// The password page of a private stream.
	r.HandleFunc("/private", h.PrivateStreamPage)
	r.HandleFunc("/private/", h.PrivateStreamPage)

	// Single ActivityPub Actor
	r.HandleFunc("/federation/user/*", mw.RequireActivityPubOrRedirect(apc.ActorHandler))

	// Single AP object
	r.HandleFunc("/federation/*", mw.RequireActivityPubOrRedirect(apc.ObjectHandler))

	// Plugin-served content: /plugins/<name>/* (static assets, dynamic
	// on_http_request handlers, and host-owned SSE streams). nil when the
	// plugin host is disabled or failed to start.
	if pluginContent != nil {
		r.Handle("/plugins/*", pluginContent)
	}

	// The primary web app.
	r.HandleFunc("/*", middleware.CanonicalAdminPath(h.IndexHandler))

	// mount the api
	r.Mount("/api/", middleware.LimitAPIBody(handlers.New(h).Handler()))

	return r
}

// routes returns everything the web server answers, without the gate.
func routes(h *handlers.Handlers, mw *middleware.Middleware, apc *apcontrollers.Controllers, pluginContent http.Handler, pluginAdmin http.Handler) http.Handler {
	// Create a custom mux handler to intercept the /debug/vars endpoint.
	// This is a hack because Prometheus enables this endpoint by default
	// due to its use of expvar and we do not want this exposed.
	rootHandler := appRoutes(h, mw, apc, pluginContent)
	m := http.NewServeMux()

	// Plugin management API. Mounted on the outer mux (beside the OpenAPI
	// /api router, which owns /api/* via chi) so these routes don't collide
	// with the generated handler. nil when the plugin host is disabled.
	if pluginAdmin != nil {
		m.Handle("/api/admin/plugins", pluginAdmin)
		m.Handle("/api/admin/plugins/", pluginAdmin)
		// Plugin registry browse + install. Sibling prefix of
		// /api/admin/plugins/ so the trailing-slash matcher above
		// doesn't claim these paths. The pluginAdmin mux dispatches
		// the action (list / install) internally.
		m.Handle("/api/admin/plugin-registry/", pluginAdmin)
		m.Handle("/api/plugins/actions", pluginAdmin)
		// Plugin icons: GET /api/plugins/<name>/icon. The pluginAdmin
		// mux narrows on the /icon suffix internally; this prefix
		// mount just routes the namespace.
		m.Handle("/api/plugins/", pluginAdmin)
	}

	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/debug/vars":
			w.WriteHeader(http.StatusNotFound)
			return
		case "/embed/chat/", "/embed/chat":
			// Redirect /embed/chat
			http.Redirect(w, r, "/embed/chat/readonly", http.StatusTemporaryRedirect)
		default:
			rootHandler.ServeHTTP(w, r)
		}
	})

	return m
}

// serve runs the server until ctx ends, and returns nil once it has stopped.
func serve(ctx context.Context, server *http.Server) error {
	stopped := make(chan struct{})
	context.AfterFunc(ctx, func() {
		defer close(stopped)

		limitCtx, cancel := context.WithTimeout(context.Background(), openRequestsLimit)
		defer cancel()
		if err := server.Shutdown(limitCtx); err != nil {
			_ = server.Close()
		}
	})

	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-stopped
	return nil
}

// compressedTypes are the text formats worth compressing. Video, images and
// fonts are compressed already. Event streams are left out on purpose, since a
// compressor would hold events back.
var compressedTypes = []string{
	"text/html",
	"text/css",
	"text/plain",
	"text/xml",
	"text/csv",
	"text/markdown",
	"text/javascript",
	"application/javascript",
	"application/x-javascript",
	"application/json",
	"application/activity+json",
	"application/jrd+json",
	"application/ld+json",
	"application/manifest+json",
	"application/xml",
	"application/xrd+xml",
	"application/rss+xml",
	"application/atom+xml",
	"application/x-mpegurl",
	"application/vnd.apple.mpegurl",
	"audio/mpegurl",
	"image/svg+xml",
}

func newHTTPCompressionAdapter() (func(http.Handler) http.Handler, error) {
	compress, err := httpcompression.DefaultAdapter(
		httpcompression.ContentTypes(compressedTypes, false),
	)
	if err != nil {
		return nil, err
	}

	return func(next http.Handler) http.Handler {
		compressed := compress(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// The adapter drops the Range header of every request it handles
			// and sends the whole file, even for types it does not compress.
			// It also hides that ranges are possible, which browsers want to know
			// before they go on with an interrupted download.
			if r.Header.Get("Range") != "" || strings.HasPrefix(r.URL.Path, recordingPath) {
				w.Header().Add("Vary", "Accept-Encoding")
				next.ServeHTTP(w, r)
				return
			}
			compressed.ServeHTTP(w, r)
		})
	}, nil
}

func addStaticFileEndpoints(r chi.Router, h *handlers.Handlers, apc *apcontrollers.Controllers) {
	// Images
	r.HandleFunc("/thumbnail.jpg", h.GetThumbnail)
	r.HandleFunc("/preview.gif", h.GetPreview)
	r.HandleFunc("/media/channels/{channelID}/{file}", h.GetChannelPicture)
	r.HandleFunc("/logo", h.GetLogo)
	r.HandleFunc("/favicon.ico", h.GetFavicon)
	// return a logo that's compatible with external social networks
	r.HandleFunc("/logo/external", h.GetCompatibleLogo)

	// Custom Javascript
	r.HandleFunc("/customjavascript", h.ServeCustomJavascript)

	// robots.txt
	r.HandleFunc("/robots.txt", h.GetRobotsDotTxt)
	r.HandleFunc("/sitemap.xml", h.GetSitemap)

	// Return a single emoji image.
	emojiDir := config.EmojiDir
	if !strings.HasSuffix(emojiDir, "*") {
		emojiDir += "*"
	}
	r.HandleFunc(emojiDir, handlers.GetCustomEmojiImage)

	// WebFinger
	r.HandleFunc("/.well-known/webfinger", apc.WebfingerHandler)

	// Host Metadata
	r.HandleFunc("/.well-known/host-meta", apc.HostMetaController)

	// Nodeinfo v1
	r.HandleFunc("/.well-known/nodeinfo", apc.NodeInfoController)

	// x-nodeinfo v2
	r.HandleFunc("/.well-known/x-nodeinfo2", apc.XNodeInfo2Controller)

	// Nodeinfo v2
	r.HandleFunc("/nodeinfo/2.0", apc.NodeInfoV2Controller)

	// Instance details
	r.HandleFunc("/api/v1/instance", apc.InstanceV1Controller)
}
