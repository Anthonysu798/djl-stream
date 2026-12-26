package middleware

import (
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/Anthonysu798/djl-stream/services/plugins"
)

// DenyFraming keeps other websites from showing a page inside their own, where
// a visitor could be led into clicking what they cannot see.
func DenyFraming(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		handler(w, r)
	}
}

// KnowOwnScheme makes a request for the address of this server count as https if
// the owner set an https address. Many proxies don't say how a visitor reached
// them unless they are told to, and cookies would then go without Secure.
func (m *Middleware) KnowOwnScheme(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil && len(r.Header.Values("X-Forwarded-Proto")) == 0 && isSecureAddress(m.configRepository.GetServerURL(), r.Host) {
			r.Header.Set("X-Forwarded-Proto", "https")
		}
		next.ServeHTTP(w, r)
	})
}

// isSecureAddress reports whether serverURL is https and has this host.
func isSecureAddress(serverURL, host string) bool {
	address, err := url.Parse(serverURL)
	if err != nil || address.Scheme != "https" || address.Host == "" {
		return false
	}
	return strings.EqualFold(strings.TrimSuffix(address.Host, ":443"), strings.TrimSuffix(host, ":443"))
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

// maxAPIBodyBytes is more than any request to the public API needs. The largest
// is a picture of 200 KB, which takes a third more as a data URL.
const maxAPIBodyBytes = 300 << 10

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

// strictTransport has browsers use https for half a year after a visit over https.
const strictTransport = "max-age=15552000"

// isEmbed reports whether an address is one of the pages that other websites show
// inside their own. Any other address below /embed/ answers with a page of the site,
// which they must not show.
func isEmbed(urlPath string) bool {
	switch strings.TrimSuffix(urlPath, "/") {
	case "/embed/video", "/embed/chat", "/embed/chat/readonly", "/embed/chat/readwrite":
		return true
	}
	return false
}

// Protect wraps everything the web server answers with the headers that all of it
// should have.
func Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if plugins.RequestIsSecure(r) {
			header.Set("Strict-Transport-Security", strictTransport)
		}
		// A page of a sibling domain that shows this site inside it comes with the
		// cookies, and could lead somebody into clicking what they don't see.
		if !isEmbed(r.URL.Path) {
			header.Set("X-Frame-Options", "SAMEORIGIN")
		}
		next.ServeHTTP(w, r)
	})
}

// SetHeaders sets the headers of a page of the web app.
func SetHeaders(w http.ResponseWriter, r *http.Request, nonce string) {
	// Content security policy
	csp := []string{
		fmt.Sprintf("script-src '%s' 'self'", nonce),
		"worker-src 'self' blob:", // No single quotes around blob:
		"object-src 'none'",
		// Plugin tabs inherit this policy and set a base of this server.
		"base-uri 'self'",
	}
	if !isEmbed(r.URL.Path) {
		csp = append(csp, "frame-ancestors 'self'")
	}
	w.Header().Set("Content-Security-Policy", strings.Join(csp, "; "))
}
