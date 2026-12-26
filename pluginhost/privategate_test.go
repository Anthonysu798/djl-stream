package pluginhost

import (
	"bufio"
	"context"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/services/privatestream"
)

const (
	privatePassword = "a family password"
	browserAgent    = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15"
	playerAgent     = "VLC/3.0.21 LibVLC/3.0.21"
	pageAccept      = "text/html,application/xhtml+xml,*/*;q=0.8"
)

func newPrivateStream(t *testing.T, enabled bool) *privatestream.Service {
	t.Helper()
	ds, err := datastore.SetupPersistence(":memory:", os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	private := privatestream.New(privatestream.Deps{
		ConfigRepository: configrepository.New(ds),
		HasAdminSession: func(r *http.Request) bool {
			cookie, err := r.Cookie("admin")
			return err == nil && cookie.Value == "yes"
		},
	})
	password := privatePassword
	if err := private.Update(privatestream.Change{Enabled: &enabled, Password: &password}); err != nil {
		t.Fatal(err)
	}
	return private
}

func viewerCookies(t *testing.T, private *privatestream.Service) []*http.Cookie {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, privateSignInAPI, nil)
	session, err := private.Access().SignIn(r, privatePassword)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	private.Access().Remember(w, r, session, false)
	return w.Result().Cookies()
}

func ask(gate http.Handler, method, target string, header http.Header, cookies ...*http.Cookie) *http.Response {
	r := httptest.NewRequest(method, target, nil)
	for name, values := range header {
		r.Header[name] = values
	}
	for _, cookie := range cookies {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	gate.ServeHTTP(w, r)
	return w.Result()
}

func TestPrivateGateIsPassthroughWhilePublic(t *testing.T) {
	next := &nextRecorder{}
	gate := ViewerGate(nil, newPrivateStream(t, false))(next.handler())
	if ask(gate, http.MethodGet, "/", nil); !next.served {
		t.Fatal("a public stream turned a visitor away")
	}
}

// Every way to write an address that leads to something the gate protects.
func TestPrivateGateClosesEverySpelling(t *testing.T) {
	next := &nextRecorder{}
	gate := ViewerGate(nil, newPrivateStream(t, true))(next.handler())

	for _, target := range []string{
		"/main", "/main/", "/%6dain/", "/MAIN/", "/main/?next=/admin/", "/index.html", "/%69ndex.html", "/;/admin/", "//admin/", "//index.html", "/./admin/",
		"/admin/../index.html", "/admin/%2e%2e/index.html", "/%61dmin/index.html", "/Admin/",
		"/private/index.html", "/private/%2e%2e/index.html", "/%70rivate/", "/private//", "/private/x", "/private.html",
		"/api/access/", "/api/access/../config", "/api/%61ccess", "/api/accessx",
		"/logo/", "/logo/external/../../index.html", "/logo%2fexternal", "/robots.txt/%2e%2e/index.html",
		"/favicon.ico/", "/sw.js/%2e%2e/index.html", "/%61pi/integrations/index.html", "/api/integrations",
		"/embed/video/", "/embed/chat/readwrite/", "/embed/chat",
		"/hls/stream.m3u8", "/hls/0/stream.m3u8", "/hls/0/stream-x-1.ts", "/%68ls/index.html",
		"/ws", "/api/config", "/api/status", "/api/chat", "/api/chat/register", "/api/yp", "/api/v1/instance",
		"/thumbnail.jpg", "/preview.gif", "/customjavascript", "/public/file.pdf",
		"/plugins/x/", "/plugins/x/_sse/y", "/api/plugins/actions", "/api/plugins/x/icon",
		"/federation/user/", "/federation/user/live/", "/federation/user/live/inbox", "/federation/user/live/outbox", "/federation/user/live/%2e%2e/%2e%2e/x", "/.well-known/webfinger", "/.well-known/nodeinfo",
		"/nodeinfo/2.0", "/debug/vars", "/404.html", "/404/",
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodOptions} {
			next.served = false
			address, err := url.ParseRequestURI(target)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(method, "/", nil)
			r.URL, r.RequestURI = address, target
			gate.ServeHTTP(httptest.NewRecorder(), r)
			if next.served {
				t.Errorf("%s %s got past the gate", method, target)
			}
		}
	}
}

