package plugins

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"

	extism "github.com/extism/go-sdk"
	"github.com/gobwas/glob"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/utils"
)

// privateHostsEnv names the hosts on the owner's own network that plugins may
// reach, as a comma-separated list of names, addresses and patterns.
const privateHostsEnv = "DJL_STREAM_PLUGIN_PRIVATE_HOSTS"

// extism's built-in http_request sends plugin fetches through
// http.DefaultClient and checks network.allowedHosts only against the initial
// URL. Re-check every redirect hop against the calling plugin's allowlist so a
// permitted host cannot bounce the request somewhere the plugin isn't allowed
// to reach, and check the address that each hop connects to. Requests without
// a plugin in their context keep Go's default behavior. Don't replace
// http.DefaultClient anywhere in the process; doing so drops these checks.
func init() {
	http.DefaultClient.CheckRedirect = checkPluginRedirect
	http.DefaultClient.Transport = newPluginTransport(os.Getenv(privateHostsEnv))
}

// pluginTransport keeps the requests of plugins out of loopback and private
// networks, whatever name leads there.
type pluginTransport struct {
	public       http.RoundTripper
	privateHosts []string
}

func newPluginTransport(privateHosts string) *pluginTransport {
	t := &pluginTransport{public: utils.GetPublicHTTPTransport()}
	for _, host := range strings.Split(privateHosts, ",") {
		if host = strings.TrimSpace(host); host != "" {
			t.privateHosts = append(t.privateHosts, host)
		}
	}
	return t
}

func (t *pluginTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if callingPlugin(req) == nil || hostAllowed(t.privateHosts, req.URL.Hostname()) {
		return http.DefaultTransport.RoundTrip(req)
	}

	resp, err := t.public.RoundTrip(req)
	if !errors.Is(err, utils.ErrNotPublic) {
		return resp, err
	}

	// Answer the plugin instead of failing the call, for the reason given in
	// checkPluginRedirect.
	log.Warnf("Kept a plugin from reaching %q on a private network. If you want plugins to reach it, add it to %s.", req.URL.Hostname(), privateHostsEnv)
	return &http.Response{
		Status:     "403 Forbidden",
		StatusCode: http.StatusForbidden,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     http.Header{"Content-Type": {"text/plain; charset=utf-8"}},
		Body:       io.NopCloser(strings.NewReader("DJL Stream does not let plugins reach private networks.")),
		Request:    req,
	}, nil
}

func callingPlugin(req *http.Request) *extism.Plugin {
	p, _ := req.Context().Value(extism.PluginCtxKey("plugin")).(*extism.Plugin)
	return p
}

func checkPluginRedirect(req *http.Request, via []*http.Request) error {
	p := callingPlugin(req)
	if p == nil {
		// Go's default policy when CheckRedirect is nil.
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
	if len(via) >= 10 || !hostAllowed(p.AllowedHosts, req.URL.Hostname()) {
		// Hand the plugin the 3xx unfollowed instead of failing the call: an
		// error here panics inside the extism host function, which leaks the
		// guest shadow stack and forces a plugin reload.
		return http.ErrUseLastResponse
	}
	return nil
}

// hostAllowed mirrors extism's initial allowedHosts check: exact match or
// gobwas glob match against the URL hostname.
func hostAllowed(allowed []string, host string) bool {
	for _, pattern := range allowed {
		if pattern == host {
			return true
		}
		if g, err := glob.Compile(pattern); err == nil && g.Match(host) {
			return true
		}
	}
	return false
}
