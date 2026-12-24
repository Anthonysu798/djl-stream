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

// SetHeaders will set our global headers for web resources.
func SetHeaders(w http.ResponseWriter, nonce string) {
	// Content security policy
	csp := []string{
		fmt.Sprintf("script-src '%s' 'self'", nonce),
		"worker-src 'self' blob:", // No single quotes around blob:
	}
	w.Header().Set("Content-Security-Policy", strings.Join(csp, "; "))
}
