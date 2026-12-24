package indieauth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	ia "github.com/Anthonysu798/djl-stream/auth/indieauth"
	"github.com/Anthonysu798/djl-stream/persistence/configrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/webserver/router/middleware"
)

const (
	testServer    = "https://stream.example"
	testVerifier  = "a-verifier-from-the-other-website"
	testChallenge = "yaeWC_8PFHwkWq0TYaIT2tPiHsE1SwjMAHD4Aij1KiA" // of the verifier
)

type cheapPassword struct {
	configrepository.ConfigRepository
	hash string
}

func (c cheapPassword) GetAdminPassword() string { return c.hash }

// newTestHandler returns the answer endpoint the way the router serves it.
func newTestHandler(t *testing.T) (*Handler, http.HandlerFunc) {
	t.Helper()
	store, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.DB.Close() })
	config := configrepository.New(store)
	if err := config.SetServerURL(testServer); err != nil {
		t.Fatal(err)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	repository := cheapPassword{ConfigRepository: config, hash: string(hash)}

	h := New(Deps{IndieAuth: ia.New(ia.Deps{ConfigRepository: repository})})
	mw := middleware.New(middleware.Deps{ConfigRepository: repository})
	return h, mw.RequireAdminAuth(h.AnswerAuthRequest)
}

func answerRequest(allow bool, redirectURI string) *http.Request {
	body, _ := json.Marshal(map[string]any{
		"clientId":      "https://forum.example/",
		"redirectUri":   redirectURI,
		"codeChallenge": testChallenge,
		"state":         "a&b",
		"allow":         allow,
	})
	r := httptest.NewRequest(http.MethodPost, testServer+"/api/admin/indieauth/answer", strings.NewReader(string(body)))
	r.Header.Set("Origin", testServer)
	r.Header.Set("X-Forwarded-Proto", "https")
	r.SetBasicAuth("admin", "secret")
	return r
}

func redirectOf(t *testing.T, rec *httptest.ResponseRecorder) *url.URL {
	t.Helper()
	var response struct{ Redirect string }
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("got %d: %v", rec.Code, err)
	}
	u, err := url.Parse(response.Redirect)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestRequestFromAnotherWebsiteOnlyOpensTheConsentPage(t *testing.T) {
	h, _ := newTestHandler(t)
	r := httptest.NewRequest(http.MethodGet, testServer+"/api/auth/provider/indieauth?client_id=https%3A%2F%2Fforum.example%2F&state=a%26b", nil)
	r.SetBasicAuth("admin", "secret")
	rec := httptest.NewRecorder()
	h.HandleAuthEndpointGet(rec, r)

	want := "/admin/authorize/?client_id=https%3A%2F%2Fforum.example%2F&state=a%26b"
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != want {
		t.Errorf("got %d to %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestAllowSendsACodeThatWorksOnce(t *testing.T) {
	h, answer := newTestHandler(t)
	callback := "https://forum.example/callback?from=here"
	rec := httptest.NewRecorder()
	answer(rec, answerRequest(true, callback))

	u := redirectOf(t, rec)
	q := u.Query()
	if u.Host != "forum.example" || q.Get("from") != "here" || q.Get("state") != "a&b" || q.Get("code") == "" || q.Has("error") {
		t.Fatalf("redirected to %s", u)
	}
	profile, err := h.indieAuth.CompleteServerAuth(q.Get("code"), callback, "https://forum.example/", testVerifier)
	if err != nil || profile.Me != testServer {
		t.Fatalf("the code was not accepted: %v, %+v", err, profile)
	}
	if _, err := h.indieAuth.CompleteServerAuth(q.Get("code"), callback, "https://forum.example/", testVerifier); err == nil {
		t.Error("the code worked twice")
	}
}

func TestCancelSendsNoCode(t *testing.T) {
	_, answer := newTestHandler(t)
	rec := httptest.NewRecorder()
	answer(rec, answerRequest(false, "https://forum.example/callback"))

	q := redirectOf(t, rec).Query()
	if q.Get("error") != "access_denied" || q.Get("state") != "a&b" || q.Has("code") {
		t.Errorf("answered with %v", q)
	}
}

func TestAnswerIsRefused(t *testing.T) {
	const callback = "https://forum.example/callback"
	tests := map[string]struct {
		redirectURI string
		change      func(*http.Request)
		code        int
	}{
		"from another website": {callback, func(r *http.Request) { r.Header.Set("Origin", "https://forum.example") }, http.StatusForbidden},
		"from a hidden origin": {callback, func(r *http.Request) { r.Header.Set("Origin", "null") }, http.StatusForbidden},
		"signed out":           {callback, func(r *http.Request) { r.Header.Del("Authorization") }, http.StatusUnauthorized},
		"to a foreign address": {"https://attacker.example/", func(*http.Request) {}, http.StatusBadRequest},
		"to a script":          {"javascript:alert(1)", func(*http.Request) {}, http.StatusBadRequest},
	}
	for name, test := range tests {
		for _, allow := range []bool{true, false} {
			t.Run(name, func(t *testing.T) {
				_, answer := newTestHandler(t)
				r := answerRequest(allow, test.redirectURI)
				test.change(r)
				rec := httptest.NewRecorder()
				answer(rec, r)
				if rec.Code != test.code || strings.Contains(rec.Body.String(), "redirect\":") {
					t.Errorf("got %d: %s", rec.Code, rec.Body.String())
				}
			})
		}
	}
}

func TestBeingTurnedDownLeadsBackToTheStream(t *testing.T) {
	h, _ := newTestHandler(t)
	r := httptest.NewRequest(http.MethodGet, testServer+"/api/auth/indieauth/callback?error=access_denied&state=unknown", nil)
	rec := httptest.NewRecorder()
	h.HandleRedirect(rec, r)
	if rec.Code != http.StatusTemporaryRedirect || rec.Header().Get("Location") != "/" {
		t.Errorf("got %d to %q", rec.Code, rec.Header().Get("Location"))
	}
}