func TestPrivateGateLeavesOpen(t *testing.T) {
	next := &nextRecorder{}
	gate := ViewerGate(nil, newPrivateStream(t, true))(next.handler())

	targets := []string{
		"/private/", "/private", "/private/?next=%2F", "/api/access", "/logo", "/logo/external", "/favicon.ico",
		"/robots.txt", "/admin/", "/admin/login/", "/api/admin/status", "/api/integrations/chat", "/manifest.json",
		"/federation/user/live",
	}
	if err := fs.WalkDir(webFS, "_next/static", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			targets = append(targets, "/"+path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, target := range targets {
		next.served = false
		if response := ask(gate, http.MethodGet, target, nil); !next.served {
			t.Errorf("%s is closed: %d", target, response.StatusCode)
		}
	}
}

func TestPrivateGateKeepsMessagesFromTheActor(t *testing.T) {
	next := &nextRecorder{}
	gate := ViewerGate(nil, newPrivateStream(t, true))(next.handler())
	if ask(gate, http.MethodPost, "/federation/user/live", nil); next.served {
		t.Error("a message got past the gate")
	}
}

func TestPrivateGateAnswers(t *testing.T) {
	gate := ViewerGate(nil, newPrivateStream(t, true))((&nextRecorder{}).handler())
	browser := http.Header{"User-Agent": {browserAgent}, "Accept": {"*/*"}}
	page := http.Header{"User-Agent": {browserAgent}, "Accept": {pageAccept}}

	tests := []struct {
		name, method, target string
		header               http.Header
		status               int
		location             string
		asksPlayer           bool
	}{
		{"opening the page", http.MethodGet, "/main/", page, http.StatusFound, "/private/?next=%2Fmain%2F", false},
		{"opening an embed", http.MethodGet, "/embed/video/?autoplay=on", page, http.StatusFound, "/private/?next=%2Fembed%2Fvideo%2F%3Fautoplay%3Don", false},
		{"a link preview", http.MethodGet, "/main/", http.Header{"User-Agent": {"WhatsApp/2.23"}, "Accept": {"*/*"}}, http.StatusFound, "/private/?next=%2Fmain%2F", false},
		{"a request of the page", http.MethodGet, "/api/status", browser, http.StatusUnauthorized, "", false},
		{"sending a form", http.MethodPost, "/api/chat/register", page, http.StatusUnauthorized, "", false},
		{"the video of a page on Apple devices", http.MethodGet, "/hls/stream.m3u8", http.Header{"User-Agent": {"AppleCoreMedia/1.0.0"}}, http.StatusUnauthorized, "", false},
		{"a player", http.MethodGet, "/hls/stream.m3u8", http.Header{"User-Agent": {playerAgent}, "Accept": {"*/*"}}, http.StatusUnauthorized, "", true},
		{"a player on the page", http.MethodGet, "/main/", http.Header{"User-Agent": {playerAgent}, "Accept": {"*/*"}}, http.StatusUnauthorized, "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			response := ask(gate, tc.method, tc.target, tc.header)
			if response.StatusCode != tc.status || response.Header.Get("Location") != tc.location {
				t.Errorf("got %d to %q, want %d to %q", response.StatusCode, response.Header.Get("Location"), tc.status, tc.location)
			}
			if asks := response.Header.Get("WWW-Authenticate") != ""; asks != tc.asksPlayer {
				t.Errorf("asks for Basic Auth: %v, want %v", asks, tc.asksPlayer)
			}
			if cache := response.Header.Get("Cache-Control"); !strings.Contains(cache, "no-store") {
				t.Errorf("the answer may be cached: %q", cache)
			}
			if response.Header.Get("X-Robots-Tag") != "noindex" {
				t.Error("the answer may be indexed")
			}
			body, _ := io.ReadAll(response.Body)
			if tc.status == http.StatusUnauthorized && !strings.Contains(string(body), `"errorCode":"private_stream"`) {
				t.Errorf("the web app cannot tell what this is: %s", body)
			}
		})
	}
}

func TestPrivateGateAdmits(t *testing.T) {
	private := newPrivateStream(t, true)
	next := &nextRecorder{}
	gate := ViewerGate(nil, private)(next.handler())
	basic := httptest.NewRequest(http.MethodGet, "/", nil)
	basic.SetBasicAuth("viewer", privatePassword)

	for name, visit := range map[string]func(){
		"signed in": func() { ask(gate, http.MethodGet, "/main/", nil, viewerCookies(t, private)...) },
		"the admin": func() { ask(gate, http.MethodGet, "/main/", nil, &http.Cookie{Name: "admin", Value: "yes"}) },
		"a player":  func() { ask(gate, http.MethodGet, "/hls/stream.m3u8", basic.Header) },
	} {
		next.served = false
		if visit(); !next.served {
			t.Errorf("%s does not get in", name)
		}
	}
}

// A shared cache in front of the server must not keep what only some may see.
func TestPrivateGateKeepsAnswersOutOfSharedCaches(t *testing.T) {
	serve := func(cacheControl string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if cacheControl != "" {
				w.Header().Set("Cache-Control", cacheControl)
			}
			_, _ = io.WriteString(w, "segment")
		})
	}
	private, public := newPrivateStream(t, true), newPrivateStream(t, false)
	cookies := viewerCookies(t, private)

	for given, want := range map[string]string{
		"public, max-age=31557600":            "private, max-age=31557600",
		"":                                    "private",
		"no-cache, no-store, must-revalidate": "private, no-cache, no-store, must-revalidate",
	} {
		if got := ask(ViewerGate(nil, private)(serve(given)), http.MethodGet, "/hls/0/a.ts", nil, cookies...).Header.Get("Cache-Control"); got != want {
			t.Errorf("%q became %q, want %q", given, got, want)
		}
		if got := ask(ViewerGate(nil, public)(serve(given)), http.MethodGet, "/hls/0/a.ts", nil).Header.Get("Cache-Control"); got != given {
			t.Errorf("a public stream turned %q into %q", given, got)
		}
	}
}

