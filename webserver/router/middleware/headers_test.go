package middleware

import (
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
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

type addressRepository struct {
	configrepository.ConfigRepository
	address string
}

func (r addressRepository) GetServerURL() string { return r.address }

// Behind a proxy that doesn't say how it was reached, cookies still have to be
// for https only.
func TestOwnSchemeIsKnown(t *testing.T) {
	for _, test := range []struct{ serverURL, host, header, want string }{
		{"https://live.example.org", "live.example.org", "", "https"},
		{"https://live.example.org/", "LIVE.example.org:443", "", "https"},
		{"https://live.example.org:8443", "live.example.org:8443", "", "https"},
		{"https://live.example.org", "live.example.org", "http", "http"},
		{"https://live.example.org", "live.example.org:8080", "", ""},
		{"https://live.example.org", "192.168.1.5", "", ""},
		{"http://live.example.org", "live.example.org", "", ""},
		{"", "live.example.org", "", ""},
	} {
		m := New(Deps{ConfigRepository: addressRepository{address: test.serverURL}})
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Host = test.host
		if test.header != "" {
			request.Header.Set("X-Forwarded-Proto", test.header)
		}
		got := ""
		m.KnowOwnScheme(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			got = r.Header.Get("X-Forwarded-Proto")
		})).ServeHTTP(httptest.NewRecorder(), request)
		if got != test.want {
			t.Errorf("%+v: %q", test, got)
		}
	}
}

func TestPublicFilesAreIsolated(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"page.html", "image.svg", "picture.png", "no-extension", "paper.pdf"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("<html><script>alert(1)</script></html>"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	handler := IsolatePublicFiles(http.FileServer(http.Dir(dir)))

	for name, sandboxed := range map[string]bool{
		"page.html": true, "image.svg": true, "picture.png": true, "no-extension": true, "paper.pdf": false, "missing.html": true,
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+name, nil))

		policy := rec.Header().Get("Content-Security-Policy")
		if got := strings.HasPrefix(policy, "sandbox"); got != sandboxed {
			t.Errorf("%s: policy = %q, sandboxed = %v, want %v", name, policy, got, sandboxed)
		}
		if strings.Contains(policy, "allow-same-origin") {
			t.Errorf("%s keeps the origin of the server: %q", name, policy)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q", name, got)
		}
		if name == "paper.pdf" && rec.Header().Get("Content-Type") != "application/pdf" {
			t.Errorf("a file that is not isolated is served as %q", rec.Header().Get("Content-Type"))
		}
	}
}

func TestEverythingIsProtected(t *testing.T) {
	answer := func(path, scheme string) http.Header {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("X-Forwarded-Proto", scheme)
		rec := httptest.NewRecorder()
		Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			SetHeaders(w, r, "nonce-abc")
		})).ServeHTTP(rec, request)
		return rec.Header()
	}
	for path, isEmbed := range map[string]bool{
		"/": false, "/dashboard/setup/": false, "/embedded": false, "/embed/video": true, "/embed/video/": true,
		"/embed/chat": true, "/embed/chat/readonly/": true, "/embed/chat/readwrite": true,
		// Nothing is there, so it answers with a page of the site.
		"/embed/": false, "/embed/nothing/": false, "/embed/video/nothing": false, "/embed/video/../../": false,
	} {
		header := answer(path, "http")
		canBeFramed := header.Get("X-Frame-Options") == "" && !strings.Contains(header.Get("Content-Security-Policy"), "frame-ancestors")
		isKept := header.Get("X-Frame-Options") == "SAMEORIGIN" && strings.Contains(header.Get("Content-Security-Policy"), "frame-ancestors 'self'")
		if canBeFramed != isEmbed || isKept == isEmbed {
			t.Errorf("%s: %v", path, header)
		}
		if header.Get("X-Content-Type-Options") != "nosniff" || header.Get("Strict-Transport-Security") != "" {
			t.Errorf("%s: %v", path, header)
		}
	}
	if header := answer("/", "https"); header.Get("Strict-Transport-Security") == "" {
		t.Error("over https, the next visit can be over http")
	}
}

func TestPagePolicy(t *testing.T) {
	rec := httptest.NewRecorder()
	SetHeaders(rec, httptest.NewRequest(http.MethodGet, "/", nil), "nonce-abc")
	policy := rec.Header().Get("Content-Security-Policy")
	for _, directive := range []string{"script-src 'nonce-abc' 'self'", "object-src 'none'", "base-uri 'self'"} {
		if !strings.Contains(policy, directive) {
			t.Errorf("policy %q lacks %q", policy, directive)
		}
	}
}

func TestAPIBodiesAreLimited(t *testing.T) {
	var read int
	handler := LimitAPIBody(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		read = len(body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	large := strings.Repeat("a", 2*maxAPIBodyBytes)

	tests := []struct {
		name, path, body string
		hideLength       bool
		wantStatus       int
	}{
		{"usual", "/api/chat/register", "{}", false, http.StatusOK},
		{"large", "/api/chat/register", large, false, http.StatusRequestEntityTooLarge},
		{"large without a length", "/api/chat/register", large, true, http.StatusBadRequest},
		{"upload by the admin", "/api/admin/config/logo", large, false, http.StatusOK},
	}
	for _, test := range tests {
		read = 0
		req := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body))
		if test.hideLength {
			req.ContentLength = -1
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != test.wantStatus {
			t.Errorf("%s: status = %d, want %d", test.name, rec.Code, test.wantStatus)
		}
		if rec.Code != http.StatusOK && read > maxAPIBodyBytes {
			t.Errorf("%s: %d bytes were read", test.name, read)
		}
	}
}

// A new page for other websites has to be in isEmbed, or they can't show it.
func TestEmbedPagesCanBeFramed(t *testing.T) {
	const pages = "../../../web/pages"
	found := 0
	err := filepath.WalkDir(pages+"/embed", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Name() != "index.tsx" {
			return err
		}
		found++
		address := strings.TrimPrefix(filepath.ToSlash(filepath.Dir(file)), pages)
		if !isEmbed(address) || !isEmbed(address+"/") {
			t.Errorf("other websites can't show %s", address)
		}
		return nil
	})
	if err != nil || found == 0 {
		t.Errorf("found %d pages, %v", found, err)
	}
}
