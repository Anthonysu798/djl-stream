package middleware

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
)

// DenyFraming keeps other websites from showing a page inside their own, where
// a visitor could be led into clicking what they cannot see.
func DenyFraming(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		handler(w, r)
	}
}

// CanonicalAdminPath wraps the handler for everything that is not another
// route. The router matches addresses as they were written, so an admin page
// asked for as "/%61dmin/" ends up here, past the checks of the admin. It is
// sent to its proper address.
func CanonicalAdminPath(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cleaned := path.Clean("/" + r.URL.Path); r.URL.RawPath != "" && strings.HasPrefix(cleaned+"/", adminHomePath) {
			if strings.HasSuffix(r.URL.Path, "/") {
				cleaned += "/"
			}
			DisableCache(w)
			target := url.URL{Path: cleaned, RawQuery: r.URL.RawQuery}
			http.Redirect(w, r, target.String(), http.StatusTemporaryRedirect) //nolint:gosec // G710: always a path of this server's admin
			return
		}
		handler(w, r)
	}
}

// publicFilesSandbox lets a page run scripts, but as a website of its own
// that has no access to this one.
const publicFilesSandbox = "sandbox allow-scripts allow-forms allow-modals allow-popups allow-popups-to-escape-sandbox allow-downloads allow-presentation"

// IsolatePublicFiles wraps the handler for files that plugins and the owner
// put on this server. A page or an SVG image among them may hold scripts,
// which must not act as whoever opens it, such as the admin.
func IsolatePublicFiles(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Lets an isolated page load the files next to it.
		EnableCors(w)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Browsers don't show a PDF in a sandbox, and it runs no scripts of ours.
		if !strings.EqualFold(path.Ext(r.URL.Path), ".pdf") {
			w.Header().Set("Content-Security-Policy", publicFilesSandbox)
		}
		next.ServeHTTP(w, r)
	})
}

// maxAPIBodyBytes is far more than any request to the public API needs.
const maxAPIBodyBytes = 256 << 10

// LimitAPIBody wraps the API and limits the size of requests from the public.
// The admin uploads images through it.
func LimitAPIBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/admin/") {
			if r.ContentLength > maxAPIBodyBytes {
				http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxAPIBodyBytes)
		}
		next.ServeHTTP(w, r)
	})
}

// SetHeaders will set our global headers for web resources.
func SetHeaders(w http.ResponseWriter, nonce string) {
	// Content security policy
	csp := []string{
		fmt.Sprintf("script-src '%s' 'self'", nonce),
		"worker-src 'self' blob:", // No single quotes around blob:
		"object-src 'none'",
		// Plugin tabs inherit this policy and set a base of this server.
		"base-uri 'self'",
	}
	w.Header().Set("Content-Security-Policy", strings.Join(csp, "; "))
}