// Chat and event streams last for hours. Going private ends them, whoever they
// belong to.
func TestGoingPrivateEndsConnections(t *testing.T) {
	private := newPrivateStream(t, false)
	streaming := make(chan struct{})
	server := httptest.NewServer(ViewerGate(nil, private)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") != "" {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\n\r\n")
			return
		}
		w.(http.Flusher).Flush()
		close(streaming)
		<-r.Context().Done()
	})))
	defer server.Close()

	dial := func(request string) *bufio.Reader {
		conn, err := net.Dial("tcp", server.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		_, _ = io.WriteString(conn, request)
		reader := bufio.NewReader(conn)
		if _, err := reader.ReadString('\n'); err != nil {
			t.Fatal(err)
		}
		return reader
	}
	socket := dial("GET /ws HTTP/1.1\r\nHost: x\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n")
	events := dial("GET /plugins/x/_sse/y HTTP/1.1\r\nHost: x\r\nConnection: close\r\n\r\n")
	<-streaming

	on := true
	if err := private.Update(privatestream.Change{Enabled: &on}); err != nil {
		t.Fatal(err)
	}
	for name, connection := range map[string]io.Reader{"websocket": socket, "event stream": events} {
		if _, err := io.ReadAll(connection); err != nil {
			t.Errorf("the %s is still open: %v", name, err)
		}
	}
}

// With a login plugin as well, a visitor passes both, in this order.
func TestPrivateStreamWithLoginPlugin(t *testing.T) {
	private := newPrivateStream(t, true)
	host := gatedHost(t, defaultAuthGateSettings())
	next := &nextRecorder{}
	gate := privateGate(private, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host.serveGated(w, r, next.handler(), testGateSlug, true)
	}))
	page := http.Header{"Accept": {pageAccept}}

	if location := ask(gate, http.MethodGet, "/main/", page).Header.Get("Location"); location != "/private/?next=%2Fmain%2F" {
		t.Errorf("first to %q", location)
	}
	// The plugin leaves the video open to players. The private stream does not.
	for _, target := range []string{"/hls/stream.m3u8", "/api/status", "/federation/user/live/outbox", "/plugins/" + testGateSlug + "/"} {
		if ask(gate, http.MethodGet, target, nil); next.served {
			t.Fatalf("the login plugin opens %s of a private stream", target)
		}
	}
	// The session of one is not the session of the other.
	if ask(gate, http.MethodGet, "/main/", nil, sessionCookie("token", time.Hour)); next.served {
		t.Fatal("the login plugin's session stands in for the password")
	}
	cookies := viewerCookies(t, private)
	if location := ask(gate, http.MethodGet, "/main/", page, cookies...).Header.Get("Location"); !strings.HasPrefix(location, "/plugins/"+testGateSlug+"/") {
		t.Errorf("then to %q", location)
	}
	if ask(gate, http.MethodGet, "/api/config", nil, append(cookies, sessionCookie("token", time.Hour))...); !next.served {
		t.Error("a visitor with both does not get in")
	}
	// The password page answers although the plugin's gate is closed.
	next.served = false
	if ask(gate, http.MethodGet, privateSignInPage, page); !next.served {
		t.Error("the login plugin closes the password page")
	}
}

// A player that keeps cookies plays on while others at its address guess.
func TestPlayerWithPasswordGetsASession(t *testing.T) {
	private := newPrivateStream(t, true)
	next := &nextRecorder{}
	gate := ViewerGate(nil, private)(next.handler())
	credentials := func(user, password string) http.Header {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.SetBasicAuth(user, password)
		return http.Header{"User-Agent": {playerAgent}, "Authorization": r.Header["Authorization"]}
	}

	cookies := ask(gate, http.MethodGet, "/hls/stream.m3u8", credentials("viewer", privatePassword)).Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want the session", len(cookies))
	}
	for range 400 {
		_, _ = private.Access().SignIn(httptest.NewRequest(http.MethodPost, privateSignInAPI, nil).WithContext(expired(t)), "a guess")
	}
	next.served = false
	response := ask(gate, http.MethodGet, "/hls/0/a.ts", credentials("viewer", privatePassword), cookies...)
	if !next.served {
		t.Fatal("guesses of others stop the player")
	}
	if len(response.Cookies()) != 0 {
		t.Error("every answer sets the cookie again")
	}
	if next.served = false; ask(gate, http.MethodGet, "/hls/0/a.ts", credentials("viewer", privatePassword)) != nil && next.served {
		t.Error("the guesses did not reach the limit, so this shows nothing")
	}
	if len(ask(gate, http.MethodGet, "/hls/0/a.ts", credentials("viewer", "wrong")).Cookies()) != 0 {
		t.Error("a wrong password gets a session")
	}
}

// expired returns a context that does not wait for the answer to a wrong password.
func expired(t *testing.T) context.Context {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}
