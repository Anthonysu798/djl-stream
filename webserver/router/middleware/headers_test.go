package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

// The routes that decide who sees the admin, as the router has them.
func newAdminRoutes(m *Middleware) http.Handler {
	page := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }
	admin := DenyFraming(page)
	r := chi.NewRouter()
	r.HandleFunc("/admin/login/", m.AdminSignInPage(admin))
	r.HandleFunc("/admin/*", m.RequireAdminAuth(admin))
	r.HandleFunc("/*", CanonicalAdminPath(page))
	return r
}

func TestAdminHasNoWayAround(t *testing.T) {
	routes := newAdminRoutes(newSignInMiddleware(t))

	for _, address := range []string{
		"/admin/",
		"/admin/authorize/",
		"/admin/authorize/index.html",
		"/admin/%61uthorize/",
		"/%61dmin/",
		"/%61dmin/authorize/?client_id=a%26b",
		"/admin%2Fauthorize%2F",
		"/x/%2e%2e/admin/authorize/",
		"/%2Fadmin/authorize/",
	} {
		for _, signedIn := range []bool{false, true} {
			target := "http://stream.example" + address
			rec := httptest.NewRecorder()
			for range 3 {
				req := httptest.NewRequest(http.MethodGet, target, nil)
				if signedIn {
					req.SetBasicAuth("admin", "right")
				}
				rec = httptest.NewRecorder()
				routes.ServeHTTP(rec, req)
				if rec.Code != http.StatusTemporaryRedirect {
					break
				}
				target = "http://stream.example" + rec.Header().Get("Location")
			}
			if !signedIn && rec.Code != http.StatusUnauthorized {
				t.Errorf("%s without a password: got %d", address, rec.Code)
			}
			if signedIn && (rec.Code != http.StatusOK || rec.Header().Get("X-Frame-Options") != "DENY") {
				t.Errorf("%s signed in: got %d, framing %q", address, rec.Code, rec.Header().Get("X-Frame-Options"))
			}
		}
	}
}

func TestOtherPagesKeepTheirAddress(t *testing.T) {
	routes := newAdminRoutes(newSignInMiddleware(t))
	for _, address := range []string{"/", "/administrator/", "/caf%C3%A9/", "/a%2Fb"} {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://stream.example"+address, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s: got %d", address, rec.Code)
		}
	}
}
