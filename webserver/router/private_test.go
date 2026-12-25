package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/pluginhost"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/privatestream"
	"github.com/Anthonysu798/djl-stream/webserver/handlers"
)

// openOnPrivateStream is every route that answers without the password while the
// stream is private, apart from those that check a credential of their own under
// /admin/, /api/admin/ and /api/integrations/. A new route is closed. Before
// adding one here, see privateExemptions in pluginhost.
var openOnPrivateStream = []string{
	"/api/access",
	"/favicon.ico",
	"/logo",
	"/logo/external",
	"/private",
	"/private/",
	"/robots.txt",

	// The platform. The password is only about the server's own stream.
	"/",
	"/api/categories",
	"/api/channels",
	"/api/emoji",
	"/api/platform",
	"/api/search",
	"/img/emoji/x",
	"/media/avatars/x",
	"/media/banners/x",
	"/media/channels/x/x",
	"/sitemap.xml",
}

// openBelowOnPrivateStream is the same for everything below an address.
var openBelowOnPrivateStream = []string{"/api/account/", "/api/channels/", "/api/creator/"}

var routeParameter = regexp.MustCompile(`\{[^}]*\}|\*`)

func TestPrivateStreamClosesEveryRoute(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	private := privatestream.New(privatestream.Deps{
		ConfigRepository: configrepository.New(ds),
		HasAdminSession:  func(*http.Request) bool { return false },
	})
	on, password := true, "a family password"
	if err := private.Update(privatestream.Change{Enabled: &on, Password: &password}); err != nil {
		t.Fatal(err)
	}

	// The gate, in front of a server that answers everything.
	gated := pluginhost.ViewerGate(nil, private)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	reaches := func(method, path string) bool {
		w := httptest.NewRecorder()
		gated.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w.Code == http.StatusTeapot
	}

	// These are on the mux around the app's routes.
	paths := map[string]bool{
		"/api/plugins/actions": true, "/api/plugins/x/icon": true, "/debug/vars": true,
		"/embed/chat": true, "/embed/chat/": true, "/embed/video/": true, "/": true,
	}
	h := &handlers.Handlers{}
	for prefix, routes := range map[string]http.Handler{
		"":     appRoutes(h, nil, nil, http.NotFoundHandler()),
		"/api": handlers.New(h).Handler(),
	} {
		if err := chi.Walk(routes.(chi.Routes), func(_, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
			paths[prefix+routeParameter.ReplaceAllString(route, "x")] = true
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	if len(paths) < 100 {
		t.Fatalf("found only %d routes", len(paths))
	}

	for path := range paths {
		hasOwnCredential := strings.HasPrefix(path, "/admin/") || strings.HasPrefix(path, "/api/admin/") ||
			strings.HasPrefix(path, "/api/integrations/")
		want := hasOwnCredential || slices.Contains(openOnPrivateStream, path) ||
			slices.ContainsFunc(openBelowOnPrivateStream, func(prefix string) bool { return strings.HasPrefix(path, prefix) })
		for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete, http.MethodOptions} {
			// The key of the actor can be fetched, and nothing sent to it.
			want := want || (path == "/federation/user/x" && method == http.MethodGet)
			if got := reaches(method, path); got != want {
				t.Errorf("%s %s answers without the password: %v, want %v", method, path, got, want)
			}
			// The channel of the server itself is the private one.
			if main := strings.Replace(path, "/api/channels/x", "/api/channels/main", 1); main != path && reaches(method, main) {
				t.Errorf("%s %s answers without the password", method, main)
			}
		}
	}
}
